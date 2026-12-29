//go:build !js

package main

// v0.06.6: «xen-node mcp» sense --casa fa servir la carpeta de dades per
// defecte de l'app, i el panell té les correccions petites de la versió.

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV0066MCPSenseCasaFaServirLaCarpetaPerDefecte(t *testing.T) {
	arrel := filepath.Join(t.TempDir(), "dades")
	t.Setenv(envDadesApp, arrel)
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"9x_estat"}}`,
	}, "\n") + "\n"
	var out, errb bytes.Buffer
	if code := runStdio(t, in, &out, &errb, "mcp"); code != 0 {
		t.Fatalf("mcp sense arguments: codi %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "serverInfo") || !strings.Contains(out.String(), "9x_memoria_llegeix") {
		t.Fatalf("resposta MCP inesperada: %s", out.String())
	}
	for _, p := range []string{filepath.Join(arrel, "casa", fitxerNode), filepath.Join(arrel, "bustia")} {
		if _, err := os.Lstat(p); err != nil {
			t.Fatalf("no s'ha preparat %s: %v", p, err)
		}
	}
	// La carpeta per defecte de cada sistema és la mateixa que la de l'app.
	t.Setenv(envDadesApp, "")
	d, err := carpetaDadesApp()
	if err != nil || d == "" {
		t.Fatalf("carpetaDadesApp: %q %v", d, err)
	}
}

func TestV0066MCPAmbCasaExplicitaNoCanvia(t *testing.T) {
	// Amb --casa explícita i sense node, continua fallant com abans (no crea res).
	casa := filepath.Join(t.TempDir(), "buida")
	var out, errb bytes.Buffer
	if code := runStdio(t, "", &out, &errb, "mcp", "--casa", casa); code == 0 {
		t.Fatalf("mcp amb --casa inexistent hauria de fallar")
	}
	if _, err := os.Lstat(casa); !os.IsNotExist(err) {
		t.Fatalf("no s'havia de crear %s", casa)
	}
	// Sense ordre, mcp no s'accepta amb arguments sobrants.
	if code := run([]string{"mcp", "sobrant"}, &out, &errb); code != 2 {
		t.Fatalf("argument sobrant: codi %d", code)
	}
}

func TestV0066PanellCorreccions(t *testing.T) {
	js, err := os.ReadFile(filepath.Join("panell", "nou", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	for _, cal := range []string{
		"h('label', { for: 'e-rpl', id: 'l-rpl' }, t('set.replicaFolder'))",
		"pendentDelOrg",
		"boto('txt detall-petit', 'detallp'",
		"'digital-defense-explorer': { img: 'digital-defense-explorer', color: 'teal', start: 'org.startDigDef'",
		"'integral-defense': { img: 'integral-defense', color: 'blue', start: 'org.startIntDef'",
	} {
		if !strings.Contains(string(js), cal) {
			t.Errorf("app.js no conté %q", cal)
		}
	}
	i18n, _ := os.ReadFile(filepath.Join("panell", "nou", "i18n.js"))
	for _, cal := range []string{"'org.startIntDef'", "'org.startDigDef'", "'org.altDigDef'"} {
		if !strings.Contains(string(i18n), cal) {
			t.Errorf("i18n.js no conté %q", cal)
		}
	}
	if _, err := os.Stat(filepath.Join("panell", "nou", "img", "digital-defense-explorer.webp")); err != nil {
		t.Errorf("falta la imatge pròpia de Defensa digital: %v", err)
	}
	html, _ := os.ReadFile(filepath.Join("panell", "index.html"))
	if strings.Contains(string(html), "5 esdeveniments") || !strings.Contains(string(html), "10 esdeveniments tancats") {
		t.Errorf("el panell tècnic antic no diu 10 esdeveniments")
	}
}
