//go:build !js

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	shaA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	shaB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	sha0 = "0000000000000000000000000000000000000000"
)

func escriuA(t *testing.T, dir string, m map[string]string) {
	t.Helper()
	for p, s := range m {
		f := filepath.Join(dir, filepath.FromSlash(p))
		be(t, os.MkdirAll(filepath.Dir(f), 0o700))
		be(t, os.WriteFile(f, []byte(s), 0o600))
	}
}

func repo(name string, x map[string]string) map[string]string {
	out := map[string]string{
		name + "/README.md":                 "hola " + name,
		name + "/.git/HEAD":                 "ref: refs/heads/main\n",
		name + "/.git/config":               "[core]\n\tbare = false\n",
		name + "/.git/refs/heads/main":      shaB + "\n",
		name + "/.git/logs/refs/heads/main": sha0 + " " + shaA + " n <e> 1 +0000\tcommit\n" + shaA + " " + shaB + " n <e> 2 +0000\tcommit\n",
	}
	for k, v := range x {
		out[name+"/"+k] = v
	}
	return out
}

const remot = "[core]\n\tbare = false\n[remote \"origin\"]\n\turl = https://github.com/o/r\n"

// mon is a home with an organism, a folder of projects and a destination.
func mon(t *testing.T) (m maquina, mira, desti string) {
	t.Helper()
	day := system20810()
	m = nova(t, &day)
	be(t, m.neix(ctx, []string{"sintetic/alfa"}))
	mira, desti = t.TempDir(), t.TempDir()
	mira, _ = filepath.EvalSymlinks(mira)
	desti, _ = filepath.EvalSymlinks(desti)
	return m, mira, desti
}

func system20810() int { return int(time.Now().Unix()/86400) + 1 } // after the files of the test

func veu(t *testing.T, m maquina) map[string]Troballa {
	t.Helper()
	be(t, m.casa.mira(ctx))
	k, err := m.carpeta()
	be(t, err)
	out := map[string]Troballa{}
	for _, x := range k.Troballes {
		out[x.Projecte] = x
	}
	return out
}

func TestMira(t *testing.T) {
	m, mira, desti := mon(t)
	pushed := func(sha string) map[string]string {
		return map[string]string{".git/config": remot, ".git/refs/remotes/origin/main": sha + "\n"}
	}
	for _, p := range []map[string]string{
		repo("sol", nil),
		repo("pujat", pushed(shaB)),
		repo("a/b/avancat", pushed(shaA)),
		repo("enrere", pushed(strings.Repeat("c", 40))), // the remote moved on: nothing is known
		repo("empaquetat", map[string]string{".git/config": remot, ".git/packed-refs": "# pack-refs\n" + shaB + " refs/remotes/origin/main\n"}),
		{"solta/nota.txt": "x", ".amagada/x": "x"},
	} {
		escriuA(t, mira, p)
	}
	be(t, m.tria(`"`+mira+`"`, desti))
	got := veu(t, m)
	if len(got) != 3 || got["sol"].Tipus != senseRemot || got["a/b/avancat"].Tipus != sensePujar || got["solta"].Tipus != senseGit {
		t.Fatalf("%+v", got)
	}
	// A no is silence.
	be(t, m.deixa(got["sol"].ID))
	if _, ok := veu(t, m)["sol"]; ok {
		t.Fatal("asked again after a no")
	}
	// Paused, it does not look.
	be(t, m.atura())
	if err := m.casa.mira(ctx); !errors.Is(err, errJaAturat) {
		t.Fatal(err)
	}
}

func TestTriaRefusa(t *testing.T) {
	m, mira, desti := mon(t)
	home, _ := os.UserHomeDir()
	escriuA(t, mira, repo("p", map[string]string{"dins/x": "x"}))
	for _, c := range []struct {
		mira, desti string
		want        error
	}{
		{"relativa", "", errRuta},
		{filepath.Join(mira, "no-hi-es"), "", errRuta},
		{filepath.VolumeName(mira) + string(filepath.Separator), "", errMassaGran},
		{home, "", errMassaGran},
		{m.dir, "", errDins},
		{filepath.Dir(m.dir), "", errDins},
		{mira, filepath.Join(mira, "p"), errDins},
		{filepath.Join(mira, "p", "dins"), mira, errDins},
		{filepath.Join(mira, "p"), desti, errProjecte},
	} {
		if err := m.tria(c.mira, c.desti); !errors.Is(err, c.want) {
			t.Errorf("%q → %q: %v, want %v", c.mira, c.desti, err, c.want)
		}
	}
	if k, _ := m.carpeta(); k.Mira != "" {
		t.Fatal("a refused folder was kept")
	}
}

func TestCopia(t *testing.T) {
	m, mira, desti := mon(t)
	escriuA(t, mira, repo("sol", map[string]string{"src/a.go": "package a", ".env": "TOKEN=x", "id_ed25519": "clau", "node_modules/x/i.js": "x",
		".git/config": "[http]\n\textraheader = AUTHORIZATION: basic eA==\n"}))
	outside := filepath.Join(t.TempDir(), "fora.txt")
	be(t, os.WriteFile(outside, []byte("de fora"), 0o600))
	linked := os.Symlink(outside, filepath.Join(mira, "sol", "enllac")) == nil
	if !linked && runtime.GOOS != "windows" {
		t.Fatal("no symlink")
	}
	be(t, m.tria(mira, ""))
	x := veu(t, m)["sol"]
	if err := m.copia(ctx, x.ID); !errors.Is(err, errSenseDest) {
		t.Fatal(err)
	}
	be(t, m.tria(mira, desti))
	x = veu(t, m)["sol"]
	if want := 4 + map[bool]int{true: 1}[linked]; x.NFora != want {
		t.Fatalf("%d left out, want %d: %v", x.NFora, want, x.Fora)
	}
	if err := m.copia(ctx, "una-altra"); !errors.Is(err, errCaducada) {
		t.Fatal(err)
	}
	be(t, m.copia(ctx, x.ID))
	if err := m.copia(ctx, x.ID); !errors.Is(err, errCaducada) {
		t.Fatalf("a yes was used twice: %v", err)
	}
	l, _ := os.ReadDir(filepath.Join(desti, dirCopies))
	if len(l) != 1 {
		t.Fatalf("%v", l)
	}
	c := filepath.Join(desti, dirCopies, l[0].Name())
	if raw, err := os.ReadFile(filepath.Join(c, "src", "a.go")); err != nil || string(raw) != "package a" {
		t.Fatal(err)
	}
	for _, p := range []string{".env", "id_ed25519", "node_modules", "enllac", ".git/config"} {
		if _, err := os.Lstat(filepath.Join(c, filepath.FromSlash(p))); err == nil {
			t.Errorf("%s was copied", p)
		}
	}
	if _, err := os.Stat(filepath.Join(mira, "sol", ".env")); err != nil {
		t.Fatal("the original was touched")
	}
	if _, ok := veu(t, m)["sol"]; ok {
		t.Fatal("proposed again just after its copy")
	}
	k, err := m.carpeta()
	if err != nil || len(k.Accions) != 2 || k.Accions[0].Com != "feta" {
		t.Fatalf("%+v %v", k.Accions, err)
	}
}

// What was approved is what was shown; a yes gets old; nothing half made stays.
func TestCopiaRefusa(t *testing.T) {
	m, mira, desti := mon(t)
	escriuA(t, mira, repo("sol", nil))
	be(t, m.tria(mira, desti))
	buit := func() {
		t.Helper()
		if l, _ := os.ReadDir(filepath.Join(desti, dirCopies)); len(l) != 0 {
			t.Fatalf("left behind: %v", l)
		}
	}
	id := veu(t, m)["sol"].ID
	escriuA(t, mira, map[string]string{"sol/nou.txt": "nou"})
	if err := m.copia(ctx, id); !errors.Is(err, errCanviat) {
		t.Fatal(err)
	}
	buit()
	id = veu(t, m)["sol"].ID
	now := m.clock.Now()
	m.clock.Now = func() time.Time { return now.Add(validesaSi + time.Minute) }
	if err := m.copia(ctx, id); !errors.Is(err, errCaducada) {
		t.Fatal(err)
	}
	id = veu(t, m)["sol"].ID
	be(t, m.atura())
	if err := m.copia(ctx, id); !errors.Is(err, errJaAturat) {
		t.Fatal(err)
	}
	be(t, m.desperta())
	// Stopped half way: the cut comes from talla, as the button does.
	root, err := os.OpenRoot(filepath.Join(mira, "sol"))
	be(t, err)
	defer root.Close()
	cx, cancel := context.WithCancel(ctx)
	x := (&mirador{ctx: cx, root: root, left: 100}).mapa(".")
	cancel()
	if err := fesCopia(cx, root, desti, "tallada", x); !errors.Is(err, errAturada) {
		t.Fatal(err)
	}
	buit()
	// A register that was touched stops every action.
	be(t, os.WriteFile(m.path(fileAccions), []byte(`{"seq":7}`+"\n"), 0o600))
	id = veuSense(t, m)
	if err := m.copia(ctx, id); !errors.Is(err, errRegistre) {
		t.Fatal(err)
	}
	buit()
}

func veuSense(t *testing.T, m maquina) string {
	t.Helper()
	be(t, m.casa.mira(ctx))
	k, err := m.llegeixCarpeta()
	be(t, err)
	return k.Troballes[0].ID
}

func TestAturaTallaLaCopia(t *testing.T) {
	m, _, _ := mon(t)
	stopped := false
	m.stop = func() { stopped = true }
	be(t, m.atura())
	if !stopped {
		t.Fatal("the pause does not stop the copy")
	}
}
