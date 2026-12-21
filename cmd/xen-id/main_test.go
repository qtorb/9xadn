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
	errs.Reset()
	if c := run([]string{"alta", "--db", db, "--clau", clau, "--correu", "altre@example.org"}, strings.NewReader(pw+"\n"), &out, &errs); c != 1 || !strings.Contains(errs.String(), "ja_hi_ha") {
		t.Fatalf("segon compte: %d %s", c, errs.String())
	}
	raw, _ := os.ReadFile(db)
	if strings.Contains(string(raw), pw) {
		t.Fatal("la contrasenya és a la base de dades")
	}
	out.Reset()
	if c := run([]string{"verifica", "--db", db}, nil, &out, &errs); c != 0 || !strings.Contains(out.String(), "1 entrades") {
		t.Fatalf("verifica: %d %s %s", c, out.String(), errs.String())
	}
	os.Chmod(clau, 0o644)
	errs.Reset()
	if c := run([]string{"alta", "--db", filepath.Join(dir, "b.db"), "--clau", clau, "--correu", adreca}, strings.NewReader(pw+"\n"), &out, &errs); c != 1 || !strings.Contains(errs.String(), "altres") {
		t.Fatalf("clau llegible per altres: %d %s", c, errs.String())
	}
}
