package argon2id

import (
	"bytes"
	"sync"
	"sync/atomic"
	"testing"
)

func TestParametres(t *testing.T) {
	h := Nou()
	if h.Nom() != "argon2id-m65536-t3-p1" {
		t.Fatal(h.Nom())
	}
	a := h.Deriva([]byte("contrasenya"), []byte("sal de 16 bytes."))
	if len(a) != 32 || !bytes.Equal(a, h.Deriva([]byte("contrasenya"), []byte("sal de 16 bytes."))) {
		t.Fatal("no és determinista o no fa 32 bytes")
	}
	if bytes.Equal(a, h.Deriva([]byte("contrasenya"), []byte("una altra sal..."))) {
		t.Fatal("la sal no compta")
	}
}

// TestConcurrencia checks that no more than 4 hashes run at once.
func TestConcurrencia(t *testing.T) {
	h := Lleuger()
	var ara, maxim atomic.Int32
	h.dins = func(d int32) {
		n := ara.Add(d)
		for m := maxim.Load(); n > m && !maxim.CompareAndSwap(m, n); m = maxim.Load() {
		}
	}
	var wg sync.WaitGroup
	for range 40 {
		wg.Add(1)
		go func() { defer wg.Done(); h.Deriva([]byte("x"), []byte("sal de 16 bytes.")) }()
	}
	wg.Wait()
	if m := maxim.Load(); m < 1 || m > Concurren {
		t.Fatalf("màxim %d alhora", m)
	}
}
