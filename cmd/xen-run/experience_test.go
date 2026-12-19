package main

import (
	"strconv"
	"strings"
	"testing"
)

// Experience on the CLI (09 §3.3 and §4): a v2 Xen explains each retouched
// weight, show --experiencia lists the tendencies, and experiencia restaura
// appends a restaura that verify accepts (F7). Synthetic.
func TestExperienceCLI(t *testing.T) {
	dir := t.TempDir()
	base := []string{"--data", dir}
	cmd := func(args ...string) result { return inproc(append(args, base...)...) }
	if r := cmd("new", "--life", lifeFile(t), "--day", "1", "--rules", "v3"); r.code != 2 {
		t.Fatalf("unknown rules: %d", r.code)
	}
	must(t, cmd("new", "--life", lifeFile(t), "--day", "1", "--rules", "v2"))
	must(t, cmd("anchor", "--xen", xen, "--qid", anchorA, "--text", anchorText))
	for day := 1; day <= 6; day++ {
		must(t, cmd("cycle", "--xen", xen, "--day", strconv.Itoa(day), "--fixture", fixturePth))
	}
	out := must(t, cmd("show", "--xen", xen))
	for _, want := range []string{"ajust: obertura +1", "s'ha tancat sense troballa", "w_nov", "(mateix motiu)"} {
		if !strings.Contains(out, want) {
			t.Fatalf("show lacks %q:\n%s", want, out)
		}
	}
	exp := must(t, cmd("show", "--xen", xen, "--experiencia"))
	if !strings.Contains(exp, "obertura +") || !strings.Contains(exp, "sostre 4, repòs 3") {
		t.Fatalf("show --experiencia:\n%s", exp)
	}
	if r := cmd("experiencia", "restaura", "--xen", xen, "--day", "7"); r.code != 2 {
		t.Fatal("restaura without --cicle accepted")
	}
	if r := cmd("experiencia", "restaura", "--xen", xen, "--day", "7", "--cicle", "40"); r.code != 1 || !strings.Contains(r.errs, "no_cycle") {
		t.Fatalf("restaura to a missing cycle: %d %s", r.code, r.errs)
	}
	if r := cmd("experiencia", "desfes", "--xen", xen); r.code != 2 {
		t.Fatal("unknown experiencia command accepted")
	}
	must(t, cmd("experiencia", "restaura", "--xen", xen, "--day", "7", "--cicle", "0"))
	if exp := must(t, cmd("show", "--xen", xen, "--experiencia")); !strings.Contains(exp, "obertura +0, tenacitat +0") || !strings.Contains(exp, "torna a zero") {
		t.Fatalf("after restaura 0:\n%s", exp)
	}
	must(t, cmd("cycle", "--xen", xen, "--day", "8", "--fixture", fixturePth))
	if v := must(t, cmd("verify", "--xen", xen)); !strings.Contains(v, "verificat") {
		t.Fatal(v)
	}
	for _, o := range []string{out, exp} {
		if strings.Contains(o, anchorText) && !strings.Contains(o, "àncora des de") {
			t.Fatal("anchor text outside its line")
		}
	}

	// A v1 Xen has nothing to restore.
	v1 := t.TempDir()
	must(t, inproc("new", "--life", lifeFile(t), "--day", "1", "--data", v1))
	if r := inproc("experiencia", "restaura", "--xen", xen, "--day", "2", "--cicle", "0", "--data", v1); r.code != 1 || !strings.Contains(r.errs, "no_experience") {
		t.Fatalf("restaura on v1: %d %s", r.code, r.errs)
	}
}
