# 05 · Encàrrec 01 per al Builder · Nucli `explore` sobre fixture sintètic

18/12/2026 · CTO (Claude) · Estat: **proposat**. El Builder no comença fins que Albert aprovi aquest encàrrec (docs/rols/Builder.md). No depèn de cap altra decisió oberta: no hi ha xarxa, ni UI, ni format de còpia.

Disseny de referència: [02 · Motor d'exploració oberta](02_motor_exploracio.md), seccions 2 a 5.

## Objectiu

Un paquet Go pur `explore/` que, donat un graf fixture, una àncora, un ADN i una llavor, fa un cicle de fins a 12 passos i retorna un diari de trajectòria **determinista, explicable i validat**. És el primer increment (B1) de l'[sprint](04_sprint_autonomia_7_dies.md).

## Abast

**Dins:**

1. `explore/types.go` · Tipus del contracte `Trajectory` v1, `Event`, `Score`, `Anchor`, `Engine`, `Observation`, `Edge`, tal com són al [02 §4](02_motor_exploracio.md#4-model-de-dades-de-la-trajectòria). Pots ajustar noms de camps si ho justifiques a la PR.
2. `explore/rules.go` · Taula de regles v1 com a dades: llista blanca de propietats amb tipus i pes, llista de hubs, llindars de pas i de troballa, sostre de grau, correspondència ADN → pesos. `RulesHash()` = SHA-256 de la serialització canònica.
3. `explore/source.go` · Interfície `Source { Get(qid string) (Observation, error) }`. Cap implementació de xarxa.
4. `explore/engine.go` · `Cycle(t Trajectory, src Source, day, cycle, budget int) (Trajectory, error)` que afegeix esdeveniments al diari. Internament: `Replay`, `Need`, candidats, porta de qualitat, puntuació entera, desempat PCG (`math/rand/v2`, llavor derivada de `XenID` i `Seq`), accions `pas`, `troballa`, `torna`, `sense_troballa`, `font_fallida`.
5. `explore/replay.go` · `Parse(raw []byte) (Trajectory, State, error)` amb `DisallowUnknownFields`, límits (≤ 4 MB, ≤ 20.000 esdeveniments, QID i PID amb regex), comprovació que `Seq` és consecutiu i que `RulesHash` coincideix.
6. `explore/testdata/graph/synthetic-v1.json` · Graf sintètic **fet a mà i etiquetat com a sintètic**, ~300 nodes amb QID ficticis (`Q900000…`), tres regions temàtiques, hubs, una desambiguació, una llista, un cicle, un node sense article i una zona sense cap node que compleixi la condició de troballa.
7. `explore/fixture.go` (o `source/fixture`) · Source que llegeix el JSON anterior. Pot fallar a demanda per a les proves.
8. Fila nova a VERIFICATION.md i entrada al CI (`go test -race ./explore/...` i fuzz de 5 s).

**Fora:** xarxa, `source/wikidata`, `cmd/xen-run`, Lab, WASM, PWA, `.9x`, feedback (el tipus `feedback` existeix al contracte, però `Cycle` encara no el fa servir per puntuar), IA, i qualsevol canvi a `core/`, `lab/`, `discovery/`, `app.tsx` o `storage.ts`.

## Criteris d'acceptació

| # | Criteri |
|---|---|
| A1 | `go vet ./...`, `go test -race ./...` i `govulncheck ./...` passen amb Go 1.26.12 o posterior. Cap dependència nova fora de la biblioteca estàndard |
| A2 | **Determinisme:** dues execucions amb el mateix fixture, àncora, ADN, llavor i regles produeixen el mateix JSON byte a byte |
| A3 | **Represa:** executar 3 cicles seguits = executar 1 cicle, serialitzar, `Parse`, i executar-ne 2 més (byte a byte) |
| A4 | **Porta:** en 1.000 cicles amb llavors 1–1.000 sobre el fixture, cap `pas` cap a un hub, llista, desambiguació, node del camí actual o node sense etiqueta |
| A5 | **Explicació:** tot `pas` té `From`, `To`, `Via` de la llista blanca, `Score` complet amb suma correcta i `Cands ≥ 1`. Tota `troballa` té un camí que es pot reconstruir des de l'àncora només amb esdeveniments anteriors |
| A6 | **Silenci honest:** amb l'àncora a la zona sense troballes, el cicle acaba amb `sense_troballa` i zero troballes |
| A7 | **Font fallida:** si la Source falla al pas *k*, el cicle acaba amb `font_fallida` (amb QID i error), els esdeveniments 1…*k*−1 queden intactes i no hi ha cap `sense_troballa` en aquell cicle |
| A8 | **Pressupost:** el nombre de crides a `Source.Get` d'un cicle mai supera `budget`; si s'esgota, el cicle acaba amb `sense_troballa` (no amb error) |
| A9 | **Predisposició:** amb els dos ADN d'E3 (Aprofundir i Desviar-se) sobre 30 llavors, la distància mitjana a l'àncora de Desviar-se és més gran que la d'Aprofundir en ≥ 25 de 30. És un test de sanitat, no l'experiment E3 |
| A10 | **Validació:** `Parse` rebutja JSON amb camps desconeguts, `Seq` no consecutiu, QID/PID mal formats, `RulesHash` diferent, mida o recompte per sobre del límit |
| A11 | **Robustesa:** `FuzzParse` i `FuzzObservation` corren 5 s al CI sense pànic |
| A12 | Cap valor màgic dins `engine.go`: tots els pesos i llindars viuen a `rules.go` |

## Proves que s'esperen

`explore/engine_test.go` amb `TestDeterminism` (A2), `TestResume` (A3), `TestGate` (A4), `TestExplanation` (A5), `TestSilence` (A6), `TestSourceFailure` (A7), `TestBudget` (A8), `TestPredisposition` (A9). `explore/replay_test.go` amb `TestReject` (A10) i els dos fuzz (A11). Tots amb el fixture sintètic.

## Lliurament

- Una sola PR contra `main`, branca `claude/explore-core-v1` o similar.
- Descripció amb: què fa, què no fa, decisions que has pres dins l'abast (i per què), resultats de les proves i la taula de regles v1 en llegible.
- VERIFICATION.md amb estats `passed`, `failed`, `blocked` o `not_run`, versions de Go i sistema. Etiqueta tots els resultats com a **sintètics**.
- No toquis marca, UX/UI ni GTM. Sense distribució pública.

## Revisió

El CTO revisa la PR contra aquests criteris abans que Albert la fusioni. Punts on miraré amb més atenció: que el nucli no faci E/S ni llegeixi el rellotge, que la puntuació sigui entera, que el desempat no depengui de l'ordre dels mapes de Go, i que `font_fallida` i `sense_troballa` no es puguin confondre.
