package main

// The Xen over projects (E14a, E14b; doc 26).
//
//	xen-run crea     --graph projectes --font github:OWNER/REPO [--font …]
//	xen-run cycle    --xen ID --day N --gravacio FILE (--mode agenda|llista | --sorteig FILE)
//	xen-run tick     --xen ID --permet github:OWNER/REPO [--permet …] (--mode agenda|llista | --sorteig FILE)
//	xen-run resposta --xen ID --proposta SEQ --resposta si|no_ara|soroll
//	xen-run fet      --xen ID --proposta SEQ
//	xen-run sorteig  --xen ID --inici AAAA-MM-DD --out FILE
//	xen-run verify   --xen ID [--sorteig FILE]
//	xen-run show     --xen ID
//
// cycle reads a recording (no network); tick reads api.github.com (GET only,
// CTO51), and only if every source of the Xen is in its --permet list. Nothing
// printed carries a title, a body or a path, and nothing says the mode of a
// cycle: the validation is blind (CTO62).

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/github"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
)

// tokenCredential is the name of the systemd credential with the read-only
// token of GitHub (CTO51). Without it, tick reads public repositories only.
const tokenCredential = "github-token"

// many is a repeated option.
type many []string

func (f *many) String() string     { return strings.Join(*f, ",") }
func (f *many) Set(v string) error { *f = append(*f, v); return nil }

// isProjectes reports whether a command line is one of the Xen over projects
// that v1 does not know.
func isProjectes(cmd string, args []string) bool {
	switch cmd {
	case "resposta", "fet", "sorteig":
		return true
	}
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			continue
		}
		name, _, _ := strings.Cut(strings.TrimLeft(a, "-"), "=")
		switch {
		case cmd == "crea" && name == "graph",
			cmd == "cycle" && (name == "gravacio" || name == "mode" || name == "sorteig"),
			cmd == "tick" && (name == "permet" || name == "mode" || name == "sorteig"),
			cmd == "verify" && name == "sorteig":
			return true
		}
	}
	return false
}

const projectesUsage = "xen-run: usage (crea --graph projectes --font github:OWNER/REPO … | " +
	"cycle --xen ID --day N --gravacio FILE --mode M|--sorteig FILE | tick --xen ID --permet github:OWNER/REPO … --mode M|--sorteig FILE | " +
	"resposta --xen ID --proposta SEQ --resposta si|no_ara|soroll | fet --xen ID --proposta SEQ | sorteig --xen ID --inici AAAA-MM-DD --out FILE | verify --xen ID --sorteig FILE)"

func projectesCmd(ctx context.Context, cmd string, args []string, stdout, stderr io.Writer, e env) int {
	fl := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	dataDir := fl.String("data", defaultData(), "data folder")
	var src, allow many
	var graph, xenID, rec, mode, draw, answer, start, out string
	var day, ref int
	switch cmd {
	case "crea":
		fl.StringVar(&graph, "graph", "", "projectes")
		fl.Var(&src, "font", "github:OWNER/REPO, repeated")
	case "cycle", "tick", "verify", "resposta", "fet", "sorteig":
		fl.StringVar(&xenID, "xen", "", "XenID")
	}
	switch cmd {
	case "cycle":
		fl.IntVar(&day, "day", 0, "UTC day")
		fl.StringVar(&rec, "gravacio", "", "recording of the source")
	case "tick":
		fl.Var(&allow, "permet", "github:OWNER/REPO the service may read, repeated")
	case "resposta":
		fl.StringVar(&answer, "resposta", "", "si, no_ara or soroll")
		fallthrough
	case "fet":
		fl.IntVar(&ref, "proposta", 0, "seq of the proposal")
	case "sorteig":
		fl.StringVar(&start, "inici", "", "day 1 of the validation, AAAA-MM-DD")
		fl.StringVar(&out, "out", "", "file to write")
	}
	if cmd == "cycle" || cmd == "tick" || cmd == "verify" {
		fl.StringVar(&draw, "sorteig", "", "validacio/sorteig.json")
	}
	if cmd == "cycle" || cmd == "tick" {
		fl.StringVar(&mode, "mode", "", "agenda or llista")
	}
	bad := fl.Parse(args) != nil || fl.NArg() != 0 || *dataDir == ""
	switch cmd {
	case "crea":
		bad = bad || graph != projectes.GraphProjectes || len(src) == 0
	case "cycle":
		bad = bad || day < 1 || rec == "" || (mode == "" && draw == "")
	case "tick":
		bad = bad || len(allow) == 0 || (mode == "" && draw == "")
	case "resposta", "fet":
		bad = bad || ref < 1
	case "sorteig":
		bad = bad || projectes.Day(start+"T00:00:00Z") < 1 || out == ""
	}
	if bad {
		fmt.Fprintln(stderr, projectesUsage)
		return 2
	}
	j, err := files.Open(*dataDir)
	if err != nil {
		return fail(stderr, err)
	}
	defer j.Close()
	switch cmd {
	case "crea":
		t, err := app.CrearProjectes(j, rand.Reader, src)
		if err != nil {
			return failV2(stderr, err)
		}
		dna := make([]string, len(t.DNA))
		for i, v := range t.DNA {
			dna[i] = fmt.Sprint(v)
		}
		fmt.Fprintln(stdout, t.XenID)
		fmt.Fprintf(stdout, "ADN a l'atzar: %s · %d fonts: %s\n", strings.Join(dna, " "), len(t.Sources), strings.Join(t.Sources, " "))
		return 0
	case "cycle":
		raw, err := readSmall(rec, font.MaxRecording)
		if err != nil {
			return code(stderr, "recording_unreadable", "")
		}
		r, _, err := font.Load(raw)
		if err != nil {
			return code(stderr, "recording_unreadable", "")
		}
		return runCycle(ctx, stdout, stderr, j, r, fixed.Clock(day), xenID, mode, draw)
	case "tick":
		return tickV2(ctx, stdout, stderr, j, xenID, allow, mode, draw, e)
	case "resposta":
		if err := app.RespondreV2(j, e.clock(), xenID, ref, answer); err != nil {
			return failV2(stderr, err)
		}
		fmt.Fprintf(stdout, "resposta %s a la proposta #%d desada\n", answer, ref)
	case "fet":
		if err := app.FetV2(j, e.clock(), xenID, ref); err != nil {
			return failV2(stderr, err)
		}
		fmt.Fprintf(stdout, "encàrrec de la proposta #%d marcat com a fet\n", ref)
	case "sorteig":
		return makeDraw(stdout, stderr, j, xenID, projectes.Day(start+"T00:00:00Z"), out)
	case "verify":
		return verifyV2(stdout, stderr, j, xenID, draw)
	}
	return 0
}

// modeFor is the mode of a cycle on day: the draw's within its 14 days
// (an explicit --mode must agree), else --mode.
func modeFor(drawFile, mode, xenID string, day int) (string, error) {
	if mode != "" && mode != projectes.ModeAgenda && mode != projectes.ModeList {
		return "", app.ErrBadMode
	}
	if drawFile == "" {
		return mode, nil
	}
	d, err := readDraw(drawFile, xenID)
	if err != nil {
		return "", err
	}
	m, ok := d.ModeOn(day)
	switch {
	case ok && mode != "" && mode != m:
		return "", errModeAgainstDraw
	case ok:
		return m, nil
	case mode == "":
		return "", errOutsideDraw
	}
	return mode, nil
}

var (
	errModeAgainstDraw = errors.New("--mode is not the mode drawn for this day")
	errOutsideDraw     = errors.New("the day is outside the draw and no --mode was given")
	errNotAllowed      = errors.New("a source of the Xen is not in --permet")
)

func readDraw(file, xenID string) (projectes.Draw, error) {
	raw, err := readSmall(file, 4096)
	if err != nil {
		return projectes.Draw{}, projectes.ErrDraw
	}
	d, err := projectes.ParseDraw(raw)
	if err != nil || d.XenID != xenID {
		return projectes.Draw{}, projectes.ErrDraw
	}
	return d, nil
}

func runCycle(ctx context.Context, stdout, stderr io.Writer, j *files.Journal, f font.Font, clock explore.Clock, xenID, mode, draw string) int {
	day := clock.Today()
	m, err := modeFor(draw, mode, xenID, day)
	if err != nil {
		return failV2(stderr, err)
	}
	res, err := app.CicleProjectes(ctx, j, f, clock, xenID, m)
	if err != nil {
		return failV2(stderr, err)
	}
	printCycle(stdout, res, day)
	return 0
}

// tickV2 runs today's cycle against GitHub, at most once a day, if every
// source of the Xen is in the list the service allows (the second fence;
// the first is the token, limited to the same repositories).
func tickV2(ctx context.Context, stdout, stderr io.Writer, j *files.Journal, xenID string, allow []string, mode, draw string, e env) int {
	t, _, _, err := j.LoadV2(xenID)
	if err != nil {
		return failV2(stderr, err)
	}
	allowed := map[string]bool{}
	for _, a := range allow {
		allowed[strings.ToLower(a)] = true
	}
	var repos []string
	for _, s := range t.Sources {
		if !allowed[s] {
			return failV2(stderr, errNotAllowed)
		}
		repos = append(repos, strings.TrimPrefix(s, "github:"))
	}
	// The fence is checked first, so a wrong service shows even while paused.
	// A paused Xen reads nothing, and the daily timer does not fail for it.
	if paused, err := app.PausadaV2(j, xenID); err != nil {
		return failV2(stderr, err)
	} else if paused {
		fmt.Fprintln(stdout, "Xen en pausa: cap lectura, cap cicle")
		return 0
	}
	f, err := e.github(repos)
	if err != nil {
		return code(stderr, "font_unavailable", "")
	}
	if e.anonymous != nil && e.anonymous() {
		// Without the credential a private repo answers 404 and the cycle
		// would look empty for no visible reason (CTO review of PR 91).
		fmt.Fprintln(stderr, "xen-run: avís sense_token: lectura anònima, només repos públics (credencial "+tokenCredential+")")
	}
	return runCycle(ctx, stdout, stderr, j, f, e.clock(), xenID, mode, draw)
}

// markV2 writes a pausa or a represa of a Xen over projects, dated --day
// (or the last day of the journal, if that is later).
func markV2(stdout, stderr io.Writer, j *files.Journal, c explore.Clock, xenID, cmd string) int {
	var err error
	if cmd == "pause" {
		err = app.PausarV2(j, c, xenID)
	} else {
		err = app.ReprendreV2(j, c, xenID)
	}
	if err != nil {
		return failV2(stderr, err)
	}
	if cmd == "pause" {
		fmt.Fprintln(stdout, "Xen en pausa: cap cicle fins a resume")
	} else {
		fmt.Fprintln(stdout, "Xen represa: el pròxim cicle torna a llegir")
	}
	return 0
}

// liveGitHub is the source of tick: api.github.com with the token of the
// credential, if the service has one.
func liveGitHub(repos []string) (font.Font, error) {
	token := ""
	if os.Getenv("CREDENTIALS_DIRECTORY") != "" {
		var err error
		if token, err = github.TokenFromCredentials(tokenCredential); err != nil {
			return nil, err
		}
	}
	return github.New(github.Options{Token: token, Repos: repos})
}

// printCycle says what a cycle did, without its mode or its steps (CTO62).
func printCycle(w io.Writer, res app.ResultV2, day int) {
	if res.Skipped {
		fmt.Fprintf(w, "cicle %d ja fet el dia %d: no s'ha escrit res\n", res.Cycle, day)
		return
	}
	fmt.Fprintf(w, "cicle %d: %d peticions, %d fallides, %d propostes\n", res.Cycle, res.Requests, res.Failures, len(res.Proposals))
	for _, a := range res.Actions {
		fmt.Fprintf(w, "  accio: la proposta #%d ja és l'issue %s\n", a.Ref, a.Node)
	}
	for _, p := range res.Proposals {
		fmt.Fprintf(w, "  #%d %s %s · xen-proposta: %s\n", p.Seq, p.Detector, p.Node, p.Marker)
	}
}

// makeDraw writes the draw of the validation with a seed from crypto/rand.
// It never overwrites a file: the draw is made once, before day 1.
func makeDraw(stdout, stderr io.Writer, j *files.Journal, xenID string, start int, out string) int {
	if _, _, _, err := j.LoadV2(xenID); err != nil {
		return failV2(stderr, err)
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return code(stderr, "refused", "")
	}
	d := projectes.NewDraw(xenID, start, binary.BigEndian.Uint64(b[:]))
	f, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return code(stderr, "exists", "the draw file exists: it is made once")
	}
	if _, err := f.Write(projectes.EncodeDraw(d)); err != nil {
		f.Close()
		return code(stderr, "refused", "")
	}
	if err := f.Close(); err != nil {
		return code(stderr, "refused", "")
	}
	fmt.Fprintf(stdout, "sorteig de %d dies des del %s desat (els modes no es mostren)\n", projectes.DrawDays, projectes.Date(start)[:10])
	return 0
}

func verifyV2(stdout, stderr io.Writer, j *files.Journal, xenID, draw string) int {
	rep, err := app.VerificarV2(j, xenID)
	if err != nil {
		return failV2(stderr, err)
	}
	if draw != "" {
		d, err := readDraw(draw, xenID)
		if err != nil {
			return failV2(stderr, err)
		}
		t, _, _, err := j.LoadV2(xenID)
		if err != nil {
			return failV2(stderr, err)
		}
		if seq, _ := projectes.CheckDraw(t, d); seq != 0 {
			return code(stderr, "verify_mismatch", fmt.Sprintf("seq %d: mode fora del sorteig", seq))
		}
	}
	fmt.Fprintf(stdout, "verificat sense cap font: %d cicles, %d esdeveniments, %d nodes, %d propostes, %d accions\n",
		rep.Cycles, rep.Events, rep.Nodes, rep.Proposals, rep.Actions)
	return 0
}

// showV2 prints the header, the cycles, each proposal with its fields, the
// answers and the actions. Titles are left out, and so are the mode and the
// walk of each cycle (CTO62).
func showV2(stdout, stderr io.Writer, j *files.Journal, xenID string) int {
	t, _, _, err := j.LoadV2(xenID)
	if err != nil {
		return failV2(stderr, err)
	}
	fmt.Fprintf(stdout, "Xen %s · motor %s · graf %s\n", t.XenID, t.Engine.Version, t.Graph)
	fmt.Fprintf(stdout, "fonts: %s\n", strings.Join(t.Sources, " "))
	for _, e := range t.Events {
		switch e.Kind {
		case projectes.KindMode:
			fmt.Fprintf(stdout, "cicle %d · dia %d\n", e.Cycle, e.Day)
		case projectes.KindFailure:
			fmt.Fprintf(stdout, "  #%d font_fallida %s %s\n", e.Seq, e.Node, e.Err)
		case projectes.KindProposal:
			var fs []string
			for _, k := range slices.Sorted(func(y func(string) bool) {
				for k := range e.Fields {
					if !y(k) {
						return
					}
				}
			}) {
				fs = append(fs, k+"="+e.Fields[k])
			}
			fmt.Fprintf(stdout, "  #%d %s %s %s · %s\n", e.Seq, e.Detector, e.Node, strings.Join(fs, " "), e.Marker)
		case projectes.KindNothing:
			fmt.Fprintf(stdout, "  #%d sense_troballa %s\n", e.Seq, e.Reason)
		case projectes.KindAnswer:
			fmt.Fprintf(stdout, "resposta %s a #%d\n", e.Answer, e.Ref)
		case projectes.KindAction:
			if e.By == "person" {
				fmt.Fprintf(stdout, "accio: #%d fet\n", e.Ref)
			} else {
				fmt.Fprintf(stdout, "  accio: #%d → %s\n", e.Ref, e.Node)
			}
		case projectes.KindPause, projectes.KindResume:
			fmt.Fprintf(stdout, "%s · dia %d\n", e.Kind, e.Day)
		}
	}
	return 0
}

func failV2(stderr io.Writer, err error) int {
	switch {
	case errors.Is(err, app.ErrNoSources):
		return code(stderr, "bad_font", "github:OWNER/REPO, 1 to 20")
	case errors.Is(err, app.ErrUnknownDetectors):
		return code(stderr, "unknown_detectors", "")
	case errors.Is(err, app.ErrNoProposal):
		return code(stderr, "no_proposal", "")
	case errors.Is(err, app.ErrBadAnswer):
		return code(stderr, "bad_answer", "si | no_ara | soroll")
	case errors.Is(err, app.ErrBadMode):
		return code(stderr, "bad_mode", "agenda | llista")
	case errors.Is(err, projectes.ErrDraw):
		return code(stderr, "bad_draw", "")
	case errors.Is(err, errModeAgainstDraw):
		return code(stderr, "mode_against_draw", "")
	case errors.Is(err, errOutsideDraw):
		return code(stderr, "outside_draw", "")
	case errors.Is(err, errNotAllowed):
		return code(stderr, "font_no_permesa", "every source must be in --permet")
	}
	return fail(stderr, err)
}
