//go:build !js

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV0067EsborraPanellURLDeixaElDeLaInstanciaNova(t *testing.T) {
	arrel := t.TempDir()
	u := "http://127.0.0.1:18790/"
	if err := escriuPrivat(arrel, fitxerPanellURL, []byte(u+"\n")); err != nil {
		t.Fatal(err)
	}
	identA := identitatPanellURL(arrel)
	if identA == nil {
		t.Fatal("la instància A no ha deixat identitat de panell.url")
	}
	if err := escriuPrivat(arrel, fitxerPanellURL, []byte(u+"\n")); err != nil {
		t.Fatal(err)
	}
	identB := identitatPanellURL(arrel)
	if identB == nil {
		t.Fatal("la instància B no ha escrit panell.url")
	}
	if os.SameFile(identA, identB) {
		t.Fatal("la reescriptura de B ha de ser un fitxer nou")
	}
	esborraPanellSiNostre(arrel, identA)
	raw, err := os.ReadFile(filepath.Join(arrel, fitxerPanellURL))
	if err != nil {
		t.Fatalf("la neteja d'A ha esborrat el panell.url de B: %v", err)
	}
	if strings.TrimSpace(string(raw)) != u {
		t.Fatalf("panell.url de B: %q", raw)
	}
}

func TestV0067EsborraPanellURLNomesElPropi(t *testing.T) {
	arrel := t.TempDir()
	u := "http://127.0.0.1:18790/"
	if err := escriuPrivat(arrel, fitxerPanellURL, []byte(u+"\n")); err != nil {
		t.Fatal(err)
	}
	ident := identitatPanellURL(arrel)
	esborraPanellSiNostre(arrel, ident)
	if _, err := os.Lstat(filepath.Join(arrel, fitxerPanellURL)); !os.IsNotExist(err) {
		t.Fatalf("la instància ha d'esborrar el panell.url que ha escrit: %v", err)
	}
}
