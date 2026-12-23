//go:build !js

package arch_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/adapter/ninex"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
	"github.com/qtorb/9xadn/web"
)

// The copy of ninex.mjs the app loads is the one of the vectors, byte for
// byte: there is one implementation, checked by check.mjs.
func TestNinexDeLApp(t *testing.T) {
	a, err := os.ReadFile("adapter/ninex/web/ninex.mjs")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("web/xen/ninex.mjs")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("web/xen/ninex.mjs differs from adapter/ninex/web/ninex.mjs: copy it again")
	}
}

// TestBaixaAlNavegador (doc 31, P2, «fet vol dir»): the organism is
// downloaded in an emulated mobile browser, sealed there with a phrase that
// leaves the page in no request, and the file is imported into an empty
// folder with the same trajectory, byte for byte. Once with the organism
// active and once paused. With a wrong phrase nothing opens. SYNTHETIC data.
//
// It needs Python's playwright and a Chromium; without them it is skipped,
// unless XEN_E2E is set (CI), where it must run.
func TestBaixaAlNavegador(t *testing.T) {
	if err := exec.Command("python3", "-c", "import playwright").Run(); err != nil {
		if os.Getenv("XEN_E2E") != "" {
			t.Fatal("XEN_E2E is set and playwright is not installed")
		}
		t.Skip("python playwright is not installed")
	}
	const frase = "frase sintètica de prova 20261223"
	xenRun := filepath.Join(t.TempDir(), "xen-run")
	if o, err := exec.Command("go", "build", "-o", xenRun, "./cmd/xen-run").CombinedOutput(); err != nil {
		t.Fatalf("build xen-run: %v\n%s", err, o)
	}
	for _, pausat := range []bool{false, true} {
		name := "actiu"
		if pausat {
			name = "en pausa"
		}
		t.Run(name, func(t *testing.T) {
			// A synthetic organism, and the answer the motor gives to exporta.
			data := t.TempDir()
			j, err := files.Open(data)
			if err != nil {
				t.Fatal(err)
			}
			tr, err := app.CrearProjectes(j, rand.Reader, []string{"github:sintetic/alfa", "github:sintetic/beta"})
			if err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile("app/testdata/trajectory-v2/recording-1.json")
			if err != nil {
				t.Fatal(err)
			}
			f, _, err := font.Load(raw)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := app.CicleProjectes(context.Background(), j, f, fixed.Clock(20808), tr.XenID, projectes.ModeAgenda); err != nil {
				t.Fatal(err)
			}
			if pausat {
				if err := app.PausarV2(j, fixed.Clock(20808), tr.XenID); err != nil {
					t.Fatal(err)
				}
			}
			blocks, err := j.Export(tr.XenID)
			j.Close()
			if err != nil {
				t.Fatal(err)
			}
			answer, _ := json.Marshal(struct {
				OK     bool              `json:"ok"`
				Blocks map[string][]byte `json:"blocs"`
			}{true, blocks})

			// The app, as it is embedded, and the three routes it asks.
			var mu sync.Mutex
			var seen []string
			mux := http.NewServeMux()
			for path, file := range map[string][2]string{
				"/{$}":               {"xen/index.html", "text/html; charset=utf-8"},
				"/xen.css":           {"xen/xen.css", "text/css; charset=utf-8"},
				"/organisme.css":     {"xen/organisme.css", "text/css; charset=utf-8"},
				"/organisme.js":      {"xen/organisme.js", "text/javascript; charset=utf-8"},
				"/inter-tight.woff2": {"xen/inter-tight.woff2", "font/woff2"},
				"/xen.js":            {"xen/xen.js", "text/javascript; charset=utf-8"},
				"/ninex.mjs":         {"xen/ninex.mjs", "text/javascript; charset=utf-8"},
			} {
				b, err := web.App.ReadFile(file[0])
				if err != nil {
					t.Fatal(err)
				}
				mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", file[1])
					w.Write(b)
				})
			}
			// The browser asks for an icon the app does not have.
			mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
			mux.HandleFunc("GET /api/estat", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, `{"Compte":"0123456789abcdef"}`)
			})
			mux.HandleFunc("GET /api/xen/avui", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, `{"versio":1,"estat":"res","data":"2026-12-23","agenda":{"mirat":[],"no_mirat":[]}}`)
			})
			// The first four requests are refused, each its own way; the
			// fifth gives the organism.
			intent := 0
			mux.HandleFunc("GET /api/xen/exporta", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				mu.Lock()
				intent++
				n := intent
				mu.Unlock()
				switch n {
				case 1:
					w.Header().Set("Retry-After", "5")
					w.WriteHeader(http.StatusServiceUnavailable)
					io.WriteString(w, `{"error":"ocupat"}`)
				case 2:
					w.Header().Set("Retry-After", "1200")
					w.WriteHeader(http.StatusTooManyRequests)
					io.WriteString(w, `{"error":"massa_exportacions"}`)
				case 3:
					w.WriteHeader(http.StatusBadGateway)
					io.WriteString(w, `{"error":"motor"}`)
				case 4:
					io.WriteString(w, `{"ok":true,"blocs":{}}`)
				default:
					w.Write(answer)
				}
			})
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
				var h bytes.Buffer
				r.Header.Write(&h)
				mu.Lock()
				seen = append(seen, r.Method+" "+r.URL.String()+"\n"+h.String()+"\n"+string(body))
				mu.Unlock()
				mux.ServeHTTP(w, r)
			}))
			defer srv.Close()

			out := t.TempDir()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			cmd := exec.CommandContext(ctx, "python3", "web/xen/baixa_e2e.py", srv.URL, out, frase)
			if o, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("browser: %v\n%s", err, o)
			}

			// What reached the server never carries the phrase.
			mu.Lock()
			exports := 0
			for _, s := range seen {
				if strings.Contains(s, frase) || strings.Contains(s, "frase+sint") || strings.Contains(s, "frase%20sint") {
					t.Fatalf("the phrase reached the server: %.80s", s)
				}
				if strings.HasPrefix(s, "GET /api/xen/exporta") {
					exports++
				}
			}
			mu.Unlock()
			if exports != 5 {
				t.Fatalf("%d requests to exporta for four refusals, one download and one «again»", exports)
			}
			nom, _ := os.ReadFile(filepath.Join(out, "nom.txt"))
			if !regexp.MustCompile(`^9xadn-\d{4}-\d{2}-\d{2}\.9x$`).Match(nom) {
				t.Fatalf("file name %q", nom)
			}
			first, err := os.ReadFile(filepath.Join(out, "primer.9x"))
			if err != nil {
				t.Fatal(err)
			}
			second, _ := os.ReadFile(filepath.Join(out, "segon.9x"))
			if !bytes.Equal(first, second) {
				t.Fatal("«Torna'l a baixar» gave another file")
			}
			// A 9X02 that the Go reader opens, with the blocks of the organism.
			if !bytes.HasPrefix(first, []byte("9X02")) || bytes.Contains(first, []byte("sintetic/alfa")) {
				t.Fatal("the file is not a sealed 9X02")
			}
			if _, err := ninex.Open(first, "una altra frase ben llarga"); err == nil {
				t.Fatal("the file opened with a wrong phrase")
			}
			file, err := ninex.Open(first, frase)
			if err != nil {
				t.Fatal(err)
			}
			got := file.Blocks
			if len(got) != len(blocks) {
				t.Fatalf("%d blocks, want %d", len(got), len(blocks))
			}
			for k, v := range blocks {
				if !bytes.Equal(got[k], v) {
					t.Fatalf("block %s differs", k)
				}
			}
			// Imported into an empty folder: the same organism, the same
			// trajectory by SHA-256, and still paused if it was.
			dst := t.TempDir()
			j2, err := files.Open(dst)
			if err != nil {
				t.Fatal(err)
			}
			defer j2.Close()
			id, _, err := j2.Import(got)
			if err != nil || id != tr.XenID {
				t.Fatalf("import: %q %v", id, err)
			}
			a, _ := os.ReadFile(filepath.Join(data, id, "trajectory.json"))
			b, _ := os.ReadFile(filepath.Join(dst, id, "trajectory.json"))
			if sha256.Sum256(a) != sha256.Sum256(b) || len(a) == 0 {
				t.Fatal("the imported trajectory has another SHA-256")
			}
			if p, err := app.PausadaV2(j2, id); err != nil || p != pausat {
				t.Fatalf("paused after import: %v %v", p, err)
			}
			// And with the program a person would use: xen-run importa and
			// verify. With a wrong phrase, importa writes nothing.
			run := func(dir, pass string, args ...string) (string, error) {
				c := exec.Command(xenRun, append(args, "--data", dir)...)
				c.Stdin = strings.NewReader(pass + "\n")
				o, err := c.CombinedOutput()
				return string(o), err
			}
			wrong := filepath.Join(t.TempDir(), "buida")
			if o, err := run(wrong, "una altra frase ben llarga", "importa", "--in", filepath.Join(out, "primer.9x")); err == nil {
				t.Fatalf("xen-run importa took a wrong phrase: %s", o)
			}
			if es, _ := os.ReadDir(wrong); len(es) != 0 {
				t.Fatalf("importa with a wrong phrase wrote %d entries", len(es))
			}
			cli := filepath.Join(t.TempDir(), "nova")
			if o, err := run(cli, frase, "importa", "--in", filepath.Join(out, "primer.9x")); err != nil {
				t.Fatalf("xen-run importa: %v\n%s", err, o)
			}
			if o, err := run(cli, "", "verify", "--xen", id); err != nil {
				t.Fatalf("xen-run verify: %v\n%s", err, o)
			}
			c, _ := os.ReadFile(filepath.Join(cli, id, "trajectory.json"))
			if sha256.Sum256(a) != sha256.Sum256(c) {
				t.Fatal("xen-run importa wrote another trajectory")
			}
		})
	}
}
