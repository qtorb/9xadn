package main

// The runner (B5) over a synthetic Wikidata in memory, behind the real
// adapter/wikidata client: no network.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/wikidata"
	"github.com/qtorb/9xadn/explore"
)

// fakeWD is a small synthetic graph: entity n points to 3n+1, 3n+2 and 3n+3
// through whitelisted properties and is pointed to by n/3. With cut ≥ 0, every
// request after the first cut fails, as when the network goes down.
type fakeWD struct {
	sent, cut int
}

func (f *fakeWD) RoundTrip(r *http.Request) (*http.Response, error) {
	f.sent++
	if f.cut >= 0 && f.sent > f.cut {
		return nil, errors.New("xarxa tallada (prova)")
	}
	q := r.URL.Query()
	var body any
	switch q.Get("action") {
	case "wbgetentities":
		ents := map[string]any{}
		for _, id := range strings.Split(q.Get("ids"), "|") {
			n, _ := strconv.Atoi(id[1:])
			label := "entitat sintètica " + id
			claim := func(t int) []any {
				return []any{map[string]any{"rank": "normal", "mainsnak": map[string]any{"snaktype": "value",
					"datavalue": map[string]any{"type": "wikibase-entityid", "value": map[string]any{"id": "Q" + strconv.Itoa(t)}}}}}
			}
			ents[id] = map[string]any{"id": id, "lastrevid": 100 + n,
				"labels":       map[string]any{"en": map[string]string{"value": label}, "ca": map[string]string{"value": label}},
				"descriptions": map[string]any{"en": map[string]string{"value": "sintètic"}, "ca": map[string]string{"value": "sintètic"}},
				"sitelinks":    map[string]any{"enwiki": map[string]string{"title": label}, "cawiki": map[string]string{"title": label}},
				"claims":       map[string]any{"P361": claim(3*n + 1), "P366": claim(3*n + 2), "P921": claim(3*n + 3), "P31": claim(5)},
			}
		}
		body = map[string]any{"entities": ents}
	case "query":
		s := q.Get("srsearch")
		n, _ := strconv.Atoi(s[strings.LastIndex(s, "=")+2:])
		hits := []any{}
		if n > 3 {
			hits = append(hits, map[string]string{"title": "Q" + strconv.Itoa(n/3)})
		}
		body = map[string]any{"query": map[string]any{"searchinfo": map[string]int{"totalhits": len(hits)}, "search": hits}}
	}
	raw, _ := json.Marshal(body)
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(bytes.NewReader(raw)), Request: r}, nil
}

// at is a fake world on day d (2026-12-19 is day 20806) with the Wikidata f.
func at(d int, f *fakeWD) env {
	return env{
		now: func() time.Time { return time.Unix(int64(d)*86400+4*3600, 0) },
		graph: func(day int) explore.Graph {
			return wikidata.New(wikidata.Options{Transport: f, Gap: time.Nanosecond, Day: day})
		},
	}
}

func sh(t *testing.T, e env, args ...string) result {
	t.Helper()
	var o, er bytes.Buffer
	c := runWith(context.Background(), args, &o, &er, e)
	return result{c, o.String(), er.String()}
}

// newRealXen creates a v2 Xen anchored at Q90 in a new data folder.
func newRealXen(t *testing.T) string {
	t.Helper()
	data := t.TempDir()
	if r := sh(t, at(20806, nil), "new", "--data", data, "--life", lifeFile(t), "--day", "20806", "--rules", "v2"); r.code != 0 {
		t.Fatalf("new: %+v", r)
	}
	if r := sh(t, at(20806, nil), "anchor", "--data", data, "--xen", xen, "--qid", "Q90", "--text", anchorText); r.code != 0 {
		t.Fatalf("anchor: %+v", r)
	}
	return data
}

func readReport(t *testing.T, data, date string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(data, xen, "reports", date+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// G7: tick twice on one day writes one cycle; a day without tick is lost and
// the report says so; the report holds no anchor text and no label.
func TestTick(t *testing.T) {
	data := newRealXen(t)
	f := &fakeWD{cut: -1}
	r := sh(t, at(20806, f), "tick", "--data", data, "--xen", xen)
	if r.code != 0 {
		t.Fatalf("tick: %+v", r)
	}
	rep := readReport(t, data, "2026-12-19")
	for _, want := range []string{"informe del 2026-12-19 (dia 20806)", "cicle 1 ·", "tancament:", "dies amb cicle: 1 · dies perduts: 0"} {
		if !strings.Contains(rep, want) {
			t.Fatalf("report lacks %q:\n%s", want, rep)
		}
	}
	if r.out != rep {
		t.Fatal("the systemd output is not the report")
	}
	sent := f.sent
	again := sh(t, at(20806, f), "tick", "--data", data, "--xen", xen)
	if again.code != 0 || !strings.Contains(again.out, "ja està fet") || f.sent != sent || readReport(t, data, "2026-12-19") != rep {
		t.Fatalf("second tick of the day: %+v, %d requests", again, f.sent-sent)
	}
	r = sh(t, at(20808, f), "tick", "--data", data, "--xen", xen)
	rep = readReport(t, data, "2026-12-21")
	if r.code != 0 || !strings.Contains(rep, "cicle 2 ·") || !strings.Contains(rep, "dies amb cicle: 2 · dies perduts: 1 (2026-12-20)") {
		t.Fatalf("lost day: %+v\n%s", r, rep)
	}
	for _, out := range []string{rep, r.out, r.errs} {
		if strings.Contains(out, anchorText) || strings.Contains(out, "entitat sintètica") {
			t.Fatalf("text in the report or the output:\n%s", out)
		}
	}
	if v := sh(t, at(20808, nil), "verify", "--data", data, "--xen", xen); v.code != 0 {
		t.Fatalf("verify: %+v", v)
	}
}

// Criterion 4 of the sprint: the network goes down in the middle of a cycle;
// the cycle closes with font_fallida, and the next day's cycle works.
func TestNetworkCut(t *testing.T) {
	data := newRealXen(t)
	r := sh(t, at(20806, &fakeWD{cut: 3}), "tick", "--data", data, "--xen", xen)
	rep := readReport(t, data, "2026-12-19")
	if r.code != 0 || !strings.Contains(rep, "tancament: font_fallida") {
		t.Fatalf("cut: %+v\n%s", r, rep)
	}
	r = sh(t, at(20807, &fakeWD{cut: -1}), "tick", "--data", data, "--xen", xen)
	rep = readReport(t, data, "2026-12-20")
	if r.code != 0 || !strings.Contains(rep, "cicle 2 ·") || strings.Contains(rep, "font_fallida") {
		t.Fatalf("day after: %+v\n%s", r, rep)
	}
	if v := sh(t, at(20807, nil), "verify", "--data", data, "--xen", xen); v.code != 0 {
		t.Fatalf("verify: %+v", v)
	}
}

// G7: a xen-run that died holding the lock does not stop the next tick, and
// the report says the lock was broken.
func TestTickOrphanLock(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("an orphan lock is never broken on Windows: there is no /proc to tell a dead owner (BUILDER261)")
	}
	data := newRealXen(t)
	dead := exec.Command("true")
	if err := dead.Run(); err != nil {
		t.Fatal(err)
	}
	host, _ := os.Hostname()
	raw, _ := json.Marshal(map[string]any{"PID": dead.Process.Pid, "Host": host, "Start": 12345})
	if err := os.WriteFile(filepath.Join(data, xen, "lock"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	r := sh(t, at(20806, &fakeWD{cut: -1}), "tick", "--data", data, "--xen", xen)
	if r.code != 0 || !strings.Contains(readReport(t, data, "2026-12-19"), "bloqueig orfe trencat: el procés "+strconv.Itoa(dead.Process.Pid)) {
		t.Fatalf("%+v", r)
	}
}

// feedback answers a troballa with the system clock; a wrong answer or seq is
// refused. The troballa comes from cycles on the synthetic fixture.
func TestFeedbackCommand(t *testing.T) {
	data := t.TempDir()
	if r := sh(t, at(1, nil), "new", "--data", data, "--life", lifeFile(t), "--day", "1", "--rules", "v2"); r.code != 0 {
		t.Fatalf("new: %+v", r)
	}
	if r := sh(t, at(1, nil), "anchor", "--data", data, "--xen", xen, "--qid", anchorA, "--text", anchorText); r.code != 0 {
		t.Fatalf("anchor: %+v", r)
	}
	var seq int
	for d := 1; d <= 7 && seq == 0; d++ {
		if r := sh(t, at(d, nil), "cycle", "--data", data, "--xen", xen, "--day", strconv.Itoa(d), "--fixture", fixturePth); r.code != 0 {
			t.Fatalf("%+v", r)
		}
		seq = firstFinding(t, data)
	}
	if seq == 0 {
		t.Fatal("no troballa in 7 synthetic cycles")
	}
	today := at(20806, nil)
	if r := sh(t, today, "feedback", "--data", data, "--xen", xen, "--troballa", strconv.Itoa(seq), "--resposta", "potser"); r.code != 1 || !strings.Contains(r.errs, "bad_answer") {
		t.Fatalf("%+v", r)
	}
	if r := sh(t, today, "feedback", "--data", data, "--xen", xen, "--troballa", "1", "--resposta", "guarda"); r.code != 1 || !strings.Contains(r.errs, "no_finding") {
		t.Fatalf("%+v", r)
	}
	if r := sh(t, today, "feedback", "--data", data, "--xen", xen, "--troballa", strconv.Itoa(seq), "--resposta", "guarda"); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	r := sh(t, today, "show", "--data", data, "--xen", xen)
	if r.code != 0 || !strings.Contains(r.out, "dia 20806 resposta \"guarda\" a la troballa #"+strconv.Itoa(seq)) {
		t.Fatalf("%+v", r)
	}
	if r := sh(t, today, "verify", "--data", data, "--xen", xen); r.code != 0 {
		t.Fatalf("%+v", r)
	}
}

func firstFinding(t *testing.T, data string) int {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(data, xen, "trajectory.json"))
	if err != nil {
		t.Fatal(err)
	}
	var tr explore.Trajectory
	if err := json.Unmarshal(raw, &tr); err != nil {
		t.Fatal(err)
	}
	for _, e := range tr.Events {
		if e.Kind == explore.KindFinding {
			return e.Seq
		}
	}
	return 0
}
