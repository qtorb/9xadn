package identitat

import (
	"errors"
	"strconv"
)

// TancaSessions closes every session and every sign-in half done of every
// account, and logs it: the emergency order of the breach procedure (doc
// 33). It can run next to the server, from another process: an account the
// server saved in between is read and closed again, and a log entry that
// lost its place in the chain is written again.
func (s *Servei) TancaSessions() (comptes, sessions int, err error) {
	ids, err := s.p.Comptes.Ids()
	if err != nil {
		return 0, 0, err
	}
	for _, id := range ids {
		n, err := s.tancaSessionsDe(id)
		if err != nil {
			return comptes, sessions, err
		}
		if n > 0 {
			comptes, sessions = comptes+1, sessions+n
		}
	}
	res := strconv.Itoa(comptes) + " comptes, " + strconv.Itoa(sessions) + " sessions"
	return comptes, sessions, s.insisteix(func() error { return s.anota("sessions_tancades", nil, "", res) })
}

const intentsEmergencia = 5

func (s *Servei) insisteix(f func() error) (err error) {
	for range intentsEmergencia {
		if err = f(); err == nil {
			return nil
		}
	}
	return err
}

func (s *Servei) tancaSessionsDe(id string) (n int, err error) {
	defer s.panys.agafa(id)()
	var c Compte
	err = s.insisteix(func() error {
		var err error
		if c, err = s.p.Comptes.Llegeix(id); err != nil {
			if errors.Is(err, ErrNoTrobat) {
				n = 0
				return nil
			}
			return err
		}
		if n = len(c.Sessions); n == 0 && c.Repte == nil && c.CodiCorreu == nil {
			return nil
		}
		c.Sessions, c.Repte, c.CodiCorreu = nil, nil, nil
		return s.p.Comptes.Desa(c)
	})
	if err != nil || n == 0 {
		return n, err
	}
	return n, s.insisteix(func() error { return s.anota("sessions_tancades", &c, "", "ordre") })
}
