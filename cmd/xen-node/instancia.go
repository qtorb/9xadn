//go:build !js

package main

// v0.04.6: testimoni local d'instància. Viu a instancia.token (0600, os.Root).
// Només serveix perquè una instància nova de 9xADN demani l'aturada neta de
// la que ja ocupa 127.0.0.1:8790. Mai no surt al panell, ni a CORS, ni a MCP.

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
)

const (
	fitxerInstanciaToken = "instancia.token"
	capcaleraInstancia   = "X-9xADN-Instancia"
	midaTokenInstancia   = 32
)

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
	})
	m.HandleFunc("/api/instancia/tanca", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "POST")
		escriuResp(w, http.StatusMethodNotAllowed, map[string]string{"error": "metode"})
	})
}

func llegeixTokenCasa(casa string) string {
	raw, err := llegeixPrivat(casa, fitxerInstanciaToken)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}
