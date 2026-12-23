//go:build !js

// Package sqlite is the Comptes port of identitat on SQLite (doc 20 §4.2):
// one file, WAL mode, 0600, through modernc.org/sqlite (no cgo). Each
// account is one row holding its JSON, with a version column for the
// check of Desa. Every query has parameters; none is built from input.
package sqlite

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/identitat"
	_ "modernc.org/sqlite"
)

// Comptes implements identitat.Comptes.
type Comptes struct{ db *sql.DB }

const esquema = `
CREATE TABLE IF NOT EXISTS comptes (id TEXT PRIMARY KEY, versio INTEGER NOT NULL, dades BLOB NOT NULL) STRICT;
CREATE TABLE IF NOT EXISTS registre (n INTEGER PRIMARY KEY, dades BLOB NOT NULL) STRICT;
CREATE TABLE IF NOT EXISTS testimonis (hash BLOB PRIMARY KEY, id TEXT NOT NULL) STRICT, WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS places (placa TEXT PRIMARY KEY, compte TEXT NOT NULL UNIQUE) STRICT, WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS testimonis_id ON testimonis (id);`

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
	db, err := sql.Open("sqlite", "file:"+path+"?_txlock=immediate&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(FULL)&_pragma=secure_delete(1)&_pragma=temp_store(MEMORY)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(esquema); err != nil {
		db.Close()
		return nil, err
	}
	s := &Comptes{db: db}
	if err := s.columnesRegistre(); err != nil {
		db.Close()
		return nil, err
	}
	if err := s.reindexa(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// reindexa writes the index of tokens again from the accounts, in one
// transaction. It runs when the database is opened: a database from before
// the index gets it, and an index is never trusted from one run to the next.
func (s *Comptes) reindexa() (err error) {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()
	rows, err := tx.Query(`SELECT dades FROM comptes`)
	if err != nil {
		return err
	}
	var cs []identitat.Compte
	for rows.Next() {
		var b []byte
		var c identitat.Compte
		if err = rows.Scan(&b); err == nil {
			err = json.Unmarshal(b, &c)
		}
		if err != nil {
			rows.Close()
			return err
		}
		cs = append(cs, c)
	}
	if err = cmp.Or(rows.Err(), rows.Close()); err != nil {
		return err
	}
	if _, err = tx.Exec(`DELETE FROM testimonis`); err != nil {
		return err
	}
	for i := range cs {
		if err = indexa(tx, &cs[i]); err != nil {
			return err
		}
		// A database from before the table of places: the place an account
		// says is written, unless the table already says otherwise.
		if err = ocupa(tx, &cs[i], false); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// indexa writes the tokens of c to the index, inside tx. A hash that
// another account already holds is an error: tokens are random, so it means
// a broken database, and no session may ever point at two accounts.
func indexa(tx *sql.Tx, c *identitat.Compte) error {
	if _, err := tx.Exec(`DELETE FROM testimonis WHERE id = ?`, c.Id); err != nil {
		return err
	}
	for _, h := range c.Testimonis() {
		if _, err := tx.Exec(`INSERT INTO testimonis (hash, id) VALUES (?, ?) ON CONFLICT (hash) DO NOTHING`, h, c.Id); err != nil {
			return err
		}
		var id string
		if err := tx.QueryRow(`SELECT id FROM testimonis WHERE hash = ?`, h).Scan(&id); err != nil {
			return err
		}
		if id != c.Id {
			return fmt.Errorf("%w: un testimoni és a dos comptes", identitat.ErrRegistre)
		}
	}
	return nil
}

// PerTestimoni implements identitat.Comptes with the index: one row read,
// however many accounts there are.
func (s *Comptes) PerTestimoni(h []byte) (identitat.Compte, error) {
	var b []byte
	err := s.db.QueryRow(`SELECT c.dades FROM testimonis t JOIN comptes c ON c.id = t.id WHERE t.hash = ?`, h).Scan(&b)
	if errors.Is(err, sql.ErrNoRows) {
		return identitat.Compte{}, identitat.ErrNoTrobat
	} else if err != nil {
		return identitat.Compte{}, err
	}
	var c identitat.Compte
	if err = json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	return c, posaPlaca(s.db, &c)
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

// CopiaCompte writes at path, which must not exist, a database with only the
// account of reference ref and the entries of the security log that are its
// own (S24, doc 31 P3.4): the copy that may leave the server. It is written
// new, never cut from a whole one, so no page of another account can be in
// it. The entries keep their numbers and hashes, but the chain has holes:
// only the whole database can be verified.
func (s *Comptes) CopiaCompte(path, ref string) (err error) {
	ids, err := s.Ids()
	if err != nil {
		return err
	}
	var un *identitat.Compte
	for _, id := range ids {
		c, err := s.Llegeix(id)
		if errors.Is(err, identitat.ErrNoTrobat) {
			continue
		} else if err != nil {
			return err
		}
		if ref != "" && c.Ref == ref {
			un = &c
		}
	}
	if un == nil {
		return identitat.ErrNoTrobat
	}
	r, err := s.Registre()
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	f.Close()
	defer func() {
		if err != nil {
			os.Remove(path)
		}
	}()
	d, err := Obre(path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, d.Tanca()) }()
	un.Versio = 0
	if err := d.Desa(*un); err != nil {
		return err
	}
	for _, e := range r {
		if e.Compte == ref {
			if err := d.Afegeix(e); err != nil {
				return err
			}
		}
	}
	return nil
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
	if err = json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	return c, posaPlaca(s.db, &c)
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

func (s *Comptes) Desa(c identitat.Compte) (err error) {
	v := c.Versio
	c.Versio++
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	// The account and its index of tokens change together or not at all.
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()
	var r sql.Result
	if v == 0 {
		r, err = tx.Exec(`INSERT INTO comptes (id, versio, dades) VALUES (?, 1, ?) ON CONFLICT (id) DO NOTHING`, c.Id, b)
	} else {
		r, err = tx.Exec(`UPDATE comptes SET versio = ?, dades = ? WHERE id = ? AND versio = ?`, c.Versio, b, c.Id, v)
	}
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		err = identitat.ErrConflicte
		return err
	}
	if err = indexa(tx, &c); err != nil {
		return err
	}
	if err = ocupa(tx, &c, true); err != nil {
		return err
	}
	return tx.Commit()
}

// Esborra implements identitat.Comptes: the account, its tokens and its row
// in the table of places go in one transaction. It is the only thing here
// that frees a place, and the caller has seen its folder empty.
func (s *Comptes) Esborra(id string, versio int64) (err error) {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()
	r, err := tx.Exec(`DELETE FROM comptes WHERE id = ? AND versio = ?`, id, versio)
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		err = identitat.ErrConflicte
		return err
	}
	if _, err = tx.Exec(`DELETE FROM testimonis WHERE id = ?`, id); err != nil {
		return err
	}
	if _, err = tx.Exec(`DELETE FROM places WHERE compte = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// Neteja implements identitat.Comptes: the free space of the file and the
// WAL may hold what was erased. VACUUM writes the file again without it, and
// the WAL is emptied. A reader in another process can hold the WAL: then it
// is an error, and the caller tries again. VACUUM builds the new file in
// memory (temp_store): a temporary one would leave the accounts on the disk.
func (s *Comptes) Neteja() error {
	if _, err := s.db.Exec(`VACUUM`); err != nil {
		return err
	}
	var ocupat, n, fetes int
	if err := s.db.QueryRow(`PRAGMA wal_checkpoint(TRUNCATE)`).Scan(&ocupat, &n, &fetes); err != nil {
		return err
	}
	if ocupat != 0 {
		return errors.New("sqlite: el WAL està ocupat")
	}
	return nil
}

// ocupa writes the place of c in the table of places, inside tx. The table
// is apart from the accounts on purpose: a version of the program from
// before the places rewrites an account without the field, and the place
// would look free with the organism of that person still in its folder.
// Nothing here frees a place: only Esborra does. With estricte, a place of another account,
// or another place for this account, is identitat.ErrPlaca; without it
// (when the database is opened) the row that is there stays.
func ocupa(tx *sql.Tx, c *identitat.Compte, estricte bool) error {
	if c.Placa == "" {
		return nil
	}
	if _, err := tx.Exec(`INSERT INTO places (placa, compte) VALUES (?, ?) ON CONFLICT DO NOTHING`, c.Placa, c.Id); err != nil {
		return err
	}
	if !estricte {
		return nil
	}
	var id string
	// No row: the account already had another place, and that one stays.
	if err := tx.QueryRow(`SELECT compte FROM places WHERE placa = ?`, c.Placa).Scan(&id); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if id != c.Id {
		return identitat.ErrPlaca
	}
	return nil
}

// consulta is what both the database and a transaction can do.
type consulta interface {
	QueryRow(query string, args ...any) *sql.Row
}

// posaPlaca gives c the place the table says, or none: the table rules.
func posaPlaca(q consulta, c *identitat.Compte) error {
	c.Placa = ""
	err := q.QueryRow(`SELECT placa FROM places WHERE compte = ?`, c.Id).Scan(&c.Placa)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return err
}

// Places implements identitat.Comptes.
func (s *Comptes) Places() (map[string]string, error) {
	rows, err := s.db.Query(`SELECT placa, compte FROM places`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]string{}
	for rows.Next() {
		var p, id string
		if err := rows.Scan(&p, &id); err != nil {
			return nil, err
		}
		m[p] = id
	}
	return m, rows.Err()
}

func (s *Comptes) Afegeix(e identitat.Entrada) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO registre (n, dades, compte, tipus, ara) VALUES (?, ?, ?, ?, ?)`, e.N, b, e.Compte, e.Tipus, e.Ara)
	return err
}

// columnesRegistre gives the log the columns its two bounded queries need
// (S3 of the independent review): the account, the kind and the time of
// each entry, copied out of its JSON, with an index for each query. A
// database from before gets them when it is opened; the entries themselves,
// and so the chain, are not touched.
func (s *Comptes) columnesRegistre() (err error) {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()
	rows, err := tx.Query(`SELECT name FROM pragma_table_info('registre')`)
	if err != nil {
		return err
	}
	te := map[string]bool{}
	for rows.Next() {
		var n string
		if err = rows.Scan(&n); err != nil {
			rows.Close()
			return err
		}
		te[n] = true
	}
	if err = cmp.Or(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for _, c := range []string{"compte TEXT", "tipus TEXT", "ara INTEGER"} {
		if !te[strings.Fields(c)[0]] {
			if _, err = tx.Exec(`ALTER TABLE registre ADD COLUMN ` + c); err != nil {
				return err
			}
		}
	}
	// Entries written before the columns were there.
	rows, err = tx.Query(`SELECT n, dades FROM registre WHERE tipus IS NULL`)
	if err != nil {
		return err
	}
	var vells []identitat.Entrada
	for rows.Next() {
		var n int64
		var b []byte
		var e identitat.Entrada
		if err = rows.Scan(&n, &b); err == nil {
			err = json.Unmarshal(b, &e)
		}
		if err == nil && e.N != n {
			err = fmt.Errorf("%w: fila %d", identitat.ErrRegistre, n)
		}
		if err != nil {
			rows.Close()
			return err
		}
		vells = append(vells, e)
	}
	if err = cmp.Or(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for _, e := range vells {
		if _, err = tx.Exec(`UPDATE registre SET compte = ?, tipus = ?, ara = ? WHERE n = ?`, e.Compte, e.Tipus, e.Ara, e.N); err != nil {
			return err
		}
	}
	for _, q := range []string{
		`CREATE INDEX IF NOT EXISTS registre_compte ON registre (compte, n)`,
		`CREATE INDEX IF NOT EXISTS registre_tipus ON registre (tipus, ara)`,
	} {
		if _, err = tx.Exec(q); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Comptes) entrades(q string, args ...any) ([]identitat.Entrada, error) {
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var r []identitat.Entrada
	for rows.Next() {
		var b []byte
		var e identitat.Entrada
		if err := rows.Scan(&b); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(b, &e); err != nil {
			return nil, err
		}
		r = append(r, e)
	}
	return r, rows.Err()
}

// RegistreDe reads the last max entries of one account through the index
// (compte, n): what the others wrote is not read.
func (s *Comptes) RegistreDe(ref string, max int) ([]identitat.Entrada, error) {
	r, err := s.entrades(`SELECT dades FROM registre WHERE compte = ? ORDER BY n DESC LIMIT ?`, ref, max)
	slices.Reverse(r)
	return r, err
}

// RegistreDes reads the entries of one kind after des through the index
// (tipus, ara).
func (s *Comptes) RegistreDes(tipus string, des int64) ([]identitat.Entrada, error) {
	return s.entrades(`SELECT dades FROM registre WHERE tipus = ? AND ara > ? ORDER BY n`, tipus, des)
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
