//go:build !js

package main

// Ports del panell local. El valor per defecte és 18790. Els ports 8787,
// 8788 i 8790 queden reservats i es rebutgen a tot arreu on xen-node
// escolta, incloent-hi --addr i qualsevol override.

import (
	"errors"
	"fmt"
	"net"
	"strconv"
)

const (
	portAppDefecte = 18790
	portReservatA  = 8787
	portReservatB  = 8788
	portReservatC  = 8790
	// portAppAntic: instàncies anteriors a v0.06.0 escoltaven aquí.
	// Només es consulta per al relleu; mai no s'hi torna a escoltar.
	portAppAntic = 8790
)

var errPortReservat = errors.New("xen-node: ports 8787, 8788 and 8790 are reserved and cannot be used. Bind the local panel to 127.0.0.1:18790 or another free loopback port")

func portReservat(p int) bool {
	return p == portReservatA || p == portReservatB || p == portReservatC
}

func portDeAddr(addr string) (int, bool) {
	_, ps, err := net.SplitHostPort(addr)
	if err != nil {
		return 0, false
	}
	p, err := strconv.Atoi(ps)
	if err != nil {
		return 0, false
	}
	return p, true
}

func rebutjaPortReservat(addr string) error {
	p, ok := portDeAddr(addr)
	if !ok {
		return nil
	}
	if portReservat(p) {
		return fmt.Errorf("%w (requested %s)", errPortReservat, addr)
	}
	return nil
}
