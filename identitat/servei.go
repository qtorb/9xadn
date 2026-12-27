package identitat

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"slices"
	"sync"
	"sync/atomic"
)

// Times and limits (doc 20 §1 and §4.3, doc 21 §4.3 and §4.5), in seconds.
const (
	minut = 60
	hora  = 60 * minut
	dia   = 24 * hora

	repteVida      = 5 * minut
	sessioMax      = 30 * dia
	sessioInactiva = 14 * dia
	sessionsMax    = 20
	sessioToc      = minut // a session's last use is written at most once a minute

	falladesMax  = 10
	bloqueig     = 15 * minut
	esperaMax    = 60
	intentsSegon = 5

	restablimentVida  = 30 * minut
	restablimentsHora = 3
	restablimentsDia  = 6        // over them, in a day, one every restablimentLent
	restablimentLent  = 2 * hora //
)

// ErrEspera says that no password is checked before Fins: the growing wait
// after a wrong password, or the 15-minute lock (never a permanent one).
type ErrEspera struct{ Fins int64 }

func (e ErrEspera) Error() string { return "identitat: cal esperar" }

// Ports are the doors of the domain.
type Ports struct {
	Comptes  Comptes
	Correu   Correu
	Caixa    Caixa
	Rellotge Rellotge
	Atzar    Atzar
	Hash     Hash
	Comunes  Comunes
	// Esborrats may be nil: then no account can be erased (B6).
	Esborrats Esborrats
}

// Config sets what is not a fixed rule.
type Config struct {
	FreLlindar int    // delayed-recovery requests in 24 h, over all accounts, that turn the brake on; 0: never
	Alerta     string // address the brake alert goes to (Albert)
	// Places is the closed list of places a public sign-up may take (B1 and
	// B3 of doc 33). Empty: there is none, and every sign-up finds it full.
	Places []string
	// Altes is the switch of the public sign-ups, asked at every request.
	// nil, or false: closed.
	Altes func() bool
	// Xarxa says which network an IP counts as for the wrong passwords of
	// a sign-in: xen-id gives the /48 of an IPv6 address. nil: the IP itself.
	Xarxa func(ip string) string
	// CopiesFins, if set, is the day by which every copy of the beta is
	// gone, whoever asked for what: no mail promises a later one.
	CopiesFins int64
}

func (s *Servei) xarxa(ip string) string {
	if s.cfg.Xarxa == nil {
		return ip
	}
	return s.cfg.Xarxa(ip)
}

// Servei holds the use cases. Every call takes the lock of its one account,
// and no other (BUILDER213, B2 of doc 33): what one person does, slow hash
// included, never makes another one wait. Twenty tries at once on one
// account run one after the other, so they count as twenty. The security
// log, which all accounts share, has its own short lock.
type Servei struct {
	panys  panys
	reg    sync.Mutex   // the chain of the security log: read the last, add the next
	lentes atomic.Int32 // slow hashes of sign-ins running or waiting
	// lentesAltres counts the ones of networks that are not known.
	lentesAltres atomic.Int32
	bones        bones
	desc         repetits
	perNetejar   atomic.Bool // the storage has to be wiped after an erasure
	int          intents
	intOnce      sync.Once
	alt          altes
	codis        topall // codes by mail of this hour
	p            Ports
	cfg          Config
}

// Nou builds the service.
func Nou(p Ports, cfg Config) *Servei { return &Servei{p: p, cfg: cfg} }

// lentesMax bounds the slow hashes of sign-ins running or waiting at once.
// Over it, a sign-in is refused at once with ErrSaturat instead of joining a
// queue that would only grow (S1 of the independent review).
const lentesMax = 20

// ErrSaturat means too many sign-ins are being checked right now.
var ErrSaturat = errors.New("identitat: massa entrades alhora")

// panys gives one lock per account, made when asked for and dropped when
// nobody holds or waits for it.
type panys struct {
	mu sync.Mutex
	m  map[string]*pany
}

type pany struct {
	mu sync.Mutex
	n  int // holders and waiters
}

// agafa locks the account id and returns the function that unlocks it.
func (p *panys) agafa(id string) func() {
	p.mu.Lock()
	if p.m == nil {
		p.m = map[string]*pany{}
	}
	x := p.m[id]
	if x == nil {
		x = &pany{}
		p.m[id] = x
	}
	x.n++
	p.mu.Unlock()
	x.mu.Lock()
	return func() {
		x.mu.Unlock()
		p.mu.Lock()
		if x.n--; x.n == 0 {
			delete(p.m, id)
		}
		p.mu.Unlock()
	}
}

func capPany() {}

// panyAdreca locks the account of an address, whether it exists or not: an
// unknown address waits and works the same as a known one (BUILDER214).
func (s *Servei) panyAdreca(correu string) func() {
	id, err := NormalitzaCorreu(correu)
	if err != nil {
		return capPany
	}
	return s.panys.agafa(id)
}

// panyTestimoni locks the account that holds the token t. The caller looks
// the token up again once locked: what it read before the lock may be old.
// A token of no account locks nothing, and the caller then finds none.
func (s *Servei) panyTestimoni(t string) func() {
	if !esTestimoni(t) {
		return capPany
	}
	c, err := s.p.Comptes.PerTestimoni(hashTestimoni(t))
	if err != nil {
		return capPany
	}
	return s.panys.agafa(c.Id)
}

// deriva is the slow hash of a sign-in, with a bound on how many run or wait.
//
// lentesReserva of them are kept for the networks that signed in well not
// long ago (S11 of the independent review): requests from anywhere else,
// with addresses that may not exist, fill only the rest, and cannot shut the
// door on the people who use the server. The reserve goes by the network
// and never by the address, so it says nothing of whether there is an
// account.
func (s *Servei) deriva(contrasenya string, sal []byte, coneguda bool) ([]byte, error) {
	if !coneguda {
		if s.lentesAltres.Add(1) > lentesMax-lentesReserva {
			s.lentesAltres.Add(-1)
			return nil, ErrSaturat
		}
		defer s.lentesAltres.Add(-1)
	}
	if s.lentes.Add(1) > lentesMax {
		s.lentes.Add(-1)
		return nil, ErrSaturat
	}
	defer s.lentes.Add(-1)
	return s.p.Hash.Deriva([]byte(contrasenya), sal), nil
}

// coneguda says whether a complete sign-in came from this network in the
// last bonesVida.
func (s *Servei) coneguda(on string) bool { return s.bones.es(on, s.p.Rellotge.Ara()) }

// lentesReserva is how many of the lentesMax slow hashes only a network
// that signed in well in the last bonesVida may take.
const (
	lentesReserva = 5
	bonesVida     = 30 * dia
	bonesMax      = 20000
)

// bones remembers, in memory and by a keyed hash, the networks a complete
// sign-in came from.
type bones struct {
	mu  sync.Mutex
	sal []byte
	m   map[[32]byte]int64
}

func (b *bones) clau(on string) [32]byte {
	return sha256.Sum256(append(append([]byte("9xadn/xarxa-bona/"), b.sal...), on...))
}

func (b *bones) es(on string, ara int64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	t, ok := b.m[b.clau(on)]
	return ok && ara < t+bonesVida
}

func (b *bones) marca(on string, ara int64, sal func() []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.m == nil {
		b.m, b.sal = map[[32]byte]int64{}, sal()
	}
	if len(b.m) >= bonesMax {
		for k, t := range b.m {
			if ara >= t+bonesVida {
				delete(b.m, k)
			}
		}
		for k := range b.m { // still full: one goes, whichever
			if len(b.m) < bonesMax {
				break
			}
			delete(b.m, k)
		}
	}
	b.m[b.clau(on)] = ara
}

func adTOTP(c *Compte) []byte { return []byte("9xadn/totp/" + c.Ref) }

// recents keeps the times after des.
func recents(ts []int64, des int64) []int64 {
	return slices.DeleteFunc(ts, func(t int64) bool { return t <= des })
}

// anota appends one step to the security log, chained to the last one.
func (s *Servei) anota(tipus string, c *Compte, ip, resultat string) error {
	return s.anotaN(tipus, c, ip, resultat, 0)
}

// anotaN is anota for an entry that stands for vegades requests.
func (s *Servei) anotaN(tipus string, c *Compte, ip, resultat string, vegades int) error {
	ref := ""
	if c != nil {
		ref = c.Ref
	}
	return s.anotaRef(tipus, ref, ip, resultat, vegades)
}

// anotaRef is anotaN by the reference of the account ("": none).
func (s *Servei) anotaRef(tipus, ref, ip, resultat string, vegades int) error {
	s.reg.Lock()
	defer s.reg.Unlock()
	e := Entrada{Ara: s.p.Rellotge.Ara(), Tipus: tipus, Compte: ref, IP: ip, Resultat: resultat, Vegades: vegades}
	d, ok, err := s.p.Comptes.Darrera()
	if err != nil {
		return err
	}
	var prev *Entrada
	if ok {
		prev = &d
	}
	return s.p.Comptes.Afegeix(encadena(e, prev))
}

// desa stores the account and then logs the step.
func (s *Servei) desa(c *Compte, tipus, ip, resultat string) error {
	if err := s.p.Comptes.Desa(*c); err != nil {
		return err
	}
	c.Versio++
	return s.anota(tipus, c, ip, resultat)
}

func (s *Servei) envia(plantilla, a string, vars map[string]string) error {
	return s.p.Correu.Envia(Missatge{Plantilla: plantilla, A: a, Vars: vars})
}

func (s *Servei) posaContrasenya(c *Compte, contrasenya string) {
	c.Sal = s.p.Atzar.Llegeix(16)
	c.Hash = s.p.Hash.Deriva([]byte(contrasenya), c.Sal)
	c.HashNom = s.p.Hash.Nom()
}

// fals spends the same work as a real check, for an address with no account.
func (s *Servei) fals(contrasenya, on string) error {
	_, err := s.deriva(contrasenya, make([]byte, 16), s.coneguda(on))
	return err
}

func (s *Servei) nousCodis(c *Compte) []string {
	c.CodiSal = s.p.Atzar.Llegeix(16)
	c.Codis = make([]Codi, codisN)
	out := make([]string, codisN)
	for i := range out {
		k := b32.EncodeToString(s.p.Atzar.Llegeix(codiBytes))
		c.Codis[i] = Codi{Hash: hashCodi(c.CodiSal, k)}
		out[i] = FormatCodi(k)
	}
	return out
}

func (s *Servei) nouSecret(c *Compte) ([]byte, []byte, error) {
	secret := s.p.Atzar.Llegeix(totpBytes)
	segell, err := s.p.Caixa.Tanca(secret, adTOTP(c))
	return secret, segell, err
}

// Alta creates the account and returns, once, the TOTP address and the ten
// recovery codes. In v0.1 it is an administration command, not a web page:
// there is no sign-up open to the public (BUILDER205).
func (s *Servei) Alta(correu, contrasenya string) (string, []string, error) {
	defer s.panyAdreca(correu)()
	id, err := NormalitzaCorreu(correu)
	if err != nil {
		return "", nil, err
	}
	if err := ComprovaContrasenya(contrasenya, s.p.Comunes); err != nil {
		return "", nil, err
	}
	if _, err := s.p.Comptes.Llegeix(id); err == nil {
		return "", nil, ErrJaHiHa
	} else if !errors.Is(err, ErrNoTrobat) {
		return "", nil, err
	}
	c := Compte{Id: id, Correu: id, Ref: hex.EncodeToString(s.p.Atzar.Llegeix(8)), Diferida: true}
	s.posaContrasenya(&c, contrasenya)
	secret, segell, err := s.nouSecret(&c)
	if err != nil {
		return "", nil, err
	}
	c.TOTP = segell
	codis := s.nousCodis(&c)
	if err := s.desa(&c, "alta", "", "ok"); err != nil {
		return "", nil, err
	}
	return URI(id, secret), codis, nil
}

// espera says until when no password may be tried, after pruning old failures.
func espera(c *Compte, ara int64) int64 {
	if ara < c.BloquejatFins {
		return c.BloquejatFins
	}
	c.Fallades = recents(c.Fallades, ara-hora)
	if n := len(c.Fallades); n > 0 {
		w := int64(esperaMax)
		if n <= 6 {
			w = min(int64(1)<<(n-1), esperaMax)
		}
		if f := c.Fallades[n-1] + w; ara < f {
			return f
		}
	}
	return 0
}

// fallada counts a wrong password; the tenth in an hour locks for 15 minutes.
func (s *Servei) fallada(c *Compte, ara int64) string {
	c.Fallades = append(c.Fallades, ara)
	if len(c.Fallades) < falladesMax {
		return "contrasenya"
	}
	c.BloquejatFins, c.Fallades = ara+bloqueig, nil
	if err := s.envia("avis_bloqueig", c.Correu, nil); err != nil {
		return "bloqueig, correu fallat"
	}
	return "bloqueig"
}

// falladaSegon counts a wrong second factor on the account, not on the
// challenge: a right password does not clear it, so «password, then five
// codes» cannot be repeated without end (CTO review of PR 106). The tenth in
// an hour locks the account for 15 minutes, drops the challenge and the reset
// link, and warns by mail. Only a complete sign-in clears it.
func (s *Servei) falladaSegon(c *Compte, ara int64) string {
	c.FalladesSegon = append(recents(c.FalladesSegon, ara-hora), ara)
	if len(c.FalladesSegon) < falladesMax {
		return "fallat"
	}
	c.BloquejatFins, c.FalladesSegon, c.Repte, c.CodiCorreu = ara+bloqueig, nil, nil, nil
	if segonDe(c) != SegonCorreu {
		// Without a TOTP the link proves the mailbox by itself: whoever
		// tries codes must not take from the owner the way back in.
		c.Restabliment = nil
	}
	if err := s.envia("avis_segon_factor", c.Correu, nil); err != nil {
		return "bloqueig, correu fallat"
	}
	return "bloqueig"
}

// segon checks a TOTP code or a recovery code. A code accepted is spent. In
// an account without a TOTP none is good.
func (s *Servei) segon(c *Compte, codi string, ara int64) (usat, ok bool, err error) {
	if segonDe(c) != SegonTOTP {
		return false, false, nil
	}
	if esXifres(codi, totpXifres) {
		secret, err := s.p.Caixa.Obre(c.TOTP, adTOTP(c))
		if err != nil {
			return false, false, err
		}
		p, ok := comprovaTOTP(secret, codi, ara, c.TOTPPas)
		if ok {
			c.TOTPPas = p
		}
		return false, ok, nil
	}
	n, valid := normalitzaCodi(codi)
	if !valid {
		return false, false, nil
	}
	h, trobat := hashCodi(c.CodiSal, n), -1
	for i := range c.Codis {
		if igual(c.Codis[i].Hash, h) && c.Codis[i].Usat == 0 {
			trobat = i
		}
	}
	if trobat < 0 {
		return false, false, nil
	}
	c.Codis[trobat].Usat = ara
	return true, true, nil
}

// avisCodi warns that a recovery code was used (doc 20 §1.1.7).
func (s *Servei) avisCodi(c *Compte, usat bool) {
	if usat {
		_ = s.envia("avis_codi", c.Correu, nil)
	}
}

// Entra checks the password. It answers with a short-lived token for the
// second factor, ErrCredencial (the same for an unknown address) or
// ErrEspera. The wait is checked before the slow hash.
func (s *Servei) Entra(correu, contrasenya, ip string) (string, error) {
	t, _, err := s.EntraSegon(correu, contrasenya, ip)
	return t, err
}

// EntraSegon is Entra, and says too which second factor the account asks
// for: known only after a right password. With SegonCorreu the code is
// already on its way to the mailbox.
func (s *Servei) EntraSegon(correu, contrasenya, ip string) (repte, segon string, err error) {
	defer s.panyAdreca(correu)()
	ara := s.p.Rellotge.Ara()
	id, err := NormalitzaCorreu(correu)
	if err != nil {
		if err := s.fals(contrasenya, s.xarxa(ip)); err != nil {
			return "", "", err
		}
		return "", "", ErrCredencial
	}
	// From here on an address with an account and one without follow the
	// same steps (BUILDER214): the account is read, the wait is looked up
	// in memory, one slow hash is made, and a wrong password is counted.
	c, err := s.llegeixViu(id)
	hiEs := err == nil
	if err != nil && !errors.Is(err, ErrNoTrobat) {
		return "", "", err
	}
	// No request without a session or a right password writes an entry of
	// its own: one per account, kind and hour, with the count. The only one
	// that goes alone, with its IP, is the lock that sends the mail of the day.
	nota := func(res string) error {
		if !hiEs {
			return s.desconegut("contrasenya")
		}
		return s.repetida("contrasenya", &c, res)
	}
	on := s.xarxa(ip)
	if f := s.intents().espera(id, on, ara); f > 0 {
		return "", "", errors.Join(ErrEspera{f}, nota("espera"))
	}
	bona := false
	if hiEs {
		h, err := s.deriva(contrasenya, c.Sal, s.coneguda(on))
		if err != nil {
			return "", "", err
		}
		bona = igual(h, c.Hash)
	} else if err := s.fals(contrasenya, on); err != nil {
		return "", "", err
	}
	// The lock of the second factor is the account's own, and it is looked
	// at only after a right password: with a wrong one the answer is the
	// one of an address with no account, so the lock does not say that the
	// account is there (S13 of the independent review).
	if bona && ara < c.BloquejatFins {
		return "", "", errors.Join(ErrEspera{c.BloquejatFins}, nota("espera"))
	}
	if !bona {
		parell, adreca := s.intents().falla(id, on, ara)
		if !hiEs {
			return "", "", errors.Join(ErrCredencial, nota(""))
		}
		if !parell && !adreca {
			return "", "", errors.Join(ErrCredencial, nota("contrasenya"))
		}
		// One mail a day at most says that sign-in was locked: whoever
		// knows the address must not be able to fill its mailbox.
		res := "bloqueig"
		if ara >= c.AvisBloqueig+dia {
			if err := s.envia("avis_bloqueig", c.Correu, nil); err != nil {
				res = "bloqueig, correu fallat"
			} else {
				c.AvisBloqueig = ara
				return "", "", errors.Join(ErrCredencial, s.desa(&c, "contrasenya", ip, res))
			}
		}
		return "", "", errors.Join(ErrCredencial, nota(res))
	}
	s.intents().encerta(id, on)
	t, h := nouTestimoni(s.p.Atzar)
	switch segon = segonDe(&c); segon {
	case SegonTOTP:
		c.Repte = &Testimoni{Hash: h, Fins: ara + repteVida}
	case SegonCorreu:
		if err := s.enviaCodi(&c, perEntrar, t, ara); err != nil {
			return "", "", errors.Join(err, nota("codi no enviat"))
		}
		c.Repte = &Testimoni{Hash: h, Fins: ara + codiCorreuVida}
	default:
		// Neither a TOTP nor the codes by mail: it is not opened, and the
		// log says why.
		return "", "", errors.Join(ErrCredencial, nota("sense segon factor"))
	}
	return t, segon, s.desa(&c, "contrasenya", ip, "ok")
}

// intents returns the table of wrong passwords, made at its first use.
func (s *Servei) intents() *intents {
	s.intOnce.Do(func() {
		s.int.sal = s.p.Atzar.Llegeix(32)
		if s.int.max == 0 {
			s.int.max = intentsMaxDefecte
		}
	})
	return &s.int
}

// perTestimoni finds the account whose token, chosen by camp, is t.
func (s *Servei) perTestimoni(t string, camp func(*Compte) []byte) (Compte, error) {
	if !esTestimoni(t) {
		return Compte{}, ErrTestimoni
	}
	h := hashTestimoni(t)
	c, err := s.p.Comptes.PerTestimoni(h)
	if errors.Is(err, ErrNoTrobat) {
		return Compte{}, ErrTestimoni
	} else if err != nil {
		return Compte{}, err
	}
	// The index says which account holds the hash, not as what: a session
	// token is not a reset link.
	if !igual(camp(&c), h) {
		return Compte{}, ErrTestimoni
	}
	return c, nil
}

func hashDe(t *Testimoni) []byte {
	if t == nil {
		return nil
	}
	return t.Hash
}

// obreSessio adds a session and returns its token, dropping expired ones.
func (s *Servei) obreSessio(c *Compte, ara int64) string {
	c.Sessions = slices.DeleteFunc(c.Sessions, func(x Sessio) bool { return !viva(x, ara) })
	if len(c.Sessions) >= sessionsMax {
		c.Sessions = c.Sessions[len(c.Sessions)-sessionsMax+1:]
	}
	t, h := nouTestimoni(s.p.Atzar)
	c.Sessions = append(c.Sessions, Sessio{Hash: h, Creada: ara, Usada: ara})
	return t
}

func viva(x Sessio, ara int64) bool {
	return ara < x.Creada+sessioMax && ara < x.Usada+sessioInactiva
}

// SegonFactor checks the second factor of the account after the password (the
// TOTP or a recovery code; or the code by mail) and opens a session. Five
// wrong codes send the person back to the password. Signing in stops a delayed recovery in progress (doc 20 §10.4).
func (s *Servei) SegonFactor(repte, codi, ip string) (string, error) {
	defer s.panyTestimoni(repte)()
	ara := s.p.Rellotge.Ara()
	c, err := s.perTestimoni(repte, func(c *Compte) []byte { return hashDe(c.Repte) })
	if err != nil {
		return "", err
	}
	if ara >= c.Repte.Fins {
		c.Repte = nil
		return "", errors.Join(ErrTestimoni, s.desa(&c, "segon_factor", ip, "caducat"))
	}
	if ara < c.BloquejatFins {
		return "", errors.Join(ErrEspera{c.BloquejatFins}, s.anota("segon_factor", &c, ip, "espera"))
	}
	mode := segonDe(&c)
	usat, ok, err := false, false, error(nil)
	if mode == SegonCorreu {
		ok = comprovaCodi(&c, perEntrar, repte, codi, ara)
	} else if usat, ok, err = s.segon(&c, codi, ara); err != nil {
		return "", err
	}
	if !ok {
		res := s.falladaSegon(&c, ara)
		if c.Repte != nil {
			if c.Repte.Intents++; c.Repte.Intents >= intentsSegon {
				c.Repte = nil
			}
		}
		return "", errors.Join(ErrCredencial, s.desa(&c, "segon_factor", ip, res))
	}
	c.Repte, c.FalladesSegon = nil, nil
	t := s.obreSessio(&c, ara)
	res := mode
	if usat {
		res = "codi"
	}
	if c.Recuperacio != nil {
		s.aturaRecuperacio(&c)
		if err := s.desa(&c, "recuperacio_aturada", ip, "entrada"); err != nil {
			return "", err
		}
	}
	if err := s.desa(&c, "entrada", ip, res); err != nil {
		return "", err
	}
	// A complete sign-in: its network may use the slots kept apart (S11).
	s.bones.marca(s.xarxa(ip), ara, func() []byte { return s.p.Atzar.Llegeix(32) })
	s.avisCodi(&c, usat)
	return t, nil
}

// perSessio finds the account of a live session and marks its use.
func (s *Servei) perSessio(t string, ara int64) (Compte, error) {
	c, err := s.perTestimoni(t, func(c *Compte) []byte {
		for _, x := range c.Sessions {
			if igual(x.Hash, hashTestimoni(t)) {
				return x.Hash
			}
		}
		return nil
	})
	if errors.Is(err, ErrTestimoni) {
		return Compte{}, ErrSessio
	} else if err != nil {
		return Compte{}, err
	}
	h := hashTestimoni(t)
	i := slices.IndexFunc(c.Sessions, func(x Sessio) bool { return igual(x.Hash, h) })
	if !viva(c.Sessions[i], ara) {
		c.Sessions = slices.Delete(c.Sessions, i, i+1)
		return Compte{}, errors.Join(ErrSessio, s.p.Comptes.Desa(c))
	}
	if ara-c.Sessions[i].Usada >= sessioToc {
		c.Sessions[i].Usada = ara
		if err := s.p.Comptes.Desa(c); err != nil {
			return Compte{}, err
		}
		c.Versio++
	}
	return c, nil
}

// Sessio says whose a session is, for the app and for xen-api.
func (s *Servei) Sessio(t string) (Vista, error) {
	defer s.panyTestimoni(t)()
	c, err := s.perSessio(t, s.p.Rellotge.Ara())
	if err != nil {
		return Vista{}, err
	}
	return s.vista(&c), nil
}

func (s *Servei) vista(c *Compte) Vista {
	v := Vista{Compte: c.Ref, Placa: c.Placa, Correu: c.Correu, Segon: segonDe(c), Diferida: c.Diferida}
	for _, k := range c.Codis {
		if k.Usat == 0 {
			v.CodisRestants++
		}
	}
	if c.Recuperacio != nil {
		v.Recuperacio = c.Recuperacio.Fi()
	}
	if c.Esborrat != nil {
		v.Esborrat, v.EsborratCopies = c.Esborrat.Fi, s.copiesDe(c.Esborrat)
	}
	v.Obertures = oberturesDe(c)
	return v
}

// Surt closes one session.
func (s *Servei) Surt(t, ip string) error {
	defer s.panyTestimoni(t)()
	c, err := s.perSessio(t, s.p.Rellotge.Ara())
	if err != nil {
		return err
	}
	h := hashTestimoni(t)
	c.Sessions = slices.DeleteFunc(c.Sessions, func(x Sessio) bool { return igual(x.Hash, h) })
	return s.desa(&c, "sortida", ip, "ok")
}

// reautentica asks again for the password and the second factor before a
// change to the account. Wrong answers count as wrong passwords. In an account
// without a TOTP the session and the password are enough, except with
// codiPer: then it takes too a code by mail, asked for with this session t.
func (s *Servei) reautentica(c *Compte, t, contrasenya, codi, codiPer string, ara int64) (bool, string, error) {
	if f := espera(c, ara); f > 0 {
		return false, "espera", ErrEspera{f}
	}
	// Whoever gets here holds a session: it never waits behind the
	// requests of networks that are not known.
	h, err := s.deriva(contrasenya, c.Sal, true)
	if err != nil {
		return false, "", err
	}
	if !igual(h, c.Hash) {
		return false, s.fallada(c, ara), ErrCredencial
	}
	usat, ok := false, false
	switch {
	case segonDe(c) != SegonCorreu:
		if usat, ok, err = s.segon(c, codi, ara); err != nil {
			return false, "", err
		}
	case codiPer == "":
		ok = true
	default:
		ok = comprovaCodi(c, codiPer, t, codi, ara)
	}
	if !ok {
		// A wrong second factor is counted where a right password does not
		// clear it (S5 of the independent review): with a session and the
		// password, the TOTP could be tried without end.
		return false, s.falladaSegon(c, ara), ErrCredencial
	}
	c.Fallades = nil
	return usat, "ok", nil
}

// canvi runs a change that needs the session, the password and, in an account
// with a TOTP, a code.
func (s *Servei) canvi(t, contrasenya, codi, ip, tipus string, f func(c *Compte, ara int64) error) error {
	return s.canviAmb(t, contrasenya, codi, "", ip, tipus, f)
}

// canviAmb is canvi for a change that, in an account without a TOTP, needs a
// code by mail for codiPer.
func (s *Servei) canviAmb(t, contrasenya, codi, codiPer, ip, tipus string, f func(c *Compte, ara int64) error) error {
	ara := s.p.Rellotge.Ara()
	c, err := s.perSessio(t, ara)
	if err != nil {
		return err
	}
	// While the account is being erased nothing of it changes: it can only
	// be stopped. A reset of the password does not come through here.
	if c.Esborrat != nil {
		return ErrEstat
	}
	usat, res, err := s.reautentica(&c, t, contrasenya, codi, codiPer, ara)
	if err != nil {
		if _, espera := err.(ErrEspera); espera {
			return errors.Join(err, s.anota(tipus, &c, ip, res))
		}
		if errors.Is(err, ErrCredencial) {
			return errors.Join(err, s.desa(&c, tipus, ip, res))
		}
		return err
	}
	if err := f(&c, ara); err != nil {
		return err
	}
	if err := s.desa(&c, tipus, ip, "ok"); err != nil {
		return err
	}
	s.avisCodi(&c, usat)
	return nil
}

// CanviaContrasenya sets a new password, closes every session and warns by mail.
func (s *Servei) CanviaContrasenya(t, actual, codi, nova, ip string) error {
	defer s.panyTestimoni(t)()
	if err := ComprovaContrasenya(nova, s.p.Comunes); err != nil {
		return err
	}
	return s.canvi(t, actual, codi, ip, "contrasenya_canviada", func(c *Compte, _ int64) error {
		s.posaContrasenya(c, nova)
		c.Sessions, c.Repte, c.Restabliment, c.CodiCorreu = nil, nil, nil, nil
		_ = s.envia("avis_contrasenya", c.Correu, nil)
		return nil
	})
}

// RegeneraCodis replaces the ten recovery codes, closes every session and
// warns by mail. The new codes are returned once.
func (s *Servei) RegeneraCodis(t, contrasenya, codi, ip string) ([]string, error) {
	defer s.panyTestimoni(t)()
	var codis []string
	err := s.canvi(t, contrasenya, codi, ip, "codis_nous", func(c *Compte, _ int64) error {
		if segonDe(c) != SegonTOTP {
			return ErrEstat // the codes stand in for an app this account has not
		}
		codis = s.nousCodis(c)
		c.Sessions = nil
		_ = s.envia("avis_2fa", c.Correu, nil)
		return nil
	})
	return codis, err
}

// NouTOTP prepares a new TOTP secret; it replaces the old one only when
// ConfirmaTOTP gets a code from it. In an account without one, codi is the
// code by mail of CodiPerTOTP.
func (s *Servei) NouTOTP(t, contrasenya, codi, ip string) (string, error) {
	defer s.panyTestimoni(t)()
	var uri string
	err := s.canviAmb(t, contrasenya, codi, perTOTP, ip, "totp_preparat", func(c *Compte, ara int64) error {
		secret, segell, err := s.nouSecret(c)
		c.TOTPNou, c.TOTPNouFins, uri = segell, ara+totpNouVida, URI(c.Correu, secret)
		return err
	})
	return uri, err
}

// ConfirmaTOTP switches to the prepared secret, closes every session, drops
// what was half done, and warns by mail. An account that had no TOTP leaves
// the codes by mail and gets its ten recovery codes, returned once; one that
// changes of app keeps the codes it has, and gets none.
func (s *Servei) ConfirmaTOTP(t, codiNou, ip string) ([]string, error) {
	defer s.panyTestimoni(t)()
	ara := s.p.Rellotge.Ara()
	c, err := s.perSessio(t, ara)
	if err != nil {
		return nil, err
	}
	if c.TOTPNou == nil || ara >= c.TOTPNouFins {
		return nil, ErrEstat
	}
	secret, err := s.p.Caixa.Obre(c.TOTPNou, adTOTP(&c))
	if err != nil {
		return nil, err
	}
	p, ok := comprovaTOTP(secret, codiNou, ara, 0)
	if !ok {
		return nil, errors.Join(ErrCredencial, s.anota("totp_canviat", &c, ip, "fallat"))
	}
	var codis []string
	if segonDe(&c) == SegonCorreu {
		codis = s.nousCodis(&c)
	}
	c.TOTP, c.TOTPPas, c.TOTPNou, c.TOTPNouFins, c.Segon = c.TOTPNou, p, nil, 0, ""
	c.Sessions, c.Repte, c.Restabliment, c.CodiCorreu = nil, nil, nil, nil
	if err := s.desa(&c, "totp_canviat", ip, "ok"); err != nil {
		return nil, err
	}
	_ = s.envia("avis_2fa", c.Correu, nil)
	return codis, nil
}

// Diferida turns the delayed recovery on or off (doc 20 §10.6). Turning it
// off stops one in progress.
func (s *Servei) Diferida(t string, activa bool, contrasenya, codi, ip string) error {
	defer s.panyTestimoni(t)()
	tipus := "diferida_desactivada"
	if activa {
		tipus = "diferida_activada"
	}
	return s.canvi(t, contrasenya, codi, ip, tipus, func(c *Compte, _ int64) error {
		c.Diferida = activa
		if !activa {
			c.Recuperacio = nil
		}
		_ = s.envia("avis_2fa", c.Correu, nil)
		return nil
	})
}

// Registre gives the owner the steps of the security log about the account.
func (s *Servei) Registre(t string) ([]Entrada, error) {
	defer s.panyTestimoni(t)()
	c, err := s.perSessio(t, s.p.Rellotge.Ara())
	if err != nil {
		return nil, err
	}
	return s.p.Comptes.RegistreDe(c.Ref, RegistreMax)
}

// totpNouVida is how long a secret prepared for a change of TOTP waits for
// its first code.
const totpNouVida = 30 * minut

// RegistreMax is how many entries of the security log an account is shown:
// its last ones.
const RegistreMax = 200

// repetits counts, in the hour they come, the requests that anyone can
// send without a session and that change nothing: the tries against
// addresses with no account, and the ones against an account that only get
// «wait», «limit» or «already running» for an answer. They are written to
// the log as one entry per account, kind and result when the hour is over.
// One entry each would let the log grow without end (S3), and would let
// whoever knows an address push the real entries of its owner out of the
// 200 the owner is shown (CTO review of PR 181).
type repetits struct {
	mu   sync.Mutex
	hora int64
	n    map[repetit]int
}

type repetit struct{ ref, tipus, resultat string }

// desconegut counts one request of kind tipus against an unknown address.
func (s *Servei) desconegut(tipus string) error {
	return s.repeteix(repetit{"", tipus, "desconegut"})
}

// repetida counts one request against the account c that changed nothing.
func (s *Servei) repetida(tipus string, c *Compte, resultat string) error {
	return s.repeteix(repetit{c.Ref, tipus, resultat})
}

func (s *Servei) repeteix(r repetit) error {
	ara := s.p.Rellotge.Ara()
	err := s.buidaDesconeguts(ara)
	s.desc.mu.Lock()
	defer s.desc.mu.Unlock()
	if s.desc.n == nil {
		s.desc.n = map[repetit]int{}
	}
	s.desc.hora = ara / hora
	s.desc.n[r]++
	return err
}

// buidaDesconeguts writes the counts of an hour that is over.
func (s *Servei) buidaDesconeguts(ara int64) error {
	s.desc.mu.Lock()
	if len(s.desc.n) == 0 || s.desc.hora == ara/hora {
		s.desc.mu.Unlock()
		return nil
	}
	n := s.desc.n
	s.desc.n = nil
	s.desc.mu.Unlock()
	claus := slices.SortedFunc(maps.Keys(n), func(a, b repetit) int {
		return cmp.Or(cmp.Compare(a.ref, b.ref), cmp.Compare(a.tipus, b.tipus), cmp.Compare(a.resultat, b.resultat))
	})
	var errs []error
	for _, k := range claus {
		errs = append(errs, s.anotaRef(k.tipus, k.ref, "", k.resultat, n[k]))
	}
	return errors.Join(errs...)
}

// DemanaRestabliment sends a reset link, valid 30 minutes and once, at most
// three an hour. It answers the same whether the account exists or not.
func (s *Servei) DemanaRestabliment(correu, ip string) error {
	defer s.panyAdreca(correu)()
	ara := s.p.Rellotge.Ara()
	id, err := NormalitzaCorreu(correu)
	if err != nil {
		return nil
	}
	c, err := s.llegeixViu(id)
	if errors.Is(err, ErrNoTrobat) {
		return s.desconegut("restabliment_demanat")
	} else if err != nil {
		return err
	}
	return s.enviaRestabliment(&c, ara, ip)
}

// enviaRestabliment sends the link. With a TOTP it will ask for it; without,
// the mailbox is enough.
func (s *Servei) enviaRestabliment(c *Compte, ara int64, ip string) error {
	// Three an hour up to six a day, and from there one every two hours:
	// whoever knows the address cannot fill its mailbox, and the owner is
	// never left a whole day without a reset (independent review).
	c.Restabliments = recents(c.Restabliments, ara-dia)
	if n := len(c.Restabliments); len(recents(slices.Clone(c.Restabliments), ara-hora)) >= restablimentsHora ||
		n >= restablimentsDia && ara < c.Restabliments[n-1]+restablimentLent {
		return s.repetida("restabliment_demanat", c, "limit")
	}
	t, h := nouTestimoni(s.p.Atzar)
	c.Restabliment = &Testimoni{Hash: h, Fins: ara + restablimentVida}
	c.Restabliments = append(c.Restabliments, ara)
	res, plantilla := "enviat", "restabliment"
	if segonDe(c) == SegonCorreu {
		plantilla = "restabliment_correu"
	}
	if err := s.envia(plantilla, c.Correu, map[string]string{"testimoni": t}); err != nil {
		res = "correu fallat"
	}
	return s.desa(c, "restabliment_demanat", ip, res)
}

// Restableix sets a new password from the link and, in an account with a
// TOTP, a second factor: there the mail alone never opens the account (doc 20
// §1.3). Without a TOTP the link is enough, whatever codi says, and also with
// the account locked: whoever tries codes cannot keep the owner out. It never
// opens a session.
func (s *Servei) Restableix(testimoni, codi, nova, ip string) error {
	defer s.panyTestimoni(testimoni)()
	ara := s.p.Rellotge.Ara()
	c, err := s.perTestimoni(testimoni, func(c *Compte) []byte { return hashDe(c.Restabliment) })
	if err != nil {
		return err
	}
	if ara >= c.Restabliment.Fins {
		c.Restabliment = nil
		return errors.Join(ErrTestimoni, s.desa(&c, "restabliment", ip, "caducat"))
	}
	if err := ComprovaContrasenya(nova, s.p.Comunes); err != nil {
		return err
	}
	usat := false
	if segonDe(&c) != SegonCorreu {
		if ara < c.BloquejatFins {
			return errors.Join(ErrEspera{c.BloquejatFins}, s.anota("restabliment", &c, ip, "espera"))
		}
		var ok bool
		usat, ok, err = s.segon(&c, codi, ara)
		if err != nil {
			return err
		}
		if !ok {
			res := s.falladaSegon(&c, ara)
			if c.Restabliment != nil {
				if c.Restabliment.Intents++; c.Restabliment.Intents >= intentsSegon {
					c.Restabliment = nil
				}
			}
			return errors.Join(ErrCredencial, s.desa(&c, "restabliment", ip, res))
		}
	}
	s.posaContrasenya(&c, nova)
	c.Restabliment, c.Sessions, c.Fallades, c.FalladesSegon, c.BloquejatFins, c.Repte = nil, nil, nil, nil, 0, nil
	c.CodiCorreu, c.CodisCorreu, c.TOTPNou, c.TOTPNouFins = nil, nil, nil, 0
	if err := s.desa(&c, "restabliment", ip, "ok"); err != nil {
		return err
	}
	_ = s.envia("avis_contrasenya", c.Correu, nil)
	s.avisCodi(&c, usat)
	return nil
}
