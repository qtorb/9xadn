//go:build js && wasm

// Command xen-navegador is the engine of the public beta (web/beta) compiled
// to WebAssembly. It gives the page one object, motor, whose functions return
// a promise of {desat, vista} or {error, reset}. It keeps nothing: the page
// saves desat in the browser and hands it back.
package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"syscall/js"
	"time"

	"github.com/qtorb/9xadn/cmd/xen-navegador/motor"
)

type resposta struct {
	Desat string       `json:"desat,omitempty"`
	Vista *motor.Vista `json:"vista,omitempty"`
	Error string       `json:"error,omitempty"`
	Reset string       `json:"reset,omitempty"`
}

func main() {
	m := &motor.Motor{Transport: http.DefaultTransport, Rand: rand.Reader}
	text := func(a []js.Value, i int) string {
		if i < len(a) && a[i].Type() == js.TypeString {
			return a[i].String()
		}
		return ""
	}
	fn := func(do func(ctx context.Context, a []js.Value) (string, error)) js.Func {
		return js.FuncOf(func(_ js.Value, a []js.Value) any {
			return js.Global().Get("Promise").New(js.FuncOf(func(_ js.Value, p []js.Value) any {
				go func() {
					ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
					defer cancel()
					p[0].Invoke(string(respon(ctx, m, a, do)))
				}()
				return nil
			}))
		})
	}
	js.Global().Set("motor", js.ValueOf(map[string]any{
		"comenca":  fn(func(ctx context.Context, a []js.Value) (string, error) { return m.Comenca(ctx, text(a, 0)) }),
		"continua": fn(func(ctx context.Context, a []js.Value) (string, error) { return m.Continua(ctx, text(a, 0)) }),
		"mostra":   fn(func(_ context.Context, a []js.Value) (string, error) { return text(a, 0), nil }),
		"respon": fn(func(_ context.Context, a []js.Value) (string, error) {
			if len(a) < 3 || a[1].Type() != js.TypeNumber {
				return "", motor.ErrDesat
			}
			return m.Respon(text(a, 0), a[1].Int(), text(a, 2))
		}),
	}))
	if f := js.Global().Get("motorAPunt"); f.Type() == js.TypeFunction {
		f.Invoke()
	}
	select {}
}

func respon(ctx context.Context, m *motor.Motor, a []js.Value, do func(context.Context, []js.Value) (string, error)) []byte {
	r := resposta{}
	saved, err := do(ctx, a)
	if err == nil {
		var v motor.Vista
		if v, err = m.Mostra(saved); err == nil {
			r.Desat, r.Vista = saved, &v
		}
	}
	if err != nil {
		r.Error = "intern"
		for _, known := range []error{motor.ErrRepo, motor.ErrTrobat, motor.ErrLimit, motor.ErrXarxa, motor.ErrFet} {
			if errors.Is(err, known) {
				r.Error = known.Error()
			}
		}
		if errors.Is(err, motor.ErrDesat) {
			r.Error = "desat"
		}
		if errors.Is(err, motor.ErrLimit) {
			r.Reset = m.Reset
		}
	}
	out, _ := json.Marshal(r)
	return out
}
