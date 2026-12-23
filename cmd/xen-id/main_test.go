//go:build !js

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAltaVerifica runs alta and verifica on SQLite, with the real Argon2id
// parameters and a key file of 0400.
func TestAltaVerifica(t *testing.T) {
	dir := t.TempDir()
	db, clau := filepath.Join(dir, "comptes.db"), filepath.Join(dir, "clau")
	if err := os.WriteFile(clau, []byte(strings.Repeat("0f", 32)+"\n"), 0o400); err != nil {
		t.Fatal(err)
	}
	var out, errs strings.Builder
	if c := run([]string{"alta", "--db", db, "--clau", clau, "--correu", adreca}, strings.NewReader("curta\n"), &out, &errs); c != 1 || !strings.Contains(errs.String(), "massa curta") {
		t.Fatalf("contrasenya curta: %d %s", c, errs.String())
	}
	out.Reset()
	if c := run([]string{"alta", "--db", db, "--clau", clau, "--correu", adreca}, strings.NewReader(pw+"\n"), &out, &errs); c != 0 {
		t.Fatalf("alta: %d %s", c, errs.String())
	}
	if !strings.Contains(out.String(), "otpauth://totp/9xadn:provador%40example.org?secret=") || strings.Count(out.String(), "-") < 30 {
		t.Fatalf("sortida: %s", out.String())
	}
	// The reference of the account, for xen-api --compte (BUILDER259): alta
	// shows it, and compte prints it alone, without the address.
	alta := out.String()
	out.Reset()
	if c := run([]string{"compte", "--db", db}, nil, &out, &errs); c != 0 {
		t.Fatalf("compte: %d %s", c, errs.String())
	}
	ref := strings.TrimSpace(out.String())
	if len(ref) != 16 || strings.Trim(ref, "0123456789abcdef") != "" || !strings.Contains(alta, "XEN_COMPTE de xen-api): "+ref+"\n") || strings.Contains(out.String(), "@") {
		t.Fatalf("referència: %q / %s", ref, alta)
	}
	// The same address has its account already; in any case of the letters.
	for _, same := range []string{adreca, strings.ToUpper(adreca)} {
		errs.Reset()
		if c := run([]string{"alta", "--db", db, "--clau", clau, "--correu", same}, strings.NewReader(pw+"\n"), &out, &errs); c != 1 || !strings.Contains(errs.String(), "ja_hi_ha") {
			t.Fatalf("alta repetida de %s: %d %s", same, c, errs.String())
		}
	}
	// Another address gets another account, with its own reference (P1).
	out.Reset()
	errs.Reset()
	if c := run([]string{"alta", "--db", db, "--clau", clau, "--correu", "altre@example.org"}, strings.NewReader(pw+"\n"), &out, &errs); c != 0 {
		t.Fatalf("segon compte: %d %s", c, errs.String())
	}
	alta2 := out.String()
	one := func(args ...string) string {
		t.Helper()
		out.Reset()
		if c := run(append([]string{"compte", "--db", db}, args...), nil, &out, &errs); c != 0 {
			t.Fatalf("compte %v: %d %s", args, c, errs.String())
		}
		if strings.Contains(out.String(), "@") {
			t.Fatalf("compte %v ensenya una adreça: %s", args, out.String())
		}
		return strings.TrimSpace(out.String())
	}
	ref2 := one("--correu", "altre@example.org")
	if len(ref2) != 16 || ref2 == ref || one("--correu", adreca) != ref || !strings.Contains(alta2, "XEN_COMPTE de xen-api): "+ref2+"\n") {
		t.Fatalf("referències: %q %q", ref, ref2)
	}
	if all := strings.Fields(one()); len(all) != 2 || !strings.Contains(all[0]+all[1], ref) || !strings.Contains(all[0]+all[1], ref2) {
		t.Fatalf("compte sense adreça: %v", all)
	}
	errs.Reset()
	if c := run([]string{"compte", "--db", db, "--correu", "ningu@example.org"}, nil, &out, &errs); c != 1 || strings.Contains(errs.String(), "ningu") {
		t.Fatalf("compte d'una adreça sense compte: %d %s", c, errs.String())
	}
	raw, _ := os.ReadFile(db)
	if strings.Contains(string(raw), pw) {
		t.Fatal("la contrasenya és a la base de dades")
	}
	out.Reset()
	if c := run([]string{"verifica", "--db", db}, nil, &out, &errs); c != 0 || !strings.Contains(out.String(), "2 entrades") {
		t.Fatalf("verifica: %d %s %s", c, out.String(), errs.String())
	}
	os.Chmod(clau, 0o644)
	errs.Reset()
	if c := run([]string{"alta", "--db", filepath.Join(dir, "b.db"), "--clau", clau, "--correu", adreca}, strings.NewReader(pw+"\n"), &out, &errs); c != 1 || !strings.Contains(errs.String(), "altres") {
		t.Fatalf("clau llegible per altres: %d %s", c, errs.String())
	}
}

// TestCopiaAvisa runs copia (a whole copy of the base, never over a file)
// and avisa (the mail of a failed unit; the name of the unit is checked).
func TestCopiaAvisa(t *testing.T) {
	dir := t.TempDir()
	db, clau := filepath.Join(dir, "comptes.db"), filepath.Join(dir, "clau")
	os.WriteFile(clau, []byte(strings.Repeat("0f", 32)+"\n"), 0o400)
	var out, errs strings.Builder
	if c := run([]string{"alta", "--db", db, "--clau", clau, "--correu", adreca}, strings.NewReader(pw+"\n"), &out, &errs); c != 0 {
		t.Fatalf("alta: %d %s", c, errs.String())
	}
	cp := filepath.Join(dir, "copia.db")
	if c := run([]string{"copia", "--db", db, "--out", cp}, nil, &out, &errs); c != 0 {
		t.Fatalf("copia: %d %s", c, errs.String())
	}
	out.Reset()
	if c := run([]string{"verifica", "--db", cp}, nil, &out, &errs); c != 0 || !strings.Contains(out.String(), "1 entrades") {
		t.Fatalf("verifica de la còpia: %d %s %s", c, out.String(), errs.String())
	}
	if c := run([]string{"copia", "--db", db, "--out", cp}, nil, &out, &errs); c != 1 {
		t.Fatalf("copia sobre un fitxer: %d", c)
	}
	mails := filepath.Join(dir, "correus")
	os.Mkdir(mails, 0o700)
	if c := run([]string{"avisa", "--servei", "xen-motor.service", "--alerta", adreca, "--correu-dir", mails}, nil, &out, &errs); c != 0 {
		t.Fatalf("avisa: %d %s", c, errs.String())
	}
	raw, _ := os.ReadFile(filepath.Join(mails, "000001.json"))
	if !strings.Contains(string(raw), `"avis_servei"`) || !strings.Contains(string(raw), "xen-motor.service") {
		t.Fatalf("correu: %s", raw)
	}
	for _, bad := range [][]string{
		{"avisa", "--servei", "xen motor", "--alerta", adreca, "--correu-dir", mails},
		{"avisa", "--servei", "x\nBcc: a@b", "--alerta", adreca, "--correu-dir", mails},
		{"avisa", "--servei", "xen-motor.service", "--correu-dir", mails},
		{"avisa", "--servei", "xen-motor.service", "--alerta", adreca},
		{"avisa", "--db", db, "--servei", "xen-motor.service", "--alerta", adreca, "--correu-dir", mails},
		{"copia", "--db", db},
	} {
		if c := run(bad, nil, &out, &errs); c != 2 {
			t.Errorf("%v: %d", bad, c)
		}
	}
}

// TestTancaSessionsOrdre checks the emergency order from the command line:
// it needs the key, says what it closed and leaves its entry in the log.
func TestTancaSessionsOrdre(t *testing.T) {
	dir := t.TempDir()
	db, clau := filepath.Join(dir, "c.db"), filepath.Join(dir, "clau")
	if err := os.WriteFile(clau, []byte(strings.Repeat("ab", 32)+"\n"), 0o400); err != nil {
		t.Fatal(err)
	}
	var out, errs strings.Builder
	if c := run([]string{"alta", "--db", db, "--clau", clau, "--correu", adreca}, strings.NewReader(pw+"\n"), &out, &errs); c != 0 {
		t.Fatalf("alta: %d %s", c, errs.String())
	}
	if c := run([]string{"tanca-sessions", "--db", db}, nil, &out, &errs); c != 2 {
		t.Fatalf("without the key: %d", c)
	}
	out.Reset()
	if c := run([]string{"tanca-sessions", "--db", db, "--clau", clau}, nil, &out, &errs); c != 0 || !strings.Contains(out.String(), "Sessions tancades: 0, de 0 comptes.") {
		t.Fatalf("%d %q %q", c, out.String(), errs.String())
	}
	out.Reset()
	if c := run([]string{"verifica", "--db", db}, nil, &out, &errs); c != 0 || !strings.Contains(out.String(), "2 entrades") {
		t.Fatalf("log after the order: %d %q", c, out.String())
	}
}
