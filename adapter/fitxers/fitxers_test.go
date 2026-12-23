//go:build !js

package fitxers

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func escriu(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
}

func llegeix(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return string(b)
}

func carpetes(t *testing.T) (string, string) {
	t.Helper()
	base := t.TempDir()
	o, d := filepath.Join(base, "origen"), filepath.Join(base, "desti")
	for _, p := range []string{o, d} {
		if err := os.Mkdir(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return o, d
}

func TestEscanejaICopiaAmbAprovacio(t *testing.T) {
	o, d := carpetes(t)
	escriu(t, filepath.Join(o, "notes.txt"), "hola")
	escriu(t, filepath.Join(o, "sub", "a.md"), "a")
	escriu(t, filepath.Join(o, "igual.txt"), "x")
	escriu(t, filepath.Join(d, "igual.txt"), "x")
	escriu(t, filepath.Join(o, "canviat.txt"), "nou")
	escriu(t, filepath.Join(d, "canviat.txt"), "vell")
	for _, p := range []string{".env", ".git/config", "node_modules/x.js", "id_rsa", "clau.pem", "secrets.txt", "tmp.tmp", "api_token.txt"} {
		escriu(t, filepath.Join(o, p), "SECRET")
	}
	pla, err := Escaneja(o, d)
	if err != nil {
		t.Fatal(err)
	}
	var rutes []string
	for _, c := range pla.Canvis {
		rutes = append(rutes, c.Ruta)
	}
	if len(rutes) != 3 || rutes[0] != "canviat.txt" || rutes[1] != "notes.txt" || rutes[2] != "sub/a.md" {
		t.Fatalf("canvis: %v", rutes)
	}
	if !pla.Canvis[0].Substitueix || pla.Canvis[0].DestiSHA256 == "" || pla.Identics != 1 || pla.Exclosos < 8 {
		t.Fatalf("pla: %+v", pla)
	}
	// Res no s'ha copiat només mirant.
	if llegeix(t, filepath.Join(d, "notes.txt")) != "" {
		t.Fatal("l'escaneig ha escrit")
	}
	res, err := Copia(o, d, pla.Canvis, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res {
		if !r.Copiat {
			t.Fatalf("no copiat: %+v", r)
		}
	}
	if llegeix(t, filepath.Join(d, "notes.txt")) != "hola" || llegeix(t, filepath.Join(d, "sub", "a.md")) != "a" || llegeix(t, filepath.Join(d, "canviat.txt")) != "nou" {
		t.Fatal("contingut copiat incorrecte")
	}
	for _, p := range []string{".env", "id_rsa", "clau.pem", "secrets.txt"} {
		if _, err := os.Lstat(filepath.Join(d, p)); err == nil {
			t.Errorf("fitxer sensible copiat: %s", p)
		}
	}
	// Idempotent.
	pla2, err := Escaneja(o, d)
	if err != nil || len(pla2.Canvis) != 0 {
		t.Fatalf("segona mirada: %+v %v", pla2, err)
	}
	// Cap temporal.
	ents, _ := os.ReadDir(d)
	for _, e := range ents {
		if len(e.Name()) > 8 && e.Name()[:9] == prefixTemp {
			t.Errorf("temporal deixat: %s", e.Name())
		}
	}
}

func TestNoSobreescriuSiHaCanviat(t *testing.T) {
	o, d := carpetes(t)
	escriu(t, filepath.Join(o, "a.txt"), "v2")
	escriu(t, filepath.Join(d, "a.txt"), "v1")
	escriu(t, filepath.Join(o, "b.txt"), "b")
	pla, _ := Escaneja(o, d)
	// El destí canvia després de la proposta.
	escriu(t, filepath.Join(d, "a.txt"), "editat per la persona")
	// L'origen canvia després de la proposta.
	escriu(t, filepath.Join(o, "b.txt"), "b modificat")
	// Un fitxer nou apareix al destí amb el mateix nom.
	res, _ := Copia(o, d, pla.Canvis, nil)
	for _, r := range res {
		if r.Copiat {
			t.Errorf("copiat sense ser el que es va aprovar: %+v", r)
		}
	}
	if llegeix(t, filepath.Join(d, "a.txt")) != "editat per la persona" || llegeix(t, filepath.Join(d, "b.txt")) != "" {
		t.Fatal("s'ha escrit sobre un estat diferent del proposat")
	}
	// Una proposta de fitxer nou quan el destí ja té un altre contingut.
	escriu(t, filepath.Join(d, "b.txt"), "aparegut")
	res, _ = Copia(o, d, []Canvi{{Ruta: "b.txt", SHA256: pla.Canvis[1].SHA256}}, nil)
	if res[0].Copiat || llegeix(t, filepath.Join(d, "b.txt")) != "aparegut" {
		t.Fatal("ha sobreescrit un fitxer nou del destí")
	}
}

func TestRutesIEnllacosFora(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("enllaços simbòlics")
	}
	o, d := carpetes(t)
	fora := t.TempDir()
	escriu(t, filepath.Join(fora, "fora.txt"), "fora")
	escriu(t, filepath.Join(o, "ok.txt"), "ok")
	if err := os.Symlink(filepath.Join(fora, "fora.txt"), filepath.Join(o, "enllac.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fora, filepath.Join(o, "carpeta-enllac")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fora, filepath.Join(d, "sortida")); err != nil {
		t.Fatal(err)
	}
	pla, err := Escaneja(o, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(pla.Canvis) != 1 || pla.Canvis[0].Ruta != "ok.txt" {
		t.Fatalf("canvis: %+v", pla.Canvis)
	}
	dolentes := []Canvi{
		{Ruta: "../fora.txt", SHA256: pla.Canvis[0].SHA256},
		{Ruta: "/etc/passwd", SHA256: pla.Canvis[0].SHA256},
		{Ruta: "sortida/fora.txt", SHA256: pla.Canvis[0].SHA256},
		{Ruta: "enllac.txt", SHA256: pla.Canvis[0].SHA256},
		{Ruta: ".env", SHA256: pla.Canvis[0].SHA256},
		{Ruta: "a/../../x", SHA256: pla.Canvis[0].SHA256},
	}
	res, err := Copia(o, d, dolentes, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res {
		if r.Copiat {
			t.Errorf("ruta perillosa copiada: %+v", r)
		}
	}
	if llegeix(t, filepath.Join(fora, "fora.txt")) != "fora" {
		t.Fatal("s'ha tocat fora de l'arrel")
	}
	if _, err := os.Lstat(filepath.Join(fora, "ok.txt")); err == nil {
		t.Fatal("escrit fora pel destí enllaçat")
	}
	// Carpetes solapades o iguals.
	if _, err := Escaneja(o, o); !errors.Is(err, ErrCarpetesSolapen) {
		t.Errorf("mateixa carpeta: %v", err)
	}
	if _, err := Escaneja(o, filepath.Join(o, "sub")); !errors.Is(err, ErrCarpetesSolapen) && !errors.Is(err, ErrCarpetaNoValida) {
		t.Errorf("solapades: %v", err)
	}
}

func TestAturaDurantLaCopia(t *testing.T) {
	o, d := carpetes(t)
	escriu(t, filepath.Join(o, "a.txt"), "a")
	escriu(t, filepath.Join(o, "b.txt"), "b")
	pla, _ := Escaneja(o, d)
	aturat := errors.New("aturat")
	res, err := Copia(o, d, pla.Canvis, func() error { return aturat })
	if !errors.Is(err, aturat) || len(res) != 0 || llegeix(t, filepath.Join(d, "a.txt")) != "" {
		t.Fatalf("no s'ha aturat: %+v %v", res, err)
	}
}
