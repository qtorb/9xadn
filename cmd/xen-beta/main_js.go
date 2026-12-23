//go:build js && wasm

package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"sync"
	"syscall/js"
	"time"

	"github.com/qtorb/9xadn/adapter/github"
	"github.com/qtorb/9xadn/font"
)

// transport is the way out of the browser (doc 34 §2). The client above it
// still allows only GET to https://api.github.com and only the routes of its
// list; here every request is made «simple» for CORS, so the browser sends no
// OPTIONS before it: the only header is Accept. No cookie or credential is
// sent, and a redirect is not followed (in a browser fetch would follow it
// by itself, whatever CheckRedirect says).
type transport struct {
	mu    sync.Mutex
	reset int64 // X-RateLimit-Reset of the last answer that had none left
}

func (t *transport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header = http.Header{
		"Accept":               {"application/vnd.github+json"},
		"js.fetch:redirect":    {"manual"},
		"js.fetch:credentials": {"omit"},
	}
	resp, err := http.DefaultTransport.RoundTrip(r)
	if err == nil && resp.Header.Get("X-RateLimit-Remaining") == "0" {
		if s, perr := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64); perr == nil {
			t.mu.Lock()
			t.reset = s
			t.mu.Unlock()
		}
	}
	return resp, err
}

func (t *transport) Reset() int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.reset
}

// espera waits for a JavaScript promise.
func espera(p js.Value) (js.Value, error) {
	type result struct {
		v   js.Value
		err error
	}
	ch := make(chan result, 1)
	then := js.FuncOf(func(_ js.Value, args []js.Value) any {
		v := js.Undefined()
		if len(args) > 0 {
			v = args[0]
		}
		ch <- result{v: v}
		return nil
	})
	catch := js.FuncOf(func(_ js.Value, args []js.Value) any {
		msg := ""
		if len(args) > 0 && args[0].Type() == js.TypeString {
			msg = args[0].String()
		}
		ch <- result{err: errors.New(msg)}
		return nil
	})
	defer then.Release()
	defer catch.Release()
	p.Call("then", then, catch)
	r := <-ch
	return r.v, r.err
}

// idb is the register in IndexedDB. The transaction itself is in
// magatzem.js: Go only hands it texts.
type idb struct{ m js.Value }

func (s idb) Llegeix() (*desat, error) {
	v, err := espera(s.m.Call("llegeix"))
	if err != nil {
		return nil, err
	}
	if v.IsNull() || v.IsUndefined() {
		return nil, nil
	}
	d := &desat{Versio: v.Get("versio").Int(), Trajectoria: []byte(v.Get("trajectoria").String()), Nodes: map[string][]byte{}}
	nodes := v.Get("nodes")
	for i := 0; i < nodes.Length(); i++ {
		n := nodes.Index(i)
		d.Nodes[n.Get("h").String()] = []byte(n.Get("d").String())
	}
	return d, nil
}

func (s idb) Desa(esperada int, trajectoria []byte, nodes map[string][]byte) error {
	list := js.Global().Get("Array").New()
	for h, raw := range nodes {
		o := js.Global().Get("Object").New()
		o.Set("h", h)
		o.Set("d", string(raw))
		list.Call("push", o)
	}
	_, err := espera(s.m.Call("desa", esperada, string(trajectoria), list))
	if err != nil && err.Error() == "versio" {
		return errVersio
	}
	return err
}

func main() {
	tr := &transport{}
	b := &Beta{
		Font: func(repo string) (font.Font, error) {
			return github.New(github.Options{Repos: []string{repo}, Transport: tr, Timeout: 20 * time.Second})
		},
		Reset: tr.Reset,
		Clock: Rellotge{},
		Rand:  rand.Reader,
	}
	if m := js.Global().Get("organismeMagatzem"); m.Truthy() {
		b.M = idb{m}
	}
	var busy sync.Mutex
	// promesa runs f in a goroutine and returns a Promise of its JSON.
	promesa := func(f func() Pantalla) js.Value {
		var exec js.Func
		exec = js.FuncOf(func(_ js.Value, args []js.Value) any {
			resolve := args[0]
			go func() {
				defer exec.Release()
				busy.Lock()
				defer busy.Unlock()
				raw, err := json.Marshal(f())
				if err != nil {
					raw = []byte(`{"estat":"buit","error":"intern","dies":[]}`)
				}
				resolve.Invoke(string(raw))
			}()
			return nil
		})
		return js.Global().Get("Promise").New(exec)
	}
	api := js.Global().Get("Object").New()
	api.Set("obre", js.FuncOf(func(js.Value, []js.Value) any {
		return promesa(func() Pantalla { return b.Obre(context.Background()) })
	}))
	api.Set("comenca", js.FuncOf(func(_ js.Value, args []js.Value) any {
		text := ""
		if len(args) > 0 && args[0].Type() == js.TypeString {
			text = args[0].String()
		}
		return promesa(func() Pantalla { return b.Comenca(context.Background(), text) })
	}))
	js.Global().Set("organisme", api)
	if ready := js.Global().Get("organismeAPunt"); ready.Type() == js.TypeFunction {
		ready.Invoke()
	}
	select {}
}
