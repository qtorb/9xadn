//go:build !js

package main

// v0.04.6: una sola instància del panell a 127.0.0.1:8790. El testimoni
// viu a casa/instancia.token (os.Root, 0600). L'endpoint de tancament
// només accepta loopback + testimoni, sense Origin de navegador, i no
// s'exposa a MCP ni a CORS.

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	fitxerInstanciaToken = "instancia.token"
	capcaleraInstancia   = "X-9xADN-Instancia"
	camiTancaInstancia   = "/api/instancia/tanca"
	tempsAlliberaPort    = 4 * time.Second
)

func tokenInstancia(casa string) (string, error) {
	raw, err := llegeixPrivat(casa, fitxerInstanciaToken)
	if err == nil {
		tok := strings.TrimSpace(string(raw))
		if len(tok) >= 32 {
			return tok, nil
		}
	} else if !errors.Is(err, os.ErrNotExist) && !errors.Is(err, ErrFitxerNoSegur) {
		return "", err
	}
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	tok := hex.EncodeToString(b[:])
	if err := escriuPrivat(casa, fitxerInstanciaToken, []byte(tok+"\n")); err != nil {
		return "", err
	}
	return tok, nil
}

func tokenIgual(a, b string) bool {
	if len(a) != len(b) || a == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func peticioLoopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// registraInstancia afegeix el tancament autenticat. El middleware general
// deixa passar aquesta ruta només si no hi ha Origin (no és un navegador).
func (p *panell) registraInstancia(m *http.ServeMux) {
	m.HandleFunc("POST "+camiTancaInstancia, func(w http.ResponseWriter, r *http.Request) {
		if !peticioLoopback(r) {
			escriuResp(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		if r.Header.Get("Origin") != "" || r.Header.Get("Access-Control-Request-Method") != "" {
			escriuResp(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		volgut, err := tokenInstancia(p.n.casa)
		if err != nil || !tokenIgual(r.Header.Get(capcaleraInstancia), volgut) {
			escriuResp(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		if p.alTancar == nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "aquest panell no es pot tancar des d'aquí"})
			return
		}
		escriuResp(w, http.StatusOK, map[string]bool{"tancat": true})
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		tanca := p.alTancar
		time.AfterFunc(retardTanca, tanca)
	})
}

type identitatPanell struct {
	Node       string
	Versio     string
	Executable string
	Viu        bool
}

func llegeixIdentitatPanell(host string) identitatPanell {
	c := &http.Client{Timeout: 1500 * time.Millisecond, Transport: &http.Transport{Proxy: nil},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Get("http://" + host + "/api/estat")
	if err != nil {
		return identitatPanell{}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return identitatPanell{}
	}
	var e struct {
		Node        string `json:"node"`
		Versio      string `json:"versio"`
		ConnexioMCP *struct {
			Executable string `json:"executable"`
		} `json:"connexio_mcp"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&e) != nil || e.Node == "" {
		return identitatPanell{}
	}
	id := identitatPanell{Node: e.Node, Versio: e.Versio, Viu: true}
	if e.ConnexioMCP != nil {
		id.Executable = e.ConnexioMCP.Executable
	}
	return id
}

func mateixBinari(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	aa, err1 := filepath.Abs(a)
	bb, err2 := filepath.Abs(b)
	if err1 != nil || err2 != nil {
		return a == b
	}
	return aa == bb
}

func demanaTancaInstancia(host, casa string) bool {
	tok, err := tokenInstancia(casa)
	if err != nil {
		return false
	}
	c := &http.Client{Timeout: 1500 * time.Millisecond, Transport: &http.Transport{Proxy: nil},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequest(http.MethodPost, "http://"+host+camiTancaInstancia, strings.NewReader("{}"))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(capcaleraInstancia, tok)
	resp, err := c.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	return resp.StatusCode == http.StatusOK
}

func esperaPortLliure(addr string, d time.Duration) bool {
	fi := time.Now().Add(d)
	for time.Now().Before(fi) {
		l, err := net.Listen("tcp", addr)
		if err == nil {
			_ = l.Close()
			return true
		}
		time.Sleep(80 * time.Millisecond)
	}
	return false
}

func portOcupat(addr string) bool {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return true
	}
	_ = l.Close()
	return false
}
