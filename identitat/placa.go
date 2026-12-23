package identitat

import "errors"

// Errors of PosaPlaca.
var (
	ErrPlacaOcupada = errors.New("identitat: la plaça ja és d'un altre compte")
	ErrTePlaca      = errors.New("identitat: el compte ja té una altra plaça")
)

// PosaPlaca gives the account of reference ref the place placa. It is an
// order of the administrator, for an account that no public sign-up made: a
// place never changes hands here, neither from one account to another nor
// from one place to another. nova is false when the account had it already,
// and then nothing is written.
func (s *Servei) PosaPlaca(ref, placa string) (nova bool, err error) {
	ids, err := s.p.Comptes.Ids()
	if err != nil {
		return false, err
	}
	id := ""
	for _, i := range ids {
		c, err := s.p.Comptes.Llegeix(i)
		if errors.Is(err, ErrNoTrobat) {
			continue
		} else if err != nil {
			return false, err
		}
		if ref != "" && c.Ref == ref {
			id = i
		}
	}
	if id == "" {
		return false, ErrNoTrobat
	}
	// The list of places rules, and Desa checks it again when it writes.
	places, err := s.p.Comptes.Places()
	if err != nil {
		return false, err
	}
	if de, ok := places[placa]; ok && de != id {
		return false, ErrPlacaOcupada
	}
	defer s.panys.agafa(id)()
	c, err := s.p.Comptes.Llegeix(id)
	if err != nil {
		return false, err
	}
	if c.Placa == placa {
		return false, nil
	}
	if c.Placa != "" {
		return false, ErrTePlaca
	}
	c.Placa = placa
	return true, s.desa(&c, "placa", "", placa)
}
