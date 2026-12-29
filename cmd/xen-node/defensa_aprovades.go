//go:build !js

package main

// Llista local d'apps d'IA aprovades. Per dispositiu i per workspace.
// Permisos 0600. No s'exporta ni es sincronitza. Res no s'aprova sol.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type appAprovada struct {
	Cami      string   `json:"cami"`
	Nom       string   `json:"nom"`
	Serveis   []string `json:"serveis"`
	AprovatEl string   `json:"aprovat_el"`
}

type registreAppsAprovades struct {
	Versio     int                      `json:"versio"`
	Workspaces map[string][]appAprovada `json:"workspaces"`
}

func (r *registreAppsAprovades) aprovada(ws, cami, servei string) bool {
	if r == nil || cami == "" {
		return false
	}
	if ws == "" {
		ws = "personal"
	}
	for _, a := range r.Workspaces[ws] {
		if a.Cami != cami {
			continue
		}
		if servei == "" {
			return true
		}
		for _, s := range a.Serveis {
			if s == servei {
				return true
			}
		}
	}
	return false
}

func (n *node) carregaAppsAprovades() *registreAppsAprovades {
	f := &registreAppsAprovades{Versio: 1, Workspaces: map[string][]appAprovada{}}
	raw, err := llegeixPrivat(n.casa, fitxerAppsAprovades)
	if err != nil {
		return f
	}
	if len(raw) > maxAppsAprovades {
		return f
	}
	if err := descodificaEstricte(raw, f); err != nil || f.Versio != 1 {
		return &registreAppsAprovades{Versio: 1, Workspaces: map[string][]appAprovada{}}
	}
	if f.Workspaces == nil {
		f.Workspaces = map[string][]appAprovada{}
	}
	return f
}

func (n *node) desaAppsAprovades(f *registreAppsAprovades) error {
	if f.Workspaces == nil {
		f.Workspaces = map[string][]appAprovada{}
	}
	f.Versio = 1
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if len(raw) > maxAppsAprovades {
		return errOrgMassa
	}
	if err := escriuPrivat(n.casa, fitxerAppsAprovades, raw); err != nil {
		return err
	}
	fi, err := os.Lstat(filepath.Join(n.casa, fitxerAppsAprovades))
	if err != nil {
		return err
	}
	if fi.Mode().Perm()&0o077 != 0 && filepath.Separator != '\\' {
		_ = os.Chmod(filepath.Join(n.casa, fitxerAppsAprovades), 0o600)
	}
	return nil
}

func camiAppValid(cami string) bool {
	cami = strings.TrimSpace(cami)
	if cami == "" || len(cami) > 1024 || strings.Contains(cami, "\x00") {
		return false
	}
	if !filepath.IsAbs(cami) {
		return false
	}
	return true
}

func (n *node) aprovaAppIA(cami, nom string, serveis []string) error {
	cami = strings.TrimSpace(cami)
	nom = strings.TrimSpace(nom)
	if !camiAppValid(cami) {
		return errOrgPeticio
	}
	if nom == "" {
		nom = filepath.Base(cami)
	}
	nets := make([]string, 0, len(serveis))
	vist := map[string]bool{}
	for _, s := range serveis {
		s = strings.TrimSpace(s)
		if s == "" || vist[s] {
			continue
		}
		vist[s] = true
		nets = append(nets, s)
	}
	if len(nets) == 0 {
		return errOrgPeticio
	}
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	f := n.carregaAppsAprovades()
	ws := n.workspaceActiuID()
	if ws == "" {
		ws = "personal"
	}
	llista := f.Workspaces[ws]
	trobat := false
	for i, a := range llista {
		if a.Cami == cami {
			llista[i] = appAprovada{Cami: cami, Nom: nom, Serveis: nets, AprovatEl: n.araDefensa().UTC().Format(time.RFC3339)}
			trobat = true
			break
		}
	}
	if !trobat {
		llista = append(llista, appAprovada{Cami: cami, Nom: nom, Serveis: nets, AprovatEl: n.araDefensa().UTC().Format(time.RFC3339)})
	}
	f.Workspaces[ws] = llista
	return n.desaAppsAprovades(f)
}

func (n *node) revocaAppIA(cami string) error {
	cami = strings.TrimSpace(cami)
	if !camiAppValid(cami) {
		return errOrgPeticio
	}
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	f := n.carregaAppsAprovades()
	ws := n.workspaceActiuID()
	if ws == "" {
		ws = "personal"
	}
	llista := f.Workspaces[ws]
	out := llista[:0]
	for _, a := range llista {
		if a.Cami != cami {
			out = append(out, a)
		}
	}
	f.Workspaces[ws] = out
	return n.desaAppsAprovades(f)
}

func (n *node) vistaAppsAprovades() []appAprovada {
	f := n.carregaAppsAprovades()
	ws := n.workspaceActiuID()
	if ws == "" {
		ws = "personal"
	}
	return append([]appAprovada{}, f.Workspaces[ws]...)
}

type registreDefensa struct {
	Versio   int                  `json:"versio"`
	Entrades []entradaRegistreDef `json:"entrades"`
}

type entradaRegistreDef struct {
	Quan   string          `json:"quan"`
	Tipus  string          `json:"tipus"`
	Nivell string          `json:"nivell"`
	Detall json.RawMessage `json:"detall"`
}

type liniaConfig struct {
	Existeix  bool   `json:"existeix"`
	Mida      int64  `json:"mida"`
	Modificat string `json:"modificat"`
}

func (n *node) araDefensa() time.Time {
	if n != nil && n.ara != nil {
		return n.ara()
	}
	return time.Now()
}

func (n *node) desaRegistreDefensa(tipus, nivell string, detall any) {
	rawDet, err := json.Marshal(detall)
	if err != nil {
		return
	}
	reg := n.carregaRegistreDefensa()
	araT := n.araDefensa().UTC()
	tall := araT.Add(-retencioRegistre)
	nets := reg.Entrades[:0]
	for _, e := range reg.Entrades {
		t, err := time.Parse(time.RFC3339, e.Quan)
		if err != nil || t.Before(tall) {
			continue
		}
		nets = append(nets, e)
	}
	nets = append(nets, entradaRegistreDef{Quan: araT.Format(time.RFC3339), Tipus: tipus, Nivell: nivell, Detall: rawDet})
	reg.Entrades = nets
	reg.Versio = 1
	raw, err := json.MarshalIndent(reg, "", "  ")
	if err != nil {
		return
	}
	if len(raw) > maxRegistreDef {
		return
	}
	_ = escriuPrivat(n.casa, fitxerRegistreDef, append(raw, '\n'))
}

func (n *node) carregaRegistreDefensa() *registreDefensa {
	f := &registreDefensa{Versio: 1}
	raw, err := llegeixPrivat(n.casa, fitxerRegistreDef)
	if err != nil {
		return f
	}
	if len(raw) > maxRegistreDef {
		return f
	}
	_ = json.Unmarshal(raw, f)
	if f.Versio != 1 {
		return &registreDefensa{Versio: 1}
	}
	return f
}

func (n *node) darrerDetallDefensa(tipus string) json.RawMessage {
	reg := n.carregaRegistreDefensa()
	for i := len(reg.Entrades) - 1; i >= 0; i-- {
		if reg.Entrades[i].Tipus == tipus {
			return reg.Entrades[i].Detall
		}
	}
	return nil
}

const fitxerLiniaConfig = "defensa-config-base.json"

func (n *node) carregaLiniaConfig() map[string]liniaConfig {
	out := map[string]liniaConfig{}
	raw, err := llegeixPrivat(n.casa, fitxerLiniaConfig)
	if err != nil {
		return out
	}
	_ = json.Unmarshal(raw, &out)
	if out == nil {
		out = map[string]liniaConfig{}
	}
	return out
}

func (n *node) desaLiniaConfig(configs []fitxerConfig) {
	out := map[string]liniaConfig{}
	for _, c := range configs {
		out[c.Cami] = liniaConfig{Existeix: c.Existeix, Mida: c.Mida, Modificat: c.Modificat}
	}
	raw, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return
	}
	_ = escriuPrivat(n.casa, fitxerLiniaConfig, append(raw, '\n'))
}

func fitxerPrivatOK(casa, nom string) error {
	fi, err := os.Lstat(filepath.Join(casa, nom))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return ErrFitxerNoSegur
	}
	return nil
}
