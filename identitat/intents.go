package identitat

import (
	"crypto/sha256"
	"sync"
)

// The wrong passwords of a sign-in are counted in memory, by address and
// by where they come from, and never in the account (S4 of the independent
// review, and BUILDER214):
//
//   - by address and network: the growing wait and the 15-minute lock are of
//     that pair, so whoever knows an address cannot keep its owner out from
//     another network. The network is what Config.Xarxa says of the IP: the
//     /48 of an IPv6 address, so that one site with its many /64 is one;
//   - by address alone, with a much higher limit, so that many networks
//     together are still bounded: a thousand tries an hour are nothing
//     against a password that passes the rules and a second factor, and
//     locking an address takes a hundred networks.
//
// An address with no account is counted the same way, so it waits and locks
// the same: the answer does not say whether the account exists. The tables
// are bounded, lost when the server restarts, and hold no address: the keys
// are hashes with a salt made when the server starts.
const (
	falladesCompteMax = 1000 // wrong passwords of one address in an hour, from anywhere
	intentsMaxDefecte = 20000
)

type intent struct {
	fallades  []int64
	bloquejat int64
	vist      int64
}

type intents struct {
	mu  sync.Mutex
	sal []byte
	m   map[[32]byte]*intent
	max int
}

func (t *intents) clau(mena, id, ip string) [32]byte {
	h := sha256.New()
	h.Write(t.sal)
	for _, s := range []string{mena, id, ip} {
		h.Write([]byte{byte(len(s) >> 8), byte(len(s))})
		h.Write([]byte(s))
	}
	return [32]byte(h.Sum(nil))
}

// viu says whether an entry still counts for anything.
func (e *intent) viu(ara int64) bool {
	return ara < e.bloquejat || len(e.fallades) > 0 && e.fallades[len(e.fallades)-1] > ara-hora
}

// de returns the entry of k, making it (and room for it) if crea is set.
func (t *intents) de(k [32]byte, ara int64, crea bool) *intent {
	e := t.m[k]
	if e != nil || !crea {
		return e
	}
	if t.m == nil {
		t.m = map[[32]byte]*intent{}
	}
	if len(t.m) >= t.max {
		var vella [32]byte
		quan, hiHa := int64(0), false
		for k, v := range t.m {
			if !v.viu(ara) {
				delete(t.m, k)
			} else if !hiHa || v.vist < quan {
				vella, quan, hiHa = k, v.vist, true
			}
		}
		if len(t.m) >= t.max {
			delete(t.m, vella)
		}
	}
	e = &intent{}
	t.m[k] = e
	return e
}

// espera says until when no password of id is checked for ip: the lock of
// the address, or the lock or the growing wait of the pair. 0: now.
func (t *intents) espera(id, ip string, ara int64) int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	var fins int64
	if e := t.de(t.clau("adreca", id, ""), ara, false); e != nil && ara < e.bloquejat {
		fins = e.bloquejat
	}
	e := t.de(t.clau("parell", id, ip), ara, false)
	if e == nil {
		return fins
	}
	if ara < e.bloquejat {
		return max(fins, e.bloquejat)
	}
	e.fallades = recents(e.fallades, ara-hora)
	if n := len(e.fallades); n > 0 {
		w := int64(esperaMax)
		if n <= 6 {
			w = min(int64(1)<<(n-1), esperaMax)
		}
		if f := e.fallades[n-1] + w; ara < f {
			fins = max(fins, f)
		}
	}
	return fins
}

// falla counts a wrong password and says whether it locked the pair (the
// tenth in an hour) or the whole address (the hundredth).
func (t *intents) falla(id, ip string, ara int64) (parell, adreca bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	compta := func(k [32]byte, max int) bool {
		e := t.de(k, ara, true)
		e.vist = ara
		e.fallades = append(recents(e.fallades, ara-hora), ara)
		if len(e.fallades) < max {
			return false
		}
		e.bloquejat, e.fallades = ara+bloqueig, nil
		return true
	}
	return compta(t.clau("parell", id, ip), falladesMax), compta(t.clau("adreca", id, ""), falladesCompteMax)
}

// encerta forgets the wrong passwords of the pair after a right one. The
// count of the address stays: a right password from one place says nothing
// about the tries from the others.
func (t *intents) encerta(id, ip string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.m, t.clau("parell", id, ip))
}
