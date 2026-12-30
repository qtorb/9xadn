package perimetre

import (
	"reflect"
	"strings"
	"testing"
)

func TestInstantUTCValidEstricte(t *testing.T) {
	bons := []string{"2026-12-24T06:00:00Z", "2026-12-24T06:00:00.123456789Z", "2024-02-29T23:59:59Z", "2000-02-29T00:00:00.1Z"}
	for _, s := range bons {
		if !InstantUTCValid(s) {
			t.Errorf("hauria de ser vàlid: %q", s)
		}
	}
	dolents := []string{
		"", "mai", "9999", "2026-12-24T06:00:00", "2026-12-24T06:00:00+00:00", "2026-12-24t06:00:00Z",
		"2026-13-01T00:00:00Z", "2026-00-01T00:00:00Z", "2026-02-30T00:00:00Z", "2026-02-29T00:00:00Z",
		"2026-04-31T00:00:00Z", "2026-01-00T00:00:00Z", "2026-12-24T24:00:00Z", "2026-12-24T06:60:00Z",
		"2026-12-24T06:00:60Z", "2026-12-24T06:00:00.Z", "2026-12-24T06:00:00.1234567890Z", "2026-12-24T06:00:00z",
		"ghp_" + "abcdefghijklmnopZ",
	}
	for _, s := range dolents {
		if InstantUTCValid(s) {
			t.Errorf("hauria de ser invàlid: %q", s)
		}
	}
}

func TestAfegeixMinutsRFC3339UTC(t *testing.T) {
	casos := []struct {
		in  string
		m   int
		out string
	}{
		{"2026-12-24T06:00:00Z", 125, "2026-12-24T08:05:00.000000000Z"},
		{"2026-12-24T23:30:00.5Z", 45, "2026-12-25T00:15:00.500000000Z"},
		{"2026-12-31T23:59:00Z", 2, "2027-01-01T00:01:00.000000000Z"},
		{"2024-02-28T23:00:00Z", 120, "2024-02-29T01:00:00.000000000Z"},
		{"2026-03-01T00:30:00Z", -60, "2026-02-28T23:30:00.000000000Z"},
	}
	for _, c := range casos {
		got, ok := AfegeixMinutsRFC3339UTC(c.in, c.m)
		if !ok || got != c.out {
			t.Errorf("AfegeixMinuts(%q,%d) = %q,%v; esperava %q", c.in, c.m, got, ok, c.out)
		}
	}
	if _, ok := AfegeixMinutsRFC3339UTC("mai", 5); ok {
		t.Error("marca invàlida acceptada")
	}
}

func leaseBase() ResumLeaseMCP {
	return ResumLeaseMCP{Recurs: "docs/a.md", Agent: "claude", Node: "dispositiu:pc", Proposit: "edita", Reclamat: "2026-12-24T06:00:00Z", Caduca: "2026-12-24T06:30:00Z", Actualitzat: "2026-12-24T06:00:00Z"}
}

func TestLeaseSegurMetadadesEstrictes(t *testing.T) {
	if !LeaseSegur(leaseBase()) {
		t.Fatal("lease base hauria de ser segur")
	}
	mut := map[string]func(*ResumLeaseMCP){
		"caduca mai":         func(l *ResumLeaseMCP) { l.Caduca = "mai" },
		"caduca data falsa":  func(l *ResumLeaseMCP) { l.Caduca = "9999-99-99T99:99:99Z" },
		"caduca amb offset":  func(l *ResumLeaseMCP) { l.Caduca = "2026-12-24T06:30:00+01:00" },
		"reclamat invalid":   func(l *ResumLeaseMCP) { l.Reclamat = "ahir" },
		"actualitzat secret": func(l *ResumLeaseMCP) { l.Actualitzat = "ghp_" + "abcdefghijklmnopqrs" },
		"agent secret":       func(l *ResumLeaseMCP) { l.Agent = "sk-" + "prova" + strings.Repeat("A1", 8) },
		"node secret":        func(l *ResumLeaseMCP) { l.Node = "ghp_" + "prova" + strings.Repeat("B2", 8) },
		"node sensible":      func(l *ResumLeaseMCP) { l.Node = "token-node" },
		"agent llarg":        func(l *ResumLeaseMCP) { l.Agent = strings.Repeat("a", MaxMetaMCP+1) },
		"node llarg":         func(l *ResumLeaseMCP) { l.Node = strings.Repeat("n", MaxMetaMCP+1) },
		"agent control":      func(l *ResumLeaseMCP) { l.Agent = "cla\x00ude" },
		"recurs control":     func(l *ResumLeaseMCP) { l.Recurs = "docs/\x1b.md" },
		"proposit control":   func(l *ResumLeaseMCP) { l.Proposit = "edi\nta" },
	}
	for nom, f := range mut {
		l := leaseBase()
		f(&l)
		if LeaseSegur(l) {
			t.Errorf("%s: lease acceptat", nom)
		}
		if out := PodaLeasesMCP(map[string]ResumLeaseMCP{l.Recurs: l}, ""); len(out) != 0 {
			t.Errorf("%s: lease no podat", nom)
		}
	}
}

func TestPodaLeasesMCPTopallTTL(t *testing.T) {
	ara := "2026-12-24T06:00:00Z"
	mk := func(rec, cad string) ResumLeaseMCP {
		l := leaseBase()
		l.Recurs, l.Caduca = rec, cad
		return l
	}
	in := map[string]ResumLeaseMCP{
		"ok":      mk("ok", "2026-12-24T08:00:00Z"),     // ara+120
		"marge":   mk("marge", "2026-12-24T08:04:00Z"),  // dins marge
		"llunya":  mk("llunya", "2026-12-24T09:00:00Z"), // ara+180
		"etern":   mk("etern", "9999-12-31T23:59:59Z"),
		"caducat": mk("caducat", "2026-12-24T05:00:00Z"),
	}
	out := PodaLeasesMCP(in, ara)
	for _, k := range []string{"ok", "marge"} {
		if _, ok := out[k]; !ok {
			t.Errorf("falta lease legítim %s: %+v", k, out)
		}
	}
	for _, k := range []string{"llunya", "etern", "caducat"} {
		if _, ok := out[k]; ok {
			t.Errorf("lease %s no podat", k)
		}
	}
}

func TestPodaLeasesMCPRecursDuplicatDeterminista(t *testing.T) {
	a := leaseBase()
	b := leaseBase()
	b.Actualitzat = "2026-12-24T06:10:00Z"
	b.Agent = "grok"
	c := leaseBase()
	c.Agent = "cursor"
	in := map[string]ResumLeaseMCP{"k1": a, "k2": b, "docs/a.md": c}
	primer := PodaLeasesMCP(in, "")
	if len(primer) != 1 || primer["docs/a.md"].Agent != "grok" {
		t.Fatalf("esperava el guanyador més recent (grok): %+v", primer)
	}
	for i := 0; i < 200; i++ {
		if out := PodaLeasesMCP(in, ""); !reflect.DeepEqual(out, primer) {
			t.Fatalf("poda no determinista: %+v vs %+v", out, primer)
		}
	}
	// Empat total excepte Agent: també determinista.
	empat := map[string]ResumLeaseMCP{"x": a, "y": c}
	p2 := PodaLeasesMCP(empat, "")
	for i := 0; i < 200; i++ {
		if out := PodaLeasesMCP(empat, ""); !reflect.DeepEqual(out, p2) {
			t.Fatalf("empat no determinista")
		}
	}
}

func memBase() MemoriaMCP {
	return MemoriaMCP{Clau: "proj/estat", Valor: "v1", Autor: "claude", NodeOrigen: "dispositiu:pc", Actualitzat: "2026-12-24T06:00:00Z", Versio: 1, SHA256: strings.Repeat("ab", 32)}
}

func TestMemoriaSeguraMetadadesEstrictes(t *testing.T) {
	if !MemoriaSegura(memBase()) {
		t.Fatal("memòria base hauria de ser segura")
	}
	buit := memBase()
	buit.SHA256 = ""
	if !MemoriaSegura(buit) {
		t.Fatal("sha256 buit hauria de ser vàlid")
	}
	mut := map[string]func(*MemoriaMCP){
		"actualitzat buit":   func(m *MemoriaMCP) { m.Actualitzat = "" },
		"actualitzat mai":    func(m *MemoriaMCP) { m.Actualitzat = "mai" },
		"actualitzat fals":   func(m *MemoriaMCP) { m.Actualitzat = "2026-02-30T00:00:00Z" },
		"sha secret":         func(m *MemoriaMCP) { m.SHA256 = "ghp_" + strings.Repeat("a", 60) },
		"sha majuscules":     func(m *MemoriaMCP) { m.SHA256 = strings.Repeat("AB", 32) },
		"sha curt":           func(m *MemoriaMCP) { m.SHA256 = "abcd" },
		"autor secret":       func(m *MemoriaMCP) { m.Autor = "xoxb-" + "prova" + strings.Repeat("12", 4) },
		"node origen secret": func(m *MemoriaMCP) { m.NodeOrigen = "AKIA" + strings.Repeat("PROVA123", 2) },
		"autor sensible":     func(m *MemoriaMCP) { m.Autor = "password-agent" },
		"autor llarg":        func(m *MemoriaMCP) { m.Autor = strings.Repeat("a", MaxMetaMCP+1) },
		"node origen llarg":  func(m *MemoriaMCP) { m.NodeOrigen = strings.Repeat("n", MaxMetaMCP+1) },
		"autor control":      func(m *MemoriaMCP) { m.Autor = "cla\rude" },
		"clau control":       func(m *MemoriaMCP) { m.Clau = "proj/\x00estat" },
	}
	for nom, f := range mut {
		m := memBase()
		f(&m)
		if MemoriaSegura(m) {
			t.Errorf("%s: entrada acceptada", nom)
		}
		if out := FiltraMemoriaMCP(map[string]MemoriaMCP{m.Clau: m}); len(out) != 0 {
			t.Errorf("%s: entrada no filtrada", nom)
		}
	}
}
