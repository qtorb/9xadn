package identitat

import (
	"errors"
	"slices"
	"strconv"
)

// The delayed recovery (doc 20 §10, CTO31, and CTO54.2 for v0.1): for
// someone who has lost the phone and has no recovery code. The mail starts it;
// then 7 days of warnings that any open session or the «No he estat jo»
// link stops; then a final link; then a new password and a new TOTP. There
// is no way, by command, page or route, to release it early or shorten the
// wait: only this state machine.
const (
	esperaRecuperacio     = 7 * dia
	esperaFre             = 14 * dia
	recuperacionsMax      = 3
	finestraRecuperacions = 30 * dia
	bloqueigRecuperacions = 30 * dia
	confirmaVida          = 7 * dia // the final link, after the wait
	alliberaVida          = 30 * minut
)

// DiesAvis are the days of a wait of w days on which a warning goes out:
// 0, 1, 3, 5… and the last two. For 7 days: 0, 1, 3, 5, 6, 7.
func DiesAvis(w int) []int {
	d := []int{0}
	for i := 1; i <= w-2; i += 2 {
		d = append(d, i)
	}
	for _, i := range []int{w - 1, w} {
		if i > 0 && !slices.Contains(d, i) {
			d = append(d, i)
		}
	}
	return d
}

// fre says whether the global brake is on: too many requests in a day.
func (s *Servei) fre(ara int64, ref string) (bool, error) {
	if s.cfg.FreLlindar <= 0 {
		return false, nil
	}
	// Only the requests of the last day are read, not the whole log (S3).
	r, err := s.p.Comptes.RegistreDes("recuperacio_demanada", ara-dia)
	if err != nil {
		return false, err
	}
	// Distinct accounts, and this one: an account that asks, is stopped and
	// asks again counts once.
	comptes := map[string]bool{ref: true}
	for _, e := range r {
		if e.Resultat == "en_espera" {
			comptes[e.Compte] = true
		}
	}
	// The threshold grows with the number of accounts (S8 of the independent
	// review): with open sign-up, three accounts of one person must not be
	// enough to make everyone wait 14 days.
	ids, err := s.p.Comptes.Ids()
	if err != nil {
		return false, err
	}
	llindar := max(s.cfg.FreLlindar, (len(ids)*frePercent+99)/100)
	return len(comptes) >= llindar, nil
}

// frePercent is the share of all accounts, in percent, that must ask for a
// recovery in a day for the brake to go on, when that is more than
// Config.FreLlindar.
const frePercent = 10

// alertaFre writes the brake to the log and warns the operator, once a day
// at most: with the brake on, every further request used to send one more
// mail (S8).
func (s *Servei) alertaFre(ara int64) error {
	r, err := s.p.Comptes.RegistreDes("fre_global", ara-dia)
	if err != nil || len(r) > 0 {
		return err
	}
	if s.cfg.Alerta != "" {
		_ = s.envia("fre_global", s.cfg.Alerta, nil)
	}
	return s.anota("fre_global", nil, "", "14_dies")
}

// DemanaRecuperacio starts a delayed recovery. It answers the same whether
// the account exists or not, and whatever happens next.
func (s *Servei) DemanaRecuperacio(correu, ip string) error {
	defer s.panyAdreca(correu)()
	ara := s.p.Rellotge.Ara()
	id, err := NormalitzaCorreu(correu)
	if err != nil {
		return nil
	}
	c, err := s.llegeixViu(id)
	if errors.Is(err, ErrNoTrobat) {
		return s.desconegut("recuperacio_demanada")
	} else if err != nil {
		return err
	}
	if segonDe(&c) == SegonCorreu {
		// No app to lose, so nothing to wait for: the mailbox is enough, and
		// the link of a reset goes out. The answer does not say so.
		return s.enviaRestabliment(&c, ara, ip)
	}
	switch {
	case c.Esborrat != nil:
		// It would end after the account is gone. The link of the mail
		// stops the erasure, and then a recovery can be asked for.
		return s.repetida("recuperacio_demanada", &c, "esborrat_en_curs")
	case !c.Diferida:
		return s.repetida("recuperacio_demanada", &c, "desactivada")
	case c.Recuperacio != nil:
		return s.repetida("recuperacio_demanada", &c, "ja_en_curs")
	case ara < c.RecBloqFins:
		return s.repetida("recuperacio_demanada", &c, "bloquejada")
	}
	if c.Recuperacions = recents(c.Recuperacions, ara-finestraRecuperacions); len(c.Recuperacions) >= recuperacionsMax {
		c.RecBloqFins = ara + bloqueigRecuperacions
		_ = s.envia("recuperacio_limit", c.Correu, nil)
		return s.desa(&c, "recuperacio_demanada", ip, "limit")
	}
	fre, err := s.fre(ara, c.Ref)
	if err != nil {
		return err
	}
	c.Recuperacions = append(c.Recuperacions, ara)
	c.Recuperacio = &Recuperacio{Inici: ara, Espera: esperaRecuperacio}
	if fre {
		c.Recuperacio.Espera = esperaFre
		if err := s.alertaFre(ara); err != nil {
			return err
		}
	}
	if _, err := s.avisa(&c, ara); err != nil {
		// The request stands; the next round of Avisos sends the warning.
		_ = s.anota("recuperacio_avis", &c, "", "correu fallat")
	}
	return s.desa(&c, "recuperacio_demanada", ip, "en_espera")
}

// avisa sends the warning due now, if any: a new «No he estat jo» link in
// each, and on the last day the final link too. After a gap (the server was
// down) it sends one warning for the latest day due, not one per day missed.
func (s *Servei) avisa(c *Compte, ara int64) (bool, error) {
	r := c.Recuperacio
	w := int(r.Espera / dia)
	passats := int((ara - r.Inici) / dia)
	deu := -1
	for _, d := range DiesAvis(w) {
		if d <= passats && !slices.Contains(r.Avisos, d) {
			deu = d
		}
	}
	if deu < 0 {
		return false, nil
	}
	atura, ha := nouTestimoni(s.p.Atzar)
	vars := map[string]string{"atura": atura, "dia": strconv.Itoa(deu), "dies": strconv.Itoa(w), "fi": strconv.FormatInt(r.Fi(), 10)}
	plantilla := "recuperacio_avis"
	var hc []byte
	if deu == w {
		var conf string
		conf, hc = nouTestimoni(s.p.Atzar)
		vars["confirma"], plantilla = conf, "recuperacio_final"
	}
	if err := s.envia(plantilla, c.Correu, vars); err != nil {
		return false, err
	}
	r.Atura = append(r.Atura, ha)
	if hc != nil {
		r.Confirma = hc
	}
	for _, d := range DiesAvis(w) {
		if d <= deu && !slices.Contains(r.Avisos, d) {
			r.Avisos = append(r.Avisos, d)
		}
	}
	return true, nil
}

// caducada says whether a recovery has run out: the final link unused for 7
// days after the wait, or the release step left for more than 30 minutes.
func caducada(r *Recuperacio, ara int64) bool {
	if r.Allibera != nil {
		return ara >= r.Allibera.Fins
	}
	return ara >= r.Fi()+confirmaVida
}

// Avisos is the round the server runs every minute: it sends the warnings
// due and closes the recoveries that ran out.
func (s *Servei) Avisos() error {
	ara := s.p.Rellotge.Ara()
	errDesc := s.buidaDesconeguts(ara)
	ids, err := s.p.Comptes.Ids()
	if err != nil {
		return err
	}
	errs := []error{errDesc}
	for _, id := range ids {
		esborrat, es := s.avisosDe(id, ara)
		errs = append(errs, es...)
		if esborrat {
			s.oblidaAlta(id)
		}
	}
	errs = append(errs, s.netejaEsborrats(ara))
	return errors.Join(errs...)
}

// avisosDe is the round of one account, with its lock and no other.
func (s *Servei) avisosDe(id string, ara int64) (esborrat bool, errs []error) {
	defer s.panys.agafa(id)()
	c, err := s.p.Comptes.Llegeix(id)
	if err != nil {
		return false, []error{err}
	}
	if c.Esborrat != nil {
		esborrat, err := s.esborratDe(&c, ara)
		return esborrat, []error{err}
	}
	if c.Recuperacio == nil {
		// A secret prepared for a change of TOTP and never confirmed.
		if c.TOTPNou != nil && ara >= c.TOTPNouFins {
			c.TOTPNou, c.TOTPNouFins = nil, 0
			return false, []error{s.desa(&c, "totp_preparat", "", "caducat")}
		}
		return false, nil
	}
	if caducada(c.Recuperacio, ara) {
		treuRecuperacio(&c)
		return false, []error{s.desa(&c, "recuperacio_caducada", "", "ok")}
	}
	enviat, err := s.avisa(&c, ara)
	if err != nil {
		return false, []error{err, s.anota("recuperacio_avis", &c, "", "correu fallat")}
	}
	if enviat {
		return false, []error{s.desa(&c, "recuperacio_avis", "", "dia "+strconv.Itoa(c.Recuperacio.Avisos[len(c.Recuperacio.Avisos)-1]))}
	}
	return false, nil
}

// treuRecuperacio ends a recovery and, if its final link had been used,
// throws away the TOTP secret made for it: whoever held that link has seen
// it (S9).
func treuRecuperacio(c *Compte) {
	if c.Recuperacio != nil && c.Recuperacio.Allibera != nil {
		c.TOTPNou, c.TOTPNouFins = nil, 0
	}
	c.Recuperacio = nil
}

func (s *Servei) aturaRecuperacio(c *Compte) {
	treuRecuperacio(c)
	_ = s.envia("recuperacio_aturada", c.Correu, nil)
}

// AturaRecuperacio stops a recovery from the «No he estat jo» link of any
// of its mails.
func (s *Servei) AturaRecuperacio(testimoni, ip string) error {
	defer s.panyTestimoni(testimoni)()
	c, err := s.perTestimoni(testimoni, func(c *Compte) []byte {
		if c.Recuperacio == nil {
			return nil
		}
		h := hashTestimoni(testimoni)
		for _, a := range c.Recuperacio.Atura {
			if igual(a, h) {
				return a
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.aturaRecuperacio(&c)
	return s.desa(&c, "recuperacio_aturada", ip, "correu")
}

// AturaRecuperacioSessio stops it from an open session.
func (s *Servei) AturaRecuperacioSessio(t, ip string) error {
	defer s.panyTestimoni(t)()
	c, err := s.perSessio(t, s.p.Rellotge.Ara())
	if err != nil {
		return err
	}
	if c.Recuperacio == nil {
		return ErrEstat
	}
	s.aturaRecuperacio(&c)
	return s.desa(&c, "recuperacio_aturada", ip, "sessio")
}

// ConfirmaRecuperacio takes the final link, after the wait. It answers with
// a token for the last step, valid 30 minutes, and the new TOTP address.
func (s *Servei) ConfirmaRecuperacio(testimoni, ip string) (string, string, error) {
	defer s.panyTestimoni(testimoni)()
	ara := s.p.Rellotge.Ara()
	c, err := s.perTestimoni(testimoni, func(c *Compte) []byte {
		if c.Recuperacio == nil {
			return nil
		}
		return c.Recuperacio.Confirma
	})
	if err != nil {
		return "", "", err
	}
	r := c.Recuperacio
	if ara < r.Fi() || caducada(r, ara) {
		return "", "", ErrTestimoni
	}
	secret, segell, err := s.nouSecret(&c)
	if err != nil {
		return "", "", err
	}
	t, h := nouTestimoni(s.p.Atzar)
	// The secret has no date of its own: only the last step of the recovery
	// can switch to it, within the life of its token; ConfirmaTOTP, from a
	// session, refuses it.
	r.Confirma, r.Allibera, c.TOTPNou, c.TOTPNouFins = nil, &Testimoni{Hash: h, Fins: ara + alliberaVida}, segell, 0
	if err := s.desa(&c, "recuperacio_confirmada", ip, "ok"); err != nil {
		return "", "", err
	}
	return t, URI(c.Correu, secret), nil
}

// CompletaRecuperacio sets the new password and, with a code from the new
// TOTP, switches to it and closes every session. The recovery codes of
// before stop working; ten new ones are made only if the account had them.
func (s *Servei) CompletaRecuperacio(allibera, nova, codiNou, ip string) ([]string, error) {
	defer s.panyTestimoni(allibera)()
	ara := s.p.Rellotge.Ara()
	c, err := s.perTestimoni(allibera, func(c *Compte) []byte {
		if c.Recuperacio == nil {
			return nil
		}
		return hashDe(c.Recuperacio.Allibera)
	})
	if err != nil {
		return nil, err
	}
	r := c.Recuperacio
	if caducada(r, ara) {
		treuRecuperacio(&c)
		return nil, errors.Join(ErrTestimoni, s.desa(&c, "recuperacio_caducada", ip, "ok"))
	}
	if err := ComprovaContrasenya(nova, s.p.Comunes); err != nil {
		return nil, err
	}
	secret, err := s.p.Caixa.Obre(c.TOTPNou, adTOTP(&c))
	if err != nil {
		return nil, err
	}
	p, ok := comprovaTOTP(secret, codiNou, ara, 0)
	if !ok {
		if r.Allibera.Intents++; r.Allibera.Intents >= intentsSegon {
			treuRecuperacio(&c)
		}
		return nil, errors.Join(ErrCredencial, s.desa(&c, "recuperacio_alliberada", ip, "fallat"))
	}
	s.posaContrasenya(&c, nova)
	var codis []string
	if len(c.Codis) > 0 {
		codis = s.nousCodis(&c)
	}
	c.TOTP, c.TOTPPas, c.TOTPNou, c.TOTPNouFins = c.TOTPNou, p, nil, 0
	c.Recuperacio, c.Sessions, c.Fallades, c.FalladesSegon, c.BloquejatFins, c.Repte, c.Restabliment = nil, nil, nil, nil, 0, nil, nil
	if err := s.desa(&c, "recuperacio_alliberada", ip, "ok"); err != nil {
		return nil, err
	}
	_ = s.envia("recuperacio_alliberada", c.Correu, nil)
	return codis, nil
}
