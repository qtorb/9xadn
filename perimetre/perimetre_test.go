package perimetre_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/perimetre"
)

const ownerFP = "sha256:9xadn-owner-albert-0123456789abcdef"

func novaColoniaTest(t *testing.T) *perimetre.EstatColonia {
	t.Helper()
	e, err := perimetre.NouEstat(ownerFP, perimetre.PressupostDefecte())
	if err != nil {
		t.Fatalf("NouEstat: %v", err)
	}
	destins := []perimetre.Desti{
		{ID: "dispositiu:macbook-albert", Classe: perimetre.ClasseDispositiu, Etiqueta: "Portàtil", Propietari: ownerFP, Autoritzat: true, AfegitDia: 20810},
		{ID: "nuvol:vps-estrasburg", Classe: perimetre.ClasseNuvolPersonal, Etiqueta: "VPS personal", Propietari: ownerFP, Autoritzat: true, AfegitDia: 20810},
		{ID: "repo:qtorb/9xadn", Classe: perimetre.ClasseRepositoriPersonal, Etiqueta: "Repo 9xADN", Propietari: ownerFP, Autoritzat: true, NomesLectura: true, AfegitDia: 20810},
		{ID: "dispositiu:telefon-revocat", Classe: perimetre.ClasseDispositiu, Etiqueta: "Mòbil revocat", Propietari: ownerFP, Autoritzat: false, AfegitDia: 20810},
	}
	for _, d := range destins {
		if err := e.AfegeixDesti(d); err != nil {
			t.Fatalf("AfegeixDesti(%s): %v", d.ID, err)
		}
	}
	return e
}

func TestPerimetreDuraDenegacioTercers(t *testing.T) {
	e := novaColoniaTest(t)

	// Destí fora del perímetre (no autoritzat) -> denegat.
	d := e.Avalua(perimetre.Peticio{
		CucID: "cuc-1", Tipus: perimetre.TipusExplora, DestiID: "dispositiu:equip-tercer",
		Dia: 20810, Cicle: 1, Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1},
	})
	if d.Resultat != perimetre.ResultatDenegat || d.Motiu != perimetre.MotiuForaPerimetre {
		t.Fatalf("esperat fora_perimetre, obtingut %+v", d)
	}

	// Destí amb esquema extern, comodí o credencials -> tercer_prohibit.
	for _, bad := range []string{"https://tercer.example.com", "dispositiu:*", "repo:qtorb/../altre", "nuvol:user@host", "extern:algo"} {
		res := e.Avalua(perimetre.Peticio{
			CucID: "cuc-1", Tipus: perimetre.TipusReplica, DestiID: bad,
			Dia: 20810, Cicle: 1, Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1},
		})
		if res.Resultat != perimetre.ResultatDenegat || res.Motiu != perimetre.MotiuTercerProhibit {
			t.Fatalf("desti %q: esperat tercer_prohibit, obtingut %+v", bad, res)
		}
	}

	// Destí revocat (Autoritzat=false) -> fora_perimetre.
	rev := e.Avalua(perimetre.Peticio{
		CucID: "cuc-1", Tipus: perimetre.TipusExplora, DestiID: "dispositiu:telefon-revocat",
		Dia: 20810, Cicle: 1, Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1},
	})
	if rev.Resultat != perimetre.ResultatDenegat || rev.Motiu != perimetre.MotiuForaPerimetre {
		t.Fatalf("desti revocat: esperat fora_perimetre, obtingut %+v", rev)
	}

	// Destí d'un altre propietari no entra ni a la llista blanca.
	err := e.AfegeixDesti(perimetre.Desti{
		ID: "dispositiu:un-altre", Classe: perimetre.ClasseDispositiu,
		Propietari: "sha256:altre-propietari-999999", Autoritzat: true,
	})
	if !errors.Is(err, perimetre.ErrPropietariNoAutoritz) {
		t.Fatalf("esperat ErrPropietariNoAutoritz, obtingut %v", err)
	}

	// Destí només lectura permet explorar però refusa replicar.
	okRead := e.Avalua(perimetre.Peticio{
		CucID: "cuc-1", Tipus: perimetre.TipusExplora, DestiID: "repo:qtorb/9xadn",
		Dia: 20810, Cicle: 1, ResumEstat: "sha:aaa", Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1},
	})
	if okRead.Resultat != perimetre.ResultatPermes {
		t.Fatalf("explora nomes_lectura: esperat permes, obtingut %+v", okRead)
	}
	noWrite := e.Avalua(perimetre.Peticio{
		CucID: "cuc-1", Tipus: perimetre.TipusReplica, DestiID: "repo:qtorb/9xadn",
		Dia: 20810, Cicle: 1, ResumEstat: "sha:aaa", Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1},
	})
	if noWrite.Resultat != perimetre.ResultatDenegat || noWrite.Motiu != perimetre.MotiuNomesLectura {
		t.Fatalf("replica nomes_lectura: esperat nomes_lectura, obtingut %+v", noWrite)
	}

	if err := perimetre.VerificaCadena(e.Registre); err != nil {
		t.Fatalf("VerificaCadena: %v", err)
	}
}

func TestAillamentSecretsARTEX(t *testing.T) {
	e := novaColoniaTest(t)

	casos := []map[string]string{
		{"github_token": "valor-qualsevol"},
		{"nota": "ghp_1234567890abcdef1234567890abcdef"},
		{"nota": "sk-proj-secretvalue"},
		{"nota": "xai-" + "secretkeyvalue" + "12"},
		{"nota": "-----BEGIN OPENSSH PRIVATE KEY-----"},
		{"nota": "Authorization: Bearer " + "eyJ" + "hbGciOiJIUzI1NiJ9"},
		{"url": "https://user:pass@private.example.com/repo"},
		{"contrasenya_backup": "abc"},
	}
	for i, meta := range casos {
		dec := e.Avalua(perimetre.Peticio{
			CucID: "cuc-1", Tipus: perimetre.TipusExplora, DestiID: "dispositiu:macbook-albert",
			Dia: 20810, Cicle: i + 1, Metadades: meta, Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1},
		})
		if dec.Resultat != perimetre.ResultatDenegat || dec.Motiu != perimetre.MotiuClauExposada {
			t.Fatalf("cas %d (%v): esperat clau_exposada, obtingut %+v", i, meta, dec)
		}
	}
	// Verifica que cap entrada del registre no ha filtrat cap valor sensible.
	for _, ent := range e.Registre {
		if strings.Contains(ent.DestiID, "ghp_") || strings.Contains(ent.CucID, "sk-") {
			t.Fatalf("el registre ha filtrat un secret: %+v", ent)
		}
	}
}

func TestDobleGrafConeixementIIntents(t *testing.T) {
	e := novaColoniaTest(t)

	if err := e.RegistraConeixement(perimetre.NodeConegut{
		DestiID: "nuvol:vps-estrasburg", ResumEstat: "rev-1",
		Capacitats: []string{"go", "systemd", "go"}, VistDia: 20810, Actiu: true,
	}); err != nil {
		t.Fatalf("RegistraConeixement: %v", err)
	}
	if got := e.Coneixement["nuvol:vps-estrasburg"].Capacitats; len(got) != 2 || got[0] != "go" || got[1] != "systemd" {
		t.Fatalf("capacitats no normalitzades: %v", got)
	}

	// Primer intent sobre rev-1: permès.
	p := perimetre.Peticio{
		CucID: "cuc-1", Tipus: perimetre.TipusExplora, DestiID: "nuvol:vps-estrasburg",
		Dia: 20810, Cicle: 1, ResumEstat: "rev-1", Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1},
	}
	if d := e.Avalua(p); d.Resultat != perimetre.ResultatPermes {
		t.Fatalf("primer intent: %+v", d)
	}
	// Segon intent idèntic sobre rev-1: denegat per ja_intentat.
	if d := e.Avalua(p); d.Resultat != perimetre.ResultatDenegat || d.Motiu != perimetre.MotiuJaIntentat {
		t.Fatalf("repeticio sobre rev-1: esperat ja_intentat, obtingut %+v", d)
	}
	// Si l'estat del node canvia a rev-2, torna a ser permès.
	p.ResumEstat = "rev-2"
	if d := e.Avalua(p); d.Resultat != perimetre.ResultatPermes {
		t.Fatalf("canvi d'estat rev-2: esperat permes, obtingut %+v", d)
	}

	// Fallada amb refredament de 2 dies: bloqueja el dia 20811 i allibera el 20812.
	e.RegistraFallada("cuc-1", perimetre.TipusExplora, "dispositiu:macbook-albert", "rev-fail", 20810, 1, 2)
	pFail := perimetre.Peticio{
		CucID: "cuc-1", Tipus: perimetre.TipusExplora, DestiID: "dispositiu:macbook-albert",
		Dia: 20811, Cicle: 1, ResumEstat: "rev-fail", Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1},
	}
	if d := e.Avalua(pFail); d.Resultat != perimetre.ResultatDenegat || d.Motiu != perimetre.MotiuJaIntentat {
		t.Fatalf("dins refredament: esperat ja_intentat, obtingut %+v", d)
	}
	pFail.Dia = 20812
	if d := e.Avalua(pFail); d.Resultat != perimetre.ResultatPermes {
		t.Fatalf("passat refredament: esperat permes, obtingut %+v", d)
	}
}

func TestLatteAprovacioRemotaIAturadaEmergencia(t *testing.T) {
	e := novaColoniaTest(t)

	// Replicar cap al VPS personal sense aprovació -> pendent_aprovacio.
	req := perimetre.Peticio{
		CucID: "cuc-arrel", Tipus: perimetre.TipusReplica, DestiID: "nuvol:vps-estrasburg",
		Profunditat: 0, Dia: 20810, Cicle: 1, ResumEstat: "v1",
		Dispositiu: perimetre.EstatDispositiu{BateriaPct: 80, EnCarrega: false},
	}
	d1 := e.Avalua(req)
	if d1.Resultat != perimetre.ResultatPendent || d1.Solicitud == nil {
		t.Fatalf("esperat pendent amb solicitud, obtingut %+v", d1)
	}

	// Un tercer no pot aprovar la sol·licitud.
	err := e.ResolAprovacio(perimetre.DecisioHumana{
		SolicitudID: d1.Solicitud.ID, Propietari: "sha256:intrus-00000000", Accio: perimetre.DecisioAprova,
	}, 20810)
	if !errors.Is(err, perimetre.ErrPropietariNoAutoritz) {
		t.Fatalf("esperat ErrPropietariNoAutoritz, obtingut %v", err)
	}

	// El propietari aprova des del mòbil.
	if err := e.ResolAprovacio(perimetre.DecisioHumana{
		SolicitudID: d1.Solicitud.ID, Propietari: ownerFP, Accio: perimetre.DecisioAprova,
	}, 20810); err != nil {
		t.Fatalf("ResolAprovacio: %v", err)
	}

	// Ara la replicació passa i crea el fill amb profunditat 1.
	req.AprovacioID = d1.Solicitud.ID
	d2 := e.Avalua(req)
	if d2.Resultat != perimetre.ResultatPermes {
		t.Fatalf("replica aprovada: esperat permes, obtingut %+v", d2)
	}
	if len(e.Instancies) != 1 {
		t.Fatalf("esperada 1 instancia filla, obtingudes %d", len(e.Instancies))
	}

	// Reutilitzar la mateixa aprovació (replay) sobre un estat nou -> denegat.
	req.ResumEstat = "v2"
	dReplay := e.Avalua(req)
	if dReplay.Resultat != perimetre.ResultatDenegat || dReplay.Motiu != perimetre.MotiuAprovacioNoValida {
		t.Fatalf("replay d'aprovacio: esperat aprovacio_no_valida, obtingut %+v", dReplay)
	}

	// Botó d'aturada d'emergència (Latte kill-switch): atura fins i tot explorar.
	if err := e.ResolAprovacio(perimetre.DecisioHumana{
		Propietari: ownerFP, Accio: perimetre.DecisioAturaTot,
	}, 20810); err != nil {
		t.Fatalf("AturaTot: %v", err)
	}
	dStop := e.Avalua(perimetre.Peticio{
		CucID: "cuc-arrel", Tipus: perimetre.TipusExplora, DestiID: "dispositiu:macbook-albert",
		Dia: 20810, Cicle: 2, ResumEstat: "v3", Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1},
	})
	if dStop.Resultat != perimetre.ResultatDenegat || dStop.Motiu != perimetre.MotiuAturadaEmergencia {
		t.Fatalf("despres d'AturaTot: esperat aturada_emergencia, obtingut %+v", dStop)
	}

	// Només el propietari pot reprendre.
	if err := e.Repren("sha256:intrus-00000000", 20810); !errors.Is(err, perimetre.ErrPropietariNoAutoritz) {
		t.Fatalf("Repren intrus: esperat ErrPropietariNoAutoritz, obtingut %v", err)
	}
	if err := e.Repren(ownerFP, 20810); err != nil {
		t.Fatalf("Repren propietari: %v", err)
	}
	dAfter := e.Avalua(perimetre.Peticio{
		CucID: "cuc-arrel", Tipus: perimetre.TipusExplora, DestiID: "dispositiu:macbook-albert",
		Dia: 20810, Cicle: 2, ResumEstat: "v3", Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1},
	})
	if dAfter.Resultat != perimetre.ResultatPermes {
		t.Fatalf("despres de Repren: esperat permes, obtingut %+v", dAfter)
	}
}

func TestFrensFisicsISostresAbsoluts(t *testing.T) {
	// Encara que es configuri un pressupost gegant, Efectiu el retalla als sostres absoluts.
	huge := perimetre.Pressupost{
		ProfunditatMaxima: 99, MaxInstancies: 500, MaxReplicacionsDia: 100,
		MaxAccionsCicle: 100, BateriaMinimaPct: 1, CaducitatAprovacio: 365,
	}.Efectiu()
	if huge.ProfunditatMaxima != perimetre.MaxProfunditatAbsoluta ||
		huge.MaxInstancies != perimetre.MaxInstanciesAbsolutes ||
		huge.MaxReplicacionsDia != perimetre.MaxReplicacionsDiaAbsolut ||
		huge.MaxAccionsCicle != perimetre.MaxAccionsCicleAbsolut ||
		huge.BateriaMinimaPct != perimetre.BateriaMinimaAbsoluta ||
		huge.CaducitatAprovacio != perimetre.MaxCaducitatAprovacioDies {
		t.Fatalf("sostres absoluts no aplicats: %+v", huge)
	}

	e := novaColoniaTest(t)

	// Bateria baixa sense carregar -> bateria_baixa.
	dLow := e.Avalua(perimetre.Peticio{
		CucID: "cuc-1", Tipus: perimetre.TipusExplora, DestiID: "dispositiu:macbook-albert",
		Dia: 20810, Cicle: 1, ResumEstat: "b1",
		Dispositiu: perimetre.EstatDispositiu{BateriaPct: 12, EnCarrega: false},
	})
	if dLow.Resultat != perimetre.ResultatDenegat || dLow.Motiu != perimetre.MotiuBateriaBaixa {
		t.Fatalf("bateria baixa: esperat bateria_baixa, obtingut %+v", dLow)
	}

	// Mateixa bateria però endollat -> permès.
	dPlug := e.Avalua(perimetre.Peticio{
		CucID: "cuc-1", Tipus: perimetre.TipusExplora, DestiID: "dispositiu:macbook-albert",
		Dia: 20810, Cicle: 1, ResumEstat: "b1",
		Dispositiu: perimetre.EstatDispositiu{BateriaPct: 12, EnCarrega: true},
	})
	if dPlug.Resultat != perimetre.ResultatPermes {
		t.Fatalf("endollat: esperat permes, obtingut %+v", dPlug)
	}

	// Profunditat igual al màxim -> profunditat_maxima.
	dDepth := e.Avalua(perimetre.Peticio{
		CucID: "cuc-net", Tipus: perimetre.TipusReplica, DestiID: "nuvol:vps-estrasburg",
		Profunditat: 2, Dia: 20810, Cicle: 1, ResumEstat: "d1",
		Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1},
	})
	if dDepth.Resultat != perimetre.ResultatDenegat || dDepth.Motiu != perimetre.MotiuProfunditatMaxima {
		t.Fatalf("profunditat maxima: esperat profunditat_maxima, obtingut %+v", dDepth)
	}
}

func TestCaducitatAprovacioICadenaAlterada(t *testing.T) {
	e := novaColoniaTest(t)

	req := perimetre.Peticio{
		CucID: "cuc-1", Tipus: perimetre.TipusActiva, DestiID: "nuvol:vps-estrasburg",
		Dia: 20810, Cicle: 1, ResumEstat: "a1", Dispositiu: perimetre.EstatDispositiu{BateriaPct: -1},
	}
	d1 := e.Avalua(req)
	if err := e.ResolAprovacio(perimetre.DecisioHumana{
		SolicitudID: d1.Solicitud.ID, Propietari: ownerFP, Accio: perimetre.DecisioAprova,
	}, 20810); err != nil {
		t.Fatalf("ResolAprovacio: %v", err)
	}

	// Intentar usar l'aprovació després de la data de caducitat (20810+2=20812) -> caducada.
	req.Dia = 20813
	req.AprovacioID = d1.Solicitud.ID
	dExp := e.Avalua(req)
	if dExp.Resultat != perimetre.ResultatDenegat || dExp.Motiu != perimetre.MotiuAprovacioCaducada {
		t.Fatalf("aprovacio caducada: esperat aprovacio_caducada, obtingut %+v", dExp)
	}

	if err := perimetre.VerificaCadena(e.Registre); err != nil {
		t.Fatalf("cadena valida ha fallat: %v", err)
	}
	// Alterar una entrada del registre trenca la cadena.
	tampered := append([]perimetre.EntradaRegistre(nil), e.Registre...)
	tampered[0].Motiu = perimetre.MotiuCap
	tampered[0].Resultat = perimetre.ResultatPermes
	if !errors.Is(perimetre.VerificaCadena(tampered), perimetre.ErrCadenaTrencada) {
		t.Fatalf("esperat ErrCadenaTrencada en registre alterat")
	}
}

func FuzzNormalitzaDesti(f *testing.F) {
	for _, s := range []string{"dispositiu:macbook", "nuvol:vps-1", "repo:qtorb/9xadn", "https://evil.com", "dispositiu:*", "repo:a/../b", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, in string) {
		out, err := perimetre.NormalitzaDesti(in)
		if err == nil {
			if strings.ContainsAny(out, "*?@ \t\r\n") || strings.Contains(out, "..") || strings.Contains(out, "://") {
				t.Fatalf("desti normalitzat insegur: %q", out)
			}
			// Idempotència.
			out2, err2 := perimetre.NormalitzaDesti(out)
			if err2 != nil || out2 != out {
				t.Fatalf("no idempotent: %q -> %q (%v)", out, out2, err2)
			}
		}
	})
}

func FuzzConteSecret(f *testing.F) {
	for _, s := range []string{"", "hola", "ghp_1234", "sk-abc", "https://u:p@h/x", "-----BEGIN PRIVATE KEY-----"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, in string) {
		_ = perimetre.ConteSecret(in)
	})
}
