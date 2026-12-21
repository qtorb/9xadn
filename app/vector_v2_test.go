package app_test

// The vector of the journal v2 (E14a and E14b, doc 26 §1.6): two SYNTHETIC
// recordings, a llista cycle, two answers, an agenda cycle that finds the
// issue of an accepted proposal (an accio), and the journal they give.
// XEN_V2_WRITE=1 rewrites testdata/trajectory-v2; otherwise the test makes the
// journal again and compares it byte for byte, then verifies the stored one.

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
)

const vectorDir = "testdata/trajectory-v2"

func recording(t testing.TB, s synth) []byte {
	t.Helper()
	rec := font.NewRecorder(s)
	for k := range s {
		path, query, _ := cutQuery(k)
		if _, err := rec.Get(ctx, font.Request{Path: path, Query: query}); err != nil {
			t.Fatal(err)
		}
	}
	b, err := json.MarshalIndent(rec.Recording("api.github.com", "SINTÈTIC: repositoris inventats per al vector v2", true), "", " ")
	if err != nil {
		t.Fatal(err)
	}
	return append(b, '\n')
}

func cutQuery(key string) (string, map[string]string, bool) {
	path, raw, ok := bytes.Cut([]byte(key), []byte("?"))
	q := map[string]string{}
	if ok {
		for _, kv := range bytes.Split(raw, []byte("&")) {
			k, v, _ := bytes.Cut(kv, []byte("="))
			q[string(k)] = string(v)
		}
	}
	return string(path), q, ok
}

// makeVector builds the vector in dir and returns the XenID: cycle 1 in llista,
// the answers si to the CI issue and soroll to the alert, then cycle 2 in
// agenda over a source where the issue with the marker of the first proposal
// exists, so the cycle records its accio. The recording of day 2 holds that
// marker, so it is made after cycle 1.
func makeVector(t testing.TB, dir string) string {
	t.Helper()
	jdir := filepath.Join(dir, "journal")
	if err := os.Mkdir(jdir, 0o700); err != nil {
		t.Fatal(err)
	}
	j, err := files.Open(jdir)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	tr, err := app.CrearProjectes(j, zeros{}, []string{"github:sintetic/alfa", "github:sintetic/beta"})
	if err != nil {
		t.Fatal(err)
	}
	id := tr.XenID
	rec1 := recording(t, world(t, day0))
	f1, _, err := font.Load(rec1)
	if err != nil {
		t.Fatal(err)
	}
	r1, err := app.CicleProjectes(ctx, j, f1, today(day0), id, projectes.ModeList)
	if err != nil || len(r1.Proposals) != 3 || r1.Proposals[0].Template != projectes.TemplateIssue {
		t.Fatalf("cycle 1: %+v %v", r1, err)
	}
	for _, a := range []struct {
		ref    int
		answer string
	}{{r1.Proposals[0].Seq, projectes.AnswerYes}, {r1.Proposals[1].Seq, projectes.AnswerNoise}} {
		if err := app.RespondreV2(j, today(day0), id, a.ref, a.answer); err != nil {
			t.Fatal(err)
		}
	}
	d := day0 + 1
	rec2 := recording(t, withIssues(t, world(t, day0, 1), "sintetic/alfa", d,
		[]obj{issueObj(60, d, "Issue creada a partir de la proposta.\nxen-proposta: "+r1.Proposals[0].Marker)}))
	for name, b := range map[string][]byte{"recording-1.json": rec1, "recording-2.json": rec2} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	f2, _, err := font.Load(rec2)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := app.CicleProjectes(ctx, j, f2, today(d), id, projectes.ModeAgenda)
	if err != nil || len(r2.Actions) != 1 || r2.Actions[0].Ref != r1.Proposals[0].Seq || r2.Steps == 0 {
		t.Fatalf("cycle 2: %+v %v", r2, err)
	}
	return id
}

// tree reads every file under dir but the lock and the process files.
func tree(t testing.TB, dir string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if filepath.Ext(rel) != ".json" {
			return nil // locks and process marks are of the machine, not of the journal
		}
		out[filepath.ToSlash(rel)], err = os.ReadFile(p)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestVectorV2(t *testing.T) {
	if os.Getenv("XEN_V2_WRITE") == "1" {
		if err := os.RemoveAll(vectorDir); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(vectorDir, 0o700); err != nil {
			t.Fatal(err)
		}
		makeVector(t, vectorDir)
	}
	want := tree(t, vectorDir)
	tmp := t.TempDir()
	id := makeVector(t, tmp)
	got := tree(t, tmp)
	if len(got) != len(want) {
		t.Fatalf("%d files, the vector has %d", len(got), len(want))
	}
	for name, b := range want {
		if !bytes.Equal(got[name], b) {
			t.Fatalf("%s differs from the vector", name)
		}
	}
	for _, name := range []string{"recording-1.json", "recording-2.json"} {
		_, rec, err := font.Load(want[name])
		if err != nil || !rec.Synthetic {
			t.Fatalf("%s: not a synthetic recording", name)
		}
	}
	j, err := files.Open(filepath.Join(tmp, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	rep, err := app.VerificarV2(j, id)
	if err != nil || rep.Cycles != 2 || rep.Proposals != 4 || rep.Actions != 1 || rep.Walks != 1 {
		t.Fatalf("verify %+v %v", rep, err)
	}
	// The stored trajectory parses strictly and with an unknown field it does not.
	raw := want["journal/"+id+"/trajectory.json"]
	if projectes.PeekVersion(raw) != 2 {
		t.Fatal("not a journal v2")
	}
	bad := bytes.Replace(raw, []byte(`{"Version":2,`), []byte(`{"Version":2,"Model":"x",`), 1)
	if bytes.Equal(bad, raw) {
		t.Fatal("could not add the unknown field")
	}
	if _, _, err := projectes.Parse(bad, nil); err == nil {
		t.Fatal("an unknown field was accepted")
	}
}
