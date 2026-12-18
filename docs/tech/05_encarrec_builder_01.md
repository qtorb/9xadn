# 05 · Encàrrec 01 per al Builder · Nucli `explore` sobre fixture sintètic

18/12/2026 · CTO (Claude) · Estat: **aprovat per Albert el 19/12/2026** («Aprovo … l'encàrrec 01 del Builder, amb arquitectura hexagonal»), juntament amb CTO1, CTO5 i CTO10. Vegeu el [registre](../brand/03_Registre_decisions.md). No depèn de cap altra decisió oberta: no hi ha xarxa, ni UI, ni format de còpia.

Disseny de referència: [02 · Motor d'exploració oberta](02_motor_exploracio.md), seccions 2 a 5, i [06 · Arquitectura hexagonal](06_arquitectura_hexagonal.md) per a l'estructura de paquets i els ports.

## Objectiu

Un paquet Go pur `explore/` que, donat un graf fixture, una àncora, un ADN i una llavor (`Seed`), fa un cicle de fins a 12 passos i retorna un diari de trajectòria **determinista, explicable i validat**. És el primer increment (B1) de l'[sprint](04_sprint_autonomia_7_dies.md).

## Abast

**Dins:**

1. `explore/types.go` · Tipus del contracte `Trajectory` v1 (amb el camp `Seed uint64` i `Observation.In`), `Event`, `Score`, `Anchor`, `Engine`, `Observation`, `Edge`, tal com són al [02 §4](02_motor_exploracio.md#4-model-de-dades-de-la-trajectòria). Pots ajustar noms de camps si ho justifiques a la PR.
2. `explore/rules.go` · Taula de regles v1 com a dades: llista blanca de propietats amb tipus i pes, llista de hubs, constants (`CapGrau`, `DistMin`, `EntrantsMax`, llengües) i la **correspondència ADN → pesos i llindars exactament com és al [02 §3.6](02_motor_exploracio.md#36-correspondència-adn--pesos-i-llindars)**, amb els tres ADN de referència. No la canviïs: si una prova falla per culpa seva, deixa-ho escrit a la PR i la revisaré. `RulesHash()` = SHA-256 de la serialització canònica. També `DefaultSeed(xenID string) uint64` = 8 primers bytes de SHA-256(XenID), big-endian, només per al runner.
3. `explore/ports.go` · Interfície del port `Graph` (`Observe(qids []string) ([]Observation, int, error)`), segons el [06 §4](06_arquitectura_hexagonal.md#4-ports-de-sortida). Els altres ports (`Pages`, `Writer`, `Journal`, `Archive`, `Clock`) **no** entren en aquest encàrrec.
4. `explore/engine.go` · Funcions pures `Need(state) []string` i `Step(state, obs) Decision`, sense cridar cap port. A dins: candidats, porta de qualitat, puntuació entera, ordenació estable i desempat PCG (`math/rand/v2`, `NewPCG(t.Seed, uint64(seq))`, tal com és al [02 §3.3](02_motor_exploracio.md#33-puntuació)). `Cycle` **no** deriva la llavor del `XenID`: llegeix `t.Seed`. Fa servir tant les arestes sortints (`Edges`) com les entrants (`In`) de cada observació. Accions `pas`, `troballa`, `torna`, `sense_troballa` i `font_fallida`.
5. `app/cycle.go` · Cas d'ús `ExecutarCicle(t Trajectory, g explore.Graph, day, cycle, budget int) (Trajectory, error)`: bucle `Need → g.Observe → Step` que afegeix esdeveniments al diari, aplica el pressupost i converteix un error del port en `font_fallida`. El dia arriba per paràmetre (sense port `Clock` encara).
6. `explore/replay.go` · `Parse(raw []byte) (Trajectory, State, error)` amb `DisallowUnknownFields`, límits (≤ 4 MB, ≤ 20.000 esdeveniments, QID i PID amb regex), comprovació que `Seq` és consecutiu i que `RulesHash` coincideix.
7. `explore/testdata/graph/synthetic-v1.json` · Graf sintètic **fet a mà i etiquetat com a sintètic**, ~300 nodes amb QID ficticis (`Q900000…`), arestes sortints i entrants explícites amb la seva propietat, tres regions temàtiques, hubs, una desambiguació, una llista, un cicle, un node sense article i una zona sense cap node que compleixi la condició de troballa.
8. `adapter/fixture/` · Adaptador del port `Graph` que llegeix el JSON anterior. Pot fallar a demanda per a les proves.
9. `arch_test.go` a l'arrel · Test de la regla de dependències del [06 §2](06_arquitectura_hexagonal.md#2-regla-de-dependències), amb `go/parser`.
10. Fila nova a VERIFICATION.md i entrada al CI (`go test -race ./...` ja cobreix `explore`, `app`, `adapter` i `arch_test.go`; afegir el fuzz de 5 s).

**Fora:** xarxa, `adapter/wikidata`, `adapter/wikipedia`, els ports que no siguin `Graph`, `cmd/xen-run`, Lab, WASM, PWA, `.9x`, feedback (el tipus `feedback` existeix al contracte, però `Cycle` encara no el fa servir per puntuar), IA, i qualsevol canvi a `core/`, `lab/`, `discovery/`, `app.tsx` o `storage.ts`.

## Criteris d'acceptació

| # | Criteri |
|---|---|
| A1 | `go vet ./...`, `go test -race ./...` i `govulncheck ./...` passen amb Go 1.26.12 o posterior. Cap dependència nova fora de la biblioteca estàndard |
| A2 | **Determinisme:** dues execucions amb el mateix fixture, àncora, ADN, `Seed` i regles produeixen el mateix JSON byte a byte. Amb dues `Seed` diferents i un fixture amb empats, els diaris difereixen (la llavor es fa servir de debò) |
| A3 | **Represa:** executar 3 cicles seguits = executar 1 cicle, serialitzar, `Parse`, i executar-ne 2 més (byte a byte) |
| A4 | **Porta:** en 1.000 cicles amb `Seed` 1–1.000 i el mateix `XenID` sobre el fixture, cap `pas` cap a un hub, llista, desambiguació, node del camí actual o node sense etiqueta |
| A5 | **Explicació:** tot `pas` té `From`, `To`, `Via` de la llista blanca, `Score` complet amb suma correcta i `Cands ≥ 1`. Tota `troballa` té un camí que es pot reconstruir des de l'àncora només amb esdeveniments anteriors |
| A6 | **Silenci honest:** amb l'àncora a la zona sense troballes, el cicle acaba amb `sense_troballa` i zero troballes |
| A7 | **Font fallida:** si l'adaptador `Graph` falla al pas *k*, el cicle acaba amb `font_fallida` (amb QID i error), els esdeveniments 1…*k*−1 queden intactes i no hi ha cap `sense_troballa` en aquell cicle |
| A8 | **Pressupost:** la suma de peticions que declara `Graph.Observe` en un cicle mai supera `budget`; si s'esgota, el cicle acaba amb `sense_troballa` (no amb error) |
| A9 | **Predisposició:** amb els dos ADN d'E3 (Aprofundir i Desviar-se) amb els ADN del 02 §3.6 i `Seed` 1–30, la distància mitjana a l'àncora de Desviar-se és més gran que la d'Aprofundir en ≥ 25 de 30. És un test de sanitat, no l'experiment E3 |
| A10 | **Validació:** `Parse` rebutja JSON amb camps desconeguts, `Seq` no consecutiu, QID/PID mal formats, `RulesHash` diferent, mida o recompte per sobre del límit |
| A11 | **Robustesa:** `FuzzParse` i `FuzzObservation` corren 5 s al CI sense pànic |
| A12 | Cap valor màgic dins `engine.go`: tots els pesos i llindars viuen a `rules.go` |
| A13 | **Correspondència ADN:** un test de taula comprova cada fórmula del 02 §3.6 als extrems (ADN tot 0 i tot 100) i als tres ADN de referència, inclosos `w_rel = 74` i `w_nov = 32` per a Aprofundir |
| A14 | **Entrants:** al fixture, almenys un `pas` amb `Dir = -1`; i un candidat entrant que no té cap declaració cap al node actual es descarta sense error |
| A15 | **Hexagonal:** `arch_test.go` passa, i falla si s'afegeix un `import "net/http"`, `"os"` o `"time"` a `explore/`, o un import d'`app` o d'un altre adaptador a `adapter/fixture/` (comprova-ho a la PR afegint-ho temporalment, sense desar-ho) |

## Proves que s'esperen

Proves amb aquests noms: `TestDeterminism` (A2), `TestResume` (A3), `TestGate` (A4), `TestExplanation` (A5), `TestSilence` (A6), `TestGraphFailure` (A7), `TestBudget` (A8), `TestPredisposition` (A9), `TestDNAMapping` (A13) i `TestIncoming` (A14). `TestReject` (A10) i els dos fuzz (A11). `TestArchitecture` a `arch_test.go` (A15). Les proves de cicle viuen a `app/` i fan servir `adapter/fixture`; les de domini pur, a `explore/`. Tots amb el fixture sintètic.

## Lliurament

- Una sola PR contra `main`, branca `claude/explore-core-v1` o similar.
- Descripció amb: què fa, què no fa, decisions que has pres dins l'abast (i per què), resultats de les proves i la taula de regles v1 en llegible.
- VERIFICATION.md amb estats `passed`, `failed`, `blocked` o `not_run`, versions de Go i sistema. Etiqueta tots els resultats com a **sintètics**.
- No toquis marca, UX/UI ni GTM. Sense distribució pública.

## Revisió

El CTO revisa la PR contra aquests criteris abans que Albert la fusioni. Punts on miraré amb més atenció: que el nucli no faci E/S ni llegeixi el rellotge, que la puntuació sigui entera, que el desempat no depengui de l'ordre dels mapes de Go, i que `font_fallida` i `sense_troballa` no es puguin confondre.
