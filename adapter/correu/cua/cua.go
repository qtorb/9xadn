//go:build !js

// Package cua is a Correu port of identitat that does not send: it keeps
// each mail in a folder and returns at once, and one worker sends them
// through the real Correu (S1 and S6 of the independent review, B2 of doc
// 33). So no request waits for a mail server, and an answer takes the same
// time whether a mail goes out or not.
//
// A mail waits as one file, 0600, sealed with the Caixa: a single-use link
// is never in clear on disk. The files survive a restart. The queue has a
// bound, and a mail that could not be sent within its life is dropped.
// Nothing here logs an address or a link.
package cua

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/qtorb/9xadn/identitat"
)

const (
	// Max is how many mails may wait. Over it, Envia fails.
	Max = 500
	// Reserva is the room kept for the mails about security: the mails
	// that anyone can ask for (a reset, a sign-up) fill the queue only up
	// to Max-Reserva.
	Reserva = 100
	// VidaSeguretat is how long a warning about the security of an account
	// or a mail of a recovery may wait to be sent before it is dropped.
	// With the mail server down for an hour, the last link of a recovery
	// that took seven days, or the way to stop an intruder, must not be
	// lost (CTO review of PR 181).
	VidaSeguretat = 48 * time.Hour
	// VidaAtura is the life of the mail that lets the owner stop the erasure
	// of the account (B6 of doc 33). It is sent once and is the only way to
	// know of an erasure that somebody else asked for: it is tried for as
	// long as it still leaves a day to use the link, which is good for 7.
	VidaAtura = 6 * 24 * time.Hour

	sufix    = ".correu"
	esperaI  = 5 * time.Second // wait after the first failure of a mail
	esperaM  = 5 * time.Minute // and the longest wait between tries
	mirada   = time.Second     // how often the worker of a shared queue looks for new mails
	midaMax  = 64 << 10        // bytes of one file
	nomXifra = 20              // digits of the time in a file name
)

// curtes are the mails that carry a link or a code with a short life, and
// that anyone can ask for: they wait as long as what they carry is good,
// and no more. A link that arrives late is of no use and may confuse.
var curtes = map[string]time.Duration{
	"restabliment": 30 * time.Minute,
	// The two mails of a public sign-up (B3 of doc 33): the code is good
	// for 15 minutes, and the other answers the same request.
	"alta_codi":     15 * time.Minute,
	"alta_ja_hi_ha": 15 * time.Minute,
	// The reset of an account without an authenticator app, and its codes
	// by mail (docs/builder/53): good for 30 and for 10 minutes.
	"restabliment_correu": 30 * time.Minute,
	"codi_entrada":        10 * time.Minute,
	"codi_totp":           10 * time.Minute,
}

// Vida is how long a mail of this template may wait to be sent.
func Vida(plantilla string) time.Duration {
	if d, ok := curtes[plantilla]; ok {
		return d
	}
	if plantilla == "esborrat_demanat" {
		return VidaAtura
	}
	return VidaSeguretat
}

// ErrPlena means the queue holds Max mails.
var ErrPlena = errors.New("cua: massa correus en espera")

// Cua implements identitat.Correu.
type Cua struct {
	dir   string
	caixa identitat.Caixa
	dins  identitat.Correu
	log   func(string)

	// For tests.
	ara    func() time.Time
	espera func(intents int) time.Duration

	// compartida: whoever puts mails in and who sends them are two programs
	// with two users (NovaCompartida).
	compartida bool

	mu       sync.Mutex
	pendents int
	seq      uint64
	desperta chan struct{}
}

// Nova opens the queue in dir, which must exist, be a folder and be closed
// to group and others. dins is the Correu that really sends; log receives
// short lines with no address and no link.
func Nova(dir string, k identitat.Caixa, dins identitat.Correu, log func(string)) (*Cua, error) {
	return nova(dir, k, dins, log, false)
}

// NovaCompartida opens a queue between two programs (S23 of the independent
// review): xen-id, which strangers reach, only puts mails in (Envia), and
// another program, with another user, is the only one that has the password
// of the mail server and sends them (Treballa). dir is closed to others and
// may be open to its group, which is the one of the sender; k is the key of
// the queue alone, never the one that seals the secrets of the accounts.
// Who only puts mails in gives a nil dins.
func NovaCompartida(dir string, k identitat.Caixa, dins identitat.Correu, log func(string)) (*Cua, error) {
	return nova(dir, k, dins, log, true)
}

func nova(dir string, k identitat.Caixa, dins identitat.Correu, log func(string), compartida bool) (*Cua, error) {
	fi, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	switch {
	case !fi.IsDir() || !compartida && fi.Mode().Perm()&0o077 != 0:
		return nil, errors.New("cua: la carpeta ha de ser una carpeta 0700")
	case fi.Mode().Perm()&0o007 != 0:
		return nil, errors.New("cua: la carpeta ha d'estar tancada a la resta d'usuaris")
	}
	if log == nil {
		log = func(string) {}
	}
	c := &Cua{dir: dir, caixa: k, dins: dins, log: log, ara: time.Now, espera: esperaDe, desperta: make(chan struct{}, 1), compartida: compartida}
	names, err := c.noms()
	if err != nil {
		return nil, err
	}
	c.pendents = len(names)
	return c, nil
}

func esperaDe(intents int) time.Duration {
	d := esperaI
	for i := 1; i < intents && d < esperaM; i++ {
		d *= 2
	}
	return min(d, esperaM)
}

func ad(name string) []byte { return []byte("9xadn/correu/" + name) }

// noms lists the mails that wait, oldest first.
func (c *Cua) noms() ([]string, error) {
	es, err := os.ReadDir(c.dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range es {
		if _, ok := quan(e.Name()); ok && e.Type().IsRegular() {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	return names, nil
}

// quan reads the time a mail entered the queue from its file name.
func quan(name string) (time.Time, bool) {
	if !strings.HasSuffix(name, sufix) || len(name) < nomXifra+1 || name[nomXifra] != '-' {
		return time.Time{}, false
	}
	n, err := strconv.ParseInt(name[:nomXifra], 10, 64)
	if err != nil || n < 0 {
		return time.Time{}, false
	}
	return time.Unix(0, n), true
}

// Envia puts the mail in the queue. It fails only if the queue is full or
// the file cannot be written: the caller then knows the mail will not go.
func (c *Cua) Envia(m identitat.Missatge) (err error) {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	limit := Max
	if _, curta := curtes[m.Plantilla]; curta {
		limit = Max - Reserva
	}
	if c.compartida {
		// The other program takes them out: only the folder knows.
		names, err := c.noms()
		if err != nil {
			return err
		}
		c.pendents = len(names)
	}
	if c.pendents >= limit {
		return ErrPlena
	}
	c.seq++
	name := fmt.Sprintf("%0*d-%08d%s", nomXifra, c.ara().UnixNano(), c.seq, sufix)
	segell, err := c.caixa.Tanca(b, ad(name))
	if err != nil {
		return err
	}
	// Written whole under another name, then renamed: the worker never
	// reads half a mail.
	tmp := filepath.Join(c.dir, name+".tmp")
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(segell)
	if c.compartida { // the group of the folder, the sender's, reads it
		err = errors.Join(err, f.Chmod(0o640))
	}
	err = errors.Join(err, f.Sync(), f.Close())
	if err == nil {
		err = os.Rename(tmp, filepath.Join(c.dir, name))
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	c.pendents++
	select {
	case c.desperta <- struct{}{}:
	default:
	}
	return nil
}

// Pendents says how many mails wait.
func (c *Cua) Pendents() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.pendents
}

func (c *Cua) treu(name string) {
	if os.Remove(filepath.Join(c.dir, name)) == nil {
		c.mu.Lock()
		c.pendents--
		c.mu.Unlock()
	}
}

// llegeix opens one mail of the queue.
func (c *Cua) llegeix(name string) (identitat.Missatge, error) {
	var m identitat.Missatge
	fi, err := os.Lstat(filepath.Join(c.dir, name))
	if err != nil {
		return m, err
	}
	if !fi.Mode().IsRegular() || fi.Size() > midaMax {
		return m, errors.New("cua: fitxer estrany")
	}
	segell, err := os.ReadFile(filepath.Join(c.dir, name))
	if err != nil {
		return m, err
	}
	b, err := c.caixa.Obre(segell, ad(name))
	if err != nil {
		return m, err
	}
	return m, json.Unmarshal(b, &m)
}

// Espera says whether a mail of this template to this address still waits. It
// implements identitat.CorreuEnEspera, also for who only puts mails in.
func (c *Cua) Espera(plantilla, a string) (bool, error) {
	names, err := c.noms()
	if err != nil {
		return false, err
	}
	for _, name := range names {
		m, err := c.llegeix(name)
		if errors.Is(err, os.ErrNotExist) {
			continue // it has just gone out
		}
		if err != nil {
			return false, err
		}
		if m.Plantilla == plantilla && m.A == a {
			return true, nil
		}
	}
	return false, nil
}

// Treballa sends the mails that wait, one at a time and oldest first, until
// ctx is done. A mail that fails is tried again later, with longer waits,
// and does not hold back the ones behind it. It is the only worker: run one.
func (c *Cua) Treballa(ctx context.Context) {
	type estat struct {
		intents int
		quan    time.Time // not before
	}
	fallats := map[string]*estat{}
	for {
		names, err := c.noms()
		if err != nil {
			c.log("cua: no es pot llegir la carpeta")
		}
		ara := c.ara()
		seguent := time.Time{}
		vius := map[string]bool{}
		for _, name := range names {
			if ctx.Err() != nil {
				return
			}
			vius[name] = true
			t, _ := quan(name)
			if ara.Sub(t) > VidaAtura { // the longest life, whatever is inside
				c.treu(name)
				c.log("cua: un correu ha caducat sense enviar-se")
				continue
			}
			e := fallats[name]
			if e != nil && ara.Before(e.quan) {
				if seguent.IsZero() || e.quan.Before(seguent) {
					seguent = e.quan
				}
				continue
			}
			m, err := c.llegeix(name)
			if err != nil {
				c.treu(name)
				c.log("cua: un correu no es pot llegir i es descarta")
				continue
			}
			if ara.Sub(t) > Vida(m.Plantilla) {
				c.treu(name)
				c.log("cua: un correu ha caducat sense enviar-se")
				continue
			}
			if err := c.dins.Envia(m); err != nil {
				if e == nil {
					e = &estat{}
					fallats[name] = e
				}
				e.intents++
				e.quan = c.ara().Add(c.espera(e.intents))
				if seguent.IsZero() || e.quan.Before(seguent) {
					seguent = e.quan
				}
				c.log("cua: un correu ha fallat (" + m.Plantilla + ", intent " + strconv.Itoa(e.intents) + ")")
				continue
			}
			c.treu(name)
		}
		for name := range fallats {
			if !vius[name] {
				delete(fallats, name)
			}
		}
		var timer <-chan time.Time
		if !seguent.IsZero() {
			timer = time.After(max(seguent.Sub(c.ara()), time.Millisecond))
		}
		if c.compartida { // nobody wakes this program: it looks
			timer = time.After(mirada)
		}
		select {
		case <-ctx.Done():
			return
		case <-c.desperta:
		case <-timer:
		}
	}
}
