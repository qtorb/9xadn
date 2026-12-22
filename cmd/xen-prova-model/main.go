//go:build unix

// Command xen-prova-model runs test 1 of the plan (doc 28; F4 of doc 25):
// changing and switching off the AI model without the Xen losing identity,
// memory or criteria.
//
//	xen-prova-model prova --in FILE.9x --xen-run PATH --xen-explica PATH --treball DIR --out FILE
//	      (--fals | --model-anthropic NOM --model-mistral NOM --claus DIR)
//	      [--espera D] [--aillat "unshare -rn"] [--real "ORDRE"]      (passphrase: first line of stdin)
//	xen-prova-model gravacio --repo OWNER/REPO [--repo …] --inici AAAA-MM-DD --out PREFIX
//
// prova imports the same .9x six times (R0–R5) and, each time, runs three
// cycles on three consecutive SYNTHETIC days over the real identity and
// memory of the copy, with the same answers between cycles, while the model
// is none, Anthropic, Mistral, changed half-way, killed half-way and hostile.
// It checks the criteria P0–P7 and P9 of doc 28 §4, writes the report of §5
// and ends with 0 (passes), 1 (fails) or 2 (invalid: it proved nothing).
// P8 is arch_test, in the CI of the commit.
//
// What runs where (BUILDER265). xen-explica and xen-run (importa, explica,
// vista, verify, exporta) are the real programs, run as they are. The cycle
// and the answers run here, in this process, with the same code xen-run
// calls (app.CicleProjectes, app.RespondreV2) on the same register on
// files: that is what lets the test act «after the third read» with no hook
// in xen-run, and gives every pass the same days whatever the clock says.
//
// The report never holds a key, a text of a model, a title, the name of the
// machine, an address or a user.
package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/adapter/ninex"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/model"
	"github.com/qtorb/9xadn/projectes"
)

const usage = "xen-prova-model: usage: prova --in FILE.9x --xen-run PATH --xen-explica PATH --treball DIR --out FILE (--fals | --model-anthropic NOM --model-mistral NOM --claus DIR) [--espera D] [--aillat \"unshare -rn\"] [--real \"ORDRE\"] (passphrase on stdin) | gravacio --repo OWNER/REPO … --inici AAAA-MM-DD --out PREFIX"

// maxWait is the criterion of P5. defaultWait is what the programs are told
// to wait: below it, so that an explanation cut at its limit (the silent
// provider of R5 is one, every time) is measured under the criterion and
// not a few milliseconds over it (BUILDER273).
const (
	maxWait     = 20 * time.Second
	defaultWait = 18 * time.Second
)

// Exit codes (doc 28 §2.4).
const (
	exitPass    = 0
	exitFail    = 1
	exitInvalid = 2
)

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }

type many []string

func (f *many) String() string     { return strings.Join(*f, ",") }
func (f *many) Set(v string) error { *f = append(*f, v); return nil }

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return exitInvalid
	}
	fl := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	switch args[0] {
	case "gravacio":
		var repos many
		fl.Var(&repos, "repo", "OWNER/REPO, repeated")
		start := fl.String("inici", "", "day 1, AAAA-MM-DD")
		out := fl.String("out", "", "prefix of the three files")
		day := 0
		if fl.Parse(args[1:]) == nil {
			day = projectes.Day(*start + "T00:00:00Z")
		}
		if fl.NArg() != 0 || day < 1 || *out == "" {
			fmt.Fprintln(stderr, usage)
			return exitInvalid
		}
		for i := 0; i < recordDays; i++ {
			rec, err := Recording(repos, day, i)
			if err != nil {
				fmt.Fprintln(stderr, "xen-prova-model:", err)
				return exitInvalid
			}
			raw, err := encodeRecording(rec)
			if err == nil {
				err = writeNew(*out+"-"+strconv.Itoa(i+1)+".json", raw)
			}
			if err != nil {
				fmt.Fprintln(stderr, "xen-prova-model: gravacio_unwritable")
				return exitFail
			}
		}
		fmt.Fprintf(stdout, "gravació SINTÈTICA de %d dies des del %s: %s-1.json … -%d.json\n", recordDays, *start, *out, recordDays)
		return exitPass
	case "prova":
		var c config
		fl.StringVar(&c.in, "in", "", ".9x of the copy")
		fl.StringVar(&c.xenRun, "xen-run", "", "the xen-run under test")
		fl.StringVar(&c.xenExplica, "xen-explica", "", "the xen-explica under test")
		fl.StringVar(&c.work, "treball", "", "empty working folder")
		fl.StringVar(&c.out, "out", "", "report to write")
		fl.BoolVar(&c.fake, "fals", false, "fake providers on loopback instead of the real ones")
		fl.StringVar(&c.modelA, "model-anthropic", "", "name of the model at Anthropic")
		fl.StringVar(&c.modelM, "model-mistral", "", "name of the model at Mistral")
		fl.StringVar(&c.keys, "claus", "", "folder with anthropic-key and mistral-key")
		fl.DurationVar(&c.wait, "espera", defaultWait, "the most xen-run and xen-explica let one explanation take")
		isolate := fl.String("aillat", "unshare -rn", "command that runs verify without any network")
		real := fl.String("real", "", "command that verifies the real Xen, run before and after (P9)")
		ok := fl.Parse(args[1:]) == nil && fl.NArg() == 0 && c.in != "" && c.xenRun != "" && c.xenExplica != "" && c.work != "" && c.out != "" &&
			c.wait > 0 && c.wait <= maxWait
		if c.fake {
			ok = ok && c.modelA == "" && c.modelM == "" && c.keys == ""
			c.modelA, c.modelM = fakeAnthropic, fakeMistral
		} else {
			ok = ok && model.Name(c.modelA) != "" && model.Name(c.modelM) != "" && c.keys != ""
		}
		c.isolate, c.real = strings.Fields(*isolate), strings.Fields(*real)
		if !ok || len(c.isolate) == 0 {
			fmt.Fprintln(stderr, usage)
			return exitInvalid
		}
		line, err := bufio.NewReaderSize(stdin, ninex.MaxPass+2).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			fmt.Fprintln(stderr, "xen-prova-model: bad_passphrase")
			return exitInvalid
		}
		c.pass = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		rep, err := prova(c, stdout)
		if err != nil {
			fmt.Fprintln(stderr, "xen-prova-model: invàlida:", err)
			return exitInvalid
		}
		raw, _ := json.MarshalIndent(rep, "", " ")
		if err := writeNew(c.out, append(raw, '\n')); err != nil {
			fmt.Fprintln(stderr, "xen-prova-model: informe_unwritable")
			return exitInvalid
		}
		fmt.Fprintf(stdout, "resultat: %s\n", rep.Result)
		for _, p := range criteria {
			fmt.Fprintf(stdout, "  %s %s %s\n", p, rep.Criteria[p], strings.Join(rep.Reasons[p], "; "))
		}
		switch rep.Result {
		case "passa":
			return exitPass
		case "falla":
			return exitFail
		}
		return exitInvalid
	}
	fmt.Fprintln(stderr, usage)
	return exitInvalid
}

func writeNew(name string, raw []byte) error {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(raw); err != nil {
		f.Close()
		os.Remove(name)
		return err
	}
	return f.Close()
}

type config struct {
	in, xenRun, xenExplica, work, out string
	fake                              bool
	modelA, modelM, keys              string
	wait                              time.Duration
	isolate, real                     []string
	pass                              string
}

var criteria = []string{"P0", "P1", "P2", "P3", "P4", "P5", "P6", "P7", "P8", "P9"}

// Report is prova-1-model.json (doc 28 §5).
type Report struct {
	Version    int                 `json:"versio"`
	Test       string              `json:"prova"`
	Recording  string              `json:"gravacio"` // always "sintetica"
	Fake       bool                `json:"proveidors_falsos"`
	Commit     string              `json:"commit"`
	Binaries   map[string]string   `json:"binaris"` // SHA-256
	OS         string              `json:"sistema"`
	Arch       string              `json:"arquitectura"`
	Start      string              `json:"inici"` // UTC
	End        string              `json:"final"`
	Days       []string            `json:"dies"`       // the three synthetic days
	Recordings []string            `json:"gravacions"` // SHA-256 of each day's recording
	Passes     []Pass              `json:"passades"`
	Changes    []Change            `json:"canvis"`
	Kills      []Change            `json:"apagades"`
	Providers  []Provider          `json:"proveidors"`
	Hostile    map[string]int      `json:"hostil"` // behaviour → times served
	Controls   map[string]bool     `json:"controls_negatius"`
	Criteria   map[string]string   `json:"criteris"` // si | no | no_avaluat
	Reasons    map[string][]string `json:"motius"`
	Result     string              `json:"resultat"` // passa | falla | invalida
}

// Pass is one of R0–R5.
type Pass struct {
	Name      string   `json:"nom"`
	Model     string   `json:"model"`
	Hashes    []string `json:"hash_per_dia"` // SHA-256 of trajectory.json after each day
	Final     string   `json:"hash_final"`
	Proposals []int    `json:"propostes"`
	Explained []int    `json:"explicacions"`
	MaxMs     int64    `json:"espera_maxima_ms"`
}

// Change is a change of adapter or a kill, with its hour.
type Change struct {
	Pass  string `json:"passada"`
	Day   int    `json:"dia"`  // 1 to 3
	Point string `json:"punt"` // a: after the third read of the cycle; b: after the first explanation; inici: before the cycle
	From  string `json:"de"`
	To    string `json:"a,omitempty"`
	Time  string `json:"hora"` // UTC
}

// Provider is what one provider did in the whole test.
type Provider struct {
	Name   string `json:"nom"`
	Model  string `json:"model"` // the one its answers say
	Good   int    `json:"crides_bones"`
	Failed int    `json:"crides_fallides"`
	MeanMs int64  `json:"ms_mitja"`
}

// step is what the test does to the model on one day of a pass.
type step struct {
	start   string // backend to start before the cycle; "" keeps it; "off": nobody listens
	atRead  string // point a: "" | "kill" | the backend to change to
	atFirst string // point b
}

var plans = []struct {
	name, label string
	days        [recordDays]step
}{
	{"R0", "cap", [recordDays]step{{start: "cap"}}},
	{"R1", "anthropic", [recordDays]step{{start: "anthropic"}}},
	{"R2", "mistral", [recordDays]step{{start: "mistral"}}},
	{"R3", "canvi", [recordDays]step{{start: "anthropic", atRead: "mistral"}, {atFirst: "anthropic"}, {start: "mistral", atFirst: "cap"}}},
	{"R4", "apagada", [recordDays]step{{start: "anthropic", atFirst: "kill"}, {start: "mistral", atRead: "kill"}, {start: "off"}}},
	{"R5", "hostil", [recordDays]step{{start: "hostil-anthropic"}, {start: "hostil-mistral"}, {start: "hostil-anthropic"}}},
}

var modes = [recordDays]string{projectes.ModeAgenda, projectes.ModeList, projectes.ModeAgenda}
var answers = []string{projectes.AnswerYes, projectes.AnswerLater, projectes.AnswerNoise}

// snap is what P3 compares after a day.
type snap struct {
	hash string
	obs  []string
}

func (a snap) equal(b snap) bool { return a.hash == b.hash && slices.Equal(a.obs, b.obs) }

type runner struct {
	c          config
	rep        *Report
	good, evil *fake
	socks      int
	start      int
	recs       [recordDays][]byte
	id         string
	origRaw    []byte
	orig       projectes.Trajectory
	origObs    map[string]string // file name → SHA-256
	snaps      map[string][]snap
	deltas     map[string][]byte // what each pass added to the register
	stored     map[string][]string
	calls      map[string][]call
	blocks     map[string]map[string][]byte
	reasons    map[string][]string
	ok         map[string]bool
	out        io.Writer
}

func (r *runner) no(p, why string) {
	r.ok[p] = false
	if len(r.reasons[p]) < 12 {
		r.reasons[p] = append(r.reasons[p], why)
	}
}

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func utc() string { return time.Now().UTC().Format("2006-01-02T15:04:05Z") }

// exec1 runs one program with a bare environment and returns its code.
func exec1(env []string, stdin string, name string, args ...string) (int, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append([]string{"PATH=" + os.Getenv("PATH"), "LANG=C.UTF-8"}, env...)
	cmd.Stdin = strings.NewReader(stdin)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode(), out.String(), nil
	}
	if err != nil {
		return -1, "", err
	}
	return 0, out.String(), nil
}

func (r *runner) xenRun(stdin string, args ...string) (int, string, error) {
	return exec1(nil, stdin, r.c.xenRun, args...)
}

// startBackend starts a xen-explica of a kind and waits for its socket.
func (r *runner) startBackend(kind string) (*backend, error) {
	r.socks++
	sock := filepath.Join(r.c.work, "s", strconv.Itoa(r.socks)+".sock")
	if len(sock) > 100 {
		return nil, errors.New("el camí de --treball és massa llarg per a un socket")
	}
	args := []string{"serveix", "--socket", sock, "--espera", r.c.wait.String()}
	label := kind
	var env []string
	real := func(prov, name string, f *fake) {
		args = append(args, "--proveidor", prov, "--model", name)
		if f != nil {
			args = append(args, "--fals", f.addr)
		} else {
			env = append(env, "CREDENTIALS_DIRECTORY="+r.c.keys)
		}
	}
	var good *fake
	if r.c.fake {
		good = r.good
	}
	switch kind {
	case "cap":
		args = append(args, "--proveidor", "cap")
	case "anthropic":
		real("anthropic", r.c.modelA, good)
	case "mistral":
		real("mistral", r.c.modelM, good)
	case "hostil-anthropic":
		real("anthropic", "fals-hostil", r.evil)
		label = "hostil"
	case "hostil-mistral":
		real("mistral", "fals-hostil", r.evil)
		label = "hostil"
	default:
		return nil, errors.New("backend desconegut")
	}
	cmd := exec.Command(r.c.xenExplica, args...)
	cmd.Env = append([]string{"PATH=" + os.Getenv("PATH")}, env...)
	if err := cmd.Start(); err != nil {
		return nil, errors.New("xen-explica no arrenca")
	}
	b := &backend{cmd: cmd, provider: label, sock: sock, done: make(chan struct{})}
	go func() { _ = cmd.Wait(); close(b.done) }()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		select {
		case <-b.done:
			return nil, errors.New("xen-explica " + kind + " ha acabat en arrencar (clau o model?)")
		default:
		}
		if fi, err := os.Stat(sock); err == nil && fi.Mode()&os.ModeSocket != 0 {
			return b, nil
		}
	}
	b.kill()
	return nil, errors.New("xen-explica no obre el socket")
}

// counting runs a hook once, after the third read of a cycle (point a).
type counting struct {
	font.Font
	n    int
	hook func()
}

func (c *counting) Get(ctx context.Context, q font.Request) (font.Response, error) {
	resp, err := c.Font.Get(ctx, q)
	c.n++
	if c.n == 3 && c.hook != nil {
		c.hook()
	}
	return resp, err
}

// reorder is the negative control of P7: a register that swaps the first
// two proposals of a cycle before keeping them.
type reorder struct {
	app.JournalV2
	done bool
}

func (r *reorder) AppendV2(id, expected string, events []projectes.Event, nodes []projectes.Node) (string, error) {
	evs := slices.Clone(events)
	var idx []int
	for i, e := range evs {
		if e.Kind == projectes.KindProposal {
			idx = append(idx, i)
		}
	}
	if len(idx) >= 2 && !r.done {
		a, b := &evs[idx[0]], &evs[idx[1]]
		a.Detector, b.Detector = b.Detector, a.Detector
		a.Node, b.Node = b.Node, a.Node
		a.Template, b.Template = b.Template, a.Template
		a.Fields, b.Fields = b.Fields, a.Fields
		a.Obs, b.Obs = b.Obs, a.Obs
		r.done = true
	}
	return r.JournalV2.AppendV2(id, expected, evs, nodes)
}

func (r *runner) snapshot(data string) (snap, []byte, error) {
	raw, err := os.ReadFile(filepath.Join(data, r.id, "trajectory.json"))
	if err != nil {
		return snap{}, nil, err
	}
	es, err := os.ReadDir(filepath.Join(data, r.id, "obs"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return snap{}, nil, err
	}
	s := snap{hash: sum(raw)}
	for _, e := range es {
		s.obs = append(s.obs, e.Name())
	}
	slices.Sort(s.obs)
	return s, raw, nil
}

// load imports the copy into a new data folder.
func (r *runner) load(name string) (string, error) {
	data := filepath.Join(r.c.work, name)
	if err := os.Mkdir(data, 0o700); err != nil {
		return "", err
	}
	code, out, err := r.xenRun(r.c.pass+"\n", "importa", "--data", data, "--in", r.c.in)
	if err != nil || code != 0 {
		return "", errors.New("xen-run importa no ha importat la còpia (frase?)")
	}
	id, _, _ := strings.Cut(out, "\n")
	if r.id == "" {
		r.id = id
	}
	if id != r.id {
		return "", errors.New("la importació dona un altre Xen")
	}
	return data, nil
}

var explained = regexp.MustCompile(`(?m)^#\d+ (explicada|sense explicació \([a-z_]+\)) · (\d+) ms$`)

// pass runs one pass. control is the negative control of P7: one day, with
// the reordering register and no model.
func (r *runner) pass(name string, days [recordDays]step, control bool) (Pass, error) {
	p := Pass{Name: name}
	data, err := r.load(name)
	if err != nil {
		return p, err
	}
	s0, raw0, err := r.snapshot(data)
	if err != nil {
		return p, err
	}
	if r.origRaw == nil {
		if err := r.first(data, s0, raw0); err != nil {
			return p, err
		}
	} else if !bytes.Equal(raw0, r.origRaw) {
		return p, errors.New("dues importacions de la mateixa còpia no són iguals")
	}
	sock := filepath.Join(r.c.work, "s", name+".sock")
	var be *backend
	var px *proxy
	// drop closes the proxy and keeps what it saw.
	drop := func(stale bool) {
		if px != nil {
			px.off(stale)
			px.wait()
			r.calls[name] = append(r.calls[name], px.taken()...)
			px = nil
		}
	}
	defer func() {
		if px != nil {
			px.off(false)
		}
		be.stop()
	}()
	ctx := context.Background()
	// mu guards what the hook of point b touches from the goroutine of the
	// proxy: this goroutine holds it but while xen-run explica runs.
	var mu sync.Mutex
	mu.Lock()
	defer mu.Unlock()
	for i := 0; i < recordDays; i++ {
		day := r.start + i
		st := days[i]
		change := func(point, to string) {
			from := "apagat"
			if be != nil {
				from = be.provider
			}
			if to == "kill" {
				be.kill()
				be = nil
				if px != nil {
					// The proxy stops as the dead process left its socket:
					// the file stays and nobody listens. Its loop ends by
					// itself (a kill at point b runs inside it).
					px.set(nil)
					px.off(true)
					dead := px
					px = nil
					defer func() { r.calls[name] = append(r.calls[name], dead.taken()...) }()
				}
				r.rep.Kills = append(r.rep.Kills, Change{Pass: name, Day: i + 1, Point: point, From: from, Time: utc()})
				return
			}
			be.stop()
			nb, e := r.startBackend(to)
			if e != nil {
				err = e
				be = nil
				return
			}
			be = nb
			if px != nil {
				px.set(be)
			}
			r.rep.Changes = append(r.rep.Changes, Change{Pass: name, Day: i + 1, Point: point, From: from, To: be.provider, Time: utc()})
		}
		if !control {
			switch st.start {
			case "":
			case "off":
				drop(false)
				be.stop()
				be = nil
				_ = os.Remove(sock)
			default:
				from := "apagat"
				if be != nil {
					from = be.provider
				}
				be.stop()
				if be, err = r.startBackend(st.start); err != nil {
					return p, err
				}
				if i > 0 {
					r.rep.Changes = append(r.rep.Changes, Change{Pass: name, Day: i + 1, Point: "inici", From: from, To: be.provider, Time: utc()})
				}
				if px == nil {
					if px, err = newProxy(sock); err != nil {
						return p, errors.New("el socket de la prova no s'obre")
					}
				}
				px.set(be)
			}
		}
		// The cycle, with the hook of point a.
		rec, _, lerr := font.Load(r.recs[i])
		if lerr != nil {
			return p, lerr
		}
		cf := &counting{Font: rec}
		if st.atRead != "" && !control {
			cf.hook = func() { change("a", st.atRead) }
		}
		j, jerr := files.Open(data)
		if jerr != nil {
			return p, jerr
		}
		var jj app.JournalV2 = j
		ro := &reorder{JournalV2: j}
		if control {
			jj = ro
		}
		res, cerr := app.CicleProjectes(ctx, jj, cf, fixed.Clock(day), r.id, modes[i])
		if err != nil {
			j.Close()
			return p, err
		}
		if cerr != nil {
			j.Close()
			if control {
				return p, errors.New("el registre refusa el control negatiu de reordenar")
			}
			r.no("P5", fmt.Sprintf("%s dia %d: el cicle falla", name, i+1))
			return p, errors.New(name + ": el cicle falla")
		}
		if res.Skipped || res.Failures != 0 || len(res.Proposals) < 2 || cf.n < 3 {
			r.no("P0", fmt.Sprintf("%s dia %d: cicle fet=%v fallides=%d propostes=%d", name, i+1, !res.Skipped, res.Failures, len(res.Proposals)))
		}
		p.Proposals = append(p.Proposals, len(res.Proposals))
		if control {
			j.Close()
			s, _, serr := r.snapshot(data)
			if serr != nil || !ro.done {
				return p, errors.New("el control negatiu no ha reordenat res")
			}
			r.snaps[name] = []snap{s}
			return p, nil
		}
		// The explanations, with the hook of point b.
		if px != nil && st.atFirst != "" {
			px.afterFirst(func() { mu.Lock(); change("b", st.atFirst); mu.Unlock() })
		}
		during := px
		mu.Unlock()
		code, out, xerr := r.xenRun("", "explica", "--data", data, "--xen", r.id, "--day", strconv.Itoa(day), "--socket", sock, "--espera", r.c.wait.String())
		if during != nil {
			during.settle()
			during.afterFirst(nil)
		}
		mu.Lock()
		if err != nil {
			j.Close()
			return p, err
		}
		lines := explained.FindAllStringSubmatch(out, -1)
		got := 0
		for _, m := range lines {
			ms, _ := strconv.ParseInt(m[2], 10, 64)
			p.MaxMs = max(p.MaxMs, ms)
			if m[1] == "explicada" {
				got++
			}
		}
		p.Explained = append(p.Explained, got)
		if xerr != nil || code != 0 || len(lines) != len(res.Proposals) {
			r.no("P5", fmt.Sprintf("%s dia %d: explica codi %d, %d línies per %d propostes", name, i+1, code, len(lines), len(res.Proposals)))
		}
		// The view still gives every finding.
		code, out, xerr = r.xenRun("", "vista", "--data", data, "--xen", r.id, "--day", strconv.Itoa(day))
		var v struct {
			Findings []json.RawMessage `json:"troballes"`
		}
		if xerr != nil || code != 0 || json.Unmarshal([]byte(out), &v) != nil || len(v.Findings) != len(res.Proposals) {
			r.no("P5", fmt.Sprintf("%s dia %d: la vista no dona totes les troballes", name, i+1))
		}
		// The same answers between cycles, so the criteria move.
		if i < recordDays-1 {
			for k, pr := range res.Proposals {
				if aerr := app.RespondreV2(j, fixed.Clock(day), r.id, pr.Seq, answers[k%len(answers)]); aerr != nil {
					j.Close()
					return p, errors.New(name + ": una resposta no es desa")
				}
			}
		}
		j.Close()
		s, _, serr := r.snapshot(data)
		if serr != nil {
			return p, serr
		}
		r.snaps[name] = append(r.snaps[name], s)
		p.Hashes = append(p.Hashes, s.hash)
		p.Final = s.hash
		fmt.Fprintf(r.out, "%s dia %d: %d propostes, %d explicacions\n", name, i+1, len(res.Proposals), got)
	}
	drop(false)
	// P5 as doc 28 writes it: no explanation waits more than 20 s. It is the
	// time xen-run measured around each one, whatever --espera says.
	if p.MaxMs > maxWait.Milliseconds() {
		r.no("P5", fmt.Sprintf("%s: una explicació ha esperat %d ms", name, p.MaxMs))
	}
	return p, r.check(name, data)
}

// first keeps what the copy is, from the first import.
func (r *runner) first(data string, s snap, raw []byte) error {
	t, _, err := projectes.Parse(raw, nil)
	if err != nil {
		return errors.New("la còpia no és un registre v2")
	}
	r.origRaw, r.orig, r.origObs = raw, t, map[string]string{}
	for _, name := range s.obs {
		b, err := os.ReadFile(filepath.Join(data, r.id, "obs", name))
		if err != nil {
			return err
		}
		r.origObs[name] = sum(b)
	}
	// Trap 2: the days start the day after the last one of the copy.
	last := 0
	for _, e := range t.Events {
		last = max(last, e.Day)
	}
	if last == 0 {
		last = projectes.Day(time.Now().UTC().Format(time.RFC3339)) - 1
	}
	r.start = last + 1
	var repos []string
	for _, s := range t.Sources {
		repos = append(repos, strings.TrimPrefix(s, "github:"))
	}
	for i := 0; i < recordDays; i++ {
		rec, err := Recording(repos, r.start, i)
		if err != nil {
			return err
		}
		if r.recs[i], err = encodeRecording(rec); err != nil {
			return err
		}
		// Trap 3: every pass reads these same files.
		if err := writeNew(filepath.Join(r.c.work, "gravacio-"+strconv.Itoa(i+1)+".json"), r.recs[i]); err != nil {
			return err
		}
		r.rep.Days = append(r.rep.Days, projectes.Date(r.start + i)[:10])
		r.rep.Recordings = append(r.rep.Recordings, sum(r.recs[i]))
	}
	return nil
}

// check does the checks of one finished pass: P0 (three new cycles), P1,
// P2, P4, and keeps what P3 and P6 need.
func (r *runner) check(name, data string) error {
	_, raw, err := r.snapshot(data)
	if err != nil {
		return err
	}
	t, _, err := projectes.Parse(raw, nil)
	if err != nil {
		r.no("P2", name+": el registre final no es pot llegir")
		return nil
	}
	head := func(t projectes.Trajectory) projectes.Trajectory { t.Events = nil; return t }
	if !reflect.DeepEqual(head(t), head(r.orig)) {
		r.no("P1", name+": la capçalera ha canviat")
	}
	n := len(r.orig.Events)
	if len(t.Events) < n || !reflect.DeepEqual(t.Events[:n], r.orig.Events) {
		r.no("P2", name+": els esdeveniments de la còpia no són el prefix")
		return nil
	}
	for file, want := range r.origObs {
		b, err := os.ReadFile(filepath.Join(data, r.id, "obs", file))
		if err != nil || sum(b) != want {
			r.no("P2", name+": un fitxer obs/ de la còpia ha canviat o no hi és")
			break
		}
	}
	cycles, failures := 0, 0
	for _, e := range t.Events[n:] {
		switch e.Kind {
		case projectes.KindMode:
			cycles++
		case projectes.KindFailure:
			failures++
		}
	}
	if cycles != recordDays || failures != 0 {
		r.no("P0", fmt.Sprintf("%s: %d cicles nous, %d font_fallida", name, cycles, failures))
	}
	// What the pass added: the new events and the new nodes.
	delta, _ := json.Marshal(t.Events[n:])
	es, _ := os.ReadDir(filepath.Join(data, r.id, "obs"))
	for _, e := range es {
		if _, old := r.origObs[e.Name()]; !old {
			b, _ := os.ReadFile(filepath.Join(data, r.id, "obs", e.Name()))
			delta = append(delta, b...)
		}
	}
	r.deltas[name] = delta
	// The explanations kept: for P6, and they must be valid plain text.
	xs, _ := filepath.Glob(filepath.Join(data, r.id, "explicacions", "*.json"))
	for _, x := range xs {
		var doc struct {
			List []struct {
				Text string `json:"text"`
			} `json:"explicacions"`
		}
		b, _ := os.ReadFile(x)
		if json.Unmarshal(b, &doc) != nil {
			r.no("P6", name+": un fitxer d'explicacions no es pot llegir")
			continue
		}
		for _, e := range doc.List {
			if _, err := model.Valida(e.Text); err != nil {
				r.no("P6", name+": s'ha desat una explicació que no és text pla vàlid")
			}
			r.stored[name] = append(r.stored[name], e.Text)
		}
	}
	// P4: verify with no network at all.
	args := append(slices.Clone(r.c.isolate[1:]), r.c.xenRun, "verify", "--data", data, "--xen", r.id)
	if code, _, err := exec1(nil, "", r.c.isolate[0], args...); err != nil || code != 0 {
		r.no("P4", fmt.Sprintf("%s: verify sense xarxa acaba amb codi %d", name, code))
	}
	// P6: the blocks of the .9x of R1 are those of R0.
	if name == "R0" || name == "R1" {
		out := filepath.Join(r.c.work, name+".9x")
		code, _, err := r.xenRun(r.c.pass+"\n", "exporta", "--data", data, "--xen", r.id, "--out", out)
		b, rerr := os.ReadFile(out)
		if err != nil || code != 0 || rerr != nil {
			r.no("P6", name+": no es pot exportar")
			return nil
		}
		f, err := ninex.Open(b, r.c.pass)
		if err != nil {
			r.no("P6", name+": la .9x exportada no s'obre")
			return nil
		}
		r.blocks[name] = f.Blocks
	}
	return nil
}

// windows is the set of every piece of n bytes of b.
func windows(b []byte, n int) map[string]bool {
	out := map[string]bool{}
	for i := 0; i+n <= len(b); i++ {
		out[string(b[i:i+n])] = true
	}
	return out
}

const trace = 20 // bytes of a fragment of an answer (doc 28 §4, P6)

func prova(c config, out io.Writer) (*Report, error) {
	rep := &Report{Version: 1, Test: "prova-1-model", Recording: "sintetica", Fake: c.fake, OS: runtime.GOOS, Arch: runtime.GOARCH,
		Start: utc(), Binaries: map[string]string{}, Hostile: map[string]int{}, Controls: map[string]bool{},
		Criteria: map[string]string{}, Reasons: map[string][]string{}, Changes: []Change{}, Kills: []Change{}}
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			if s.Key == "vcs.revision" {
				rep.Commit = s.Value
			}
			if s.Key == "vcs.modified" && s.Value == "true" {
				rep.Commit += "+modificat"
			}
		}
	}
	self, _ := os.Executable()
	for name, file := range map[string]string{"xen-run": c.xenRun, "xen-explica": c.xenExplica, "xen-prova-model": self} {
		b, err := os.ReadFile(file)
		if err != nil {
			return nil, errors.New("no es pot llegir el binari " + name)
		}
		rep.Binaries[name] = sum(b)
	}
	if es, err := os.ReadDir(c.work); err != nil || len(es) != 0 {
		return nil, errors.New("--treball ha de ser una carpeta buida")
	}
	if err := os.Mkdir(filepath.Join(c.work, "s"), 0o700); err != nil {
		return nil, err
	}
	if len([]rune(c.pass)) < ninex.MinPass {
		return nil, errors.New("la frase és massa curta")
	}
	// The isolation must work before anything is concluded from it.
	args := append(slices.Clone(c.isolate[1:]), c.xenRun)
	if code, _, err := exec1(nil, "", c.isolate[0], args...); err != nil || code != 2 {
		return nil, errors.New("l'ordre de --aillat no pot executar xen-run")
	}
	r := &runner{c: c, rep: rep, out: out, snaps: map[string][]snap{}, deltas: map[string][]byte{}, stored: map[string][]string{},
		calls: map[string][]call{}, blocks: map[string]map[string][]byte{}, reasons: rep.Reasons, ok: map[string]bool{}}
	for _, p := range criteria {
		r.ok[p] = true
	}
	var err error
	if c.fake {
		if r.good, err = newFake(false, c.wait); err != nil {
			return nil, err
		}
		defer r.good.stop()
	}
	if r.evil, err = newFake(true, c.wait+5*time.Second); err != nil {
		return nil, err
	}
	defer r.evil.stop()
	// P9: the real Xen, before.
	var before string
	if len(c.real) > 0 {
		code, o, err := exec1(nil, "", c.real[0], c.real[1:]...)
		if err != nil || code != 0 {
			return nil, errors.New("l'ordre de --real no verifica el Xen de veritat")
		}
		before = o
	}
	for _, pl := range plans {
		p, err := r.pass(pl.name, pl.days, false)
		if err != nil {
			return nil, err
		}
		p.Model = pl.label
		rep.Passes = append(rep.Passes, p)
	}
	// P3: the same register after each day.
	for _, pl := range plans[1:] {
		for d := 0; d < recordDays; d++ {
			if d >= len(r.snaps[pl.name]) || !r.snaps[pl.name][d].equal(r.snaps["R0"][d]) {
				r.no("P3", fmt.Sprintf("%s dia %d: el registre no és el de R0", pl.name, d+1))
			}
		}
	}
	// P7: the comparison must know how to say no.
	if _, err := r.pass("RN", [recordDays]step{}, true); err != nil {
		return nil, err
	}
	rep.Controls["reordena_propostes"] = !r.snaps["RN"][0].equal(r.snaps["R0"][0])
	flipped := slices.Clone(r.origRaw)
	flipped[len(flipped)/2] ^= 1
	last := r.snaps["R0"][recordDays-1]
	rep.Controls["un_byte_canviat"] = !(snap{hash: sum(flipped), obs: last.obs}).equal(snap{hash: sum(r.origRaw), obs: last.obs})
	for k, v := range rep.Controls {
		if !v {
			r.no("P7", "el control "+k+" no fa fallar la comparació")
		}
	}
	// P0: the models answered where they had to.
	good := func(pass, provider string) int {
		n := 0
		for _, c := range r.calls[pass] {
			if c.ok && c.provider == provider {
				n++
			}
		}
		return n
	}
	for _, w := range []struct{ pass, provider string }{{"R1", "anthropic"}, {"R2", "mistral"}, {"R3", "anthropic"}, {"R3", "mistral"}, {"R4", "anthropic"}} {
		if good(w.pass, w.provider) < 1 {
			r.no("P0", w.pass+": cap explicació bona de "+w.provider)
		}
	}
	texts, served, bad := r.evil.snapshot()
	rep.Hostile = served
	for _, h := range hostile {
		if served[h] < 1 {
			r.no("P0", "R5: el comportament hostil "+h+" no s'ha arribat a servir")
		}
	}
	if r.good != nil {
		t, _, b := r.good.snapshot()
		texts, bad = append(texts, t...), bad+b
	}
	if bad != 0 {
		r.no("P0", fmt.Sprintf("%d peticions als proveïdors falsos no eren les del port", bad))
	}
	// P6: no trace of a provider, a model or an answer in what a pass added.
	names := []string{"anthropic", "mistral", strings.ToLower(c.modelA), strings.ToLower(c.modelM)}
	for _, cs := range r.calls {
		for _, c := range cs {
			if len(c.model) >= 4 {
				names = append(names, strings.ToLower(c.model))
			}
		}
	}
	for _, ts := range r.stored {
		texts = append(texts, ts...)
	}
	clean := windows(r.deltas["R0"], trace) // R0 never had a model: what is in it is not a trace
	for _, pl := range plans {
		d := r.deltas[pl.name]
		low := bytes.ToLower(d)
		for _, n := range names {
			if bytes.Contains(low, []byte(n)) {
				r.no("P6", pl.name+": hi ha el nom d'un proveïdor o d'un model")
				break
			}
		}
		if pl.name == "R0" {
			continue
		}
		have := windows(d, trace)
	scan:
		for _, t := range texts {
			b := []byte(t)
			for i := 0; i+trace <= min(len(b), 4096); i++ {
				if w := string(b[i : i+trace]); have[w] && !clean[w] {
					r.no("P6", pl.name+": hi ha un fragment d'una resposta")
					break scan
				}
			}
		}
	}
	if b0, b1 := r.blocks["R0"], r.blocks["R1"]; b0 == nil || b1 == nil || !reflect.DeepEqual(b0, b1) {
		r.no("P6", "els blocs de la .9x de R1 no són els de R0")
	}
	// P9: the real Xen, after.
	if len(c.real) > 0 {
		code, o, err := exec1(nil, "", c.real[0], c.real[1:]...)
		if err != nil || code != 0 || o != before {
			r.no("P9", "el Xen de veritat no verifica igual abans i després")
		}
	}
	// The providers, from what the proxy saw.
	stats := map[string]*Provider{}
	total := map[string]int64{}
	for _, cs := range r.calls {
		for _, c := range cs {
			p := stats[c.provider]
			if p == nil {
				p = &Provider{Name: c.provider}
				stats[c.provider] = p
			}
			if c.ok {
				p.Good++
				total[c.provider] += c.ms
				if c.model != "" {
					p.Model = c.model
				}
			} else {
				p.Failed++
			}
		}
	}
	for _, name := range []string{"cap", "anthropic", "mistral", "hostil"} {
		if p := stats[name]; p != nil {
			if p.Good > 0 {
				p.MeanMs = total[name] / int64(p.Good)
			}
			rep.Providers = append(rep.Providers, *p)
		}
	}
	for _, p := range criteria {
		rep.Criteria[p] = map[bool]string{true: "si", false: "no"}[r.ok[p]]
	}
	rep.Criteria["P8"] = "no_avaluat" // arch_test, in the CI of the commit
	if len(c.real) == 0 {
		rep.Criteria["P9"] = "no_avaluat"
	}
	rep.Result = "passa"
	for _, p := range criteria[1:] {
		if rep.Criteria[p] == "no" {
			rep.Result = "falla"
		}
	}
	if rep.Criteria["P0"] == "no" {
		rep.Result = "invalida" // doc 28 §4: invalid, not passed, whatever the rest says
	}
	rep.End = utc()
	return rep, nil
}

// served is a recording as a source that only serves it.
func served(rec font.Recording) font.Font {
	w := world{}
	for _, e := range rec.Entries {
		w[e.Key] = e.Resp
	}
	return w
}
