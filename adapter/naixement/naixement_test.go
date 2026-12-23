package naixement

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// SYNTHETIC repositories.

func TestRepo(t *testing.T) {
	for in, want := range map[string]string{
		"sintetic/alfa":                        "sintetic/alfa",
		" Sintetic/Alfa ":                      "sintetic/alfa",
		"https://github.com/sintetic/alfa":     "sintetic/alfa",
		"https://github.com/Sintetic/alfa.git": "sintetic/alfa",
		"https://github.com/sintetic/alfa/":    "sintetic/alfa",
		"a-b/c.d_e-f":                          "a-b/c.d_e-f",
		"":                                     "",
		"alfa":                                 "",
		"sintetic/alfa/issues":                 "",
		// What people paste (review of PR 213).
		"https://github.com/sintetic/alfa/pull":           "sintetic/alfa",
		"github.com/sintetic/alfa":                        "sintetic/alfa",
		"https://www.github.com/Sintetic/Alfa":            "sintetic/alfa",
		"www.github.com/sintetic/alfa.git":                "sintetic/alfa",
		"https://github.com/sintetic/alfa/tree/main/docs": "sintetic/alfa",
		"https://github.com/sintetic/alfa?tab=readme":     "sintetic/alfa",
		"https://github.com/sintetic/alfa#readme":         "sintetic/alfa",
		"https://github.com/sintetic/alfa.git?x=1#y":      "sintetic/alfa",
		"https://github.com/sintetic/alfa/issues/3?q=a/b": "sintetic/alfa",
		"https://github.com/sintetic":                     "",
		"https://github.com/sintetic/":                    "",
		"https://github.com//alfa":                        "",
		"https://github.com/sintetic/..":                  "",
		"https://github.com/sintetic/../alfa":             "",
		"https://github.com/?a/b":                         "",
		"https://github.com/sintetic?x=/alfa":             "",
		"https://api.github.com/repos/sintetic/alfa":      "",
		"https://gist.github.com/sintetic/alfa":           "",
		"ftp://github.com/sintetic/alfa":                  "",
		"https://github.com@example.org/sintetic/alfa":    "",
		"github.com.example.org/sintetic/alfa":            "",
		"example.org/github.com/sintetic/alfa":            "",
		"http://github.com/sintetic/alfa":                 "",
		"https://example.org/sintetic/alfa":               "",
		"https://github.com.example.org/a/b":              "",
		"-sintetic/alfa":                                  "",
		"sintetic-/alfa":                                  "",
		"sin--tetic/alfa":                                 "",
		"sintetic/..":                                     "",
		"sintetic/.":                                      "",
		"sintetic/al fa":                                  "",
		"sintetic/alfa?x=1":                               "",
		"sintetic/alfa#x":                                 "",
		"../sintetic/alfa":                                "",
		"sintetic/alfa\n":                                 "sintetic/alfa",
		"sintetic/al\nfa":                                 "",
		"sintetic/" + strings.Repeat("a", 101):            "",
		strings.Repeat("a", 40) + "/alfa":                 "",
		"sintètic/alfa":                                   "",
	} {
		if got := Repo(in); got != want {
			t.Errorf("Repo(%q) = %q, want %q", in, got, want)
		}
	}
	if r, err := Repos([]string{"b/b", "A/a", "b/b"}); err != nil || !slices.Equal(r, []string{"a/a", "b/b"}) {
		t.Fatalf("Repos: %v %v", r, err)
	}
	for _, bad := range [][]string{nil, {}, {"a/a", "b/b", "c/c", "d/d"}, {"a/a", "no"}} {
		if _, err := Repos(bad); !errors.Is(err, ErrRepos) {
			t.Errorf("Repos(%v): %v", bad, err)
		}
	}
}

func TestSolicitud(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "placa") // made on the first request
	if _, err := Solicitud(dir); !errors.Is(err, ErrCap) {
		t.Fatal(err)
	}
	if e, err := LlegeixEstat(dir); err != nil || e != (Estat{}) {
		t.Fatalf("%+v %v", e, err)
	}
	if err := Demana(dir, []string{"sintetic/beta", "sintetic/alfa"}, 100); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{fitxerSolicitud, fitxerEstat} {
		if fi, err := os.Stat(filepath.Join(dir, f)); err != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("%s: %v %v", f, fi, err)
		}
	}
	if r, err := Solicitud(dir); err != nil || !slices.Equal(r, []string{"sintetic/alfa", "sintetic/beta"}) || !Pendent(dir) {
		t.Fatalf("%v %v", r, err)
	}
	if err := Demana(dir, []string{"sintetic/alfa"}, 100); !errors.Is(err, ErrPendent) {
		t.Fatalf("a second request: %v", err)
	}
	if err := Acaba(dir, "sintetic/beta", MotiuNoDisponible); err != nil {
		t.Fatal(err)
	}
	if e, _ := LlegeixEstat(dir); Pendent(dir) || e != (Estat{Dia: 100, Intents: 1, Repo: "sintetic/beta", Motiu: MotiuNoDisponible}) {
		t.Fatalf("after the end: %+v", e)
	}
	// A new request clears the error, and each one of the day counts.
	for i := 2; i <= MaxIntents; i++ {
		if err := Demana(dir, []string{"sintetic/alfa"}, 100); err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		if e, _ := LlegeixEstat(dir); e.Intents != i || e.Motiu != "" || e.Repo != "" {
			t.Fatalf("request %d: %+v", i, e)
		}
		if err := Acaba(dir, "", MotiuGitHub); err != nil {
			t.Fatal(err)
		}
	}
	if err := Demana(dir, []string{"sintetic/alfa"}, 100); !errors.Is(err, ErrMassaIntents) || Pendent(dir) {
		t.Fatalf("request over the limit: %v", err)
	}
	if err := Demana(dir, []string{"sintetic/alfa"}, 101); err != nil {
		t.Fatalf("the next day: %v", err)
	}
	// Nothing is left behind but the two files.
	entries, _ := os.ReadDir(dir)
	if len(entries) != 2 {
		t.Fatalf("files in the folder: %v", entries)
	}
	// A request that is not valid is said, and Acaba takes it away.
	for _, raw := range []string{`{"repos":["Sintetic/Alfa"]}`, `{"repos":[]}`, `{"repos":["a/a"],"x":1}`, `no`, `{"repos":["b/b","a/a"]}`, strings.Repeat(" ", maxFitxer+1)} {
		os.WriteFile(filepath.Join(dir, fitxerSolicitud), []byte(raw), 0o600)
		if _, err := Solicitud(dir); !errors.Is(err, ErrRepos) {
			t.Errorf("%.30q: %v", raw, err)
		}
	}
	if err := Acaba(dir, "", MotiuIntern); err != nil || Pendent(dir) {
		t.Fatalf("%v", err)
	}
	// Acaba with no request and no state still writes how it went.
	otra := t.TempDir()
	if err := Acaba(otra, "", MotiuIntern); err != nil {
		t.Fatal(err)
	}
	if e, _ := LlegeixEstat(otra); e.Motiu != MotiuIntern {
		t.Fatalf("%+v", e)
	}
}

func TestFonts(t *testing.T) {
	dir := t.TempDir()
	if f, err := LlegeixFonts(dir); err != nil || len(f.NoDisponibles) != 0 {
		t.Fatalf("%+v %v", f, err)
	}
	if err := DesaFonts(dir, 7, []string{"sintetic/beta", "sintetic/alfa", "sintetic/beta"}); err != nil {
		t.Fatal(err)
	}
	if f, err := LlegeixFonts(dir); err != nil || f.Dia != 7 || !slices.Equal(f.NoDisponibles, []string{"sintetic/alfa", "sintetic/beta"}) {
		t.Fatalf("%+v %v", f, err)
	}
	if err := DesaFonts(dir, 8, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, fitxerFonts)); !os.IsNotExist(err) {
		t.Fatalf("the file stays: %v", err)
	}
	if err := DesaFonts(dir, 8, nil); err != nil {
		t.Fatalf("nothing to take away: %v", err)
	}
	os.WriteFile(filepath.Join(dir, fitxerFonts), []byte(`{"dia":1,"no_disponibles":["<script>"]}`), 0o600)
	if _, err := LlegeixFonts(dir); err == nil {
		t.Fatal("a name that is not a repository was read")
	}
}
