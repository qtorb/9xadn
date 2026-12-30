//go:build !js

package agents

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func gitT(t *testing.T, dir string, args ...string) {
	t.Helper()
	// Sense manteniment automàtic: des del git 2.47, «commit» el deixa corrent
	// en segon pla i pot canviar .git mentre la prova en compara l'empremta.
	cmd := exec.Command("git", append([]string{"-c", "maintenance.auto=false", "-c", "user.name=Albert", "-c", "user.email=albert@example.com", "-c", "commit.gpgsign=false", "-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func nouRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no instal·lat")
	}
	dir := t.TempDir()
	gitT(t, dir, "init", "-q", "-b", "main")
	return dir
}

func commit(t *testing.T, dir, autor, correu, fitxer, contingut, missatge string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, fitxer), []byte(contingut), 0o600); err != nil {
		t.Fatal(err)
	}
	gitT(t, dir, "add", "--", fitxer)
	gitT(t, dir, "-c", "user.name="+autor, "-c", "user.email="+correu, "commit", "-q", "-m", missatge)
}

// empremta resumeix tot el repositori (inclosa .git) per comprovar que no canvia.
func empremta(t *testing.T, dir string) string {
	t.Helper()
	h := sha256.New()
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		h.Write([]byte(rel + "\n"))
		if d.Type().IsRegular() {
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			h.Write(b)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func TestClassifica(t *testing.T) {
	casos := []struct {
		autor, correu, msg, branca string
		vol                        []string
	}{
		{"Claude", "noreply@anthropic.com", "x", "main", []string{"claude"}},
		{"Albert", "a@example.com", "canvi\n\nCo-Authored-By: Cursor Agent <c@cursor.com>", "main", []string{"cursor"}},
		{"Albert", "a@example.com", "canvi", "codex/prova", []string{"codex"}},
		{"Albert", "a@example.com", "canvi", "grok/prova", []string{"grok"}},
		{"copilot-swe-agent[bot]", "x@x", "canvi", "main", []string{"copilot"}},
		{"Albert", "a@example.com", "canvi", "main", []string{"huma"}},
		{"Albert", "a@example.com", "arregla el cursor del ratolí", "main", []string{"huma"}}, // el missatge no és un trailer
		{"Albert", "a@example.com", "x\n\nCo-authored-by: Claude <c@a>\nGenerated-by: grok", "claude/x", []string{"claude", "grok"}},
		{"Claudette", "a@example.com", "x", "main", []string{"huma"}}, // paraula sencera
	}
	for _, c := range casos {
		if got := Classifica(c.autor, c.correu, c.msg, c.branca); !slices.Equal(got, c.vol) {
			t.Errorf("Classifica(%q,%q,%q,%q) = %v, volia %v", c.autor, c.correu, c.msg, c.branca, got, c.vol)
		}
	}
}

func TestAuditaColisio(t *testing.T) {
	dir := nouRepo(t)
	commit(t, dir, "Albert", "a@example.com", "README.md", "hola\n", "inici")
	commit(t, dir, "Claude", "noreply@anthropic.com", "compartit.go", "package a\n", "claude: primer pas")
	commit(t, dir, "Albert", "a@example.com", "compartit.go", "package a // grok\n", "retoc de grok\n\nCo-Authored-By: Grok <grok@example.com>")
	commit(t, dir, "Albert", "a@example.com", "nomes-huma.txt", "x\n", "nota personal")
	commit(t, dir, "Albert", "a@example.com", "secret.txt", "x\n", "posa el token ghp_abcdefghijklmnopqrstuvwxyz0123")

	abans := empremta(t, dir)
	inf, err := Audita(context.Background(), dir, time.Now(), []Lease{{Recurs: "repo/compartit.go", Agent: "cursor"}})
	if err != nil {
		t.Fatal(err)
	}
	if empremta(t, dir) != abans {
		t.Fatal("l'auditoria ha modificat el repositori")
	}
	if inf.Branca != "main" || len(inf.Commits) != 5 {
		t.Fatalf("informe: branca %q, %d commits", inf.Branca, len(inf.Commits))
	}
	acts := map[string]int{}
	for _, a := range inf.Activitat {
		acts[a.Agent] = a.Commits
	}
	if acts["claude"] != 1 || acts["grok"] != 1 || acts["huma"] != 3 {
		t.Fatalf("activitat: %+v", inf.Activitat)
	}
	if len(inf.Colisions) != 1 || inf.Colisions[0].Fitxer != "compartit.go" || !slices.Equal(inf.Colisions[0].Agents, []string{"claude", "grok"}) {
		t.Fatalf("col·lisions: %+v", inf.Colisions)
	}
	if inf.Colisions[0].LeaseAgent != "cursor" {
		t.Fatalf("lease no creuat: %+v", inf.Colisions[0])
	}
	for _, c := range inf.Commits {
		if strings.Contains(c.Assumpte, "ghp_") {
			t.Fatalf("secret a l'assumpte: %q", c.Assumpte)
		}
	}
	if inf.Commits[0].Assumpte != assumpteAmagat {
		t.Fatalf("assumpte amb secret no amagat: %q", inf.Commits[0].Assumpte)
	}
}

func TestAuditaNet(t *testing.T) {
	dir := nouRepo(t)
	commit(t, dir, "Claude", "c@anthropic.com", "a.txt", "a", "a")
	commit(t, dir, "Claude", "c@anthropic.com", "a.txt", "b", "b")
	commit(t, dir, "Albert", "a@example.com", "b.txt", "b", "b")
	inf, err := Audita(context.Background(), dir, time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(inf.Colisions) != 0 || len(inf.Commits) != 3 {
		t.Fatalf("net: %+v", inf)
	}
}

func TestAuditaFinestra(t *testing.T) {
	dir := nouRepo(t)
	commit(t, dir, "Claude", "c@anthropic.com", "a.txt", "a", "vell")
	commit(t, dir, "Grok", "g@example.com", "a.txt", "b", "vell 2")
	// D'aquí a 30 dies, els commits queden fora dels últims 7 dies.
	inf, err := Audita(context.Background(), dir, time.Now().Add(30*24*time.Hour), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(inf.Commits) != 0 || len(inf.Colisions) != 0 {
		t.Fatalf("fora de finestra: %+v", inf)
	}
	// Màxim 20 commits.
	for i := 0; i < 25; i++ {
		commit(t, dir, "Albert", "a@example.com", "n.txt", strings.Repeat("x", i+1), "n")
	}
	inf, err = Audita(context.Background(), dir, time.Now(), nil)
	if err != nil || len(inf.Commits) != MaxCommits {
		t.Fatalf("màxim: %v %d", err, len(inf.Commits))
	}
}

func TestNoRepo(t *testing.T) {
	dir := t.TempDir()
	if _, err := ComprovaRepo(dir); !errors.Is(err, ErrNoRepo) {
		t.Fatalf("carpeta normal: %v", err)
	}
	if _, err := Audita(context.Background(), dir, time.Now(), nil); !errors.Is(err, ErrNoRepo) {
		t.Fatalf("audita carpeta normal: %v", err)
	}
	if _, err := ComprovaRepo("relativa"); !errors.Is(err, ErrNoRepo) {
		t.Fatalf("relativa: %v", err)
	}
	if _, err := ComprovaRepo(filepath.Join(dir, "no-existeix")); !errors.Is(err, ErrNoRepo) {
		t.Fatalf("inexistent: %v", err)
	}
	// Repositori buit: vàlid, informe buit.
	r := nouRepo(t)
	if arrel, err := ComprovaRepo(r); err != nil || arrel == "" {
		t.Fatalf("repo buit: %v", err)
	}
	inf, err := Audita(context.Background(), r, time.Now(), nil)
	if err != nil || len(inf.Commits) != 0 {
		t.Fatalf("repo buit audita: %v %+v", err, inf)
	}
}

func TestAuditaBrancaAmagaSecret(t *testing.T) {
	dir := nouRepo(t)
	secret := "ghp_" + "prova_branca_1234" + "ABCD"
	gitT(t, dir, "checkout", "-q", "-b", "claude/fix-"+secret)
	commit(t, dir, "Albert", "a@example.com", "a.txt", "hola", "canvi normal")

	inf, err := Audita(context.Background(), dir, time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if inf.Branca != brancaAmagada {
		t.Fatalf("esperava branca amagada %q, tinc %q", brancaAmagada, inf.Branca)
	}
	if strings.Contains(inf.Branca, secret) {
		t.Fatal("el secret de la branca s'ha filtrat a l'informe")
	}
	// La classificació d'agent pel prefix "claude/" continua funcionant sense exposar la branca.
	if len(inf.Commits) != 1 || !slices.Equal(inf.Commits[0].Agents, []string{AgentClaude}) {
		t.Fatalf("classificació inesperada: %+v", inf.Commits)
	}

	// Una branca normal (inclosa una que contingui la paraula "token") no es censura.
	gitT(t, dir, "checkout", "-q", "-b", "feat/refresh-token")
	inf2, err := Audita(context.Background(), dir, time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if inf2.Branca != "feat/refresh-token" {
		t.Fatalf("branca normal censurada indegudament: %q", inf2.Branca)
	}
}
