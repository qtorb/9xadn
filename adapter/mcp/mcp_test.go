package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
)

type fals struct {
	mu    sync.Mutex
	calls int
}

func (f *fals) Tools() []Tool {
	return []Tool{{Name: "eco", Description: "torna els arguments", InputSchema: map[string]any{"type": "object"}}}
}

func (f *fals) Call(_ context.Context, name string, args json.RawMessage) Result {
	f.mu.Lock()
	f.calls++
	f.mu.Unlock()
	var v any
	_ = json.Unmarshal(args, &v)
	return Result{Valor: map[string]any{"eina": name, "args": v}, Error: name == "falla"}
}

func nou() (*Servidor, *fals) {
	f := &fals{}
	return &Servidor{H: f, Info: Info{Name: "xen-node", Version: "test"}}, f
}

func TestStdioHandshake(t *testing.T) {
	s, f := nou()
	in := strings.Join([]string{
		"{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\",\"params\":{\"protocolVersion\":\"2024-11-05\",\"capabilities\":{},\"clientInfo\":{\"name\":\"claude\",\"version\":\"1\"}}}",
		"{\"jsonrpc\":\"2.0\",\"method\":\"notifications/initialized\"}",
		"{\"jsonrpc\":\"2.0\",\"id\":\"p\",\"method\":\"ping\"}",
		"{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"tools/list\"}",
		"{\"jsonrpc\":\"2.0\",\"id\":3,\"method\":\"tools/call\",\"params\":{\"name\":\"eco\",\"arguments\":{\"a\":1}}}",
		"{\"jsonrpc\":\"2.0\",\"id\":4,\"method\":\"tools/call\",\"params\":{\"name\":\"no_existeix\"}}",
		"{\"jsonrpc\":\"2.0\",\"id\":5,\"method\":\"resources/list\"}",
		"{no json",
		"[{\"jsonrpc\":\"2.0\",\"id\":6,\"method\":\"ping\"}]",
		"{\"jsonrpc\":\"1.0\",\"id\":7,\"method\":\"ping\"}",
	}, "\n") + "\n"
	var out bytes.Buffer
	if err := s.ServeStdio(context.Background(), strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	var resps []map[string]any
	sc := bufio.NewScanner(&out)
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("línia no JSON: %q", sc.Text())
		}
		resps = append(resps, m)
	}
	if len(resps) != 9 {
		t.Fatalf("esperava 9 respostes (la notificació no en té), n'hi ha %d: %s", len(resps), out.String())
	}
	init := resps[0]["result"].(map[string]any)
	if init["protocolVersion"] != "2024-11-05" {
		t.Errorf("protocolVersion: %v", init["protocolVersion"])
	}
	if _, ok := init["capabilities"].(map[string]any)["tools"]; !ok {
		t.Errorf("sense capacitat tools: %v", init)
	}
	tools := resps[2]["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 1 || tools[0].(map[string]any)["name"] != "eco" {
		t.Errorf("tools/list: %v", tools)
	}
	call := resps[3]["result"].(map[string]any)
	if call["isError"] != false || !strings.Contains(call["content"].([]any)[0].(map[string]any)["text"].(string), "\"a\":1") {
		t.Errorf("tools/call: %v", call)
	}
	for i, codi := range map[int]float64{4: -32602, 5: -32601, 6: -32700, 7: -32600, 8: -32600} {
		e, ok := resps[i]["error"].(map[string]any)
		if !ok || e["code"] != codi {
			t.Errorf("resposta %d: esperava error %v, %v", i, codi, resps[i])
		}
	}
	if f.calls != 1 {
		t.Errorf("crides: %d", f.calls)
	}
}

func TestStdioVersioPerDefecteIMissatgeGran(t *testing.T) {
	s, _ := nou()
	in := "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\",\"params\":{\"protocolVersion\":\"1999-01-01\"}}\n" +
		"{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"ping\",\"params\":{\"x\":\"" + strings.Repeat("a", MaxMissatge) + "\"}}\n"
	var out bytes.Buffer
	_ = s.ServeStdio(context.Background(), strings.NewReader(in), &out)
	if !strings.Contains(out.String(), "\"protocolVersion\":\""+VersioProtocol+"\"") {
		t.Errorf("versió per defecte: %s", out.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 || !strings.Contains(lines[1], "massa gran") {
		t.Errorf("missatge gran: %q", out.String())
	}
}

func post(t *testing.T, url, body string, h map[string]string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range h {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

func TestEscoltaPortsReservats(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:8787", "127.0.0.1:8788", "127.0.0.1:8790", "localhost:8790", "[::1]:8787"} {
		l, err := Escolta(addr)
		if l != nil {
			l.Close()
		}
		if !errors.Is(err, ErrPortReservat) {
			t.Errorf("%s: esperava ErrPortReservat, %v", addr, err)
		}
	}
	l, err := Escolta("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l.Close()
}

func TestHTTPLoopback(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:0", ":0", "192.168.1.10:8792", "example.com:8792", "[::]:0", "127.0.0.1"} {
		if l, err := Escolta(addr); !errors.Is(err, ErrNoLoopback) {
			if l != nil {
				l.Close()
			}
			t.Errorf("%s: esperava ErrNoLoopback, %v", addr, err)
		}
	}
	for _, addr := range []string{"127.0.0.1:0", "localhost:0", "[::1]:0"} {
		l, err := Escolta(addr)
		if err != nil {
			if addr == "[::1]:0" {
				continue // sense IPv6
			}
			t.Fatalf("%s: %v", addr, err)
		}
		l.Close()
	}

	s, _ := nou()
	l, err := Escolta("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- s.ServeHTTP(ctx, l) }()
	defer func() { cancel(); <-done }()
	base := "http://" + l.Addr().String()
	_, port, _ := strings.Cut(l.Addr().String(), ":")

	ping := "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"ping\"}"
	if st, body := post(t, base+"/mcp", ping, nil); st != 200 || !strings.Contains(body, "\"result\":{}") {
		t.Errorf("ping: %d %s", st, body)
	}
	if st, _ := post(t, base+"/mcp", ping, map[string]string{"Origin": "http://localhost:" + port}); st != 200 {
		t.Errorf("origin loopback: %d", st)
	}
	if st, body := post(t, base+"/mcp", "{\"jsonrpc\":\"2.0\",\"method\":\"notifications/initialized\"}", nil); st != 202 || body != "" {
		t.Errorf("notificació: %d %q", st, body)
	}
	casos := []struct {
		nom    string
		h      map[string]string
		body   string
		status int
	}{
		{"host estrany", map[string]string{"Host": "evil.example:" + port}, ping, 403},
		{"host loopback altre port", map[string]string{"Host": "127.0.0.1:1"}, ping, 403},
		{"origin estrany", map[string]string{"Origin": "https://evil.example"}, ping, 403},
		{"origin nul", map[string]string{"Origin": "null"}, ping, 403},
		{"origin amb camí", map[string]string{"Origin": "http://127.0.0.1:" + port + "/x"}, ping, 403},
		{"fetch cross-site", map[string]string{"Sec-Fetch-Site": "cross-site"}, ping, 403},
		{"tipus", map[string]string{"Content-Type": "text/plain"}, ping, 415},
		{"massa gran", nil, "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"ping\",\"params\":{\"x\":\"" + strings.Repeat("a", MaxMissatge) + "\"}}", 413},
	}
	for _, c := range casos {
		if st, body := post(t, base+"/mcp", c.body, c.h); st != c.status {
			t.Errorf("%s: %d %s", c.nom, st, body)
		}
	}
	if st, _ := post(t, base+"/altre", ping, nil); st != 404 {
		t.Errorf("ruta: %d", st)
	}
	resp, err := http.Get(base + "/mcp")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 405 {
		t.Errorf("GET: %d", resp.StatusCode)
	}
}

func TestHTTPConcurrent(t *testing.T) {
	s, f := nou()
	l, err := Escolta("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- s.ServeHTTP(ctx, l) }()
	defer func() { cancel(); <-done }()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if st, _ := post(t, "http://"+l.Addr().String()+"/mcp", "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/call\",\"params\":{\"name\":\"eco\"}}", nil); st != 200 {
				t.Errorf("status %d", st)
			}
		}()
	}
	wg.Wait()
	if f.calls != 20 {
		t.Errorf("crides %d", f.calls)
	}
}
