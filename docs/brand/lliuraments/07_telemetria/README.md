# 9xADN · Lliurament 07 · Telemetria d'usuaris

> **Terminologia (CTO67, 21/12/2026):** el que aquí es diu «diari» (el que escriu el Xen) ara es diu **registre** (es: registro, en: log). El text no es reescriu perquè recolza decisions ja aprovades (CTO67.5). L’adjectiu «diari» (cada dia) no canvia.

19/12/2026 · Versió 0.1 · Preparat per Claude (Advisor: servei i UX) per a l'Albert · Estat: **MARCA9–MARCA13 aprovades per Albert (20/12/2026)**

Pàgina visual: https://claude.ai/artifact/P7d3gwu8UNbDL1SchnwSmD

Fet a petició de l'Albert: «és important tenir un sistema de telemetria per saber què passa amb els usuaris» i «important no anar a cegues (ja em passa amb rosmarops)». Només docs. No toca `core/` ni `explore/`.

## Primera pàgina

**Recomanació.** La mesura entra al primer llançament, no després. Comptem passos i retorns, mai continguts. Tres capes amb tres regles de permís, amb eines obertes en una màquina d'aparador pròpia a la UE (CTO32), darrere d'un port `Telemetry` de l'arquitectura hexagonal.

**Mètrica nord.** Retorns espontanis amb pregunta nova per setmana: persones que obren el Xen sense venir d'una notificació i li fan una pregunta o un punt de partida nou (lliurament 01 v0.2 §3, brief de marca §8). Al costat: activació (naixements que veuen el primer cicle sencer i responen la primera troballa), descoberta útil (almenys un «Guarda» o «Segueix» la primera setmana), retenció D1, D7, D30 per cohort, i silenci (cicles sense troballa i amb font fallida).

**Risc principal.** Biaix: la capa 2 només compta qui diu sí. Mitigació: el naixement es mesura a la capa 1 sense permís, i la proporció de sí es publica al costat de cada xifra.

## Tres capes

| Capa | Què | Permís |
|---|---|---|
| 1 · Lloc públic i naixement | Visites a P1–P5 per idioma i origen (cerca, IA, invitació, directe); clic a «Fes néixer un Xen» i des de quina pàgina; passos O1–O6 com a pàgines vistes; errors amb codi fix; robots de cerca i d'IA per troballa (registre del servidor) | Cap. Agregat, sense galetes, sense identificador, res desat al dispositiu. Encaixa amb l'exempció de la CNIL per a mesura d'audiència |
| 2 · Vida del Xen | Resultat del primer cicle i primera resposta; dies actius per cohort; retorn per notificació o espontani, amb o sense pregunta nova; publicar, despublicar, invitacions | Interruptor propi a O5 «Fins on pot anar», apagat fins al sí. Pantalla «Què enviem» amb la cua literal. Es pot apagar sempre |
| 3 · Operació del motor | Cicles per resultat, peticions contra CTO9, durada, errors del servei | Agregat del nostre servei, sense camins ni QID |

L'AEPD és més estricta que la CNIL amb l'analítica. Per això la capa 1 no desa res al dispositiu i la capa 2 demana permís. Abans de publicar, revisió jurídica curta de la política de privacitat.

## Què no surt mai del dispositiu

> **Pilot (22/12/2026):** per la CTO30.2, el registre dels provadors viurà al servidor de 9xADN. Aquesta llista continua sent el límit de la telemetria. L'ajust és la MARCA37, aprovada, al [lliurament 12](../12_privacitat_pilot/README.md).

Contingut del diari, àncores, punts de partida en text, camins, QID, títols i textos de troballes; respostes de la IA opcional i claus; els nou trets de l'ADN i el perfil d'experiència; cap identificador persistent del Xen, la persona o el dispositiu; IP (només país); hores exactes (el servidor arrodoneix al dia); res de la còpia `.9x`. Cap eina de tercers dins la pàgina (ni GA4, ni píxels, ni SDK de xarxes). Search Console i Bing miren el lloc des de fora.

## Catàleg d'esdeveniments v1

Noms fixos, propietats d'una llista de valors, cap text lliure. Comunes: idioma (ca, es, en), versió, tipus de pantalla (mòbil, escriptori).

| Pantalla | Esdeveniment | Propietats | Capa |
|---|---|---|---|
| P1–P5 | `pagina_vista` | tipus de pàgina, origen (cerca, ia, invitacio, directe, altre) | 1 |
| P2, P5 | `cta_neix` | des_de (inici, troballa, com_funciona, invitacio) | 1 |
| O1–O6 | `pas_naixement` | pas | 1 |
| O3 | `punt_partida` | via (suggeriment, text) | 1 |
| Qualsevol | `error` | codi (llista fixa), pantalla | 1 |
| O5 | `permis_telemetria` | resposta (si, no), només recompte | 1 |
| O6 | `primer_cicle` | final (complet, aturat) | 2 |
| O7 | `primer_resultat` | resultat (troballa, res, font_fallida) | 2 |
| O7, R1 | `resposta` | tipus (guarda, segueix, per_aqui_no, ja_ho_sabia), primera | 2 |
| O8 | `notificacions` | resposta (si, no) | 2 |
| O8 | `copia_feta` | primera | 2 |
| R1 | `actiu` | cohort (setmana ISO), dia_de_vida (tram), origen (notificacio, espontani, invitacio), pregunta_nova | 2 |
| R6 | `publica` / `despublica` | — | 2 |
| P5 | `invitacio_enviada` | — | 2 |
| Servidor | `cicle` | resultat, peticions (tram), durada (tram) | 3 |

## Retenció sense identificador

Cada Xen amb permís envia `actiu` com a màxim un cop al dia amb la setmana de naixement i el dia de vida en trams (0, 1, 2–3, 4–7, 8–14, 15–30, 31+). La marca «avui ja enviat» viu al diari local. D7 de la cohort W = `actiu` amb dia 4–7 de W / `naixement_fet` de W. Percentatges només amb n ≥ 20; per sota, recomptes. Amb un pilot de 8 persones, la telemetria no substitueix entrevistes ni el diari voluntari de recerca.

## Eines

| Per a què | Eina | Per què | Descartat |
|---|---|---|---|
| Capes 1 i 2 | Umami autoallotjat (MIT, Postgres), en una màquina d'aparador pròpia (CTO32) | Sense galetes, script ~2 KB no obligatori, embuts, lleuger | Plausible CE (ClickHouse), Matomo (pes), GA4 (EUA, galetes) |
| Cerca i IA des de fora | Search Console i Bing Webmaster Tools | Consultes i indexació per troballa; ja es fan servir a RosmarOps | — |
| Robots d'IA (GEO) | GoAccess sobre el registre de Caddy | GPTBot, ClaudeBot, PerplexityBot, Google-Extended per pàgina, zero JS | — |
| Errors amb traça (≥ ~50 persones) | Bugsink autoallotjat, amb permís | Un contenidor, SDK de Sentry, neteja forta | Sentry autoallotjat, GlitchTip |
| Transparència | `/ca/estat` | Xifres agregades públiques | — |

**Correcció (20/12/2026):** «no cal cap VPS nou» queda substituït per la CTO32 (doc 21 §1.8 i §4.1): Umami va a una màquina d'aparador pròpia, mai al VPS del Xen ni al de comptes. Mentre el lloc sigui a GitHub Pages, GoAccess no té registres per llegir; arriba quan el lloc passi a l'aparador.

## Arquitectura

Port de sortida `Telemetry` a `app/`: `Emit(Signal)`, amb `Signal` tancat i generat del catàleg. Adaptadors: `none` (per defecte i quan la persona diu no), `memory`, `queue` (cua local per a «Què enviem»), `umami`. Versió TypeScript a la PWA. Contracte `telemetry/catalog.v1.json` compartit Go/TS amb vectors a `testdata/`. Revisa la frase del [doc 06 §7](../../../tech/06_arquitectura_hexagonal.md) «no hi ha port … de telemetria». Enviar o no enviar no altera cap byte del diari ni cap decisió.

## Fases

1. **Ara (sprint de 7 dies):** sense usuaris. El CTO tanca catàleg i port en docs. Caddy desa registres.
2. **Abans de publicar el lloc:** Umami, Search Console, Bing, GoAccess, `/estat`.
3. **Abans de la primera persona a l'app:** port, O1–O6, interruptor a O5, «Què enviem», errors, cohorts.
4. **A partir de ~50 persones:** Bugsink amb permís; valorar un col·lector propi que només desi agregats.

## Decisions (aprovades el 20/12/2026)

| ID | Proposta | Alternativa |
|---|---|---|
| MARCA9 | La mesura entra al primer llançament: res arriba a cap persona sense la telemetria de la seva capa. Mètrica nord: retorns espontanis amb pregunta nova per setmana | Afegir-la després (el que va passar amb RosmarOps) |
| MARCA10 | Tres capes: 1 agregada sense permís, 2 amb interruptor propi a O5 apagat fins al sí i «Què enviem», 3 agregada del servei | Capa 2 activada per defecte amb opció d'apagar: risc AEPD, contradiu la memòria pròpia |
| MARCA11 | Llista tancada del que no surt mai (secció anterior) | Permetre el tema de la troballa en agregat |
| MARCA12 | Retenció per cohort sense identificador; percentatges amb n ≥ 20 | Identificador anònim per Xen: és dada personal i empremta |
| MARCA13 | Xifres agregades públiques a `/estat`, amb la proporció de sí al costat | Tauler privat |

Per aprovar-les tal com estan:

```
MARCA9, MARCA10, MARCA11, MARCA12 i MARCA13 aprovades tal com estan al lliurament 07 (telemetria).
Registra-les com a decisions meves.
```

## Encàrrec per al CTO (v2, 20/12/2026, amb la CTO32)

```
Llegeix docs/brand/lliuraments/07_telemetria/README.md. Les decisions MARCA9–MARCA13
(telemetria) són APROVADES per Albert el 20/12/2026 (literal «ok telemetria»),
al registre des de la PR 60. Respecta la CTO32 (doc 21 §1.8 i §4.1): Umami no viu
mai al VPS del Xen ni al servidor de comptes.

Proposa'm, només en docs (docs/tech/), amb decisions CTOn numerades a partir de la
següent lliure:

1. Port de sortida "Telemetry" a app/ (Emit(Signal)), mai importat per explore/ ni core/.
   Adaptadors: none (per defecte), memory, queue (cua local per a "Què enviem"),
   umami (HTTP). Versió TypeScript per a la PWA. Revisa la frase del doc 06 §7
   "no hi ha port ... de telemetria".
2. Catàleg tancat telemetry/catalog.v1.json compartit Go/TS, amb vectors a testdata/.
   Cada propietat és enum o enter en trams; cap string lliure.
   Tests: (a) un senyal amb un camp fora del catàleg falla al client i al servidor;
   (b) arch_test.go: explore/ i core/ no importen el port; (c) enviar o no enviar no
   canvia cap byte del diari ni cap decisió (prova bessona amb none vs memory).
3. On viu: màquina d'aparador pròpia (doc 21 §4.1, opció A), la més petita d'OVHcloud
   a la UE, amb Umami (Docker + Postgres) i, quan el lloc deixi GitHub Pages, les
   pàgines públiques. Panell d'Umami només per túnel SSH; a internet només la ruta
   d'enviament. Mentre el lloc sigui a GitHub Pages, Umami en un subdomini propi
   (per exemple u.9xadn.com), mai a cap tercer. Digues-me el preu exacte i quan l'he
   de contractar.
4. Capa 1 sense permís: sense galetes, IP descartada (només país), dades brutes
   13 mesos, catàleg validat al servidor i límits per IP (amenaça A10). Passos O1–O6
   com a pàgines virtuals; res desat al dispositiu abans del sí de la persona.
   El script d'Umami no és obligatori (la pàgina funciona sense JS), asíncron, i no ha
   de trencar 60 KB per pàgina ni LCP 2,0 s (lliurament 05).
5. Capa 2 amb permís: interruptor propi a O5, apagat fins al sí, i pantalla
   "Què enviem". Esdeveniment "actiu" un cop al dia com a màxim amb setmana de
   naixement i dia de vida en trams (0, 1, 2-3, 4-7, 8-14, 15-30, 31+). Sense
   identificador del Xen, la persona ni el dispositiu. La marca d'enviat d'avui viu
   al diari local. Percentatges només amb n >= 20.
6. Capa 3: comptadors agregats dels cicles (resultat, peticions contra CTO9, durada,
   errors) a partir del diari, sense camins ni QID. El VPS del Xen continua sense
   servir res a internet: proposa com arriben els comptadors a l'aparador sense
   obrir-lo (CTO32, fluxos F4 i F8).
7. Robots de cerca i d'IA per pàgina de troballa: GoAccess sobre els registres del
   servidor quan el lloc sigui a l'aparador (GitHub Pages no en dona). Search Console
   i Bing Webmaster des d'ara, amb el lloc ja en línia.
8. Xifres agregades públiques a /estat (MARCA13), amb la proporció de sí al costat.
   La telemetria mai decideix res automàticament: només informa.
9. Pla per fases (abans del lloc nou, abans de la primera persona a l'app, a partir
   de ~50 persones amb Bugsink i permís) i què necessites d'Albert (màquina, domini,
   comptes de Search Console i Bing).

Prohibit enviar: contingut del diari, àncores, text de punts de partida, camins, QID,
títols, trets de l'ADN, perfil d'experiència, identificadors persistents, IP, hores
exactes, res de la còpia .9x. Cap eina de tercers dins la pàgina.
No toquis core/ ni explore/. Només docs. No és per a l'sprint de 7 dies.
```

## Què em faria canviar

Si a O5 menys d'una de cada tres persones diu sí, la capa 2 no permet decidir res: caldria repensar com es demana el permís, no activar-la per defecte. Si el lloc públic no rep visites de cerca o IA en dos mesos, la porta principal torna a ser la invitació i el pes de la mesura passa a P5.

Fonts: [CNIL, mesura d'audiència exempta](https://www.cnil.fr/fr/cookies-solutions-pour-les-outils-de-mesure-daudience) · [Plausible vs Umami vs Matomo 2026](https://ossalt.com/guides/plausible-vs-umami-vs-matomo-2026) · [Bugsink vs GlitchTip](https://www.bugsink.com/blog/bugsink-vs-glitchtip/)
