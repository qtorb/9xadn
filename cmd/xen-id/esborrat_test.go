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
	"strings"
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

// alta signs up an address and keeps its session and its secret.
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
	uri := r.cos["totp"].(string)
	q := uri[strings.Index(uri, "secret=")+7:]
	b.secret, _ = base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(q[:strings.IndexByte(q, '&')])
	r = b.fes("POST", "/api/alta/totp", `{"codi":"`+b.totp()+`"}`, amb(g))
	if r.codi != 200 {
		b.t.Fatalf("totp: %+v", r)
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
	cos := func(codi string) string { return `{"contrasenya":"` + pw + `","codi":"` + codi + `"}` }
	if r := b.fes("POST", "/api/esborrat", cos(b.totp()), nil); r.codi != 401 || r.cos["error"] != "sessio" {
		t.Fatalf("no session: %+v", r)
	}
	if r := b.fes("POST", "/api/esborrat", cos(b.totp()), func(r *http.Request) { r.AddCookie(b.ses); r.Header.Set("Origin", "https://example.net") }); r.codi != 403 {
		t.Fatalf("another origin: %+v", r)
	}
	if r := b.fes("GET", "/api/esborrat", "", amb(b.ses)); r.codi != 405 {
		t.Fatalf("a GET: %+v", r)
	}
	if r := b.fes("POST", "/api/esborrat", cos("000000"), amb(b.ses)); r.codi != 401 || r.cos["error"] != "credencials" {
		t.Fatalf("wrong code: %+v", r)
	}
	if r := b.fes("GET", "/api/estat", "", amb(b.ses)); r.codi != 200 || r.cos["Esborrat"] != nil {
		t.Fatalf("state before: %+v", r)
	}
	r := b.fes("POST", "/api/esborrat", cos(b.totp()), amb(b.ses))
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
	if r := b.fes("POST", "/api/esborrat", cos(b.totp()), amb(g)); r.codi != 409 || r.cos["error"] != "estat" {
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
// needs root or systemd is played: runuser runs the order as we are.
type tasca struct {
	t                    *testing.T
	b                    *bancB6
	bin, volum, copies   string
	xenID, xenRun, ordre string
}

func novaTasca(t *testing.T, b *bancB6) *tasca {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil || runtime.GOOS != "linux" {
		t.Skip("no Linux shell here")
	}
	x := &tasca{t: t, b: b, bin: t.TempDir(), volum: t.TempDir(), copies: t.TempDir(), ordre: sh}
	eines := t.TempDir()
	x.xenID, x.xenRun = filepath.Join(eines, "xen-id"), filepath.Join(eines, "xen-run")
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", eines, "github.com/qtorb/9xadn/cmd/xen-id", "github.com/qtorb/9xadn/cmd/xen-run").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	for nom, cos := range map[string]string{
		"runuser":    `[ "$1 $3" = "-u --" ] || exit 9; echo "$2 $4 $5" >>"$REGISTRE"; shift 3; exec "$@"`,
		"systemctl":  `echo "systemctl $*" >>"$REGISTRE"; [ "$1" != is-active ]`,
		"mountpoint": `[ -z "$SENSE_VOLUM" ]`,
		"fstrim":     `echo "fstrim $*" >>"$REGISTRE"`,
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
	reg := filepath.Join(x.bin, "registre")
	os.Remove(reg)
	cmd := exec.Command(x.ordre, filepath.Join("..", "..", "deploy", "beta", "xen-beta-esborra"))
	cmd.Env = append(os.Environ(), "PATH="+x.bin+":"+os.Getenv("PATH"), "REGISTRE="+reg, "XEN_BETA_VOLUM="+x.volum, "XEN_BETA_COPIES="+x.copies,
		"XEN_BETA_DB="+x.b.db, "XEN_BETA_ID="+x.xenID, "XEN_BETA_RUN="+x.xenRun, "XEN_BETA_ESPERA=0")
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

	r := b.fes("POST", "/api/esborrat", `{"contrasenya":"`+pw+`","codi":"`+b.totp()+`"}`, amb(b.ses))
	if r.codi != 200 {
		t.Fatalf("%+v", r)
	}
	if _, _, err := x.corre("SENSE_VOLUM=1"); err == nil {
		t.Fatal("it works with no volume mounted")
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
	b.r.t = int64(r.cos["fi"].(float64))
	if err := b.a.s.Avisos(); err != nil {
		t.Fatal(err)
	}
	out, reg, err := x.corre()
	if err != nil || out != "b01: buida\n" {
		t.Fatalf("%v\n%s\n%s", err, out, reg)
	}
	// Stopped first, emptied by its own user, said when empty, started last.
	at := -1
	for _, pas := range []string{"systemctl stop xen@b01.timer xen@b01.service xen-motor@b01.service", "xen-b01 find ", "fstrim ", "xenid " + x.xenID + " buidada", "systemctl start xen-motor@b01.service xen@b01.timer"} {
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
	if len(es) != 2 || es[0].Name()[:3] != "b02" {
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
}

// A folder that cannot be emptied keeps the account and the place.
func TestEsborraNoBuida(t *testing.T) {
	b := nouBancB6(t)
	x := novaTasca(t, b)
	b.alta(adreca)
	x.escriu(filepath.Join(x.volum, "b01", "resta"), "sentinella")
	r := b.fes("POST", "/api/esborrat", `{"contrasenya":"`+pw+`","codi":"`+b.totp()+`"}`, amb(b.ses))
	b.r.t = int64(r.cos["fi"].(float64))
	if err := b.a.s.Avisos(); err != nil {
		t.Fatal(err)
	}
	// The user of the place «empties» it and something stays.
	x.escriu(filepath.Join(x.bin, "runuser"), "#!/bin/sh\nshift 3\n[ \"$1\" != find ] || exit 0\nexec \"$@\"\n")
	os.Chmod(filepath.Join(x.bin, "runuser"), 0o700)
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
	x.escriu(fals, "#!/bin/sh\n[ \"$1\" = feines ] || exit 0\nprintf 'buida x1\\nbuida ../b01\\nbuida b00\\nbuida b51\\nbuida b01 b02\\nesborra b01\\nbuida *\\n'\n")
	os.Chmod(fals, 0o700)
	out, reg, err = x.corre("XEN_BETA_ID=" + fals)
	if err == nil || strings.Count(out, "línia que no s'admet") != 7 || strings.Contains(reg, "systemctl") {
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
		{[]string{"buidada", "--db", no}, 2},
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
