package identitat

import "strconv"

// EsperaEsborrat is how long a deletion asked from the app waits before
// anything is deleted, and how long the person has to stop it (B6 of doc
// 33; doc 31, P3).
const EsperaEsborrat = 7 * dia

// Esborrat is a deletion of the account and its organism that was asked
// and waits. The two are deleted together: there is no way to ask for one
// of them alone.
type Esborrat struct {
	Inici int64
	Atura []byte // the «No he estat jo» link of the mail
}

// Fi is when the wait is over and nothing can stop it any more.
func (e *Esborrat) Fi() int64 { return e.Inici + EsperaEsborrat }

// DemanaEsborrat asks for the account of the session t and its organism to
// be deleted in 7 days. It needs the password and a second factor again.
// Every session is closed and a mail goes out with the date and a link to
// stop it. It answers with the date. Only an account that holds a place of
// the beta can be deleted this way: the account of the administrator and
// the first organism cannot (ErrEstat, after the credentials are checked,
// so the answer says nothing to who does not have them).
func (s *Servei) DemanaEsborrat(t, contrasenya, codi, ip string) (int64, error) {
	defer s.panyTestimoni(t)()
	var fi int64
	err := s.canvi(t, contrasenya, codi, ip, "esborrat_demanat", func(c *Compte, ara int64) error {
		if c.Placa == "" || c.Esborrat != nil {
			return ErrEstat
		}
		atura, h := nouTestimoni(s.p.Atzar)
		c.Esborrat = &Esborrat{Inici: ara, Atura: h}
		c.Sessions = nil
		fi = c.Esborrat.Fi()
		_ = s.envia("esborrat_demanat", c.Correu, map[string]string{"fi": strconv.FormatInt(fi, 10), "atura": atura})
		return nil
	})
	if err != nil {
		return 0, err
	}
	return fi, nil
}

func (s *Servei) aturaEsborrat(c *Compte) {
	c.Esborrat = nil
	_ = s.envia("esborrat_aturat", c.Correu, nil)
}

// AturaEsborrat stops a deletion from the «No he estat jo» link of its
// mail, without signing in. Whoever asked for it had the password and a
// code: every session is closed. After the 7 days the link is not good.
func (s *Servei) AturaEsborrat(testimoni, ip string) error {
	defer s.panyTestimoni(testimoni)()
	c, err := s.perTestimoni(testimoni, func(c *Compte) []byte {
		if c.Esborrat == nil {
			return nil
		}
		return c.Esborrat.Atura
	})
	if err != nil {
		return err
	}
	if s.p.Rellotge.Ara() >= c.Esborrat.Fi() {
		return ErrTestimoni
	}
	s.aturaEsborrat(&c)
	c.Sessions = nil
	return s.desa(&c, "esborrat_aturat", ip, "correu")
}

// AturaEsborratSessio stops it from an open session.
func (s *Servei) AturaEsborratSessio(t, ip string) error {
	defer s.panyTestimoni(t)()
	ara := s.p.Rellotge.Ara()
	c, err := s.perSessio(t, ara)
	if err != nil {
		return err
	}
	if c.Esborrat == nil || ara >= c.Esborrat.Fi() {
		return ErrEstat
	}
	s.aturaEsborrat(&c)
	return s.desa(&c, "esborrat_aturat", ip, "sessio")
}
