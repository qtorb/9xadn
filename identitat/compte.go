package identitat

// Compte is one account, stored whole. Secrets are never kept in clear: the
// password as a slow hash, the TOTP secret sealed by the Caixa, the recovery
// codes and every token as SHA-256 of a value with at least 80 random bits.
type Compte struct {
	Versio int64
	Id     string // the address, normalized: the key
	Ref    string // random reference used in the security log instead of the address
	Correu string

	// Placa is the place a public sign-up took (B3 of doc 33); "" for an
	// account made by the administrator. Major is when the person declared
	// to be 18 or older, and Avis the version of the
	// privacy policy in place then (of the notice they read, before rc2).
	Placa string `json:",omitempty"`
	Major int64  `json:",omitempty"`
	Avis  string `json:",omitempty"`

	Sal     []byte
	Hash    []byte
	HashNom string

	// Segon is SegonCorreu in an account whose second factor is a code by
	// mail. An account with a TOTP is one with a TOTP, whatever this says;
	// with neither, it does not open (segonDe).
	Segon string `json:",omitempty"`
	// CodiCorreu is the code by mail that waits, and CodisCorreu when the
	// ones of the last day were sent.
	CodiCorreu  *CodiCorreu `json:",omitempty"`
	CodisCorreu []int64     `json:",omitempty"`

	TOTP    []byte // sealed secret
	TOTPPas int64  // last time step accepted: no code is accepted twice
	TOTPNou []byte // sealed secret waiting for its first code (change of TOTP)
	// TOTPNouFins is when the waiting secret stops being good (S9 of the
	// independent review). A secret with no date, from before, is not good.
	TOTPNouFins int64 `json:",omitempty"`

	CodiSal []byte
	Codis   []Codi

	Sessions []Sessio

	Fallades      []int64 // wrong passwords in the last hour
	FalladesSegon []int64 // wrong second factors in the last hour: a right password keeps them
	BloquejatFins int64
	// AvisBloqueig is when the last mail about a locked sign-in went out:
	// at most one a day (S4).
	AvisBloqueig int64      `json:",omitempty"`
	Repte        *Testimoni // between the password and the second factor

	Restabliments []int64 // reset mails sent, last day
	Restabliment  *Testimoni

	Diferida      bool // delayed recovery on (by default)
	Recuperacio   *Recuperacio
	Recuperacions []int64 // requests, last 30 days
	RecBloqFins   int64   // no new request before this

	// Esborrat is the erasure in progress of the account and its organism
	// (B6 of doc 33). PausaPendent: the organism must be paused and the task
	// of the server has not said yet that it is.
	Esborrat     *Esborrat `json:",omitempty"`
	PausaPendent bool      `json:",omitempty"`
	// AvisExportacio is when the last mail about a download of the organism
	// went out: at most one a day (S17).
	AvisExportacio int64 `json:",omitempty"`
	// Obertures are the times a person of 9xADN opened the journal of the
	// organism (B8 of doc 33).
	Obertures []Obertura `json:",omitempty"`
}

// Testimonis lists the hash of every token of the account: sessions, the
// challenge between the two factors, and the links of a reset, of a
// recovery and of an erasure. It is what an adapter indexes for Comptes.PerTestimoni.
func (c *Compte) Testimonis() [][]byte {
	var hs [][]byte
	add := func(h []byte) {
		if len(h) != 0 {
			hs = append(hs, h)
		}
	}
	for _, x := range c.Sessions {
		add(x.Hash)
	}
	add(hashDe(c.Repte))
	add(hashDe(c.Restabliment))
	if r := c.Recuperacio; r != nil {
		for _, h := range r.Atura {
			add(h)
		}
		add(r.Confirma)
		add(hashDe(r.Allibera))
	}
	if c.Esborrat != nil {
		add(c.Esborrat.Atura)
	}
	return hs
}

// Codi is one recovery code.
type Codi struct {
	Hash []byte
	Usat int64 // 0 while unused
}

// Sessio is one open session.
type Sessio struct {
	Hash   []byte
	Creada int64
	Usada  int64
}

// Testimoni is a single-use token with a deadline and a count of tries.
type Testimoni struct {
	Hash    []byte
	Fins    int64
	Intents int
}

// Recuperacio is a delayed recovery in progress (doc 20 §10.1, without the
// split key of v1: CTO54.2). Waiting, then confirmed by the final link, then
// released when a new password and a new TOTP are set. Cancelled or expired
// requests are not kept here; the log keeps them.
type Recuperacio struct {
	Inici    int64
	Espera   int64 // seconds: 7 days, or 14 with the global brake
	Avisos   []int // days already notified
	Atura    [][]byte
	Confirma []byte // the final link, sent when the wait is over
	Allibera *Testimoni
}

// Fi is when the wait is over.
func (r *Recuperacio) Fi() int64 { return r.Inici + r.Espera }

// Vista is what the owner sees of the account.
type Vista struct {
	Compte        string // Compte.Ref: xen-api serves a Xen only to its own account
	Placa         string `json:",omitempty"` // the place of the account, which xen-api maps to its motor
	Correu        string
	Segon         string // SegonTOTP or SegonCorreu
	CodisRestants int
	Diferida      bool
	Recuperacio   int64 // end of a delayed recovery in progress, or 0
	// Esborrat is when the account and its organism will be erased, and
	// EsborratCopies when no copy is left; left out if nobody asked for it.
	// With it, the organism can only be downloaded.
	Esborrat       int64 `json:",omitempty"`
	EsborratCopies int64 `json:",omitempty"`
	// Obertures, the newest first; left out if there has been none.
	Obertures []Obertura `json:",omitempty"`
}
