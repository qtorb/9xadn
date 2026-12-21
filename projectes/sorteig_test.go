package projectes_test

import (
	"bytes"
	"slices"
	"testing"

	"github.com/qtorb/9xadn/projectes"
)

const xenTest = "00000000-0000-4000-8000-000000000000"

func TestDraw(t *testing.T) {
	d := projectes.NewDraw(xenTest, 20817, 42)
	if len(d.Modes) != projectes.DrawDays {
		t.Fatal("days")
	}
	agenda := 0
	for _, m := range d.Modes {
		if m == projectes.ModeAgenda {
			agenda++
		}
	}
	if agenda != 7 {
		t.Fatalf("%d agenda days", agenda)
	}
	if !slices.Equal(d.Modes, projectes.NewDraw(xenTest, 20817, 42).Modes) || slices.Equal(d.Modes, projectes.NewDraw(xenTest, 20817, 43).Modes) {
		t.Fatal("the draw is not a function of its seed")
	}
	raw := projectes.EncodeDraw(d)
	if got, err := projectes.ParseDraw(raw); err != nil || !slices.Equal(got.Modes, d.Modes) {
		t.Fatalf("parse: %v", err)
	}
	other := d.Modes[0]
	swap := projectes.ModeList
	if other == projectes.ModeList {
		swap = projectes.ModeAgenda
	}
	for name, bad := range map[string][]byte{
		"a mode changed": bytes.Replace(raw, []byte(`"`+other+`"`), []byte(`"`+swap+`"`), 1),
		"unknown field":  bytes.Replace(raw, []byte(`"Version": 1,`), []byte(`"Version": 1, "Nota": "x",`), 1),
		"other seed":     bytes.Replace(raw, []byte(`"Seed": 42`), []byte(`"Seed": 41`), 1),
		"not canonical":  bytes.Replace(raw, []byte("\n"), []byte("\n "), 1),
	} {
		if _, err := projectes.ParseDraw(bad); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if _, ok := d.ModeOn(20816); ok {
		t.Fatal("a day before the draw has a mode")
	}
	if m, ok := d.ModeOn(20830); !ok || m != d.Modes[13] {
		t.Fatal("day 14")
	}
	if _, ok := d.ModeOn(20831); ok {
		t.Fatal("day 15 has a mode")
	}
	tr := projectes.Trajectory{XenID: xenTest, Events: []projectes.Event{
		{Seq: 1, Day: 20817, Kind: projectes.KindMode, Mode: d.Modes[0]},
		{Seq: 2, Day: 20818, Kind: projectes.KindMode, Mode: swapOf(d.Modes[1])},
	}}
	if seq, err := projectes.CheckDraw(tr, d); err != nil || seq != 2 {
		t.Fatalf("check: %d %v", seq, err)
	}
}

func swapOf(m string) string {
	if m == projectes.ModeAgenda {
		return projectes.ModeList
	}
	return projectes.ModeAgenda
}

func TestDigest(t *testing.T) {
	raw := projectes.EncodeDraw(projectes.NewDraw(xenTest, 20808, 1))
	sum := projectes.EncodeDigest(raw, "sorteig.json")
	if err := projectes.CheckDigest(raw, sum); err != nil {
		t.Fatal(err)
	}
	// The name is not compared: the empremta can live as validacio/sorteig.sha256.
	if err := projectes.CheckDigest(raw, projectes.EncodeDigest(raw, "altre.json")); err != nil {
		t.Fatal(err)
	}
	other := projectes.EncodeDraw(projectes.NewDraw(xenTest, 20808, 2))
	for name, c := range map[string]struct{ raw, sum []byte }{
		"other draw":    {other, sum},
		"one more byte": {append(slices.Clone(raw), ' '), sum},
		"no newline":    {raw, bytes.TrimSuffix(sum, []byte("\n"))},
		"uppercase":     {raw, bytes.ToUpper(sum)},
		"one space":     {raw, bytes.Replace(sum, []byte("  "), []byte(" "), 1)},
		"no name":       {raw, append(slices.Clone(sum[:64]), '\n')},
		"two lines":     {raw, append(slices.Clone(sum), sum...)},
		"crlf":          {raw, bytes.Replace(sum, []byte("\n"), []byte("\r\n"), 1)},
		"empty":         {raw, nil},
	} {
		if projectes.CheckDigest(c.raw, c.sum) == nil {
			t.Errorf("%s accepted", name)
		}
	}
}
