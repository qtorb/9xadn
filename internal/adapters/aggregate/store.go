package aggregate

import (
	"aadn/internal/adapters/files"
	"aadn/internal/application"
	"aadn/internal/domain/contribution"
	"aadn/internal/domain/strict"
	"aadn/internal/errs"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Workspace struct {
	application.Observatory
	Root string
}
type store string

func NewWorkspace(root string) (*Workspace, error) {
	if e := files.Dir(root); e != nil {
		return nil, e
	}
	for _, name := range []string{"contributions", "reports"} {
		dir := filepath.Join(root, name)
		if e := os.Mkdir(dir, 0700); e != nil && !os.IsExist(e) {
			return nil, errs.IO("crear almacén", e)
		}
		if e := files.Dir(dir); e != nil {
			return nil, e
		}
	}
	return &Workspace{application.Observatory{Store: store(filepath.Join(root, "contributions", "state.json")), Input: readContribution}, root}, nil
}
func (w *Workspace) ReportsDir() string { return filepath.Join(w.Root, "reports") }
func readContribution(path string) (contribution.Contribution, error) {
	b, e := files.Read(path, contribution.MaxBytes)
	if e != nil {
		return contribution.Contribution{}, e
	}
	return contribution.Unmarshal(b)
}

const maxState = 16 << 20

func (p store) Read() (*application.State, error) {
	s := &application.State{}
	b, e := files.Read(string(p), maxState)
	if errors.Is(e, os.ErrNotExist) {
		s.Accepted = map[string]contribution.Contribution{}
		s.Excluded = map[string]bool{}
		return s, nil
	}
	if e != nil {
		return nil, e
	}
	bad := errs.Invalid("estado dañado, restaure una copia")
	if strict.Decode(b, s) != nil || s.Accepted == nil || s.Excluded == nil || s.Conflict < 0 || s.Duplicate < 0 || s.Rejected < 0 {
		return nil, bad
	}
	for id, c := range s.Accepted {
		if id != c.ContributionID || c.Validate() != nil {
			return nil, bad
		}
	}
	for id, v := range s.Excluded {
		if _, ok := s.Accepted[id]; !ok || !v {
			return nil, bad
		}
	}
	return s, nil
}
func (p store) Update(change func(*application.State) error) error {
	lock := string(p) + ".lock"
	if e := os.Mkdir(lock, 0700); e != nil {
		return errs.IO("almacén bloqueado o sin permisos", e)
	}
	defer os.Remove(lock)
	s, e := p.Read()
	if e != nil {
		return e
	}
	if e = change(s); e != nil {
		return e
	}
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	if len(b) > maxState {
		return errs.Invalid("almacén lleno")
	}
	return files.Write(string(p), b, true)
}
