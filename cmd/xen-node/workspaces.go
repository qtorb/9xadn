//go:build !js

package main

// v0.04.9: espais de treball (workspaces) locals. Cada organisme pertany a
// un workspace_id. Els organismes sense workspace_id (v0.04.8 i anteriors)
// pertanyen a l'espai per defecte "personal" / "Personal": migració
// compatible, sense trencar el registre existent.
//
// El registre viu a workspaces.json (0600, escriptura atòmica). L'API del
// panell passa pel mateix middleware que la resta de /api/*.

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"unicode/utf8"
)

const (
	fitxerWorkspaces     = "workspaces.json"
	versioWorkspaces     = 1
	workspacePersonal    = "personal"
	nomWorkspacePersonal = "Personal"
	maxWorkspaces        = 32
	maxNomWorkspace      = 80
	maxDescWorkspace     = 280
	maxFitxerWorkspaces  = 64 << 10
)

var (
	errWsPeticio  = errors.New("petició no vàlida")
	errWsNoHi     = errors.New("aquest espai de treball ja no existeix")
	errWsPersonal = errors.New("l'espai Personal no es pot esborrar")
	errWsNoBuit   = errors.New("aquest espai de treball encara té organismes")
	errWsMassa    = errors.New("ja hi ha el màxim d'espais de treball")
	errWsSecret   = errors.New("un espai de treball no pot contenir secrets, tokens ni claus")
)

type workspace struct {
	ID         string `json:"id"`
	Nom        string `json:"nom"`
	Descripcio string `json:"descripcio"`
	CreatEl    string `json:"creat_el"`
}

type registreWorkspaces struct {
	Versio     int         `json:"versio"`
	ActiuID    string      `json:"actiu_id"`
	Workspaces []workspace `json:"workspaces"`
}

func workspaceIDValid(id string) bool { return slugOrganismeValid(id) }

func textWorkspaceValid(s string, max int, buit bool) bool {
	if !utf8.ValidString(s) || utf8.RuneCountInString(s) > max || (!buit && strings.TrimSpace(s) == "") {
		return false
	}
	if strings.ContainsAny(s, "<>") {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func workspaceDe(o organisme) string {
	if o.WorkspaceID == "" || !workspaceIDValid(o.WorkspaceID) {
		return workspacePersonal
	}
	return o.WorkspaceID
}

func (n *node) registreWorkspacesInicial() *registreWorkspaces {
	return &registreWorkspaces{
		Versio:  versioWorkspaces,
		ActiuID: workspacePersonal,
		Workspaces: []workspace{{
			ID: workspacePersonal, Nom: nomWorkspacePersonal, CreatEl: ara(n.ara()),
		}},
	}
}

func (n *node) carregaWorkspaces() (*registreWorkspaces, error) {
	raw, err := llegeixPrivat(n.casa, fitxerWorkspaces)
	if errors.Is(err, os.ErrNotExist) {
		return n.registreWorkspacesInicial(), nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) > maxFitxerWorkspaces {
		return nil, ErrFitxerNoSegur
	}
	reg := &registreWorkspaces{}
	if err := descodificaEstricte(raw, reg); err != nil || reg.Versio != versioWorkspaces {
		return nil, ErrFitxerNoSegur
	}
	if len(reg.Workspaces) == 0 || len(reg.Workspaces) > maxWorkspaces {
		return nil, ErrFitxerNoSegur
	}
	vist := map[string]bool{}
	tePersonal := false
	for i := range reg.Workspaces {
		w := &reg.Workspaces[i]
		if !workspaceIDValid(w.ID) || vist[w.ID] || !textWorkspaceValid(w.Nom, maxNomWorkspace, false) || !textWorkspaceValid(w.Descripcio, maxDescWorkspace, true) {
			return nil, ErrFitxerNoSegur
		}
		vist[w.ID] = true
		if w.ID == workspacePersonal {
			tePersonal = true
		}
	}
	if !tePersonal {
		ini := n.registreWorkspacesInicial()
		reg.Workspaces = append([]workspace{ini.Workspaces[0]}, reg.Workspaces...)
	}
	if !vist[reg.ActiuID] && reg.ActiuID != workspacePersonal {
		reg.ActiuID = workspacePersonal
	}
	if reg.ActiuID == "" {
		reg.ActiuID = workspacePersonal
	}
	return reg, nil
}

func (n *node) desaWorkspaces(reg *registreWorkspaces) error {
	return desaJSON(n.casa, fitxerWorkspaces, reg)
}

func trobaWorkspace(reg *registreWorkspaces, id string) *workspace {
	for i := range reg.Workspaces {
		if reg.Workspaces[i].ID == id {
			return &reg.Workspaces[i]
		}
	}
	return nil
}

func (n *node) ambPanyWorkspaces(fn func(ws *registreWorkspaces, org *registreOrganismes) error) error {
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	ws, err := n.carregaWorkspaces()
	if err != nil {
		return err
	}
	org, err := n.carregaOrganismes()
	if err != nil {
		return err
	}
	n.normalitzaWorkspaceOrganismes(org)
	if err := fn(ws, org); err != nil {
		return err
	}
	if err := n.desaWorkspaces(ws); err != nil {
		return err
	}
	return n.desaOrganismes(org)
}

func (n *node) normalitzaWorkspaceOrganismes(reg *registreOrganismes) {
	if reg == nil {
		return
	}
	for i := range reg.Organismes {
		if reg.Organismes[i].WorkspaceID == "" || !workspaceIDValid(reg.Organismes[i].WorkspaceID) {
			reg.Organismes[i].WorkspaceID = workspacePersonal
		}
	}
}

func (n *node) vistaWorkspaces() (map[string]any, error) {
	deixa, err := n.pany()
	if err != nil {
		return nil, err
	}
	defer deixa()
	ws, err := n.carregaWorkspaces()
	if err != nil {
		return nil, err
	}
	org, err := n.carregaOrganismes()
	if err != nil {
		return nil, err
	}
	n.normalitzaWorkspaceOrganismes(org)
	comptes := map[string]int{}
	for _, o := range org.Organismes {
		comptes[workspaceDe(o)]++
	}
	llista := make([]map[string]any, 0, len(ws.Workspaces))
	for _, w := range ws.Workspaces {
		llista = append(llista, map[string]any{
			"id": w.ID, "nom": w.Nom, "descripcio": w.Descripcio, "creat_el": w.CreatEl, "organismes": comptes[w.ID],
		})
	}
	return map[string]any{"actiu_id": ws.ActiuID, "workspaces": llista}, nil
}

func (n *node) creaWorkspace(nom, desc string) (string, error) {
	nom, desc = netejaText(nom), netejaText(desc)
	if !textWorkspaceValid(nom, maxNomWorkspace, false) || !textWorkspaceValid(desc, maxDescWorkspace, true) {
		return "", errWsPeticio
	}
	if teSecretOrganisme(nom, desc) {
		return "", errWsSecret
	}
	id := ""
	err := n.ambPanyWorkspaces(func(ws *registreWorkspaces, org *registreOrganismes) error {
		if len(ws.Workspaces) >= maxWorkspaces {
			return errWsMassa
		}
		base := slugDesDeNom(nom)
		if base == "" {
			base = "workspace"
		}
		id = idLliureWorkspace(ws, base)
		ws.Workspaces = append(ws.Workspaces, workspace{ID: id, Nom: nom, Descripcio: desc, CreatEl: ara(n.ara())})
		ws.ActiuID = id
		return nil
	})
	return id, err
}

func idLliureWorkspace(reg *registreWorkspaces, base string) string {
	if trobaWorkspace(reg, base) == nil && base != workspacePersonal {
		return base
	}
	if base == workspacePersonal {
		base = "workspace"
	}
	for i := 2; i < 1000; i++ {
		cand := base
		suf := "-" + itoaPetit(i)
		if len(cand)+len(suf) > 48 {
			cand = cand[:48-len(suf)]
		}
		cand += suf
		if trobaWorkspace(reg, cand) == nil {
			return cand
		}
	}
	return base + "-x"
}

func itoaPetit(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func (n *node) reanomenaWorkspace(id, nom, desc string, teDesc bool) error {
	if !workspaceIDValid(id) {
		return errWsPeticio
	}
	nom = netejaText(nom)
	if nom != "" && !textWorkspaceValid(nom, maxNomWorkspace, false) {
		return errWsPeticio
	}
	if teDesc {
		desc = netejaText(desc)
		if !textWorkspaceValid(desc, maxDescWorkspace, true) {
			return errWsPeticio
		}
	}
	if teSecretOrganisme(nom, desc) {
		return errWsSecret
	}
	return n.ambPanyWorkspaces(func(ws *registreWorkspaces, org *registreOrganismes) error {
		w := trobaWorkspace(ws, id)
		if w == nil {
			return errWsNoHi
		}
		if nom != "" {
			w.Nom = nom
		}
		if teDesc {
			w.Descripcio = desc
		}
		return nil
	})
}

func (n *node) activaWorkspace(id string) error {
	if !workspaceIDValid(id) {
		return errWsPeticio
	}
	return n.ambPanyWorkspaces(func(ws *registreWorkspaces, org *registreOrganismes) error {
		if trobaWorkspace(ws, id) == nil {
			return errWsNoHi
		}
		ws.ActiuID = id
		actiu := trobaOrganisme(org, org.ActiuID)
		if actiu == nil || workspaceDe(*actiu) != id {
			for _, o := range org.Organismes {
				if workspaceDe(o) == id {
					org.ActiuID = o.ID
					break
				}
			}
		}
		return nil
	})
}

func (n *node) esborraWorkspace(id string, confirma bool) error {
	if !workspaceIDValid(id) {
		return errWsPeticio
	}
	if id == workspacePersonal {
		return errWsPersonal
	}
	return n.ambPanyWorkspaces(func(ws *registreWorkspaces, org *registreOrganismes) error {
		if trobaWorkspace(ws, id) == nil {
			return errWsNoHi
		}
		nOrganismes := 0
		for _, o := range org.Organismes {
			if workspaceDe(o) == id {
				nOrganismes++
			}
		}
		if nOrganismes > 0 && !confirma {
			return errWsNoBuit
		}
		if nOrganismes > 0 {
			for i := range org.Organismes {
				if workspaceDe(org.Organismes[i]) == id {
					org.Organismes[i].WorkspaceID = workspacePersonal
				}
			}
		}
		resta := ws.Workspaces[:0]
		for _, w := range ws.Workspaces {
			if w.ID != id {
				resta = append(resta, w)
			}
		}
		ws.Workspaces = resta
		if ws.ActiuID == id {
			ws.ActiuID = workspacePersonal
		}
		return nil
	})
}

func (n *node) mouOrganismeWorkspace(orgID, wsID string) error {
	if !slugOrganismeValid(orgID) || !workspaceIDValid(wsID) {
		return errWsPeticio
	}
	return n.ambPanyWorkspaces(func(ws *registreWorkspaces, org *registreOrganismes) error {
		if trobaWorkspace(ws, wsID) == nil {
			return errWsNoHi
		}
		o := trobaOrganisme(org, orgID)
		if o == nil {
			return errOrgNoHi
		}
		o.WorkspaceID = wsID
		n.marcaCanviOrganisme(o)
		return nil
	})
}

func (n *node) workspaceActiuID() string {
	ws, err := n.carregaWorkspaces()
	if err != nil || ws.ActiuID == "" {
		return workspacePersonal
	}
	return ws.ActiuID
}

func codiErrorWorkspace(err error) (int, string) {
	switch {
	case errors.Is(err, errWsNoHi), errors.Is(err, errOrgNoHi):
		return http.StatusNotFound, "no_trobat"
	case errors.Is(err, errWsPersonal), errors.Is(err, errWsNoBuit), errors.Is(err, errWsMassa):
		return http.StatusConflict, "conflicte"
	case errors.Is(err, errWsSecret), errors.Is(err, errOrgSecret):
		return http.StatusBadRequest, errSecret
	case errors.Is(err, errWsPeticio), errors.Is(err, errOrgPeticio):
		return http.StatusBadRequest, "peticio"
	}
	return http.StatusConflict, "no_disponible"
}

func (p *panell) registraWorkspaces(m *http.ServeMux) {
	m.HandleFunc("GET /api/workspaces", func(w http.ResponseWriter, r *http.Request) {
		res, err := p.n.vistaWorkspaces()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "no s'ha pogut llegir els espais de treball", "codi": "no_disponible"})
			return
		}
		escriuResp(w, http.StatusOK, res)
	})
	m.HandleFunc("POST /api/workspaces", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Nom        string `json:"nom"`
			Descripcio string `json:"descripcio"`
			ActiuID    string `json:"actiu_id"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		if cos.ActiuID != "" && cos.Nom == "" {
			if err := p.n.activaWorkspace(cos.ActiuID); err != nil {
				st, codi := codiErrorWorkspace(err)
				escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
				return
			}
			res, _ := p.n.vistaWorkspaces()
			escriuResp(w, http.StatusOK, res)
			return
		}
		id, err := p.n.creaWorkspace(cos.Nom, cos.Descripcio)
		if err != nil {
			st, codi := codiErrorWorkspace(err)
			if codi == errSecret {
				escriuResp(w, st, respSecretPanell(err, campSecret{"nom", cos.Nom}, campSecret{"descripcio", cos.Descripcio}))
				return
			}
			escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
			return
		}
		res, err := p.n.vistaWorkspaces()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "no s'ha pogut llegir els espais de treball", "codi": "no_disponible"})
			return
		}
		res["id"] = id
		escriuResp(w, http.StatusOK, res)
	})
	m.HandleFunc("PATCH /api/workspaces/{id}", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Nom        *string `json:"nom"`
			Descripcio *string `json:"descripcio"`
			Actiu      *bool   `json:"actiu"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		id := r.PathValue("id")
		if cos.Actiu != nil && *cos.Actiu {
			if err := p.n.activaWorkspace(id); err != nil {
				st, codi := codiErrorWorkspace(err)
				escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
				return
			}
		}
		nom, desc, teDesc := "", "", false
		if cos.Nom != nil {
			nom = *cos.Nom
		}
		if cos.Descripcio != nil {
			desc, teDesc = *cos.Descripcio, true
		}
		if nom != "" || teDesc {
			if err := p.n.reanomenaWorkspace(id, nom, desc, teDesc); err != nil {
				st, codi := codiErrorWorkspace(err)
				if codi == errSecret {
					escriuResp(w, st, respSecretPanell(err, campSecret{"nom", nom}, campSecret{"descripcio", desc}))
					return
				}
				escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
				return
			}
		}
		if cos.Actiu == nil && nom == "" && !teDesc {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "petició no vàlida", "codi": "peticio"})
			return
		}
		res, err := p.n.vistaWorkspaces()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "no s'ha pogut llegir els espais de treball", "codi": "no_disponible"})
			return
		}
		escriuResp(w, http.StatusOK, res)
	})
	m.HandleFunc("DELETE /api/workspaces/{id}", func(w http.ResponseWriter, r *http.Request) {
		confirma := r.URL.Query().Get("confirma") == "1" || r.URL.Query().Get("confirma") == "true"
		if err := p.n.esborraWorkspace(r.PathValue("id"), confirma); err != nil {
			st, codi := codiErrorWorkspace(err)
			escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
			return
		}
		res, err := p.n.vistaWorkspaces()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "no s'ha pogut llegir els espais de treball", "codi": "no_disponible"})
			return
		}
		escriuResp(w, http.StatusOK, res)
	})
	m.HandleFunc("POST /api/organismes/{id}/workspace", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			WorkspaceID string `json:"workspace_id"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		if err := p.n.mouOrganismeWorkspace(r.PathValue("id"), cos.WorkspaceID); err != nil {
			st, codi := codiErrorWorkspace(err)
			escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
			return
		}
		p.responOrganismes(w, nil, nil)
	})
}
