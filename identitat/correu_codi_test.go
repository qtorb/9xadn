package identitat_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

// Accounts whose second factor is a code by mail (docs/builder/53).
// SYNTHETIC accounts.

// codiCorreu gives what the last mail of plantilla to a carries: its code,
// or its link.
func codiCorreu(t *testing.T, b *banc, a, plantilla string) string {
	t.Helper()
	all, err := b.correu.Tots()
	if err != nil {
		t.Fatal(err)
	}
	for i := len(all) - 1; i >= 0; i-- {
		if all[i].A == a && all[i].Plantilla == plantilla {
			return all[i].Vars["codi"] + all[i].Vars["testimoni"]
		}
	}
	t.Fatalf("no mail %s for %s", plantilla, a)
	return ""
}

func dolent(codi string) string {
	if codi == "123456" {
		return "654321"
	}
	return "123456"
}

// activaTOTP turns the authenticator app on in the session ses, which it
// closes.
func activaTOTP(t *testing.T, b *banc, ses, a string) (secret []byte, codis []string) {
	t.Helper()
	if err := b.s.CodiPerTOTP(ses, ip); err != nil {
		t.Fatal(err)
	}
	uri, err := b.s.NouTOTP(ses, pw2, codiCorreu(t, b, a, "codi_totp"), ip)
	if err != nil {
		t.Fatal(err)
	}
	secret = secretDe(t, uri)
	if codis, err = b.s.ConfirmaTOTP(ses, identitat.CodiTOTP(secret, b.r.t), ip); err != nil {
		t.Fatal(err)
	}
	return secret, codis
}

// nouBancC has the account of the administrator, with a TOTP and no place,
// and the one of nova, with the codes by mail.
func nouBancC(t *testing.T) (*banc, string) {
	t.Helper()
	cfg, _ := obert("b01", "b02", "b03")
	b := nouBanc(t, cfg)
	ses := neix(t, b, nova, ip)
	b.correus()
	return b, ses
}

func (b *banc) repteNova() (repte, codi string) {
	b.t.Helper()
	repte, segon, err := b.s.EntraSegon(nova, pw2, ip)
	if err != nil || segon != identitat.SegonCorreu {
		b.t.Fatalf("sign-in: %q %v", segon, err)
	}
	return repte, codiCorreu(b.t, b, nova, "codi_entrada")
}

func (b *banc) canvia(id string, f func(c *identitat.Compte)) {
	b.t.Helper()
	c, err := b.m.Llegeix(id)
	if err != nil {
		b.t.Fatal(err)
	}
	f(&c)
	if err := b.m.Desa(c); err != nil {
		b.t.Fatal(err)
	}
}

func vol(t *testing.T, que string, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("%s: %v, want %v", que, err, want)
	}
}

// A mail goes out only after the right password. The code is good once, for
// 10 minutes and 5 tries, and only with the sign-in that asked for it.
func TestCodiEntrada(t *testing.T) {
	b, _ := nouBancC(t)
	_, _, err := b.s.EntraSegon(nova, pw, ip)
	vol(t, "wrong password", err, identitat.ErrCredencial)
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("a wrong password sent %s", plantilles(ms))
	}
	b.r.t += 60
	repte, codi := b.repteNova()
	if ms := b.correus(); plantilles(ms) != "codi_entrada" || len(codi) != 6 || ms[0].A != nova {
		t.Fatalf("mails: %+v", ms)
	}
	c, _ := b.m.Llegeix(nova)
	if raw, _ := json.Marshal(c); strings.Contains(string(raw), `"`+codi+`"`) {
		t.Fatal("the code is stored in clear")
	}
	_, err = b.s.SegonFactor(repte, dolent(codi), ip)
	vol(t, "wrong code", err, identitat.ErrCredencial)
	if _, err := b.s.SegonFactor(repte, codi, ip); err != nil {
		t.Fatal(err)
	}
	_, err = b.s.SegonFactor(repte, codi, ip)
	vol(t, "a code twice", err, identitat.ErrTestimoni)

	// A new one drops the one before, and each goes with its own sign-in.
	r1, c1 := b.repteNova()
	r2, c2 := b.repteNova()
	_, err = b.s.SegonFactor(r1, c1, ip)
	vol(t, "the code before", err, identitat.ErrTestimoni)
	if c1 != c2 {
		_, err = b.s.SegonFactor(r2, c1, ip)
		vol(t, "the code before, with the new sign-in", err, identitat.ErrCredencial)
	}
	// Ten minutes: a second before it is good, and then it is not.
	b.r.t += 599
	if _, err := b.s.SegonFactor(r2, c2, ip); err != nil {
		t.Fatalf("a second before the end: %v", err)
	}
	r3, c3 := b.repteNova()
	b.r.t += 600
	_, err = b.s.SegonFactor(r3, c3, ip)
	vol(t, "ten minutes later", err, identitat.ErrTestimoni)
	// Five tries.
	b.r.t += 3600
	r4, c4 := b.repteNova()
	for range 5 {
		_, err = b.s.SegonFactor(r4, dolent(c4), ip)
		vol(t, "wrong code", err, identitat.ErrCredencial)
	}
	_, err = b.s.SegonFactor(r4, c4, ip)
	vol(t, "the right one after five", err, identitat.ErrTestimoni)
	// Nothing of it in the log.
	reg, _ := b.m.Registre()
	for _, e := range reg {
		for _, x := range []string{codi, c1, c2, c3, c4, nova} {
			if x == e.Resultat || strings.Contains(e.Tipus+e.Resultat, x) {
				t.Fatalf("the log says %q: %+v", x, e)
			}
		}
	}
}

// One right try among many at once.
func TestCodiEntradaAlhora(t *testing.T) {
	b, _ := nouBancC(t)
	repte, codi := b.repteNova()
	var wg sync.WaitGroup
	var mu sync.Mutex
	bons := 0
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := b.s.SegonFactor(repte, codi, ip); err == nil {
				mu.Lock()
				bons++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if bons != 1 {
		t.Fatalf("one code opened %d sessions", bons)
	}
}

// Ten wrong codes in an hour lock the account, whatever passwords come in
// between; a new password by the link of the mail opens it again.
func TestCodiBloqueig(t *testing.T) {
	b, ses := nouBancC(t)
	for i := range 2 {
		repte, codi := b.repteNova()
		if i == 1 { // a link asked for before the lock
			if err := b.s.DemanaRestabliment(nova, ip); err != nil {
				t.Fatal(err)
			}
		}
		for range 5 {
			_, err := b.s.SegonFactor(repte, dolent(codi), ip)
			vol(t, "wrong code", err, identitat.ErrCredencial)
		}
	}
	b.correus()
	var e identitat.ErrEspera
	if _, _, err := b.s.EntraSegon(nova, pw2, ip); !errors.As(err, &e) || e.Fins != b.r.t+15*60 {
		t.Fatalf("after ten wrong codes: %v", err)
	}
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("a locked account got %s", plantilles(ms))
	}
	if err := b.s.CodiPerTOTP(ses, ip); !errors.As(err, &e) {
		t.Fatalf("a code for the app with the account locked: %v", err)
	}
	if _, err := b.s.Sessio(ses); err != nil {
		t.Fatalf("the open session: %v", err)
	}
	if err := b.s.Restableix(codiCorreu(t, b, nova, "restabliment_correu"), "", pw, ip); err != nil {
		t.Fatalf("the link, with the account locked: %v", err)
	}
	if _, _, err := b.s.EntraSegon(nova, pw, ip); err != nil {
		t.Fatalf("with the new password: %v", err)
	}
}

// 5 codes an hour and 15 a day for one account, for whatever they are. Over
// it, the last one sent is still good. A reset starts the count again.
func TestCodisLimit(t *testing.T) {
	b, ses := nouBancC(t)
	t0 := b.r.t
	var repte, codi string
	for range 4 {
		repte, codi = b.repteNova()
		b.r.t++
	}
	if err := b.s.CodiPerTOTP(ses, ip); err != nil {
		t.Fatal(err)
	}
	b.r.t++
	b.correus()
	var e identitat.ErrEspera
	if _, _, err := b.s.EntraSegon(nova, pw2, ip); !errors.As(err, &e) || e.Fins != t0+3600 {
		t.Fatalf("sixth in an hour, to sign in: %v", err)
	}
	if err := b.s.CodiPerTOTP(ses, ip); !errors.As(err, &e) || e.Fins != t0+3600 {
		t.Fatalf("sixth in an hour, for the app: %v", err)
	}
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("over the limit: %s", plantilles(ms))
	}
	if _, err := b.s.NouTOTP(ses, pw2, codiCorreu(t, b, nova, "codi_totp"), ip); err != nil {
		t.Fatalf("the last one sent: %v", err)
	}
	_, _ = repte, codi
	// The same for a sign-in.
	b.r.t = t0 + 3600 + 10
	for range 5 {
		repte, codi = b.repteNova()
	}
	if _, _, err := b.s.EntraSegon(nova, pw2, ip); !errors.As(err, &e) {
		t.Fatalf("sixth of the second hour: %v", err)
	}
	if _, err := b.s.SegonFactor(repte, codi, ip); err != nil {
		t.Fatalf("the last one sent: %v", err)
	}
	b.r.t += 3600
	for range 5 {
		b.repteNova()
	}
	b.r.t += 3600
	if _, _, err := b.s.EntraSegon(nova, pw2, ip); !errors.As(err, &e) || e.Fins != t0+dia {
		t.Fatalf("sixteenth in a day: %v", err)
	}
	// Whoever knows the password cannot keep the owner out: the reset.
	if err := b.s.DemanaRestabliment(nova, ip); err != nil {
		t.Fatal(err)
	}
	if err := b.s.Restableix(codiCorreu(t, b, nova, "restabliment_correu"), "", pw2, ip); err != nil {
		t.Fatal(err)
	}
	b.repteNova()
}

// 60 codes a clock hour over every account: one line in the log, the ones
// sent stay good, and neither the sign-ups nor an account with a TOTP
// notice. A mail that fails does not count.
func TestCodisTopall(t *testing.T) {
	var places []string
	for i := range 13 {
		places = append(places, fmt.Sprintf("b%02d", i+1))
	}
	cfg, _ := obert(places...)
	b := nouBanc(t, cfg)
	b.r.t += 600
	for i := range 12 {
		neix(t, b, fmt.Sprintf("u%d@example.org", i), fmt.Sprintf("203.0.%d.1", i))
	}
	entra := func(i int) (string, error) {
		r, _, err := b.s.EntraSegon(fmt.Sprintf("u%d@example.org", i), pw2, ip)
		return r, err
	}
	var ultim string
	for i := range 60 {
		var err error
		if ultim, err = entra(i / 5); err != nil {
			t.Fatalf("code %d: %v", i+1, err)
		}
	}
	t13, err := b.s.AltaDemana(nova, avisV, "ca", true, "", "198.51.100.1")
	if err != nil {
		t.Fatalf("a sign-up with the codes of the hour spent: %v", err)
	}
	if _, err := b.s.AltaCodi(t13, codiDe(t, b, nova), pw2, "198.51.100.1"); err != nil {
		t.Fatal(err)
	}
	b.correus()
	var e identitat.ErrEspera
	for range 3 {
		if _, _, err := b.s.EntraSegon(nova, pw2, ip); !errors.As(err, &e) || e.Fins != inici+3600 {
			t.Fatalf("code 61: %v", err)
		}
	}
	if ms := b.correus(); plantilles(ms) != "avis_codis" || ms[0].A != "alerta@example.org" {
		t.Fatalf("over the cap: %+v", ms)
	}
	if es := entrades(t, b, "codis_topall", "ok"); len(es) != 1 || es[0].Compte != "" || es[0].IP != "" {
		t.Fatalf("log: %+v", es)
	}
	if _, err := b.s.SegonFactor(ultim, codiCorreu(t, b, "u11@example.org", "codi_entrada"), ip); err != nil {
		t.Fatalf("a code sent before the cap: %v", err)
	}
	if _, err := b.entra(pw, b.totp()); err != nil {
		t.Fatalf("an account with a TOTP: %v", err)
	}
	b.r.t = inici + 3600
	if _, _, err := b.s.EntraSegon(nova, pw2, ip); err != nil {
		t.Fatalf("the next hour: %v", err)
	}
}

// S35: a reset clears the count of the account, but not its part of the codes
// of everybody: three accounts of one person leave the others theirs.
func TestCodisPart(t *testing.T) {
	cfg, _ := obert("b01", "b02", "b03", "b04")
	b := nouBanc(t, cfg)
	b.r.t += 600
	var tres []string
	for i := range 3 {
		tres = append(tres, fmt.Sprintf("u%d@example.org", i))
		neix(t, b, tres[i], "203.0.113.1")
	}
	neix(t, b, nova, "198.51.100.1")
	b.correus()
	var e identitat.ErrEspera
	for _, a := range tres {
		pas := [2]string{pw2, pw}
		for volta := range 3 {
			contrasenya := pas[volta%2]
			for i := range 5 {
				_, _, err := b.s.EntraSegon(a, contrasenya, ip)
				if volta < 2 && err != nil {
					t.Fatalf("%s, code %d: %v", a, volta*5+i+1, err)
				}
				if volta == 2 && (!errors.As(err, &e) || e.Fins != inici+3600) {
					t.Fatalf("%s, over its part: %v", a, err)
				}
			}
			if volta == 2 {
				break
			}
			if err := b.s.DemanaRestabliment(a, ip); err != nil {
				t.Fatal(err)
			}
			if err := b.s.Restableix(codiCorreu(t, b, a, "restabliment_correu"), "", pas[(volta+1)%2], ip); err != nil {
				t.Fatal(err)
			}
		}
	}
	if strings.Contains(plantilles(b.correus()), "avis_codis") || len(entrades(t, b, "codis_topall", "ok")) != 0 {
		t.Fatal("one account over its part is no news for the operator")
	}
	b.repteNova()
	// The next hour, as always: 5, whatever was spent before the reset.
	b.r.t = inici + 3600
	if _, _, err := b.s.EntraSegon(tres[0], pw2, ip); err != nil {
		t.Fatalf("the next hour: %v", err)
	}
}

// And one person who has spent the 5 codes of the hour, and then resets the
// password, still gets in at once.
func TestCodisPartRestableix(t *testing.T) {
	b, _ := nouBancC(t)
	for range 5 {
		b.repteNova()
	}
	if _, _, err := b.s.EntraSegon(nova, pw2, ip); !errors.As(err, new(identitat.ErrEspera)) {
		t.Fatalf("code 6: %v", err)
	}
	if err := b.s.DemanaRestabliment(nova, ip); err != nil {
		t.Fatal(err)
	}
	if err := b.s.Restableix(codiCorreu(t, b, nova, "restabliment_correu"), "", pw, ip); err != nil {
		t.Fatal(err)
	}
	repte, _, err := b.s.EntraSegon(nova, pw, ip)
	if err != nil {
		t.Fatalf("after the reset: %v", err)
	}
	if ses, err := b.s.SegonFactor(repte, codiCorreu(t, b, nova, "codi_entrada"), ip); err != nil || ses == "" {
		t.Fatalf("after the reset: %q %v", ses, err)
	}
}

// A mail that does not go out is an error, changes nothing, and counts for
// no limit.
func TestCodiNoEnviat(t *testing.T) {
	b, ses := nouBancE(t)
	if err := b.s.TreuTOTP(ses, pw2, b.codi(), ip); err != nil {
		t.Fatal(err)
	}
	repte, codi := b.repteNova()
	b.ct.no = "codi_entrada"
	for range 70 {
		if _, _, err := b.s.EntraSegon(nova, pw2, ip); err == nil || errors.As(err, new(identitat.ErrEspera)) {
			t.Fatalf("a mail that fails: %v", err)
		}
	}
	b.ct.no = ""
	if _, err := b.s.SegonFactor(repte, codi, ip); err != nil {
		t.Fatalf("the code before the failure: %v", err)
	}
	b.repteNova()
}

// The three uses do not stand in for one another, and the code for the app is
// good only in the session that asked for it.
func TestCodisNoSIntercanvien(t *testing.T) {
	b, ses := nouBancC(t)
	repte, codi := b.repteNova()
	altra, err := b.s.SegonFactor(repte, codi, ip)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.s.CodiPerTOTP(ses, ip); err != nil {
		t.Fatal(err)
	}
	cApp := codiCorreu(t, b, nova, "codi_totp")
	_, err = b.s.NouTOTP(altra, pw2, cApp, ip)
	vol(t, "the code for the app in another session", err, identitat.ErrCredencial)
	_, err = b.s.NouTOTP(ses, pw, cApp, ip)
	vol(t, "the code for the app with a wrong password", err, identitat.ErrCredencial)
	b.r.t += 2
	repte, cEntra := b.repteNova()
	if cApp != cEntra {
		_, err = b.s.SegonFactor(repte, cApp, ip)
		vol(t, "the code for the app at the sign-in", err, identitat.ErrCredencial)
	}
	_, err = b.s.NouTOTP(ses, pw2, cEntra, ip)
	vol(t, "the code of a sign-in for the app", err, identitat.ErrCredencial)
	_, err = b.s.NouTOTP(ses, pw2, "", ip)
	vol(t, "no code for the app", err, identitat.ErrCredencial)
	if _, err := b.s.SegonFactor(repte, cEntra, ip); err != nil {
		t.Fatalf("the code of the sign-in: %v", err)
	}
	if c, _ := b.m.Llegeix(nova); len(c.TOTPNou) != 0 {
		t.Fatal("an app was prepared")
	}
}

// Turning the app on shuts every other door that was open.
func TestActivaTOTP(t *testing.T) {
	b, ses := nouBancC(t)
	if err := b.s.DemanaRestabliment(nova, ip); err != nil {
		t.Fatal(err)
	}
	enllac := codiCorreu(t, b, nova, "restabliment_correu")
	if err := b.s.CodiPerTOTP(ses, ip); err != nil {
		t.Fatal(err)
	}
	uri, err := b.s.NouTOTP(ses, pw2, codiCorreu(t, b, nova, "codi_totp"), ip)
	if err != nil {
		t.Fatal(err)
	}
	repte, codi := b.repteNova() // a sign-in half done
	secret := secretDe(t, uri)
	codis, err := b.s.ConfirmaTOTP(ses, identitat.CodiTOTP(secret, b.r.t), ip)
	if err != nil || len(codis) != 10 {
		t.Fatalf("%d codes, %v", len(codis), err)
	}
	if ms := b.correus(); ms[len(ms)-1].Plantilla != "avis_2fa" {
		t.Fatalf("mails: %s", plantilles(ms))
	}
	_, err = b.s.SegonFactor(repte, codi, ip)
	vol(t, "a code by mail from before", err, identitat.ErrTestimoni)
	vol(t, "a link from before", b.s.Restableix(enllac, "", pw, ip), identitat.ErrTestimoni)
	_, err = b.s.Sessio(ses)
	vol(t, "the session", err, identitat.ErrSessio)

	// From now on the mailbox alone does nothing.
	b.r.t += 30
	repte, segon, err := b.s.EntraSegon(nova, pw2, ip)
	if err != nil || segon != identitat.SegonTOTP {
		t.Fatalf("sign-in: %q %v", segon, err)
	}
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("an account with a TOTP got %s", plantilles(ms))
	}
	if ses, err = b.s.SegonFactor(repte, identitat.CodiTOTP(secret, b.r.t), ip); err != nil {
		t.Fatal(err)
	}
	if v, _ := b.s.Sessio(ses); v.Segon != identitat.SegonTOTP || v.CodisRestants != 10 {
		t.Fatalf("view: %+v", v)
	}
	vol(t, "a code by mail with a TOTP", b.s.CodiPerTOTP(ses, ip), identitat.ErrEstat)
	if err := b.s.DemanaRestabliment(nova, ip); err != nil {
		t.Fatal(err)
	}
	enllac = codiCorreu(t, b, nova, "restabliment")
	vol(t, "the link with no code", b.s.Restableix(enllac, "", pw, ip), identitat.ErrCredencial)
	_, _, err = b.s.DemanaEsborrat(ses, pw2, "", ip)
	if !errors.Is(err, identitat.ErrCredencial) && !errors.Is(err, identitat.ErrSenseEsborrats) {
		t.Fatalf("an erasure with no code: %v", err)
	}
	vol(t, "a new password with no code", b.s.CanviaContrasenya(ses, pw2, "", pw, ip), identitat.ErrCredencial)
	vol(t, "turning it off with no code", b.s.TreuTOTP(ses, pw2, "", ip), identitat.ErrCredencial)

	// A change of app keeps the ten codes and gives none.
	b.r.t += 30
	if uri, err = b.s.NouTOTP(ses, pw2, identitat.CodiTOTP(secret, b.r.t), ip); err != nil {
		t.Fatal(err)
	}
	secret = secretDe(t, uri)
	if altres, err := b.s.ConfirmaTOTP(ses, identitat.CodiTOTP(secret, b.r.t), ip); err != nil || len(altres) != 0 {
		t.Fatalf("change of app: %d codes, %v", len(altres), err)
	}
	// A recovery code turns the app off, and the codes by mail are back.
	b.r.t += 30
	repte, _ = b.s.Entra(nova, pw2, ip)
	if ses, err = b.s.SegonFactor(repte, codis[0], ip); err != nil {
		t.Fatal(err)
	}
	b.correus()
	if err := b.s.TreuTOTP(ses, pw2, codis[1], ip); err != nil {
		t.Fatal(err)
	}
	if p := plantilles(b.correus()); !strings.Contains(p, "avis_2fa") {
		t.Fatalf("mails: %s", p)
	}
	_, err = b.s.Sessio(ses)
	vol(t, "the session", err, identitat.ErrSessio)
	repte, codi = b.repteNova()
	_, err = b.s.SegonFactor(repte, codis[2], ip)
	vol(t, "a recovery code with no app", err, identitat.ErrCredencial)
	if _, err := b.s.SegonFactor(repte, codi, ip); err != nil {
		t.Fatal(err)
	}
}

// The account of the administrator, and every one without a place of the
// sign-ups, has a TOTP or does not open: by no route, and whatever is
// written in it.
func TestAdministradorSempreTOTP(t *testing.T) {
	var b *banc
	for _, placa := range []string{"", "x1", "b00", "xen1"} {
		b, _ = nouBancC(t)
		b.canvia(id, func(c *identitat.Compte) { c.Placa, c.Segon = placa, identitat.SegonCorreu })
		b.correus()
		repte, segon, err := b.s.EntraSegon(adreca, pw, ip)
		if err != nil || segon != identitat.SegonTOTP || len(b.correus()) != 0 {
			t.Fatalf("%q: %q %v", placa, segon, err)
		}
		ses, err := b.s.SegonFactor(repte, b.totp(), ip)
		if err != nil {
			t.Fatal(err)
		}
		b.r.t += 30
		vol(t, placa+": turning it off", b.s.TreuTOTP(ses, pw, b.totp(), ip), identitat.ErrEstat)
		vol(t, placa+": a code by mail", b.s.CodiPerTOTP(ses, ip), identitat.ErrEstat)
		b.r.t += 30
	}
	// Without the TOTP it does not fall back to the mail.
	b.canvia(id, func(c *identitat.Compte) { c.TOTP = nil })
	_, _, err := b.s.EntraSegon(adreca, pw, ip)
	vol(t, "with its TOTP gone", err, identitat.ErrCredencial)
	if err := b.s.DemanaRestabliment(adreca, ip); err != nil {
		t.Fatal(err)
	}
	vol(t, "a reset with its TOTP gone", b.s.Restableix(codiCorreu(t, b, id, "restabliment"), "", pw2, ip), identitat.ErrCredencial)
}

// An account with no TOTP and no word on its second factor (what beta-rc1
// leaves if it stores one of these) does not open, nor does one whose TOTP
// cannot be read. Never «no TOTP, so by mail».
func TestSenseMode(t *testing.T) {
	b, ses := nouBancC(t)
	repte, codi := b.repteNova()
	b.canvia(nova, func(c *identitat.Compte) { c.Segon = "" })
	b.correus()
	_, _, err := b.s.EntraSegon(nova, pw2, ip)
	vol(t, "sign-in", err, identitat.ErrCredencial)
	_, err = b.s.SegonFactor(repte, codi, ip)
	vol(t, "a sign-in half done", err, identitat.ErrCredencial)
	vol(t, "a code for the app", b.s.CodiPerTOTP(ses, ip), identitat.ErrEstat)
	vol(t, "a new password", b.s.CanviaContrasenya(ses, pw2, "", pw, ip), identitat.ErrCredencial)
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("mails: %s", plantilles(ms))
	}
	if err := b.s.DemanaRestabliment(nova, ip); err != nil {
		t.Fatal(err)
	}
	vol(t, "a reset", b.s.Restableix(codiCorreu(t, b, nova, "restabliment"), "", pw, ip), identitat.ErrCredencial)

	b.canvia(nova, func(c *identitat.Compte) { c.Segon, c.TOTP = identitat.SegonCorreu, []byte("no s'obre") })
	repte, segon, err := b.s.EntraSegon(nova, pw2, ip)
	if err != nil || segon != identitat.SegonTOTP {
		t.Fatalf("a TOTP that cannot be read: %q %v", segon, err)
	}
	if _, err := b.s.SegonFactor(repte, "123456", ip); err == nil {
		t.Fatal("a TOTP that cannot be read opened the account")
	}
}

// The link of the mail is enough for a new password, once and for 30
// minutes; it closes everything and opens nothing. A delayed recovery is the
// same link, and spends the same limit.
func TestRestablimentCorreu(t *testing.T) {
	b, ses := nouBancC(t)
	repte, codi := b.repteNova()
	b.correus()
	if err := b.s.DemanaRecuperacio(nova, ip); err != nil {
		t.Fatal(err)
	}
	if p := plantilles(b.correus()); p != "restabliment_correu" {
		t.Fatalf("recovery: %s", p)
	}
	if c, _ := b.m.Llegeix(nova); c.Recuperacio != nil {
		t.Fatal("a delayed recovery was started")
	}
	enllac := codiCorreu(t, b, nova, "restabliment_correu")
	if err := b.s.Restableix(enllac, "", pw, ip); err != nil {
		t.Fatal(err)
	}
	if p := plantilles(b.correus()); p != "avis_contrasenya" {
		t.Fatalf("mails: %s", p)
	}
	vol(t, "the link twice", b.s.Restableix(enllac, "", pw2, ip), identitat.ErrTestimoni)
	_, err := b.s.Sessio(ses)
	vol(t, "the session", err, identitat.ErrSessio)
	_, err = b.s.SegonFactor(repte, codi, ip)
	vol(t, "a sign-in half done", err, identitat.ErrTestimoni)
	_, _, err = b.s.EntraSegon(nova, pw2, ip)
	vol(t, "the old password", err, identitat.ErrCredencial)
	if c, _ := b.m.Llegeix(nova); len(c.Sessions) != 0 {
		t.Fatal("a reset opened a session")
	}
	// Three an hour, of one kind or the other.
	b.s.DemanaRestabliment(nova, ip)
	b.s.DemanaRecuperacio(nova, ip)
	b.correus()
	b.s.DemanaRestabliment(nova, ip)
	b.s.DemanaRecuperacio(nova, ip)
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("over three an hour: %s", plantilles(ms))
	}
	b.r.t += 30 * 60
	vol(t, "30 minutes later", b.s.Restableix(codiCorreu(t, b, nova, "restabliment_correu"), "", pw2, ip), identitat.ErrTestimoni)
}

// From Compte, the session and the password are enough, with the tries
// counted and a warning.
func TestCanvisCorreu(t *testing.T) {
	b, ses := nouBancC(t)
	_, err := b.s.RegeneraCodis(ses, pw2, "", ip)
	vol(t, "recovery codes with no app", err, identitat.ErrEstat)
	vol(t, "a wrong password", b.s.CanviaContrasenya(ses, pw, "", "encara una altra de llarga", ip), identitat.ErrCredencial)
	b.r.t += 60
	b.correus()
	if err := b.s.CanviaContrasenya(ses, pw2, "", pw, ip); err != nil {
		t.Fatal(err)
	}
	if p := plantilles(b.correus()); p != "avis_contrasenya" {
		t.Fatalf("mails: %s", p)
	}
	_, err = b.s.Sessio(ses)
	vol(t, "the session", err, identitat.ErrSessio)
	// Ten wrong passwords from a session lock the account.
	repte, _, err := b.s.EntraSegon(nova, pw, ip)
	if err != nil {
		t.Fatal(err)
	}
	if ses, err = b.s.SegonFactor(repte, codiCorreu(t, b, nova, "codi_entrada"), ip); err != nil {
		t.Fatal(err)
	}
	for range 10 {
		vol(t, "a wrong password", b.s.CanviaContrasenya(ses, pw2, "", pw2, ip), identitat.ErrCredencial)
		b.r.t += 65
	}
	if err := b.s.CanviaContrasenya(ses, pw, "", pw2, ip); !errors.As(err, new(identitat.ErrEspera)) {
		t.Fatalf("after ten: %v", err)
	}
}

// Erasing the account with the codes by mail: no code to ask for it; signing
// in while it waits, and stopping it, work; closed for good, no mail goes
// out; and an account that a copy brings back is closed again.
func TestEsborratCorreu(t *testing.T) {
	b, ses := nouBancE(t)
	if err := b.s.TreuTOTP(ses, pw2, b.codi(), ip); err != nil {
		t.Fatal(err)
	}
	entra := func() string {
		t.Helper()
		repte, codi := b.repteNova()
		s, err := b.s.SegonFactor(repte, codi, ip)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	ses = entra()
	_, _, err := b.s.DemanaEsborrat(ses, pw, "", ip)
	vol(t, "a wrong password", err, identitat.ErrCredencial)
	b.r.t += 60
	repte, codi := b.repteNova()
	if _, _, err := b.s.DemanaEsborrat(ses, pw2, "", ip); err != nil {
		t.Fatal(err)
	}
	atura := codiCorreu(t, b.banc, nova, "esborrat_demanat")
	_, err = b.s.SegonFactor(repte, codi, ip)
	vol(t, "a sign-in from before", err, identitat.ErrTestimoni)
	// While it waits: in with a code, and no app can be turned on.
	ses = entra()
	if v, _ := b.s.Sessio(ses); v.Esborrat == 0 {
		t.Fatal("the view does not say that it is being erased")
	}
	vol(t, "a code for the app", b.s.CodiPerTOTP(ses, ip), identitat.ErrEstat)
	// The owner whose password was changed gets back in and stops it.
	b.correus()
	if err := b.s.DemanaRecuperacio(nova, ip); err != nil {
		t.Fatal(err)
	}
	if err := b.s.Restableix(codiCorreu(t, b.banc, nova, "restabliment_correu"), "", pw2, ip); err != nil {
		t.Fatal(err)
	}
	if err := b.s.AturaEsborratSessio(entra(), ip); err != nil {
		t.Fatal(err)
	}
	// Again, and this time the link stops it and closes what was open.
	b.r.t += 3600
	ses = entra()
	vol(t, "the link of the one before", b.s.AturaEsborrat(atura, ip), identitat.ErrTestimoni)
	if _, _, err := b.s.DemanaEsborrat(ses, pw2, "", ip); err != nil {
		t.Fatal(err)
	}
	ses = entra()
	if err := b.s.AturaEsborrat(codiCorreu(t, b.banc, nova, "esborrat_demanat"), ip); err != nil {
		t.Fatal(err)
	}
	_, err = b.s.Sessio(ses)
	vol(t, "the session after the link", err, identitat.ErrSessio)
	// To the end.
	b.r.t += 3600
	if _, _, err := b.s.DemanaEsborrat(entra(), pw2, "", ip); err != nil {
		t.Fatal(err)
	}
	copia, _ := b.m.Llegeix(nova)
	repte, codi = b.repteNova()
	b.r.t += 7 * dia
	repte, codi = b.repteNova()
	if err := b.s.TancaVencuts(); err != nil {
		t.Fatal(err)
	}
	b.correus()
	_, err = b.s.SegonFactor(repte, codi, ip)
	vol(t, "a sign-in half done when it closes", err, identitat.ErrTestimoni)
	_, _, err = b.s.EntraSegon(nova, pw2, ip)
	vol(t, "closed for good", err, identitat.ErrCredencial)
	b.s.DemanaRestabliment(nova, ip)
	b.s.DemanaRecuperacio(nova, ip)
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("closed for good, and it got %s", plantilles(ms))
	}
	// A copy of before brings it back, and it is closed before it answers.
	c, _ := b.m.Llegeix(nova)
	b.rec.m[c.Ref] = b.r.t
	copia.Versio = c.Versio
	if err := b.m.Desa(copia); err != nil {
		t.Fatal(err)
	}
	if n, err := b.s.ReaplicaEsborrats(); err != nil || n != 1 {
		t.Fatalf("restored: %d %v", n, err)
	}
	b.r.t += 60
	_, _, err = b.s.EntraSegon(nova, pw2, ip)
	vol(t, "restored", err, identitat.ErrCredencial)
}

// The emergency order closes a sign-in half done too.
func TestEmergenciaCodis(t *testing.T) {
	b, ses := nouBancC(t)
	repte, codi := b.repteNova()
	if _, _, err := b.s.TancaSessions(); err != nil {
		t.Fatal(err)
	}
	_, err := b.s.SegonFactor(repte, codi, ip)
	vol(t, "a sign-in half done", err, identitat.ErrTestimoni)
	_, err = b.s.Sessio(ses)
	vol(t, "the session", err, identitat.ErrSessio)
	if c, _ := b.m.Llegeix(nova); c.CodiCorreu != nil {
		t.Fatal("the code is still there")
	}
}
