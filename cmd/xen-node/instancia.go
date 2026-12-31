//go:build !js

package main

// Testimoni local d'instància. Viu a instancia.token i instancia.json
// (0600, os.Root), juntament amb el port i la versió. Només serveix perquè
// una instància nova de 9xADN demani l'aturada neta de la que ja ocupa el
// port local. Mai no surt al panell, ni a CORS, ni a MCP.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
)

const (
	fitxerInstanciaToken = "instancia.token"
	fitxerInstanciaEstat = "instancia.json"
	capcaleraInstancia   = "X-9xADN-Instancia"
	capcaleraRelleu      = "X-9x-Handoff-Token"
	midaTokenInstancia   = 32
)

type estatInstancia struct {
	Token  string `json:"token"`
	Port   string `json:"port"`
	Versio string `json:"versio"`
}

func (n *node) tokenInstancia() (string, error) {
	raw, err := llegeixPrivat(n.casa, fitxerInstanciaToken)
	if err == nil {
		tok := strings.TrimSpace(string(raw))
		if len(tok) == midaTokenInstancia*2 && hexValid(tok) {
			return tok, nil
		}
	} else if !errors.Is(err, os.ErrNotExist) && !errors.Is(err, ErrFitxerNoSegur) {
		return "", err
	}
	var b [midaTokenInstancia]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	tok := hex.EncodeToString(b[:])
	if err := escriuPrivat(n.casa, fitxerInstanciaToken, []byte(tok+"\n")); err != nil {
		return "", err
	}
	return tok, nil
}

func (n *node) desaEstatInstancia(port, tok string) error {
	if tok == "" {
		return errors.New("xen-node: falta el testimoni d'instància")
	}
	raw, err := json.Marshal(estatInstancia{Token: tok, Port: port, Versio: versioApp})
	if err != nil {
		return err
	}
	return escriuPrivat(n.casa, fitxerInstanciaEstat, append(raw, '\n'))
}

func hexValid(s string) bool {
	_, err := hex.DecodeString(s)
	return err == nil
}

func tokenIgual(a, b string) bool {
	if len(a) != len(b) {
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

func (p *panell) tancaInstancia(w http.ResponseWriter) {
	if p.alTancar == nil {
		escriuResp(w, http.StatusConflict, map[string]string{"error": "aquest panell no es pot tancar des d'aquí"})
		return
	}
	escriuResp(w, http.StatusOK, map[string]bool{"tancat": true})
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	tanca := p.alTancar
	go tanca()
}

func (p *panell) registraInstancia(m *http.ServeMux) {
	m.HandleFunc("POST /api/instancia/tanca", func(w http.ResponseWriter, r *http.Request) {
		if !peticioLoopback(r) {
			escriuResp(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		volgut, err := p.n.tokenInstancia()
		if err != nil || !tokenIgual(r.Header.Get(capcaleraInstancia), volgut) {
			escriuResp(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		p.tancaInstancia(w)
	})
	m.HandleFunc("/api/instancia/tanca", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "POST")
		escriuResp(w, http.StatusMethodNotAllowed, map[string]string{"error": "metode"})
	})
	m.HandleFunc("POST /api/relleu", func(w http.ResponseWriter, r *http.Request) {
		if !peticioLoopback(r) {
			escriuResp(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		volgut, err := p.n.tokenInstancia()
		if err != nil || !tokenIgual(r.Header.Get(capcaleraRelleu), volgut) {
			escriuResp(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		p.tancaInstancia(w)
	})
	m.HandleFunc("/api/relleu", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "POST")
		escriuResp(w, http.StatusMethodNotAllowed, map[string]string{"error": "metode"})
	})
	m.HandleFunc("GET /api/instancia/repte", func(w http.ResponseWriter, r *http.Request) {
		if !peticioLoopback(r) {
			escriuResp(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		nonce := strings.TrimSpace(r.URL.Query().Get("n"))
		if len(nonce) < 16 || len(nonce) > 128 || !hexValid(nonce) {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "repte"})
			return
		}
		tok, err := p.n.tokenInstancia()
		if err != nil {
			escriuResp(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		escriuResp(w, http.StatusOK, map[string]string{"mac": macInstancia(tok, p.host, nonce)})
	})
}

func macInstancia(tok, adreca, nonce string) string {
	m := hmac.New(sha256.New, []byte(tok))
	_, _ = m.Write([]byte("9xadn-repte-v1|" + adreca + "|" + nonce))
	return hex.EncodeToString(m.Sum(nil))
}

func llegeixTokenCasa(casa string) string {
	if raw, err := llegeixPrivat(casa, fitxerInstanciaEstat); err == nil {
		var e estatInstancia
		if json.Unmarshal(raw, &e) == nil {
			tok := strings.TrimSpace(e.Token)
			if len(tok) == midaTokenInstancia*2 && hexValid(tok) {
				return tok
			}
		}
	}
	raw, err := llegeixPrivat(casa, fitxerInstanciaToken)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}
