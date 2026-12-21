// Command xen-gate is the decision step of the CI job seguretat (E11, doc 21
// §3, CTO32.3 with the threshold B, and §5.1, CTO32.5):
//
//	xen-gate npm FILE              npm audit --json: fails with a high or critical vulnerability
//	xen-gate go FILE               govulncheck -format json: fails with any vulnerability the code calls
//	xen-gate revisio LABELS [ACTION]  changed files on stdin (NUL or lines): fails if one is sensitive and LABELS lacks seguretat-revisada; ACTION synchronize ignores LABELS
//	xen-gate deps OLD NEW          two CycloneDX SBOMs: lists the new components (never fails)
//
// npm and go honour security/excepcions.json: an exception names the
// vulnerability, the reason, Albert's approval and a date range of at most
// 14 days; past it, the vulnerability fails again. Secrets have no exceptions
// (gitleaks runs on its own). Exit codes: 0 pass, 1 fail, 2 usage or bad input.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"
)

// Label is the label Albert puts on a PR after reading the CTO's security review.
const Label = "seguretat-revisada"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, time.Now().UTC(), "security"))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, now time.Time, dir string) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "xen-gate: usage: npm FILE | go FILE | revisio LABELS [ACTION] | deps OLD NEW")
		return 2
	}
	read := func(name string) ([]byte, bool) {
		b, err := readSmall(name)
		if err != nil {
			fmt.Fprintf(stderr, "xen-gate: cannot read %s\n", name)
			return nil, false
		}
		return b, true
	}
	switch {
	case args[0] == "npm" && len(args) == 2, args[0] == "go" && len(args) == 2:
		raw, ok := read(args[1])
		if !ok {
			return 2
		}
		ex, err := loadExceptions(dir+"/excepcions.json", now)
		if err != nil {
			fmt.Fprintln(stderr, "xen-gate:", err)
			return 2
		}
		var found []finding
		if args[0] == "npm" {
			found, err = npmFindings(raw)
		} else {
			found, err = goFindings(raw)
		}
		if err != nil {
			fmt.Fprintln(stderr, "xen-gate:", err)
			return 2
		}
		return judge(found, ex, stdout)
	case args[0] == "revisio" && (len(args) == 2 || len(args) == 3):
		raw, ok := read(dir + "/camins-sensibles.txt")
		if !ok {
			return 2
		}
		files, err := paths(stdin)
		if err != nil {
			fmt.Fprintln(stderr, "xen-gate:", err)
			return 2
		}
		labels := strings.Split(args[1], ",")
		if len(args) == 3 && args[2] == "synchronize" {
			labels = nil // a new commit is not reviewed yet: the label does not count
		}
		return revisio(prefixes(raw), files, labels, stdout)
	case args[0] == "deps" && len(args) == 3:
		old, ok1 := read(args[1])
		cur, ok2 := read(args[2])
		if !ok1 || !ok2 {
			return 2
		}
		added, err := newComponents(old, cur)
		if err != nil {
			fmt.Fprintln(stderr, "xen-gate:", err)
			return 2
		}
		if len(added) == 0 {
			fmt.Fprintln(stdout, "Cap dependència nova.")
		} else {
			fmt.Fprintf(stdout, "Dependències noves (%d), cal revisar-les (doc 21 §2.3):\n", len(added))
			for _, a := range added {
				fmt.Fprintln(stdout, "- "+a)
			}
		}
		return 0
	}
	fmt.Fprintln(stderr, "xen-gate: usage")
	return 2
}

// maxInput bounds the list of changed paths on stdin.
const maxInput = 16 << 20

func readSmall(name string) ([]byte, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 64<<20+1))
	if err != nil || len(b) > 64<<20 {
		return nil, errors.New("too large")
	}
	return b, nil
}

// finding is one vulnerability: its identifiers (any of them may be
// excepted), what it touches and whether it blocks.
type finding struct {
	IDs    []string
	What   string
	Blocks bool
}

type exception struct {
	ID, Motiu, Des, Caduca, Aprovacio string
}

// loadExceptions reads the file strictly and keeps the exceptions in force
// today. A malformed one, or one longer than 14 days, is an error.
func loadExceptions(name string, now time.Time) (map[string]exception, error) {
	raw, err := readSmall(name)
	if err != nil {
		return nil, errors.New("cannot read " + name)
	}
	var f struct {
		Versio     int
		Excepcions []exception
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&f) != nil || f.Versio != 1 || f.Excepcions == nil {
		return nil, errors.New(name + " is not a list of exceptions v1")
	}
	today := now.Format(time.DateOnly)
	out := map[string]exception{}
	for _, e := range f.Excepcions {
		from, err1 := time.Parse(time.DateOnly, e.Des)
		until, err2 := time.Parse(time.DateOnly, e.Caduca)
		if err1 != nil || err2 != nil || e.ID == "" || strings.TrimSpace(e.Motiu) == "" || strings.TrimSpace(e.Aprovacio) == "" ||
			until.Before(from) || until.Sub(from) > 14*24*time.Hour {
			return nil, fmt.Errorf("exception %q is malformed or longer than 14 days", e.ID)
		}
		if e.Des <= today && today <= e.Caduca {
			out[e.ID] = e
		}
	}
	return out, nil
}

func judge(found []finding, ex map[string]exception, w io.Writer) int {
	code := 0
	for _, f := range found {
		excepted := ""
		for _, id := range f.IDs {
			if e, ok := ex[id]; ok {
				excepted = id + " fins al " + e.Caduca
			}
		}
		switch {
		case !f.Blocks:
			fmt.Fprintf(w, "avís (30 dies): %s %s\n", strings.Join(f.IDs, " "), f.What)
		case excepted != "":
			fmt.Fprintf(w, "excepció: %s %s (%s)\n", strings.Join(f.IDs, " "), f.What, excepted)
		default:
			fmt.Fprintf(w, "FALLA: %s %s\n", strings.Join(f.IDs, " "), f.What)
			code = 1
		}
	}
	if code == 0 {
		fmt.Fprintln(w, "cap vulnerabilitat que bloquegi")
	}
	return code
}

// npmFindings reads npm audit --json (report v2): high and critical block.
func npmFindings(raw []byte) ([]finding, error) {
	var r struct {
		AuditReportVersion int
		Vulnerabilities    map[string]struct {
			Severity string
			Via      []json.RawMessage
		}
	}
	if json.Unmarshal(raw, &r) != nil || r.AuditReportVersion != 2 || r.Vulnerabilities == nil {
		return nil, errors.New("not an npm audit report v2")
	}
	var out []finding
	for name, v := range r.Vulnerabilities {
		f := finding{IDs: []string{name}, What: "npm " + name + " (" + v.Severity + ")", Blocks: v.Severity == "high" || v.Severity == "critical"}
		for _, via := range v.Via {
			var adv struct{ URL string }
			if json.Unmarshal(via, &adv) == nil && adv.URL != "" {
				f.IDs = append(f.IDs, adv.URL[strings.LastIndex(adv.URL, "/")+1:])
			}
		}
		out = append(out, f)
	}
	slices.SortFunc(out, func(a, b finding) int { return strings.Compare(a.What, b.What) })
	return out, nil
}

// goFindings reads govulncheck -format json: a finding whose trace reaches a
// function is called by the code and blocks; one only in a module or package
// is a notice.
func goFindings(raw []byte) ([]finding, error) {
	d := json.NewDecoder(bytes.NewReader(raw))
	seen := map[string]*finding{}
	var order []string
	config := false
	for {
		var m struct {
			Config  *json.RawMessage
			Finding *struct {
				OSV   string
				Trace []struct{ Module, Package, Function string }
			}
		}
		if err := d.Decode(&m); err == io.EOF {
			break
		} else if err != nil {
			return nil, errors.New("not a govulncheck JSON stream")
		}
		if m.Config != nil {
			config = true
		}
		if m.Finding == nil || m.Finding.OSV == "" {
			continue
		}
		called := len(m.Finding.Trace) > 0 && m.Finding.Trace[0].Function != ""
		f, ok := seen[m.Finding.OSV]
		if !ok {
			what := ""
			if len(m.Finding.Trace) > 0 {
				what = m.Finding.Trace[0].Module
			}
			f = &finding{IDs: []string{m.Finding.OSV}, What: "go " + what}
			seen[m.Finding.OSV] = f
			order = append(order, m.Finding.OSV)
		}
		f.Blocks = f.Blocks || called
	}
	if !config {
		return nil, errors.New("not a govulncheck JSON stream (no config)")
	}
	slices.Sort(order)
	out := make([]finding, 0, len(order))
	for _, id := range order {
		f := *seen[id]
		if f.Blocks {
			f.What += " (cridada pel codi)"
		}
		out = append(out, f)
	}
	return out, nil
}

// paths reads the changed paths: separated by NUL (git diff -z, or the
// GitHub API through jq) or, without any NUL, one per line. A path quoted by
// git (core.quotePath) is refused: it would hide its real prefix.
func paths(r io.Reader) ([]string, error) {
	raw, err := io.ReadAll(io.LimitReader(r, maxInput+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxInput {
		return nil, errors.New("too many changed paths")
	}
	sep := "\n"
	if strings.Contains(string(raw), "\x00") {
		sep = "\x00"
	}
	var out []string
	for _, p := range strings.Split(string(raw), sep) {
		if sep == "\n" {
			p = strings.TrimSpace(p)
		}
		if p == "" {
			continue
		}
		if strings.HasPrefix(p, `"`) {
			return nil, errors.New("a quoted path: use git diff -z or core.quotePath=false")
		}
		out = append(out, p)
	}
	return out, nil
}

func prefixes(raw []byte) []string {
	var out []string
	for _, l := range strings.Split(string(raw), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return out
}

func revisio(sensitive, files, labels []string, w io.Writer) int {
	var hit []string
	for _, f := range files {
		for _, p := range sensitive {
			if f == p || strings.HasPrefix(f, p) {
				hit = append(hit, f)
				break
			}
		}
	}
	if len(hit) == 0 {
		fmt.Fprintln(w, "La PR no toca cap camí sensible.")
		return 0
	}
	fmt.Fprintf(w, "La PR toca %d camins sensibles:\n", len(hit))
	for _, h := range hit {
		fmt.Fprintln(w, "- "+h)
	}
	if slices.Contains(labels, Label) {
		fmt.Fprintln(w, "Té l'etiqueta "+Label+".")
		return 0
	}
	fmt.Fprintln(w, "Falta la revisió de seguretat del CTO i l'etiqueta "+Label+", que posa Albert.")
	return 1
}

// newComponents lists the components (purl, or name@version) in cur that are
// not in old.
func newComponents(old, cur []byte) ([]string, error) {
	set := func(raw []byte) (map[string]bool, error) {
		var b struct {
			BomFormat  string
			Components []struct{ Name, Version, Purl string }
		}
		if json.Unmarshal(raw, &b) != nil || b.BomFormat != "CycloneDX" {
			return nil, errors.New("not a CycloneDX SBOM")
		}
		m := map[string]bool{}
		for _, c := range b.Components {
			k := c.Purl
			if k == "" {
				k = c.Name + "@" + c.Version
			}
			m[k] = true
		}
		return m, nil
	}
	a, err := set(old)
	if err != nil {
		return nil, err
	}
	b, err := set(cur)
	if err != nil {
		return nil, err
	}
	var out []string
	for k := range b {
		if !a[k] {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out, nil
}
