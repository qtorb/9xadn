//go:build !js

package main

import (
	"context"
	"encoding/base32"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/argon2id"
	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/adapter/comptes/esborrats"
	"github.com/qtorb/9xadn/adapter/comptes/sqlite"
	"github.com/qtorb/9xadn/adapter/contrasenyes"
	"github.com/qtorb/9xadn/adapter/correu/fitxer"
	"github.com/qtorb/9xadn/identitat"
)

// B6 of doc 33 over HTTP, on the real database, with the task of the server
// (deploy/beta/xen-beta-esborra) and real organisms. SYNTHETIC accounts.

type bancB6 struct {
	*banc
	dir, db string
	c       *sqlite.Comptes
	ses     *http.Cookie
}

func nouBancB6(t *testing.T) *bancB6 {
	t.Helper()
	dir := t.TempDir()
	db := filepath.Join(dir, "comptes.db")
	c, err := sqlite.Obre(db)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Tanca() })
	if err := os.Mkdir(filepath.Join(dir, "esborrats"), 0o700); err != nil {
		t.Fatal(err)
	}
	e, err := esborrats.Nova(filepath.Join(dir, "esborrats"))
	if err != nil {
		t.Fatal(err)
	}
	k, _ := caixa.Nova(make([]byte, 32))
	// The clock of the test is the real one, moved: xen-run uses the real.
	r := &rellotgeProva{time.Now().Unix()}
	m := fitxer.Nou(t.TempDir())
	s := identitat.Nou(identitat.Ports{Comptes: c, Correu: m, Caixa: k, Rellotge: r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova(), Esborrats: e},
		config(identitat.Config{Places: []string{"b01", "b02"}, Altes: func() bool { return true }}))
	a := &api{s: s, origen: origenProva, ara: func() time.Time { return time.Unix(r.t, 0) }, ips: map[string]*comptador{}, log: log.New(io.Discard, "", 0), proxy: true}
	b := &bancB6{banc: &banc{t: t, srv: httptest.NewServer(a.Handler()), r: r, correu: m, a: a}, dir: dir, db: db, c: c}
	t.Cleanup(b.srv.Close)
	return b
}

// alta signs up an address, with the codes by mail, and keeps its session.
func (b *bancB6) alta(a string) {
	b.t.Helper()
	r := b.fes("POST", "/api/alta", `{"correu":"`+a+`","avis":"0.3","l":"ca","major":true}`, nil)
	if r.codi != 200 {
		b.t.Fatalf("alta: %+v", r)
	}
	g := r.galetes[0]
	ms, _ := b.correu.Tots()
	r = b.fes("POST", "/api/alta/codi", `{"codi":"`+ms[len(ms)-1].Vars["codi"]+`","contrasenya":"`+pw+`"}`, amb(g))
	if r.codi != 200 {
		b.t.Fatalf("codi: %+v", r)
	}
	b.r.t += 30
	for _, c := range r.galetes {
		if c.Name == galeta {
			b.ses = c
		}
	}
}

func (b *bancB6) ultim() identitat.Missatge {
	b.t.Helper()
	ms, err := b.correu.Tots()
	if err != nil || len(ms) == 0 {
		b.t.Fatalf("mails: %d %v", len(ms), err)
	}
	return ms[len(ms)-1]
}

func TestEsborratHTTP(t *testing.T) {
	b := nouBancB6(t)
	b.alta(adreca)
	// With the codes by mail, the session and the password are enough.
	cos := func(codi string) string { return `{"contrasenya":"` + pw + `","codi":"` + codi + `"}` }
	if r := b.fes("POST", "/api/esborrat", cos(""), nil); r.codi != 401 || r.cos["error"] != "sessio" {
		t.Fatalf("no session: %+v", r)
	}
	if r := b.fes("POST", "/api/esborrat", cos(""), func(r *http.Request) { r.AddCookie(b.ses); r.Header.Set("Origin", "https://example.net") }); r.codi != 403 {
		t.Fatalf("another origin: %+v", r)
	}
	if r := b.fes("GET", "/api/esborrat", "", amb(b.ses)); r.codi != 405 {
		t.Fatalf("a GET: %+v", r)
	}
	if r := b.fes("POST", "/api/esborrat", `{"contrasenya":"no és la contrasenya","codi":""}`, amb(b.ses)); r.codi != 401 || r.cos["error"] != "credencials" {
		t.Fatalf("wrong password: %+v", r)
	}
	b.r.t += 2
	if r := b.fes("GET", "/api/estat", "", amb(b.ses)); r.codi != 200 || r.cos["Esborrat"] != nil {
		t.Fatalf("state before: %+v", r)
	}
	r := b.fes("POST", "/api/esborrat", cos(""), amb(b.ses))
	fi := float64(b.r.t + 7*24*3600)
	if r.codi != 200 || r.cos["fi"] != fi || r.cos["copies"] == nil || len(r.galetes) != 1 || r.galetes[0].MaxAge >= 0 {
		t.Fatalf("request: %+v", r)
	}
	if _, err := os.Stat(filepath.Join(b.dir, "esborrats", "feina")); err != nil {
		t.Fatalf("the task is not called: %v", err)
	}
	b.r.t += 30
	enllac := b.ultim().Vars["testimoni"]
	g := b.entra()
	if r := b.fes("GET", "/api/estat", "", amb(g)); r.codi != 200 || r.cos["Esborrat"] != fi {
		t.Fatalf("state: %+v", r)
	}
	if r := b.fes("POST", "/api/esborrat", cos(""), amb(g)); r.codi != 409 || r.cos["error"] != "estat" {
		t.Fatalf("twice: %+v", r)
	}
	if r := b.fes("POST", "/api/esborrat/atura", `{}`, nil); r.codi != 401 {
		t.Fatalf("stopped by nobody: %+v", r)
	}
	if r := b.fes("POST", "/api/esborrat/atura", `{"testimoni":"inventat"}`, amb(g)); r.codi != 400 || r.cos["error"] != "enllac" {
		t.Fatalf("a made-up link: %+v", r)
	}
	if r := b.fes("POST", "/api/esborrat/atura", `{"testimoni":"`+enllac+`"}`, nil); r.codi != 200 {
		t.Fatalf("stopped by mail: %+v", r)
	}
	if r := b.fes("GET", "/api/estat", "", amb(g)); r.codi != 401 {
		t.Fatalf("the session stays: %+v", r)
	}
	// The account of the administrator is refused.
	uri, _, err := b.a.s.Alta("admin@example.org", pw)
	if err != nil {
		t.Fatal(err)
	}
	q := uri[strings.Index(uri, "secret=")+7:]
	b.secret, _ = base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(q[:strings.IndexByte(q, '&')])
	rr := b.fes("POST", "/api/entrada", `{"correu":"admin@example.org","contrasenya":"`+pw+`"}`, nil)
	rr = b.fes("POST", "/api/entrada/segon", `{"repte":"`+rr.cos["repte"].(string)+`","codi":"`+b.totp()+`"}`, nil)
	b.r.t += 30
	if r := b.fes("POST", "/api/esborrat", cos(b.totp()), amb(rr.galetes[0])); r.codi != 409 || r.cos["error"] != "protegit" {
		t.Fatalf("the administrator: %+v", r)
	}
}

// tasca runs the real script with the real xen-id and xen-run. Only what
// needs root or systemd is played: setpriv runs the order as we are.
type tasca struct {
	t                    *testing.T
	b                    *bancB6
	bin, volum, copies   string
	rebuts, notes        string
	xenID, xenRun, ordre string
}

func novaTasca(t *testing.T, b *bancB6) *tasca {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil || runtime.GOOS != "linux" {
		t.Skip("no Linux shell here")
	}
	x := &tasca{t: t, b: b, bin: t.TempDir(), volum: t.TempDir(), copies: t.TempDir(), rebuts: t.TempDir(), notes: t.TempDir(), ordre: sh}
	eines := t.TempDir()
	x.xenID, x.xenRun = filepath.Join(eines, "xen-id"), filepath.Join(eines, "xen-run")
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "go", "build", "-ldflags", "-X main.araProva=XEN_BETA_ARA -X main.uidRebut="+strconv.Itoa(os.Getuid()), "-o", eines, "github.com/qtorb/9xadn/cmd/xen-id", "github.com/qtorb/9xadn/cmd/xen-run").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	for nom, cos := range map[string]string{
		"setpriv":    `[ "$1 $3 $4 $5 $6" = "--reuid --regid g-$2 --init-groups --" ] || exit 9; echo "$2 $7 $8" >>"$REGISTRE"; shift 6; exec "$@"`,
		"runuser":    `echo "runuser: the journal keeps the whole order" >&2; exit 9`,
		"id":         `[ "$1" = -g ] && echo "g-$2"`,
		"systemctl":  `echo "systemctl $*" >>"$REGISTRE"; [ "$1" != is-active ]`,
		"mountpoint": `[ -z "$SENSE_VOLUM" ]`,
		"fstrim":     `echo "fstrim $*" >>"$REGISTRE"; [ -z "$SENSE_FSTRIM" ]`,
		"sync":       `echo sync >>"$REGISTRE"`,
		"stat":       `for d; do :; done; echo "xen-${d##*/}"`,
	} {
		if err := os.WriteFile(filepath.Join(x.bin, nom), []byte("#!/bin/sh\n"+cos+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{"b01", "b02"} {
		if err := os.Mkdir(filepath.Join(x.volum, p), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return x
}

func (x *tasca) corre(env ...string) (sortida, registre string, err error) {
	x.t.Helper()
	return x.ordena(nil, env...)
}

// passades is the time that goes by up to t with the task running every hour.
func (x *tasca) passades(t int64) {
	x.t.Helper()
	x.b.r.t = t
	x.escriu(filepath.Join(x.notes, "passada"), strconv.FormatInt(t-3600, 10)+"\n")
}

// primera is the pass that the installer runs, with nothing to do.
func (x *tasca) primera() {
	x.t.Helper()
	if out, _, err := x.corre(); err != nil || out != "" {
		x.t.Fatalf("%v %s", err, out)
	}
}

func (x *tasca) ordena(args []string, env ...string) (sortida, registre string, err error) {
	x.t.Helper()
	reg := filepath.Join(x.bin, "registre")
	os.Remove(reg)
	cmd := exec.Command(x.ordre, append([]string{filepath.Join("..", "..", "deploy", "beta", "xen-beta-esborra")}, args...)...)
	cmd.Env = append(os.Environ(), "PATH="+x.bin+":"+os.Getenv("PATH"), "REGISTRE="+reg, "XEN_BETA_VOLUM="+x.volum, "XEN_BETA_NOTES="+x.notes, "XEN_BETA_ARA="+strconv.FormatInt(x.b.r.t, 10),
		"XEN_BETA_DB="+x.b.db, "XEN_BETA_ID="+x.xenID, "XEN_BETA_RUN="+x.xenRun, "XEN_BETA_ESPERA=0", "XEN_BETA_REBUTS="+x.rebuts)
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	b, _ := os.ReadFile(reg)
	return string(out), string(b), err
}

// organisme makes a real one over a public repository, with no network.
func (x *tasca) organisme(p string) string {
	x.t.Helper()
	out, err := exec.Command(x.xenRun, "crea", "--graph", "projectes", "--data", filepath.Join(x.volum, p), "--font", "github:exemple/sentinella").CombinedOutput()
	if err != nil {
		x.t.Fatalf("crea: %v\n%s", err, out)
	}
	es, _ := os.ReadDir(filepath.Join(x.volum, p))
	for _, e := range es {
		if len(e.Name()) == 36 {
			return e.Name()
		}
	}
	x.t.Fatalf("no organism:\n%s", out)
	return ""
}

func (x *tasca) escriu(cami, cos string) {
	x.t.Helper()
	if err := os.WriteFile(cami, []byte(cos), 0o600); err != nil {
		x.t.Fatal(err)
	}
}

// arbre is every file under a folder, with its content.
func arbre(t *testing.T, dir string) string {
	t.Helper()
	m := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		b, err := os.ReadFile(p)
		m[p] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func TestEsborraLaPlaca(t *testing.T) {
	b := nouBancB6(t)
	x := novaTasca(t, b)
	b.alta(adreca) // b01
	b01, b02 := filepath.Join(x.volum, "b01"), filepath.Join(x.volum, "b02")
	id := x.organisme("b01")
	x.organisme("b02") // someone else's
	x.escriu(filepath.Join(b01, "neix.json"), "{}")
	x.escriu(filepath.Join(b01, ".neix-mig"), "sentinella")
	fora := filepath.Join(t.TempDir(), "fora")
	x.escriu(fora, "no em toquis")
	if err := os.Symlink(filepath.Dir(fora), filepath.Join(b01, "enllac")); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"b01-20270101T000000Z.tar.gz.age", "b02-20270101T000000Z.tar.gz.age", "comptes-20270101T000000Z.db.age"} {
		x.escriu(filepath.Join(x.copies, f), "xifrat")
	}
	altri := arbre(t, b02)

	// Nothing to do: nothing is touched.
	tot := arbre(t, x.volum)
	if out, reg, err := x.corre(); err != nil || out != "" || strings.Contains(reg, "systemctl") {
		t.Fatalf("%v\n%s\n%s", err, out, reg)
	}
	if arbre(t, x.volum) != tot {
		t.Fatal("something changed with nothing to do")
	}

	r := b.fes("POST", "/api/esborrat", `{"contrasenya":"`+pw+`","codi":""}`, amb(b.ses))
	if r.codi != 200 {
		t.Fatalf("%+v", r)
	}
	if _, _, err := x.corre("SENSE_VOLUM=1"); err == nil {
		t.Fatal("it works with no volume mounted")
	}
	if _, err := os.Stat(filepath.Join(b.dir, "esborrats", "feina")); err == nil {
		t.Fatal("the call stays, and the .path repeats the task with no end")
	}
	for i := range 2 { // the second time it is paused already
		if out, reg, err := x.corre(); err != nil || out != "b01: en pausa\n" || strings.Contains(reg, "systemctl") {
			t.Fatalf("run %d: %v\n%s\n%s", i, err, out, reg)
		}
	}
	if out, _ := exec.Command(x.xenRun, "pause", "--data", b01, "--xen", id).CombinedOutput(); !strings.Contains(string(out), "xen-run: paused") {
		t.Fatalf("the organism is not paused: %s", out)
	}
	if _, err := os.Stat(filepath.Join(b01, "neix.json")); err == nil {
		t.Fatal("a request to be born stays")
	}
	if _, err := os.Stat(filepath.Join(b.dir, "esborrats", "feina")); err == nil {
		t.Fatal("the call stays")
	}

	// The 7 days.
	x.passades(int64(r.cos["fi"].(float64)))
	out, reg, err := x.corre()
	if err != nil || out != "b01: buida\n" {
		t.Fatalf("%v\n%s\n%s", err, out, reg)
	}
	// Stopped first, emptied by its own user, said when empty, started last.
	at := -1
	for _, pas := range []string{"systemctl stop xen@b01.timer xen-neix@b01.path xen@b01.service xen-neix@b01.service xen-motor@b01.service", "xen-b01 find ", "systemctl start xen-motor@b01.service", "systemctl start xen-neix@b01.path", "systemctl start xen@b01.timer", "xenid " + x.xenID + " buidada", "sync\nfstrim " + x.volum, "sync\nfstrim " + b.dir} {
		i := strings.Index(reg, pas)
		if i <= at {
			t.Fatalf("%q out of order:\n%s", pas, reg)
		}
		at = i
	}
	if es, err := os.ReadDir(b01); err != nil || len(es) != 0 {
		t.Fatalf("the place is not empty: %v %v", es, err)
	}
	if c, err := os.ReadFile(fora); err != nil || string(c) != "no em toquis" {
		t.Fatalf("a link was followed: %v", err)
	}
	if arbre(t, b02) != altri {
		t.Fatal("another place changed")
	}
	es, _ := os.ReadDir(x.copies)
	if len(es) != 3 { // they expire by themselves (S32)
		t.Fatalf("copies: %v", es)
	}
	if err := b.a.s.Avisos(); err != nil {
		t.Fatal(err)
	}
	if m := b.ultim(); m.Plantilla != "esborrat_fet" {
		t.Fatalf("last mail: %s", m.Plantilla)
	}
	if tot := arbre(t, b.dir) + arbre(t, x.volum); strings.Contains(tot, adreca) {
		t.Fatal("the address is still on the disk")
	}
	if p, _ := b.c.Places(); len(p) != 0 {
		t.Fatalf("places: %v", p)
	}
	if tot := arbre(t, b.dir) + arbre(t, x.volum) + arbre(t, x.rebuts); strings.Contains(tot, id) {
		t.Fatal("the XenID is still on the disk")
	}
	if es, _ := os.ReadDir(x.rebuts); len(es) != 0 {
		t.Fatalf("a receipt stays: %v", es)
	}
	if _, err := os.Stat(filepath.Join(x.notes, "b01")); err == nil {
		t.Fatal("the note of the place stays")
	}
	// The server erased the account after that pass: the free blocks are
	// trimmed again in the next ones, and then once a day whatever happens.
	fet := b.r.t
	for _, c := range []struct {
		hores          int64
		env            string
		retalla, avisa bool
	}{{1, "", true, false}, {2, "SENSE_FSTRIM=1", true, false}, {3, "", false, false}, {23, "", false, false}, {24, "SENSE_FSTRIM=1", true, true}, {25, "", false, false}, {48, "", true, false}, {49, "", false, false}, {72, "", true, false}} {
		x.passades(fet + c.hores*3600)
		out, reg, err := x.corre(c.env)
		if (err != nil) != c.avisa || strings.Contains(reg, "fstrim "+b.dir) != c.retalla {
			t.Fatalf("%d hours later: %v\n%s\n%s", c.hores, err, out, reg)
		}
	}
}

// S32: root does not take the word of xen-id alone. An order to empty a place
// that root has not seen paused for 6 days, with the same account and the
// same organism, pauses it, warns once a day, and is obeyed only after them.
func TestEsborraSensePausaVista(t *testing.T) {
	b := nouBancB6(t)
	x := novaTasca(t, b)
	b.alta(adreca)
	x.organisme("b01")
	b01 := filepath.Join(x.volum, "b01")
	r := b.fes("POST", "/api/esborrat", `{"contrasenya":"`+pw+`","codi":""}`, amb(b.ses))
	fi := int64(r.cos["fi"].(float64))
	espera := func(cas string, quan int64, avisa bool) {
		t.Helper()
		x.passades(quan)
		out, reg, err := x.corre()
		if (err != nil) != avisa || strings.Contains(out, "root no l'ha vist") != avisa || !strings.Contains(out, "b01: no es buida encara") || strings.Contains(reg, " find ") || strings.Contains(reg, "systemctl") {
			t.Fatalf("%s: %v\n%s\n%s", cas, err, out, reg)
		}
		if es, _ := os.ReadDir(b01); len(es) == 0 {
			t.Fatalf("%s: emptied", cas)
		}
	}
	espera("sense apunt", fi, true)
	espera("el mateix dia", fi+2*3600, false)
	espera("l'endemà", fi+24*3600, true)
	// The note is of another account, or the organism is another one.
	nota, err := os.ReadFile(filepath.Join(x.notes, "b01"))
	if err != nil {
		t.Fatal(err)
	}
	fs := strings.Fields(string(nota))
	sis := fi + 6*24*3600
	x.escriu(filepath.Join(x.notes, "b01"), fs[0]+" 0123456789abcdef "+fs[2]+"\n")
	espera("l'apunt d'un altre compte", sis, true)
	x.escriu(filepath.Join(x.notes, "b01"), fs[0]+" "+fs[1]+" 01234567-89ab-7def-8123-456789abcdef\n")
	espera("l'apunt d'un altre organisme", sis, true)
	// Somebody started it again: the 6 days start again too.
	x.escriu(filepath.Join(x.notes, "b01"), string(nota))
	if out, err := exec.Command(x.xenRun, "resume", "--data", b01, "--xen", fs[2]).CombinedOutput(); err != nil {
		t.Fatalf("resume: %v %s", err, out)
	}
	espera("tornat a engegar", sis, true)
	// An installation has the lock.
	pany, err := os.OpenFile(filepath.Join(x.notes, "pany"), os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(pany.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	x.passades(sis + 6*24*3600)
	if out, reg, err := x.corre("XEN_BETA_PANY=0"); err == nil || strings.Contains(reg, "feines") || strings.Contains(reg, "xen-b01") {
		t.Fatalf("it works with the lock taken: %s %s", out, reg)
	}
	pany.Close()
	// With the beta rolled back the units are disabled: none is started.
	if err := os.WriteFile(filepath.Join(x.bin, "systemctl"), []byte("#!/bin/sh\necho \"systemctl $*\" >>\"$REGISTRE\"\ncase \"$1\" in is-*) exit 1 ;; esac\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if out, reg, err := x.corre(); err != nil || out != "b01: buida\n" || strings.Contains(reg, "systemctl start") {
		t.Fatalf("%v\n%s\n%s", err, out, reg)
	}
}

// The whole server is restored from a copy of the fifth day, on the tenth:
// the erasure is over and root's last pass is old. Nothing is closed nor
// emptied, however many passes go by, and the owner may still sign in and
// stop it. Only an administrator lets it go on.
func TestEsborraRestaurat(t *testing.T) {
	for _, atura := range []bool{true, false} {
		b := nouBancB6(t)
		x := novaTasca(t, b)
		b.alta(adreca)
		x.organisme("b01")
		x.primera()
		b.r.t += 30
		r := b.fes("POST", "/api/esborrat", `{"contrasenya":"`+pw+`","codi":""}`, amb(b.ses))
		fi := int64(r.cos["fi"].(float64))
		for range 2 { // the day of the request, and the fifth day
			if out, _, err := x.corre(); err != nil || out != "b01: en pausa\n" {
				t.Fatalf("%v\n%s", err, out)
			}
			x.passades(fi - 2*24*3600)
		}
		// What is on the disk now is the copy; five days go by without it.
		passada, _ := os.ReadFile(filepath.Join(x.notes, "passada"))
		b.r.t = fi + 3*24*3600
		if n, err := b.a.s.ReaplicaEsborrats(); n != 0 || err != nil {
			t.Fatalf("%d %v", n, err)
		}
		abans := arbre(t, x.volum)
		for i := range 5 {
			if err := b.a.s.Avisos(); err != nil {
				t.Fatal(err)
			}
			out, reg, err := x.corre()
			// It warns the first time and not at every hour.
			if (err != nil) != (i == 0) || !strings.Contains(out, "els esborrats estan aturats") || strings.Contains(reg, "systemctl") || strings.Contains(reg, "venciments") {
				t.Fatalf("pass %d: %v\n%s\n%s", i, err, out, reg)
			}
			if p, _ := os.ReadFile(filepath.Join(x.notes, "passada")); string(p) != string(passada) {
				t.Fatalf("pass %d renews the time", i)
			}
			b.r.t += 3600
		}
		if arbre(t, x.volum) != abans {
			t.Fatal("something was erased")
		}
		if c, err := b.c.Llegeix(adreca); err != nil || c.Esborrat == nil || c.Esborrat.Tancat != 0 {
			t.Fatalf("the account was closed: %v", err)
		}
		g := b.entra()
		if atura {
			if r := b.fes("POST", "/api/esborrat/atura", `{}`, amb(g)); r.codi != 200 {
				t.Fatalf("the owner cannot stop it: %+v", r)
			}
		}
		if out, _, err := x.ordena([]string{"confirma"}); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		out, _, err := x.corre()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if err := b.a.s.Avisos(); err != nil {
			t.Fatal(err)
		}
		p, _ := b.c.Places()
		if atura && (out != "" || p["b01"] != adreca || arbre(t, x.volum) != abans) {
			t.Fatalf("stopped, and yet: %v\n%s", p, out)
		}
		if !atura && (out != "b01: buida\n" || len(p) != 0) {
			t.Fatalf("confirmed, and yet: %v\n%s", p, out)
		}
	}
}

// The first pass after installing has no time to compare with. With nothing
// pending it is fine; with something pending it waits, as after a restore.
func TestEsborraPrimeraPassada(t *testing.T) {
	b := nouBancB6(t)
	x := novaTasca(t, b)
	b.alta(adreca)
	x.primera()
	passada := filepath.Join(x.notes, "passada")
	if _, err := os.Stat(passada); err != nil {
		t.Fatal(err)
	}
	// Hours stopped with nothing pending ask nothing of anybody.
	b.r.t += 48 * 3600
	x.primera()
	b.r.t += 30
	b.ses = b.entra()
	r := b.fes("POST", "/api/esborrat", `{"contrasenya":"`+pw+`","codi":""}`, amb(b.ses))
	if r.codi != 200 {
		t.Fatalf("%+v", r)
	}
	for _, mal := range []string{"", "x\n", strconv.FormatInt(b.r.t+1000, 10) + "\n", strconv.FormatInt(b.r.t-3*3600-1, 10) + "\n"} {
		x.escriu(passada, mal)
		os.Remove(filepath.Join(x.notes, "aturada"))
		out, reg, err := x.corre()
		if err == nil || !strings.Contains(out, "els esborrats estan aturats") || strings.Contains(reg, "venciments") || !strings.Contains(out, "b01: en pausa") {
			t.Fatalf("time %q: %v\n%s", mal, err, out)
		}
	}
	x.escriu(passada, strconv.FormatInt(b.r.t-3*3600, 10)+"\n")
	if out, reg, err := x.corre(); err != nil || !strings.Contains(reg, "venciments") {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, _, err := x.ordena([]string{"res"}); err == nil {
		t.Fatal("an unknown order")
	}
}

// Cut halfway, at the emptying or before the units start again: the place
// stays in the list, nothing is said to xen-id, and the next pass ends it.
func TestEsborraTallada(t *testing.T) {
	b := nouBancB6(t)
	x := novaTasca(t, b)
	b.alta(adreca)
	x.organisme("b01")
	x.primera()
	r := b.fes("POST", "/api/esborrat", `{"contrasenya":"`+pw+`","codi":""}`, amb(b.ses))
	if out, _, err := x.corre(); err != nil || out != "b01: en pausa\n" {
		t.Fatalf("%v\n%s", err, out)
	}
	x.passades(int64(r.cos["fi"].(float64)))
	for _, tall := range []struct{ eina, cos string }{
		// It empties a part and the task dies.
		{"setpriv", `[ "$7" != find ] || { rm -rf "$8"/*/obs; kill -9 $PPID; exit 1; }; shift 6; exec "$@"`},
		// All is empty, the units are stopped, and the task dies.
		{"systemctl", `[ "$1" != start ] || { kill -9 $PPID; exit 1; }; [ "$1" != is-active ]`},
	} {
		cami := filepath.Join(x.bin, tall.eina)
		bo, err := os.ReadFile(cami)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(cami, []byte("#!/bin/sh\n"+tall.cos+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		if out, _, err := x.corre(); err == nil {
			t.Fatalf("%s: not cut:\n%s", tall.eina, out)
		}
		if err := os.WriteFile(cami, bo, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := b.a.s.Avisos(); err != nil {
			t.Fatal(err)
		}
		if p, _ := b.c.Places(); p["b01"] != adreca {
			t.Fatalf("%s: the place was given away: %v", tall.eina, p)
		}
	}
	out, reg, err := x.corre()
	if err != nil || out != "b01: buida\n" || !strings.Contains(reg, "systemctl start xen@b01.timer") {
		t.Fatalf("%v\n%s\n%s", err, out, reg)
	}
	if err := b.a.s.Avisos(); err != nil {
		t.Fatal(err)
	}
	if p, _ := b.c.Places(); len(p) != 0 {
		t.Fatalf("places: %v", p)
	}
}

// Only a receipt of root says that a place is empty.
func TestRebut(t *testing.T) {
	abans := uidRebut
	t.Cleanup(func() { uidRebut = abans })
	if uidRebut != "0" {
		t.Fatalf("the receipt is not of root: %s", uidRebut)
	}
	const ref = "0123456789abcdef"
	cami := filepath.Join(t.TempDir(), "b01")
	posa := func(cos string, mode os.FileMode) {
		os.Remove(cami)
		if err := os.WriteFile(cami, []byte(cos), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(cami, mode); err != nil {
			t.Fatal(err)
		}
	}
	uidRebut = strconv.Itoa(os.Getuid())
	posa("b01 "+ref+"\n", 0o640)
	if r, err := llegeixRebut(cami, "b01"); r != ref || err != nil {
		t.Fatalf("%q %v", r, err)
	}
	if _, err := llegeixRebut(cami, "b02"); err == nil {
		t.Fatal("the receipt of another place")
	}
	uidRebut = strconv.Itoa(os.Getuid() + 1)
	if _, err := llegeixRebut(cami, "b01"); err == nil {
		t.Fatal("a receipt of another user")
	}
	uidRebut = strconv.Itoa(os.Getuid())
	posa("b01 "+ref+"\n", 0o660)
	if _, err := llegeixRebut(cami, "b01"); err == nil {
		t.Fatal("a receipt that others can write")
	}
	for _, cos := range []string{"", "b01", "b01 \n", "b01 " + ref, "b01 " + ref + "0\n", "b01 " + ref + "\nb02\n"} {
		posa(cos, 0o640)
		if _, err := llegeixRebut(cami, "b01"); err == nil {
			t.Fatalf("receipt %q", cos)
		}
	}
	posa("b01 "+ref+"\n", 0o640)
	enllac := cami + "-enllac"
	if err := os.Symlink(cami, enllac); err != nil {
		t.Fatal(err)
	}
	if _, err := llegeixRebut(enllac, "b01"); err == nil {
		t.Fatal("a link")
	}
}

// A folder that cannot be emptied keeps the account and the place.
func TestEsborraNoBuida(t *testing.T) {
	b := nouBancB6(t)
	x := novaTasca(t, b)
	b.alta(adreca)
	x.escriu(filepath.Join(x.volum, "b01", "resta"), "sentinella")
	x.primera()
	r := b.fes("POST", "/api/esborrat", `{"contrasenya":"`+pw+`","codi":""}`, amb(b.ses))
	if out, _, err := x.corre(); err != nil || out != "b01: en pausa\n" {
		t.Fatalf("%v\n%s", err, out)
	}
	x.passades(int64(r.cos["fi"].(float64)))
	// The user of the place «empties» it and something stays.
	x.escriu(filepath.Join(x.bin, "setpriv"), "#!/bin/sh\nshift 6\n[ \"$1\" != find ] || exit 0\nexec \"$@\"\n")
	os.Chmod(filepath.Join(x.bin, "setpriv"), 0o700)
	out, reg, err := x.corre()
	if err == nil || !strings.Contains(out, "la plaça b01 no s'ha buidat") {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(reg, "systemctl start xen-motor@b01.service") {
		t.Fatalf("the motor stays stopped:\n%s", reg)
	}
	if err := b.a.s.Avisos(); err != nil {
		t.Fatal(err)
	}
	if p, _ := b.c.Places(); p["b01"] != adreca {
		t.Fatalf("the place was given away: %v", p)
	}
	// A list with anything else is not obeyed.
	fals := filepath.Join(x.bin, "fals")
	x.escriu(fals, "#!/bin/sh\n[ \"$1\" = feines ] || exit 0\nr=0123456789abcdef\nprintf \"buida x1 $r\\nbuida ../b01 $r\\nbuida b00 $r\\nbuida b51 $r\\nbuida b01 b02\\nbuida b01\\npausa b01\\nbuida b01 $r x\\nesborra b01\\nbuida * $r\\n\"\n")
	os.Chmod(fals, 0o700)
	out, reg, err = x.corre("XEN_BETA_ID=" + fals)
	if err == nil || strings.Count(out, "línia que no s'admet") != 10 || strings.Contains(reg, "systemctl") {
		t.Fatalf("%v\n%s\n%s", err, out, reg)
	}
}

func TestFeinesOrdres(t *testing.T) {
	var out, errs strings.Builder
	no := filepath.Join(t.TempDir(), "no.db")
	for _, x := range []struct {
		args []string
		codi int
	}{
		{[]string{"feines", "--db", no}, 1},
		{[]string{"reprograma", "--db", no}, 1},
		{[]string{"buidada", "--db", no}, 2},
		{[]string{"buidada", "--db", no, "--placa", "b01"}, 2},
		{[]string{"pausada", "--db", no, "--placa", "b01", "--rebut", no}, 2},
		{[]string{"buidada", "--db", no, "--placa", "x1"}, 2},
		{[]string{"pausada", "--db", no, "--placa", "../b01"}, 2},
		{[]string{"pausada", "--db", no, "--placa", "b01"}, 1},
	} {
		if c := run(x.args, nil, &out, &errs); c != x.codi {
			t.Errorf("%v: %d", x.args, c)
		}
	}
	if _, err := os.Stat(no); err == nil {
		t.Error("an empty database was made")
	}
}

// The copy was made between the closing of the account and the emptying of its
// place: root has seen it paused long enough, and still waits.
func TestEsborraRestauratTancat(t *testing.T) {
	b := nouBancB6(t)
	x := novaTasca(t, b)
	b.alta(adreca)
	x.organisme("b01")
	x.primera()
	r := b.fes("POST", "/api/esborrat", `{"contrasenya":"`+pw+`","codi":""}`, amb(b.ses))
	if out, _, err := x.corre(); err != nil || out != "b01: en pausa\n" {
		t.Fatalf("%v\n%s", err, out)
	}
	b.r.t = int64(r.cos["fi"].(float64))
	if err := b.a.s.TancaVencuts(); err != nil {
		t.Fatal(err)
	}
	abans := arbre(t, x.volum)
	for i := range 2 {
		if out, reg, _ := x.corre(); !strings.Contains(out, "els esborrats estan aturats") || strings.Contains(out, "buida") || strings.Contains(reg, " find ") || arbre(t, x.volum) != abans {
			t.Fatalf("pass %d:\n%s\n%s", i, out, reg)
		}
		b.r.t += 3600
	}
	if out, _, err := x.ordena([]string{"confirma"}); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if out, _, err := x.corre(); err != nil || out != "b01: buida\n" {
		t.Fatalf("%v\n%s", err, out)
	}
}

// The task writes its receipts with the group of xen-id, the one its unit
// has: with a group that does not exist systemd would never start it.
func TestEsborraGrup(t *testing.T) {
	valor := func(unitat, clau string) string {
		b, err := os.ReadFile(filepath.Join("..", "..", "deploy", unitat))
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range strings.Split(string(b), "\n") {
			if v, ok := strings.CutPrefix(l, clau+"="); ok {
				return v
			}
		}
		return ""
	}
	id, tasca := valor("e21/xen-id.service", "Group"), valor("beta/xen-beta-esborra.service", "Group")
	if id == "" || tasca != id {
		t.Errorf("group of xen-id %q, of the task %q", id, tasca)
	}
	// Root by default, never written: TestCapUserRoot of cmd/xen-run says why.
	if u := valor("beta/xen-beta-esborra.service", "User"); u != "" {
		t.Errorf("user of the task %q", u)
	}
}

// After a restored copy, with the real script: the order of the administrator
// gives 3 days and a new link. Until then the task does not close the
// account, even at its normal pace, and then it finishes.
func TestEsborraReprograma(t *testing.T) {
	for _, atura := range []bool{true, false} {
		b := nouBancB6(t)
		x := novaTasca(t, b)
		b.alta(adreca)
		x.organisme("b01")
		x.primera()
		r := b.fes("POST", "/api/esborrat", `{"contrasenya":"`+pw+`","codi":""}`, amb(b.ses))
		fi := int64(r.cos["fi"].(float64))
		if out, _, err := x.corre(); err != nil || out != "b01: en pausa\n" {
			t.Fatalf("%v\n%s", err, out)
		}
		b.r.t = fi + 3*24*3600
		if out, _, _ := x.corre(); !strings.Contains(out, "els esborrats estan aturats") {
			t.Fatalf("it does not stop by itself:\n%s", out)
		}
		// If xen-id fails, the task stays stopped.
		if out, _, err := x.ordena([]string{"reprograma"}, "XEN_BETA_ID=/bin/false"); err == nil {
			t.Fatalf("a failure is not said: %s", out)
		}
		if out, _, _ := x.corre(); !strings.Contains(out, "els esborrats estan aturats") {
			t.Fatalf("it goes on after a failure:\n%s", out)
		}
		out, _, err := x.ordena([]string{"reprograma"})
		if err != nil || !strings.Contains(out, "Esborrats tornats a programar: 1.") || strings.Contains(out, "@") {
			t.Fatalf("%v %s", err, out)
		}
		// The task passes before the server has sent the mail.
		if out, _, err := x.corre(); err != nil || strings.Contains(out, "buida") {
			t.Fatalf("%v\n%s", err, out)
		}
		if err := b.a.s.Avisos(); err != nil {
			t.Fatal(err)
		}
		m := darrerCorreu(t, b.banc, adreca)
		if m.Plantilla != "esborrat_reprogramat" {
			t.Fatalf("mail: %+v", m)
		}
		enviat := b.r.t
		x.passades(enviat + 3*24*3600 - 1)
		if out, _, err := x.corre(); err != nil || strings.Contains(out, "buida") {
			t.Fatalf("%v\n%s", err, out)
		}
		if atura {
			if r := b.fes("POST", "/api/esborrat/atura", `{"testimoni":"`+m.Vars["testimoni"]+`"}`, nil); r.codi != 200 {
				t.Fatalf("the new link: %+v", r)
			}
		}
		x.passades(enviat + 3*24*3600)
		out, _, err = x.corre()
		c, _ := b.c.Llegeix(adreca)
		if atura {
			if err != nil || c.Esborrat != nil || strings.Contains(out, "buida") {
				t.Fatalf("stopped, and yet: %v\n%s", err, out)
			}
			continue
		}
		if err != nil || out != "b01: buida\n" || c.Esborrat == nil || c.Esborrat.Buidat == 0 {
			t.Fatalf("%v\n%s", err, out)
		}
	}
}
