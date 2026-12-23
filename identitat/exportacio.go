package identitat

import (
	"errors"
	"strconv"
)

// ExportacionsHora is how many downloads of the organism an account may ask
// for in an hour (doc 31, P2 point 7).
const ExportacionsHora = 6

// Exportacio counts one download of the organism of the account of the
// session t and writes it in its security log. Past the limit it writes
// nothing and returns ErrEspera with the moment the next one is allowed.
// The organism itself is not here: xen-api asks this before it asks the
// motor, and gives nothing if the answer is no.
func (s *Servei) Exportacio(t, ip string) error {
	defer s.panyTestimoni(t)()
	ara := s.p.Rellotge.Ara()
	c, err := s.perSessio(t, ara)
	if err != nil {
		return err
	}
	es, err := s.p.Comptes.RegistreDes("exportacio", ara-hora)
	if err != nil {
		return err
	}
	n, primera := 0, int64(0)
	for _, e := range es {
		if e.Compte != c.Ref || e.Resultat != "ok" {
			continue
		}
		if n == 0 || e.Ara < primera {
			primera = e.Ara
		}
		n++
	}
	if n >= ExportacionsHora {
		return errors.Join(ErrEspera{primera + hora}, s.repetida("exportacio", &c, "limit"))
	}
	// The first download of the day is told by mail (S17 of the independent
	// review): with a stolen session, the owner knew nothing of it. A mail
	// that cannot go out does not hold the download, and the next one tries.
	if ara >= c.AvisExportacio+dia {
		if err := s.envia("avis_exportacio", c.Correu, map[string]string{"quan": strconv.FormatInt(ara, 10)}); err == nil {
			c.AvisExportacio = ara
			return s.desa(&c, "exportacio", ip, "ok")
		}
	}
	return s.anota("exportacio", &c, ip, "ok")
}
