package discovery

import (
	"strings"
	"testing"
)

// Synthetic titles and identifiers only.
const sample = `<rss><channel><title>cs.MA updates on arXiv.org</title><pubDate>Fri, 18 Dec 2026 00:00:00 -0500</pubDate><item><title>Memory</title><link>https://arxiv.org/abs/0000.00001</link></item></channel></rss>`

func TestDiff(t *testing.T) {
	parse := func(s string) Feed {
		f, err := Parse([]byte(s))
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	f := parse(sample)
	g := parse(strings.Replace(sample, "cs.MA", "cs.AI", 1))
	r := Compare([]Feed{f}, []Feed{f, g})
	if r.Duplicates != 1 || r.Known != 1 || len(r.New) != 0 || len(r.All[0].Sources) != 2 {
		t.Fatal(r)
	}
	changed := parse(strings.Replace(strings.Replace(sample, "Memory", "Adaptive coordination", 1), "00001", "00001v2", 1))
	next := parse(strings.Replace(sample, "00001", "00002", 1))
	r = Compare([]Feed{f}, []Feed{changed, next})
	if len(r.New) != 1 || len(r.Updated) != 1 || len(r.Updated[0].Tags) != 2 {
		t.Fatal(r)
	}
}
func TestReject(t *testing.T) {
	for _, bad := range []string{"<rss>", strings.Replace(sample, "arxiv.org", "wrong.example", 1), strings.Replace(sample, "Memory", "", 1), strings.Repeat("x", 4194305)} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Fatal("accepted invalid file")
		}
	}
}
func FuzzRSS(f *testing.F) {
	f.Add([]byte(sample))
	f.Fuzz(func(t *testing.T, data []byte) { Parse(data) })
}
