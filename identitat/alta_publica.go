package identitat

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// Public sign-up (B3 of doc 33). Three steps, and the account is born whole
// in the last one or it is not born:
//
//  1. AltaDemana: an address, the declaration of being 18 or older and the
//     version of the notice read. A 6-digit code goes out by mail, good for
//     15 minutes and 5 tries, and tied to the browser that asked: the code
//     only works with the token AltaDemana returns. An address that already
//     has an account gets the same answer and a mail that says so.
//  2. AltaCodi: the code and, only now, the password. A place is kept for
//     30 minutes and the TOTP secret is shown.
//  3. AltaTOTP: the first TOTP code. Account, confirmed TOTP, ten codes and
//     place are stored in one step, with a session open.
//
// Nothing of a sign-up that is not finished is stored: it lives in memory,
// under one lock, and a restart of the server drops it (the person starts
// again). No step writes the address, the code or the TOTP secret to the
// security log.
const (
	altaCodiVida    = 15 * 60
	altaCodiIntents = 5
	altaReserva     = 30 * 60
	altaTOTPIntents = 10
	altaPerIP       = 5  // requests per hour and IP
	altaPerBustia   = 3  // mails per day and mailbox
	altaCorreusHora = 60 // sign-up mails per clock hour, over everyone
	altaReservesIP  = 2  // places kept at once for one IP
	// altaPerXarxaDia is how many accounts may be born from one network in
	// a day: with a domain of their own one person has as many mailboxes as
	// they like, and would take every place (S19 of the independent
	// review). The count is kept in memory: a restart forgets it.
	altaPerXarxaDia = 3
	altaPendents    = 5000
)

// Errors of the sign-up.
var (
	ErrAltesTancades = errors.New("identitat: altes tancades")
	ErrPle           = errors.New("identitat: no queden places")
	ErrMenor         = errors.New("identitat: cal declarar 18 anys o més")
	ErrAltaCodi      = errors.New("identitat: el codi no coincideix")
	ErrAltaCaducada  = errors.New("identitat: l'alta ja no val")
)

// States AltesEstat gives.
const (
	AltesObertes  = "obertes"
	AltesTancades = "tancades"
	AltesPlenes   = "plenes"
)

type altaPendent struct {
	id, bustia, ip string
	avis, llengua  string
	codi           []byte // hash of the mail code; nil: the address has an account, no code is good
	fins           int64
	intents        int

	// After the mail code:
	placa   string
	sal     []byte
	hash    []byte
	hashNom string
	secret  []byte
	totp    int
}

type altes struct {
	mu       sync.Mutex
	pend     map[[32]byte]*altaPendent // by the hash of the browser's token
	ips      map[string][]int64        // requests, last hour
	busties  map[[32]byte][]int64      // mails, last day
	horaAra  int64                     // the clock hour the count below is of
	correus  int
	origens  map[string]bool    // IPs behind the mails of this hour
	tancades int64              // closed by the cap of mails until this time
	nascuts  map[string][]int64 // accounts born, by network, last day
}

// Bustia folds an address for the count of «one place per mailbox»:
// name+tag@ is the mailbox of name@.
func Bustia(id string) string {
	at := strings.LastIndexByte(id, '@')
	if at < 0 {
		return id
	}
	local := id[:at]
	if i := strings.IndexByte(local, '+'); i > 0 {
		local = local[:i]
	}
	return local + id[at:]
}

func clauAlta(t string) [32]byte { return sha256.Sum256([]byte("9xadn/alta/" + t)) }

func hashCodiAlta(t, codi string) []byte {
	h := sha256.Sum256([]byte("9xadn/alta-codi/" + t + "/" + codi))
	return h[:]
}

// codiCorreu draws six digits, each value as likely as any other.
func (s *Servei) codiCorreu() string {
	const max = 1 << 32 / 1000000 * 1000000
	for {
		n := binary.BigEndian.Uint32(s.p.Atzar.Llegeix(4))
		if n < max {
			return fmt.Sprintf("%06d", n%1000000)
		}
	}
}

// neteja drops what is over. Called with the lock held.
func (a *altes) neteja(ara int64) {
	if a.pend == nil {
		a.pend, a.ips, a.busties, a.origens = map[[32]byte]*altaPendent{}, map[string][]int64{}, map[[32]byte][]int64{}, map[string]bool{}
	}
	for k, p := range a.pend {
		if ara >= p.fins {
			delete(a.pend, k)
		}
	}
	for k, ts := range a.ips {
		if ts = recents(ts, ara-hora); len(ts) == 0 {
			delete(a.ips, k)
		} else {
			a.ips[k] = ts
		}
	}
	for k, ts := range a.busties {
		if ts = recents(ts, ara-dia); len(ts) == 0 {
			delete(a.busties, k)
		} else {
			a.busties[k] = ts
		}
	}
	if a.nascuts == nil {
		a.nascuts = map[string][]int64{}
	}
	for k, ts := range a.nascuts {
		if ts = recents(ts, ara-dia); len(ts) == 0 {
			delete(a.nascuts, k)
		} else {
			a.nascuts[k] = ts
		}
	}
	if h := ara / hora; h != a.horaAra {
		a.horaAra, a.correus, a.origens = h, 0, map[string]bool{}
	}
}

// interruptor is the switch: closed, no step of a sign-up goes on.
func (s *Servei) interruptor() bool { return s.cfg.Altes != nil && s.cfg.Altes() }

// altesObertes says whether a sign-up can start: the switch, and the cap of
// mails. The cap stops mails, not the sign-ups that already have theirs:
// the second and third steps look only at the switch (CTO review of PR
// 194, S18).
func (s *Servei) altesObertes(ara int64) bool {
	return s.interruptor() && ara >= s.alt.tancades
}

// PlacaAlta says whether a place may be given in a public sign-up: b01 to
// b99 and nothing else. The list of places may hold others, like the one
// of the Xen #1, and no sign-up may ever get those (CTO review of PR 194).
func PlacaAlta(p string) bool {
	return len(p) == 3 && p[0] == 'b' && p[1] >= '0' && p[1] <= '9' && p[2] >= '0' && p[2] <= '9' && p != "b00"
}

// ocupades gives the places taken by an account and the mailboxes that
// have one. It reads every account: there are as many as places.
func (s *Servei) ocupades() (places, busties map[string]bool, err error) {
	ids, err := s.p.Comptes.Ids()
	if err != nil {
		return nil, nil, err
	}
	// The places come from their own list and not from the accounts: an
	// account stored by an older version loses the field, not the place.
	de, err := s.p.Comptes.Places()
	if err != nil {
		return nil, nil, err
	}
	places, busties = map[string]bool{}, map[string]bool{}
	for p := range de {
		places[p] = true
	}
	for _, id := range ids {
		busties[Bustia(id)] = true
	}
	return places, busties, nil
}

// placesAlta is how many places a sign-up may take.
func (s *Servei) placesAlta() int {
	n := 0
	for _, p := range s.cfg.Places {
		if PlacaAlta(p) {
			n++
		}
	}
	return n
}

// lliure gives a place that no account has and no sign-up keeps, or "".
// Called with the lock held.
func (s *Servei) lliure(places map[string]bool, ara int64) string {
	for _, p := range s.alt.pend {
		if p.placa != "" && ara < p.fins {
			places[p.placa] = true
		}
	}
	for _, p := range s.cfg.Places {
		if PlacaAlta(p) && !places[p] {
			return p
		}
	}
	return ""
}

// AltesEstat says, before any data is asked, whether a sign-up can start:
// AltesObertes, AltesTancades or AltesPlenes. A place kept for a sign-up in
// progress counts as taken.
func (s *Servei) AltesEstat() (string, error) {
	ara := s.p.Rellotge.Ara()
	s.alt.mu.Lock()
	defer s.alt.mu.Unlock()
	s.alt.neteja(ara)
	if !s.altesObertes(ara) {
		return AltesTancades, nil
	}
	places, _, err := s.ocupades()
	if err != nil {
		return "", err
	}
	if s.lliure(places, ara) == "" {
		return AltesPlenes, nil
	}
	return AltesObertes, nil
}

func llenguaAlta(l string) string {
	if l == "es" || l == "en" {
		return l
	}
	return "ca"
}

func versioAvis(v string) bool {
	if len(v) == 0 || len(v) > 32 {
		return false
	}
	for _, r := range v {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '-') {
			return false
		}
	}
	return true
}

// AltaDemana starts a sign-up and returns the token that ties it to the
// browser. anterior is the token of a sign-up the same browser had started,
// if any: it is dropped. The answer does not depend on whether the address
// has an account, nor on its limit of mails: over it, no mail goes out and
// the answer is the same.
func (s *Servei) AltaDemana(correu, avis, llengua string, major bool, anterior, ip string) (string, error) {
	id, err := NormalitzaCorreu(correu)
	if err != nil {
		return "", err
	}
	if !major {
		return "", ErrMenor
	}
	if !versioAvis(avis) {
		return "", ErrEstat
	}
	ara := s.p.Rellotge.Ara()
	a := &s.alt
	a.mu.Lock()
	defer a.mu.Unlock()
	a.neteja(ara)
	if !s.altesObertes(ara) {
		return "", ErrAltesTancades
	}
	// By network, not by address: with a /48 one person has more
	// addresses than there are places (CTO review of PR 194, S20).
	on := s.xarxa(ip)
	if ts := a.ips[on]; len(ts) >= altaPerIP {
		return "", ErrEspera{Fins: ts[0] + hora}
	}
	a.ips[on] = append(a.ips[on], ara)
	places, busties, err := s.ocupades()
	if err != nil {
		return "", err
	}
	if anterior != "" {
		delete(a.pend, clauAlta(anterior))
	}
	// Full: no mail, whoever asks.
	if s.lliure(places, ara) == "" {
		return "", ErrPle
	}
	if len(a.pend) >= altaPendents {
		return "", ErrSaturat
	}
	t, _ := nouTestimoni(s.p.Atzar)
	p := &altaPendent{id: id, bustia: Bustia(id), ip: on, avis: avis, llengua: llenguaAlta(llengua), fins: ara + altaCodiVida}
	codi := s.codiCorreu() // drawn in both cases: the same work
	plantilla, vars := "alta_codi", map[string]string{"codi": codi, "l": p.llengua}
	teCompte := busties[p.bustia]
	if teCompte {
		plantilla, vars = "alta_ja_hi_ha", map[string]string{"l": p.llengua}
	}
	kb := sha256.Sum256([]byte("9xadn/alta-bustia/" + p.bustia))
	if len(a.busties[kb]) < altaPerBustia {
		if a.correus >= altaCorreusHora {
			return "", ErrAltesTancades
		}
		a.busties[kb] = append(a.busties[kb], ara)
		a.correus++
		a.origens[ip] = true
		if err := s.envia(plantilla, id, vars); err != nil {
			// A mail that fails leaves nothing half done.
			return "", err
		}
		// A code is good only if its mail went out, to an address with no
		// account. Over the mails of the day, none is.
		if !teCompte {
			p.codi = hashCodiAlta(t, codi)
		}
		if a.correus >= altaCorreusHora {
			a.tancades = (ara/hora + 1) * hora
			s.avisAltes()
		}
	}
	a.pend[clauAlta(t)] = p
	return t, nil
}

// avisAltes tells Albert that the cap of mails closed the sign-ups, and
// how many IPs and how many networks are behind (D2 of the independent
// review). Called with the lock held.
func (s *Servei) avisAltes() {
	xarxes := map[string]bool{}
	for ip := range s.alt.origens {
		xarxes[s.xarxa(ip)] = true
	}
	res := "ok"
	if s.cfg.Alerta == "" {
		res = "sense adreça d'alerta"
	} else if err := s.envia("avis_altes", s.cfg.Alerta, map[string]string{
		"correus": fmt.Sprint(s.alt.correus), "ips": fmt.Sprint(len(s.alt.origens)), "xarxes": fmt.Sprint(len(xarxes)),
	}); err != nil {
		res = "correu fallat"
	}
	_ = s.anotaRef("altes_tancades", "", "", res, s.alt.correus)
}

// AltaCodi checks the code of the mail. If it is good it keeps a place for
// 30 minutes and returns the TOTP address, shown once. The password comes
// only now: nothing slow is computed for an address nobody confirmed. A
// password that is refused does not spend a try.
func (s *Servei) AltaCodi(testimoni, codi, contrasenya, ip string) (string, error) {
	ara := s.p.Rellotge.Ara()
	a := &s.alt
	a.mu.Lock()
	defer a.mu.Unlock()
	a.neteja(ara)
	if !s.interruptor() {
		return "", ErrAltesTancades
	}
	on := s.xarxa(ip)
	k := clauAlta(testimoni)
	p := a.pend[k]
	if !esTestimoni(testimoni) || p == nil || p.placa != "" || p.intents >= altaCodiIntents {
		return "", ErrAltaCaducada
	}
	if err := ComprovaContrasenya(contrasenya, s.p.Comunes); err != nil {
		return "", err
	}
	p.intents++
	// With no code to match (the address has an account, or its mails of
	// the day are spent) the same comparison runs, against a value that no
	// code gives.
	vol := p.codi
	if vol == nil {
		vol = hashCodiAlta(testimoni, "cap")
	}
	if !igual(hashCodiAlta(testimoni, codi), vol) || p.codi == nil || !esXifres(codi, 6) {
		if p.intents >= altaCodiIntents {
			delete(a.pend, k)
		}
		return "", ErrAltaCodi
	}
	// The mailbox is confirmed. Another sign-up of the same mailbox, in
	// another browser, ends here: one place per mailbox.
	for k2, q := range a.pend {
		if q != p && q.bustia == p.bustia {
			delete(a.pend, k2)
		}
	}
	places, busties, err := s.ocupades()
	if err != nil {
		return "", err
	}
	if busties[p.bustia] {
		delete(a.pend, k)
		return "", ErrAltaCaducada
	}
	n, primera := 0, int64(0)
	for _, q := range a.pend {
		if q.placa != "" && q.ip == on {
			if n++; primera == 0 || q.fins < primera {
				primera = q.fins
			}
		}
	}
	if n >= altaReservesIP {
		p.intents-- // the code was good: it can be sent again later
		return "", ErrEspera{Fins: primera}
	}
	// The accounts born from this network today and the places it keeps
	// now: no more than altaPerXarxaDia in all. It is said here, before the
	// second factor is set up, and not at the last step.
	if ts := a.nascuts[on]; len(ts) > 0 && len(ts)+n >= altaPerXarxaDia {
		p.intents--
		return "", ErrEspera{Fins: ts[0] + dia}
	}
	placa := s.lliure(places, ara)
	if placa == "" {
		delete(a.pend, k)
		return "", ErrPle
	}
	sal := s.p.Atzar.Llegeix(16)
	hash, err := s.deriva(contrasenya, sal, s.coneguda(on))
	if err != nil {
		p.intents--
		return "", err
	}
	p.sal, p.hash, p.hashNom = sal, hash, s.p.Hash.Nom()
	p.secret = s.p.Atzar.Llegeix(totpBytes)
	p.placa, p.ip, p.fins, p.codi = placa, on, ara+altaReserva, nil
	return URI(p.id, p.secret), nil
}

// AltaTOTP checks the first TOTP code and, if it is good, the account is
// born: password, confirmed TOTP, ten recovery codes, place, the
// declaration and a session, stored in one step. It returns the session
// and the ten codes, shown once.
func (s *Servei) AltaTOTP(testimoni, codi, ip string) (string, []string, error) {
	ara := s.p.Rellotge.Ara()
	a := &s.alt
	a.mu.Lock()
	defer a.mu.Unlock()
	a.neteja(ara)
	if !s.interruptor() {
		return "", nil, ErrAltesTancades
	}
	k := clauAlta(testimoni)
	p := a.pend[k]
	if !esTestimoni(testimoni) || p == nil || p.placa == "" {
		return "", nil, ErrAltaCaducada
	}
	pas, bo := comprovaTOTP(p.secret, codi, ara, 0)
	if !bo {
		if p.totp++; p.totp >= altaTOTPIntents {
			delete(a.pend, k)
			return "", nil, ErrAltaCaducada
		}
		return "", nil, ErrAltaCodi
	}
	defer s.panys.agafa(p.id)()
	places, busties, err := s.ocupades()
	if err != nil {
		return "", nil, err
	}
	if busties[p.bustia] || places[p.placa] || !slices.Contains(s.cfg.Places, p.placa) || !PlacaAlta(p.placa) {
		delete(a.pend, k)
		return "", nil, ErrAltaCaducada
	}
	c := Compte{Id: p.id, Correu: p.id, Ref: hex.EncodeToString(s.p.Atzar.Llegeix(8)), Diferida: true,
		Sal: p.sal, Hash: p.hash, HashNom: p.hashNom, TOTPPas: pas,
		Placa: p.placa, Major: ara, Avis: p.avis}
	if c.TOTP, err = s.p.Caixa.Tanca(p.secret, adTOTP(&c)); err != nil {
		return "", nil, err
	}
	codis := s.nousCodis(&c)
	t, h := nouTestimoni(s.p.Atzar)
	c.Sessions = []Sessio{{Hash: h, Creada: ara, Usada: ara}}
	if err := s.p.Comptes.Desa(c); err != nil {
		return "", nil, err
	}
	c.Versio++
	delete(a.pend, k)
	a.nascuts[p.ip] = append(a.nascuts[p.ip], ara)
	// The operator hears of it when half the places and when all of them
	// are taken (S19). The mail is one more try: the account is stored.
	n := 1
	for q := range places {
		if PlacaAlta(q) {
			n++
		}
	}
	if total := s.placesAlta(); s.cfg.Alerta != "" && (n == total || n == (total+1)/2) {
		_ = s.envia("avis_places", s.cfg.Alerta, map[string]string{"ocupades": fmt.Sprint(n), "places": fmt.Sprint(total)})
	}
	// The account is stored: from here the person gets the session and the
	// ten codes, shown only now, whatever happens to the log. An entry that
	// cannot be written must not leave an account whose codes nobody saw
	// (CTO review of PR 194).
	_ = s.anota("alta", &c, ip, "ok")
	return t, codis, nil
}
