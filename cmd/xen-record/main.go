// Command xen-record records wd-sample-v1 (encàrrec 09, CTO36): it runs
// experiment T (engine against random, rules v2, 30 seeds, 7 cycles, budget
// 60) on the five CTO36 anchors against the real Wikidata, through a recorder
// that reads each entity once, and writes the sample to a local file.
//
//	xen-record --out FILE
//
// It is the only command that reaches the network, and only through
// adapter/wikidata (www.wikidata.org, with its User-Agent, one request per
// second at most and Retry-After respected). Albert runs it once, from the VPS
// (CTO2). The cap is 3,000 requests in all, shared equally between the
// anchors. Before anything else it checks the English label of each anchor;
// if one does not match, it stops and writes nothing (CTO36).
//
// The output holds only QIDs, codes and figures; the sample holds Wikidata's
// public data and no text of a person.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/qtorb/9xadn/adapter/record"
	"github.com/qtorb/9xadn/adapter/wikidata"
	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/lab/graph"
)

// Anchors are the CTO36 anchors, fixed before recording, with their English label.
var Anchors = []struct{ QID, Label string }{
	{"Q90", "Paris"},
	{"Q7186", "Marie Curie"},
	{"Q12418", "Mona Lisa"},
	{"Q7378", "elephant"},
	{"Q2736", "association football"},
}

// Cap is the most requests the recording may make, in all (encàrrec 09 §6).
const Cap = 3000

// Note goes in the sample: what it is, without any text of a person.
const Note = "wd-sample-v1: tros real de Wikidata gravat una sola vegada per xen-record (encàrrec 09, CTO36) executant T amb les regles v2 sobre les cinc àncores de la CTO36. Les entitats fora del sostre de peticions hi consten com a fora de la mostra."

// setup lets a test give a transport and fewer seeds; the command uses the defaults.
type setup struct {
	Transport http.RoundTripper
	Gap       time.Duration
	Seeds     int
	Now       func() time.Time
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr, setup{})
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer, su setup) int {
	fl := flag.NewFlagSet("xen-record", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	out := fl.String("out", "", "sample file to write (wd-sample-v1.json)")
	if err := fl.Parse(args); err != nil || fl.NArg() != 0 || *out == "" {
		fmt.Fprintln(stderr, "xen-record: usage: --out FILE")
		return 2
	}
	if _, err := os.Stat(*out); err == nil {
		return fail(stderr, "out_exists") // recorded once: never overwritten
	}
	if su.Seeds == 0 {
		su.Seeds = 30
	}
	if su.Now == nil {
		su.Now = time.Now
	}
	day := int(su.Now().UTC().Unix() / 86400)
	client := wikidata.New(wikidata.Options{Transport: su.Transport, Gap: su.Gap, Day: day, Now: su.Now})
	rec := record.New(client, 1)

	// 1. The English labels, with one request, before recording anything else.
	ids := make([]string, len(Anchors))
	for i, a := range Anchors {
		ids[i] = a.QID
	}
	obs, _, err := rec.Observe(ctx, ids, "")
	if err != nil || rec.Fails > 0 {
		return fail(stderr, "font_fallida (etiquetes)")
	}
	for i, a := range Anchors {
		if obs[i].Label["en"] != a.Label {
			return fail(stderr, "etiqueta_no_coincideix "+a.QID+": no es grava res (CTO36)")
		}
	}
	fmt.Fprintf(stdout, "etiquetes: %d de %d coincideixen\n", len(Anchors), len(Anchors))

	// 2. T per anchor through the recorder, each anchor with its share of the cap.
	first := rec.Used
	share := func(i int) {
		rec.Limit = first + (Cap-first)*(i+1)/len(Anchors)
		fmt.Fprintf(stdout, "àncora %d de %d (%s): sostre %d peticions\n", i+1, len(Anchors), Anchors[i].QID, rec.Limit)
	}
	res, err := graph.RealT(ctx, graph.Config{Anchors: ids, Seeds: su.Seeds, Cycles: 7, Budget: 60, Rules: explore.RulesHashV2(), Source: rec}, share)
	if err != nil || ctx.Err() != nil {
		if errors.Is(err, context.Canceled) || ctx.Err() != nil {
			return fail(stderr, "interromput: no es grava res")
		}
		return fail(stderr, "experiment_failed")
	}

	// 3. The sample.
	s := rec.Sample()
	s.Real, s.Source, s.Note, s.Day, s.Anchors = true, "www.wikidata.org", Note, day, ids
	raw, err := record.Encode(s)
	if err != nil {
		return fail(stderr, "encode")
	}
	if _, err := record.Parse(raw); err != nil {
		return fail(stderr, "sample_invalid")
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o700); err != nil {
		return fail(stderr, "out_unwritable")
	}
	f, err := os.OpenFile(*out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fail(stderr, "out_unwritable")
	}
	if _, err := f.Write(raw); err != nil || f.Close() != nil {
		return fail(stderr, "out_unwritable")
	}

	// 4. What it did, in figures.
	maxReq := 0
	for _, a := range res.Anchors {
		maxReq = max(maxReq, a.T.MaxRequests)
	}
	sum := struct {
		Requests, Failures, Read, Expanded, OutRead, OutExp, MaxCycle, ClientSent int
	}{s.Requests, s.Failures, len(s.Read), len(s.Expanded), len(s.OutRead), len(s.OutExp), maxReq, client.Requests}
	js, _ := json.Marshal(sum)
	fmt.Fprintf(stdout, "mostra: %s\n", js)
	fmt.Fprintf(stdout, "%s · T per àncora (gravació):", res.Label)
	for _, a := range res.Anchors {
		fmt.Fprintf(stdout, " %s %s %d/%d troballes %d/%d;", a.Anchor, state(a.T.Passed), a.T.Count, res.Seeds, a.T.WinsFindings, res.Seeds)
	}
	fmt.Fprintf(stdout, " alarma %v\n", res.Alarm)
	return 0
}

func state(ok bool) string {
	if ok {
		return "passed"
	}
	return "failed"
}

func fail(stderr io.Writer, code string) int {
	fmt.Fprintln(stderr, "xen-record: "+code)
	return 1
}
