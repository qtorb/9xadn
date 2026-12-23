package perimetre_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/qtorb/9xadn/perimetre"
)

func TestFusionaEstatsDeterministaIBifurcacio(t *testing.T) {
	const prop = "propietari-fusio-0001"
	a, err := perimetre.NouEstat(prop, perimetre.PressupostDefecte())
	if err != nil {
		t.Fatal(err)
	}
	b, err := perimetre.NouEstat(prop, perimetre.PressupostDefecte())
	if err != nil {
		t.Fatal(err)
	}

	// Ambdós parteixen d'un destí comú i n'afegeixen un de diferent.
	dA := perimetre.Desti{ID: "dispositiu:macbook", Classe: perimetre.ClasseDispositiu, Propietari: prop, Autoritzat: true, AfegitDia: 100}
	dB := perimetre.Desti{ID: "nuvol:vps", Classe: perimetre.ClasseNuvolPersonal, Propietari: prop, Autoritzat: true, AfegitDia: 101}
	_ = a.AfegeixDesti(dA)
	_ = b.AfegeixDesti(dA)
	_ = b.AfegeixDesti(dB)

	// Dos nodes registren peticions concurrents (bifurcació de la cadena).
	pa := perimetre.Peticio{CucID: "cuc-a", Tipus: perimetre.TipusReplica, DestiID: "dispositiu:macbook", Dia: 100, Cicle: 1, Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1}}
	pb := perimetre.Peticio{CucID: "cuc-b", Tipus: perimetre.TipusReplica, DestiID: "nuvol:vps", Dia: 100, Cicle: 1, Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1}}
	da := a.Avalua(pa)
	db := b.Avalua(pb)
	if da.Solicitud == nil || db.Solicitud == nil {
		t.Fatalf("esperades dues sol·licituds pendents")
	}

	// Commutativitat: FusionaEstats(a, b) == FusionaEstats(b, a).
	m1, err := perimetre.FusionaEstats(a, b)
	if err != nil {
		t.Fatal(err)
	}
	m2, err := perimetre.FusionaEstats(b, a)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m1, m2) {
		t.Fatalf("fusió no commutativa")
	}
	if err := perimetre.VerificaCadena(m1.Registre); err != nil {
		t.Fatalf("cadena fusionada trencada: %v", err)
	}
	if len(m1.Registre) != 2 || len(m1.Perimetre.Destins) != 2 || len(m1.Pendents) != 2 {
		t.Fatalf("estat fusionat incomplet: reg=%d destins=%d pendents=%d", len(m1.Registre), len(m1.Perimetre.Destins), len(m1.Pendents))
	}

	// Idempotència: tornar a fusionar el resultat amb qualsevol dels originals no duplica res.
	m3, err := perimetre.FusionaEstats(m1, a)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m1, m3) {
		t.Fatalf("fusió no idempotent amb a")
	}
	m4, err := perimetre.FusionaEstats(m1, b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m1, m4) {
		t.Fatalf("fusió no idempotent amb b")
	}
}

func TestFusionaEstatsAprovacionsFailClosed(t *testing.T) {
	const prop = "propietari-fusio-0002"
	a, _ := perimetre.NouEstat(prop, perimetre.PressupostDefecte())
	_ = a.AfegeixDesti(perimetre.Desti{ID: "dispositiu:macbook", Classe: perimetre.ClasseDispositiu, Propietari: prop, Autoritzat: true, AfegitDia: 100})
	dec := a.Avalua(perimetre.Peticio{CucID: "cuc-1", Tipus: perimetre.TipusReplica, DestiID: "dispositiu:macbook", Dia: 100, Cicle: 1, Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1}})
	solID := dec.Solicitud.ID

	// Clona l'estat a b abans de resoldre.
	b, _ := perimetre.FusionaEstats(a)

	// A aprova, B denega -> fail-closed: guanya la denegació.
	if err := a.ResolAprovacio(perimetre.DecisioHumana{SolicitudID: solID, Propietari: prop, Accio: perimetre.DecisioAprova}, 100); err != nil {
		t.Fatal(err)
	}
	if err := b.ResolAprovacio(perimetre.DecisioHumana{SolicitudID: solID, Propietari: prop, Accio: perimetre.DecisioDenega}, 100); err != nil {
		t.Fatal(err)
	}
	m, err := perimetre.FusionaEstats(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if !m.Pendents[solID].Denegada || m.Pendents[solID].Aprovada {
		t.Fatalf("denegació hauria de guanyar: %+v", m.Pendents[solID])
	}
}

func TestFusionaEstatsRebutjaAlteratIPropietariDiferent(t *testing.T) {
	a, _ := perimetre.NouEstat("propietari-fusio-0003", perimetre.PressupostDefecte())
	b, _ := perimetre.NouEstat("propietari-fusio-0004", perimetre.PressupostDefecte())
	if _, err := perimetre.FusionaEstats(a, b); !errors.Is(err, perimetre.ErrPropietariNoAutoritz) {
		t.Fatalf("esperat ErrPropietariNoAutoritz, obtingut %v", err)
	}
	_ = a.AfegeixDesti(perimetre.Desti{ID: "dispositiu:a", Classe: perimetre.ClasseDispositiu, Propietari: "propietari-fusio-0003", Autoritzat: true})
	a.Avalua(perimetre.Peticio{CucID: "c1", Tipus: perimetre.TipusExplora, DestiID: "dispositiu:a", Dia: 10, Cicle: 1, Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1}})
	a.Registre[0].Hash = "0000"
	if _, err := perimetre.FusionaEstats(a); !errors.Is(err, perimetre.ErrCadenaTrencada) {
		t.Fatalf("esperat ErrCadenaTrencada, obtingut %v", err)
	}
}
