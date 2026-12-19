// Command xen-lab-graph runs the graph Lab experiments (encàrrec 04: T and R5)
// on a fixture and writes results.json (canonical) and report.html (inert) to
// a local output folder, outside Git. It has no network code.
//
//	xen-lab-graph --out DIR [--fixture FILE] [--anchors FILE] [--seeds 30] [--cycles 7] [--budget 60]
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
	fixturePath := fl.String("fixture", "explore/testdata/graph/synthetic-v3.json", "graph fixture (default: the v3 validation world, CTO23)")
	anchorsPath := fl.String("anchors", "explore/testdata/graph/anchors-synthetic-v3.json", "anchor file, fixed before seeing results")
	purpose := fl.String("purpose", "", "validacio or desenvolupament (default: validacio only for synthetic-v3.json)")
	seeds := fl.Int("seeds", 30, "seeds 1..N")
	cycles := fl.Int("cycles", 7, "virtual cycles per run")
	budget := fl.Int("budget", 60, "requests per cycle")
	if err := fl.Parse(args); err != nil || fl.NArg() != 0 || *out == "" || *seeds < 1 || *seeds > 1000 || *cycles < 1 || *cycles > 1000 ||
		!slices.Contains([]string{"", "validacio", "desenvolupament"}, *purpose) {
		fmt.Fprintln(stderr, "xen-lab-graph: usage: --out DIR [--fixture FILE] [--anchors FILE] [--seeds N] [--cycles N] [--budget N] [--purpose validacio|desenvolupament]")
		return 2
	}
	if *purpose == "" {
		*purpose = "desenvolupament"
		if filepath.Base(*fixturePath) == "synthetic-v3.json" { // v2 is development since encàrrec 06 (CTO23)
			*purpose = "validacio"
		}
	}
	use := map[string]string{"validacio": graph.PurposeValidation, "desenvolupament": graph.PurposeDevelopment}[*purpose]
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
	res, err := graph.Experiments(ctx, graph.Config{Data: d, FixtureHash: hex.EncodeToString(sum[:]), Anchors: anchors, Seeds: *seeds, Cycles: *cycles, Budget: *budget, Purpose: use})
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
		res.Label, res.Purpose, state(res.T.Passed), res.T.WinsAll, res.Seeds, res.T.Need, state(res.R5.Passed), res.R5.Count, res.Seeds, res.R5.Need, res.Verified)
	return 0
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
