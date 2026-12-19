// Command xen-lab-graph runs the graph Lab experiments (encàrrec 04: T and R5)
// on a fixture and writes results.json (canonical) and report.html (inert) to
// a local output folder, outside Git. It has no network code.
//
//	xen-lab-graph --out DIR [--fixture FILE] [--anchors FILE] [--seeds 30] [--cycles 7] [--budget 60] [--rules v1|v2|v2-control]
//	xen-lab-graph --twins --out DIR [--seeds 30] [--long 10000] [--budget 60]
//	xen-lab-graph --sample FILE --out DIR [--seeds 30] [--rules v2]
//
// With --twins it runs the twins test of the Xen's own experience (09 §5,
// encàrrec 03, 08) on twins-v3.json and twins-v3-erm.json, and writes twins.json
// and twins.html.
//
// With --sample it runs CTO36 (encàrrec 09): T per anchor on a sample recorded
// by xen-record (wd-sample-v1), served from the file without the network, and
// writes real.json.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/adapter/record"
	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/lab/graph"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("xen-lab-graph", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	out := fl.String("out", "", "output folder (outside Git)")
	fixturePath := fl.String("fixture", "explore/testdata/graph/synthetic-v4.json", "graph fixture (default: the v4 validation world, CTO25)")
	anchorsPath := fl.String("anchors", "explore/testdata/graph/anchors-synthetic-v4.json", "anchor file, fixed before seeing results")
	purpose := fl.String("purpose", "", "validacio or desenvolupament (default: validacio only for synthetic-v4.json)")
	seeds := fl.Int("seeds", 30, "seeds 1..N")
	cycles := fl.Int("cycles", 7, "virtual cycles per run")
	budget := fl.Int("budget", 60, "requests per cycle")
	rulesName := fl.String("rules", "v1", "rules of T and R5: v1, v2 or v2-control")
	twins := fl.Bool("twins", false, "run the twins test (09 §5)")
	normal := fl.String("twins-normal", "explore/testdata/graph/twins-v3.json", "twins world (default: the v3 validation world, CTO28)")
	barren := fl.String("twins-barren", "explore/testdata/graph/twins-v3-erm.json", "twins world with barren R")
	long := fl.Int("long", 10000, "E4: cycles in the barren world")
	sample := fl.String("sample", "", "CTO36: a sample recorded by xen-record")
	if err := fl.Parse(args); err != nil || fl.NArg() != 0 || *out == "" || *seeds < 1 || *seeds > 1000 || *cycles < 1 || *cycles > 1000 || *long < 1 || *long > 100000 ||
		!slices.Contains([]string{"", "validacio", "desenvolupament"}, *purpose) {
		fmt.Fprintln(stderr, "xen-lab-graph: usage: --out DIR [--fixture FILE] [--anchors FILE] [--seeds N] [--cycles N] [--budget N] [--rules v1|v2|v2-control] [--purpose validacio|desenvolupament] | --twins --out DIR [--seeds N] [--long N]")
		return 2
	}
	if *purpose == "" {
		*purpose = "desenvolupament"
		if filepath.Base(*fixturePath) == "synthetic-v4.json" { // v3 is development since encàrrec 07 (CTO25)
			*purpose = "validacio"
		}
	}
	use := map[string]string{"validacio": graph.PurposeValidation, "desenvolupament": graph.PurposeDevelopment}[*purpose]
	rulesHash, known := map[string]string{"v1": explore.RulesHash(), "v2": explore.RulesHashV2(), "v2-control": explore.RulesHashV2Control()}[*rulesName]
	if !known {
		fmt.Fprintln(stderr, "xen-lab-graph: usage: --rules v1|v2|v2-control")
		return 2
	}
	if *sample != "" {
		if !explicit(fl, "rules") {
			rulesHash = explore.RulesHashV2() // the rules of the recording
		}
		return runSample(ctx, stdout, stderr, *out, *sample, *seeds, *cycles, *budget, rulesHash)
	}
	if *twins {
		return runTwins(ctx, stdout, stderr, *out, *normal, *barren, *seeds, *long, *budget)
	}
	raw, err := read(*fixturePath, fixture.MaxBytes)
	if err != nil {
		return fail(stderr, "fixture_unreadable")
	}
	d, err := fixture.Load(raw, explore.RulesV1().Langs)
	if err != nil {
		return fail(stderr, "fixture_invalid")
	}
	araw, err := read(*anchorsPath, 64<<10)
	if err != nil {
		return fail(stderr, "anchors_unreadable")
	}
	anchors, err := graph.ParseAnchors(araw)
	if err != nil {
		return fail(stderr, "anchors_invalid")
	}
	sum := sha256.Sum256(raw)
	res, err := graph.Experiments(ctx, graph.Config{Data: d, FixtureHash: hex.EncodeToString(sum[:]), Anchors: anchors, Seeds: *seeds, Cycles: *cycles, Budget: *budget, Purpose: use, Rules: rulesHash})
	if err != nil {
		return fail(stderr, "experiment_failed")
	}
	js, err := json.Marshal(res)
	if err != nil {
		return fail(stderr, "encode")
	}
	labels := map[string]string{}
	for _, q := range anchors {
		if o, ok := d.Peek(q); ok {
			for _, l := range explore.RulesV1().Langs {
				if s := o.Label[l]; s != "" {
					labels[q] = s
					break
				}
			}
		}
	}
	var html bytes.Buffer
	if err := graph.Report(&html, res, labels); err != nil {
		return fail(stderr, "report")
	}
	if err := os.MkdirAll(*out, 0o700); err != nil {
		return fail(stderr, "out_unwritable")
	}
	if os.WriteFile(filepath.Join(*out, "results.json"), js, 0o600) != nil || os.WriteFile(filepath.Join(*out, "report.html"), html.Bytes(), 0o600) != nil {
		return fail(stderr, "out_unwritable")
	}
	fmt.Fprintf(stdout, "%s · %s · T %s (%d de %d llavors, cal %d) · R5 %s (%d de %d parells, cal %d) · %d trajectòries verificades\n",
		res.Label, res.Purpose, state(res.T.Passed), res.T.Count, res.Seeds, res.T.Need, state(res.R5.Passed), res.R5.Count, res.Seeds, res.R5.Need, res.Verified)
	return 0
}

// runTwins runs the twins test and writes twins.json and twins.html.
func runTwins(ctx context.Context, stdout, stderr io.Writer, out, normal, barren string, seeds, long, budget int) int {
	var data [2]*fixture.Data
	var hash [2]string
	for i, name := range []string{normal, barren} {
		raw, err := read(name, fixture.MaxBytes)
		if err != nil {
			return fail(stderr, "fixture_unreadable")
		}
		if data[i], err = fixture.Load(raw, explore.RulesV1().Langs); err != nil {
			return fail(stderr, "fixture_invalid")
		}
		sum := sha256.Sum256(raw)
		hash[i] = hex.EncodeToString(sum[:])
	}
	res, err := graph.Twins(ctx, graph.TwinsConfig{Normal: data[0], Barren: data[1], NormalHash: hash[0], BarrenHash: hash[1],
		AnchorR: "Q930001", AnchorS: "Q940001", Seeds: seeds, Phase: 20, Budget: budget, LongCycles: long, Return: 120})
	if err != nil {
		return fail(stderr, "experiment_failed")
	}
	js, err := json.Marshal(res)
	if err != nil {
		return fail(stderr, "encode")
	}
	var html bytes.Buffer
	if err := graph.TwinsReport(&html, res); err != nil {
		return fail(stderr, "report")
	}
	if err := os.MkdirAll(out, 0o700); err != nil {
		return fail(stderr, "out_unwritable")
	}
	if os.WriteFile(filepath.Join(out, "twins.json"), js, 0o600) != nil || os.WriteFile(filepath.Join(out, "twins.html"), html.Bytes(), 0o600) != nil {
		return fail(stderr, "out_unwritable")
	}
	fmt.Fprintf(stdout, "%s · %d trajectòries verificades\n", res.Summary(), res.Verified)
	return 0
}

// runSample runs CTO36 on a recorded sample and writes real.json.
func runSample(ctx context.Context, stdout, stderr io.Writer, out, name string, seeds, cycles, budget int, rules string) int {
	raw, err := read(name, record.MaxBytes)
	if err != nil {
		return fail(stderr, "sample_unreadable")
	}
	s, err := record.Parse(raw)
	if err != nil {
		return fail(stderr, "sample_invalid")
	}
	sum := sha256.Sum256(raw)
	served := record.Serve(s)
	res, err := graph.RealT(ctx, graph.Config{FixtureHash: hex.EncodeToString(sum[:]), Anchors: s.Anchors, Seeds: seeds, Cycles: cycles, Budget: budget, Rules: rules, Source: served}, nil)
	if err != nil {
		return fail(stderr, "experiment_failed")
	}
	js, err := json.Marshal(struct {
		graph.RealResult
		LeftOut int // answers given as left out of the sample
	}{res, served.Out})
	if err != nil {
		return fail(stderr, "encode")
	}
	if err := os.MkdirAll(out, 0o700); err != nil {
		return fail(stderr, "out_unwritable")
	}
	if os.WriteFile(filepath.Join(out, "real.json"), js, 0o600) != nil {
		return fail(stderr, "out_unwritable")
	}
	fmt.Fprintf(stdout, "%s · CTO36:", res.Label)
	for _, a := range res.Anchors {
		fmt.Fprintf(stdout, " %s T %s (%d de %d, cal %d) troballes %d de %d;", a.Anchor, state(a.T.Passed), a.T.Count, res.Seeds, a.T.Need, a.T.WinsFindings, res.Seeds)
	}
	fmt.Fprintf(stdout, " supera l'atzar en troballes a %d de %d àncores (cal %d) · alarma %s · %d trajectòries verificades\n",
		res.BeatFinds, len(res.Anchors), graph.AlarmMin, map[bool]string{true: "SÍ", false: "no"}[res.Alarm], res.Verified)
	return 0
}

func explicit(fl *flag.FlagSet, name string) bool {
	set := false
	fl.Visit(func(f *flag.Flag) { set = set || f.Name == name })
	return set
}

func state(ok bool) string {
	if ok {
		return "passed"
	}
	return "failed"
}

func read(name string, limit int64) ([]byte, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(b)) > limit {
		return nil, fmt.Errorf("too large or unreadable")
	}
	return b, nil
}

func fail(stderr io.Writer, code string) int {
	fmt.Fprintln(stderr, "xen-lab-graph: "+code)
	return 1
}
