//go:build !js

// Package sqlite is the Comptes port of identitat on SQLite (doc 20 §4.2):
// one file, WAL mode, 0600, through modernc.org/sqlite (no cgo). Each
// account is one row holding its JSON, with a version column for the
// check of Desa. Every query has parameters; none is built from input.
package sqlite

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/qtorb/9xadn/identitat"
	_ "modernc.org/sqlite"
)

// Comptes implements identitat.Comptes.
type Comptes struct{ db *sql.DB }

const esquema = `
CREATE TABLE IF NOT EXISTS comptes (id TEXT PRIMARY KEY, versio INTEGER NOT NULL, dades BLOB NOT NULL) STRICT;
CREATE TABLE IF NOT EXISTS registre (n INTEGER PRIMARY KEY, dades BLOB NOT NULL) STRICT;`

// Obre opens or creates the database at path, with mode 0600.
func Obre(path string) (*Comptes, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	f.Close()
	if err := os.Chmod(path, 0o600); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(FULL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(esquema); err != nil {
		db.Close()
		return nil, err
	}
	return &Comptes{db: db}, nil
}

// Copia writes a consistent copy of the database to path, which must not
// exist (VACUUM INTO), while the server keeps running. The file is created
// empty and 0600 first, so the copy is never readable by others (E21b: the
// daily copy, encrypted with age before it leaves the folder).
func (s *Comptes) Copia(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	f.Close()
	if _, err := s.db.Exec("VACUUM INTO ?", path); err != nil {
		os.Remove(path)
		return err
	}
	return os.Chmod(path, 0o600)
}

// Tanca closes the database.
func (s *Comptes) Tanca() error { return s.db.Close() }

func (s *Comptes) Llegeix(id string) (identitat.Compte, error) {
	var b []byte
	err := s.db.QueryRow(`SELECT dades FROM comptes WHERE id = ?`, id).Scan(&b)
	if errors.Is(err, sql.ErrNoRows) {
		return identitat.Compte{}, identitat.ErrNoTrobat
	} else if err != nil {
		return identitat.Compte{}, err
	}
	var c identitat.Compte
	err = json.Unmarshal(b, &c)
	return c, err
}

func (s *Comptes) Ids() ([]string, error) {
	rows, err := s.db.Query(`SELECT id FROM comptes ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Comptes) Desa(c identitat.Compte) error {
	v := c.Versio
	c.Versio++
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	var r sql.Result
	if v == 0 {
		r, err = s.db.Exec(`INSERT INTO comptes (id, versio, dades) VALUES (?, 1, ?) ON CONFLICT (id) DO NOTHING`, c.Id, b)
	} else {
		r, err = s.db.Exec(`UPDATE comptes SET versio = ?, dades = ? WHERE id = ? AND versio = ?`, c.Versio, b, c.Id, v)
	}
	if err != nil {
		return err
	}
	if n, err := r.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return identitat.ErrConflicte
	}
	return nil
}

func (s *Comptes) Afegeix(e identitat.Entrada) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO registre (n, dades) VALUES (?, ?)`, e.N, b)
	return err
}

func (s *Comptes) Darrera() (identitat.Entrada, bool, error) {
	var b []byte
	err := s.db.QueryRow(`SELECT dades FROM registre ORDER BY n DESC LIMIT 1`).Scan(&b)
	if errors.Is(err, sql.ErrNoRows) {
		return identitat.Entrada{}, false, nil
	} else if err != nil {
		return identitat.Entrada{}, false, err
	}
	var e identitat.Entrada
	err = json.Unmarshal(b, &e)
	return e, err == nil, err
}

func (s *Comptes) Registre() ([]identitat.Entrada, error) {
	rows, err := s.db.Query(`SELECT n, dades FROM registre ORDER BY n`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var r []identitat.Entrada
	for rows.Next() {
		var n int64
		var b []byte
		if err := rows.Scan(&n, &b); err != nil {
			return nil, err
		}
		var e identitat.Entrada
		if err := json.Unmarshal(b, &e); err != nil {
			return nil, err
		}
		if e.N != n {
			return nil, fmt.Errorf("%w: fila %d", identitat.ErrRegistre, n)
		}
		r = append(r, e)
	}
	return r, rows.Err()
}
