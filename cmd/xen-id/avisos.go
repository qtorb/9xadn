//go:build !js

package main

import (
	"time"

	"github.com/qtorb/9xadn/identitat"
)

// maxAvisosHora is how many notices of failed services xen-id correu sends
// in an hour, all services together. systemd already limits each service
// (xen-avis-beta.conf), but the fifty places are fifty services: if they
// fell together, the notices would go out through the mailbox that sends the
// codes of the sign-ups, ahead of them, and the provider could block it.
const maxAvisosHora = 12

// limitAvisos drops the notices beyond the limit and lets every other mail
// through. The failed services stay listed in systemctl --failed. Only the
// loop of the queue calls it, so it has no lock.
type limitAvisos struct {
	dins    identitat.Correu
	ara     func() time.Time
	log     func(string)
	enviats []time.Time // the notices of the last hour, in order
}

func (l *limitAvisos) Envia(m identitat.Missatge) error {
	if m.Plantilla != "avis_servei" {
		return l.dins.Envia(m)
	}
	ara := l.ara()
	for len(l.enviats) > 0 && ara.Sub(l.enviats[0]) >= time.Hour {
		l.enviats = l.enviats[1:]
	}
	if len(l.enviats) >= maxAvisosHora {
		l.log("límit d'avisos per hora: no s'envia el de " + m.Vars["servei"])
		return nil // the queue forgets it
	}
	if err := l.dins.Envia(m); err != nil {
		return err
	}
	l.enviats = append(l.enviats, ara)
	return nil
}
