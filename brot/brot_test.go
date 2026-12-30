package brot_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/qtorb/9xadn/brot"
	"github.com/qtorb/9xadn/perimetre"
)

const (
	ownerFP  = "sha256:9xadn-owner-albert-0123456789abcdef"
	vps      = "nuvol:vps-estrasburg"
	portatil = "dispositiu:macbook-albert"
	dia0     = 20810
)

var corrent = perimetre.EstatDispositiu{BateriaPct: -1}

func colonia(t *testing.T) *perimetre.EstatColonia {
	t.Helper()
	e, err := perimetre.NouEstat(ownerFP, perimetre.PressupostDefecte())
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []perimetre.Desti{
		{ID: portatil, Classe: perimetre.ClasseDispositiu, Propietari: ownerFP, Autoritzat: true},
		{ID: vps, Classe: perimetre.ClasseNuvolPersonal, Propietari: ownerFP, Autoritzat: true},
		{ID: "dispositiu:telefon-revocat", Classe: perimetre.ClasseDispositiu, Propietari: ownerFP, Autoritzat: false},
	} {
		if err := e.AfegeixDesti(d); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func aprova(t *testing.T, e *perimetre.EstatColonia, id string, dia int) {
	t.Helper()
	if err := e.ResolAprovacio(perimetre.DecisioHumana{SolicitudID: id, Propietari: ownerFP, Accio: perimetre.DecisioAprova}, dia); err != nil {
		t.Fatal(err)
	}
}

func solicitud(proposit string) brot.SolicitudGerminacio {
	return brot.SolicitudGerminacio{
		PareID: "organisme-arrel", Profunditat: 0, NodeOrigen: vps, NodeDesti: portatil,
		OrgansRequerits: []brot.Organ{brot.OrganFitxersLocals}, Proposit: proposit, TTLDies: 3,
		Dia: dia0, Cicle: 1, Dispositiu: corrent,
		Coneixement: []perimetre.NodeConegut{{DestiID: vps, ResumEstat: "vps estable", Capacitats: []string{"xarxa_24x7"}, VistDia: dia0, Actiu: true}},
	}
}

// germinaAprovat fa la germinació amb aprovació d'un toc.
func germinaAprovat(t *testing.T, e *perimetre.EstatColonia, s brot.SolicitudGerminacio) brot.Brot {
	t.Helper()
	r, err := brot.Germina(e, s)
	if err != nil {
		t.Fatal(err)
	}
	if r.Resultat != perimetre.ResultatPendent || r.Solicitud == nil || r.Brot != nil {
		t.Fatalf("esperat pendent sense brot, obtingut %+v", r)
	}
	aprova(t, e, r.Solicitud.ID, s.Dia)
	s.AprovacioID = r.Solicitud.ID
	r, err = brot.Germina(e, s)
	if err != nil {
		t.Fatal(err)
	}
	if r.Resultat != perimetre.ResultatPermes || r.Brot == nil {
		t.Fatalf("esperat brot permes, obtingut %+v", r)
	}
	return *r.Brot
}

func TestCicleBiologicComplet(t *testing.T) {
	// 1. Detecció de nínxol.
	if !brot.TeOrgans([]brot.Organ{brot.OrganFitxersLocals, brot.OrganModelLocal}, []brot.Organ{brot.OrganFitxersLocals}) {
		t.Fatal("el portatil te fitxers_locals")
	}
	if brot.TeOrgans([]brot.Organ{brot.OrganXarxa24x7}, []brot.Organ{brot.OrganFitxersLocals}) {
		t.Fatal("el vps no te fitxers_locals")
	}

	e := colonia(t)
	// 2-3. Germinació i aprovació d'un toc.
	b := germinaAprovat(t, e, solicitud("revisar carpeta local"))
	if b.Manifest.Estat != brot.EstatQuarantena || b.Manifest.Profunditat != 1 || b.Manifest.CaducaDia != dia0+3 {
		t.Fatalf("manifest inesperat: %+v", b.Manifest)
	}
	if b.HashArrel == "" || b.SeqArrel == 0 {
		t.Fatal("falta l'ancora del registre")
	}
	if err := perimetre.VerificaCadena(e.Registre); err != nil {
		t.Fatal(err)
	}

	// Viatge pels blocs .9x.
	blocs, err := b.CodificaBlocs()
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{brot.BlocManifest, brot.BlocConeixement, brot.BlocArrel} {
		if _, ok := blocs[n]; !ok {
			t.Fatalf("falta el bloc %s", n)
		}
	}
	rebut, err := brot.DescodificaBlocs(blocs)
	if err != nil || !reflect.DeepEqual(rebut, b) {
		t.Fatalf("roundtrip: %v\n%+v\n%+v", err, rebut, b)
	}

	// 4. Quarantena al portàtil: sense l'òrgan requerit, no s'activa.
	ra, _ := brot.Activa(e, rebut, brot.SolicitudActivacio{NodeLocal: portatil, OrgansLocals: []brot.Organ{brot.OrganModelLocal}, Dia: dia0, Cicle: 2, Dispositiu: corrent})
	if ra.Resultat != perimetre.ResultatDenegat || !errors.Is(ra.MotiuBrot, brot.ErrOrgansInsuficients) || ra.Brot.Manifest.Estat != brot.EstatQuarantena {
		t.Fatalf("organs: %+v", ra)
	}
	// Node equivocat.
	ra, _ = brot.Activa(e, rebut, brot.SolicitudActivacio{NodeLocal: vps, Dia: dia0, Cicle: 2, Dispositiu: corrent})
	if !errors.Is(ra.MotiuBrot, brot.ErrNodeDestiDiferent) {
		t.Fatalf("node desti: %+v", ra)
	}
	locals := []brot.Organ{brot.OrganFitxersLocals, brot.OrganModelLocal}
	ra, _ = brot.Activa(e, rebut, brot.SolicitudActivacio{NodeLocal: portatil, OrgansLocals: locals, Dia: dia0, Cicle: 2, Dispositiu: corrent})
	if ra.Resultat != perimetre.ResultatPendent || ra.Solicitud == nil || ra.Brot.Manifest.Estat != brot.EstatQuarantena {
		t.Fatalf("activacio sense aprovacio: %+v", ra)
	}
	aprova(t, e, ra.Solicitud.ID, dia0)
	ra, _ = brot.Activa(e, rebut, brot.SolicitudActivacio{NodeLocal: portatil, OrgansLocals: locals, Dia: dia0, Cicle: 3, Dispositiu: corrent, AprovacioID: ra.Solicitud.ID})
	if ra.Resultat != perimetre.ResultatPermes || ra.Brot.Manifest.Estat != brot.EstatActiu {
		t.Fatalf("activacio aprovada: %+v", ra)
	}
	actiu := ra.Brot

	// 5. Pol·linització entre dos nodes.
	m0 := brot.MemoriaDeBrot(actiu)
	dA, err := brot.CreaDelta(ownerFP, actiu.Manifest.ID, portatil,
		[]perimetre.NodeConegut{{DestiID: portatil, ResumEstat: "carpeta amb 3 fitxers", VistDia: dia0 + 1}},
		[]perimetre.Intent{{CucID: actiu.Manifest.ID, Tipus: perimetre.TipusExplora, DestiID: portatil, ResumEstat: "carpeta", Dia: dia0 + 1, Resultat: perimetre.ResultatExit}},
		e.Registre)
	if err != nil {
		t.Fatal(err)
	}
	dB, err := brot.CreaDelta(ownerFP, actiu.Manifest.ID, vps,
		[]perimetre.NodeConegut{{DestiID: portatil, ResumEstat: "carpeta amb 4 fitxers", VistDia: dia0 + 2}, {DestiID: vps, ResumEstat: "vps estable", VistDia: dia0 + 1}},
		[]perimetre.Intent{{CucID: "altre", Tipus: perimetre.TipusExplora, DestiID: portatil, ResumEstat: "carpeta", Dia: dia0 + 2, Resultat: perimetre.ResultatPermes}},
		nil)
	if err != nil {
		t.Fatal(err)
	}
	ab, err := brot.FusionaDelta(m0, dA)
	if err != nil {
		t.Fatal(err)
	}
	ab, err = brot.FusionaDelta(ab, dB)
	if err != nil {
		t.Fatal(err)
	}
	ba, err := brot.FusionaDelta(m0, dB)
	if err != nil {
		t.Fatal(err)
	}
	ba, err = brot.FusionaDelta(ba, dA)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ab, ba) {
		t.Fatalf("fusio dependent de l'ordre:\n%+v\n%+v", ab, ba)
	}
	idem, _ := brot.FusionaDelta(ab, dA)
	idem, _ = brot.FusionaDelta(idem, dB)
	if !reflect.DeepEqual(idem, ab) {
		t.Fatal("fusio no idempotent")
	}
	if len(ab.Intents) != 1 {
		t.Fatalf("intents deduplicats: %+v", ab.Intents)
	}
	for _, n := range ab.Coneixement {
		if n.DestiID == portatil && n.ResumEstat != "carpeta amb 4 fitxers" {
			t.Fatalf("guanya l'observacio mes recent: %+v", n)
		}
	}
	if !ab.JaProvada(perimetre.TipusExplora, portatil, "carpeta", dia0+2) {
		t.Fatal("el vps hauria de saber que el portatil ja ho ha provat")
	}
	if ab.JaProvada(perimetre.TipusExplora, portatil, "altra cosa", dia0+2) {
		t.Fatal("fals positiu")
	}
	if len(ab.Cadena) != len(e.Registre) {
		t.Fatal("cadena no absorbida")
	}

	// 6. Apoptosi per TTL i fre global.
	if got := brot.AvaluaApoptosi(actiu, dia0+3, false, false); got.Manifest.Estat != brot.EstatActiu {
		t.Fatal("el darrer dia encara viu")
	}
	cad := brot.AvaluaApoptosi(actiu, dia0+4, false, false)
	if cad.Manifest.Estat != brot.EstatCaducat {
		t.Fatalf("ttl: %+v", cad.Manifest)
	}
	if got := brot.AvaluaApoptosi(cad, dia0+4, true, false); got.Manifest.Estat != brot.EstatCaducat {
		t.Fatal("un brot caducat no canvia")
	}
	comp := brot.AvaluaApoptosi(actiu, dia0+1, true, false)
	if comp.Manifest.Estat != brot.EstatCompletat {
		t.Fatal("completat")
	}
	aturat := brot.AplicaAturaTot(actiu)
	if aturat.Manifest.Estat != brot.EstatAturat {
		t.Fatal("aturat")
	}
	if got := brot.AplicaAturaTot(rebut); got.Manifest.Estat != brot.EstatAturat {
		t.Fatal("aturat en quarantena")
	}
	ra, _ = brot.Activa(e, aturat, brot.SolicitudActivacio{NodeLocal: portatil, OrgansLocals: locals, Dia: dia0, Cicle: 4, Dispositiu: corrent})
	if !errors.Is(ra.MotiuBrot, brot.ErrEstatNoPermes) {
		t.Fatalf("reactivar aturat: %+v", ra)
	}
}

func TestGerminaContencio(t *testing.T) {
	casos := []struct {
		nom   string
		mod   func(*brot.SolicitudGerminacio)
		motiu perimetre.MotiuDenegacio
	}{
		{"tercer", func(s *brot.SolicitudGerminacio) { s.NodeDesti = "dispositiu:*" }, perimetre.MotiuTercerProhibit},
		{"fora perimetre", func(s *brot.SolicitudGerminacio) { s.NodeDesti = "nuvol:desconegut" }, perimetre.MotiuForaPerimetre},
		{"revocat", func(s *brot.SolicitudGerminacio) { s.NodeDesti = "dispositiu:telefon-revocat" }, perimetre.MotiuForaPerimetre},
		{"profunditat", func(s *brot.SolicitudGerminacio) { s.Profunditat = 2 }, perimetre.MotiuProfunditatMaxima},
		{"bateria", func(s *brot.SolicitudGerminacio) { s.Dispositiu = perimetre.EstatDispositiu{BateriaPct: 5} }, perimetre.MotiuBateriaBaixa},
		{"ttl massa llarg", func(s *brot.SolicitudGerminacio) { s.TTLDies = brot.MaxTTLDies + 1 }, perimetre.MotiuPeticioNoValida},
		{"ttl zero", func(s *brot.SolicitudGerminacio) { s.TTLDies = 0 }, perimetre.MotiuPeticioNoValida},
		{"secret al proposit", func(s *brot.SolicitudGerminacio) { s.Proposit = "url https://usuari:clau@host/x" }, perimetre.MotiuClauExposada},
		{"secret al subgraf", func(s *brot.SolicitudGerminacio) {
			s.Coneixement = []perimetre.NodeConegut{{DestiID: vps, ResumEstat: "Bearer " + "abc" + "defghijklmnop1"}}
		}, perimetre.MotiuClauExposada},
		{"secret als intents", func(s *brot.SolicitudGerminacio) {
			s.Intents = []perimetre.Intent{{CucID: "x", Tipus: perimetre.TipusExplora, DestiID: vps, ResumEstat: "-----BEGIN PRIVATE KEY-----", Resultat: perimetre.ResultatExit}}
		}, perimetre.MotiuClauExposada},
	}
	for _, c := range casos {
		t.Run(c.nom, func(t *testing.T) {
			e := colonia(t)
			s := solicitud("prova " + c.nom)
			c.mod(&s)
			r, err := brot.Germina(e, s)
			if err != nil {
				t.Fatal(err)
			}
			if r.Resultat != perimetre.ResultatDenegat || r.Motiu != c.motiu || r.Brot != nil {
				t.Fatalf("esperat denegat %s, obtingut %+v", c.motiu, r)
			}
			if len(e.Instancies) != 0 {
				t.Fatal("cap instancia creada")
			}
		})
	}

	// Aturada global.
	e := colonia(t)
	_ = e.ResolAprovacio(perimetre.DecisioHumana{Propietari: ownerFP, Accio: perimetre.DecisioAturaTot}, dia0)
	r, _ := brot.Germina(e, solicitud("aturat"))
	if r.Motiu != perimetre.MotiuAturadaEmergencia || r.Brot != nil {
		t.Fatalf("aturada: %+v", r)
	}
	if _, err := brot.Germina(nil, solicitud("x")); !errors.Is(err, brot.ErrColoniaNul) {
		t.Fatal("colonia nul·la")
	}
}

func TestGerminaPressupostFillRetallat(t *testing.T) {
	e := colonia(t)
	s := solicitud("pressupost")
	s.PressupostFill = perimetre.Pressupost{ProfunditatMaxima: 3, MaxInstancies: 16, MaxReplicacionsDia: 4, MaxAccionsCicle: 10, BateriaMinimaPct: 1, CaducitatAprovacio: 3}
	b := germinaAprovat(t, e, s)
	pare := e.Perimetre.Pressupost.Efectiu()
	f := b.Manifest.PressupostFill
	if f.ProfunditatMaxima > pare.ProfunditatMaxima || f.MaxInstancies > pare.MaxInstancies || f.MaxReplicacionsDia > pare.MaxReplicacionsDia ||
		f.MaxAccionsCicle > pare.MaxAccionsCicle || f.BateriaMinimaPct < pare.BateriaMinimaPct || f.CaducitatAprovacio > pare.CaducitatAprovacio {
		t.Fatalf("pressupost del fill mes permissiu que el pare: %+v vs %+v", f, pare)
	}
}

func TestActivaCaducatAturatIPropietari(t *testing.T) {
	e := colonia(t)
	b := germinaAprovat(t, e, solicitud("caducar"))
	locals := []brot.Organ{brot.OrganFitxersLocals}
	ra, _ := brot.Activa(e, b, brot.SolicitudActivacio{NodeLocal: portatil, OrgansLocals: locals, Dia: dia0 + 4, Dispositiu: corrent})
	if ra.Brot.Manifest.Estat != brot.EstatCaducat || !errors.Is(ra.MotiuBrot, brot.ErrCaducat) {
		t.Fatalf("caducat: %+v", ra)
	}

	altre, _ := perimetre.NouEstat("sha256:un-altre-propietari-0000", perimetre.PressupostDefecte())
	ra, _ = brot.Activa(altre, b, brot.SolicitudActivacio{NodeLocal: portatil, OrgansLocals: locals, Dia: dia0, Dispositiu: corrent})
	if !errors.Is(ra.MotiuBrot, brot.ErrPropietariDiferent) {
		t.Fatalf("propietari: %+v", ra)
	}

	_ = e.ResolAprovacio(perimetre.DecisioHumana{Propietari: ownerFP, Accio: perimetre.DecisioAturaTot}, dia0)
	ra, _ = brot.Activa(e, b, brot.SolicitudActivacio{NodeLocal: portatil, OrgansLocals: locals, Dia: dia0, Dispositiu: corrent})
	if ra.Brot.Manifest.Estat != brot.EstatAturat || ra.Motiu != perimetre.MotiuAturadaEmergencia {
		t.Fatalf("aturat: %+v", ra)
	}
}

func TestDescodificaEstricta(t *testing.T) {
	e := colonia(t)
	b := germinaAprovat(t, e, solicitud("blocs"))
	base, err := b.CodificaBlocs()
	if err != nil {
		t.Fatal(err)
	}
	clona := func() map[string][]byte {
		m := map[string][]byte{}
		for k, v := range base {
			m[k] = bytes.Clone(v)
		}
		return m
	}
	dolents := map[string]func(map[string][]byte){
		"bloc desconegut": func(m map[string][]byte) { m["brot/extra.json"] = []byte("{}") },
		"sense arrel":     func(m map[string][]byte) { delete(m, brot.BlocArrel) },
		"camp desconegut": func(m map[string][]byte) {
			m[brot.BlocManifest] = bytes.Replace(m[brot.BlocManifest], []byte("{"), []byte("{\"extra\":1,"), 1)
		},
		"dades sobrants": func(m map[string][]byte) { m[brot.BlocArrel] = append(m[brot.BlocArrel], []byte(" {}")...) },
		"espais":         func(m map[string][]byte) { m[brot.BlocArrel] = append([]byte(" "), m[brot.BlocArrel]...) },
		"secret": func(m map[string][]byte) {
			m[brot.BlocManifest] = bytes.Replace(m[brot.BlocManifest], []byte("blocs"), []byte("https://usuari:clau@host/blocs"), 1)
		},
		"ttl manipulat": func(m map[string][]byte) {
			m[brot.BlocManifest] = bytes.Replace(m[brot.BlocManifest], []byte("\"estat\":\"quarantena\""), []byte("\"estat\":\"actiu\""), 1)
			var mm brot.Manifest
			_ = json.Unmarshal(m[brot.BlocManifest], &mm)
			mm.CaducaDia = mm.CreatDia + 100
			m[brot.BlocManifest], _ = json.Marshal(mm)
		},
		"estat inventat": func(m map[string][]byte) {
			m[brot.BlocManifest] = bytes.Replace(m[brot.BlocManifest], []byte("\"quarantena\""), []byte("\"zombi\""), 1)
		},
	}
	for nom, f := range dolents {
		m := clona()
		f(m)
		if _, err := brot.DescodificaBlocs(m); err == nil {
			t.Errorf("%s: acceptat", nom)
		}
	}
	if _, err := brot.DescodificaBlocs(clona()); err != nil {
		t.Fatal(err)
	}
	// Codificar un brot amb secret es rebutja.
	brut := b
	brut.Manifest.Proposit = "connexio https://usuari:clau@host/x"
	if _, err := brut.CodificaBlocs(); !errors.Is(err, brot.ErrSecretDetectat) {
		t.Fatalf("codificar secret: %v", err)
	}
}

func TestDeltaRebutja(t *testing.T) {
	e := colonia(t)
	b := germinaAprovat(t, e, solicitud("deltes"))
	m := brot.MemoriaDeBrot(b)
	id := b.Manifest.ID

	if _, err := brot.CreaDelta(ownerFP, id, vps, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := brot.CreaDelta(ownerFP, id, vps, []perimetre.NodeConegut{{DestiID: vps, ResumEstat: "https://usuari:clau@host/x"}}, nil, nil); !errors.Is(err, brot.ErrSecretDetectat) {
		t.Fatalf("secret: %v", err)
	}
	tercer, _ := brot.CreaDelta("sha256:un-altre-propietari-0000", id, vps, nil, nil, nil)
	if _, err := brot.FusionaDelta(m, tercer); !errors.Is(err, brot.ErrPropietariDiferent) {
		t.Fatalf("tercer: %v", err)
	}
	altreBrot, _ := brot.CreaDelta(ownerFP, "brot-0000", vps, nil, nil, nil)
	if _, err := brot.FusionaDelta(m, altreBrot); !errors.Is(err, brot.ErrDeltaNoValid) {
		t.Fatalf("altre brot: %v", err)
	}
	if _, err := brot.CreaDelta(ownerFP, id, "https://tercer.example", nil, nil, nil); err == nil {
		t.Fatal("node origen no personal acceptat")
	}

	// Cadena alterada.
	cadena := append([]perimetre.EntradaRegistre(nil), e.Registre...)
	bo, err := brot.CreaDelta(ownerFP, id, vps, nil, nil, cadena)
	if err != nil {
		t.Fatal(err)
	}
	m1, err := brot.FusionaDelta(m, bo)
	if err != nil {
		t.Fatal(err)
	}
	alterada := append([]perimetre.EntradaRegistre(nil), cadena...)
	alterada[0].Dia++
	if _, err := brot.CreaDelta(ownerFP, id, vps, nil, nil, alterada); !errors.Is(err, brot.ErrCadenaTrencada) {
		t.Fatalf("alterada: %v", err)
	}
	manip := bo
	manip.Cadena = alterada
	if _, err := brot.FusionaDelta(m, manip); !errors.Is(err, brot.ErrCadenaTrencada) {
		t.Fatalf("delta manipulat: %v", err)
	}
	truncada := cadena[:len(cadena)-1]
	// Una cadena truncada però ben formada és un prefix: s'accepta i es conserva la llarga.
	dt, err := brot.CreaDelta(ownerFP, id, vps, nil, nil, truncada)
	if err != nil {
		t.Fatal(err)
	}
	m2, err := brot.FusionaDelta(m1, dt)
	if err != nil || len(m2.Cadena) != len(cadena) {
		t.Fatalf("prefix: %v", err)
	}
	// Cadena divergent: una altra colònia amb una altra història.
	e2 := colonia(t)
	_ = germinaAprovat(t, e2, func() brot.SolicitudGerminacio { s := solicitud("altra historia"); s.Cicle = 7; return s }())
	_ = e2.Registre
	_ = e2.Avalua(perimetre.Peticio{CucID: "altre", Tipus: perimetre.TipusExplora, DestiID: portatil, Dia: dia0 + 5, Cicle: 9, Dispositiu: corrent})
	if reflect.DeepEqual(e2.Registre, cadena) {
		t.Fatal("les histories haurien de divergir")
	}
	div, err := brot.CreaDelta(ownerFP, id, vps, nil, nil, e2.Registre)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := brot.FusionaDelta(m1, div); !errors.Is(err, brot.ErrCadenaTrencada) {
		t.Fatalf("cadena divergent: %v", err)
	}
}

func FuzzDescodificaBlocs(f *testing.F) {
	f.Add([]byte(`{"versio":1}`), []byte(`{}`), []byte(`[]`), []byte(`[]`))
	f.Add([]byte(`null`), []byte(`null`), []byte(`null`), []byte(`null`))
	f.Fuzz(func(t *testing.T, man, arr, con, inte []byte) {
		b, err := brot.DescodificaBlocs(map[string][]byte{
			brot.BlocManifest: man, brot.BlocArrel: arr, brot.BlocConeixement: con, brot.BlocIntents: inte,
		})
		if err != nil {
			return
		}
		blocs, err := b.CodificaBlocs()
		if err != nil {
			t.Fatalf("descodificat pero no codificable: %v", err)
		}
		b2, err := brot.DescodificaBlocs(blocs)
		if err != nil || !reflect.DeepEqual(b, b2) {
			t.Fatalf("roundtrip inestable: %v", err)
		}
	})
}
