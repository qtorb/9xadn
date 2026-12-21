package main

// The Xen over projects (E14a, doc 26): crea --graph projectes, cycle with a
// recording, tick against GitHub, verify and show of a journal v2.
//
//	xen-run crea  --graph projectes --font github:OWNER/REPO [--font …]
//	xen-run cycle --xen ID --day N --gravacio FILE   (a recording: no network)
//	xen-run tick  --xen ID                           (api.github.com, GET only)
//	xen-run verify --xen ID
//	xen-run show   --xen ID
//
// Nothing printed carries a title, a body or a path: only IDs of nodes,
// detectors, markers and figures.

import (
	"context"
	"crypto/rand"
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
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
)

// tokenCredential is the name of the systemd credential with the read-only
// token of GitHub (CTO51). Without it, tick reads public repositories only.
const tokenCredential = "github-token"

// fonts is a repeated --font.
type fonts []string

func (f *fonts) String() string     { return strings.Join(*f, ",") }
func (f *fonts) Set(v string) error { *f = append(*f, v); return nil }

// isProjectes reports whether a command line is one of the Xen over projects
// that v1 does not know: crea with --graph, or cycle with --gravacio.
func isProjectes(cmd string, args []string) bool {
	for _, a := range args {
		name, _, _ := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if strings.HasPrefix(a, "-") && ((cmd == "crea" && name == "graph") || (cmd == "cycle" && name == "gravacio")) {
			return true
		}
	}
	return false
}

func projectesCmd(ctx context.Context, cmd string, args []string, stdout, stderr io.Writer, e env) int {
	fl := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	dataDir := fl.String("data", defaultData(), "data folder")
	var src fonts
	graph, xenID, day, rec := "", "", 0, ""
	switch cmd {
	case "crea":
		fl.StringVar(&graph, "graph", "", "projectes")
		fl.Var(&src, "font", "github:OWNER/REPO, repeated")
	case "cycle":
		fl.StringVar(&xenID, "xen", "", "XenID")
		fl.IntVar(&day, "day", 0, "UTC day")
		fl.StringVar(&rec, "gravacio", "", "recording of the source")
	}
	if err := fl.Parse(args); err != nil || fl.NArg() != 0 || *dataDir == "" ||
		(cmd == "crea" && (graph != projectes.GraphProjectes || len(src) == 0)) ||
		(cmd == "cycle" && (day < 1 || rec == "")) {
		fmt.Fprintln(stderr, "xen-run: usage (crea --graph projectes --font github:OWNER/REPO … | cycle --xen ID --day N --gravacio FILE)")
		return 2
	}
	j, err := files.Open(*dataDir)
	if err != nil {
		return fail(stderr, err)
	}
	defer j.Close()
	if cmd == "crea" {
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
	}
	raw, err := readSmall(rec, font.MaxRecording)
	if err != nil {
		return code(stderr, "recording_unreadable", "")
	}
	r, _, err := font.Load(raw)
	if err != nil {
		return code(stderr, "recording_unreadable", "")
	}
	res, err := app.CicleLlista(ctx, j, r, fixed.Clock(day), xenID)
	if err != nil {
		return failV2(stderr, err)
	}
	printCycle(stdout, res, day)
	return 0
}

// tickV2 runs today's cycle against GitHub, at most once a day.
func tickV2(ctx context.Context, stdout, stderr io.Writer, j *files.Journal, xenID string, e env) int {
	t, _, _, err := j.LoadV2(xenID)
	if err != nil {
		return failV2(stderr, err)
	}
	var repos []string
	for _, s := range t.Sources {
		repos = append(repos, strings.TrimPrefix(s, "github:"))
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
	clock := e.clock()
	res, err := app.CicleLlista(ctx, j, f, clock, xenID)
	if err != nil {
		return failV2(stderr, err)
	}
	printCycle(stdout, res, clock.Today())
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

func printCycle(w io.Writer, res app.ResultV2, day int) {
	if res.Skipped {
		fmt.Fprintf(w, "cicle %d ja fet el dia %d: no s'ha escrit res\n", res.Cycle, day)
		return
	}
	fmt.Fprintf(w, "cicle %d (llista): %d peticions, %d fallides, %d propostes\n", res.Cycle, res.Requests, res.Failures, len(res.Proposals))
	for _, p := range res.Proposals {
		fmt.Fprintf(w, "  #%d %s %s · xen-proposta: %s\n", p.Seq, p.Detector, p.Node, p.Marker)
	}
}

func verifyV2(stdout, stderr io.Writer, j *files.Journal, xenID string) int {
	rep, err := app.VerificarV2(j, xenID)
	if err != nil {
		return failV2(stderr, err)
	}
	fmt.Fprintf(stdout, "verificat sense cap font: %d cicles, %d esdeveniments, %d nodes, %d propostes\n", rep.Cycles, rep.Events, rep.Nodes, rep.Proposals)
	return 0
}

// showV2 prints the header, the cycles and each proposal with its fields.
// Titles are left out: a proposal is shown by the IDs it names.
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
			fmt.Fprintf(stdout, "cicle %d · dia %d · %s (pressupost %d)\n", e.Cycle, e.Day, e.Mode, e.Budget)
		case projectes.KindFailure:
			fmt.Fprintf(stdout, "  #%d font_fallida %s %s\n", e.Seq, e.Node, e.Err)
		case projectes.KindProposal:
			keys := slices.Sorted(func(y func(string) bool) {
				for k := range e.Fields {
					if !y(k) {
						return
					}
				}
			})
			var fs []string
			for _, k := range keys {
				fs = append(fs, k+"="+e.Fields[k])
			}
			fmt.Fprintf(stdout, "  #%d %s %s %s · %s\n", e.Seq, e.Detector, e.Node, strings.Join(fs, " "), e.Marker)
		case projectes.KindNothing:
			fmt.Fprintf(stdout, "  #%d sense_troballa %s\n", e.Seq, e.Reason)
		case projectes.KindAnswer:
			fmt.Fprintf(stdout, "resposta %s a #%d\n", e.Answer, e.Ref)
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
	}
	return fail(stderr, err)
}
