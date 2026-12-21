package projectes

import (
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The translation of GitHub's answers into nodes (doc 26 §1.2). It is pure:
// it gets the body of a response and keeps only what the node allows. The
// body of an issue is read here only to extract Paths and the Marker and is
// then dropped; comments, patches, authors and e-mails are never decoded
// (the structs below have no field for them), so nothing of them reaches a
// node, its hash, the journal or the model.

// ErrResponse means a response is not what the route returns.
var ErrResponse = errors.New("projectes: unexpected response")

// Day returns the UTC day number (days since 1970-01-01) of an RFC 3339
// time as GitHub writes it ("2026-12-20T10:00:00Z"), or −1.
func Day(ts string) int {
	if len(ts) < 10 || ts[4] != '-' || ts[7] != '-' {
		return -1
	}
	y, e1 := strconv.Atoi(ts[0:4])
	m, e2 := strconv.Atoi(ts[5:7])
	d, e3 := strconv.Atoi(ts[8:10])
	if e1 != nil || e2 != nil || e3 != nil || m < 1 || m > 12 || d < 1 || d > 31 || y < 1970 {
		return -1
	}
	// Days from civil (H. Hinnant).
	if m <= 2 {
		y--
	}
	era := y / 400
	yoe := y - era*400
	mp := (m + 9) % 12
	doy := (153*mp+2)/5 + d - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	day := era*146097 + doe - 719468
	if Date(day)[:10] != ts[:10] {
		return -1 // 30 February and the like
	}
	return day
}

// Date returns the RFC 3339 midnight of a UTC day, for the since parameter.
func Date(day int) string {
	z := day + 719468
	era := z / 146097
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y := yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	d := doy - (153*mp+2)/5 + 1
	m := mp + 3
	if m > 12 {
		m -= 12
	}
	if m <= 2 {
		y++
	}
	return pad(y, 4) + "-" + pad(m, 2) + "-" + pad(d, 2) + "T00:00:00Z"
}

func pad(v, n int) string {
	s := strconv.Itoa(v)
	return strings.Repeat("0", max(0, n-len(s))) + s
}

// Title makes a title the journal may keep: control and format characters
// become spaces, and it is cut at 255 bytes on a character boundary.
func Title(s string) string {
	s = strings.ToValidUTF8(s, "\uFFFD")
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, s)
	for len(s) > maxTitle {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	return s
}

func dayOf(ts string) int { return max(Day(ts), 0) }

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func decode(body []byte, v any) error {
	if json.Unmarshal(body, v) != nil {
		return ErrResponse
	}
	return nil
}

// Repo translates GET /repos/{o}/{r}. It also returns the default branch,
// which the cycle needs for the runs and which no node keeps.
func Repo(repoID string, day int, rev string, body []byte) (Node, string, error) {
	var r struct {
		FullName      string `json:"full_name"`
		DefaultBranch string `json:"default_branch"`
		OpenIssues    int    `json:"open_issues_count"`
	}
	if err := decode(body, &r); err != nil || RepoID(splitFull(r.FullName)) != repoID {
		return Node{}, "", ErrResponse
	}
	n := Node{ID: repoID, Kind: NodeRepo, Rev: Title(rev), Day: day, Title: strings.TrimPrefix(repoID, "gh:"),
		Attrs: map[string]int{"default_branch_ok": bit(r.DefaultBranch != ""), "open_issues": max(r.OpenIssues, 0)}}
	return n, r.DefaultBranch, ValidateNode(n)
}

func splitFull(full string) (string, string) {
	o, r, _ := strings.Cut(full, "/")
	return o, r
}

type runJSON struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	HeadBranch string `json:"head_branch"`
	HeadSHA    string `json:"head_sha"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	WorkflowID int64  `json:"workflow_id"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

func runNode(repoID, defaultBranch string, day int, x runJSON) Node {
	n := Node{ID: repoID + "/run/" + strconv.FormatInt(x.ID, 10), Kind: NodeRun, Rev: Title(x.UpdatedAt), Day: day, Title: Title(x.Name),
		Attrs: map[string]int{"default_branch": bit(defaultBranch != "" && x.HeadBranch == defaultBranch),
			"created_day": dayOf(x.CreatedAt), "workflow": int(min(max(x.WorkflowID, 0), maxAttr))}}
	if x.Status == "completed" {
		switch x.Conclusion {
		case "success":
			n.Attrs["conclusion"] = 0
		case "failure", "timed_out", "startup_failure":
			n.Attrs["conclusion"] = 1
		case "cancelled":
			n.Attrs["conclusion"] = 2
		default:
			n.Attrs["conclusion"] = 3
		}
	}
	return n
}

// Runs translates GET /repos/{o}/{r}/actions/runs.
func Runs(repoID, defaultBranch string, day int, body []byte) ([]Node, error) {
	var r struct {
		Runs []runJSON `json:"workflow_runs"`
	}
	if err := decode(body, &r); err != nil {
		return nil, err
	}
	var out []Node
	for _, x := range r.Runs {
		out = append(out, runNode(repoID, defaultBranch, day, x))
	}
	return valid(out)
}

// RunCommit reads GET /repos/{o}/{r}/actions/runs/{n} for the agenda: the
// SHA of the commit the run checked, if it is run id. Nothing else is kept.
func RunCommit(runID string, body []byte) (string, error) {
	var x runJSON
	if err := decode(body, &x); err != nil || runID != RepoOf(runID)+"/run/"+strconv.FormatInt(x.ID, 10) || !shaRe.MatchString(x.HeadSHA) {
		return "", ErrResponse
	}
	return x.HeadSHA, nil
}

// PullFiles translates GET /repos/{o}/{r}/pulls/{n}/files for the agenda:
// the names of the files, never their patch.
func PullFiles(body []byte) ([]string, error) {
	var fs []struct {
		Filename string `json:"filename"`
	}
	if err := decode(body, &fs); err != nil {
		return nil, err
	}
	var out []string
	for _, f := range fs {
		if ValidPath(f.Filename) {
			out = append(out, f.Filename)
		}
	}
	return sortedCap(out, maxPaths), nil
}

type commitJSON struct {
	SHA    string `json:"sha"`
	Commit struct {
		Committer struct {
			Date string `json:"date"`
		} `json:"committer"`
	} `json:"commit"`
	Files []struct {
		Filename string `json:"filename"`
	} `json:"files"` // the patch of each file is not decoded
}

var shaRe = regexp.MustCompile(`^[0-9a-f]{40}$`)

func commitNode(repoID string, day int, c commitJSON, withFiles bool) (Node, error) {
	if !shaRe.MatchString(c.SHA) {
		return Node{}, ErrResponse
	}
	n := Node{ID: repoID + "/commit/" + c.SHA[:12], Kind: NodeCommit, Rev: c.SHA, Day: day,
		Attrs: map[string]int{"day": dayOf(c.Commit.Committer.Date), "default_branch": 1}}
	if withFiles {
		for _, f := range c.Files {
			if ValidPath(f.Filename) {
				n.Paths = append(n.Paths, f.Filename)
			}
		}
		n.Paths = sortedCap(n.Paths, maxPaths)
	}
	return n, ValidateNode(n)
}

// Commits translates GET /repos/{o}/{r}/commits (the default branch) and
// returns the SHAs in the order GitHub gave them (newest first).
func Commits(repoID string, day int, body []byte) ([]Node, []string, error) {
	var cs []commitJSON
	if err := decode(body, &cs); err != nil {
		return nil, nil, err
	}
	var out []Node
	var shas []string
	for _, c := range cs {
		n, err := commitNode(repoID, day, c, false)
		if err != nil {
			return nil, nil, err
		}
		out, shas = append(out, n), append(shas, c.SHA)
	}
	return out, shas, nil
}

// Commit translates GET /repos/{o}/{r}/commits/{sha}: the files it touches.
func Commit(repoID string, day int, body []byte) (Node, error) {
	var c commitJSON
	if err := decode(body, &c); err != nil {
		return Node{}, err
	}
	return commitNode(repoID, day, c, true)
}

// Pulls translates GET /repos/{o}/{r}/pulls.
func Pulls(repoID string, day int, body []byte) ([]Node, error) {
	var ps []struct {
		Number    int64  `json:"number"`
		Title     string `json:"title"`
		State     string `json:"state"`
		Draft     bool   `json:"draft"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	}
	if err := decode(body, &ps); err != nil {
		return nil, err
	}
	var out []Node
	for _, p := range ps {
		out = append(out, Node{ID: repoID + "/pr/" + strconv.FormatInt(p.Number, 10), Kind: NodePR, Rev: Title(p.UpdatedAt), Day: day, Title: Title(p.Title),
			Attrs: map[string]int{"open": bit(p.State == "open"), "draft": bit(p.Draft),
				"created_day": dayOf(p.CreatedAt), "updated_day": dayOf(p.UpdatedAt)}})
	}
	return valid(out)
}

var (
	// pathToken finds what looks like a path in an issue: segments of
	// [A-Za-z0-9_.-] joined by "/", or a file name with an extension.
	pathToken = regexp.MustCompile(`[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)+|[A-Za-z0-9_-]+\.[A-Za-z0-9]{1,10}`)
	// markerLine is the fixed last line the app writes in a proposed issue (§1.4).
	markerLine = regexp.MustCompile(`^xen-proposta: ([0-9a-f]{12})$`)
)

const maxScan = 64 << 10 // bytes of an issue looked at for paths and the marker

// Issues translates GET /repos/{o}/{r}/issues. PRs (which this route also
// lists) are skipped. Paths keeps only the cited paths that are in known
// (files of the repo the cycle has seen): a path in an issue is untrusted text
// and cannot name anything else (BUILDER169). Marker is the xen-proposta line.
func Issues(repoID string, day int, known []string, body []byte) ([]Node, error) {
	var is []struct {
		Number      int64           `json:"number"`
		Title       string          `json:"title"`
		Body        string          `json:"body"`
		State       string          `json:"state"`
		Comments    int             `json:"comments"`
		CreatedAt   string          `json:"created_at"`
		UpdatedAt   string          `json:"updated_at"`
		PullRequest json.RawMessage `json:"pull_request"`
	}
	if err := decode(body, &is); err != nil {
		return nil, err
	}
	var out []Node
	for _, x := range is {
		if x.PullRequest != nil {
			continue
		}
		text := x.Title + "\n" + x.Body
		if len(text) > maxScan {
			text = text[:maxScan]
		}
		n := Node{ID: repoID + "/issue/" + strconv.FormatInt(x.Number, 10), Kind: NodeIssue, Rev: Title(x.UpdatedAt), Day: day, Title: Title(x.Title),
			Attrs: map[string]int{"open": bit(x.State == "open"), "created_day": dayOf(x.CreatedAt),
				"updated_day": dayOf(x.UpdatedAt), "comments": min(max(x.Comments, 0), maxAttr)}}
		for _, p := range pathToken.FindAllString(text, -1) {
			p = strings.Trim(p, ".")
			if slices.Contains(known, p) && ValidPath(p) {
				n.Paths = append(n.Paths, p)
			}
		}
		n.Paths = sortedCap(n.Paths, maxIssuePaths)
		n.Marker = marker(x.Body)
		out = append(out, n)
	}
	return valid(out)
}

// marker returns the xen-proposta marker of an issue body: only its last
// non-empty line, exactly as the app writes it (BUILDER170). A marker quoted
// anywhere else in the body does not count.
func marker(body string) string {
	body = strings.TrimRight(body, " \t\r\n")
	line := body[strings.LastIndexByte(body, '\n')+1:]
	if m := markerLine.FindStringSubmatch(strings.TrimRight(line, " \t\r")); m != nil {
		return m[1]
	}
	return ""
}

// Alerts translates GET /repos/{o}/{r}/dependabot/alerts.
func Alerts(repoID string, day int, body []byte) ([]Node, error) {
	var as []struct {
		Number    int64  `json:"number"`
		State     string `json:"state"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
		Advisory  struct {
			Severity string `json:"severity"`
		} `json:"security_advisory"`
		Vulnerability struct {
			Package struct {
				Name string `json:"name"`
			} `json:"package"`
		} `json:"security_vulnerability"`
	}
	if err := decode(body, &as); err != nil {
		return nil, err
	}
	sev := map[string]int{"low": 1, "medium": 2, "high": 3, "critical": 4}
	var out []Node
	for _, a := range as {
		out = append(out, Node{ID: repoID + "/alert/" + strconv.FormatInt(a.Number, 10), Kind: NodeAlert, Rev: Title(a.UpdatedAt), Day: day,
			Title: Title(a.Vulnerability.Package.Name),
			Attrs: map[string]int{"open": bit(a.State == "open"), "severity": sev[a.Advisory.Severity], "created_day": dayOf(a.CreatedAt)}})
	}
	return valid(out)
}

func sortedCap(ps []string, n int) []string {
	slices.Sort(ps)
	ps = slices.Compact(ps)
	if len(ps) > n {
		ps = ps[:n]
	}
	return ps
}

func valid(ns []Node) ([]Node, error) {
	for _, n := range ns {
		if err := ValidateNode(n); err != nil {
			return nil, ErrResponse
		}
	}
	return ns, nil
}
