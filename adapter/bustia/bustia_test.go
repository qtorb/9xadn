package bustia_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/qtorb/9xadn/adapter/bustia"
	"github.com/qtorb/9xadn/adapter/ninex"
	"github.com/qtorb/9xadn/brot"
	"github.com/qtorb/9xadn/perimetre"
)

const (
	ownerFP  = "sha256:9xadn-owner-albert-0123456789abcdef"
	vps      = "nuvol:vps-estrasburg"
	portatil = "dispositiu:macbook/albert"
	dia0     = 20810
)

func obre(t *testing.T, dir string) *bustia.Bustia {
	t.Helper()
	b, err := bustia.Obre(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Tanca() })
	return b
}

func TestSafatesPerNode(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	b := obre(t, dir)
	if err := b.PublicaBrot(ctx, portatil, []byte("per al portatil")); err != nil {
		t.Fatal(err)
	}
	if err := b.PublicaBrot(ctx, portatil, []byte("per al portatil")); err != nil {
		t.Fatal(err) // idempotent
	}
	if err := b.PublicaBrot(ctx, vps, []byte("per al vps")); err != nil {
		t.Fatal(err)
	}
	got, err := b.RecullBrots(ctx, portatil)
	if err != nil || len(got) != 1 || string(got[0]) != "per al portatil" {
		t.Fatalf("portatil: %q %v", got, err)
	}
	got, err = b.RecullBrots(ctx, vps)
	if err != nil || len(got) != 1 || string(got[0]) != "per al vps" {
		t.Fatalf("vps: %q %v", got, err)
	}
	got, err = b.RecullBrots(ctx, "dispositiu:ningu")
	if err != nil || len(got) != 0 {
		t.Fatalf("buit: %q %v", got, err)
	}
	// Estructura: cap nom de carpeta porta l'identificador en clar ni "/".
	entries, _ := os.ReadDir(filepath.Join(dir, "brots"))
	if len(entries) != 2 {
		t.Fatalf("carpetes: %d", len(entries))
	}
	for _, e := range entries {
		if len(e.Name()) != 64 || strings.Contains(e.Name(), "dispositiu") {
			t.Fatalf("nom de carpeta: %s", e.Name())
		}
	}
	// Permisos 0600.
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if fi, err := d.Info(); err == nil && fi.Mode().Perm() != 0o600 {
				t.Errorf("%s amb permisos %o", p, fi.Mode().Perm())
			}
		}
		return nil
	})
}

func TestIdsNoValids(t *testing.T) {
	ctx := context.Background()
	b := obre(t, t.TempDir())
	for _, id := range []string{"", ".", "..", "../fora", "a/../../b", "..\\fora", "a\\b", "/absolut", "final/", "a b", "a\x00b", "a\nb", " " + vps, strings.Repeat("a", 201), "dispositiu:../x"} {
		if err := b.PublicaBrot(ctx, id, []byte("x")); !errors.Is(err, bustia.ErrIDNoValid) {
			t.Errorf("PublicaBrot(%q) = %v", id, err)
		}
		if _, err := b.RecullBrots(ctx, id); !errors.Is(err, bustia.ErrIDNoValid) {
			t.Errorf("RecullBrots(%q) = %v", id, err)
		}
		if _, err := b.RecullDeltas(ctx, id); !errors.Is(err, bustia.ErrIDNoValid) {
			t.Errorf("RecullDeltas(%q) = %v", id, err)
		}
		if _, err := b.RecullAturaTot(ctx, id); !errors.Is(err, bustia.ErrIDNoValid) {
			t.Errorf("RecullAturaTot(%q) = %v", id, err)
		}
		if _, err := b.Carrega(ctx, id); !errors.Is(err, bustia.ErrIDNoValid) {
			t.Errorf("Carrega(%q) = %v", id, err)
		}
	}
	for _, raw := range [][]byte{nil, {}} {
		if err := b.PublicaDelta(ctx, raw); !errors.Is(err, bustia.ErrMida) {
			t.Errorf("buit: %v", err)
		}
	}
}

func TestEnllacosFora(t *testing.T) {
	ctx := context.Background()
	dir, fora := t.TempDir(), t.TempDir()
	b := obre(t, dir)
	if err := os.Symlink(fora, filepath.Join(dir, "brots")); err != nil {
		t.Skip(err)
	}
	if err := b.PublicaBrot(ctx, portatil, []byte("x")); err == nil {
		t.Fatal("ha escrit a traves d'un enllac")
	}
	if entries, _ := os.ReadDir(fora); len(entries) != 0 {
		t.Fatalf("escrit fora de l'arrel: %d", len(entries))
	}
	// Un fitxer que és un enllaç no es llegeix.
	if err := b.PublicaDelta(ctx, []byte("delta")); err != nil {
		t.Fatal(err)
	}
	secret := filepath.Join(fora, "secret")
	_ = os.WriteFile(secret, []byte("fora"), 0o600)
	entries, _ := os.ReadDir(filepath.Join(dir, "deltes"))
	_ = os.Remove(filepath.Join(dir, "deltes", entries[0].Name()))
	_ = os.Symlink(secret, filepath.Join(dir, "deltes", entries[0].Name()))
	got, err := b.RecullDeltas(ctx, vps)
	if err != nil || len(got) != 0 {
		t.Fatalf("enllac llegit: %q %v", got, err)
	}
}

func TestFitxerAlteratOParcial(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	b := obre(t, dir)
	if err := b.PublicaDelta(ctx, []byte("delta bo")); err != nil {
		t.Fatal(err)
	}
	d := filepath.Join(dir, "deltes")
	_ = os.WriteFile(filepath.Join(d, ".tmp-abcdef"), []byte("parcial"), 0o600)
	_ = os.WriteFile(filepath.Join(d, strings.Repeat("a", 64)+".9x"), []byte("no coincideix"), 0o600)
	_ = os.WriteFile(filepath.Join(d, "notes.txt"), []byte("res"), 0o600)
	got, err := b.RecullDeltas(ctx, vps)
	if err != nil || len(got) != 1 || string(got[0]) != "delta bo" {
		t.Fatalf("deltes: %q %v", got, err)
	}
}

func TestSobreescripturaAtomica(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	b := obre(t, dir)
	e, _ := perimetre.NouEstat(ownerFP, perimetre.PressupostDefecte())
	if _, err := b.Carrega(ctx, ownerFP); !errors.Is(err, bustia.ErrNoTrobat) {
		t.Fatalf("sense estat: %v", err)
	}
	if err := b.Desa(ctx, e); err != nil {
		t.Fatal(err)
	}
	// Un lector concurrent mai no veu un estat parcial.
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			got, err := b.Carrega(ctx, ownerFP)
			if err != nil || got.Perimetre.Propietari != ownerFP {
				t.Errorf("lectura parcial: %v", err)
				return
			}
		}
	}()
	for i := 0; i < 30; i++ {
		if i%2 == 0 {
			_ = e.AfegeixDesti(perimetre.Desti{ID: fmt.Sprintf("nuvol:n%d", i), Classe: perimetre.ClasseNuvolPersonal, Propietari: ownerFP, Autoritzat: true})
		}
		if err := b.Desa(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	close(stop)
	wg.Wait()
	entries, _ := os.ReadDir(filepath.Join(dir, "estat"))
	if len(entries) != 1 {
		t.Fatalf("temporals deixats: %d fitxers", len(entries))
	}
	got, err := b.Carrega(ctx, ownerFP)
	if err != nil || !reflect.DeepEqual(got.Perimetre.Destins, e.Perimetre.Destins) {
		t.Fatalf("estat final: %v", err)
	}
	// Estat corrupte.
	_ = os.WriteFile(filepath.Join(dir, "estat", entries[0].Name()), []byte("{"), 0o600)
	if _, err := b.Carrega(ctx, ownerFP); !errors.Is(err, bustia.ErrEstatNoValid) {
		t.Fatalf("corrupte: %v", err)
	}
}

func TestConcurrencia(t *testing.T) {
	ctx := context.Background()
	b := obre(t, t.TempDir())
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				_ = b.PublicaBrot(ctx, portatil, []byte(fmt.Sprintf("brot %d %d", i, j)))
				_ = b.PublicaDelta(ctx, []byte(fmt.Sprintf("delta %d", j)))
				_ = b.PublicaAturaTot(ctx, []byte(fmt.Sprintf("ordre %d", j)))
				_, _ = b.RecullBrots(ctx, portatil)
				_, _ = b.RecullDeltas(ctx, vps)
				_, _ = b.RecullAturaTot(ctx, vps)
			}
		}(i)
	}
	wg.Wait()
	got, _ := b.RecullBrots(ctx, portatil)
	d, _ := b.RecullDeltas(ctx, vps)
	o, _ := b.RecullAturaTot(ctx, vps)
	if len(got) != 160 || len(d) != 20 || len(o) != 20 {
		t.Fatalf("recomptes: %d %d %d", len(got), len(d), len(o))
	}
}

// TestDosNodes fa el viatge complet entre dos nodes per la bústia: el VPS
// germina un brot, el segella i signa per al portàtil i el deixa a la
// bústia; el portàtil el recull, en verifica la signatura, l'obre, el posa
// en quarantena i l'activa; després tots dos es passen deltes i el
// propietari publica l'aturada global.
func TestDosNodes(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir() // la carpeta sincronitzada, vista pels dos nodes
	nodeA, nodeB := obre(t, dir), obre(t, dir)

	xpA, xpubA, _ := ninex.GenerateNodeKey(rand.Reader)
	xpB, xpubB, _ := ninex.GenerateNodeKey(rand.Reader)
	spA, spubA, _ := ninex.GenerateSigner(rand.Reader)
	spB, spubB, _ := ninex.GenerateSigner(rand.Reader)
	empA, err := ninex.NouEmpaquetadorBrots(vps, xpA, spA, "", map[string]ninex.NodeConfiant{portatil: {X25519: xpubB}, vps: {X25519: xpubA, Ed25519: spubA}})
	if err != nil {
		t.Fatal(err)
	}
	empB, err := ninex.NouEmpaquetadorBrots(portatil, xpB, spB, "", map[string]ninex.NodeConfiant{vps: {X25519: xpubA, Ed25519: spubA}, portatil: {X25519: xpubB, Ed25519: spubB}})
	if err != nil {
		t.Fatal(err)
	}

	e, _ := perimetre.NouEstat(ownerFP, perimetre.PressupostDefecte())
	for _, d := range []perimetre.Desti{
		{ID: portatil, Classe: perimetre.ClasseDispositiu, Propietari: ownerFP, Autoritzat: true},
		{ID: vps, Classe: perimetre.ClasseNuvolPersonal, Propietari: ownerFP, Autoritzat: true},
	} {
		if err := e.AfegeixDesti(d); err != nil {
			t.Fatal(err)
		}
	}
	corrent := perimetre.EstatDispositiu{BateriaPct: -1}
	s := brot.SolicitudGerminacio{PareID: "organisme-arrel", NodeOrigen: vps, NodeDesti: portatil,
		OrgansRequerits: []brot.Organ{brot.OrganFitxersLocals}, Proposit: "mirar la carpeta de projectes", TTLDies: 3,
		Dia: dia0, Cicle: 1, Dispositiu: corrent}
	r, err := brot.Germina(e, s)
	if err != nil {
		t.Fatal(err)
	}
	if r.Solicitud != nil {
		if err := e.ResolAprovacio(perimetre.DecisioHumana{SolicitudID: r.Solicitud.ID, Propietari: ownerFP, Accio: perimetre.DecisioAprova}, dia0); err != nil {
			t.Fatal(err)
		}
		s.AprovacioID = r.Solicitud.ID
		if r, err = brot.Germina(e, s); err != nil {
			t.Fatal(err)
		}
	}
	if r.Brot == nil {
		t.Fatalf("sense brot: %+v", r)
	}
	orig := *r.Brot
	blocs, err := orig.CodificaBlocs()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := empA.Segella(ctx, blocs, portatil)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("projectes")) {
		t.Fatal("contingut en clar a la bustia")
	}
	if err := nodeA.PublicaBrot(ctx, orig.Manifest.NodeDesti, raw); err != nil {
		t.Fatal(err)
	}
	if err := nodeA.Desa(ctx, e); err != nil {
		t.Fatal(err)
	}

	// El portàtil es desperta i fa pull.
	rebuts, err := nodeB.RecullBrots(ctx, portatil)
	if err != nil || len(rebuts) != 1 {
		t.Fatalf("recollits: %d %v", len(rebuts), err)
	}
	if err := empB.Verifica(ctx, rebuts[0], vps); err != nil {
		t.Fatal(err)
	}
	oberts, err := empB.Obre(ctx, rebuts[0], portatil)
	if err != nil {
		t.Fatal(err)
	}
	arribat, err := brot.DescodificaBlocs(oberts)
	if err != nil || !reflect.DeepEqual(arribat, orig) || arribat.Manifest.Estat != brot.EstatQuarantena {
		t.Fatalf("arribat: %v %+v", err, arribat.Manifest)
	}
	eb, err := nodeB.Carrega(ctx, ownerFP)
	if err != nil {
		t.Fatal(err)
	}
	act := brot.SolicitudActivacio{NodeLocal: portatil, OrgansLocals: []brot.Organ{brot.OrganFitxersLocals}, Dia: dia0, Cicle: 1, Dispositiu: corrent}
	ra, err := brot.Activa(eb, arribat, act)
	if err != nil {
		t.Fatal(err)
	}
	if ra.Solicitud != nil {
		if err := eb.ResolAprovacio(perimetre.DecisioHumana{SolicitudID: ra.Solicitud.ID, Propietari: ownerFP, Accio: perimetre.DecisioAprova}, dia0); err != nil {
			t.Fatal(err)
		}
		act.AprovacioID = ra.Solicitud.ID
		if ra, err = brot.Activa(eb, arribat, act); err != nil {
			t.Fatal(err)
		}
	}
	if ra.Brot.Manifest.Estat != brot.EstatActiu {
		t.Fatalf("activacio: %+v", ra)
	}

	// Pol·linització: el portàtil publica un delta segellat per al VPS.
	d, err := brot.CreaDelta(ownerFP, orig.Manifest.ID, portatil, []perimetre.NodeConegut{{DestiID: portatil, ResumEstat: "carpeta mirada", VistDia: dia0, Actiu: true}}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	dj, _ := json.Marshal(d)
	draw, err := empB.Segella(ctx, map[string][]byte{"brot/delta.json": dj}, vps)
	if err != nil {
		t.Fatal(err)
	}
	if err := nodeB.PublicaDelta(ctx, draw); err != nil {
		t.Fatal(err)
	}
	deltas, err := nodeA.RecullDeltas(ctx, vps)
	if err != nil || len(deltas) != 1 || !bytes.Equal(deltas[0], draw) {
		t.Fatalf("deltes: %d %v", len(deltas), err)
	}

	// Aturada global signada pel portàtil (el mòbil del propietari hi és).
	ordre, err := empB.Segella(ctx, map[string][]byte{"ordre/atura_tot.json": []byte(`{"ordre":"atura_tot"}`)}, vps)
	if err != nil {
		t.Fatal(err)
	}
	if err := nodeB.PublicaAturaTot(ctx, ordre); err != nil {
		t.Fatal(err)
	}
	ordres, err := nodeA.RecullAturaTot(ctx, vps)
	if err != nil || len(ordres) != 1 {
		t.Fatalf("ordres: %d %v", len(ordres), err)
	}
	if err := ninex.Verify(ordres[0], spubB); err != nil {
		t.Fatal(err)
	}
	aturat := brot.AplicaAturaTot(ra.Brot)
	if aturat.Manifest.Estat != brot.EstatAturat {
		t.Fatalf("aturada: %s", aturat.Manifest.Estat)
	}
}
