// Package perimetre és el domini pur de contenció dura per als cucs (Xens)
// autorreplicables d'ús estrictament personal dins l'ecosistema digital del
// propietari (dispositius propis i núvol individual).
//
// Recull els aprenentatges positius d'ARTEX i Latte, blindant-ne els punts
// febles a codi (mai a base de prompts):
//   - Perímetre personal explícit i denegació per defecte: cap cuc pot
//     replicar-se ni actuar fora dels destins autoritzats del mateix propietari.
//   - Aïllament dur de secrets: cap càrrega ni metadada d'un cuc pot portar
//     tokens, claus privades o credencials de l'operador.
//   - Memòria en doble graf (ARTEX): separa el graf de coneixement (estat
//     observat de l'ecosistema) del graf d'intents (què ja s'ha provat i
//     refredaments), evitant bucles i feina repetida.
//   - Continuïtat amb frens físics i aprovació humana remota (Latte): límits
//     durs de profunditat, instàncies, pressupost i bateria, porta d'aprovació
//     d'un sol ús amb caducitat, i botó d'aturada d'emergència global.
//   - Registre d'auditoria encadenat amb SHA-256, 100% reproduïble.
//
// Com explore, projectes i model, el paquet és pur: cap I/O, xarxa, rellotge
// ni atzar (verificat per arch_test.go).
package perimetre

import "errors"

// Sostres absoluts de seguretat: no es poden superar ni per configuració ni
// per cap entrada externa. Un valor configurat superior es retalla aquí.
const (
	MaxProfunditatAbsoluta    = 3  // màxima profunditat de llinatge (evita fork-bombs personals)
	MaxInstanciesAbsolutes    = 16 // màxim d'instàncies actives simultànies a l'ecosistema personal
	MaxReplicacionsDiaAbsolut = 4  // màxim de replicacions per dia UTC
	MaxAccionsCicleAbsolut    = 10 // màxim d'accions per cicle
	BateriaMinimaAbsoluta     = 15 // % mínim de bateria si el dispositiu no està carregant
	MaxCaducitatAprovacioDies = 3  // dies màxims de vigència d'una sol·licitud d'aprovació
	RefredamentDefecteDies    = 1  // dies mínims abans de reintentar una fallada o denegació
	MaxMetadades              = 16 // màxim de parells clau-valor en una petició
	MaxLongitudText           = 200
)

// ClasseDesti classifica un node dins l'ecosistema personal del propietari.
// Qualsevol altra classe (ex. tercers o públic) és refusada per defecte.
type ClasseDesti string

const (
	ClasseDispositiu         ClasseDesti = "dispositiu"
	ClasseNuvolPersonal      ClasseDesti = "nuvol_personal"
	ClasseRepositoriPersonal ClasseDesti = "repositori_personal"
)

// TipusAccio identifica l'operació que sol·licita un cuc.
type TipusAccio string

const (
	TipusExplora         TipusAccio = "explora"
	TipusReplica         TipusAccio = "replica"
	TipusActiva          TipusAccio = "activa"
	TipusExecuta         TipusAccio = "executa"
	TipusAmpliaPerimetre TipusAccio = "amplia_perimetre"
)

// ResultatAvaluacio és el veredicte determinista del motor de perímetre.
type ResultatAvaluacio string

const (
	ResultatPermes  ResultatAvaluacio = "permes"
	ResultatDenegat ResultatAvaluacio = "denegat"
	ResultatPendent ResultatAvaluacio = "pendent_aprovacio"
	ResultatExit    ResultatAvaluacio = "exit"
	ResultatFallada ResultatAvaluacio = "fallada"
)

// MotiuDenegacio és el codi curt i auditable d'una denegació o retenció.
// Mai no inclou secrets ni textos crus de fora.
type MotiuDenegacio string

const (
	MotiuCap                MotiuDenegacio = ""
	MotiuAturadaEmergencia  MotiuDenegacio = "aturada_emergencia"
	MotiuClauExposada       MotiuDenegacio = "clau_exposada"
	MotiuForaPerimetre      MotiuDenegacio = "fora_perimetre"
	MotiuPropietariDiferent MotiuDenegacio = "propietari_diferent"
	MotiuTercerProhibit     MotiuDenegacio = "tercer_prohibit"
	MotiuNomesLectura       MotiuDenegacio = "nomes_lectura"
	MotiuProfunditatMaxima  MotiuDenegacio = "profunditat_maxima"
	MotiuPressupostEsgotat  MotiuDenegacio = "pressupost_esgotat"
	MotiuBateriaBaixa       MotiuDenegacio = "bateria_baixa"
	MotiuJaIntentat         MotiuDenegacio = "ja_intentat"
	MotiuPendentAprovacio   MotiuDenegacio = "pendent_aprovacio"
	MotiuAprovacioNoValida  MotiuDenegacio = "aprovacio_no_valida"
	MotiuAprovacioCaducada  MotiuDenegacio = "aprovacio_caducada"
	MotiuPeticioNoValida    MotiuDenegacio = "peticio_no_valida"
)

// AccioHumana representa la resposta remota d'un sol toc del propietari
// (estil Latte: aprovar, denegar o aturar-ho tot).
type AccioHumana string

const (
	DecisioAprova   AccioHumana = "aprova"
	DecisioDenega   AccioHumana = "denega"
	DecisioAturaTot AccioHumana = "atura_tot"
)

// Desti és un dispositiu, núvol privat o repositori personal explícitament
// registrat dins el perímetre del propietari.
type Desti struct {
	ID           string      `json:"id"`
	Classe       ClasseDesti `json:"classe"`
	Etiqueta     string      `json:"etiqueta"`
	Propietari   string      `json:"propietari"`
	Autoritzat   bool        `json:"autoritzat"`
	NomesLectura bool        `json:"nomes_lectura"`
	AfegitDia    int         `json:"afegit_dia"`
}

// Pressupost defineix els límits operatius de la colònia personal.
// El motor aplica sempre el mínim entre aquests valors i els sostres absoluts.
type Pressupost struct {
	ProfunditatMaxima  int `json:"profunditat_maxima"`
	MaxInstancies      int `json:"max_instancies"`
	MaxReplicacionsDia int `json:"max_replicacions_dia"`
	MaxAccionsCicle    int `json:"max_accions_cicle"`
	BateriaMinimaPct   int `json:"bateria_minima_pct"`
	CaducitatAprovacio int `json:"caducitat_aprovacio_dies"`
}

// PressupostDefecte retorna uns límits prudents per defecte.
func PressupostDefecte() Pressupost {
	return Pressupost{
		ProfunditatMaxima:  2,
		MaxInstancies:      8,
		MaxReplicacionsDia: 2,
		MaxAccionsCicle:    5,
		BateriaMinimaPct:   20,
		CaducitatAprovacio: 2,
	}
}

// Efectiu retalla qualsevol límit fora de rang contra els sostres absoluts.
func (p Pressupost) Efectiu() Pressupost {
	out := p
	if out.ProfunditatMaxima <= 0 || out.ProfunditatMaxima > MaxProfunditatAbsoluta {
		out.ProfunditatMaxima = MaxProfunditatAbsoluta
	}
	if out.MaxInstancies <= 0 || out.MaxInstancies > MaxInstanciesAbsolutes {
		out.MaxInstancies = MaxInstanciesAbsolutes
	}
	if out.MaxReplicacionsDia <= 0 || out.MaxReplicacionsDia > MaxReplicacionsDiaAbsolut {
		out.MaxReplicacionsDia = MaxReplicacionsDiaAbsolut
	}
	if out.MaxAccionsCicle <= 0 || out.MaxAccionsCicle > MaxAccionsCicleAbsolut {
		out.MaxAccionsCicle = MaxAccionsCicleAbsolut
	}
	if out.BateriaMinimaPct < BateriaMinimaAbsoluta {
		out.BateriaMinimaPct = BateriaMinimaAbsoluta
	}
	if out.BateriaMinimaPct > 90 {
		out.BateriaMinimaPct = 90
	}
	if out.CaducitatAprovacio <= 0 || out.CaducitatAprovacio > MaxCaducitatAprovacioDies {
		out.CaducitatAprovacio = MaxCaducitatAprovacioDies
	}
	return out
}

// Perimetre defineix la frontera dura de l'ecosistema personal.
type Perimetre struct {
	Propietari string     `json:"propietari"` // empremta de clau del propietari (no buida)
	Destins    []Desti    `json:"destins"`
	Pressupost Pressupost `json:"pressupost"`
	Aturat     bool       `json:"aturat"` // botó d'aturada d'emergència global
}

// EstatDispositiu aporta els frens físics (estil Latte) de la màquina que
// executa el cicle. BateriaPct < 0 indica servidor o equip sense bateria.
type EstatDispositiu struct {
	BateriaPct      int  `json:"bateria_pct"`
	EnCarrega       bool `json:"en_carrega"`
	MemoriaLliureMB int  `json:"memoria_lliure_mb"`
}

// InstanciaCuc representa un cuc actiu o pausat dins l'ecosistema personal.
type InstanciaCuc struct {
	ID          string `json:"id"`
	PareID      string `json:"pare_id,omitempty"`
	DestiID     string `json:"desti_id"`
	Profunditat int    `json:"profunditat"`
	Actiu       bool   `json:"actiu"`
	CreatDia    int    `json:"creat_dia"`
}

// NodeConegut forma part del graf de coneixement (ARTEX: què sabem de cada
// node de l'ecosistema personal).
type NodeConegut struct {
	DestiID    string   `json:"desti_id"`
	ResumEstat string   `json:"resum_estat"`
	Capacitats []string `json:"capacitats,omitempty"`
	VistDia    int      `json:"vist_dia"`
	Actiu      bool     `json:"actiu"`
}

// Intent forma part del graf d'intents (ARTEX: què ja s'ha provat, resultat i
// refredament per evitar repeticions i bucles).
type Intent struct {
	Clau               string            `json:"clau"`
	CucID              string            `json:"cuc_id"`
	Tipus              TipusAccio        `json:"tipus"`
	DestiID            string            `json:"desti_id"`
	ResumEstat         string            `json:"resum_estat"`
	Dia                int               `json:"dia"`
	Cicle              int               `json:"cicle"`
	Resultat           ResultatAvaluacio `json:"resultat"`
	Motiu              MotiuDenegacio    `json:"motiu,omitempty"`
	RefredamentFinsDia int               `json:"refredament_fins_dia,omitempty"`
}

// SolicitudAprovacio és una petició compacta i determinista per a aprovació
// remota humana d'un sol ús (estil Latte).
type SolicitudAprovacio struct {
	ID           string     `json:"id"`
	CucID        string     `json:"cuc_id"`
	Tipus        TipusAccio `json:"tipus"`
	DestiID      string     `json:"desti_id"`
	CreatDia     int        `json:"creat_dia"`
	CaducitatDia int        `json:"caducitat_dia"`
	Aprovada     bool       `json:"aprovada"`
	Denegada     bool       `json:"denegada"`
	Consumida    bool       `json:"consumida"`
}

// DecisioHumana és l'ordre explícita del propietari sobre una sol·licitud.
type DecisioHumana struct {
	SolicitudID string      `json:"solicitud_id"`
	Propietari  string      `json:"propietari"`
	Accio       AccioHumana `json:"accio"`
}

// EntradaRegistre és una entrada del registre encadenat SHA-256.
type EntradaRegistre struct {
	Seq          int               `json:"seq"`
	Dia          int               `json:"dia"`
	Cicle        int               `json:"cicle"`
	CucID        string            `json:"cuc_id"`
	Tipus        TipusAccio        `json:"tipus"`
	DestiID      string            `json:"desti_id"`
	Resultat     ResultatAvaluacio `json:"resultat"`
	Motiu        MotiuDenegacio    `json:"motiu,omitempty"`
	HashAnterior string            `json:"hash_anterior"`
	Hash         string            `json:"hash"`
}

// Peticio és la sol·licitud que un cuc presenta al motor de perímetre.
type Peticio struct {
	CucID       string            `json:"cuc_id"`
	Tipus       TipusAccio        `json:"tipus"`
	DestiID     string            `json:"desti_id"`
	Profunditat int               `json:"profunditat"`
	Dia         int               `json:"dia"`
	Cicle       int               `json:"cicle"`
	ResumEstat  string            `json:"resum_estat"`
	Metadades   map[string]string `json:"metadades,omitempty"`
	Dispositiu  EstatDispositiu   `json:"dispositiu"`
	AprovacioID string            `json:"aprovacio_id,omitempty"`
}

// Decisio és la resposta del motor de perímetre a una Peticio.
type Decisio struct {
	Resultat    ResultatAvaluacio   `json:"resultat"`
	Motiu       MotiuDenegacio      `json:"motiu,omitempty"`
	Solicitud   *SolicitudAprovacio `json:"solicitud,omitempty"`
	EntradaSeq  int                 `json:"entrada_seq"`
	EntradaHash string              `json:"entrada_hash"`
}

// Errors de domini, curts i sense dades sensibles.
var (
	ErrPropietariBuit       = errors.New("perimetre: cal empremta de propietari")
	ErrPropietariNoAutoritz = errors.New("perimetre: propietari no autoritzat")
	ErrDestiNoValid         = errors.New("perimetre: desti no valid o fora de classe personal")
	ErrSecretDetectat       = errors.New("perimetre: secret o credencial detectat a la carrega")
	ErrSolicitudInexistent  = errors.New("perimetre: solicitud d'aprovacio inexistent")
	ErrSolicitudTancada     = errors.New("perimetre: solicitud ja resolta o consumida")
	ErrSolicitudCaducada    = errors.New("perimetre: solicitud caducada")
	ErrCadenaTrencada       = errors.New("perimetre: cadena d'auditoria alterada")
)
