package identitat

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The two reasons a person may open the journal of an organism (MARCA40).
const (
	MotiuPeticio = "peticio" // its owner asked for it
	MotiuAvaria  = "avaria"  // to repair a failure
)

// ErrObertura: the record of an opening is not complete, and without it
// nothing is opened.
var ErrObertura = errors.New("identitat: anotació d'obertura no vàlida")

// Obertura is one time that a person of 9xADN opened the journal of an
// organism (B8 of doc 33; doc 31, P4). It lives in the account and is erased
// with it: the name and the note are nowhere else but in the mail. The
// security log keeps, for its own time, the kind and a hash of the record
// with its random Sal, which says nothing once the account is gone.
//
// It is a record and a notice, not a barrier: root can read the files.
type Obertura struct {
	Ara   int64
	Qui   string // name and surname
	Agent bool   `json:",omitempty"` // an AI agent did it, because Qui asked
	Motiu string
	Nota  string // one plain sentence, never about what the journal holds
	Vista bool   `json:",omitempty"` // the owner has said «Entesos»
	Sal   []byte `json:",omitempty"` // never leaves the server
}

// nomQui is a name and at least one surname.
var nomQui = regexp.MustCompile(`^\p{L}[\p{L}\p{M}.'’·-]*( \p{L}[\p{L}\p{M}.'’·-]*)+$`)

func (o *Obertura) valida() error {
	n := utf8.RuneCountInString(o.Nota)
	switch {
	case o.Motiu != MotiuPeticio && o.Motiu != MotiuAvaria:
	case !utf8.ValidString(o.Qui) || utf8.RuneCountInString(o.Qui) > 80 || !nomQui.MatchString(o.Qui):
	case !utf8.ValidString(o.Nota) || n < 10 || n > 200 || strings.TrimSpace(o.Nota) != o.Nota:
	case strings.ContainsFunc(o.Nota, func(r rune) bool { return !unicode.IsPrint(r) }):
	default:
		return nil
	}
	return ErrObertura
}

// empremta is what the security log says of the opening, besides its kind.
func (o Obertura) empremta() string {
	o.Vista = false
	b, _ := json.Marshal(o)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:16])
}

// AnotaObertura records that a person is about to open the journal of the
// place, and leaves the mail to its owner in the queue. Only if it returns
// nil may anything be opened. It runs in another process than the server, by
// an order of the administrator (deploy/beta/xen-obre).
//
// If the mail cannot be left in the queue the record is taken out again: the
// app never tells of an opening that did not happen. The log keeps the try.
func (s *Servei) AnotaObertura(placa string, o Obertura) error {
	o.Vista, o.Sal, o.Ara = false, s.p.Atzar.Llegeix(16), s.p.Rellotge.Ara()
	if err := o.valida(); err != nil {
		return err
	}
	var c Compte
	err := s.feinaFeta(placa, func(k *Compte) error {
		k.Obertures = append(k.Obertures, o)
		c = *k
		return nil
	})
	if err != nil {
		return err
	}
	res := o.Motiu + " " + o.empremta()
	err = s.insisteix(func() error { return s.anota("obertura", &c, "", res) })
	if err == nil {
		vars := map[string]string{"qui": o.Qui, "quan": strconv.FormatInt(o.Ara, 10), "motiu": o.Motiu, "nota": o.Nota}
		if o.Agent {
			vars["agent"] = "1"
		}
		if err = s.envia("obertura", c.Correu, vars); err == nil {
			return nil
		}
		err = errors.Join(err, s.insisteix(func() error { return s.anota("obertura_no_feta", &c, "", res) }))
	}
	return errors.Join(err, s.feinaFeta(placa, func(k *Compte) error {
		k.Obertures = slices.DeleteFunc(k.Obertures, func(x Obertura) bool { return slices.Equal(x.Sal, o.Sal) })
		return nil
	}))
}

// oberturesDe is what the owner sees, the newest first.
func oberturesDe(c *Compte) []Obertura {
	os := slices.Clone(c.Obertures)
	for i := range os {
		os[i].Sal = nil
	}
	slices.SortStableFunc(os, func(a, b Obertura) int { return cmp.Compare(b.Ara, a.Ara) })
	return os
}

// OberturesVistes marks as seen the openings up to the moment fins, the
// newest one the app was showing: one that came in later stays as new.
func (s *Servei) OberturesVistes(t string, fins int64) error {
	defer s.panyTestimoni(t)()
	c, err := s.perSessio(t, s.p.Rellotge.Ara())
	if err != nil {
		return err
	}
	canvia := false
	for i := range c.Obertures {
		if o := &c.Obertures[i]; !o.Vista && o.Ara <= fins {
			o.Vista, canvia = true, true
		}
	}
	if !canvia {
		return nil
	}
	return s.p.Comptes.Desa(c)
}
