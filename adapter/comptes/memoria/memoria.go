// Package memoria is the Comptes port of identitat in memory, for tests.
// It keeps copies, so the caller never shares a slice with the store.
package memoria

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"sync"

	"github.com/qtorb/9xadn/identitat"
)

// Comptes implements identitat.Comptes.
type Comptes struct {
	mu       sync.Mutex
	comptes  map[string][]byte
	places   map[string]string // place → id, apart from the accounts
	registre []identitat.Entrada
}

// Nou returns an empty store.
func Nou() *Comptes { return &Comptes{comptes: map[string][]byte{}, places: map[string]string{}} }

// posaPlaca gives c the place the list says, or none: the list rules.
func (m *Comptes) posaPlaca(c *identitat.Compte) {
	c.Placa = ""
	for p, id := range m.places {
		if id == c.Id {
			c.Placa = p
		}
	}
}

// Places implements identitat.Comptes.
func (m *Comptes) Places() (map[string]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return maps.Clone(m.places), nil
}

func (m *Comptes) Llegeix(id string) (identitat.Compte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.comptes[id]
	if !ok {
		return identitat.Compte{}, identitat.ErrNoTrobat
	}
	var c identitat.Compte
	if err := json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	m.posaPlaca(&c)
	return c, nil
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
				m.posaPlaca(&c)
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
	// The place, as the database does it: of the first account stored with
	// it, never freed here, and one for each account.
	if c.Placa != "" {
		seva := ""
		for p, id := range m.places {
			if id == c.Id {
				seva = p
			}
		}
		if de, ok := m.places[c.Placa]; (ok && de != c.Id) || (seva != "" && seva != c.Placa) {
			return identitat.ErrPlaca
		}
	}
	c.Versio++
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	m.comptes[c.Id] = b
	if c.Placa != "" {
		m.places[c.Placa] = c.Id
	}
	return nil
}

// Esborra implements identitat.Comptes.
func (m *Comptes) Esborra(id string, versio int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var old identitat.Compte
	if b, ok := m.comptes[id]; !ok {
		return identitat.ErrConflicte
	} else if err := json.Unmarshal(b, &old); err != nil {
		return err
	}
	if old.Versio != versio {
		return identitat.ErrConflicte
	}
	delete(m.comptes, id)
	maps.DeleteFunc(m.places, func(_, de string) bool { return de == id })
	return nil
}

// Neteja implements identitat.Comptes: memory leaves nothing behind.
func (m *Comptes) Neteja() error { return nil }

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
