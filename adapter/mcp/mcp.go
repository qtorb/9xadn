// Package mcp is a minimal Model Context Protocol server (JSON-RPC 2.0)
// for xen-node: the local gate through which agents of any LLM read the
// owner's shared memory, claim intent leases and propose actions. It speaks
// two transports, both local: line-delimited JSON-RPC over stdio, and HTTP
// on a loopback address only. It holds no state and knows nothing of the
// node: the tools are provided by a Handler.
//
// Only the standard library is used.
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"
)

// VersioProtocol is the MCP revision this server speaks. Older revisions
// the client asks for and this server knows are echoed back.
const VersioProtocol = "2025-03-26"

var versionsConeixedes = []string{"2025-03-26", "2024-11-05"}

// Limits of one message.
const (
	MaxMissatge = 256 << 10
	maxSortida  = 4 << 20
)

// Tool is one tool as tools/list returns it.
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// Result is what a tool returns: a JSON value for the agent, and whether it
// is an error of the tool (not of the protocol).
type Result struct {
	Valor any
	Error bool
}

// Handler provides the tools. Call is never invoked concurrently by one
// ServeStdio, but HTTP may call it concurrently: the Handler serializes.
type Handler interface {
	Tools() []Tool
	Call(ctx context.Context, name string, args json.RawMessage) Result
}

// PromptArgument is one argument of a prompt, as prompts/list returns it.
type PromptArgument struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required"`
}

// Prompt is one prompt as prompts/list returns it.
type Prompt struct {
	Name        string           `json:"name"`
	Description string           `json:"description,omitempty"`
	Arguments   []PromptArgument `json:"arguments,omitempty"`
}

// PromptContent is the content of a prompt message (always text here).
type PromptContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// PromptMessage is one message of a prompts/get result.
type PromptMessage struct {
	Role    string        `json:"role"`
	Content PromptContent `json:"content"`
}

// PromptResult is the result of prompts/get.
type PromptResult struct {
	Description string          `json:"description,omitempty"`
	Messages    []PromptMessage `json:"messages"`
}

// ProveidorPrompts és opcional: si el Handler la implementa, el servidor
// atén prompts/list i prompts/get. GetPrompt rep els arguments tal com els
// envia el client (JSON o nil) i torna un error per a un nom desconegut o
// uns arguments no vàlids; el servidor el converteix en -32602.
type ProveidorPrompts interface {
	Prompts() []Prompt
	GetPrompt(name string, arguments json.RawMessage) (PromptResult, error)
}

// Info identifies the server in initialize.
type Info struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type peticio struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type resposta struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// Servidor dispatches JSON-RPC messages to a Handler.
type Servidor struct {
	H    Handler
	Info Info
	// Instructions és el camp estàndard «instructions» de la resposta a
	// initialize: indicacions perquè el model sàpiga com fer servir el
	// servidor. Buit: no s'inclou.
	Instructions string
}

// Inicialitzat és opcional: si el Handler la implementa, se la crida amb el
// «clientInfo» (JSON tal com l'envia el client, o null) de cada «initialize».
// Serveix per saber quin assistent s'ha connectat; no canvia la resposta.
type Inicialitzat interface {
	MCPInicialitzat(clientInfo json.RawMessage)
}

func errResp(id json.RawMessage, code int, msg string) resposta {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	return resposta{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: msg}}
}

func okResp(id json.RawMessage, res any) resposta {
	return resposta{JSONRPC: "2.0", ID: id, Result: res}
}

// Processa handles one JSON-RPC message. It returns the response bytes, or
// nil when the message is a notification (no response).
func (s *Servidor) Processa(ctx context.Context, raw []byte) []byte {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil
	}
	if raw[0] == '[' {
		return codifica(errResp(nil, -32600, "els lots no estan admesos"))
	}
	var p peticio
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&p); err != nil {
		return codifica(errResp(nil, -32700, "JSON no valid"))
	}
	if _, err := dec.Token(); err != io.EOF {
		return codifica(errResp(nil, -32700, "JSON no valid"))
	}
	esNotificacio := len(p.ID) == 0 || string(p.ID) == "null"
	if p.JSONRPC != "2.0" || p.Method == "" {
		if esNotificacio {
			return nil
		}
		return codifica(errResp(p.ID, -32600, "peticio no valida"))
	}
	if esNotificacio {
		// notifications/initialized, notifications/cancelled...: nothing to answer.
		return nil
	}
	switch p.Method {
	case "initialize":
		var in struct {
			ProtocolVersion string          `json:"protocolVersion"`
			ClientInfo      json.RawMessage `json:"clientInfo"`
		}
		_ = json.Unmarshal(p.Params, &in)
		if o, ok := s.H.(Inicialitzat); ok {
			o.MCPInicialitzat(in.ClientInfo)
		}
		versio := VersioProtocol
		for _, v := range versionsConeixedes {
			if in.ProtocolVersion == v {
				versio = v
			}
		}
		res := map[string]any{
			"protocolVersion": versio,
			"capabilities": map[string]any{
				"tools":   map[string]any{"listChanged": false},
				"prompts": map[string]any{},
			},
			"serverInfo": s.Info,
		}
		if s.Instructions != "" {
			res["instructions"] = s.Instructions
		}
		return codifica(okResp(p.ID, res))
	case "ping":
		return codifica(okResp(p.ID, map[string]any{}))
	case "prompts/list":
		prompts := []Prompt{}
		if pp, ok := s.H.(ProveidorPrompts); ok {
			if l := pp.Prompts(); l != nil {
				prompts = l
			}
		}
		return codifica(okResp(p.ID, map[string]any{"prompts": prompts}))
	case "prompts/get":
		pp, ok := s.H.(ProveidorPrompts)
		if !ok {
			return codifica(errResp(p.ID, -32602, "prompt desconegut"))
		}
		var in struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if len(p.Params) > 0 && json.Unmarshal(p.Params, &in) != nil {
			return codifica(errResp(p.ID, -32602, "params no valids"))
		}
		if in.Name == "" {
			return codifica(errResp(p.ID, -32602, "params no valids"))
		}
		res, err := pp.GetPrompt(in.Name, in.Arguments)
		if err != nil {
			return codifica(errResp(p.ID, -32602, "prompt o arguments no valids"))
		}
		if res.Messages == nil {
			res.Messages = []PromptMessage{}
		}
		return codifica(okResp(p.ID, res))
	case "tools/list":
		tools := s.H.Tools()
		if tools == nil {
			tools = []Tool{}
		}
		return codifica(okResp(p.ID, map[string]any{"tools": tools}))
	case "tools/call":
		var in struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(p.Params, &in); err != nil || in.Name == "" {
			return codifica(errResp(p.ID, -32602, "params no valids"))
		}
		coneguda := false
		for _, t := range s.H.Tools() {
			if t.Name == in.Name {
				coneguda = true
			}
		}
		if !coneguda {
			return codifica(errResp(p.ID, -32602, "eina desconeguda"))
		}
		r := s.H.Call(ctx, in.Name, in.Arguments)
		text, err := json.Marshal(r.Valor)
		if err != nil {
			text = []byte(`{"error":"resposta_no_serialitzable"}`)
			r.Error = true
		}
		return codifica(okResp(p.ID, map[string]any{
			"content":           []map[string]any{{"type": "text", "text": string(text)}},
			"structuredContent": r.Valor,
			"isError":           r.Error,
		}))
	}
	return codifica(errResp(p.ID, -32601, "metode no trobat"))
}

func codifica(v any) []byte {
	raw, err := json.Marshal(v)
	if err != nil {
		return []byte(`{"jsonrpc":"2.0","id":null,"error":{"code":-32603,"message":"error intern"}}`)
	}
	return raw
}

// ServeStdio reads one JSON-RPC message per line from r and writes each
// response as one line to w, until r ends or ctx is done. Nothing but
// JSON-RPC responses is ever written to w.
func (s *Servidor) ServeStdio(ctx context.Context, r io.Reader, w io.Writer) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), MaxMissatge+1)
	for sc.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		line := sc.Bytes()
		if len(line) > MaxMissatge {
			if _, err := w.Write(append(codifica(errResp(nil, -32600, "missatge massa gran")), '\n')); err != nil {
				return err
			}
			continue
		}
		resp := s.Processa(ctx, line)
		if resp == nil {
			continue
		}
		if len(resp) > maxSortida {
			resp = codifica(errResp(nil, -32603, "resposta massa gran"))
		}
		if _, err := w.Write(append(resp, '\n')); err != nil {
			return err
		}
	}
	if err := sc.Err(); err != nil {
		_, _ = w.Write(append(codifica(errResp(nil, -32600, "missatge massa gran o lectura fallida")), '\n'))
		return err
	}
	return nil
}

// ErrNoLoopback is returned when the HTTP transport is asked to listen
// outside loopback.
var ErrNoLoopback = errors.New("mcp: nomes s'escolta a loopback (127.0.0.1, localhost o [::1])")

// ErrPortReservat is returned when the HTTP transport is asked to listen
// on 8787, 8788 or 8790.
var ErrPortReservat = errors.New("mcp: ports 8787, 8788 and 8790 are reserved and cannot be used. Bind MCP HTTP to another free loopback port")

// EsLoopback reports whether a bind address host:port is loopback.
func EsLoopback(addr string) bool {
	h, _, err := net.SplitHostPort(addr)
	if err != nil || h == "" {
		return false
	}
	return hostLoopback(h)
}

func hostLoopback(h string) bool {
	h = strings.TrimSuffix(strings.TrimPrefix(h, "["), "]")
	if strings.EqualFold(h, "localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// hostValid checks a Host or an origin URL host: it must be loopback and,
// when it carries a port, the port this server listens on.
func hostValid(h, port string) bool {
	host, p, err := net.SplitHostPort(h)
	if err != nil {
		host, p = h, ""
	}
	if !hostLoopback(host) {
		return false
	}
	return p == "" || p == port
}

func portReservatMCP(addr string) bool {
	_, ps, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	return ps == "8787" || ps == "8788" || ps == "8790"
}

// Escolta binds addr, refusing anything that is not loopback and the
// reserved ports 8787, 8788 and 8790.
func Escolta(addr string) (net.Listener, error) {
	if !EsLoopback(addr) {
		return nil, ErrNoLoopback
	}
	if portReservatMCP(addr) {
		return nil, ErrPortReservat
	}
	return net.Listen("tcp", addr)
}

// HandlerHTTP returns the HTTP handler of POST /mcp with the loopback
// Host/Origin checks, for a server listening on the given port.
func (s *Servidor) HandlerHTTP(port string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		escriu := func(status int, v any) {
			h.Set("Content-Type", "application/json")
			w.WriteHeader(status)
			if v != nil {
				_, _ = w.Write(append(codifica(v), '\n'))
			}
		}
		if !hostValid(r.Host, port) {
			escriu(http.StatusForbidden, errResp(nil, -32600, "host no permes"))
			return
		}
		if o := r.Header.Get("Origin"); o != "" {
			rest, ok := strings.CutPrefix(o, "http://")
			if !ok || strings.ContainsAny(rest, "/?#@") || !hostValid(rest, port) {
				escriu(http.StatusForbidden, errResp(nil, -32600, "origen no permes"))
				return
			}
		}
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
			escriu(http.StatusForbidden, errResp(nil, -32600, "origen no permes"))
			return
		}
		if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
			if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
				escriu(http.StatusForbidden, errResp(nil, -32600, "nomes loopback"))
				return
			}
		}
		if r.URL.Path != "/mcp" {
			escriu(http.StatusNotFound, errResp(nil, -32601, "ruta no trobada"))
			return
		}
		if r.Method != http.MethodPost {
			h.Set("Allow", "POST")
			escriu(http.StatusMethodNotAllowed, errResp(nil, -32600, "nomes POST"))
			return
		}
		mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mt != "application/json" {
			escriu(http.StatusUnsupportedMediaType, errResp(nil, -32600, "cal application/json"))
			return
		}
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxMissatge))
		if err != nil {
			escriu(http.StatusRequestEntityTooLarge, errResp(nil, -32600, "missatge massa gran"))
			return
		}
		resp := s.Processa(r.Context(), raw)
		if resp == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		h.Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(append(resp, '\n'))
	})
}

// ServeHTTP serves MCP on l (from Escolta) until ctx is done.
func (s *Servidor) ServeHTTP(ctx context.Context, l net.Listener) error {
	_, port, err := net.SplitHostPort(l.Addr().String())
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler:           s.HandlerHTTP(port),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
	}
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = srv.Shutdown(c)
		case <-done:
		}
	}()
	if err := srv.Serve(l); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
