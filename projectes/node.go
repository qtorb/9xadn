package projectes

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Limits of a node (doc 26 §1.2).
const (
	MaxNodeBytes  = 256 << 10
	maxRev        = 200
	maxTitle      = 255
	maxPath       = 255
	maxIssuePaths = 20
	maxPaths      = 50
	maxEdges      = 1000
	maxIn         = 1000
	maxAttr       = 1_000_000_000
)

// Kinds of node.
const (
	NodeRepo   = "repo"
	NodeIssue  = "issue"
	NodePR     = "pr"
	NodeRun    = "run"
	NodeAlert  = "alert"
	NodeCommit = "commit"
	NodeFile   = "file"
)

// Relations and their preference groups (CTO35).
var relGroup = map[string]string{
	"te_issue":    "feina",
	"te_pr":       "feina",
	"cita_fitxer": "feina",
	"te_execucio": "ci",
	"execucio_de": "ci",
	"te_alerta":   "dependencies",
	"te_commit":   "canvis",
	"toca_fitxer": "canvis",
}

// RelGroup returns the preference group of a relation, or "" if unknown.
func RelGroup(rel string) string { return relGroup[rel] }

// attrs is the closed list of attributes per kind (doc 26 §1.2). run carries
// workflow too: the CI detector groups runs by workflow without reading its
// name (BUILDER165).
var attrs = map[string][]string{
	NodeRepo:   {"default_branch_ok", "open_issues", "open_prs"},
	NodeIssue:  {"open", "created_day", "updated_day", "comments"},
	NodePR:     {"open", "draft", "created_day", "updated_day", "changed_files", "checks_failing"},
	NodeRun:    {"default_branch", "conclusion", "created_day", "workflow"},
	NodeAlert:  {"open", "severity", "created_day"},
	NodeCommit: {"day", "default_branch"},
	NodeFile:   {},
}

// Attrs returns the attribute names allowed for a kind.
func Attrs(kind string) []string { return slices.Clone(attrs[kind]) }

var (
	ownerRe  = `[a-z0-9](?:[a-z0-9-]{0,38})`
	repoRe   = `[a-z0-9._-]{1,100}`
	numRe    = `[1-9][0-9]{0,17}`
	repoIDRe = regexp.MustCompile(`^gh:(` + ownerRe + `)/(` + repoRe + `)$`)
	subIDRe  = regexp.MustCompile(`^gh:` + ownerRe + `/` + repoRe + `/(?:(issue|pr|run|alert)/` + numRe + `|(commit|file)/[0-9a-f]{12})$`)
	sourceRe = regexp.MustCompile(`^github:(` + ownerRe + `)/(` + repoRe + `)$`)
	hashRe   = regexp.MustCompile(`^[0-9a-f]{64}$`)
	markerRe = regexp.MustCompile(`^[0-9a-f]{12}$`)
)

// RepoID returns the node ID of a repository, lowercased.
func RepoID(owner, repo string) string {
	return "gh:" + strings.ToLower(owner) + "/" + strings.ToLower(repo)
}

// KindOf returns the kind an ID names, or "" if it is not a valid node ID.
func KindOf(id string) string {
	if repoIDRe.MatchString(id) && !strings.HasSuffix(id, "/.") && !strings.HasSuffix(id, "/..") {
		return NodeRepo
	}
	m := subIDRe.FindStringSubmatch(id)
	switch {
	case m == nil:
		return ""
	case m[1] != "":
		return m[1]
	default:
		return m[2]
	}
}

// RepoOf returns the repo ID a node ID belongs to.
func RepoOf(id string) string {
	if KindOf(id) == "" {
		return ""
	}
	parts := strings.SplitN(strings.TrimPrefix(id, "gh:"), "/", 3)
	return "gh:" + parts[0] + "/" + parts[1]
}

// SourceRepo returns the repo ID of a source "github:owner/repo", or "".
func SourceRepo(source string) string {
	m := sourceRe.FindStringSubmatch(source)
	if m == nil || m[2] == "." || m[2] == ".." {
		return ""
	}
	return "gh:" + m[1] + "/" + m[2]
}

// FileID is the node ID of a path of a repo: its SHA-256, 12 hex characters.
func FileID(repoID, path string) string {
	sum := sha256.Sum256([]byte(path))
	return repoID + "/file/" + hex.EncodeToString(sum[:])[:12]
}

// CleanText reports whether s can be a title or a path: valid UTF-8, no
// control or format characters (no bidirectional overrides), at most max
// bytes (BUILDER166).
func CleanText(s string, max int) bool {
	if len(s) > max || !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return false
		}
	}
	return true
}

// ValidPath reports whether p is a repository path the journal may keep.
func ValidPath(p string) bool {
	if p == "" || !CleanText(p, maxPath) || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") {
		return false
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}
	return true
}

// ValidateNode checks a node against the strict schema of §1.2.
func ValidateNode(n Node) error {
	bad := func(why string) error { return errors.New("invalid node " + n.ID + ": " + why) }
	kind := KindOf(n.ID)
	if kind == "" || kind != n.Kind {
		return bad("id or kind")
	}
	if !CleanText(n.Rev, maxRev) || n.Day < 0 || n.Day > maxDay || !CleanText(n.Title, maxTitle) {
		return bad("rev, day or title")
	}
	allowed := attrs[kind]
	if n.Attrs == nil {
		return bad("attributes missing")
	}
	for k, v := range n.Attrs {
		if !slices.Contains(allowed, k) || v < 0 || v > maxAttr {
			return bad("attribute " + k)
		}
	}
	limit := maxPaths
	switch kind {
	case NodeIssue:
		limit = maxIssuePaths
	case NodeCommit, NodePR:
	default:
		limit = 0
	}
	if len(n.Paths) > limit || !slices.IsSorted(n.Paths) || len(slices.Compact(slices.Clone(n.Paths))) != len(n.Paths) {
		return bad("paths")
	}
	for _, p := range n.Paths {
		if !ValidPath(p) {
			return bad("path")
		}
	}
	if n.Marker != "" && (kind != NodeIssue || !markerRe.MatchString(n.Marker)) {
		return bad("marker")
	}
	if len(n.Edges) > maxEdges || !slices.IsSortedFunc(n.Edges, cmpEdge) {
		return bad("edges")
	}
	for i, e := range n.Edges {
		if relGroup[e.Rel] == "" || KindOf(e.To) == "" || RepoOf(e.To) != RepoOf(n.ID) || (i > 0 && n.Edges[i-1] == e) {
			return bad("edge")
		}
	}
	if !n.Expanded && (len(n.In) > 0 || n.InDegree != 0) {
		return bad("incoming links without expansion")
	}
	if len(n.In) > maxIn || !slices.IsSorted(n.In) || n.InDegree < 0 || n.InDegree > maxAttr {
		return bad("incoming links")
	}
	for i, id := range n.In {
		if KindOf(id) == "" || (i > 0 && n.In[i-1] == id) {
			return bad("incoming link")
		}
	}
	return nil
}

func cmpEdge(a, b Edge) int {
	if c := strings.Compare(a.Rel, b.Rel); c != 0 {
		return c
	}
	return strings.Compare(a.To, b.To)
}

// SortEdges puts edges in canonical order, without repeats.
func SortEdges(es []Edge) []Edge {
	slices.SortFunc(es, cmpEdge)
	return slices.Compact(es)
}

// EncodeNode returns the canonical JSON of a node.
func EncodeNode(n Node) ([]byte, error) { return json.Marshal(n) }

// NodeHash is the hex SHA-256 of the canonical JSON of a node.
func NodeHash(n Node) string {
	raw, _ := EncodeNode(n)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// ParseNode decodes a node strictly: no unknown fields, valid, and in its
// canonical form.
func ParseNode(raw []byte) (Node, error) {
	if len(raw) > MaxNodeBytes {
		return Node{}, errors.New("node too large")
	}
	var n Node
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&n) != nil || d.Decode(new(any)) != io.EOF {
		return Node{}, errors.New("node: not strict JSON")
	}
	if err := ValidateNode(n); err != nil {
		return Node{}, err
	}
	if canon, _ := EncodeNode(n); !bytes.Equal(canon, raw) {
		return Node{}, errors.New("node: not canonical")
	}
	return n, nil
}
