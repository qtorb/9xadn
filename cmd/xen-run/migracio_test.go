package main

// M1 (doc 29): the route of the migration test, VPS → laptop → VPS, with the
// real program in bare processes. It runs on Linux and on Windows.
//
// The criteria are those of doc 29 §3 as it is on main since 22/12 (PR 130).
// The return goes to a new folder, as step 9 of the route does: importa
// --substitueix is point 1 of the assignment, which comes after the test.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/ninex"
)

// Sentinels of M6 and M10: things of the machine that must not travel.
const (
	sentToken = "ghp_SENTINELLA0000000000000000000000000000"
	sentHost  = "maquina-sentinella-7c1e"
	sentUser  = "usuari-sentinella-4b2d"
	sentPath  = "cami-sentinella-9f3a"
)

type machine struct {
	t    *testing.T
	env  []string
	cwd  string
	home []string // folders of the user and temporary folders: must stay empty
}

// newMachine is a bare environment whose every folder of the user, of
// configuration and of temporary files is an empty sentinel folder.
func newMachine(t *testing.T) *machine {
	t.Helper()
	root := filepath.Join(t.TempDir(), sentPath)
	m := &machine{t: t, cwd: filepath.Join(root, "cwd")}
	dir := func(name string) string {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
		return p
	}
	dir("cwd")
	cred := dir("credencials")
	if err := os.WriteFile(filepath.Join(cred, tokenCredential), []byte(sentToken+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME", "XDG_DATA_HOME", "TMPDIR", "TMP", "TEMP"} {
		p := dir(strings.ToLower(k))
		m.home = append(m.home, p)
		m.env = append(m.env, k+"="+p)
	}
	m.home = append(m.home, m.cwd)
	m.env = append(m.env, "GITHUB_TOKEN="+sentToken, "GH_TOKEN="+sentToken, "CREDENTIALS_DIRECTORY="+cred,
		"USER="+sentUser, "USERNAME="+sentUser, "LOGNAME="+sentUser, "HOSTNAME="+sentHost, "COMPUTERNAME="+sentHost)
	if runtime.GOOS == "windows" {
		m.env = append(m.env, "SystemRoot="+os.Getenv("SystemRoot"))
	}
	return m
}

func (m *machine) run(stdin string, args ...string) result {
	m.t.Helper()
	enc, _ := json.Marshal(args)
	cmd := exec.Command(os.Args[0])
	cmd.Env = append([]string{"XEN_RUN_ARGS=" + string(enc)}, m.env...)
	cmd.Dir = m.cwd
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		m.t.Fatal(err)
	}
	return result{code, out.String(), errb.String()}
}

// untouched checks M10: nothing was written outside --data and --out.
func (m *machine) untouched(when string) {
	m.t.Helper()
	for _, p := range m.home {
		if es, err := os.ReadDir(p); err != nil || len(es) != 0 {
			m.t.Errorf("%s: %s is not empty: %v %v", when, filepath.Base(p), es, err)
		}
	}
}

var identitatOut = regexp.MustCompile(`^XenID: (\S+)\ncapçalera: ([0-9a-f]{64})\nregistre: ([0-9a-f]{64})\ncicles: (\d+)\núltim cicle: (\S+)\nen pausa: (sí|no)\n`)

func fileHash(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func TestMigracio(t *testing.T) {
	const frase = "frase sintètica de la prova 2"
	vps, laptop := newMachine(t), newMachine(t)
	a, b, c := filepath.Join(t.TempDir(), "vps"), filepath.Join(t.TempDir(), "portatil"), filepath.Join(t.TempDir(), "tornada")
	out1, out2 := filepath.Join(t.TempDir(), "anada.9x"), filepath.Join(t.TempDir(), "tornada.9x")
	rec1, _ := filepath.Abs(filepath.Join(vectorV2, "recording-1.json"))
	rec2, _ := filepath.Abs(filepath.Join(vectorV2, "recording-2.json"))
	ok := func(r result) string {
		t.Helper()
		if r.code != 0 {
			t.Fatalf("exit %d: %s%s", r.code, r.out, r.errs)
		}
		return r.out
	}
	ident := func(m *machine, data, id string, extra ...string) (fields []string, rest string) {
		t.Helper()
		stdin := ""
		if len(extra) > 0 && strings.HasSuffix(extra[len(extra)-1], ".9x") {
			stdin = frase + "\n"
		}
		r := m.run(stdin, append([]string{"identitat", "--data", data, "--xen", id}, extra...)...)
		g := identitatOut.FindStringSubmatch(r.out)
		if g == nil || (r.code != 0 && len(extra) == 0) {
			t.Fatalf("identitat: %+v", r)
		}
		return g[1:], r.out[len(g[0]):]
	}
	const yes, no = "conté l'altre registre com a prefix exacte: sí\n", "conté l'altre registre com a prefix exacte: no\n"

	// The VPS: a Xen with its draw of the validation, which starts after the
	// route (as the real one, on 30/12), and the cycle of the first day.
	id := strings.SplitN(ok(vps.run("", "crea", "--data", a, "--graph", "projectes", "--font", "github:sintetic/alfa", "--font", "github:sintetic/beta")), "\n", 2)[0]
	draw := filepath.Join(t.TempDir(), "sorteig.json")
	ok(vps.run("", "sorteig", "--data", a, "--xen", id, "--inici", "2026-12-23", "--out", draw))
	empremta := fileHash(t, draw+".sha256")
	ok(vps.run("", "cycle", "--data", a, "--xen", id, "--day", "20808", "--gravacio", rec1, "--mode", "llista"))
	// Steps 1 to 3: the cycle is done; pause; export.
	if f, _ := ident(vps, a, id); f[3] != "1" || f[4] != "2026-12-21" || f[5] != "no" {
		t.Fatalf("identitat before: %v", f)
	}
	ok(vps.run("", "pause", "--data", a, "--xen", id, "--day", "20808"))
	before, _ := ident(vps, a, id)
	if before[5] != "sí" || before[2] != fileHash(t, filepath.Join(a, id, "trajectory.json")) {
		t.Fatalf("identitat after the pause: %v", before)
	}
	if r := ok(vps.run(frase+"\n", "exporta", "--data", a, "--xen", id, "--out", out1)); !strings.Contains(r, before[2]) {
		t.Fatalf("exporta does not print the hash of identitat: %s", r)
	}
	// A paused Xen reads nothing: the cycle of the next day is refused.
	if r := vps.run("", "cycle", "--data", a, "--xen", id, "--day", "20809", "--gravacio", rec2, "--mode", "llista"); r.code != 1 || !strings.Contains(r.errs, "paused") {
		t.Fatalf("cycle while paused: %+v", r)
	}

	// M6: the .9x carries nothing of the machine.
	raw, err := os.ReadFile(out1)
	if err != nil {
		t.Fatal(err)
	}
	blocks, err := (ninex.Archive{}).Open(raw, frase)
	if err != nil {
		t.Fatal(err)
	}
	host, _ := os.Hostname()
	secrets := []string{sentToken, sentHost, sentUser, sentPath, filepath.Base(a), "credencials"}
	if len(host) > 3 {
		secrets = append(secrets, host)
	}
	for name, body := range blocks {
		if name != "trajectoria" && !strings.HasPrefix(name, "obs/") {
			t.Errorf("M6: block %q", name)
		}
		for _, s := range secrets {
			if bytes.Contains(body, []byte(s)) || strings.Contains(name, s) {
				t.Errorf("M6: block %q holds %q", name, s)
			}
		}
	}
	for _, s := range secrets {
		if bytes.Contains(raw, []byte(s)) {
			t.Errorf("M6: the .9x holds %q in clear", s)
		}
	}

	// M7: a changed byte or a wrong passphrase give locked, and the data
	// folder of the laptop stays as it was (it is not even made).
	bad := bytes.Clone(raw)
	bad[len(bad)/2] ^= 1
	broken := filepath.Join(t.TempDir(), "malmesa.9x")
	if err := os.WriteFile(broken, bad, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, r := range map[string]result{
		"changed byte":     laptop.run(frase+"\n", "importa", "--data", b, "--in", broken),
		"wrong passphrase": laptop.run("una altra frase llarga\n", "importa", "--data", b, "--in", out1),
	} {
		if r.code != 1 || !strings.Contains(r.errs, "locked") || len(tree(t, b)) != 0 {
			t.Errorf("M7 %s: %+v, files %d", name, r, len(tree(t, b)))
		}
	}

	// Steps 4 and 5: import on the laptop (M1) and verify (M3).
	r := ok(laptop.run(frase+"\n", "importa", "--data", b, "--in", out1))
	if !strings.HasPrefix(r, id+"\n") || !strings.Contains(r, before[2]) || !equalTrees(tree(t, a), tree(t, b)) {
		t.Fatalf("M1: %s", r)
	}
	ok(laptop.run("", "verify", "--data", b, "--xen", id))
	arrived, _ := ident(laptop, b, id)
	if strings.Join(arrived, " ") != strings.Join(before, " ") {
		t.Fatalf("M1: identitat %v, was %v", arrived, before)
	}
	// Steps 7 and 8: a day of life on the laptop; verify, pause, export.
	ok(laptop.run("", "resume", "--data", b, "--xen", id, "--day", "20809"))
	if r := ok(laptop.run("", "cycle", "--data", b, "--xen", id, "--day", "20809", "--gravacio", rec2, "--mode", "llista")); !strings.HasPrefix(r, "cicle 2: ") {
		t.Fatalf("the cycle of the laptop: %s", r)
	}
	ok(laptop.run("", "verify", "--data", b, "--xen", id))
	ok(laptop.run("", "pause", "--data", b, "--xen", id, "--day", "20809"))
	left, _ := ident(laptop, b, id)
	ok(laptop.run(frase+"\n", "exporta", "--data", b, "--xen", id, "--out", out2))
	// M10: on the laptop, everything is inside --data and the --out file.
	laptop.untouched("laptop")
	if es, _ := os.ReadDir(filepath.Dir(out2)); len(es) != 1 {
		t.Errorf("M10: the folder of --out holds %v", es)
	}

	// Step 8 (M5): the Xen left on the VPS is still the one that went out.
	if still, _ := ident(vps, a, id); strings.Join(still, " ") != strings.Join(before, " ") {
		t.Fatalf("M5: the Xen of the VPS moved while it was away: %v, was %v", still, before)
	}
	// Steps 9 and 10: back on the VPS in a new folder (M2), verify (M3),
	// identity and memory (M4) and the draw (M11).
	r = ok(vps.run(frase+"\n", "importa", "--data", c, "--in", out2))
	back, _ := ident(vps, c, id)
	if !strings.Contains(r, left[2]) || strings.Join(back, " ") != strings.Join(left, " ") || !equalTrees(tree(t, b), tree(t, c)) {
		t.Fatalf("M2: %s %v %v", r, back, left)
	}
	ok(vps.run("", "verify", "--data", c, "--xen", id))
	if back[1] != before[1] || back[2] == before[2] || back[3] != "2" || back[4] != "2026-12-22" || back[5] != "sí" {
		t.Fatalf("M4: %v, was %v", back, before)
	}
	for _, old := range []string{out1, filepath.Join(a, id, "trajectory.json")} {
		if _, rest := ident(vps, c, id, "--conte", old); rest != yes {
			t.Errorf("M4: --conte %s: %q", filepath.Base(old), rest)
		}
	}
	// The other way round it is not a prefix, and a wrong passphrase is locked.
	if r := vps.run("", "identitat", "--data", a, "--xen", id, "--conte", filepath.Join(c, id, "trajectory.json")); r.code != 1 || !strings.HasSuffix(r.out, no) {
		t.Errorf("--conte of a longer register: %+v", r)
	}
	if r := vps.run("una altra frase llarga\n", "identitat", "--data", c, "--xen", id, "--conte", out1); r.code != 1 || !strings.Contains(r.errs, "locked") {
		t.Errorf("--conte with a wrong passphrase: %+v", r)
	}
	ok(vps.run("", "verify", "--data", c, "--xen", id, "--sorteig", draw))
	if fileHash(t, draw+".sha256") != empremta {
		t.Error("M11: the fingerprint of the draw changed")
	}
	// Step 11: resume. One cycle each day, and only one (M8, the two days
	// the vector has).
	ok(vps.run("", "resume", "--data", c, "--xen", id, "--day", "20809"))
	show := ok(vps.run("", "show", "--data", c, "--xen", id))
	if strings.Count(show, "cicle 1 · dia 20808") != 1 || strings.Count(show, "cicle 2 · dia 20809") != 1 || strings.Count(show, "\ncicle ") != 2 {
		t.Errorf("M8: %s", show)
	}
	if r := ok(vps.run("", "cycle", "--data", c, "--xen", id, "--day", "20809", "--gravacio", rec2, "--mode", "llista")); !strings.Contains(r, "ja fet") {
		t.Errorf("the cycle of the laptop's day runs again on the VPS: %s", r)
	}
	// identitat is blind and reads only: no mode, no count of events or of
	// requests, and nothing written, not even a missing data folder.
	full := ok(vps.run("", "identitat", "--data", c, "--xen", id))
	for _, word := range []string{"llista", "agenda", "mode", "peticions", "esdeveniments", "sintetic"} {
		if strings.Contains(full, word) {
			t.Errorf("identitat says %q: %s", word, full)
		}
	}
	missing := filepath.Join(t.TempDir(), "no-hi-es")
	if r := vps.run("", "identitat", "--data", missing, "--xen", id); r.code != 1 || !strings.Contains(r.errs, "no_data") {
		t.Errorf("identitat on a missing folder: %+v", r)
	}
	if _, err := os.Stat(missing); err == nil {
		t.Error("identitat made the data folder")
	}
	treeC := tree(t, c)
	ident(vps, c, id, "--conte", out1)
	if !equalTrees(treeC, tree(t, c)) {
		t.Error("identitat wrote in the data folder")
	}
	// A fork (M9): the copy left on the VPS lives on its own. Same header,
	// fewer events, and they are not the first events of the one that came back.
	ok(vps.run("", "resume", "--data", a, "--xen", id, "--day", "20809"))
	ok(vps.run("", "pause", "--data", a, "--xen", id, "--day", "20809"))
	if r := vps.run("", "identitat", "--data", c, "--xen", id, "--conte", filepath.Join(a, id, "trajectory.json")); r.code != 1 || !strings.HasSuffix(r.out, no) {
		t.Errorf("M9: --conte of a forked register: %+v", r)
	}
	vps.untouched("vps")
}
