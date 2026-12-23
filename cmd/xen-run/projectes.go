package main

// The Xen over projects (E14a, E14b; doc 26).
//
//	xen-run crea     --graph projectes --font github:OWNER/REPO [--font …]
//	xen-run cycle    --xen ID --day N --gravacio FILE (--mode agenda|llista | --sorteig FILE)
//	xen-run tick     --xen ID --permet github:OWNER/REPO [--permet …] (--mode agenda|llista | --sorteig FILE)
//	xen-run fonts    --xen ID --font github:OWNER/REPO [--font …]   (the whole new list, E25)
//	xen-run resposta --xen ID --proposta SEQ --resposta si|no_ara|soroll
//	xen-run fet      --xen ID --proposta SEQ
//	xen-run sorteig  --xen ID --inici AAAA-MM-DD --out FILE
//	xen-run verify   --xen ID [--sorteig FILE]
//	xen-run show     --xen ID
//	xen-run explica  --xen ID --socket PATH [--day N]   (explica.go, E16)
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
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/github"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/adapter/model/socket"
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
	case "resposta", "fet", "sorteig", "vista", "explica", "fonts", "neix-placa":
		return true
	}
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			continue
		}
		name, _, _ := strings.Cut(strings.TrimLeft(a, "-"), "=")
		switch {
		case cmd == "crea" && name == "graph",
			cmd == "cycle" && (name == "gravacio" || name == "mode" || name == "sorteig" || name == "empremta"),
			cmd == "tick" && (name == "permet" || name == "mode" || name == "sorteig" || name == "empremta" || name == "beta"),
			(cmd == "verify" || cmd == "show") && (name == "sorteig" || name == "empremta"):
			return true
		}
	}
	return false
}

const projectesUsage = "xen-run: usage (crea --graph projectes --font github:OWNER/REPO … | " +
	"cycle --xen ID --day N --gravacio FILE --mode M|--sorteig FILE [--empremta FILE] | tick --xen ID --permet github:OWNER/REPO … --mode M|--sorteig FILE [--empremta FILE] | " +
	"fonts --xen ID --font github:OWNER/REPO … (the whole new list; refused from 2026-12-30 to 2027-01-12 UTC) | " +
	"resposta --xen ID --proposta SEQ --resposta si|no_ara|soroll | fet --xen ID --proposta SEQ | sorteig --xen ID --inici AAAA-MM-DD --out FILE | verify --xen ID --sorteig FILE [--empremta FILE] | show --xen ID --sorteig FILE [--empremta FILE] | vista --xen ID [--day N] [--sorteig FILE [--empremta FILE]] | explica --xen ID --socket PATH [--day N] [--espera D] | " +
	"neix-placa --data DIR (a place of the beta: the request left by its motor) | tick --data DIR --beta (the organism of a place of the beta))"

func projectesCmd(ctx context.Context, cmd string, args []string, stdout, stderr io.Writer, e env) int {
	fl := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	dataDir := fl.String("data", defaultData(), "data folder")
	var src, allow many
	var graph, xenID, rec, mode, draw, digest, answer, start, out string
	var day, ref int
	var sock string
	var wait time.Duration
	var beta bool
	switch cmd {
	case "crea":
		fl.StringVar(&graph, "graph", "", "projectes")
		fl.Var(&src, "font", "github:OWNER/REPO, repeated")
	case "fonts":
		// The whole command line: no day, no draw, no way around the dates.
		fl.StringVar(&xenID, "xen", "", "XenID")
		fl.Var(&src, "font", "github:OWNER/REPO, repeated: the whole new list")
	case "cycle", "tick", "verify", "show", "resposta", "fet", "sorteig", "vista", "explica":
		fl.StringVar(&xenID, "xen", "", "XenID")
	}
	switch cmd {
	case "cycle":
		fl.IntVar(&day, "day", 0, "UTC day")
		fl.StringVar(&rec, "gravacio", "", "recording of the source")
	case "vista":
		fl.IntVar(&day, "day", 0, "UTC day (default: today)")
	case "explica":
		fl.IntVar(&day, "day", 0, "UTC day (default: today)")
		fl.StringVar(&sock, "socket", "", "Unix socket of xen-explica")
		fl.DurationVar(&wait, "espera", socket.MaxWait, "the most one explanation may take")
	case "tick":
		fl.Var(&allow, "permet", "github:OWNER/REPO the service may read, repeated")
		fl.BoolVar(&beta, "beta", false, "a place of the beta: its one organism, agenda, no draw, no Dependabot route")
	case "resposta":
		fl.StringVar(&answer, "resposta", "", "si, no_ara or soroll")
		fallthrough
	case "fet":
		fl.IntVar(&ref, "proposta", 0, "seq of the proposal")
	case "sorteig":
		fl.StringVar(&start, "inici", "", "day 1 of the validation, AAAA-MM-DD")
		fl.StringVar(&out, "out", "", "file to write")
	}
	if cmd == "cycle" || cmd == "tick" || cmd == "verify" || cmd == "show" || cmd == "vista" {
		fl.StringVar(&draw, "sorteig", "", "sorteig.json")
		fl.StringVar(&digest, "empremta", "", "SHA-256 of the draw (default: the --sorteig file + .sha256)")
	}
	if cmd == "cycle" || cmd == "tick" {
		fl.StringVar(&mode, "mode", "", "agenda or llista")
	}
	bad := fl.Parse(args) != nil || fl.NArg() != 0 || *dataDir == "" || (digest != "" && draw == "")
	switch cmd {
	case "crea":
		bad = bad || graph != projectes.GraphProjectes || len(src) == 0
	case "fonts":
		bad = bad || len(src) == 0 || xenID == ""
	case "cycle":
		bad = bad || day < 1 || rec == "" || (mode == "" && draw == "")
	case "tick":
		if beta {
			// Nothing to choose: the organism of the folder, agenda, no draw.
			bad = bad || len(allow) != 0 || mode != "" || draw != "" || xenID != ""
		} else {
			bad = bad || len(allow) == 0 || (mode == "" && draw == "")
		}
	case "neix-placa":
		bad = bad || xenID != ""
	case "resposta", "fet":
		bad = bad || ref < 1
	case "vista":
		bad = bad || day < 0
	case "explica":
		bad = bad || day < 0 || sock == "" || wait <= 0 || wait > socket.MaxWait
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
		return runCycle(ctx, stdout, stderr, j, r, fixed.Clock(day), xenID, mode, drawFiles{draw, digest})
	case "tick":
		if beta {
			return tickBeta(ctx, stdout, stderr, j, *dataDir, e)
		}
		return tickV2(ctx, stdout, stderr, j, xenID, allow, mode, drawFiles{draw, digest}, e)
	case "neix-placa":
		return neixBeta(ctx, stdout, stderr, j, *dataDir, e)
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
	case "fonts":
		// Read only until the use case decides: it refuses by its own dates
		// (app.FreezeFirst, app.FreezeLast) before writing anything.
		before, after, changed, err := app.CanviarFontsV2(j, e.clock(), xenID, src)
		if err != nil {
			return failV2(stderr, err)
		}
		fmt.Fprintf(stdout, "fonts abans: %s\n", strings.Join(before, " "))
		if !changed {
			fmt.Fprintln(stdout, "fonts després: les mateixes; no s'ha escrit res")
			return 0
		}
		fmt.Fprintf(stdout, "fonts després: %s\n", strings.Join(after, " "))
	case "sorteig":
		return makeDraw(stdout, stderr, j, xenID, projectes.Day(start+"T00:00:00Z"), out)
	case "verify":
		return verifyV2(stdout, stderr, j, xenID, drawFiles{draw, digest}, e.clock().Today())
	case "show":
		return showV2(stdout, stderr, j, xenID, drawFiles{draw, digest}, e.clock().Today())
	case "explica":
		if day == 0 {
			day = e.clock().Today()
		}
		return explicaV2(ctx, stdout, stderr, j, *dataDir, xenID, day, socketModel(sock, wait))
	case "vista":
		return vistaV2(stdout, stderr, j, xenID, day, drawFiles{draw, digest}, e.clock().Today())
	}
	return 0
}

// drawFiles are the draw of the validation and its empremta. With no
// --empremta, the empremta is the draw's file name + ".sha256" (BUILDER196).
type drawFiles struct{ draw, digest string }

func (d drawFiles) digestFile() string {
	if d.digest != "" {
		return d.digest
	}
	return d.draw + ".sha256"
}

// modeFor is the mode of a cycle on day: the draw's within its 14 days,
// else --mode. Within the 14 days --mode is refused whatever its value, so
// that the answer says nothing of the mode drawn (BUILDER202). blind is true within the
// 14 days: then the output says neither the mode nor the requests (CTO62 bis).
func modeFor(files drawFiles, mode, xenID string, day int) (m string, blind bool, err error) {
	if mode != "" && mode != projectes.ModeAgenda && mode != projectes.ModeList {
		return "", false, app.ErrBadMode
	}
	if files.draw == "" {
		return mode, false, nil
	}
	d, err := readDraw(files, xenID)
	if err != nil {
		return "", false, err
	}
	m, ok := d.ModeOn(day)
	switch {
	case ok && mode != "":
		return "", false, errModeWithDraw
	case ok:
		return m, true, nil
	case mode == "":
		return "", false, errOutsideDraw
	}
	return mode, false, nil
}

var (
	errModeWithDraw = errors.New("--mode with --sorteig within the 14 days of the draw")
	errOutsideDraw  = errors.New("the day is outside the draw and no --mode was given")
	errNotAllowed   = errors.New("a source of the Xen is not in --permet")
)

// readDraw reads the draw and checks it against its empremta first: a draw
// changed after its empremta was published is refused, whatever it says.
func readDraw(files drawFiles, xenID string) (projectes.Draw, error) {
	raw, err := readSmall(files.draw, 4096)
	if err != nil {
		return projectes.Draw{}, projectes.ErrDraw
	}
	digest, err := readSmall(files.digestFile(), 512)
	if err != nil || projectes.CheckDigest(raw, digest) != nil {
		return projectes.Draw{}, projectes.ErrDigest
	}
	d, err := projectes.ParseDraw(raw)
	if err != nil || d.XenID != xenID {
		return projectes.Draw{}, projectes.ErrDraw
	}
	return d, nil
}

func runCycle(ctx context.Context, stdout, stderr io.Writer, j *files.Journal, f font.Font, clock explore.Clock, xenID, mode string, draw drawFiles) int {
	day := clock.Today()
	m, blind, err := modeFor(draw, mode, xenID, day)
	if err != nil {
		return failV2(stderr, err)
	}
	res, err := app.CicleProjectes(ctx, j, f, clock, xenID, m)
	if err != nil {
		return failV2(stderr, err)
	}
	printCycle(stdout, res, day, blind)
	return 0
}

// tickV2 runs today's cycle against GitHub, at most once a day, if every
// source of the Xen is in the list the service allows (the second fence;
// the first is the token, limited to the same repositories).
func tickV2(ctx context.Context, stdout, stderr io.Writer, j *files.Journal, xenID string, allow []string, mode string, draw drawFiles, e env) int {
	// The sources in force: the ones of crea until a fonts event (E25).
	sources, err := app.FontsV2(j, xenID)
	if err != nil {
		return failV2(stderr, err)
	}
	allowed := map[string]bool{}
	for _, a := range allow {
		allowed[strings.ToLower(a)] = true
	}
	var repos []string
	for _, s := range sources {
		if !allowed[s] {
			return failV2(stderr, errNotAllowed)
		}
		repos = append(repos, strings.TrimPrefix(s, "github:"))
	}
	// A draw that does not match its empremta stops tick before any request,
	// even while paused: a changed draw must not wait for the represa.
	if draw.draw != "" {
		if _, err := readDraw(draw, xenID); err != nil {
			return failV2(stderr, err)
		}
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
// printCycle never says the mode. Within the 14 days of the draw (blind) it
// does not say the requests either: a llista reads an almost fixed number of
// pages and an agenda does not (CTO62 bis).
func printCycle(w io.Writer, res app.ResultV2, day int, blind bool) {
	if res.Skipped {
		fmt.Fprintf(w, "cicle %d ja fet el dia %d: no s'ha escrit res\n", res.Cycle, day)
		return
	}
	if blind {
		fmt.Fprintf(w, "cicle %d: %d fallides, %d propostes\n", res.Cycle, res.Failures, len(res.Proposals))
	} else {
		fmt.Fprintf(w, "cicle %d: %d peticions, %d fallides, %d propostes\n", res.Cycle, res.Requests, res.Failures, len(res.Proposals))
	}
	for _, a := range res.Actions {
		fmt.Fprintf(w, "  accio: la proposta #%d ja és l'issue %s\n", a.Ref, a.Node)
	}
	for _, p := range res.Proposals {
		fmt.Fprintf(w, "  #%d %s %s · xen-proposta: %s\n", p.Seq, p.Detector, p.Node, p.Marker)
	}
}

// makeDraw writes the draw of the validation with a seed from crypto/rand,
// readable only by its owner, and its empremta beside it (CTO62 bis): out
// stays on the machine of the Xen until the 13/1; out.sha256 goes to the
// repo. It never overwrites a file: the draw is made once, before day 1.
func makeDraw(stdout, stderr io.Writer, j *files.Journal, xenID string, start int, out string) int {
	if _, _, _, err := j.LoadV2(xenID); err != nil {
		return failV2(stderr, err)
	}
	sumFile := out + ".sha256"
	if _, err := os.Lstat(sumFile); !errors.Is(err, os.ErrNotExist) {
		return code(stderr, "exists", "the empremta file exists: the draw is made once")
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return code(stderr, "refused", "")
	}
	raw := projectes.EncodeDraw(projectes.NewDraw(xenID, start, binary.BigEndian.Uint64(b[:])))
	if err := writeFile(out, raw, 0o600); err != nil {
		if errors.Is(err, os.ErrExist) {
			return code(stderr, "exists", "the draw file exists: it is made once")
		}
		return code(stderr, "refused", "")
	}
	if err := writeFile(sumFile, projectes.EncodeDigest(raw, filepath.Base(out)), 0o644); err != nil {
		_ = os.Remove(out) // nothing is public yet: the draw can be made again
		return code(stderr, "refused", "")
	}
	fmt.Fprintf(stdout, "sorteig de %d dies des del %s desat (els modes no es mostren)\n", projectes.DrawDays, projectes.Date(start)[:10])
	fmt.Fprintf(stdout, "empremta: %s (al repo, com a validacio/sorteig.sha256; el sorteig no, fins al 13/1)\n", sumFile)
	return 0
}

// writeFile writes a new file with perm, never over an existing one. The
// umask of the process can only narrow perm, so it is set again.
func writeFile(name string, raw []byte, perm os.FileMode) (err error) {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	defer func() {
		if e := f.Close(); e != nil && err == nil {
			err = e
		}
		if err != nil {
			_ = os.Remove(name)
		}
	}()
	if err := f.Chmod(perm); err != nil {
		return err
	}
	_, err = f.Write(raw)
	return err
}

// verifyV2 replays the journal and, with a draw, checks each cycle against
// it. Until the last day of the draw (by the clock), it does not say the
// events or the nodes: an agenda cycle writes pas and torna, a llista one
// does not, and the difference from one day to the next would say the mode
// (CTO62 bis, BUILDER201).
func verifyV2(stdout, stderr io.Writer, j *files.Journal, xenID string, draw drawFiles, today int) int {
	rep, err := app.VerificarV2(j, xenID)
	if err != nil {
		return failV2(stderr, err)
	}
	blind := false
	if draw.draw != "" {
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
		// The sources do not change within the 14 days (E25): a fonts event
		// written there by any program fails the verdict.
		if seq := projectes.CheckDrawSources(t, d); seq != 0 {
			return code(stderr, "verify_mismatch", fmt.Sprintf("seq %d: fonts dins dels 14 dies del sorteig", seq))
		}
		blind = today < d.Start+projectes.DrawDays
	}
	if blind {
		fmt.Fprintf(stdout, "verificat sense cap font: %d cicles, %d propostes, %d accions\n", rep.Cycles, rep.Proposals, rep.Actions)
		return 0
	}
	fmt.Fprintf(stdout, "verificat sense cap font: %d cicles, %d esdeveniments, %d nodes, %d propostes, %d accions\n",
		rep.Cycles, rep.Events, rep.Nodes, rep.Proposals, rep.Actions)
	return 0
}

// showV2 prints the header, the cycles, each proposal with its fields, the
// answers and the actions. Titles are left out, and so are the mode and the
// walk of each cycle (CTO62). With --sorteig, within its 14 days, a failed
// source shows only its code, not its node: in agenda the Xen reads nodes
// that llista never reads (BUILDER203).
func showV2(stdout, stderr io.Writer, j *files.Journal, xenID string, draw drawFiles, today int) int {
	t, _, _, err := j.LoadV2(xenID)
	if err != nil {
		return failV2(stderr, err)
	}
	blind := false
	if draw.draw != "" {
		d, err := readDraw(draw, xenID)
		if err != nil {
			return failV2(stderr, err)
		}
		blind = today < d.Start+projectes.DrawDays
	}
	fmt.Fprintf(stdout, "Xen %s · motor %s · graf %s\n", t.XenID, t.Engine.Version, t.Graph)
	fmt.Fprintf(stdout, "fonts: %s\n", strings.Join(t.Sources, " "))
	for _, e := range t.Events {
		switch e.Kind {
		case projectes.KindMode:
			fmt.Fprintf(stdout, "cicle %d · dia %d\n", e.Cycle, e.Day)
		case projectes.KindFailure:
			if blind {
				fmt.Fprintf(stdout, "  #%d font_fallida %s\n", e.Seq, e.Err)
				continue
			}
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
		case projectes.KindSources:
			fmt.Fprintf(stdout, "#%d fonts: %s\n", e.Seq, strings.Join(e.Sources, " "))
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
	case errors.Is(err, app.ErrSourcesFrozen):
		return code(stderr, "fonts_congelades", "the sources do not change from 2026-12-30 to 2027-01-12 (UTC)")
	case errors.Is(err, app.ErrNoCycleYet):
		return code(stderr, "registre_buit", "a Xen that has written nothing is made again with crea")
	case errors.Is(err, app.ErrUnknownDetectors):
		return code(stderr, "unknown_detectors", "")
	case errors.Is(err, app.ErrNoProposal):
		return code(stderr, "no_proposal", "")
	case errors.Is(err, app.ErrBadAnswer):
		return code(stderr, "bad_answer", "si | no_ara | soroll")
	case errors.Is(err, app.ErrBadMode):
		return code(stderr, "bad_mode", "agenda | llista")
	case errors.Is(err, projectes.ErrDigest):
		return code(stderr, "sorteig_no_coincideix", "the draw is not the one of its empremta")
	case errors.Is(err, projectes.ErrDraw):
		return code(stderr, "bad_draw", "")
	case errors.Is(err, errModeWithDraw):
		return code(stderr, "bad_flags", "no --mode with --sorteig within the 14 days of the draw")
	case errors.Is(err, errOutsideDraw):
		return code(stderr, "outside_draw", "")
	case errors.Is(err, errNotAllowed):
		return code(stderr, "font_no_permesa", "every source must be in --permet")
	}
	return fail(stderr, err)
}
