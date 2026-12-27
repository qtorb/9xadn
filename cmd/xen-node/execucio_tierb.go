//go:build !js

package main

// v0.04.4 PR 2: accions Tier B amb aprovació (aplica_nota, exporta_artefacte).
// El model proposa; el harness valida, desa la càrrega canònica i només
// executa dins POST /api/aprova, després del sí del propietari.

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/qtorb/9xadn/adapter/mcp"
	"github.com/qtorb/9xadn/perimetre"
)

const (
	fitxerExecucions     = "execucions.json"
	maxExecucionsBytes   = 4 << 20
	maxPayloadExec       = 64 << 10
	maxExecucionsDesades = 500
	estatProposada       = "proposada"
	estatEnCurs          = "en_curs"
	estatFeta            = "feta"
	estatFallida         = "fallida"
	estatObsoleta        = "obsoleta"
	estatInterrompuda    = "fallida_interrompuda"
	errExecucio          = "execucio_no_permesa"
	errAccioExec         = "accio_desconeguda"
	errFormula           = "formula_csv"
)

type prepExecucio struct {
	AccioID     string
	Tipus       string
	Format      string
	Payload     json.RawMessage
	SHA256      string
	ResumEfecte string
}

type resultatExecucio struct {
	Fitxer string `json:"fitxer,omitempty"`
	Clau   string `json:"clau,omitempty"`
	Versio int    `json:"versio,omitempty"`
}

type registreExecucio struct {
	Solicitud   string            `json:"solicitud"`
	OrganismeID string            `json:"organisme_id"`
	AccioID     string            `json:"accio_id"`
	Tipus       string            `json:"tipus"`
	Format      string            `json:"format,omitempty"`
	Payload     json.RawMessage   `json:"payload"`
	SHA256      string            `json:"sha256"`
	ResumEfecte string            `json:"resum_efecte"`
	Estat       string            `json:"estat"`
	Resultat    *resultatExecucio `json:"resultat,omitempty"`
	Error       string            `json:"error,omitempty"`
	Creada      string            `json:"creada"`
	Executada   string            `json:"executada,omitempty"`
}

type fitxerExecucionsJSON struct {
	Versio     int                          `json:"versio"`
	Execucions map[string]*registreExecucio `json:"execucions"`
}

type paramsAplicaNota struct {
	Clau       string `json:"clau"`
	ValorNou   string `json:"valor_nou"`
	VersioBase int    `json:"versio_base"`
	SHA256Base string `json:"sha256_base"`
}

func estatExecTerminal(s string) bool {
	switch s {
	case estatFeta, estatFallida, estatObsoleta, estatInterrompuda:
		return true
	}
	return false
}

func (n *node) carregaExecucions() (*fitxerExecucionsJSON, error) {
	f := &fitxerExecucionsJSON{Versio: 1, Execucions: map[string]*registreExecucio{}}
	raw, err := llegeixPrivat(n.casa, fitxerExecucions)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) > maxExecucionsBytes {
		return nil, ErrFitxerNoSegur
	}
	if err := descodificaEstricte(raw, f); err != nil || f.Versio != 1 {
		return nil, ErrFitxerNoSegur
	}
	if f.Execucions == nil {
		f.Execucions = map[string]*registreExecucio{}
	}
	return f, nil
}

func (n *node) desaExecucions(f *fitxerExecucionsJSON) error {
	if f.Execucions == nil {
		f.Execucions = map[string]*registreExecucio{}
	}
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if len(raw) > maxExecucionsBytes {
		return errOrgMassa
	}
	return escriuPrivat(n.casa, fitxerExecucions, raw)
}

func (n *node) recuperaExecucionsInterrompudes() {
	deixa, err := n.pany()
	if err != nil {
		return
	}
	defer deixa()
	f, err := n.carregaExecucions()
	if err != nil {
		return
	}
	canvi := false
	for _, r := range f.Execucions {
		if r != nil && r.Estat == estatEnCurs {
			r.Estat = estatInterrompuda
			r.Error = "execucio_interrompuda"
			r.Executada = ara(n.ara())
			canvi = true
		}
	}
	if canvi {
		_ = n.desaExecucions(f)
	}
}

func (p *portaMCP) preparaExecucioProposta(org organisme, accioID string, params json.RawMessage) (*prepExecucio, *mcp.Result) {
	accioID = strings.TrimSpace(accioID)
	if !idExecucioValid(accioID) || len(params) == 0 || string(params) == "null" {
		r := fallada(errArguments, "cal execucio.accio i execucio.parametres vàlids")
		return nil, &r
	}
	if org.Execucio == nil || !p.n.execucioActiva(org.ID) {
		r := fallada(errCapacitatsInactives, "les capacitats d'execució d'aquest organisme estan inactives: el propietari les ha d'activar des del panell de 9xADN")
		return nil, &r
	}
	acc := trobaAccioExec(org.Execucio, accioID)
	if acc == nil {
		r := fallada(errAccioExec, "acció d'execució desconeguda")
		return nil, &r
	}
	canon, err := jsonCanonic(params)
	if err != nil {
		r := fallada(errArguments, "parametres no són JSON vàlid")
		return nil, &r
	}
	if len(canon) > maxPayloadExec {
		r := fallada(errArguments, "la càrrega canònica supera 64 KiB")
		return nil, &r
	}
	if jsonTeSecret(canon) {
		r := fallada(errSecret, "els paràmetres no poden contenir secrets, tokens ni claus")
		return nil, &r
	}
	prep := &prepExecucio{AccioID: acc.ID, Tipus: acc.Tipus, Format: acc.Format, Payload: canon, SHA256: sha256Hex(canon)}
	switch acc.Tipus {
	case tipusAplicaNota:
		resum, ref := validaParamsAplicaNota(canon)
		if ref != nil {
			return nil, ref
		}
		prep.ResumEfecte = resum
	case tipusExportaArtef:
		resum, ref := validaParamsExport(acc.Format, canon)
		if ref != nil {
			return nil, ref
		}
		prep.ResumEfecte = resum
	default:
		r := fallada(errAccioExec, "tipus d'acció no executable")
		return nil, &r
	}
	return prep, nil
}

func validaParamsAplicaNota(canon []byte) (string, *mcp.Result) {
	var in paramsAplicaNota
	if err := descodificaEstricte(canon, &in); err != nil {
		r := fallada(errArguments, "aplica_nota exigeix clau, valor_nou, versio_base i sha256_base")
		return "", &r
	}
	in.Clau = strings.TrimSpace(in.Clau)
	if !textValid(in.Clau, maxClauMemoria, false) || !textValid(in.ValorNou, maxValorMemoria, true) || in.VersioBase < 1 {
		r := fallada(errArguments, "paràmetres d'aplica_nota no vàlids")
		return "", &r
	}
	if len(in.SHA256Base) != 64 {
		r := fallada(errArguments, "sha256_base ha de ser un SHA-256 hexadecimal")
		return "", &r
	}
	if _, err := hex.DecodeString(in.SHA256Base); err != nil || in.SHA256Base != strings.ToLower(in.SHA256Base) {
		r := fallada(errArguments, "sha256_base ha de ser un SHA-256 hexadecimal")
		return "", &r
	}
	if teSecret(in.Clau, in.ValorNou) {
		r := fallada(errSecret, "els paràmetres no poden contenir secrets, tokens ni claus")
		return "", &r
	}
	return "Actualitzarà la nota «" + in.Clau + "» (versió base " + fmt.Sprint(in.VersioBase) + ").", nil
}

func validaParamsExport(format string, canon []byte) (string, *mcp.Result) {
	if format == formatJSONEvidencia {
		var in paramsJSONEv
		if err := descodificaEstricte(canon, &in); err != nil || len(in.Evidencia) == 0 || string(in.Evidencia) == "null" {
			r := fallada(errArguments, "json_evidencia exigeix titol i evidencia")
			return "", &r
		}
		if in.Titol != "" && !textValid(in.Titol, maxTitolEvidencia, true) {
			r := fallada(errArguments, "titol no vàlid")
			return "", &r
		}
		var v any
		if err := json.Unmarshal(in.Evidencia, &v); err != nil {
			r := fallada(errArguments, "evidencia no és JSON vàlid")
			return "", &r
		}
		switch v.(type) {
		case map[string]any, []any:
		default:
			r := fallada(errArguments, "evidencia ha de ser un objecte o una llista")
			return "", &r
		}
		if jsonTeSecret(in.Evidencia) || teSecret(in.Titol) {
			r := fallada(errSecret, "els paràmetres no poden contenir secrets, tokens ni claus")
			return "", &r
		}
		return "Exportarà una evidència JSON a un fitxer local.", nil
	}
	var in paramsExport
	if err := descodificaEstricte(canon, &in); err != nil || len(in.Files) == 0 {
		r := fallada(errArguments, "exporta_artefacte exigeix files")
		return "", &r
	}
	_, resum, err := validaFilesExport(format, in.Files)
	if err != nil {
		if errors.Is(err, errFormulaCSV) {
			r := fallada(errFormula, "una cel·la CSV comença per un disparador de fórmula (= + - @ tabulador o retorn); s'ha refusat per no corrompre el valor")
			return "", &r
		}
		r := fallada(errArguments, "files d'exportació no vàlides per a aquest format")
		return "", &r
	}
	return resum, nil
}

func (n *node) desaExecucioProposada(solicitud, orgID string, prep *prepExecucio) error {
	f, err := n.carregaExecucions()
	if err != nil {
		return err
	}
	if len(f.Execucions) >= maxExecucionsDesades {
		for k, r := range f.Execucions {
			if r != nil && estatExecTerminal(r.Estat) {
				delete(f.Execucions, k)
				if len(f.Execucions) < maxExecucionsDesades {
					break
				}
			}
		}
	}
	f.Execucions[solicitud] = &registreExecucio{
		Solicitud: solicitud, OrganismeID: orgID, AccioID: prep.AccioID, Tipus: prep.Tipus, Format: prep.Format,
		Payload: prep.Payload, SHA256: prep.SHA256, ResumEfecte: prep.ResumEfecte, Estat: estatProposada, Creada: ara(n.ara()),
	}
	return n.desaExecucions(f)
}

func vistaExecucioPublica(r *registreExecucio, ambParams bool) map[string]any {
	if r == nil {
		return nil
	}
	v := map[string]any{"estat": r.Estat, "tipus": r.Tipus, "sha256": r.SHA256}
	if r.ResumEfecte != "" {
		v["resum_efecte"] = r.ResumEfecte
	}
	if r.Error != "" {
		v["error"] = r.Error
	} else {
		v["error"] = nil
	}
	if r.Resultat != nil {
		v["resultat"] = r.Resultat
	} else {
		v["resultat"] = nil
	}
	if ambParams && len(r.Payload) > 0 {
		var p any
		if json.Unmarshal(r.Payload, &p) == nil {
			v["parametres"] = p
		}
	}
	return v
}

func (n *node) vistaExecucioMCP(solicitud string) map[string]any {
	f, err := n.carregaExecucions()
	if err != nil {
		return nil
	}
	return vistaExecucioPublica(f.Execucions[solicitud], false)
}

func (n *node) vistaExecucioPanell(solicitud string) map[string]any {
	f, err := n.carregaExecucions()
	if err != nil {
		return nil
	}
	r := f.Execucions[solicitud]
	v := vistaExecucioPublica(r, true)
	n.afegeixVistaPanellExec(v, r)
	return v
}

func (n *node) coloniaAturada(ctx context.Context, dirBustia string) (bool, error) {
	b, e, err := n.obreBustia(ctx, dirBustia)
	if err != nil {
		return true, err
	}
	defer b.Tanca()
	if e.Perimetre.Aturat {
		return true, nil
	}
	l, err := n.carregaLocal()
	if err != nil {
		return true, err
	}
	noves, err := n.ordresNoves(ctx, b, l)
	if err != nil {
		return true, err
	}
	return len(noves) > 0, nil
}

func (n *node) solicitudAprovada(ctx context.Context, dirBustia, solicitud string) bool {
	b, e, err := n.obreBustia(ctx, dirBustia)
	if err != nil {
		return false
	}
	defer b.Tanca()
	s, ok := e.Pendents[solicitud]
	return ok && s.Aprovada && !s.Denegada
}

// execucioDespresAprova executa (o torna l'estat) d'una acció Tier B.
// reintent=true: n.aprova ja havia fallat perquè la sol·licitud era tancada.
func (n *node) execucioDespresAprova(ctx context.Context, dirBustia, solicitud string, reintent bool) (map[string]any, bool) {
	f, err := n.carregaExecucions()
	if err != nil {
		return nil, false
	}
	r := f.Execucions[solicitud]
	if r == nil {
		return nil, false
	}
	if reintent && !n.solicitudAprovada(ctx, dirBustia, solicitud) {
		return nil, false
	}
	if estatExecTerminal(r.Estat) || r.Estat == estatEnCurs {
		v := vistaExecucioPublica(r, false)
		n.afegeixCamiExport(v, r)
		return v, true
	}
	vista := n.executaAccioAprovada(ctx, dirBustia, solicitud)
	if vista == nil {
		v := vistaExecucioPublica(r, false)
		n.afegeixCamiExport(v, r)
		return v, true
	}
	return vista, true
}

func (n *node) marcaExecucio(solicitud, estat, errMsg string, res *resultatExecucio) *registreExecucio {
	f, err := n.carregaExecucions()
	if err != nil {
		return nil
	}
	r := f.Execucions[solicitud]
	if r == nil {
		return nil
	}
	r.Estat = estat
	r.Error = errMsg
	r.Resultat = res
	r.Executada = ara(n.ara())
	_ = n.desaExecucions(f)
	return r
}

func (n *node) anotaExecucioHarness(r *registreExecucio, resultat, regla, detall string) {
	n.anotaDecisio(decisioHarness{OrganismeID: r.OrganismeID, Eina: "execucio_tier_b", Resultat: resultat, Regla: regla, Detall: detall}, false)
}

func (n *node) anotaCadenaExecucio(ctx context.Context, dirBustia string, ok bool) {
	b, e, err := n.obreBustia(ctx, dirBustia)
	if err != nil {
		return
	}
	defer b.Tanca()
	l, err := n.carregaLocal()
	if err != nil {
		return
	}
	res := perimetre.ResultatExit
	if !ok {
		res = perimetre.ResultatDenegat
	}
	anotaCadena(e, perimetre.TipusExecuta, n.cfg.Node, res, dia(n.ara()), l.Cicle)
	_ = b.Desa(ctx, e)
}

func (n *node) executaAccioAprovada(ctx context.Context, dirBustia, solicitud string) map[string]any {
	deixa, err := n.pany()
	if err != nil {
		return nil
	}
	defer deixa()

	f, err := n.carregaExecucions()
	if err != nil {
		return nil
	}
	r := f.Execucions[solicitud]
	if r == nil {
		return nil
	}
	if estatExecTerminal(r.Estat) || r.Estat == estatEnCurs {
		return vistaExecucioPublica(r, false)
	}

	aturat, err := n.coloniaAturada(ctx, dirBustia)
	if err != nil || aturat {
		// Es deixa proposada: després de reprendre, un reintent pot executar.
		return vistaExecucioPublica(r, false)
	}
	if !n.solicitudAprovada(ctx, dirBustia, solicitud) {
		r2 := n.marcaExecucio(solicitud, estatFallida, "no_aprovada", nil)
		n.anotaExecucioHarness(r, resDenegat, "no_aprovada", "solicitud="+solicitud)
		n.anotaCadenaExecucio(ctx, dirBustia, false)
		return vistaExecucioPublica(r2, false)
	}

	reg, err := n.carregaOrganismes()
	if err != nil {
		r2 := n.marcaExecucio(solicitud, estatFallida, "estat_no_disponible", nil)
		return vistaExecucioPublica(r2, false)
	}
	org := trobaOrganisme(reg, r.OrganismeID)
	if org == nil || org.Estat != estatOrgActiu {
		r2 := n.marcaExecucio(solicitud, estatFallida, errOrganismeAturat, nil)
		n.anotaExecucioHarness(r, resDenegat, reglaOrgNoActiu, "solicitud="+solicitud)
		n.anotaCadenaExecucio(ctx, dirBustia, false)
		return vistaExecucioPublica(r2, false)
	}
	if org.Execucio == nil || !n.execucioActiva(org.ID) {
		r2 := n.marcaExecucio(solicitud, estatFallida, errCapacitatsInactives, nil)
		n.anotaExecucioHarness(r, resDenegat, errCapacitatsInactives, "solicitud="+solicitud)
		n.anotaCadenaExecucio(ctx, dirBustia, false)
		return vistaExecucioPublica(r2, false)
	}
	acc := trobaAccioExec(org.Execucio, r.AccioID)
	if acc == nil || acc.Tipus != r.Tipus {
		r2 := n.marcaExecucio(solicitud, estatFallida, errAccioExec, nil)
		n.anotaExecucioHarness(r, resDenegat, errAccioExec, "solicitud="+solicitud)
		n.anotaCadenaExecucio(ctx, dirBustia, false)
		return vistaExecucioPublica(r2, false)
	}

	canon, err := jsonCanonic(r.Payload)
	if err != nil || sha256Hex(canon) != r.SHA256 {
		r2 := n.marcaExecucio(solicitud, estatFallida, "sha256_no_coincideix", nil)
		n.anotaExecucioHarness(r, resDenegat, "sha256_no_coincideix", "solicitud="+solicitud)
		n.anotaCadenaExecucio(ctx, dirBustia, false)
		return vistaExecucioPublica(r2, false)
	}

	r.Estat = estatEnCurs
	r.Payload = canon
	if err := n.desaExecucions(f); err != nil {
		return vistaExecucioPublica(r, false)
	}

	var res *resultatExecucio
	var estat, errMsg string
	switch r.Tipus {
	case tipusAplicaNota:
		res, estat, errMsg = n.executaAplicaNota(org, r)
	case tipusExportaArtef:
		res, estat, errMsg = n.executaExporta(org, r)
	default:
		estat, errMsg = estatFallida, errAccioExec
	}
	r2 := n.marcaExecucio(solicitud, estat, errMsg, res)
	ok := estat == estatFeta
	regla := reglaOK
	out := resPermes
	if !ok {
		regla = errMsg
		if regla == "" {
			regla = estat
		}
		out = resDenegat
	}
	detall := "tipus=" + r.Tipus + " sha256=" + r.SHA256
	if res != nil && res.Fitxer != "" {
		detall += " fitxer=" + res.Fitxer
	}
	if res != nil && res.Clau != "" {
		detall += " clau=" + res.Clau
	}
	n.anotaExecucioHarness(r, out, regla, detall)
	n.anotaCadenaExecucio(ctx, dirBustia, ok)
	v := vistaExecucioPublica(r2, false)
	n.afegeixCamiExport(v, r2)
	return v
}

func (n *node) executaAplicaNota(org *organisme, r *registreExecucio) (*resultatExecucio, string, string) {
	var in paramsAplicaNota
	if err := descodificaEstricte(r.Payload, &in); err != nil {
		return nil, estatFallida, errArguments
	}
	in.Clau = strings.TrimSpace(in.Clau)
	if teSecret(in.Clau, in.ValorNou) {
		return nil, estatFallida, errSecret
	}
	p := &portaMCP{n: n, ambit: org.ID}
	m, err := p.carregaMemoria()
	if err != nil {
		return nil, estatFallida, errNoDisponible
	}
	prev, ok := m.Entrades[in.Clau]
	if !ok {
		return nil, estatFallida, errNoTrobat
	}
	sum := sha256Hex([]byte(prev.Valor))
	if prev.Versio != in.VersioBase || prev.SHA256 != in.SHA256Base || sum != in.SHA256Base {
		return nil, estatObsoleta, "obsoleta"
	}
	if org.vigilaContradiccions() {
		if ref := p.contradiccioGuardian(m, prev, in.Clau, in.ValorNou, nil); ref != nil {
			return nil, estatFallida, errContradiccio
		}
	}
	ambitAbans := n.ambitHist
	n.ambitHist = org.ID
	n.afegeixVersio(prev, motiuActualitzada)
	n.ambitHist = ambitAbans

	nova := prev
	nova.Valor = in.ValorNou
	nova.SHA256 = sha256Hex([]byte(in.ValorNou))
	nova.Versio = prev.Versio + 1
	nova.Autor = autorHuma
	nova.ViaAprovacio = r.Solicitud
	nova.NodeOrigen = n.cfg.Node
	nova.Actualitzat = ara(n.ara())
	nova.NomesLectura = prev.NomesLectura
	m.Entrades[in.Clau] = nova
	if err := desaJSON(n.casa, fitxerMemoriaDe(org.ID, "memoria"), m); err != nil {
		return nil, estatFallida, errNoDisponible
	}
	return &resultatExecucio{Clau: in.Clau, Versio: nova.Versio}, estatFeta, ""
}

func (n *node) executaExporta(org *organisme, r *registreExecucio) (*resultatExecucio, string, string) {
	var contingut []byte
	var err error
	if r.Format == formatJSONEvidencia {
		var in paramsJSONEv
		if err := descodificaEstricte(r.Payload, &in); err != nil {
			return nil, estatFallida, errArguments
		}
		canonEv, err2 := jsonCanonic(in.Evidencia)
		if err2 != nil {
			return nil, estatFallida, errArguments
		}
		envol := map[string]any{}
		if in.Titol != "" {
			envol["titol"] = in.Titol
		}
		var ev any
		_ = json.Unmarshal(canonEv, &ev)
		envol["evidencia"] = ev
		raw, _ := json.Marshal(envol)
		contingut, err = jsonCanonic(raw)
		if err != nil {
			return nil, estatFallida, errArguments
		}
		contingut = append(contingut, '\n')
	} else {
		var in paramsExport
		if err := descodificaEstricte(r.Payload, &in); err != nil {
			return nil, estatFallida, errArguments
		}
		files, _, errV := validaFilesExport(r.Format, in.Files)
		if errV != nil {
			if errors.Is(errV, errFormulaCSV) {
				return nil, estatFallida, errFormula
			}
			return nil, estatFallida, errArguments
		}
		contingut, err = csvDeFiles(r.Format, files)
		if err != nil {
			return nil, estatFallida, errNoDisponible
		}
	}
	if !utf8.Valid(contingut) && r.Format == formatJSONEvidencia {
		return nil, estatFallida, errArguments
	}
	rel, err := n.escriuExport(org.ID, r.AccioID, r.Solicitud, r.Format, contingut)
	if err != nil {
		return nil, estatFallida, errNoDisponible
	}
	return &resultatExecucio{Fitxer: rel}, estatFeta, ""
}
