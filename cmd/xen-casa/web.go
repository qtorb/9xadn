//go:build !js

package main

import (
	"context"
	"embed"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
)

//go:embed pagina
var pagina embed.FS

const (
	maxOrdre = 4 << 10
	maxCopia = 48 << 20 // a .9x in base64: about 36 MiB of organism
)

type porta struct {
	c    *casa
	host string // the exact Host of every request
}

func (p *porta) handler() http.Handler {
	m := http.NewServeMux()
	for path, f := range map[string][2]string{
		"/{$}":      {"pagina/index.html", "text/html; charset=utf-8"},
		"/casa.css": {"pagina/casa.css", "text/css; charset=utf-8"},
		"/casa.js":  {"pagina/casa.js", "text/javascript; charset=utf-8"},
	} {
		raw, err := pagina.ReadFile(f[0])
		if err != nil {
			panic(err) // embedded: it cannot be missing
		}
		m.HandleFunc("GET "+path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", f[1])
			_, _ = w.Write(raw)
		})
	}
	m.HandleFunc("GET /api/estat", func(w http.ResponseWriter, _ *http.Request) {
		e, err := p.c.estat()
		respon(w, e, err)
	})
	m.HandleFunc("POST /api/neix", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Repos []string `json:"repos"`
		}
		if !llegeix(w, r, maxOrdre, &in) {
			return
		}
		if err := p.c.neix(r.Context(), in.Repos); err != nil {
			respon(w, nil, err)
			return
		}
		p.cicle(w, r)
	})
	m.HandleFunc("POST /api/cicle", func(w http.ResponseWriter, r *http.Request) {
		var in struct{}
		if llegeix(w, r, maxOrdre, &in) {
			p.cicle(w, r)
		}
	})
	m.HandleFunc("POST /api/resposta", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Proposta int    `json:"proposta"`
			Resposta string `json:"resposta"`
		}
		if !llegeix(w, r, maxOrdre, &in) {
			return
		}
		if in.Proposta < 1 || (in.Resposta != "si" && in.Resposta != "no_ara" && in.Resposta != "soroll") {
			escriu(w, http.StatusBadRequest, map[string]string{"error": "format"})
			return
		}
		respon(w, okey, p.c.respon(in.Proposta, in.Resposta))
	})
	m.HandleFunc("POST /api/fet", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Proposta int `json:"proposta"`
		}
		if llegeix(w, r, maxOrdre, &in) {
			respon(w, okey, p.c.fet(in.Proposta))
		}
	})
	m.HandleFunc("POST /api/atura", func(w http.ResponseWriter, r *http.Request) {
		var in struct{}
		if llegeix(w, r, maxOrdre, &in) {
			respon(w, okey, p.c.atura())
		}
	})
	m.HandleFunc("POST /api/desperta", func(w http.ResponseWriter, r *http.Request) {
		var in struct{}
		if llegeix(w, r, maxOrdre, &in) {
			respon(w, okey, p.c.desperta())
		}
	})
	// The passphrase goes only to this same computer, over loopback, and is
	// kept nowhere.
	m.HandleFunc("POST /api/marxa", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Frase string `json:"frase"`
		}
		if !llegeix(w, r, maxOrdre, &in) {
			return
		}
		raw, err := p.c.marxa(in.Frase)
		if err != nil {
			respon(w, nil, err)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(raw)
	})
	m.HandleFunc("POST /api/arriba", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Frase  string `json:"frase"`
			Fitxer string `json:"fitxer"`
		}
		if !llegeix(w, r, maxCopia, &in) {
			return
		}
		raw, err := base64.StdEncoding.DecodeString(in.Fitxer)
		if err != nil {
			respon(w, nil, errFitxer)
			return
		}
		if err := p.c.arriba(raw, in.Frase); err != nil {
			respon(w, nil, err)
			return
		}
		p.cicle(w, r)
	})
	m.HandleFunc("GET /api/carpeta", func(w http.ResponseWriter, _ *http.Request) {
		e, err := p.c.carpeta()
		respon(w, e, err)
	})
	m.HandleFunc("POST /api/carpeta", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Mira  string `json:"mira"`
			Desti string `json:"desti"`
		}
		if !llegeix(w, r, maxOrdre, &in) {
			return
		}
		err := p.c.tria(in.Mira, in.Desti)
		if err == nil {
			err = p.c.mira(r.Context())
		}
		respon(w, okey, err)
	})
	m.HandleFunc("POST /api/mira", func(w http.ResponseWriter, r *http.Request) {
		var in struct{}
		if llegeix(w, r, maxOrdre, &in) {
			respon(w, okey, p.c.mira(r.Context()))
		}
	})
	for name, do := range map[string]func(context.Context, string) error{
		"copia": p.c.copia,
		"deixa": func(_ context.Context, id string) error { return p.c.deixa(id) },
	} {
		m.HandleFunc("POST /api/"+name, func(w http.ResponseWriter, r *http.Request) {
			var in struct {
				ID string `json:"id"`
			}
			if llegeix(w, r, maxOrdre, &in) {
				respon(w, okey, do(r.Context(), in.ID))
			}
		})
	}
	return p.tanca(m)
}

// cicle runs the cycle of today and answers with the state. If GitHub cannot
// be read now the organism is there all the same, and avis says why.
func (p *porta) cicle(w http.ResponseWriter, r *http.Request) {
	_, cerr := p.c.cicle(r.Context())
	e, err := p.c.estat()
	if err != nil {
		respon(w, nil, err)
		return
	}
	out := struct {
		Estat
		Avis string `json:"avis,omitempty"`
	}{Estat: e}
	if cerr != nil {
		out.Avis = codi(cerr)
	}
	escriu(w, http.StatusOK, out)
}

// tanca refuses what does not come from the page itself: another Host (DNS
// rebinding) or another site open in the same browser (as cmd/xen-local).
func (p *porta) tanca(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		origin, site := r.Header.Get("Origin"), r.Header.Get("Sec-Fetch-Site")
		if r.Host != p.host || (origin != "" && origin != "http://"+p.host) ||
			(strings.HasPrefix(r.URL.Path, "/api/") && site != "" && site != "same-origin") ||
			(r.Method != http.MethodGet && origin == "") {
			escriu(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		if r.Method == http.MethodPost && r.Header.Get("Content-Type") != "application/json" {
			escriu(w, http.StatusUnsupportedMediaType, map[string]string{"error": "tipus"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

var okey = map[string]bool{"ok": true}

func llegeix(w http.ResponseWriter, r *http.Request, limit int64, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil || dec.More() {
		escriu(w, http.StatusBadRequest, map[string]string{"error": "format"})
		return false
	}
	return true
}

func respon(w http.ResponseWriter, v any, err error) {
	if err != nil {
		status := http.StatusConflict
		if codi(err) == "intern" {
			status = http.StatusInternalServerError
		}
		escriu(w, status, map[string]string{"error": codi(err)})
		return
	}
	escriu(w, http.StatusOK, v)
}

func escriu(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
