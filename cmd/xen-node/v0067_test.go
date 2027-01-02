//go:build !js

package main

// v0.06.8: benvinguda i instal·lació de Windows, textos aprovats i API local.

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestV0067VersioITextosWindows(t *testing.T) {
	if versioApp != "0.06.12" {
		t.Fatalf("versioApp = %s", versioApp)
	}
	app, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(app)
	for _, cal := range []string{"benvingudaWindows", "win.install", "/api/windows/install", "win.sec", "0.06.12"} {
		if !strings.Contains(s, cal) {
			t.Errorf("app.js sense %s", cal)
		}
	}
	tx, _ := panellNouFS.ReadFile("panell/nou/i18n.js")
	text := string(tx)
	for _, cal := range []string{
		"Welcome to 9xADN", "Benvingut a 9xADN", "Te damos la bienvenida a 9xADN",
		"Install 9xADN", "Instal·la 9xADN", "Instalar 9xADN",
		"Use it without installing", "Fes-lo servir sense instal·lar", "Usarlo sin instalar",
		"9xADN on Windows", "9xADN a Windows", "9xADN en Windows",
		"Add an icon to the desktop", "Posa una icona a l’escriptori", "Pon un icono en el escritorio",
		"9xADN opened in your browser because the Windows window component is not available.",
	} {
		if strings.Contains(text, "Does not add an icon to the desktop") || strings.Contains(text, "No posa cap icona") {
			t.Fatal("el text antic sense icona d'escriptori no pot quedar")
		}
		if !strings.Contains(text, cal) {
			t.Errorf("i18n sense %s", cal)
		}
	}
	if strings.Contains(text, "Cursor") || strings.Contains(text, "open source") {
		t.Fatal("text públic amb marca no permesa")
	}
}

func TestV0067ComparaVersioIBinariInstallat(t *testing.T) {
	if comparaVersioApp("0.06.8", "0.06.7") <= 0 {
		t.Fatal("0.06.8 ha de ser més nova")
	}
	if comparaVersioApp("0.06.7", "0.06.8") >= 0 {
		t.Fatal("no es pot baixar de versió en silenci")
	}
	if comparaVersioApp("0.06.8", "0.06.8") != 0 {
		t.Fatal("mateixa versió")
	}
	if !esBinariXenNode(`C:\Users\tu\AppData\Local\Programs\9xADN\9xADN.exe`) {
		t.Fatal("el self-heal MCP ha de reconèixer 9xADN.exe")
	}
	if !esBinariXenNode(`C:\Users\tu\Downloads\xen-node-windows-amd64.exe`) {
		t.Fatal("el camí de Baixades ha de continuar sent un binari 9xADN")
	}
}

func TestV0067APIWindowsNomesAlSistema(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.get("/api/windows")
	if code != 200 {
		t.Fatalf("GET /api/windows: %d %s", code, body)
	}
	if runtime.GOOS != "windows" {
		if !strings.Contains(body, `"windows":false`) {
			t.Fatalf("macOS/Linux no han de marcar windows: %s", body)
		}
		if !strings.Contains(body, `"plataforma":"`+runtime.GOOS+`"`) {
			t.Fatalf("cal la plataforma: %s", body)
		}
		code, body = o.post("/api/windows/install", `{"engegada":false}`)
		if code != 404 {
			t.Fatalf("install fora de Windows: %d %s", code, body)
		}
	}
}

func TestV0067BenvingudaUnCop(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("només Windows")
	}
	arrel := t.TempDir()
	e := llegeixEstatWindows(arrel)
	if e.Benvinguda != "" {
		t.Fatal("estat inicial")
	}
	e.Benvinguda = "sense"
	if err := desaEstatWindows(arrel, e); err != nil {
		t.Fatal(err)
	}
	if llegeixEstatWindows(arrel).Benvinguda != "sense" {
		t.Fatal("sense instal·lar no ha de tornar a preguntar")
	}
	if _, err := os.Lstat(filepath.Join(arrel, fitxerWindowsApp)); err != nil {
		t.Fatal(err)
	}
}
