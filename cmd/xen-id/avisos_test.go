//go:build !js

package main

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/qtorb/9xadn/identitat"
)

type bustiaProva struct {
	rebuts map[string]int
	cau    bool
}

func (b *bustiaProva) Envia(m identitat.Missatge) error {
	if b.cau {
		return errors.New("smtp")
	}
	b.rebuts[m.Plantilla]++
	return nil
}

// Fifty engines that fall together send maxAvisosHora notices and no more,
// and never hold back the mails of the accounts.
func TestLimitAvisos(t *testing.T) {
	b := &bustiaProva{rebuts: map[string]int{}}
	ara := time.Unix(1_800_000_000, 0)
	callats := 0
	l := &limitAvisos{dins: b, ara: func() time.Time { return ara }, log: func(string) { callats++ }}
	cinquanta := func() {
		t.Helper()
		for i := range 50 {
			if err := l.Envia(identitat.Missatge{Plantilla: "avis_servei", Vars: map[string]string{"servei": fmt.Sprintf("xen-motor@b%02d.service", i+1)}}); err != nil {
				t.Fatal(err)
			}
			if err := l.Envia(identitat.Missatge{Plantilla: "un_altre"}); err != nil {
				t.Fatal(err)
			}
		}
	}
	// A mail that fails is not a sent one: the queue tries it again.
	b.cau = true
	for range 2 * maxAvisosHora {
		if l.Envia(identitat.Missatge{Plantilla: "avis_servei"}) == nil {
			t.Fatal("a mail that fails counts as sent")
		}
	}
	b.cau = false
	cinquanta()
	if b.rebuts["avis_servei"] != maxAvisosHora || b.rebuts["un_altre"] != 50 || callats != 50-maxAvisosHora {
		t.Fatalf("%v, %d dropped", b.rebuts, callats)
	}
	ara = ara.Add(time.Hour - time.Second)
	cinquanta()
	if b.rebuts["avis_servei"] != maxAvisosHora {
		t.Fatalf("before the hour: %v", b.rebuts)
	}
	ara = ara.Add(time.Second)
	cinquanta()
	if b.rebuts["avis_servei"] != 2*maxAvisosHora || b.rebuts["un_altre"] != 150 {
		t.Fatalf("after the hour: %v", b.rebuts)
	}
}
