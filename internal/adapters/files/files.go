package files

import (
	"aadn/internal/domain/ids"
	"aadn/internal/domain/inventory"
	"aadn/internal/domain/snapshot"
	"aadn/internal/domain/strict"
	"aadn/internal/domain/taxonomy"
	"aadn/internal/errs"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func Dir(path string) error {
	st, e := os.Lstat(path)
	if e != nil {
		return errs.IO("directorio inaccesible", e)
	}
	if !st.IsDir() {
		return errs.Invalid("se requiere un directorio sin enlaces")
	}
	return nil
}
func Read(path string, max int64) ([]byte, error) {
	st, e := os.Lstat(path)
	if e != nil {
		return nil, errs.IO("compruebe el archivo y sus permisos", e)
	}
	if !st.Mode().IsRegular() || st.Size() > max {
		return nil, errs.Invalid("archivo no regular o demasiado grande")
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, errs.IO("lectura", e)
	}
	defer f.Close()
	current, e := f.Stat()
	if e != nil || !os.SameFile(st, current) {
		return nil, errs.IO("archivo cambiado", e)
	}
	b, e := io.ReadAll(io.LimitReader(f, max+1))
	if e != nil {
		return nil, errs.IO("lectura", e)
	}
	if int64(len(b)) > max {
		return nil, errs.Invalid("archivo demasiado grande")
	}
	return b, nil
}

// Publish complete files only. Hard links provide create-if-absent semantics.
func Write(path string, b []byte, replace bool) error {
	dir := filepath.Dir(path)
	if e := Dir(dir); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".aadn-*.tmp")
	if e != nil {
		return errs.IO("crear temporal", e)
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e == nil {
		if replace {
			e = os.Rename(f.Name(), path)
		} else {
			e = os.Link(f.Name(), path)
		}
	}
	if e != nil {
		return errs.IO("compruebe permisos y destino", e)
	}
	return nil
}
func Taxonomy(path string) (*taxonomy.Taxonomy, error) {
	b, e := Read(path, 1<<20)
	if e != nil {
		return nil, e
	}
	t, e := taxonomy.Parse(b)
	if e != nil {
		return nil, errs.Invalid("taxonomía inválida")
	}
	return t, nil
}
func Inventory(path string) (inventory.Inventory, error) {
	var i inventory.Inventory
	b, e := Read(path, inventory.MaxBytes)
	if e != nil {
		return i, e
	}
	if strict.Decode(b, &i) != nil {
		return i, errs.Invalid("JSON de inventario inválido")
	}
	if i.Schema != "aadn-inventory/1" {
		return i, errs.Incompat("use aadn-inventory/1")
	}
	if i.Validate() != nil {
		return i, errs.Invalid("revise productos, categorías, capacidades y cobertura")
	}
	return i, nil
}
func SaveAtomic(path string, s snapshot.Snapshot) error {
	if snapshot.Seal(&s) != nil || s.Validate() != nil {
		return errs.Invalid("instantánea inválida")
	}
	b, e := json.MarshalIndent(s, "", "  ")
	if e != nil {
		return e
	}
	return Write(path, b, false)
}
func Load(path string) (snapshot.Snapshot, error) {
	var s snapshot.Snapshot
	b, e := Read(path, 8<<20)
	if e != nil {
		return s, e
	}
	if strict.Decode(b, &s) != nil {
		return s, errs.Invalid("JSON de instantánea corrupto")
	}
	if s.Schema != "aadn-snapshot/1" || s.TaxonomyVersion != "0.1" {
		return s, errs.Incompat("use snapshot/1 y taxonomía 0.1")
	}
	if s.Validate() != nil {
		return s, errs.Invalid("instantánea dañada, restaure una copia")
	}
	return s, nil
}
func Find(ws, id string) (snapshot.Snapshot, error) {
	dir := filepath.Join(ws, "snapshots")
	if ids.Validate(id) != nil {
		return snapshot.Snapshot{}, errs.Invalid("ID inválido")
	}
	if e := Dir(dir); e != nil {
		return snapshot.Snapshot{}, e
	}
	s, e := Load(filepath.Join(dir, id+".json"))
	if e == nil && s.LocalSnapshotID != id {
		return s, errs.Invalid("ID inconsistente")
	}
	return s, e
}
func List(dir string) ([]snapshot.Snapshot, error) {
	if e := Dir(dir); e != nil {
		return nil, e
	}
	list, e := os.ReadDir(dir)
	if e != nil {
		return nil, errs.IO("historial", e)
	}
	var out []snapshot.Snapshot
	for _, f := range list {
		if strings.HasSuffix(f.Name(), ".json") {
			s, e := Find(filepath.Dir(dir), strings.TrimSuffix(f.Name(), ".json"))
			if e != nil {
				return nil, e
			}
			out = append(out, s)
		}
	}
	return out, nil
}
