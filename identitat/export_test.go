package identitat

// CodiTOTP gives the external tests the code of a secret at time t.
func CodiTOTP(secret []byte, t int64) string { return codiTOTP(secret, t/totpPas, totpXifres) }

// LentesMax gives the external tests the bound of slow hashes of sign-ins.
const LentesMax = lentesMax

// LentesAltres is how many of them the networks that are not known may fill.
const LentesAltres = lentesMax - lentesReserva

// Fallades gives the external tests the wrong passwords counted for an
// address from an IP, and for the address from anywhere.
func (s *Servei) Fallades(id, ip string) (parell, adreca int) {
	t := s.intents()
	t.mu.Lock()
	defer t.mu.Unlock()
	if e := t.m[t.clau("parell", id, ip)]; e != nil {
		parell = len(e.fallades)
	}
	if e := t.m[t.clau("adreca", id, "")]; e != nil {
		adreca = len(e.fallades)
	}
	return parell, adreca
}

// IntentsMax bounds the table of wrong passwords, before its first use.
func (s *Servei) IntentsMax(n int) { s.int.max = n }

// Intents is how many entries the table of wrong passwords holds.
func (s *Servei) Intents() int {
	t := s.intents()
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.m)
}

const FalladesCompteMax = falladesCompteMax

// Coneguda says whether a complete sign-in came from the network of ip.
func (s *Servei) Coneguda(ip string) bool { return s.coneguda(s.xarxa(ip)) }
