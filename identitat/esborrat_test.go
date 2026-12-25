package identitat_test

import (
	"errors"
	"maps"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/qtorb/9xadn/adapter/argon2id"
	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/adapter/contrasenyes"
	"github.com/qtorb/9xadn/identitat"
)

// Erasing an account and its organism (B6 of doc 33). SYNTHETIC accounts.

const nova = "nova@example.org"

// record is the port Esborrats in memory.
type record struct {
	m       map[string]int64
	crides  int
	fallaEn string
}

func (r *record) falla(que string) error {
	if r.fallaEn == que {
		return errors.New("falla de prova")
	}
	return nil
}
func (r *record) Recorda(ref string, ara int64) error {
	if err := r.falla("recorda"); err != nil {
		return err
	}
	r.m[ref] = ara
	return nil
}
func (r *record) Recordats() (map[string]int64, error) { return maps.Clone(r.m), r.falla("recordats") }
func (r *record) Oblida(des int64) error {
	maps.DeleteFunc(r.m, func(_ string, t int64) bool { return t <= des })
	return nil
}
func (r *record) Crida() error { r.crides++; return nil }

// correuTrencat fails for one template.
// With espera, the mail that stops an erasure waits in the queue.
type correuTrencat struct {
	identitat.Correu
	no     string
	espera bool
}

func (c *correuTrencat) Espera(plantilla, a string) (bool, error) {
	return c.espera && (plantilla == "esborrat_demanat" || plantilla == "esborrat_reprogramat") && a == nova, nil
}

func (c *correuTrencat) Envia(m identitat.Missatge) error {
	if m.Plantilla == c.no {
		return errors.New("falla de prova")
	}
	return c.Correu.Envia(m)
}

type bancE struct {
	*banc
	rec    *record
	ct     *correuTrencat
	secret []byte
	cfg    identitat.Config
}

// engega builds the service again over the same store, as a restart does.
func (b *bancE) engega() {
	k, err := caixa.Nova(make([]byte, 32))
	if err != nil {
		b.t.Fatal(err)
	}
	b.s = identitat.Nou(identitat.Ports{Comptes: b.m, Correu: b.ct, Caixa: k, Rellotge: b.r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova(), Esborrats: b.rec}, b.cfg)
}

// nouBancE has the account of the administrator, with no place of the
// sign-ups, and the one of nova, in b01.
func nouBancE(t *testing.T) (b *bancE, sessio string) {
	t.Helper()
	cfg, _ := obert("b01", "b02")
	b = &bancE{banc: nouBanc(t, cfg), rec: &record{m: map[string]int64{}}, cfg: cfg}
	b.ct = &correuTrencat{Correu: b.correu}
	b.engega()
	tk, err := b.s.AltaDemana(nova, avisV, "ca", true, "", ip)
	if err != nil {
		t.Fatal(err)
	}
	if sessio, err = b.s.AltaCodi(tk, codiDe(t, b.banc, nova), pw2, ip); err != nil {
		t.Fatal(err)
	}
	// With the authenticator app on: the account that has only the codes by
	// mail is in TestEsborratCorreu.
	b.secret, _ = activaTOTP(t, b.banc, sessio, nova)
	if sessio, err = b.entraNova(); err != nil {
		t.Fatal(err)
	}
	b.correus()
	return b, sessio
}

// codi is a fresh code: the clock goes one step on.
func (b *bancE) codi() string {
	b.r.t += 30
	return identitat.CodiTOTP(b.secret, b.r.t)
}

func (b *bancE) entraNova() (string, error) {
	repte, err := b.s.Entra(nova, pw2, ip)
	if err != nil {
		return "", err
	}
	return b.s.SegonFactor(repte, b.codi(), ip)
}

func (b *bancE) demana(ses string) (testimoni string, fi int64) {
	b.t.Helper()
	fi, copies, err := b.s.DemanaEsborrat(ses, pw2, b.codi(), ip)
	if err != nil {
		b.t.Fatal(err)
	}
	if fi != b.r.t+7*dia || copies != b.r.t+30*dia {
		b.t.Fatalf("dates: %d %d at %d", fi, copies, b.r.t)
	}
	ms := b.correus()
	if plantilles(ms) != "esborrat_demanat" || ms[0].A != nova {
		b.t.Fatalf("mails: %+v", ms)
	}
	return ms[0].Vars["testimoni"], fi
}

func (b *bancE) avisos() {
	b.t.Helper()
	if err := b.s.Avisos(); err != nil {
		b.t.Fatal(err)
	}
}

// venciments is what the task has done before it asks what there is to do.
func (b *bancE) venciments() {
	b.t.Helper()
	if err := b.s.TancaVencuts(); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bancE) feines() string {
	b.t.Helper()
	fs, err := b.s.Feines()
	if err != nil {
		b.t.Fatal(err)
	}
	var out []string
	for _, f := range fs {
		v := "pausa "
		if f.Buida {
			v = "buida "
		}
		out = append(out, v+f.Placa)
	}
	return strings.Join(out, ",")
}

// refB01 is the reference the task is given with the order to empty b01.
func (b *bancE) refB01() string {
	b.t.Helper()
	c, err := b.m.Llegeix(nova)
	if err != nil {
		return "0000000000000000"
	}
	return c.Ref
}

func (b *bancE) compte() identitat.Compte {
	b.t.Helper()
	c, err := b.m.Llegeix(nova)
	if err != nil {
		b.t.Fatal(err)
	}
	return c
}

func TestEsborratSencer(t *testing.T) {
	b, ses := nouBancE(t)
	admin, _ := b.m.Llegeix(id)
	ref := b.compte().Ref
	_, fi := b.demana(ses)
	if b.rec.crides != 1 || b.feines() != "pausa b01" {
		t.Fatalf("after the request: %d calls, %q", b.rec.crides, b.feines())
	}
	// Every session is closed; the person may sign in and sees the date.
	if _, err := b.s.Sessio(ses); !errors.Is(err, identitat.ErrSessio) {
		t.Fatalf("the session is still open: %v", err)
	}
	ses, err := b.entraNova()
	if err != nil {
		t.Fatal(err)
	}
	if v, err := b.s.Sessio(ses); err != nil || v.Esborrat != fi || v.EsborratCopies != fi+23*dia || v.Placa != "b01" {
		t.Fatalf("view: %+v %v", v, err)
	}
	// The organism can be downloaded; nothing else changes.
	if err := b.s.Exportacio(ses, ip); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.s.DemanaEsborrat(ses, pw2, b.codi(), ip); !errors.Is(err, identitat.ErrEstat) {
		t.Fatalf("asked twice: %v", err)
	}
	if err := b.s.CanviaContrasenya(ses, pw2, b.codi(), pw, ip); !errors.Is(err, identitat.ErrEstat) {
		t.Fatalf("password changed: %v", err)
	}
	if _, err := b.s.NouTOTP(ses, pw2, b.codi(), ip); !errors.Is(err, identitat.ErrEstat) {
		t.Fatalf("new TOTP: %v", err)
	}
	if err := b.s.DemanaRecuperacio(nova, ip); err != nil || b.compte().Recuperacio != nil {
		t.Fatalf("a recovery started: %v", err)
	}
	// The word of the task does not bring the erasure forward.
	if err := b.s.Buidada("b01", b.refB01()); !errors.Is(err, identitat.ErrEstat) {
		t.Fatalf("emptied before the time: %v", err)
	}
	if err := b.s.Pausada("b01"); err != nil {
		t.Fatal(err)
	}
	if b.feines() != "pausa b01" {
		t.Fatalf("the pause is not kept: %q", b.feines())
	}
	b.correus()

	// One second before the 7 days, nothing. At the 7 days, closed.
	b.r.t = fi - 1
	b.avisos()
	b.venciments()
	if b.compte().Esborrat.Tancat != 0 || b.feines() != "pausa b01" {
		t.Fatal("closed before the time")
	}
	// The server does not close it by itself: only the task does.
	b.r.t = fi
	b.avisos()
	if b.compte().Esborrat.Tancat != 0 {
		t.Fatal("the server closed the account")
	}
	b.venciments()
	if b.feines() != "buida b01" || b.rec.crides != 1 {
		t.Fatalf("at the 7 days: %q, %d calls", b.feines(), b.rec.crides)
	}
	if _, err := b.s.Sessio(ses); !errors.Is(err, identitat.ErrSessio) {
		t.Fatalf("a session after the 7 days: %v", err)
	}
	if _, err := b.entraNova(); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("a sign-in after the 7 days: %v", err)
	}
	if err := b.s.DemanaRestabliment(nova, ip); err != nil {
		t.Fatal(err)
	}
	// Until the folder is empty the account and the place stay, and no
	// mail says that it is done.
	b.r.t += dia
	b.avisos()
	if p, _ := b.m.Places(); p["b01"] != nova || len(b.correus()) != 0 || len(b.rec.m) != 0 {
		t.Fatalf("done without the task: %v", p)
	}
	// Nor does the receipt of somebody else.
	for _, r := range []string{"", "0000000000000000", admin.Ref} {
		if err := b.s.Buidada("b01", r); !errors.Is(err, identitat.ErrEstat) {
			t.Fatalf("emptied with the receipt %q: %v", r, err)
		}
	}
	if err := b.s.Buidada("b01", b.refB01()); err != nil {
		t.Fatal(err)
	}
	if b.feines() != "" {
		t.Fatalf("still to do: %q", b.feines())
	}
	b.avisos()
	ms := b.correus()
	if plantilles(ms) != "esborrat_fet" || ms[0].A != nova || ms[0].Vars["copies"] == "" {
		t.Fatalf("mails: %+v", ms)
	}
	if _, err := b.m.Llegeix(nova); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Fatalf("the account is there: %v", err)
	}
	if p, _ := b.m.Places(); len(p) != 0 {
		t.Fatalf("the place is not free: %v", p)
	}
	if b.rec.m[ref] != b.r.t || len(b.rec.m) != 1 {
		t.Fatalf("reference not kept: %v", b.rec.m)
	}
	// The log keeps the reference and never the address.
	reg, _ := b.m.Registre()
	fet := false
	for _, e := range reg {
		if strings.Contains(e.Compte+e.Resultat+e.Tipus, "nova") {
			t.Fatalf("the address is in the log: %+v", e)
		}
		fet = fet || e.Tipus == "compte_esborrat" && e.Compte == ref
	}
	if err := identitat.VerificaRegistre(reg); err != nil || !fet {
		t.Fatalf("log: %v, erased %v", err, fet)
	}
	// The other account is byte for byte what it was.
	if a, err := b.m.Llegeix(id); err != nil || a.Versio != admin.Versio {
		t.Fatalf("another account changed: %v", err)
	}
	// The place and the mailbox are free: the same address signs up again,
	// as someone new.
	neix(t, b.banc, nova, "198.51.100.9")
	if c := b.compte(); c.Ref == ref || c.Placa != "b01" || c.Esborrat != nil {
		t.Fatalf("the new account: %+v", c)
	}
	// The reference goes when the last copy is gone: 30 days in all.
	b.r.t = b.rec.m[ref] + 23*dia - 1
	b.avisos()
	if len(b.rec.m) != 1 {
		t.Fatal("forgotten too soon")
	}
	b.r.t++
	b.avisos()
	if len(b.rec.m) != 0 {
		t.Fatal("not forgotten")
	}
}

func TestEsborratCredencials(t *testing.T) {
	b, ses := nouBancE(t)
	if _, _, err := b.s.DemanaEsborrat(ses, "una altra cosa ben llarga", b.codi(), ip); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("wrong password: %v", err)
	}
	b.r.t += 60
	if _, _, err := b.s.DemanaEsborrat(ses, pw2, "000000", ip); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("wrong code: %v", err)
	}
	if _, _, err := b.s.DemanaEsborrat("", pw2, b.codi(), ip); !errors.Is(err, identitat.ErrSessio) {
		t.Fatalf("no session: %v", err)
	}
	if c := b.compte(); c.Esborrat != nil || c.PausaPendent || len(b.correus()) != 0 || b.rec.crides != 0 {
		t.Fatalf("something started: %+v", c.Esborrat)
	}
	// The mail with the way to stop it does not go out: nothing starts.
	b.ct.no = "esborrat_demanat"
	if _, _, err := b.s.DemanaEsborrat(ses, pw2, b.codi(), ip); err == nil {
		t.Fatal("started with no mail")
	}
	if b.compte().Esborrat != nil {
		t.Fatal("started with no mail")
	}
	if _, err := b.s.Sessio(ses); err != nil {
		t.Fatalf("the session was closed: %v", err)
	}
}

// The account of the administrator, with the Xen #1 or with no place, can
// never be erased here, whatever is asked or marked.
func TestEsborratMaiElXen1(t *testing.T) {
	b, _ := nouBancE(t)
	for _, placa := range []string{"", "x1"} {
		c, _ := b.m.Llegeix(id)
		if placa != "" {
			if _, err := b.s.PosaPlaca(c.Ref, placa); err != nil {
				t.Fatal(err)
			}
		}
		ses := b.sessio()
		if _, _, err := b.s.DemanaEsborrat(ses, pw, b.totp(), ip); !errors.Is(err, identitat.ErrProtegit) {
			t.Fatalf("place %q: %v", placa, err)
		}
		// Even if the mark got there, no step goes on.
		c, _ = b.m.Llegeix(id)
		net := c.Esborrat
		c.Esborrat = &identitat.Esborrat{Demanat: 1, Fi: 2, Tancat: 3, Buidat: 4}
		if err := b.m.Desa(c); err != nil {
			t.Fatal(err)
		}
		if err := b.s.Avisos(); !errors.Is(err, identitat.ErrProtegit) {
			t.Fatalf("place %q: %v", placa, err)
		}
		if b.feines() != "" {
			t.Fatalf("place %q: %q", placa, b.feines())
		}
		c, err := b.m.Llegeix(id)
		if err != nil {
			t.Fatalf("place %q: erased: %v", placa, err)
		}
		c.Esborrat = net
		if err := b.m.Desa(c); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{"x1", "", "b00", "b1", "../b01"} {
		if err := b.s.Buidada(p, b.refB01()); !errors.Is(err, identitat.ErrProtegit) {
			t.Errorf("buidada %q: %v", p, err)
		}
		if err := b.s.Pausada(p); !errors.Is(err, identitat.ErrProtegit) {
			t.Errorf("pausada %q: %v", p, err)
		}
	}
	if err := b.s.Buidada("b02", b.refB01()); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Errorf("a free place: %v", err)
	}
}

func TestEsborratAturat(t *testing.T) {
	// From the mail: every session is closed, also the one of whoever asked.
	b, ses := nouBancE(t)
	tk, fi := b.demana(ses)
	ses, err := b.entraNova()
	if err != nil {
		t.Fatal(err)
	}
	for _, mal := range []string{"", "x", tk[:len(tk)-1], ses} {
		if err := b.s.AturaEsborrat(mal, ip); !errors.Is(err, identitat.ErrTestimoni) {
			t.Fatalf("link %q: %v", mal, err)
		}
	}
	b.r.t = fi - 1
	if err := b.s.AturaEsborrat(tk, ip); err != nil {
		t.Fatal(err)
	}
	if plantilles(b.correus()) != "esborrat_aturat" {
		t.Fatal("no mail")
	}
	if _, err := b.s.Sessio(ses); !errors.Is(err, identitat.ErrSessio) {
		t.Fatalf("a session stays open: %v", err)
	}
	if err := b.s.AturaEsborrat(tk, ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("the link twice: %v", err)
	}
	b.r.t = fi + 10*dia
	b.avisos()
	b.venciments()
	if b.compte().Esborrat != nil {
		t.Fatal("it goes on after it was stopped")
	}
	// The task had not been there: the organism is paused all the same, once.
	if b.feines() != "pausa b01" {
		t.Fatalf("to do: %q", b.feines())
	}
	if err := b.s.Pausada("b01"); err != nil || b.feines() != "" {
		t.Fatalf("to do: %q %v", b.feines(), err)
	}

	// From the session: the session stays.
	ses, err = b.entraNova()
	if err != nil {
		t.Fatal(err)
	}
	if err := b.s.AturaEsborratSessio(ses, ip); !errors.Is(err, identitat.ErrEstat) {
		t.Fatalf("nothing to stop: %v", err)
	}
	tk, fi = b.demana(ses)
	if ses, err = b.entraNova(); err != nil {
		t.Fatal(err)
	}
	if err := b.s.AturaEsborratSessio(ses, ip); err != nil {
		t.Fatal(err)
	}
	if v, err := b.s.Sessio(ses); err != nil || v.Esborrat != 0 {
		t.Fatalf("view: %+v %v", v, err)
	}
	b.correus()

	// Past the 7 days it can still be stopped until the task closes it, both
	// ways: after a restore the task waits (S32). Once closed, neither does.
	for _, sessio := range []bool{false, true} {
		tk, fi = b.demana(ses)
		b.r.t = fi + dia
		b.avisos()
		if ses, err = b.entraNova(); err != nil {
			t.Fatal(err)
		}
		if sessio {
			err = b.s.AturaEsborratSessio(ses, ip)
		} else {
			err = b.s.AturaEsborrat(tk, ip)
		}
		if err != nil {
			t.Fatalf("not closed yet, session %v: %v", sessio, err)
		}
		b.correus()
		if ses, err = b.entraNova(); err != nil {
			t.Fatal(err)
		}
	}
	tk, fi = b.demana(ses)
	if ses, err = b.entraNova(); err != nil {
		t.Fatal(err)
	}
	b.r.t = fi
	b.venciments()
	for range 2 {
		if err := b.s.AturaEsborrat(tk, ip); !errors.Is(err, identitat.ErrTestimoni) {
			t.Fatalf("stopped too late: %v", err)
		}
		if err := b.s.AturaEsborratSessio(ses, ip); !errors.Is(err, identitat.ErrSessio) {
			t.Fatalf("stopped too late: %v", err)
		}
		b.avisos()
	}
}

// A cut at any step of the last round is taken again, the mail goes once,
// and a mail that never goes out does not keep the account for ever.
func TestEsborratTallat(t *testing.T) {
	b, ses := nouBancE(t)
	_, fi := b.demana(ses)
	b.r.t = fi
	b.venciments()
	if err := b.s.Buidada("b01", b.refB01()); err != nil {
		t.Fatal(err)
	}
	// The reference cannot be written: nothing is erased.
	b.rec.fallaEn = "recorda"
	if err := b.s.Avisos(); err == nil {
		t.Fatal("no error")
	}
	b.compte()
	if len(b.correus()) != 0 {
		t.Fatal("the mail went out before the reference was kept")
	}
	b.rec.fallaEn = ""
	// The mail fails for a day; then the account goes without it.
	b.ct.no = "esborrat_fet"
	b.r.t = fi + dia - 1
	if err := b.s.Avisos(); err == nil {
		t.Fatal("no error")
	}
	b.compte()
	b.r.t++
	b.avisos()
	if _, err := b.m.Llegeix(nova); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Fatalf("still there: %v", err)
	}
	reg, _ := b.m.Registre()
	if e := reg[len(reg)-1]; e.Tipus != "compte_esborrat" || e.Resultat != "correu fallat" {
		t.Fatalf("log: %+v", e)
	}
}

// A copy of the database of the third day, restored after the account was
// erased, does not bring it back; one that was not erased is not touched.
func TestEsborratRestaurat(t *testing.T) {
	t.Run("abans de demanar-ho", func(t *testing.T) { restaurat(t, false) })
	t.Run("del dia 5, restaurada el 10", func(t *testing.T) { restaurat(t, true) })
}

func restaurat(t *testing.T, dia5 bool) {
	b, ses := nouBancE(t)
	vell := b.compte()
	_, fi := b.demana(ses)
	if dia5 {
		b.r.t = fi - 2*dia
		vell = b.compte()
	}
	b.r.t = fi
	b.venciments()
	if err := b.s.Buidada("b01", b.refB01()); err != nil {
		t.Fatal(err)
	}
	b.avisos()
	b.correus()
	b.r.t += 3 * dia

	vell.Versio = 0
	vell.Sessions = []identitat.Sessio{{Hash: []byte("vella"), Creada: b.r.t, Usada: b.r.t}}
	if err := b.m.Desa(vell); err != nil {
		t.Fatal(err)
	}
	b.engega()
	b.rec.fallaEn = "recordats"
	if _, err := b.s.ReaplicaEsborrats(); err == nil {
		t.Fatal("the list cannot be read and nobody says so")
	}
	b.rec.fallaEn = ""
	if n, err := b.s.ReaplicaEsborrats(); n != 1 || err != nil {
		t.Fatalf("%d %v", n, err)
	}
	if n, err := b.s.ReaplicaEsborrats(); n != 0 || err != nil {
		t.Fatalf("twice: %d %v", n, err)
	}
	if _, err := b.entraNova(); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("it signs in: %v", err)
	}
	if len(b.compte().Sessions) != 0 || b.feines() != "buida b01" {
		t.Fatalf("to do: %q", b.feines())
	}
	if err := b.s.Buidada("b01", b.refB01()); err != nil {
		t.Fatal(err)
	}
	b.avisos()
	if _, err := b.m.Llegeix(nova); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Fatalf("still there: %v", err)
	}
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("a second mail: %+v", ms)
	}
	if _, err := b.m.Llegeix(id); err != nil {
		t.Fatal(err)
	}
}

// Without the port there is no task that empties places: nothing is promised.
func TestEsborratSensePort(t *testing.T) {
	cfg, _ := obert("b01")
	b := nouBanc(t, cfg)
	ses := neix(t, b, nova, ip)
	if _, _, err := b.s.DemanaEsborrat(ses, pw2, "000000", ip); !errors.Is(err, identitat.ErrSenseEsborrats) {
		t.Fatal(err)
	}
}

// No date is later than the last day of the copies of the beta.
func TestEsborratFinalDeLaBeta(t *testing.T) {
	b, ses := nouBancE(t)
	b.cfg.CopiesFins = b.r.t + 20*dia
	b.engega()
	if _, copies, err := b.s.DemanaEsborrat(ses, pw2, b.codi(), ip); err != nil || copies != b.cfg.CopiesFins {
		t.Fatalf("%d %v", copies, err)
	}
}

// S17: the first download of the day is told by mail, and only that one.
func TestExportacioAvisa(t *testing.T) {
	b, ses := nouBancE(t)
	des := b.r.t
	for i := range 3 {
		b.r.t = des + int64(i)*4000
		if err := b.s.Exportacio(ses, ip); err != nil {
			t.Fatal(err)
		}
	}
	ms := b.correus()
	if plantilles(ms) != "avis_exportacio" || ms[0].A != nova {
		t.Fatalf("mails: %+v", ms)
	}
	b.r.t = des + dia - 1
	if err := b.s.Exportacio(ses, ip); err != nil || len(b.correus()) != 0 {
		t.Fatalf("a second mail in a day: %v", err)
	}
	// The mail fails: the download goes on, and the next one tries again.
	b.r.t = des + dia
	b.ct.no = "avis_exportacio"
	if err := b.s.Exportacio(ses, ip); err != nil {
		t.Fatal(err)
	}
	b.ct.no = ""
	b.r.t++
	if err := b.s.Exportacio(ses, ip); err != nil || plantilles(b.correus()) != "avis_exportacio" {
		t.Fatalf("no mail the next day: %v", err)
	}
}

// rellotgeViu goes one second on every time it is read.
type rellotgeViu struct{ t atomic.Int64 }

func (r *rellotgeViu) Ara() int64 { return r.t.Add(1) }

// Stopping an erasure and emptying the place at the same time, around the
// end of the 7 days: either it was stopped and nobody empties the place, or
// it is closed and nothing stops it. The task is another process, with other
// locks over the same store.
func TestEsborratCursa(t *testing.T) {
	aturats, esborrats := 0, 0
	// 60 rounds as the scheduler wants, which on a machine with few processors
	// can give them all to the same side, and before them two with an order.
	const ordenades = 2
	for i := range ordenades + 60 {
		b, ses := nouBancE(t)
		tk, fi := b.demana(ses)
		rv := &rellotgeViu{}
		rv.t.Store(fi - int64(max(i-ordenades, 0)%12))
		k, err := caixa.Nova(make([]byte, 32))
		if err != nil {
			t.Fatal(err)
		}
		nou := func() *identitat.Servei {
			return identitat.Nou(identitat.Ports{Comptes: b.m, Correu: b.ct, Caixa: k, Rellotge: rv, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova(), Esborrats: b.rec}, b.cfg)
		}
		servidor, tasca := nou(), nou()
		var wg sync.WaitGroup
		var atura error
		buidades := 0
		aturaFeta, tancaFeta := make(chan struct{}), make(chan struct{})
		wg.Add(2)
		go func() {
			defer wg.Done()
			defer close(aturaFeta)
			if i == 0 {
				<-tancaFeta
			}
			for range 50 { // a conflict with the task: the person tries again
				if atura = servidor.AturaEsborrat(tk, ip); !errors.Is(atura, identitat.ErrConflicte) {
					return
				}
			}
		}()
		go func() {
			defer wg.Done()
			defer close(tancaFeta)
			if i == 1 {
				<-aturaFeta
			}
			for range 6 {
				_ = servidor.Avisos()
				if err := tasca.TancaVencuts(); err != nil && !errors.Is(err, identitat.ErrConflicte) {
					t.Error(err)
				}
				fs, err := tasca.Feines()
				if err != nil {
					t.Error(err)
				}
				for _, f := range fs {
					if f.Buida && tasca.Buidada(f.Placa, f.Ref) == nil {
						buidades++
					}
				}
			}
		}()
		wg.Wait()
		if err := servidor.Avisos(); err != nil { // the round after the last word of the task
			t.Fatal(err)
		}
		c, err := b.m.Llegeix(nova)
		switch {
		case atura == nil:
			aturats++
			if err != nil || c.Esborrat != nil || buidades != 0 {
				t.Fatalf("stopped, and yet: %v %+v, emptied %d times", err, c.Esborrat, buidades)
			}
		case errors.Is(atura, identitat.ErrTestimoni):
			esborrats++
			if !errors.Is(err, identitat.ErrNoTrobat) || buidades != 1 {
				t.Fatalf("closed, and yet: %v, emptied %d times", err, buidades)
			}
		default:
			t.Fatal(atura)
		}
	}
	if aturats == 0 || esborrats == 0 {
		t.Fatalf("only one side was tried: %d stopped, %d erased", aturats, esborrats)
	}
}

// The mail that stops the erasure does not go out: a day later it is in the
// log and the administrator knows, once. If it went out, nobody is told.
func TestEsborratCorreuNoSurt(t *testing.T) {
	for _, espera := range []bool{true, false} {
		b, ses := nouBancE(t)
		b.cfg.Alerta = "alerta@example.org"
		b.engega()
		b.ct.espera = espera
		_, fi := b.demana(ses)
		b.r.t = fi - 6*dia - 1
		b.avisos()
		if len(b.correus()) != 0 {
			t.Fatal("told too soon")
		}
		b.r.t++
		b.avisos()
		b.avisos()
		ms := b.correus()
		reg, _ := b.m.Registre()
		e := reg[len(reg)-1]
		if e.Tipus != "esborrat_correu" || e.Compte != b.compte().Ref {
			t.Fatalf("log: %+v", e)
		}
		if !espera {
			if len(ms) != 0 || e.Resultat != "ok" {
				t.Fatalf("mails: %+v, log %+v", ms, e)
			}
			continue
		}
		if plantilles(ms) != "avis_esborrat" || ms[0].A != "alerta@example.org" || ms[0].Vars["compte"] != e.Compte || e.Resultat != "correu fallat" {
			t.Fatalf("mails: %+v, log %+v", ms, e)
		}
	}
}
