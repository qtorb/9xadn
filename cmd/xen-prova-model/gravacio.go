//go:build unix

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
)

// The SYNTHETIC recording of the test (doc 28 §2.5, CTO69): a small invented
// world for the repositories given, on three consecutive days. Nothing in it
// was read from a source: every number, hash and path is made here.
//
// It avoids the traps of doc 28 §1:
//
//   - Findings for sure. Every day each repository gets one new critical
//     alert, one new issue that cites a file a new commit changed and one new
//     stalled PR, besides a CI that is red from the first day. A cycle that
//     reads one repository (agenda) or all of them (llista) always has two
//     new proposals or more, whatever was answered the days before.
//   - Every read is there. The recording of a day answers every request a
//     cycle can make about this world with any DNA: the lists, and the detail
//     of every commit, run and PR of that day and of the days before.
//   - Nothing collides with a real repository: the numbers start at the day
//     ×100 (above two million), the hashes come from SHA-256 of a text that
//     says SINTÈTIC, and every path is under sintetic/prova-1/.

const (
	recordDays = 3
	etag       = `W/"sintetic"`
	branch     = "main"
	perPage    = "30" // projectes.RulesV1: one page of each list
	listDays   = 7    // commits and issues of the last N days
)

var errRepo = errors.New("gravacio: OWNER/REPO, lowercase, 1 to 20, no repeats")

type obj = map[string]any

func stamp(day int) string { return projectes.Date(day) + "T10:00:00Z" }

// sha is an invented commit hash.
func sha(repo string, day int, what string) string {
	sum := sha256.Sum256([]byte("SINTÈTIC prova-1 " + repo + " " + strconv.Itoa(day) + " " + what))
	return hex.EncodeToString(sum[:20])
}

func num(day, k int) int { return day*100 + k }

// world is a synthetic source: request key to answer.
type world map[string]font.Response

func (w world) Get(_ context.Context, q font.Request) (font.Response, error) {
	r, ok := w[q.Key()]
	if !ok {
		return font.Response{}, font.ErrNotRecorded
	}
	return r, nil
}

func (w world) put(q font.Request, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	w[q.Key()] = font.Response{Body: b, ETag: etag}
	return nil
}

func list(path string, kv ...string) font.Request {
	q := font.Request{Path: path}.With("per_page", perPage)
	for i := 0; i+1 < len(kv); i += 2 {
		q = q.With(kv[i], kv[i+1])
	}
	return q
}

// Recording makes the recording of day start+i (i from 0) for repos
// ("owner/repo"). It holds what the world is on that day: what the days
// from start to it added.
func Recording(repos []string, start, i int) (font.Recording, error) {
	if len(repos) == 0 || len(repos) > 20 || start < 30 || i < 0 || i >= recordDays {
		return font.Recording{}, errRepo
	}
	seen := map[string]bool{}
	w := world{}
	day := start + i
	since := projectes.Date(day - listDays)
	for _, repo := range repos {
		owner, name, ok := strings.Cut(repo, "/")
		if !ok || owner == "" || name == "" || strings.ContainsAny(repo, " ?&#%\\") || strings.Count(repo, "/") != 1 || repo != strings.ToLower(repo) || seen[repo] {
			return font.Recording{}, errRepo
		}
		seen[repo] = true
		base := "/repos/" + repo
		commit := func(s string, d int, paths ...string) obj {
			fs := []obj{}
			for _, p := range paths {
				fs = append(fs, obj{"filename": p, "patch": "SINTÈTIC: mai es desa"})
			}
			return obj{"sha": s, "commit": obj{"committer": obj{"date": stamp(d)}}, "files": fs}
		}
		// The CI: one workflow, green five days before the start and red since.
		green, red1, red2 := num(start, 91), num(start, 92), num(start, 93)
		runs := []obj{}
		run := func(id, d int, conclusion, head string) error {
			runs = append([]obj{{"id": id, "name": "ci", "head_branch": branch, "status": "completed", "conclusion": conclusion,
				"workflow_id": 7, "created_at": stamp(d), "updated_at": stamp(d)}}, runs...)
			if err := w.put(font.Request{Path: base + "/actions/runs/" + strconv.Itoa(id)}, obj{"id": id, "head_sha": head, "name": "ci"}); err != nil {
				return err
			}
			return w.put(font.Request{Path: base + "/commits/" + head}, commit(head, d, "sintetic/prova-1/ci.go"))
		}
		for _, r := range []struct {
			id, d int
			c     string
		}{{green, start - 5, "success"}, {red1, start - 2, "failure"}, {red2, start - 1, "failure"}} {
			if err := run(r.id, r.d, r.c, sha(repo, r.d, "ci")); err != nil {
				return font.Recording{}, err
			}
		}
		var commits, pulls, issues, alerts []obj
		for k := 0; k <= i; k++ {
			d := start + k
			file := "sintetic/prova-1/d" + strconv.Itoa(d) + "/fitxer.go"
			c := sha(repo, d, "canvi")
			// Newest first, as the source lists them.
			commits = append([]obj{{"sha": c, "commit": obj{"committer": obj{"date": stamp(d - 1)}}}}, commits...)
			if err := w.put(font.Request{Path: base + "/commits/" + c}, commit(c, d-1, file)); err != nil {
				return font.Recording{}, err
			}
			pr, issue, alert := num(d, 2), num(d, 3), num(d, 1)
			pulls = append(pulls, obj{"number": pr, "title": "SINTÈTIC: PR aturada", "state": "open", "draft": false,
				"created_at": stamp(d - 20), "updated_at": stamp(d - 10)})
			if err := w.put(list(base+"/pulls/"+strconv.Itoa(pr)+"/files"), []obj{{"filename": "sintetic/prova-1/d" + strconv.Itoa(d) + "/pr.go"}}); err != nil {
				return font.Recording{}, err
			}
			issues = append(issues,
				obj{"number": issue, "title": "SINTÈTIC: issue que cita un fitxer", "body": "SINTÈTIC. Falla a " + file + ".", "state": "open",
					"comments": 1, "created_at": stamp(d - 6), "updated_at": stamp(d - 2)},
				obj{"number": pr, "title": "SINTÈTIC: PR aturada", "pull_request": obj{}, "state": "open",
					"created_at": stamp(d - 20), "updated_at": stamp(d - 10)})
			alerts = append(alerts, obj{"number": alert, "state": "open", "created_at": stamp(d - 3), "updated_at": stamp(d - 3),
				"security_advisory": obj{"severity": "critical"}, "security_vulnerability": obj{"package": obj{"name": "paquet-sintetic"}}})
		}
		puts := []struct {
			q font.Request
			v any
		}{
			{font.Request{Path: base}, obj{"full_name": repo, "default_branch": branch, "open_issues_count": len(issues)}},
			{list(base+"/actions/runs", "branch", branch), obj{"workflow_runs": runs}},
			{list(base+"/commits", "since", since), commits},
			{list(base+"/pulls", "state", "open"), pulls},
			{list(base+"/issues", "state", "open", "since", since), issues},
			{list(base+"/dependabot/alerts", "state", "open"), alerts},
		}
		for _, p := range puts {
			if err := w.put(p.q, p.v); err != nil {
				return font.Recording{}, err
			}
		}
	}
	rec := font.NewRecorder(w)
	for k := range w {
		path, raw, _ := strings.Cut(k, "?")
		q := font.Request{Path: path}
		if raw != "" {
			q.Query = map[string]string{}
			for _, kv := range strings.Split(raw, "&") {
				name, v, _ := strings.Cut(kv, "=")
				q.Query[name] = v
			}
		}
		if _, err := rec.Get(context.Background(), q); err != nil {
			return font.Recording{}, err
		}
	}
	note := fmt.Sprintf("SINTÈTIC: prova 1 del model, dia %d de %d (%s). Cap dada llegida de cap font.", i+1, recordDays, projectes.Date(day))
	return rec.Recording("api.github.com", note, true), nil
}

// encodeRecording is the file of a recording.
func encodeRecording(r font.Recording) ([]byte, error) {
	b, err := json.MarshalIndent(r, "", " ")
	return append(b, '\n'), err
}
