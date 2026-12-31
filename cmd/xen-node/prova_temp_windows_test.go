//go:build windows && !js

package main

import (
	"os"
	"testing"
	"time"
)

// carpetaDadesProva és una carpeta de dades que no és t.TempDir.
// WebView2 pot deixar fitxers oberts un moment després de sortir el procés,
// i t.TempDir fa fallar la prova si RemoveAll no pot esborrar-los.
func carpetaDadesProva(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "9xadn-prova-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { esborraCarpetaProva(t, dir) })
	return dir
}

func esborraCarpetaProva(t *testing.T, dir string) {
	t.Helper()
	if dir == "" {
		return
	}
	var err error
	delay := 100 * time.Millisecond
	for i := 0; i < 16; i++ {
		err = os.RemoveAll(dir)
		if err == nil {
			if _, statErr := os.Lstat(dir); os.IsNotExist(statErr) {
				return
			}
		}
		time.Sleep(delay)
		if delay < time.Second {
			delay *= 2
		}
	}
	t.Logf("no s'ha pogut esborrar la carpeta de prova %s: %v", dir, err)
}
