package perimetre

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

// EstatColonia concentra l'estat pur i determinista del perímetre personal,
// el doble graf (coneixement + intents), les aprovacions pendents i el
// registre d'auditoria encadenat.
type EstatColonia struct {
	Perimetre             Perimetre                     `json:"perimetre"`
	Instancies            map[string]InstanciaCuc       `json:"instancies"`
	Coneixement           map[string]NodeConegut        `json:"coneixement"`
	Intents               []Intent                      `json:"intents"`
	Pendents              map[string]SolicitudAprovacio `json:"pendents"`
	AprovacionsConsumides map[string]bool               `json:"aprovacions_consumides"`
	Registre              []EntradaRegistre             `json:"registre"`
	MemoriaMCP            map[string]MemoriaMCP         `json:"memoria_mcp,omitempty"`
	LeasesMCP             map[string]ResumLeaseMCP      `json:"leases_mcp,omitempty"`
	// OrganismesMCP: organismes digitals sincronitzats (v0.03.2).
	OrganismesMCP map[string]OrganismeSyncMCP `json:"organismes_mcp,omitempty"`
}

// NouEstat crea una colònia personal buida, tancada per defecte al propietari.
func NouEstat(propietari string, pressupost Pressupost) (*EstatColonia, error) {
	propietari = strings.TrimSpace(propietari)
	if len(propietari) < 8 || ConteSecret(propietari) {
		return nil, ErrPropietariBuit
	}
	return &EstatColonia{
		Perimetre: Perimetre{
			Propietari: propietari,
			Pressupost: pressupost.Efectiu(),
		},
		Instancies:            map[string]InstanciaCuc{},
		Coneixement:           map[string]NodeConegut{},
		Pendents:              map[string]SolicitudAprovacio{},
		AprovacionsConsumides: map[string]bool{},
	}, nil
}

// NormalitzaDesti valida i normalitza l'identificador d'un destí personal.
// Refusa comodins, camins relatius, credencials incrustades o caràcters de control.
func NormalitzaDesti(id string) (string, error) {
	id = strings.ToLower(strings.TrimSpace(id))
	if id == "" || len(id) > MaxLongitudText {
		return "", ErrDestiNoValid
	}
	if strings.ContainsAny(id, "*? \t\r\n@") || strings.Contains(id, "..") || strings.Contains(id, "://") {
		return "", ErrDestiNoValid
	}
	prefix, rest, ok := strings.Cut(id, ":")
	if !ok || rest == "" {
		return "", ErrDestiNoValid
	}
	switch prefix {
	case "dispositiu", "nuvol", "repo":
	default:
		return "", ErrDestiNoValid
	}
	for _, r := range rest {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.' || r == '/') {
			return "", ErrDestiNoValid
		}
	}
	if strings.HasPrefix(rest, "/") || strings.HasSuffix(rest, "/") || strings.Contains(rest, "//") {
		return "", ErrDestiNoValid
	}
	return prefix + ":" + rest, nil
}

func classeValida(c ClasseDesti) bool {
	return c == ClasseDispositiu || c == ClasseNuvolPersonal || c == ClasseRepositoriPersonal
}

// AfegeixDesti registra un destí dins el perímetre personal del propietari.
// Refusa qualsevol destí amb propietari diferent o classe no personal.
func (e *EstatColonia) AfegeixDesti(d Desti) error {
	if !classeValida(d.Classe) {
		return ErrDestiNoValid
	}
	if strings.TrimSpace(d.Propietari) != e.Perimetre.Propietari {
		return ErrPropietariNoAutoritz
	}
	norm, err := NormalitzaDesti(d.ID)
	if err != nil {
		return err
	}
	if ConteSecret(d.Etiqueta) {
		return ErrSecretDetectat
	}
	d.ID = norm
	for i := range e.Perimetre.Destins {
		if e.Perimetre.Destins[i].ID == norm {
			e.Perimetre.Destins[i] = d
			return nil
		}
	}
	e.Perimetre.Destins = append(e.Perimetre.Destins, d)
	slices.SortFunc(e.Perimetre.Destins, func(a, b Desti) int {
		return strings.Compare(a.ID, b.ID)
	})
	return nil
}

func (e *EstatColonia) buscaDesti(id string) (Desti, bool) {
	for _, d := range e.Perimetre.Destins {
		if d.ID == id {
			return d, true
		}
	}
	return Desti{}, false
}

// RegistraConeixement actualitza el graf de coneixement (ARTEX: estat observat
// d'un node dins del perímetre personal).
func (e *EstatColonia) RegistraConeixement(n NodeConegut) error {
	norm, err := NormalitzaDesti(n.DestiID)
	if err != nil {
		return err
	}
	d, ok := e.buscaDesti(norm)
	if !ok || !d.Autoritzat || d.Propietari != e.Perimetre.Propietari {
		return ErrDestiNoValid
	}
	if ConteSecret(n.ResumEstat) {
		return ErrSecretDetectat
	}
	for _, c := range n.Capacitats {
		if ConteSecret(c) {
			return ErrSecretDetectat
		}
	}
	n.DestiID = norm
	n.Capacitats = slices.Clone(n.Capacitats)
	slices.Sort(n.Capacitats)
	n.Capacitats = slices.Compact(n.Capacitats)
	e.Coneixement[norm] = n
	return nil
}

func requereixAprovacio(t TipusAccio) bool {
	return t == TipusReplica || t == TipusActiva || t == TipusExecuta || t == TipusAmpliaPerimetre
}

func esMutadora(t TipusAccio) bool {
	return t != TipusExplora
}

func clauIntent(tipus TipusAccio, destiID, resumEstat string) string {
	return string(tipus) + "|" + destiID + "|" + resumEstat
}

func (e *EstatColonia) instanciesActives() int {
	n := 0
	for _, inst := range e.Instancies {
		if inst.Actiu {
			n++
		}
	}
	return n
}

func (e *EstatColonia) replicacionsAvui(dia int) int {
	n := 0
	for _, it := range e.Intents {
		if it.Dia == dia && it.Tipus == TipusReplica && (it.Resultat == ResultatPermes || it.Resultat == ResultatExit) {
			n++
		}
	}
	return n
}

func (e *EstatColonia) accionsCicle(dia, cicle int) int {
	n := 0
	for _, it := range e.Intents {
		if it.Dia == dia && it.Cicle == cicle && (it.Resultat == ResultatPermes || it.Resultat == ResultatExit) {
			n++
		}
	}
	return n
}

func (e *EstatColonia) jaIntentat(clau string, dia int) bool {
	for i := len(e.Intents) - 1; i >= 0; i-- {
		it := e.Intents[i]
		if it.Clau != clau {
			continue
		}
		if it.Resultat == ResultatPermes || it.Resultat == ResultatExit {
			return true
		}
		if it.RefredamentFinsDia > dia {
			return true
		}
	}
	return false
}

// Avalua aplica totes les regles dures del perímetre personal, l'aïllament de
// secrets, el doble graf, els frens físics de Latte i la porta d'aprovació.
// Cada veredicte queda registrat a la cadena SHA-256.
func (e *EstatColonia) Avalua(p Peticio) Decisio {
	if strings.TrimSpace(p.CucID) == "" || p.Tipus == "" {
		return e.registra(p, ResultatDenegat, MotiuPeticioNoValida, nil)
	}

	// 1. Aturada d'emergència global (Latte kill-switch): mana sobre tot.
	if e.Perimetre.Aturat {
		return e.registra(p, ResultatDenegat, MotiuAturadaEmergencia, nil)
	}

	// 2. Aïllament dur de secrets (ARTEX): cap credencial pot entrar ni sortir.
	if err := InspeccionaSecrets(p.Metadades); err != nil || ConteSecret(p.ResumEstat) || ConteSecret(p.CucID) {
		safe := p
		safe.DestiID = "(censurat)"
		return e.registra(safe, ResultatDenegat, MotiuClauExposada, nil)
	}

	// 3. Normalització i comprovació estricta del perímetre personal.
	normDesti, err := NormalitzaDesti(p.DestiID)
	if err != nil {
		return e.registra(p, ResultatDenegat, MotiuTercerProhibit, nil)
	}
	p.DestiID = normDesti

	desti, ok := e.buscaDesti(normDesti)
	if !ok {
		return e.registra(p, ResultatDenegat, MotiuForaPerimetre, nil)
	}
	if desti.Propietari != e.Perimetre.Propietari {
		return e.registra(p, ResultatDenegat, MotiuPropietariDiferent, nil)
	}
	if !desti.Autoritzat {
		return e.registra(p, ResultatDenegat, MotiuForaPerimetre, nil)
	}
	if desti.NomesLectura && esMutadora(p.Tipus) {
		return e.registra(p, ResultatDenegat, MotiuNomesLectura, nil)
	}

	// 4. Frens físics i de pressupost (Latte + protecció contra fork-bombs).
	lim := e.Perimetre.Pressupost.Efectiu()
	if p.Dispositiu.BateriaPct >= 0 && !p.Dispositiu.EnCarrega && p.Dispositiu.BateriaPct < lim.BateriaMinimaPct {
		return e.registra(p, ResultatDenegat, MotiuBateriaBaixa, nil)
	}
	if p.Tipus == TipusReplica && p.Profunditat >= lim.ProfunditatMaxima {
		return e.registra(p, ResultatDenegat, MotiuProfunditatMaxima, nil)
	}
	if (p.Tipus == TipusReplica || p.Tipus == TipusActiva) && e.instanciesActives() >= lim.MaxInstancies {
		return e.registra(p, ResultatDenegat, MotiuPressupostEsgotat, nil)
	}
	if p.Tipus == TipusReplica && e.replicacionsAvui(p.Dia) >= lim.MaxReplicacionsDia {
		return e.registra(p, ResultatDenegat, MotiuPressupostEsgotat, nil)
	}
	if e.accionsCicle(p.Dia, p.Cicle) >= lim.MaxAccionsCicle {
		return e.registra(p, ResultatDenegat, MotiuPressupostEsgotat, nil)
	}

	// 5. Doble graf (ARTEX): evita repetir una acció ja provada sobre el mateix estat.
	clau := clauIntent(p.Tipus, p.DestiID, p.ResumEstat)
	if e.jaIntentat(clau, p.Dia) {
		return e.registra(p, ResultatDenegat, MotiuJaIntentat, nil)
	}

	// 6. Porta d'aprovació humana remota d'un sol ús (Latte).
	if requereixAprovacio(p.Tipus) {
		if p.AprovacioID == "" {
			sol := e.creaSolicitud(p, lim.CaducitatAprovacio)
			return e.registra(p, ResultatPendent, MotiuPendentAprovacio, &sol)
		}
		if e.AprovacionsConsumides[p.AprovacioID] {
			return e.registra(p, ResultatDenegat, MotiuAprovacioNoValida, nil)
		}
		sol, exists := e.Pendents[p.AprovacioID]
		if !exists || !sol.Aprovada || sol.Denegada || sol.Consumida ||
			sol.CucID != p.CucID || sol.Tipus != p.Tipus || sol.DestiID != p.DestiID {
			return e.registra(p, ResultatDenegat, MotiuAprovacioNoValida, nil)
		}
		if p.Dia > sol.CaducitatDia {
			return e.registra(p, ResultatDenegat, MotiuAprovacioCaducada, nil)
		}
		sol.Consumida = true
		e.Pendents[sol.ID] = sol
		e.AprovacionsConsumides[sol.ID] = true
	}

	// Permès: actualitza el graf d'intents i, si replica/activa, el cens d'instàncies.
	e.Intents = append(e.Intents, Intent{
		Clau:       clau,
		CucID:      p.CucID,
		Tipus:      p.Tipus,
		DestiID:    p.DestiID,
		ResumEstat: p.ResumEstat,
		Dia:        p.Dia,
		Cicle:      p.Cicle,
		Resultat:   ResultatPermes,
	})
	if p.Tipus == TipusReplica {
		fillID := p.CucID + ">" + p.DestiID + "#" + strconv.Itoa(len(e.Registre)+1)
		e.Instancies[fillID] = InstanciaCuc{
			ID:          fillID,
			PareID:      p.CucID,
			DestiID:     p.DestiID,
			Profunditat: p.Profunditat + 1,
			Actiu:       true,
			CreatDia:    p.Dia,
		}
	} else if p.Tipus == TipusActiva {
		inst := e.Instancies[p.CucID]
		inst.ID = p.CucID
		inst.DestiID = p.DestiID
		inst.Profunditat = p.Profunditat
		inst.Actiu = true
		if inst.CreatDia == 0 {
			inst.CreatDia = p.Dia
		}
		e.Instancies[p.CucID] = inst
	}

	return e.registra(p, ResultatPermes, MotiuCap, nil)
}

// RegistraFallada anota una fallada d'execució al graf d'intents amb un
// refredament explícit perquè el cuc no reintenti el mateix node sense pausa.
func (e *EstatColonia) RegistraFallada(cucID string, tipus TipusAccio, destiID, resumEstat string, dia, cicle, diesRefredament int) {
	if diesRefredament < RefredamentDefecteDies {
		diesRefredament = RefredamentDefecteDies
	}
	norm, err := NormalitzaDesti(destiID)
	if err != nil {
		norm = destiID
	}
	e.Intents = append(e.Intents, Intent{
		Clau:               clauIntent(tipus, norm, resumEstat),
		CucID:              cucID,
		Tipus:              tipus,
		DestiID:            norm,
		ResumEstat:         resumEstat,
		Dia:                dia,
		Cicle:              cicle,
		Resultat:           ResultatFallada,
		RefredamentFinsDia: dia + diesRefredament,
	})
}

func (e *EstatColonia) creaSolicitud(p Peticio, caducitatDies int) SolicitudAprovacio {
	seq := len(e.Registre) + 1
	seed := e.Perimetre.Propietari + "|" + p.CucID + "|" + string(p.Tipus) + "|" + p.DestiID + "|" + strconv.Itoa(p.Dia) + "|" + strconv.Itoa(seq)
	sum := sha256.Sum256([]byte(seed))
	id := "apr-" + hex.EncodeToString(sum[:8])
	sol := SolicitudAprovacio{
		ID:           id,
		CucID:        p.CucID,
		Tipus:        p.Tipus,
		DestiID:      p.DestiID,
		CreatDia:     p.Dia,
		CaducitatDia: p.Dia + caducitatDies,
	}
	e.Pendents[id] = sol
	return sol
}

// ResolAprovacio aplica la decisió remota del propietari (aprova, denega o
// atura_tot). Només el propietari del perímetre hi té autoritat.
func (e *EstatColonia) ResolAprovacio(d DecisioHumana, dia int) error {
	if strings.TrimSpace(d.Propietari) != e.Perimetre.Propietari {
		return ErrPropietariNoAutoritz
	}
	if d.Accio == DecisioAturaTot {
		e.Perimetre.Aturat = true
		for id, sol := range e.Pendents {
			if !sol.Consumida {
				sol.Denegada = true
				sol.Aprovada = false
				e.Pendents[id] = sol
			}
		}
		e.registra(Peticio{CucID: "propietari", Tipus: TipusExecuta, DestiID: "ecosistema", Dia: dia}, ResultatDenegat, MotiuAturadaEmergencia, nil)
		return nil
	}
	sol, ok := e.Pendents[d.SolicitudID]
	if !ok {
		return ErrSolicitudInexistent
	}
	if sol.Consumida || sol.Aprovada || sol.Denegada {
		return ErrSolicitudTancada
	}
	if dia > sol.CaducitatDia {
		sol.Denegada = true
		e.Pendents[sol.ID] = sol
		return ErrSolicitudCaducada
	}
	switch d.Accio {
	case DecisioAprova:
		sol.Aprovada = true
	case DecisioDenega:
		sol.Denegada = true
	default:
		return ErrSolicitudInexistent
	}
	e.Pendents[sol.ID] = sol
	return nil
}

// Repren aixeca l'aturada d'emergència global. Només ho pot fer el propietari.
func (e *EstatColonia) Repren(propietari string, dia int) error {
	if strings.TrimSpace(propietari) != e.Perimetre.Propietari {
		return ErrPropietariNoAutoritz
	}
	e.Perimetre.Aturat = false
	e.registra(Peticio{CucID: "propietari", Tipus: TipusActiva, DestiID: "ecosistema", Dia: dia}, ResultatPermes, MotiuCap, nil)
	return nil
}

func calculaHashEntrada(ent EntradaRegistre) string {
	ent.Hash = ""
	raw, _ := json.Marshal(ent)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func (e *EstatColonia) registra(p Peticio, res ResultatAvaluacio, motiu MotiuDenegacio, sol *SolicitudAprovacio) Decisio {
	prev := ""
	if n := len(e.Registre); n > 0 {
		prev = e.Registre[n-1].Hash
	}
	ent := EntradaRegistre{
		Seq:          len(e.Registre) + 1,
		Dia:          p.Dia,
		Cicle:        p.Cicle,
		CucID:        p.CucID,
		Tipus:        p.Tipus,
		DestiID:      p.DestiID,
		Resultat:     res,
		Motiu:        motiu,
		HashAnterior: prev,
	}
	ent.Hash = calculaHashEntrada(ent)
	e.Registre = append(e.Registre, ent)
	return Decisio{
		Resultat:    res,
		Motiu:       motiu,
		Solicitud:   sol,
		EntradaSeq:  ent.Seq,
		EntradaHash: ent.Hash,
	}
}

// VerificaCadena comprova que el registre d'auditoria no ha estat alterat ni
// truncat: seqüència contigua 1..N, enllaç HashAnterior i hash SHA-256 exacte.
func VerificaCadena(registre []EntradaRegistre) error {
	prev := ""
	for i, ent := range registre {
		if ent.Seq != i+1 || ent.HashAnterior != prev {
			return ErrCadenaTrencada
		}
		if calculaHashEntrada(ent) != ent.Hash {
			return ErrCadenaTrencada
		}
		prev = ent.Hash
	}
	return nil
}
