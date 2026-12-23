package identitat

import (
	"crypto/sha256"
	"slices"
	"strconv"
	"sync"
)

// The second factor of an account is an authenticator app (TOTP) or, since
// the short sign-up (docs/builder/53), a code sent to its mailbox. Which one
// is written in the account when it is born and is never guessed: an account
// that has neither a TOTP nor the word SegonCorreu does not open. An account
// with a TOTP never gets, and never takes, a code by mail.
const (
	SegonTOTP   = "totp"
	SegonCorreu = "correu"

	codiCorreuVida    = 10 * minut
	codiCorreuIntents = 5
	codisCorreuHora   = 5  // codes by mail an hour, for one account
	codisCorreuDia    = 15 // and a day
	codisCorreuTotal  = 60 // codes by mail a clock hour, over every account
	codisCorreuPart   = 10 // and how many of them one account may take (S35)
)

// What a code by mail is for. A code for one thing is no good for another.
const (
	perEntrar = "entrada"
	perTOTP   = "totp"
)

// CodiCorreu is the last code sent to the mailbox of the account. It is
// kept as the hash of the code with the token it is tied to: the challenge
// of a sign-in, or the session that asked for it.
type CodiCorreu struct {
	Hash    []byte
	Per     string
	Fins    int64
	Intents int
}

// segonDe says which second factor the account has: SegonTOTP, SegonCorreu
// or "", and then nothing opens it. Only an account with a place of a public
// sign-up may do without a TOTP: never the one of the administrator.
func segonDe(c *Compte) string {
	switch {
	case len(c.TOTP) != 0:
		return SegonTOTP
	case c.Segon == SegonCorreu && PlacaAlta(c.Placa):
		return SegonCorreu
	}
	return ""
}

func hashCodiCorreu(per, testimoni, codi string) []byte {
	h := sha256.Sum256([]byte("9xadn/codi-correu/" + per + "/" + testimoni + "/" + codi))
	return h[:]
}

// topall counts the codes by mail of this clock hour over every account, so
// that they never spend what the mail server gives for resets and warnings.
// It is kept in memory, apart from the one of the sign-ups: neither closes
// the other.
type topall struct {
	mu   sync.Mutex
	hora int64
	n    int
	per  map[string]int // by the reference of the account
	dit  bool           // the log has its line of this hour
}

// agafa takes one mail of the hour for the account ref. ok is false when none
// is left, and avisa is true the first time it happens in the hour. An account
// that has taken its part gets no more, even after a reset of the password,
// which clears its own count: a few accounts would leave the rest with none
// (S35). That is no news for the operator.
func (t *topall) agafa(ara int64, ref string) (ok, avisa bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if h := ara / hora; h != t.hora {
		t.hora, t.n, t.per, t.dit = h, 0, map[string]int{}, false
	}
	if t.n >= codisCorreuTotal {
		avisa, t.dit = !t.dit, true
		return false, avisa
	}
	if t.per[ref] >= codisCorreuPart {
		return false, false
	}
	t.n++
	t.per[ref]++
	return true, false
}

// avisCodis tells the operator, once an hour, that the cap was reached: until
// the next hour nobody without an authenticator app can sign in.
func (s *Servei) avisCodis() {
	res := "ok"
	if s.cfg.Alerta == "" {
		res = "sense adreça d'alerta"
	} else if err := s.envia("avis_codis", s.cfg.Alerta, map[string]string{"codis": strconv.Itoa(codisCorreuTotal)}); err != nil {
		res = "correu fallat"
	}
	_ = s.anotaRef("codis_topall", "", "", res, codisCorreuTotal)
}

// torna gives back the one of a mail that did not go out.
func (t *topall) torna(ara int64, ref string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if ara/hora == t.hora && t.per[ref] > 0 {
		t.n--
		t.per[ref]--
	}
}

// enviaCodi sends a new code, tied to testimoni, and drops the one before.
// The caller stores the account. Over the limit it answers ErrEspera and no
// code changes. A reset of the password clears the count (Restableix), so
// that whoever knows the password cannot keep the owner out.
func (s *Servei) enviaCodi(c *Compte, per, testimoni string, ara int64) error {
	c.CodisCorreu = recents(c.CodisCorreu, ara-dia)
	if n := len(c.CodisCorreu); n >= codisCorreuDia {
		return ErrEspera{Fins: c.CodisCorreu[n-codisCorreuDia] + dia}
	}
	if h := recents(slices.Clone(c.CodisCorreu), ara-hora); len(h) >= codisCorreuHora {
		return ErrEspera{Fins: h[len(h)-codisCorreuHora] + hora}
	}
	ok, avisa := s.codis.agafa(ara, c.Ref)
	if avisa {
		s.avisCodis()
	}
	if !ok {
		return ErrEspera{Fins: (ara/hora + 1) * hora}
	}
	codi := s.codiCorreu()
	if err := s.envia("codi_"+per, c.Correu, map[string]string{"codi": codi}); err != nil {
		s.codis.torna(ara, c.Ref)
		return err
	}
	c.CodisCorreu = append(c.CodisCorreu, ara)
	c.CodiCorreu = &CodiCorreu{Hash: hashCodiCorreu(per, testimoni, codi), Per: per, Fins: ara + codiCorreuVida}
	return nil
}

// comprovaCodi checks a code by mail. A good one is spent; the fifth wrong
// one throws the code away. The caller stores the account and counts the
// failure on it.
func comprovaCodi(c *Compte, per, testimoni, codi string, ara int64) bool {
	k := c.CodiCorreu
	if k == nil || k.Per != per || ara >= k.Fins {
		return false
	}
	if esXifres(codi, totpXifres) && igual(k.Hash, hashCodiCorreu(per, testimoni, codi)) {
		c.CodiCorreu = nil
		return true
	}
	if k.Intents++; k.Intents >= codiCorreuIntents {
		c.CodiCorreu = nil
	}
	return false
}

// CodiPerTOTP sends to the mailbox the code that NouTOTP asks for, in an
// account that has no authenticator app yet. It is good only for that, and
// only in the session that asked.
func (s *Servei) CodiPerTOTP(t, ip string) error {
	defer s.panyTestimoni(t)()
	ara := s.p.Rellotge.Ara()
	c, err := s.perSessio(t, ara)
	if err != nil {
		return err
	}
	if segonDe(&c) != SegonCorreu || c.Esborrat != nil {
		return ErrEstat
	}
	if ara < c.BloquejatFins {
		return ErrEspera{c.BloquejatFins}
	}
	if err := s.enviaCodi(&c, perTOTP, t, ara); err != nil {
		return err
	}
	return s.desa(&c, "codi_enviat", ip, perTOTP)
}

// TreuTOTP goes back to the codes by mail. It takes the password and the
// authenticator app or a recovery code: the mailbox is never enough. It
// closes every session and warns by mail. An account with no place of a
// public sign-up cannot do it.
func (s *Servei) TreuTOTP(t, contrasenya, codi, ip string) error {
	defer s.panyTestimoni(t)()
	return s.canvi(t, contrasenya, codi, ip, "totp_tret", func(c *Compte, _ int64) error {
		if segonDe(c) != SegonTOTP || !PlacaAlta(c.Placa) || c.Recuperacio != nil {
			return ErrEstat
		}
		c.Segon = SegonCorreu
		c.TOTP, c.TOTPPas, c.TOTPNou, c.TOTPNouFins = nil, 0, nil, 0
		c.CodiSal, c.Codis = nil, nil
		c.Sessions, c.Repte, c.Restabliment, c.CodiCorreu = nil, nil, nil, nil
		_ = s.envia("avis_2fa", c.Correu, nil)
		return nil
	})
}
