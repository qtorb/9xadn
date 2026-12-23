//go:build !js

package cua

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/identitat"
)

// All mails are SYNTHETIC: example.org addresses and made-up links.

// bustia is the Correu behind the queue: it records what it is given, and
// fails or waits when the test says so.
type bustia struct {
	mu      sync.Mutex
	rebuts  []identitat.Missatge
	falla   map[string]int // address → times it still fails
	arribat chan struct{}
}

func (b *bustia) Envia(m identitat.Missatge) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.falla[m.A] > 0 {
		b.falla[m.A]--
		return errors.New("el servidor de correu no respon")
	}
	b.rebuts = append(b.rebuts, m)
	b.arribat <- struct{}{}
	return nil
}

func (b *bustia) adreces() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	var as []string
	for _, m := range b.rebuts {
		as = append(as, m.A)
	}
	return strings.Join(as, ",")
}

type banc struct {
	t   *testing.T
	dir string
	k   *caixa.Caixa
	b   *bustia
	log *bytes.Buffer
	mu  sync.Mutex
}

func nouBanc(t *testing.T) *banc {
	t.Helper()
	k, err := caixa.Nova(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "cua")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return &banc{t: t, dir: dir, k: k, b: &bustia{falla: map[string]int{}, arribat: make(chan struct{}, 1000)}, log: &bytes.Buffer{}}
}

func (x *banc) cua() *Cua {
	x.t.Helper()
	c, err := Nova(x.dir, x.k, x.b, func(l string) { x.mu.Lock(); x.log.WriteString(l + "\n"); x.mu.Unlock() })
	if err != nil {
		x.t.Fatal(err)
	}
	return c
}

func (x *banc) logs() string { x.mu.Lock(); defer x.mu.Unlock(); return x.log.String() }

// treballa runs the worker until the test ends or stop is called.
func (x *banc) treballa(c *Cua) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { c.Treballa(ctx); close(done) }()
	stop = func() { cancel(); <-done }
	x.t.Cleanup(stop)
	return stop
}

func (x *banc) espera(n int) {
	x.t.Helper()
	for range n {
		select {
		case <-x.b.arribat:
		case <-time.After(5 * time.Second):
			x.t.Fatalf("a mail did not arrive; sent so far: %s", x.b.adreces())
		}
	}
}

// buida waits until the queue is empty: the worker takes a mail out of the
// folder after sending it, not before.
func (x *banc) buida(c *Cua) {
	for d := time.Now().Add(2 * time.Second); c.Pendents() != 0 && time.Now().Before(d); {
		time.Sleep(time.Millisecond)
	}
}

func correu(i int) identitat.Missatge {
	return identitat.Missatge{Plantilla: "restabliment", A: fmt.Sprintf("p%d@example.org", i), Vars: map[string]string{"testimoni": fmt.Sprintf("ENLLAC-SECRET-%d", i)}}
}

func TestCua(t *testing.T) {
	x := nouBanc(t)
	c := x.cua()
	for i := range 3 {
		if err := c.Envia(correu(i)); err != nil {
			t.Fatal(err)
		}
	}
	if c.Pendents() != 3 || len(x.b.rebuts) != 0 {
		t.Fatalf("%d waiting, %d sent before the worker", c.Pendents(), len(x.b.rebuts))
	}
	// On disk: three files 0600, and neither the link nor the address in clear.
	es, _ := os.ReadDir(x.dir)
	if len(es) != 3 {
		t.Fatalf("%d files", len(es))
	}
	for _, e := range es {
		fi, _ := e.Info()
		b, _ := os.ReadFile(filepath.Join(x.dir, e.Name()))
		if fi.Mode().Perm() != 0o600 || bytes.Contains(b, []byte("ENLLAC-SECRET")) || bytes.Contains(b, []byte("example.org")) || bytes.Contains(b, []byte("restabliment")) {
			t.Fatalf("%s: mode %v, or something in clear", e.Name(), fi.Mode())
		}
	}
	// The worker sends them oldest first, whole, and the folder empties.
	x.treballa(c)
	x.espera(3)
	if got := x.b.adreces(); got != "p0@example.org,p1@example.org,p2@example.org" {
		t.Fatalf("order: %s", got)
	}
	if x.b.rebuts[1].Vars["testimoni"] != "ENLLAC-SECRET-1" || x.b.rebuts[1].Plantilla != "restabliment" {
		t.Fatalf("the mail changed: %+v", x.b.rebuts[1])
	}
	x.buida(c)
	if es, _ := os.ReadDir(x.dir); len(es) != 0 || c.Pendents() != 0 {
		t.Fatalf("%d files left, %d waiting", len(es), c.Pendents())
	}
	// A mail that arrives while the worker waits wakes it.
	c.Envia(correu(9))
	x.espera(1)
	if l := x.logs(); l != "" {
		t.Fatalf("log: %q", l)
	}
}

// The mails that wait survive a restart of the server.
func TestCuaReinici(t *testing.T) {
	x := nouBanc(t)
	c := x.cua()
	c.Envia(correu(1))
	c.Envia(correu(2))
	c2 := x.cua() // the server starts again
	if c2.Pendents() != 2 {
		t.Fatalf("%d waiting after the restart", c2.Pendents())
	}
	x.treballa(c2)
	x.espera(2)
	if got := x.b.adreces(); got != "p1@example.org,p2@example.org" {
		t.Fatal(got)
	}
}

// A mail that fails is tried again, and does not hold back the others.
func TestCuaReintents(t *testing.T) {
	x := nouBanc(t)
	c := x.cua()
	c.espera = func(int) time.Duration { return 30 * time.Millisecond }
	x.b.falla["p1@example.org"] = 2
	for i := 1; i <= 3; i++ {
		c.Envia(correu(i))
	}
	inici := time.Now()
	x.treballa(c)
	x.espera(3)
	if got := x.b.adreces(); got != "p2@example.org,p3@example.org,p1@example.org" {
		t.Fatalf("order: %s", got)
	}
	// Two failures, two waits of 30 ms: it is not tried again at once.
	if d := time.Since(inici); d < 60*time.Millisecond {
		t.Fatalf("the mail that failed twice went out after %v", d)
	}
	l := x.logs()
	if strings.Count(l, "ha fallat (restabliment, intent ") != 2 || !strings.Contains(l, "intent 2") {
		t.Fatalf("log: %q", l)
	}
	// The log never has an address or a link.
	if strings.Contains(l, "example.org") || strings.Contains(l, "ENLLAC") || strings.Contains(l, "@") {
		t.Fatalf("the log says too much: %q", l)
	}
}

func TestEsperaDe(t *testing.T) {
	want := []time.Duration{5 * time.Second, 10 * time.Second, 20 * time.Second, 40 * time.Second, 80 * time.Second, 160 * time.Second, 5 * time.Minute, 5 * time.Minute}
	for i, w := range want {
		if got := esperaDe(i + 1); got != w {
			t.Errorf("try %d: %v, want %v", i+1, got, w)
		}
	}
}

func avis(plantilla string, i int) identitat.Missatge {
	return identitat.Missatge{Plantilla: plantilla, A: fmt.Sprintf("s%d@example.org", i), Vars: map[string]string{"atura": fmt.Sprintf("ENLLAC-SECRET-%d", i)}}
}

// A mail that cannot be sent within its life is dropped, never sent late.
// The life is of the template: a reset link waits as long as the link is
// good; a warning or a mail of a recovery waits 48 hours.
func TestCuaCaduca(t *testing.T) {
	// The two mails of a public sign-up live as long as the code: 15 minutes.
	// The alert to Albert is a mail about security.
	if Vida("alta_codi") != 15*time.Minute || Vida("alta_ja_hi_ha") != 15*time.Minute || Vida("avis_altes") != 48*time.Hour {
		t.Fatal("lives of the mails of the sign-up")
	}
	if Vida("restabliment") != 30*time.Minute || Vida("recuperacio_final") != 48*time.Hour || Vida("recuperacio_avis") != 48*time.Hour || Vida("avis_bloqueig") != 48*time.Hour {
		t.Fatal("lives of the templates")
	}
	// Without an authenticator app (docs/builder/53): no longer than the code
	// or the link.
	if Vida("codi_entrada") != 10*time.Minute || Vida("codi_totp") != 10*time.Minute || Vida("restabliment_correu") != 30*time.Minute || Vida("avis_codis") != 48*time.Hour {
		t.Fatal("lives of the codes by mail")
	}
	for _, cas := range []struct {
		plantilla string
		passat    time.Duration
		arriba    bool
	}{
		{"restabliment", 29 * time.Minute, true},
		{"restabliment", 31 * time.Minute, false},
		{"codi_entrada", 9 * time.Minute, true},
		{"codi_entrada", 11 * time.Minute, false},
		// The mail server down for a day and a half: the last link of a
		// recovery and the way to stop it still arrive.
		{"recuperacio_final", 36 * time.Hour, true},
		{"recuperacio_avis", 36 * time.Hour, true},
		{"recuperacio_final", 49 * time.Hour, false},
		// B6: the mail that stops an erasure is tried for 6 days; the last
		// one, with the address of an account that is gone, for 48 hours.
		{"esborrat_demanat", 6*24*time.Hour - time.Minute, true},
		{"esborrat_demanat", 6*24*time.Hour + time.Minute, false},
		// It leaves a day of the 3 to use its link.
		{"esborrat_reprogramat", 48*time.Hour - time.Minute, true},
		{"esborrat_reprogramat", 48*time.Hour + time.Minute, false},
		{"esborrat_fet", 49 * time.Hour, false},
	} {
		x := nouBanc(t)
		c := x.cua()
		ara := time.Unix(1798761600, 0)
		c.ara = func() time.Time { return ara }
		c.Envia(avis(cas.plantilla, 1))
		ara = ara.Add(cas.passat)
		c.Envia(correu(2))
		x.treballa(c)
		want, log := "p2@example.org", "cua: un correu ha caducat sense enviar-se\n"
		if cas.arriba {
			want, log = "s1@example.org,p2@example.org", ""
			x.espera(2)
		} else {
			x.espera(1)
		}
		if got := x.b.adreces(); got != want {
			t.Fatalf("%s after %v: sent %s", cas.plantilla, cas.passat, got)
		}
		if l := x.logs(); l != log {
			t.Fatalf("%s after %v: log %q", cas.plantilla, cas.passat, l)
		}
		x.buida(c)
		if es, _ := os.ReadDir(x.dir); len(es) != 0 {
			t.Fatalf("%d files left", len(es))
		}
	}
}

// The mails anyone can ask for fill the queue up to Max-Reserva; the room
// left is for the mails about security.
func TestCuaPlena(t *testing.T) {
	x := nouBanc(t)
	c := x.cua()
	for i := range Max - Reserva {
		if err := c.Envia(correu(i)); err != nil {
			t.Fatalf("mail %d: %v", i, err)
		}
	}
	if err := c.Envia(correu(Max)); !errors.Is(err, ErrPlena) {
		t.Fatalf("a reset over its share: %v", err)
	}
	// The mails of a sign-up do not take the room kept for security either.
	for _, p := range []string{"alta_codi", "alta_ja_hi_ha", "codi_entrada", "codi_totp", "restabliment_correu"} {
		if err := c.Envia(identitat.Missatge{Plantilla: p, A: "nova@example.org", Vars: map[string]string{"codi": "482915"}}); !errors.Is(err, ErrPlena) {
			t.Fatalf("%s over the share of the mails anyone can ask for: %v", p, err)
		}
	}
	for i := range Reserva {
		if err := c.Envia(avis("recuperacio_avis", i)); err != nil {
			t.Fatalf("security mail %d with the queue full of resets: %v", i, err)
		}
	}
	if err := c.Envia(avis("recuperacio_final", Max)); !errors.Is(err, ErrPlena) {
		t.Fatalf("over the bound: %v", err)
	}
	if es, _ := os.ReadDir(x.dir); len(es) != Max {
		t.Fatalf("%d files", len(es))
	}
	// The bound counts what is on disk after a restart too.
	if err := x.cua().Envia(avis("avis_bloqueig", Max)); !errors.Is(err, ErrPlena) {
		t.Fatalf("over the bound after a restart: %v", err)
	}
}

// What is in the folder and is not a mail of this server is never sent.
func TestCuaFitxersEstranys(t *testing.T) {
	x := nouBanc(t)
	c := x.cua()
	c.Envia(correu(1))
	c.Envia(correu(2))
	es, _ := os.ReadDir(x.dir)
	a, b := filepath.Join(x.dir, es[0].Name()), filepath.Join(x.dir, es[1].Name())
	// The first is altered; a copy of the second under another name is a
	// replay; and there is a file sealed with another key, and others that
	// are not of the queue at all.
	raw, _ := os.ReadFile(a)
	raw[len(raw)-1] ^= 1
	os.WriteFile(a, raw, 0o600)
	bo, _ := os.ReadFile(b)
	os.WriteFile(filepath.Join(x.dir, fmt.Sprintf("%020d-00000009.correu", time.Now().UnixNano())), bo, 0o600)
	altra, _ := caixa.Nova(bytes.Repeat([]byte{9}, 32))
	nom := fmt.Sprintf("%020d-00000008.correu", time.Now().UnixNano())
	fals, _ := altra.Tanca([]byte(`{"Plantilla":"restabliment","A":"lladre@example.org"}`), ad(nom))
	os.WriteFile(filepath.Join(x.dir, nom), fals, 0o600)
	os.WriteFile(filepath.Join(x.dir, "notes.txt"), []byte("res"), 0o600)
	os.WriteFile(filepath.Join(x.dir, "00000000000000000002-00000002.correu.tmp"), bo, 0o600)
	os.Mkdir(filepath.Join(x.dir, "00000000000000000003-00000003.correu"), 0o700)
	c = x.cua()
	x.treballa(c)
	x.espera(1)
	time.Sleep(50 * time.Millisecond)
	if got := x.b.adreces(); got != "p2@example.org" {
		t.Fatalf("sent: %s", got)
	}
	// Altered, replayed and sealed with another key: three dropped.
	if n := strings.Count(x.logs(), "no es pot llegir i es descarta"); n != 3 {
		t.Fatalf("%d dropped as unreadable, want 3: %q", n, x.logs())
	}
	// A name with a time that is not one is not a mail of the queue.
	if _, ok := quan("99999999999999999999-00000009.correu"); ok {
		t.Fatal("a time out of range was read")
	}
	// A folder open to others is refused.
	obert := filepath.Join(t.TempDir(), "oberta")
	os.Mkdir(obert, 0o755)
	os.Chmod(obert, 0o755)
	if _, err := Nova(obert, x.k, x.b, nil); err == nil {
		t.Fatal("a folder 0755 was accepted")
	}
	if _, err := Nova(filepath.Join(x.dir, "notes.txt"), x.k, x.b, nil); err == nil {
		t.Fatal("a file was accepted as the folder")
	}
}

// S23: two programs share the queue. The one that puts mails in never has
// the real Correu; the other finds them by itself, whoever put them; and the
// bound counts what is in the folder now.
func TestCuaCompartida(t *testing.T) {
	x := nouBanc(t)
	if err := os.Chmod(x.dir, 0o770); err != nil {
		t.Fatal(err)
	}
	if _, err := Nova(x.dir, x.k, x.b, nil); err == nil {
		t.Fatal("a queue of one program opened a folder its group can write")
	}
	posa, err := NovaCompartida(x.dir, x.k, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	envia, err := NovaCompartida(x.dir, x.k, x.b, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := range Max - Reserva {
		if err := posa.Envia(correu(i)); err != nil {
			t.Fatal(err)
		}
	}
	if err := posa.Envia(correu(Max)); !errors.Is(err, ErrPlena) {
		t.Fatalf("over the bound: %v", err)
	}
	es, _ := os.ReadDir(x.dir)
	if fi, err := es[0].Info(); err != nil || fi.Mode().Perm() != 0o640 {
		t.Fatalf("the group cannot read a mail: %v %v", fi.Mode(), err)
	}
	if hi, err := posa.Espera(correu(3).Plantilla, correu(3).A); err != nil || !hi {
		t.Fatalf("a mail that waits: %v %v", hi, err)
	}
	if hi, err := posa.Espera("altra", correu(3).A); err != nil || hi {
		t.Fatalf("a mail that nobody put: %v %v", hi, err)
	}
	x.treballa(envia)
	x.espera(Max - Reserva)
	for d := time.Now().Add(2 * time.Second); time.Now().Before(d); time.Sleep(time.Millisecond) {
		if es, _ := os.ReadDir(x.dir); len(es) == 0 {
			break
		}
	}
	// The other program emptied it: there is room again, and nobody has to
	// wake the sender.
	if err := posa.Envia(correu(Max)); err != nil {
		t.Fatalf("with the queue empty again: %v", err)
	}
	x.espera(1)
	if err := os.Chmod(x.dir, 0o777); err != nil {
		t.Fatal(err)
	}
	if _, err := NovaCompartida(x.dir, x.k, nil, nil); err == nil {
		t.Fatal("a queue open to everybody was accepted")
	}
}
