package taxonomy

import "testing"

func TestClassify(t *testing.T) {
	tax := &Taxonomy{Version: "0.1", Rules: []Rule{
		{ID: "claude_code", Names: []string{"claude code"}, Category: "coding_agent"},
	}}
	cases := []struct {
		in, state, cid, cat string
	}{
		{"Claude Code", "recognized", "claude_code", "coding_agent"},
		{"CLAUDE CODE", "recognized", "claude_code", "coding_agent"},
		{"Desconocido", "unclassified", "", "unknown"},
		{"", "unclassified", "", "unknown"},
	}
	for _, c := range cases {
		r := tax.Classify(c.in)
		if r.State != c.state || r.CanonicalID != c.cid || r.Category != c.cat {
			t.Errorf("%q: got %+v", c.in, r)
		}
	}
}

func TestAmbiguous(t *testing.T) {
	tax := &Taxonomy{Version: "0.1", Rules: []Rule{
		{ID: "a", Names: []string{"x"}, Category: "coding_agent"},
		{ID: "b", Names: []string{"x"}, Category: "general_agent"},
	}}
	r := tax.Classify("x")
	if r.State != "ambiguous" {
		t.Fatalf("expected ambiguous, got %+v", r)
	}
}
