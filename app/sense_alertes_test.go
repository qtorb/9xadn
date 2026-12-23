package app_test

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
)

// rutes notes every route a cycle asks.
type rutes struct {
	f  font.Font
	mu sync.Mutex
	p  []string
}

func (r *rutes) Get(ctx context.Context, q font.Request) (font.Response, error) {
	r.mu.Lock()
	r.p = append(r.p, q.Path)
	r.mu.Unlock()
	return r.f.Get(ctx, q)
}

func (r *rutes) alertes() (n int) {
	for _, p := range r.p {
		if strings.HasSuffix(p, "/dependabot/alerts") {
			n++
		}
	}
	return n
}

// B4 of doc 33, point 6: with SenseAlertes a cycle never asks for the
// Dependabot alerts, in either mode, and what it writes is still a valid
// register. Without the option nothing changes. SYNTHETIC world.
func TestSenseAlertes(t *testing.T) {
	for _, mode := range []string{projectes.ModeList, projectes.ModeAgenda} {
		for _, sense := range []bool{false, true} {
			j, id, _ := newProjectes(t, "github:sintetic/alfa", "github:sintetic/beta")
			var opts []app.Opcio
			if sense {
				opts = append(opts, app.SenseAlertes())
			}
			var totes []int
			for d := day0; d < day0+3; d++ {
				r := &rutes{f: world(t, d)}
				res, err := app.CicleProjectes(context.Background(), j, r, today(d), id, mode, opts...)
				if err != nil || res.Skipped {
					t.Fatalf("%s sense=%v day %d: %+v %v", mode, sense, d, res, err)
				}
				totes = append(totes, r.alertes())
				if sense && r.alertes() != 0 {
					t.Fatalf("%s: the alerts were asked %d times with SenseAlertes", mode, r.alertes())
				}
				if res.Requests != len(r.p) {
					t.Fatalf("%s sense=%v: %d requests said, %d made", mode, sense, res.Requests, len(r.p))
				}
			}
			if !sense && totes[0] == 0 {
				t.Fatalf("%s: without the option the alerts were not asked: the test proves nothing", mode)
			}
			tr, store, _, err := j.LoadV2(id)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := projectes.Validate(tr, store); err != nil {
				t.Fatalf("%s sense=%v: the register does not validate: %v", mode, sense, err)
			}
			// No alert node and no proposal about one.
			if sense {
				for h, n := range store {
					if strings.Contains(n.ID, "/alert") || n.Kind == "alert" {
						t.Fatalf("%s: an alert node was stored: %s %+v", mode, h, n.ID)
					}
				}
			}
		}
	}
}
