package ninex_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/ninex"
	"github.com/qtorb/9xadn/brot"
	"github.com/qtorb/9xadn/perimetre"
)

const (
	ownerFP  = "sha256:9xadn-owner-albert-0123456789abcdef"
	vps      = "nuvol:vps-estrasburg"
	portatil = "dispositiu:macbook-albert"
	frase    = "frase mestra de reserva del propietari"
	dia0     = 20810
)

type node struct {
	id          string
	xpriv, xpub []byte
	spriv, spub []byte
}

func nouNode(t testing.TB, id string) node {
	t.Helper()
	xp, xpub, err := ninex.GenerateNodeKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sp, spub, err := ninex.GenerateSigner(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return node{id, xp, xpub, sp, spub}
}

func germina(t *testing.T) brot.Brot {
	t.Helper()
	e, err := perimetre.NouEstat(ownerFP, perimetre.PressupostDefecte())
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []perimetre.Desti{
		{ID: portatil, Classe: perimetre.ClasseDispositiu, Propietari: ownerFP, Autoritzat: true},
		{ID: vps, Classe: perimetre.ClasseNuvolPersonal, Propietari: ownerFP, Autoritzat: true},
	} {
		if err := e.AfegeixDesti(d); err != nil {
			t.Fatal(err)
		}
	}
	s := brot.SolicitudGerminacio{
		PareID: "organisme-arrel", NodeOrigen: vps, NodeDesti: portatil,
		OrgansRequerits: []brot.Organ{brot.OrganFitxersLocals}, Proposit: "mirar la carpeta de projectes", TTLDies: 3,
		Dia: dia0, Cicle: 1, Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1},
		Coneixement: []perimetre.NodeConegut{{DestiID: vps, ResumEstat: "vps estable", VistDia: dia0, Actiu: true}},
	}
	r, err := brot.Germina(e, s)
	if err != nil {
		t.Fatal(err)
	}
	if r.Solicitud != nil {
		if err := e.ResolAprovacio(perimetre.DecisioHumana{SolicitudID: r.Solicitud.ID, Propietari: ownerFP, Accio: perimetre.DecisioAprova}, dia0); err != nil {
			t.Fatal(err)
		}
		s.AprovacioID = r.Solicitud.ID
		r, err = brot.Germina(e, s)
		if err != nil {
			t.Fatal(err)
		}
	}
	if r.Brot == nil {
		t.Fatalf("sense brot: %+v", r)
	}
	return *r.Brot
}

func TestSegellaIObreBrot(t *testing.T) {
	a, b := nouNode(t, vps), nouNode(t, portatil)
	orig := germina(t)
	raw, err := ninex.SegellaBrot(orig, b.xpub, frase, a.spriv, nil)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte(orig.Manifest.Proposit)) {
		t.Fatal("el proposit viatja en clar")
	}
	got, err := ninex.ObreBrot(raw, a.spub, b.xpriv)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, orig) {
		t.Fatalf("brot diferent:\n%+v\n%+v", got, orig)
	}
	got, err = ninex.ObreBrotAmbFrase(raw, a.spub, frase)
	if err != nil || !reflect.DeepEqual(got, orig) {
		t.Fatalf("frase de reserva: %v", err)
	}
	// Sense ranura de frase, la frase no obre.
	raw2, err := ninex.SegellaBrot(orig, b.xpub, "", a.spriv, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ninex.ObreBrotAmbFrase(raw2, a.spub, frase); err == nil {
		t.Fatal("obert amb frase sense ranura")
	}
}

func TestSignaturaAbansDeDesxifrar(t *testing.T) {
	a, b, c := nouNode(t, vps), nouNode(t, portatil), nouNode(t, "dispositiu:altre")
	orig := germina(t)
	raw, err := ninex.SegellaBrot(orig, b.xpub, "", a.spriv, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Un altre signant: ErrSignature, encara que la clau del node sigui bona.
	if _, err := ninex.ObreBrot(raw, c.spub, b.xpriv); !errors.Is(err, ninex.ErrSignature) {
		t.Fatalf("altre signant: %v", err)
	}
	// Sense signatura.
	f, err := ninex.NewNode(mustBlocs(t, orig), b.xpub, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	unsigned, err := f.Seal(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ninex.ObreBrot(unsigned, a.spub, b.xpriv); !errors.Is(err, ninex.ErrSignature) {
		t.Fatalf("sense signatura: %v", err)
	}
	// Signatura bona però node equivocat: ErrLocked.
	if _, err := ninex.ObreBrot(raw, a.spub, c.xpriv); !errors.Is(err, ninex.ErrLocked) {
		t.Fatalf("altre node: %v", err)
	}
	// Amb la clau equivocada I la signatura dolenta, guanya la signatura:
	// no s'arriba a desxifrar.
	if _, err := ninex.ObreBrot(raw, c.spub, c.xpriv); !errors.Is(err, ninex.ErrSignature) {
		t.Fatalf("ordre de comprovacio: %v", err)
	}
	// Cada bit girat invalida la signatura.
	for i := 0; i < len(raw); i += 7 {
		bad := bytes.Clone(raw)
		bad[i] ^= 1
		if _, err := ninex.ObreBrot(bad, a.spub, b.xpriv); err == nil {
			t.Fatalf("acceptat amb el bit %d girat", i)
		}
	}
}

func mustBlocs(t *testing.T, b brot.Brot) map[string][]byte {
	t.Helper()
	blocs, err := b.CodificaBlocs()
	if err != nil {
		t.Fatal(err)
	}
	return blocs
}

func TestErrorsSenseSecrets(t *testing.T) {
	a, b := nouNode(t, vps), nouNode(t, portatil)
	orig := germina(t)
	secret := "frase-amb-bearer abcdef"
	_, err := ninex.SegellaBrot(orig, b.xpub, secret[:5], a.spriv, nil)
	if err == nil || strings.Contains(err.Error(), secret[:5]) {
		t.Fatalf("frase curta: %v", err)
	}
	raw, err := ninex.SegellaBrot(orig, b.xpub, frase, a.spriv, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ninex.ObreBrotAmbFrase(raw, a.spub, "una altra frase mestra llarga")
	if err == nil || strings.Contains(err.Error(), "frase mestra") {
		t.Fatalf("frase dolenta: %v", err)
	}
	// Blocs que no són un brot.
	sealed, err := ninex.SegellaPerNode(map[string][]byte{"altra/cosa.json": []byte("{}")}, b.xpub, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	signed, err := ninex.Sign(sealed, a.spriv)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ninex.ObreBrot(signed, a.spub, b.xpriv); !errors.Is(err, ninex.ErrBrot) {
		t.Fatalf("blocs estranys: %v", err)
	}
}

func TestEmpaquetadorPort(t *testing.T) {
	ctx := context.Background()
	a, b, c := nouNode(t, vps), nouNode(t, portatil), nouNode(t, "dispositiu:altre")
	orig := germina(t)
	pkA, err := ninex.NouEmpaquetadorBrots(vps, a.xpriv, a.spriv, "", map[string]ninex.NodeConfiant{
		portatil: {X25519: b.xpub, Ed25519: b.spub},
		vps:      {X25519: a.xpub, Ed25519: a.spub},
	})
	if err != nil {
		t.Fatal(err)
	}
	pkB, err := ninex.NouEmpaquetadorBrots(portatil, b.xpriv, b.spriv, "", map[string]ninex.NodeConfiant{
		vps: {X25519: a.xpub, Ed25519: a.spub},
	})
	if err != nil {
		t.Fatal(err)
	}
	var _ brot.Empaquetador = pkA
	raw, err := pkA.Segella(ctx, mustBlocs(t, orig), portatil)
	if err != nil {
		t.Fatal(err)
	}
	if err := pkB.Verifica(ctx, raw, vps); err != nil {
		t.Fatal(err)
	}
	if err := pkB.Verifica(ctx, raw, c.id); !errors.Is(err, ninex.ErrNodeDesconegut) {
		t.Fatalf("origen desconegut: %v", err)
	}
	blocs, err := pkB.Obre(ctx, raw, portatil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := brot.DescodificaBlocs(blocs)
	if err != nil || !reflect.DeepEqual(got, orig) {
		t.Fatalf("port: %v", err)
	}
	if _, err := pkA.Segella(ctx, mustBlocs(t, orig), c.id); !errors.Is(err, ninex.ErrNodeDesconegut) {
		t.Fatalf("desti desconegut: %v", err)
	}
	if _, err := pkA.Signa(ctx, raw, portatil); !errors.Is(err, ninex.ErrNodeDesconegut) {
		t.Fatalf("signar com un altre: %v", err)
	}
	if _, err := pkB.Obre(ctx, raw, vps); !errors.Is(err, ninex.ErrNodeDesconegut) {
		t.Fatalf("obrir com un altre: %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := pkA.Segella(cancelled, mustBlocs(t, orig), portatil); !errors.Is(err, context.Canceled) {
		t.Fatalf("context: %v", err)
	}
	if _, err := ninex.NouEmpaquetadorBrots(vps, []byte("curta"), a.spriv, "", nil); !errors.Is(err, ninex.ErrNodeKey) {
		t.Fatalf("clau curta: %v", err)
	}
	if _, err := ninex.NouEmpaquetadorBrots(vps, a.xpriv, []byte("curta"), "", nil); !errors.Is(err, ninex.ErrSignerKey) {
		t.Fatalf("signant curt: %v", err)
	}
}

func FuzzObreBrot(f *testing.F) {
	a, b := nouNodeF(f)
	n := nouNode(f, vps)
	d := nouNode(f, portatil)
	if raw, err := SegellaBrotSeed(n, d); err == nil {
		f.Add(raw)
	}
	f.Add([]byte("9X02"))
	f.Add([]byte(""))
	f.Fuzz(func(t *testing.T, raw []byte) {
		_, _ = ninex.ObreBrot(raw, a, b)
	})
}

// SegellaBrotSeed fa un .9x qualsevol segellat i signat, com a llavor del fuzz.
func SegellaBrotSeed(n, d node) ([]byte, error) {
	raw, err := ninex.SegellaPerNode(map[string][]byte{"brot/manifest.json": []byte("{}")}, d.xpub, "", nil)
	if err != nil {
		return nil, err
	}
	return ninex.Sign(raw, n.spriv)
}

func nouNodeF(f *testing.F) ([]byte, []byte) {
	f.Helper()
	priv, _, err := ninex.GenerateNodeKey(rand.Reader)
	if err != nil {
		f.Fatal(err)
	}
	_, pub, err := ninex.GenerateSigner(rand.Reader)
	if err != nil {
		f.Fatal(err)
	}
	return pub, priv
}
