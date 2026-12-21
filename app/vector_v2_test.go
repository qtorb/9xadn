package app_test

// The vector of the journal v2 (E14a, doc 26 §1.6): two SYNTHETIC recordings,
// two llista cycles with a resposta between them, and the journal they give.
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

// makeVector builds the vector in dir and returns the XenID.
func makeVector(t testing.TB, dir string) string {
	t.Helper()
	rec1, rec2 := recording(t, world(t, day0)), recording(t, world(t, day0, 1))
	for name, b := range map[string][]byte{"recording-1.json": rec1, "recording-2.json": rec2} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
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
	f1, _, err := font.Load(rec1)
	if err != nil {
		t.Fatal(err)
	}
	r1, err := app.CicleLlista(ctx, j, f1, today(day0), id)
	if err != nil || len(r1.Proposals) != 3 {
		t.Fatalf("cycle 1: %+v %v", r1, err)
	}
	// The person answers soroll to the alert (E14b brings the command; the
	// vector already holds the event, as §1.3 defines it).
	_, _, v, err := j.LoadV2(id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := j.AppendV2(id, v, []projectes.Event{{Seq: r1.Proposals[2].Seq + 1, Day: day0, Kind: projectes.KindAnswer,
		Answer: projectes.AnswerNoise, Ref: r1.Proposals[1].Seq}}, nil); err != nil {
		t.Fatal(err)
	}
	f2, _, err := font.Load(rec2)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := app.CicleLlista(ctx, j, f2, today(day0+1), id)
	if err != nil || len(r2.Proposals) != 1 {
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
	if err != nil || rep.Cycles != 2 || rep.Proposals != 4 {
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
