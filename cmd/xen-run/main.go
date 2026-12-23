// Command xen-run is the sprint CLI (06 §5): it composes a Graph, the journal
// on local files (CTO4) and a clock, and calls the use cases of package app.
// The commands with --day use a fixed clock and the synthetic fixture. tick,
// feedback (B5, encàrrec 10) and crea (CTO39, CTO64) use the system clock (UTC day),
// and tick reads Wikidata through adapter/wikidata, the only network code it
// reaches. crea draws the DNA with crypto/rand: it has no option to give it.
// neix is a hidden alias of crea until F1 (E12).
//
//	xen-run tick     --xen ID
//	xen-run feedback --xen ID --troballa SEQ --resposta segueix|guarda|per_aqui_no|ja_ho_sabia
//
//	xen-run crea    --name NOM --rules v1|v2|v2-control
//	xen-run new     --life FILE --day N [--rules v1|v2|v2-control]
//	xen-run anchor  --xen ID --qid Q --text TEXT
//	xen-run cycle   --xen ID --day N [--budget B] [--fixture FILE]
//	xen-run pause   --xen ID --day N
//	xen-run resume  --xen ID --day N
//	xen-run verify  --xen ID
//	xen-run exporta --xen ID --out FILE   (passphrase on stdin; E17)
//	xen-run importa --in FILE             (passphrase on stdin; E17)
//	xen-run show    --xen ID [--experiencia]
//	xen-run experiencia restaura --xen ID --day N --cicle N
//	xen-run experiencia activa   --xen ID --day N
//
// The commands of a Xen over projects (E14a, E14b) are in projectes.go.
//
// Every command takes --data DIR (default: a folder in the user's config
// directory, outside the repository). Errors go to stderr as a short code and,
// at most, a QID: never the anchor text, labels or file contents.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/explore"
)

// defaultBudget is CTO9's proposed ceiling of requests per cycle (not yet decided).
const defaultBudget = 60

const defaultFixture = "explore/testdata/graph/synthetic-v1.json"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func defaultData() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "9xadn", "xens")
}

// run executes one command and returns the exit code: 0 done, 1 refused or
// failed, 2 usage.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	return runWith(ctx, args, stdout, stderr, live())
}

func runWith(ctx context.Context, args []string, stdout, stderr io.Writer, env env) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "xen-run: usage: crea | new | anchor | cycle | tick | feedback | resposta | fet | fonts | sorteig | pause | resume | verify | show | identitat | exporta | importa | experiencia restaura | experiencia activa")
		return 2
	}
	cmd := args[0]
	if cmd == "neix" {
		cmd = "crea" // hidden alias until F1 (E12, CTO64)
	}
	if cmd == "exporta" || cmd == "importa" {
		return portable(cmd, args[1:], stdout, stderr, env)
	}
	if cmd == "identitat" {
		return identitat(args[1:], stdout, stderr, env)
	}
	if isProjectes(cmd, args[1:]) {
		return projectesCmd(ctx, cmd, args[1:], stdout, stderr, env)
	}
	if cmd == "experiencia" {
		if len(args) < 2 || (args[1] != "restaura" && args[1] != "activa") {
			fmt.Fprintln(stderr, "xen-run: usage (experiencia restaura | experiencia activa)")
			return 2
		}
		cmd, args = args[1], args[1:]
	}
	fl := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	dataDir := fl.String("data", defaultData(), "data folder")
	xenID := fl.String("xen", "", "XenID")
	day := fl.Int("day", 0, "UTC day")
	life := fl.String("life", "", "Life v1 file")
	qid := fl.String("qid", "", "QID of the anchor")
	text := fl.String("text", "", "literal curiosity")
	budget := fl.Int("budget", defaultBudget, "request budget of the cycle")
	fixturePath := fl.String("fixture", defaultFixture, "synthetic graph")
	rulesName := fl.String("rules", "v1", "rules of a new Xen: v1, v2 or v2-control")
	cycleN := fl.Int("cicle", -1, "closed cycle whose tendencies to restore (0: to zero)")
	experience := fl.Bool("experiencia", false, "show the experience")
	finding := fl.Int("troballa", 0, "seq of the troballa to answer")
	answer := fl.String("resposta", "", "segueix, guarda, per_aqui_no or ja_ho_sabia")
	name := fl.String("name", "", "name of a Xen made with crea")
	if err := fl.Parse(args[1:]); err != nil || fl.NArg() != 0 || *dataDir == "" {
		fmt.Fprintln(stderr, "xen-run: usage")
		return 2
	}
	if cmd == "crea" && !creaFlags(fl) {
		fmt.Fprintln(stderr, "xen-run: usage (crea --data DIR --name NOM --rules v1|v2|v2-control, and nothing else)")
		return 2
	}
	switch cmd {
	case "new", "cycle", "restaura", "activa":
		if *day < 1 {
			fmt.Fprintln(stderr, "xen-run: usage (--day N, N ≥ 1)")
			return 2
		}
	case "pause", "resume":
		// Without --day, a Xen over projects takes the day of the clock (M1);
		// a v1 Xen still needs it, checked below.
		if *day < 0 {
			fmt.Fprintln(stderr, "xen-run: usage (--day N, N ≥ 1)")
			return 2
		}
	}
	rulesHash, ok := map[string]string{"v1": explore.RulesHash(), "v2": explore.RulesHashV2(), "v2-control": explore.RulesHashV2Control()}[*rulesName]
	if !ok || (cmd == "restaura" && *cycleN < 0) {
		fmt.Fprintln(stderr, "xen-run: usage")
		return 2
	}
	j, err := files.Open(*dataDir)
	if err != nil {
		return fail(stderr, err)
	}
	defer j.Close()
	clock := fixed.Clock(*day)

	if v, err := j.VersionOf(*xenID); *xenID != "" && err == nil && v == 2 {
		switch cmd {
		case "tick":
			fmt.Fprintln(stderr, projectesUsage)
			return 2
		case "verify":
			return verifyV2(stdout, stderr, j, *xenID, drawFiles{}, env.clock().Today())
		case "show":
			return showV2(stdout, stderr, j, *xenID, drawFiles{}, env.clock().Today())
		case "pause", "resume":
			if *day == 0 {
				return markV2(stdout, stderr, j, env.clock(), *xenID, cmd)
			}
			return markV2(stdout, stderr, j, clock, *xenID, cmd)
		}
		return code(stderr, "journal_v2", "this Xen reads projects: cycle, tick, resposta, fet, fonts, sorteig, pause, resume, verify, show, exporta")
	}

	if (cmd == "pause" || cmd == "resume") && *day < 1 {
		fmt.Fprintln(stderr, "xen-run: usage (--day N, N ≥ 1)")
		return 2
	}
	switch cmd {
	case "crea":
		l, err := app.Neixer(j, env.clock(), rand.Reader, *name, rulesHash)
		if err != nil {
			return fail(stderr, err)
		}
		dna := make([]string, len(l.DNA))
		for i, v := range l.DNA {
			dna[i] = strconv.Itoa(v)
		}
		fmt.Fprintln(stdout, l.ID)
		fmt.Fprintf(stdout, "ADN a l'atzar: %s · dia %d\n", strings.Join(dna, " "), l.Born)
	case "new":
		raw, err := readSmall(*life, 1<<20)
		if err != nil {
			return fail(stderr, app.ErrInvalidLife)
		}
		id, err := app.CrearXenAmb(j, clock, raw, rulesHash)
		if err != nil {
			return fail(stderr, err)
		}
		fmt.Fprintln(stdout, id)
	case "anchor":
		err = app.Ancorar(j, *xenID, *qid, *text)
	case "cycle":
		raw, rerr := readSmall(*fixturePath, 64<<20)
		var d *fixture.Data
		if rerr == nil {
			d, rerr = fixture.Load(raw, explore.RulesV1().Langs)
		}
		if rerr != nil {
			return code(stderr, "fixture_unreadable", "")
		}
		res, err := app.ExecutarCicle(ctx, j, &fixture.Graph{D: d}, clock, *xenID, *budget)
		if err != nil {
			return fail(stderr, err)
		}
		if res.Skipped {
			fmt.Fprintf(stdout, "cicle %d ja fet el dia %d: no s'ha escrit res\n", res.Cycle, *day)
			return 0
		}
		last, adjusts := res.Events[len(res.Events)-1], 0
		for i := len(res.Events) - 1; i > 0 && last.Kind == explore.KindAdjust; i-- {
			last, adjusts = res.Events[i-1], adjusts+1 // ajust follow the event that closes the cycle
		}
		fmt.Fprintf(stdout, "cicle %d (sintètic): %d esdeveniments, %d peticions, final %s %s", res.Cycle, len(res.Events), res.Requests, last.Kind, last.Reason)
		if adjusts > 0 {
			fmt.Fprintf(stdout, " · %d ajust d'experiència", adjusts)
		}
		fmt.Fprintln(stdout)
	case "tick":
		return tick(ctx, stdout, stderr, j, *dataDir, *xenID, env)
	case "feedback":
		if *finding < 1 {
			fmt.Fprintln(stderr, "xen-run: usage (--troballa SEQ --resposta segueix|guarda|per_aqui_no|ja_ho_sabia)")
			return 2
		}
		err = app.Respondre(j, env.clock(), *xenID, *finding, *answer)
		if err == nil {
			fmt.Fprintf(stdout, "resposta %s a la troballa #%d desada\n", *answer, *finding)
		}
	case "restaura":
		err = app.RestaurarExperiencia(j, clock, *xenID, *cycleN)
	case "activa":
		err = app.ActivarExperiencia(j, clock, *xenID)
	case "pause":
		err = app.Pausar(j, clock, *xenID)
	case "resume":
		err = app.Reprendre(j, clock, *xenID)
	case "verify":
		rep, err := app.Verificar(j, *xenID)
		if err != nil {
			return fail(stderr, err)
		}
		fmt.Fprintf(stdout, "verificat sense cap font: %d cicles, %d esdeveniments, %d observacions\n", rep.Cycles, rep.Events, rep.Observations)
	case "show":
		t, store, _, err := j.Load(*xenID)
		if err != nil {
			return fail(stderr, err)
		}
		if *experience {
			return showExperience(stdout, stderr, t, store)
		}
		show(stdout, t, store)
	default:
		fmt.Fprintln(stderr, "xen-run: usage")
		return 2
	}
	if err != nil {
		return fail(stderr, err)
	}
	return 0
}

// creaFlags reports whether a crea command gives --name and --rules and no
// other option but --data: the DNA, the seed and the day are never given (CTO39).
func creaFlags(fl *flag.FlagSet) bool {
	seen := map[string]bool{}
	ok := true
	fl.Visit(func(f *flag.Flag) {
		seen[f.Name] = true
		ok = ok && (f.Name == "data" || f.Name == "name" || f.Name == "rules")
	})
	return ok && seen["name"] && seen["rules"]
}

func readSmall(name string, limit int64) ([]byte, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(b)) > limit {
		return nil, errors.New("unreadable")
	}
	return b, nil
}

// fail maps an error to a code. Messages of unknown errors are not printed:
// they could carry data from the journal.
func fail(stderr io.Writer, err error) int {
	var mm *app.MismatchError
	switch {
	case errors.As(err, &mm):
		return code(stderr, "verify_mismatch", "seq "+strconv.Itoa(mm.Seq))
	case errors.Is(err, app.ErrInterrupted):
		return code(stderr, "interrupted", "")
	case errors.Is(err, app.ErrPaused):
		return code(stderr, "paused", "")
	case errors.Is(err, app.ErrNotPaused):
		return code(stderr, "not_paused", "")
	case errors.Is(err, app.ErrNoAnchor):
		return code(stderr, "no_anchor", "")
	case errors.Is(err, app.ErrAnchorWaiting):
		return code(stderr, "anchor_waiting", "")
	case errors.Is(err, app.ErrInvalidLife):
		return code(stderr, "invalid_life", "")
	case errors.Is(err, app.ErrNoExperience):
		return code(stderr, "no_experience", "")
	case errors.Is(err, app.ErrNoCycle):
		return code(stderr, "no_cycle", "")
	case errors.Is(err, app.ErrNotActivable):
		return code(stderr, "not_activable", "")
	case errors.Is(err, app.ErrNoFinding):
		return code(stderr, "no_finding", "")
	case errors.Is(err, files.ErrNotEmpty):
		return code(stderr, "exists", "the data folder already has a Xen, or a crea cut halfway left .crea: a folder holds one Xen, made once")
	case errors.Is(err, app.ErrBadName):
		return code(stderr, "bad_name", "")
	case errors.Is(err, app.ErrBadAnswer):
		return code(stderr, "bad_answer", "segueix | guarda | per_aqui_no | ja_ho_sabia")
	case errors.Is(err, explore.ErrNoXen):
		return code(stderr, "no_xen", "")
	case errors.Is(err, explore.ErrExists):
		return code(stderr, "exists", "")
	case errors.Is(err, explore.ErrStale):
		return code(stderr, "stale", "")
	case errors.Is(err, explore.ErrBusy):
		return code(stderr, "busy", "lock held by a live process or another machine; remove it only if no xen-run is running")
	case errors.Is(err, files.ErrUnsafe):
		return code(stderr, "unsafe_entry", "")
	case errors.Is(err, files.ErrDamaged):
		return code(stderr, "damaged", "")
	case errors.Is(err, files.ErrV2):
		return code(stderr, "journal_v2", "")
	}
	return code(stderr, "refused", "")
}

func code(stderr io.Writer, c, detail string) int {
	if detail != "" {
		c += " (" + detail + ")"
	}
	fmt.Fprintln(stderr, "xen-run: "+c)
	return 1
}

// show prints the journal for the person who owns it: each step with its
// property and breakdown, and the path of each troballa.
func show(w io.Writer, t explore.Trajectory, store explore.Store) {
	known := map[string]explore.Observation{}
	for _, o := range store {
		known[o.QID] = o
	}
	name := func(q string) string {
		for _, l := range t.Engine.Langs {
			if s := known[q].Label[l]; s != "" {
				return q + " «" + s + "»"
			}
		}
		return q
	}
	fmt.Fprintf(w, "Xen %s · motor %s · regles %s · llavor %d\n", t.XenID, t.Engine.Version, t.Engine.RulesHash[:12], t.Seed)
	for _, a := range t.Anchors {
		fmt.Fprintf(w, "àncora des de #%d: %s · %q (%s)\n", a.Seq, name(a.QID), a.Text, a.By)
	}
	steps := map[int]explore.Event{}
	chains := explore.Chains(t)
	for _, e := range t.Events {
		head := fmt.Sprintf("#%d dia %d", e.Seq, e.Day)
		if e.Cycle > 0 {
			head += fmt.Sprintf(" cicle %d", e.Cycle)
		}
		if e.Budget > 0 {
			fmt.Fprintf(w, "%s · pressupost %d peticions\n", head, e.Budget)
		}
		switch e.Kind {
		case explore.KindStep:
			steps[e.Seq] = e
			dir := "sortint"
			if e.Dir < 0 {
				dir = "entrant"
			}
			fmt.Fprintf(w, "%s pas %s → %s via %s (%s) · %s · %d candidats, %d empats\n", head, name(e.From), name(e.To), e.Via, dir, breakdown(e.Score), e.Cands, e.Ties)
			retouched(w, t, chains[e.Seq])
		case explore.KindFinding:
			fmt.Fprintf(w, "%s TROBALLA %s · %s\n", head, name(e.To), breakdown(e.Score))
			retouched(w, t, chains[e.Seq])
			path := []string{name(e.From)}
			for _, s := range e.Path {
				p := steps[s]
				path = append(path, "("+p.Via+") "+name(p.To))
			}
			fmt.Fprintf(w, "    camí: %s\n", strings.Join(path, " → "))
		case explore.KindBack:
			fmt.Fprintf(w, "%s torna de %s a %s\n", head, name(e.From), name(e.To))
		case explore.KindNothing:
			line := fmt.Sprintf("%s sense troballa (%s)", head, e.Reason)
			if e.To != "" {
				line += fmt.Sprintf(" · millor no triat %s · %s", name(e.To), breakdown(e.Score))
			}
			fmt.Fprintln(w, line)
		case explore.KindFailure:
			fmt.Fprintf(w, "%s font fallida a %s: %s\n", head, e.To, e.Err)
		case explore.KindFeedback:
			fmt.Fprintf(w, "%s resposta %q a la troballa #%d\n", head, e.Answer, e.Ref)
		case explore.KindAdjust:
			fmt.Fprintf(w, "%s %s\n", head, adjustLine(e))
		case explore.KindRestore:
			fmt.Fprintf(w, "%s %s\n", head, restoreLine(e))
		case explore.KindActivate:
			fmt.Fprintf(w, "%s %s\n", head, activateLine)
		default:
			fmt.Fprintf(w, "%s %s\n", head, e.Kind)
		}
	}
}

func breakdown(s *explore.Score) string {
	if s == nil {
		return ""
	}
	return fmt.Sprintf("rel %d·%d nov %d·%d str %d·%d pref %d·%d cont %d·%d − rep %d·%d − hub %d·%d = %d",
		s.Rel, s.WRel, s.Nov, s.WNov, s.Str, s.WStr, s.Pref, s.WPref, s.Cont, s.WCont, s.Rep, s.WRep, s.Hub, s.WHub, s.Total)
}
