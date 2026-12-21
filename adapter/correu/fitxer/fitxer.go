// Package fitxer is the Correu port of identitat for development and tests:
// each mail is a JSON file (0600) in a folder, numbered in order. The
// files hold the tokens of the links, as a real mail would: the folder is
// for test machines only, never for production.
package fitxer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/qtorb/9xadn/identitat"
)

// Correu implements identitat.Correu.
type Correu struct {
	mu  sync.Mutex
	dir string
	n   int
	Err error // when set, Envia fails with it (tests)
}

// Nou writes into dir, which must exist.
func Nou(dir string) *Correu { return &Correu{dir: dir} }

func (c *Correu) Envia(m identitat.Missatge) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Err != nil {
		return c.Err
	}
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	c.n++
	return os.WriteFile(filepath.Join(c.dir, fmt.Sprintf("%06d.json", c.n)), b, 0o600)
}

// Tots reads back every mail written, in order.
func (c *Correu) Tots() ([]identitat.Missatge, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []identitat.Missatge
	for i := 1; i <= c.n; i++ {
		b, err := os.ReadFile(filepath.Join(c.dir, fmt.Sprintf("%06d.json", i)))
		if err != nil {
			return nil, err
		}
		var m identitat.Missatge
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}
