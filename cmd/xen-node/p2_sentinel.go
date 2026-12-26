//go:build !js

package main

// v0.04.0: comportament real de Personal Sentinel sobre l'òrgan de fitxers
// locals. Si hi ha un organisme sentinella (vigila_carpetes_i_secrets):
//
//   - si tots els sentinelles estan pausats o hibernats, no es proposa ni
//     s'executa cap còpia de carpetes;
//   - abans de proposar o copiar un fitxer de text vigilat (≤ 256 KiB), es
//     mira si conté un secret real (perimetre.ConteSecret); si en conté, es
//     bloquegen les propostes i còpies i queda una alerta al Coverage Ledger
//     (secret_detectat), en lloc de copiar un secret filtrat.

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/qtorb/9xadn/adapter/fitxers"
	"github.com/qtorb/9xadn/perimetre"
)

const maxFitxerSentinel = 256 << 10

// estatSentinel torna si hi ha un sentinella actiu i si tots estan aturats.
func (n *node) estatSentinel() (id string, hiha, aturat bool) {
	reg, err := n.carregaOrganismes()
	if err != nil {
		return "", false, false
	}
	primer := ""
	totsAturats := true
	for _, o := range reg.Organismes {
		if !o.vigilaCarpetesISecrets() {
			continue
		}
		hiha = true
		if primer == "" {
			primer = o.ID
		}
		if o.Estat == estatOrgActiu {
			totsAturats = false
			if id == "" {
				id = o.ID
			}
		}
	}
	if id == "" {
		id = primer
	}
	return id, hiha, hiha && totsAturats
}

// fitxerAmbSecret llegeix un fitxer regular de la carpeta vigilada sense
// seguir enllaços i diu si és text (≤ 256 KiB) amb un secret real.
func fitxerAmbSecret(root *os.Root, rel string) bool {
	if !fitxers.RutaSegura(rel) {
		return false
	}
	fi, err := root.Lstat(rel)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxFitxerSentinel {
		return false
	}
	f, err := root.Open(rel)
	if err != nil {
		return false
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxFitxerSentinel+1))
	if err != nil || len(raw) > maxFitxerSentinel {
		return false
	}
	if bytes.IndexByte(raw, 0) >= 0 || !utf8.Valid(raw) {
		return false // binari: no és un fitxer de text
	}
	return perimetre.ConteSecret(string(raw))
}

// alertaSecretSentinel anota l'alerta al Coverage Ledger, sense repetir la
// mateixa alerta consecutiva (cada pols tornaria a detectar-la).
func (n *node) alertaSecretSentinel(orgID string, rutes []string, que string) {
	detall := que + ": " + strings.Join(rutes[:min(len(rutes), 5)], ", ")
	if f, err := n.carregaHarness(); err == nil && len(f.Decisions) > 0 {
		u := f.Decisions[len(f.Decisions)-1]
		if u.Regla == reglaSecret && u.Eina == "fitxers_locals" && u.Detall == netejaDetallLedger(detall) {
			return
		}
	}
	n.anotaDecisio(decisioHarness{OrganismeID: orgID, Eina: "fitxers_locals", Resultat: resDenegat, Regla: reglaSecret, Detall: detall, Evidencies: rutes[:min(len(rutes), maxEvidencies)]}, false)
}

// secretsEnFitxers torna les rutes relatives dels fitxers amb secrets.
func secretsEnFitxers(origen string, rutes []string) []string {
	root, err := os.OpenRoot(origen)
	if err != nil {
		return nil
	}
	defer root.Close()
	out := []string{}
	for _, r := range rutes {
		if fitxerAmbSecret(root, filepath.FromSlash(r)) {
			out = append(out, r)
		}
	}
	return out
}
