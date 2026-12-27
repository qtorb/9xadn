//go:build !js

package main

// v0.04.3: el panell nou, a "/". El d'abans es continua servint, sense
// canvis, a "/tecnic". Tot surt del binari: pàgina, estils, codi i lletra.

import (
	"embed"
	"net/http"

	"github.com/qtorb/9xadn/web"
)

//go:embed panell/nou
var panellNouFS embed.FS

const (
	tipusCSS = "text/css; charset=utf-8"
	tipusJS  = "text/javascript; charset=utf-8"
)

// fitxersPanellNou: nom servit a /nou/ i tipus.
var fitxersPanellNou = map[string]string{
	"tokens.css":         tipusCSS,
	"estil.css":          tipusCSS,
	"afegits.css":        tipusCSS,
	"textos.js":          tipusJS,
	"textos_pendents.js": tipusJS,
	"organisme.js":       tipusJS,
	"acces.js":           tipusJS,
	"app.js":             tipusJS,
}

func (p *panell) registraPanellNou(m *http.ServeMux) {
	serveix := func(ruta, tipus string, raw []byte, err error) {
		if err != nil {
			panic(err) // incrustat
		}
		m.HandleFunc("GET "+ruta, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", tipus)
			_, _ = w.Write(raw)
		})
	}
	raw, err := panellNouFS.ReadFile("panell/nou/index.html")
	serveix("/{$}", "text/html; charset=utf-8", raw, err)
	for nom, tipus := range fitxersPanellNou {
		raw, err := panellNouFS.ReadFile("panell/nou/" + nom)
		serveix("/nou/"+nom, tipus, raw, err)
	}
	raw, err = web.Lletra.ReadFile("xen/inter-tight.woff2")
	serveix("/nou/inter-tight.woff2", "font/woff2", raw, err)
	raw, err = web.Lletra.ReadFile("xen/inter-tight.OFL.txt")
	serveix("/nou/inter-tight.OFL.txt", "text/plain; charset=utf-8", raw, err)
}
