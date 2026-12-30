//go:build windows && !js

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNetejaCopiesDesinstallacioNoSegueixEnllacos(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMP", tmp)
	t.Setenv("TEMP", tmp)
	dir := filepath.Join(tmp, "9xadn-des-prova")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "9xadn-desinstall.exe"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	fora := t.TempDir()
	if err := os.WriteFile(filepath.Join(fora, "queda.txt"), []byte("no"), 0o600); err != nil {
		t.Fatal(err)
	}
	enllac := filepath.Join(tmp, "9xadn-des-enllac")
	if err := os.Symlink(fora, enllac); err != nil {
		t.Skip("aquest Windows no deixa crear l'enllaç de prova")
	}
	netejaCopiesDesinstallacio()
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Fatal("la carpeta temporal de desinstal·lació havia de desaparèixer")
	}
	if _, err := os.Lstat(filepath.Join(fora, "queda.txt")); err != nil {
		t.Fatal("no s'ha de seguir un enllaç fora del temp")
	}
}
