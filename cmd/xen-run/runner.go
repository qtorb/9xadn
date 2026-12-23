package main

// The runner of B5 (encàrrec 10): xen-run tick, run once a day by the systemd
// timer, and its daily report.

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/qtorb/9xadn/adapter/clock/system"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/adapter/wikidata"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/font"
)

// env is what tick and feedback take from the world: the time and the graph.
// Tests give a fake Wikidata; the command uses the real one.
type env struct {
	now   func() time.Time
	graph func(day int) explore.Graph
	stdin io.Reader // the passphrase of exporta and importa
	// github is the source of a Xen over projects (E14a).
	github func(repos []string) (font.Font, error)
	// anonymous reports that tick has no token and reads public repos only.
	anonymous func() bool
	// githubBeta is the source of a place of the beta (B4 of doc 33): the
	// token of the beta, and no Dependabot route.
	githubBeta func(repos []string) (font.Font, error)
}

func live() env {
	return env{
		now:        time.Now,
		graph:      func(day int) explore.Graph { return wikidata.New(wikidata.Options{Day: day}) },
		stdin:      os.Stdin,
		github:     liveGitHub,
		githubBeta: liveGitHubBeta,
		anonymous:  func() bool { return os.Getenv("CREDENTIALS_DIRECTORY") == "" },
	}
}

func (e env) clock() system.Clock { return system.Clock{Now: e.now} }

// tick runs today's cycle (UTC day of the system clock) against Wikidata, with
// the budget of CTO9, at most once a day (BUILDER24), and writes the report.
func tick(ctx context.Context, stdout, stderr io.Writer, j *files.Journal, dataDir, xenID string, e env) int {
	clock := e.clock()
	day := clock.Today()
	res, err := app.ExecutarCicle(ctx, j, e.graph(day), clock, xenID, defaultBudget)
	if err != nil {
		return fail(stderr, err)
	}
	if res.Skipped {
		fmt.Fprintf(stdout, "xen-run tick: el cicle d'avui (%s) ja està fet: no s'ha escrit res\n", system.Date(day))
		return 0
	}
	t, _, _, err := j.Load(xenID)
	if err != nil {
		return fail(stderr, err)
	}
	broken, wasBroken := j.Broken(xenID)
	rep := report(t, res, day, broken, wasBroken)
	if err := writeReport(dataDir, xenID, day, rep); err != nil {
		fmt.Fprint(stdout, rep)
		return code(stderr, "report_unwritable", "")
	}
	fmt.Fprint(stdout, rep)
	return 0
}

// report is the daily report (encàrrec 10 §3.4): only QIDs, codes and figures,
// never the anchor text or a label.
func report(t explore.Trajectory, res app.Result, day int, broken files.Owner, wasBroken bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Xen %s · informe del %s (dia %d) · dades reals de Wikidata\n", t.XenID, system.Date(day), day)
	if wasBroken {
		fmt.Fprintf(&b, "bloqueig orfe trencat: el procés %d d'aquesta màquina ja no existia (BUILDER30)\n", broken.PID)
	}
	var closing explore.Event
	var finds, adjusts []explore.Event
	for _, ev := range res.Events {
		switch ev.Kind {
		case explore.KindFinding:
			finds = append(finds, ev)
			closing = ev
		case explore.KindNothing, explore.KindFailure:
			closing = ev
		case explore.KindAdjust:
			adjusts = append(adjusts, ev)
		}
	}
	fmt.Fprintf(&b, "cicle %d · peticions %d de %d\n", res.Cycle, res.Requests, defaultBudget)
	switch closing.Kind {
	case explore.KindFinding:
		fmt.Fprintf(&b, "tancament: troballa\n")
	case explore.KindFailure:
		fmt.Fprintf(&b, "tancament: font_fallida (%s)\n", closing.To)
	case explore.KindNothing:
		fmt.Fprintf(&b, "tancament: sense troballa (%s)\n", closing.Reason)
	default:
		fmt.Fprintf(&b, "tancament: %s\n", closing.Kind)
	}
	for _, f := range finds {
		fmt.Fprintf(&b, "troballa #%d: %s https://www.wikidata.org/wiki/%s\n", f.Seq, f.To, f.To)
	}
	if len(adjusts) == 0 {
		fmt.Fprintln(&b, "ajust d'experiència: cap")
	}
	for _, a := range adjusts {
		fmt.Fprintf(&b, "ajust d'experiència: %s → %d\n", a.Axis, a.Value)
	}
	with, lost := days(t, day)
	fmt.Fprintf(&b, "dies amb cicle: %d · dies perduts: %d", len(with), len(lost))
	if len(lost) > 0 {
		dates := make([]string, 0, len(lost))
		for _, d := range lost[max(0, len(lost)-10):] {
			dates = append(dates, system.Date(d))
		}
		fmt.Fprintf(&b, " (%s)", strings.Join(dates, ", "))
	}
	fmt.Fprintln(&b)
	return b.String()
}

// days returns the days with a cycle and the days lost (CTO38): every day from
// the first cycle to today without one.
func days(t explore.Trajectory, today int) (with, lost []int) {
	seen := map[int]bool{}
	for _, e := range t.Events {
		if e.Cycle > 0 && !seen[e.Day] {
			seen[e.Day] = true
			with = append(with, e.Day)
		}
	}
	slices.Sort(with)
	if len(with) == 0 {
		return nil, nil
	}
	for d := with[0]; d <= today; d++ {
		if !seen[d] {
			lost = append(lost, d)
		}
	}
	return with, lost
}

// writeReport writes <data>/<XenID>/reports/<YYYY-MM-DD>.txt through an
// os.Root on the data folder, so nothing is written outside it.
func writeReport(dataDir, xenID string, day int, rep string) error {
	root, err := os.OpenRoot(dataDir)
	if err != nil {
		return err
	}
	defer root.Close()
	dir := path.Join(xenID, "reports")
	if err := root.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if fi, err := root.Lstat(dir); err != nil || !fi.IsDir() {
		return fmt.Errorf("reports is not a folder")
	}
	return root.WriteFile(path.Join(dir, system.Date(day)+".txt"), []byte(rep), 0o600)
}
