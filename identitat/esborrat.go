package identitat

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"slices"
	"strconv"
)

// Erasing an account and its organism, always both at once (B6 of doc 33;
// doc 31, P3). The steps, and who takes each one:
//
//  1. The person asks, with password and second factor. Every session is
//     closed and a mail goes out with a link that stops it. For 7 days the
//     account only lets the organism be downloaded or the erasure stopped.
//  2. A task of the server, as root, sees the mark (Feines) and pauses the
//     organism; it says so with Pausada.
//  3. After the 7 days the task has the account closed for good (TancaVencuts):
//     from here nothing stops the erasure and nobody signs in. The server
//     never does it by itself: after a copy is restored, somebody who had
//     stopped an erasure would come back with it over, and the task waits
//     for an administrator (S32), who starts the wait again (Reprograma).
//  4. The task empties the folder of the place, checks that it is empty, and
//     only then says so with Buidada.
//  5. The next round writes the reference where a restored copy of the
//     database is checked, sends the last mail, and erases the account, its
//     tokens and its hold on the place, in one step. Only now is the place free.
//
// xen-id never touches the folder of a place, and the task never touches an
// account. Each step can be cut and is taken again by the next round.
const (
	esperaEsborrat = 7 * dia
	// margeReprogramat is what the owner has to stop it, after a restored
	// copy, from the moment the new mail is on its way.
	margeReprogramat = 3 * dia
	// CopiesEsborrat is the promise of the privacy policy: this long after
	// the request, no copy holds the account or the organism.
	CopiesEsborrat = 30 * dia
	// recordEsborrat is how long the reference of an erased account is kept,
	// from the day it is erased. The last copy that may hold it is gone by
	// then, and the reference goes with it, within the same 30 days.
	recordEsborrat = CopiesEsborrat - esperaEsborrat
	// correuFinalMax is how long the last mail is tried before the account
	// is erased without it: a mail server that is down keeps no one's data.
	correuFinalMax = dia
)

// Errors of the erasure.
var (
	// ErrProtegit: only an account born in a public sign-up, with its place
	// (PlacaAlta), can be erased here. Never the one of the administrator,
	// whose place is the Xen #1, nor one with no place.
	ErrProtegit = errors.New("identitat: aquest compte no es pot esborrar des de l'app")
	// ErrSenseEsborrats: the server runs without the port Esborrats, and so
	// without the task that empties the places. Nothing is promised then.
	ErrSenseEsborrats = errors.New("identitat: ara no es pot esborrar cap compte")
)

// Esborrats keeps, outside the database of accounts, what a restored copy of
// it would bring back. A reference is random: it says nothing of the person.
type Esborrats interface {
	// Recorda keeps the reference ref, erased at ara. It is on disk when it
	// returns. Twice the same reference is not an error.
	Recorda(ref string, ara int64) error
	// Recordats returns the references kept, with when each was erased.
	Recordats() (map[string]int64, error)
	// Oblida drops the references erased at des or before.
	Oblida(des int64) error
	// Crida tells the task of the server that there is work now. The task
	// looks by itself every hour: a call that is lost only delays it.
	Crida() error
}

// Esborrat is an erasure in progress.
type Esborrat struct {
	Demanat int64
	Fi      int64  // from here on the account may be closed; until it is, it can be stopped
	Atura   []byte `json:",omitempty"` // hash of the token of the mail link that stops it
	Tancat  int64  `json:",omitempty"` // the 7 days are over and the place may be emptied
	Buidat  int64  `json:",omitempty"` // the task found the folder of the place empty
	// AturaMirat: whether the mail that stops it went out has been looked at.
	AturaMirat bool `json:",omitempty"`
	// CorreuFet: the last mail is out; only the account is left to erase.
	CorreuFet bool `json:",omitempty"`
	// Restaurat: the account had been erased and a copy of the database
	// brought it back. It goes again, with no wait and no mail.
	Restaurat bool `json:",omitempty"`
	// Reprogramat: a copy of the database was restored with the erasure in
	// progress, and the owner may have stopped it since. It is when the wait
	// started again; Avisar is true until its mail is on its way, and until
	// then nobody closes the account.
	Reprogramat int64 `json:",omitempty"`
	Avisar      bool  `json:",omitempty"`
}

// tancat says whether the account is closed for good: it is only waiting for
// its place to be emptied, and it answers like one that is not there.
func (c *Compte) tancat() bool { return c.Esborrat != nil && c.Esborrat.Tancat != 0 }

// llegeixViu is Comptes.Llegeix for the routes that take an address from
// anyone: an account closed for good is not there.
func (s *Servei) llegeixViu(id string) (Compte, error) {
	c, err := s.p.Comptes.Llegeix(id)
	if err == nil && c.tancat() {
		return Compte{}, ErrNoTrobat
	}
	return c, err
}

// copiesDe is the day by which no copy is left. It counts from the day of the
// erasure, 7 days after the request: only one that waited again after a
// restored copy goes later than what the policy promises, and its mail says so.
func (s *Servei) copiesDe(e *Esborrat) int64 {
	t := e.Fi + recordEsborrat
	if s.cfg.CopiesFins > 0 {
		t = min(t, s.cfg.CopiesFins)
	}
	return t
}

func (s *Servei) crida() {
	if s.p.Esborrats != nil {
		_ = s.p.Esborrats.Crida() // the task looks every hour anyway
	}
}

// DemanaEsborrat starts the erasure of the account of the session t and of
// its organism. It returns when it will be done and when no copy is left.
// If the mail that lets the owner stop it cannot go out, nothing starts.
func (s *Servei) DemanaEsborrat(t, contrasenya, codi, ip string) (fi, copies int64, err error) {
	if s.p.Esborrats == nil {
		return 0, 0, ErrSenseEsborrats
	}
	defer s.panyTestimoni(t)()
	err = s.canvi(t, contrasenya, codi, ip, "esborrat_demanat", func(c *Compte, ara int64) error {
		if !PlacaAlta(c.Placa) {
			return ErrProtegit
		}
		testimoni, h := nouTestimoni(s.p.Atzar)
		e := &Esborrat{Demanat: ara, Fi: ara + esperaEsborrat, Atura: h}
		fi, copies = e.Fi, s.copiesDe(e)
		if err := s.envia("esborrat_demanat", c.Correu, map[string]string{"testimoni": testimoni, "fi": strconv.FormatInt(fi, 10)}); err != nil {
			return err
		}
		treuRecuperacio(c)
		c.Esborrat, c.PausaPendent = e, true
		c.Sessions, c.Repte, c.Restabliment, c.CodiCorreu, c.TOTPNou, c.TOTPNouFins = nil, nil, nil, nil, nil, 0
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	s.crida()
	return fi, copies, nil
}

// aturaEsborrat takes the mark away. The organism stays paused until its
// owner starts it again: PausaPendent is left as it is, so a request stopped
// before the task had seen it ends paused all the same.
func (s *Servei) aturaEsborrat(c *Compte, ip, com string) error {
	c.Esborrat = nil
	if err := s.desa(c, "esborrat_aturat", ip, com); err != nil {
		return err
	}
	_ = s.envia("esborrat_aturat", c.Correu, nil)
	return nil
}

// AturaEsborrat stops an erasure from the link of its mail, with no sign-in.
// Whoever asked for it had the password and a code: every session is closed.
func (s *Servei) AturaEsborrat(testimoni, ip string) error {
	defer s.panyTestimoni(testimoni)()
	c, err := s.perTestimoni(testimoni, func(c *Compte) []byte {
		if c.Esborrat == nil {
			return nil
		}
		return c.Esborrat.Atura
	})
	if err != nil {
		return err
	}
	if c.tancat() {
		return ErrTestimoni
	}
	c.Sessions, c.Repte = nil, nil
	return s.aturaEsborrat(&c, ip, "correu")
}

// AturaEsborratSessio stops it from an open session.
func (s *Servei) AturaEsborratSessio(t, ip string) error {
	defer s.panyTestimoni(t)()
	ara := s.p.Rellotge.Ara()
	c, err := s.perSessio(t, ara)
	if err != nil {
		return err
	}
	if c.Esborrat == nil || c.tancat() {
		return ErrEstat
	}
	return s.aturaEsborrat(&c, ip, "sessio")
}

// esborratDe is the round of one account that is being erased, with its lock
// held. esborrat is true when the account is no longer there.
func (s *Servei) esborratDe(c *Compte, ara int64) (esborrat bool, err error) {
	e := c.Esborrat
	if s.p.Esborrats == nil || !PlacaAlta(c.Placa) {
		return false, ErrProtegit
	}
	if e.Avisar {
		return false, s.avisaReprogramat(c, ara)
	}
	if e.Tancat == 0 {
		return false, s.miraAtura(c, ara) // only the task closes it
	}
	if e.Buidat == 0 {
		return false, nil // the task has not been there yet
	}
	// The reference first: from the moment the account is gone, no copy may
	// bring it back.
	if err := s.p.Esborrats.Recorda(c.Ref, ara); err != nil {
		return false, err
	}
	res := "ok"
	if !e.CorreuFet && !e.Restaurat {
		if err := s.envia("esborrat_fet", c.Correu, map[string]string{"copies": strconv.FormatInt(s.copiesDe(e), 10)}); err != nil {
			if ara < e.Buidat+correuFinalMax {
				return false, err
			}
			res = "correu fallat"
		} else {
			// Said before the account goes, so that a cut between the two
			// does not send the mail again at every round.
			e.CorreuFet = true
			if err := s.p.Comptes.Desa(*c); err != nil {
				return false, err
			}
			c.Versio++
		}
	}
	if err := s.p.Comptes.Esborra(c.Id, c.Versio); err != nil {
		return false, err
	}
	s.perNetejar.Store(true)
	return true, s.anota("compte_esborrat", c, "", res)
}

// TancaVencuts closes for good the accounts whose 7 days are over. It is an
// order of the task (xen-id venciments), from another process than the server;
// the server never calls it.
func (s *Servei) TancaVencuts() error {
	var vencuts []string
	ara := s.p.Rellotge.Ara()
	err := s.perPlaca(func(c *Compte) {
		if c.vencut(ara) {
			vencuts = append(vencuts, c.Placa)
		}
	})
	errs := []error{err}
	for _, p := range vencuts {
		errs = append(errs, s.feinaFeta(p, func(c *Compte) error {
			// Read again: its owner may have stopped it in between.
			if c.vencut(ara) {
				c.tanca(ara)
			}
			return nil
		}))
	}
	return errors.Join(errs...)
}

// vencut says whether the account is to be closed now.
func (c *Compte) vencut(ara int64) bool {
	return c.Esborrat != nil && !c.tancat() && !c.Esborrat.Avisar && ara >= c.Esborrat.Fi
}

// Reprograma starts the wait again of every erasure in progress, and returns
// how many there are. An administrator orders it after restoring a copy of the
// server: whoever stopped an erasure after that copy comes back with it on. It
// only marks the accounts, from another process than the server, which sends
// the mails. An account that was closed already in the copy goes on: nobody
// could have stopped it. Twice is another mail and another 3 days.
func (s *Servei) Reprograma() (n int, err error) {
	var places []string
	ara := s.p.Rellotge.Ara()
	err = s.perPlaca(func(c *Compte) {
		if c.Esborrat != nil && !c.tancat() {
			places = append(places, c.Placa)
		}
	})
	errs := []error{err}
	for _, p := range places {
		fet := false
		err := s.feinaFeta(p, func(c *Compte) error {
			// Read again: its owner may have stopped it in between.
			if fet = c.Esborrat != nil && !c.tancat(); fet {
				c.Esborrat.reprograma(ara)
				c.Esborrat.Avisar = true
			}
			return nil
		})
		if err == nil && fet {
			n++
		}
		errs = append(errs, err)
	}
	return n, errors.Join(errs...)
}

// reprograma leaves at least the margin from ara, and never less than there was.
func (e *Esborrat) reprograma(ara int64) {
	e.Reprogramat, e.Fi, e.AturaMirat = ara, max(e.Fi, ara+margeReprogramat), false
}

// avisaReprogramat sends the mail of an erasure whose wait starts again, with a
// new link. If it cannot, the next round tries, and the margin counts from then.
func (s *Servei) avisaReprogramat(c *Compte, ara int64) error {
	e := c.Esborrat
	e.reprograma(ara)
	testimoni, h := nouTestimoni(s.p.Atzar)
	if err := s.envia("esborrat_reprogramat", c.Correu, map[string]string{"testimoni": testimoni, "fi": strconv.FormatInt(e.Fi, 10)}); err != nil {
		return err
	}
	e.Atura, e.Avisar, c.PausaPendent = h, false, true
	return s.desa(c, "esborrat_reprogramat", "", "ok")
}

// tanca closes the account for good: no link, session or recovery is left.
func (c *Compte) tanca(ara int64) {
	c.Esborrat.Tancat, c.Esborrat.Atura = ara, nil
	treuRecuperacio(c)
	c.Sessions, c.Repte, c.Restabliment, c.CodiCorreu, c.TOTPNou, c.TOTPNouFins = nil, nil, nil, nil, nil, 0
}

// CorreuEnEspera is a Correu that keeps the mails until they go out, and says
// whether one still waits.
type CorreuEnEspera interface {
	Espera(plantilla, a string) (bool, error)
}

// miraAtura looks once, a day after the request or after it was scheduled
// again, whether the mail that stops
// the erasure went out. It is the only warning the owner gets if somebody
// else asked: if it still waits, it goes to the log and to the administrator,
// with days left to act. The queue goes on trying.
func (s *Servei) miraAtura(c *Compte, ara int64) error {
	e := c.Esborrat
	q, ok := s.p.Correu.(CorreuEnEspera)
	des, plantilla := e.Demanat, "esborrat_demanat"
	if e.Reprogramat != 0 {
		des, plantilla = e.Reprogramat, "esborrat_reprogramat"
	}
	if !ok || e.AturaMirat || ara < des+dia {
		return nil
	}
	espera, err := q.Espera(plantilla, c.Correu)
	if err != nil {
		return err
	}
	e.AturaMirat = true
	if !espera {
		return s.desa(c, "esborrat_correu", "", "ok")
	}
	if err := s.desa(c, "esborrat_correu", "", "correu fallat"); err != nil {
		return err
	}
	if s.cfg.Alerta != "" {
		return s.envia("avis_esborrat", s.cfg.Alerta, map[string]string{"compte": c.Ref, "fi": strconv.FormatInt(e.Fi, 10)})
	}
	return nil
}

// netejaEsborrats wipes the space the erased accounts left in the database,
// again at the next round if it fails, and drops the old references.
func (s *Servei) netejaEsborrats(ara int64) error {
	if s.p.Esborrats == nil {
		return nil
	}
	var err error
	if s.perNetejar.Swap(false) {
		if err = s.p.Comptes.Neteja(); err != nil {
			s.perNetejar.Store(true)
		}
	}
	return errors.Join(err, s.p.Esborrats.Oblida(ara-recordEsborrat))
}

// oblidaAlta drops what the sign-ups hold in memory about a mailbox whose
// account is gone. It takes the lock of the sign-ups, and those take the one
// of an account inside it: never call it with the lock of an account held.
func (s *Servei) oblidaAlta(id string) {
	a, b := &s.alt, Bustia(id)
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.busties, sha256.Sum256([]byte("9xadn/alta-bustia/"+b)))
	for k, p := range a.pend {
		if p.bustia == b {
			delete(a.pend, k)
		}
	}
}

// ReaplicaEsborrats closes again, for good, the accounts that had been erased
// and that a restored copy of the database brought back. The server runs it
// before it answers anyone, and does not start if it fails.
func (s *Servei) ReaplicaEsborrats() (n int, err error) {
	if s.p.Esborrats == nil {
		return 0, nil
	}
	recordats, err := s.p.Esborrats.Recordats()
	if err != nil {
		return 0, err
	}
	if len(recordats) == 0 {
		return 0, nil
	}
	s.perNetejar.Store(true) // a restart may have cut the last wipe
	ids, err := s.p.Comptes.Ids()
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		fet, err := s.reaplica(id, recordats)
		if err != nil {
			return n, err
		}
		if fet {
			n++
		}
	}
	if n > 0 {
		s.crida()
	}
	return n, nil
}

func (s *Servei) reaplica(id string, recordats map[string]int64) (bool, error) {
	defer s.panys.agafa(id)()
	c, err := s.p.Comptes.Llegeix(id)
	if err != nil {
		return false, err
	}
	quan, hi := recordats[c.Ref]
	// Closed already: the server was cut between keeping the reference and
	// erasing the account, and the round goes on from there.
	if !hi || c.tancat() {
		return false, nil
	}
	ara := s.p.Rellotge.Ara()
	c.Esborrat = &Esborrat{Demanat: quan - esperaEsborrat, Fi: quan, Restaurat: true}
	c.tanca(ara)
	return true, s.desa(&c, "esborrat_tancat", "", "restaurat")
}

// Feina is one thing the task of the server has to do in a place.
type Feina struct {
	Placa string
	Buida bool   // empty its folder; if not, pause its organism
	Ref   string // whose place it is; the task gives it back in its receipt
}

// Feines lists what there is to do in the places, in their order. A place
// that is not of a public sign-up is never in the list.
func (s *Servei) Feines() ([]Feina, error) {
	var fs []Feina
	err := s.perPlaca(func(c *Compte) {
		switch {
		case c.tancat():
			if c.Esborrat.Buidat == 0 {
				fs = append(fs, Feina{Placa: c.Placa, Buida: true, Ref: c.Ref})
			}
		case c.Esborrat != nil || c.PausaPendent:
			// All the 7 days, not only once: whatever started the organism
			// again in between, it is paused again.
			fs = append(fs, Feina{Placa: c.Placa, Ref: c.Ref})
		}
	})
	slices.SortFunc(fs, func(a, b Feina) int { return cmp.Compare(a.Placa, b.Placa) })
	return fs, err
}

func (s *Servei) perPlaca(f func(c *Compte)) error {
	ids, err := s.p.Comptes.Ids()
	if err != nil {
		return err
	}
	for _, id := range ids {
		c, err := s.p.Comptes.Llegeix(id)
		if errors.Is(err, ErrNoTrobat) {
			continue
		} else if err != nil {
			return err
		}
		if PlacaAlta(c.Placa) {
			f(&c)
		}
	}
	return nil
}

// Buidada says that the folder of a place is empty, after checking it. It is
// refused (ErrEstat) unless the account of the place is ref and was closed
// for good: the word of the task alone never erases an account, and a receipt
// of an earlier holder of the place is of no use. The server never calls it:
// only the order of the task does, with a receipt of root (cmd/xen-id).
func (s *Servei) Buidada(placa, ref string) error {
	return s.feinaFeta(placa, func(c *Compte) error {
		if !c.tancat() || ref == "" || c.Ref != ref {
			return ErrEstat
		}
		if c.Esborrat.Buidat == 0 {
			c.Esborrat.Buidat = s.p.Rellotge.Ara()
		}
		return nil
	})
}

// Pausada says that the organism of a place is paused, or that there is none.
func (s *Servei) Pausada(placa string) error {
	return s.feinaFeta(placa, func(c *Compte) error {
		c.PausaPendent = false
		return nil
	})
}

// feinaFeta changes the account of a place from another process than the
// server: if the server stored it in between, it is read and changed again.
func (s *Servei) feinaFeta(placa string, f func(c *Compte) error) error {
	if !PlacaAlta(placa) {
		return ErrProtegit
	}
	places, err := s.p.Comptes.Places()
	if err != nil {
		return err
	}
	id, ok := places[placa]
	if !ok {
		return ErrNoTrobat
	}
	defer s.panys.agafa(id)()
	for range intentsEmergencia {
		var c Compte
		if c, err = s.p.Comptes.Llegeix(id); err != nil {
			return err
		}
		if err = f(&c); err != nil {
			return err
		}
		if err = s.p.Comptes.Desa(c); !errors.Is(err, ErrConflicte) {
			return err
		}
	}
	return err
}
