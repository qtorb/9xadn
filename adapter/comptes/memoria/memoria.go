// Package memoria is the Comptes port of identitat in memory, for tests.
// It keeps copies, so the caller never shares a slice with the store.
package memoria

import (
	"bytes"
	"encoding/json"
	"slices"
	"sync"

	"github.com/qtorb/9xadn/identitat"
)

// Comptes implements identitat.Comptes.
type Comptes struct {
	mu       sync.Mutex
	comptes  map[string][]byte
	registre []identitat.Entrada
}

// Nou returns an empty store.
func Nou() *Comptes { return &Comptes{comptes: map[string][]byte{}} }

func (m *Comptes) Llegeix(id string) (identitat.Compte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.comptes[id]
	if !ok {
		return identitat.Compte{}, identitat.ErrNoTrobat
	}
	var c identitat.Compte
	err := json.Unmarshal(b, &c)
	return c, err
}

// PerTestimoni reads every account: this store is for tests and one process.
func (m *Comptes) PerTestimoni(h []byte) (identitat.Compte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, b := range m.comptes {
		var c identitat.Compte
		if err := json.Unmarshal(b, &c); err != nil {
			return identitat.Compte{}, err
		}
		for _, x := range c.Testimonis() {
			if bytes.Equal(x, h) {
				return c, nil
			}
		}
	}
	return identitat.Compte{}, identitat.ErrNoTrobat
}

func (m *Comptes) Ids() ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ids := make([]string, 0, len(m.comptes))
	for id := range m.comptes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids, nil
}

func (m *Comptes) Desa(c identitat.Compte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var v int64
	if b, ok := m.comptes[c.Id]; ok {
		var old identitat.Compte
		if err := json.Unmarshal(b, &old); err != nil {
			return err
		}
		v = old.Versio
	}
	if v != c.Versio {
		return identitat.ErrConflicte
	}
	c.Versio++
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	m.comptes[c.Id] = b
	return nil
}

func (m *Comptes) Afegeix(e identitat.Entrada) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.registre = append(m.registre, e)
	return nil
}

func (m *Comptes) Darrera() (identitat.Entrada, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.registre) == 0 {
		return identitat.Entrada{}, false, nil
	}
	return m.registre[len(m.registre)-1], true, nil
}

func (m *Comptes) Registre() ([]identitat.Entrada, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.registre), nil
}

func (m *Comptes) RegistreDe(ref string, max int) ([]identitat.Entrada, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var r []identitat.Entrada
	for _, e := range m.registre {
		if e.Compte == ref {
			r = append(r, e)
		}
	}
	if len(r) > max {
		r = r[len(r)-max:]
	}
	return r, nil
}

func (m *Comptes) RegistreDes(tipus string, des int64) ([]identitat.Entrada, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var r []identitat.Entrada
	for _, e := range m.registre {
		if e.Tipus == tipus && e.Ara > des {
			r = append(r, e)
		}
	}
	return r, nil
}

// Altera replaces entry i of the log, for the test that a broken chain shows.
func (m *Comptes) Altera(i int, e identitat.Entrada) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.registre[i] = e
}
