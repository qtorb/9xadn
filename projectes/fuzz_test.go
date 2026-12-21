package projectes_test

import (
	"testing"

	"github.com/qtorb/9xadn/projectes"
)

// FuzzParse: the strict readers and the translation never panic, and what
// they accept is valid.
func FuzzParse(f *testing.F) {
	_, _, raw := vector(f)
	f.Add(raw)
	f.Add([]byte(`{"ID":"gh:a/b/issue/1","Kind":"issue","Rev":"","Day":1,"Title":"","Attrs":{}}`))
	f.Add([]byte(`[{"number":1,"title":"x","body":"a.go\nxen-proposta: 0123456789ab","state":"open"}]`))
	f.Add(projectes.EncodeDraw(projectes.NewDraw("00000000-0000-4000-8000-000000000000", 20808, 1)))
	f.Add([]byte(`[{"filename":"a.go","patch":"@@"}]`))
	f.Fuzz(func(t *testing.T, b []byte) {
		if n, err := projectes.ParseNode(b); err == nil && projectes.ValidateNode(n) != nil {
			t.Fatal("ParseNode accepted an invalid node")
		}
		_, _, _ = projectes.Parse(b, nil)
		if d, err := projectes.ParseDraw(b); err == nil && string(projectes.EncodeDraw(d)) != string(b) {
			t.Fatal("ParseDraw accepted a draw that is not canonical")
		}
		if fs, err := projectes.PullFiles(b); err == nil {
			for _, p := range fs {
				if !projectes.ValidPath(p) {
					t.Fatal("PullFiles gave an invalid path")
				}
			}
		}
		_, _ = projectes.RunCommit("gh:a/b/run/1", b)
		if projectes.CheckDigest(b, b) == nil {
			t.Fatal("a draw was its own empremta")
		}
		for _, fn := range []func(string, int, []byte) ([]projectes.Node, error){
			projectes.Pulls, projectes.Alerts,
			func(r string, d int, b []byte) ([]projectes.Node, error) {
				return projectes.Issues(r, d, []string{"a.go"}, b)
			},
			func(r string, d int, b []byte) ([]projectes.Node, error) { return projectes.Runs(r, "main", d, b) },
		} {
			ns, err := fn("gh:a/b", 20808, b)
			for _, n := range ns {
				if err == nil && projectes.ValidateNode(n) != nil {
					t.Fatal("a translation gave an invalid node")
				}
			}
		}
	})
}
