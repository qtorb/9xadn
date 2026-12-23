//go:build !js

package sqlite

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/qtorb/9xadn/identitat"
)

// Two programs on one database (the server and an order such as
// tanca-sessions) save at the same time: each save reads the version and
// then writes, in one transaction. It must wait for the other, never be
// refused at once (CTO review of PR 183). SYNTHETIC accounts.
func TestDosProcessosAlhora(t *testing.T) {
	path := filepath.Join(t.TempDir(), "comptes.db")
	var hs [2]*Comptes
	for i := range hs {
		h, err := Obre(path)
		if err != nil {
			t.Fatal(err)
		}
		defer h.Tanca()
		hs[i] = h
	}
	const n = 40
	var wg sync.WaitGroup
	errs := make(chan error, 2*n*2)
	for i, h := range hs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range n {
				c := identitat.Compte{Id: fmt.Sprintf("p%d-%d@example.org", i, k), Correu: fmt.Sprintf("p%d-%d@example.org", i, k), Ref: fmt.Sprintf("%08d%08d", i, k)}
				if err := h.Desa(c); err != nil {
					errs <- fmt.Errorf("first save: %w", err)
					continue
				}
				c.Versio = 1
				if err := h.Desa(c); err != nil {
					errs <- fmt.Errorf("second save: %w", err)
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	ids, err := hs[0].Ids()
	if err != nil || len(ids) != 2*n {
		t.Fatalf("%d accounts: %v", len(ids), err)
	}
}

// Opening the database while the server writes (what tanca-sessions does in
// an emergency): Obre reads and then writes in one transaction, and must
// wait its turn, not fail.
func TestObreMentreEscriuen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "comptes.db")
	h, err := Obre(path)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Tanca()
	prou := make(chan struct{})
	fet := make(chan error, 1)
	go func() {
		for k := 0; ; k++ {
			select {
			case <-prou:
				fet <- nil
				return
			default:
			}
			// A server that writes often, not one that never lets go: SQLite
			// gives no turn, and a writer with no pause would starve the open
			// past its 5 seconds of patience.
			time.Sleep(2 * time.Millisecond)
			a := fmt.Sprintf("s%d@example.org", k)
			if err := h.Desa(identitat.Compte{Id: a, Correu: a, Ref: fmt.Sprintf("%016d", k), Sessions: []identitat.Sessio{{Hash: []byte(a)}}}); err != nil {
				fet <- err
				return
			}
		}
	}()
	for i := range 60 {
		o, err := Obre(path)
		if err != nil {
			close(prou)
			t.Fatalf("open %d while the server writes: %v", i+1, err)
		}
		o.Tanca()
	}
	close(prou)
	if err := <-fet; err != nil {
		t.Fatalf("the server, while the database was opened again: %v", err)
	}
}
