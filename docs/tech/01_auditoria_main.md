# 01 · Auditoria tècnica del main

18/12/2026 · CTO (Claude) · Estat: **proposta**, pendent de revisió d'Albert. Cap acció d'aquest document s'ha executat; la PR que el conté només afegeix documents a `docs/tech/`.

Base: `main` a `fa08a57` (merge de la PR #11). Contrast amb [`docs/CONTEXT_ADVISOR.md`](https://github.com/qtorb/9xadn/blob/docs/advisor-context/docs/CONTEXT_ADVISOR.md), que és a la PR #10 oberta i encara **no és a main**.

## Veredicte

L'arquitectura actual **serveix com a base, però no conté cap peça del Xen que explora**. Tot el que hi ha opera sobre mons tancats: 12 fitxes fixes (PWA), tres territoris sintètics (Lab) i dues categories d'arXiv (digest). Els tres patrons que funcionen bé i que val la pena conservar són:

1. **Diari com a font de veritat i estat reconstruït** (`core.Parse`): explica cada canvi i fa la identitat portable.
2. **Nucli Go pur sense rellotge ni E/S**, compilat a WASM per al navegador i natiu per al Lab. És exactament el que demana D11.
3. **Reproductibilitat byte a byte amb llavor** (`cmd/xen -resume`): és la base per provar el motor.

El que falla per a l'exploració oberta és el **model de dades**: el catàleg, els tres interessos i el `Card int` estan cablejats al contracte v1. No es pot estendre sense trencar-lo; cal un contracte nou al costat.

## Comprovació feta

| Estat | Prova | Evidència |
|---|---|---|
| passed | `go vet ./...` i `go test ./...` a `fa08a57` | Go 1.26.12 linux/amd64, contenidor del CTO. `core`, `discovery` i `cmd/xen` passen |
| not_run | Build PWA, E2E, govulncheck, fuzzing | No reexecutats en aquesta auditoria; consten a VERIFICATION.md i al CI |

## Inventari: es manté, es refà, sobra

### Es manté (tal com és)

| Peça | Per què | Nota |
|---|---|---|
| `core/` (contracte Life v1) | Funciona, està fuzzejat i dona la PWA actual | **Congelar** a v1. No afegir-hi l'exploració. Serà la referència de migració |
| `cmd/web` (pont WASM) | Patró correcte: una funció pura exposada a JS | Afegir-hi exports nous, no canviar `replay` |
| `storage.ts` (IndexedDB transaccional i .9x AES-GCM) | Escriptura amb comprovació de l'estat anterior i xifrat correcte | Reaprofitar les funcions; el format canvia (vegeu *Es refà*) |
| `lab/` + `cmd/xen` | Harness reproduïble, represa verificada, informe HTML inert | Conservar el brau sintètic com a control. Afegir-hi un hàbitat de graf |
| `discovery/` + `cmd/digest` | Lector local d'arXiv útil per a Albert i ben acotat | Fora del camí del motor. Possible font secundària en el futur, no a l'sprint |
| CI (`.github/workflows/check.yml`) | Bloquejant, amb vet, race, fuzz, E2E i govulncheck | Afegir-hi els paquets nous i el test de reproductibilitat del motor |
| `e2e.py`, `cmd/xen/browser.py` | Proves de navegador reals | Sense canvis mentre la UI estigui en pausa (D13) |

### Es refà

| Peça | Problema per a l'exploració oberta | Proposta |
|---|---|---|
| Catàleg de 12 fitxes (`app.tsx`, `core`) | Món tancat i repetible; els tres interessos (naturalesa, cosmos, ment) són índexs fixos `Card % 3` | El motor nou treballa amb entitats de Wikidata. El catàleg es queda a la PWA v1 fins que es reprengui la UI |
| `Life.Events{Day, Card, Action}` | `Card` és un enter de 0 a 11; no pot dir *quina entitat*, *per quina relació* ni *des d'on* | Contracte nou de trajectòria, vegeu [02](02_motor_exploracio.md#4-model-de-dades-de-la-trajectòria) |
| `State.Saved [12]bool`, `Week [3]int` | Mides fixes | Estat derivat amb mapes ordenats per clau |
| Còpia `.9x` (`9X01`, fitxer `individu.9x`) | El *magic* no diu quin contracte porta dins, la mida màxima és 1 MB i només hi ha una clau `life` | `9X02`: capçalera amb tipus i versió de contracte, diversos blocs (identitat, trajectòria, observacions). Migració explícita des de `9X01`. Decisió [D18](03_decisions_proposades.md#d18) |
| `lab/year.go` | Els tres territoris amb rendiment rotatiu mesuren adaptació, no criteri de salt | Hàbitat nou sobre un graf fix (fixture) que fa córrer el motor real. El brau sintètic es manté com a control |
| Valors màgics al nucli (`6+t[7]/20`, `10000`, `-500`) | Difícils de revisar | Al motor nou, tots els pesos en una taula de regles versionada i amb hash |

### Sobra o s'ha d'arxivar (restes del «sistema immunitari»)

| Peça | Estat | Proposta |
|---|---|---|
| `docs/SPECIFICATION.md`, `ARCHITECTURE.md`, `THREAT_MODEL.md`, `TECHNICAL_REVIEW.md` | v0.2 d'observació d'inventaris per a agents. Ja marcats com a històrics | Moure a `docs/antecedents/` |
| `docs/VISION.md`, `BRIEF_QWEN.md`, `BRIEF_CODEX.md`, `BRIEF_DEEPSEEK.md`, `BRIEF_GTM.md` | Visió d'immunitat col·lectiva i encàrrecs a rols que ja no existeixen (D14) | Moure a `docs/antecedents/` |
| `README.md`, segona meitat | Presenta 9xadn com a «collective immune system for AI agents» | Reescriure: només Xen. Ho fa qui tingui el rol (no és marca, però toca el posicionament: ho decideix Albert) |
| `AGENTS.md`, primer paràgraf i «Llegir…» | Diu que 9xadn és un projecte d'immunitat col·lectiva i remet als BRIEF | Actualitzar l'objecte del projecte. **Conservar** els límits generals (no ocultar execució, cap canal de mando, cap credencial, res de xarxa sense disseny aprovat), que continuen sent bons per a un Xen que llegeix fonts públiques |
| Branca `v0.1.0-alpha-draft` i branques `codex/*` ja fusionades | Sense feina pendent (`codex/xen-sources` i `codex/xen-lab` estan 0 commits per davant de main) | Esborrar-les si Albert vol; no és urgent |

Tot això és la decisió [D22](03_decisions_proposades.md#d22). No ho moc en aquesta PR perquè el brief la limita a `docs/tech/`.

## Inconsistències detectades

1. **Xen Live no existeix al repositori.** El lliurament 01 v0.2 i el context de l'Advisor el citen com a «comprovat, en local, amb 4 fonts fixes». No és a main ni a cap branca remota (la #4 diu explícitament que en queda fora). Cal tractar-lo com a inexistent fins que algú l'aporti.
2. **`CONTEXT_ADVISOR.md` no és a main.** `docs/rols/CTO.md` hi remet, però viu a la PR #10. A més, la seva secció 6 encara assigna el disseny a Qwen i la implementació a Codex, cosa que D14 ja ha canviat.
3. **VERIFICATION.md barreja versions de Go.** Les proves d'Individu i del Lab consten amb Go 1.25.5, però `go.mod` exigeix 1.26.12 des del digest. Els resultats antics no són reproduïbles amb el mínim actual. Avui `go test` passa amb 1.26.12 (vegeu més amunt); caldria tornar a registrar la PWA i el Lab.
4. **Llengües barrejades.** README, ADR i VERIFICATION estan en castellà; registre i rols en català. No bloqueja res. Proposo que els documents tècnics nous siguin en català.
5. **AGENTS.md diu «No introducir red en un prototipo sin definición y revisión del diseño aprobado».** El motor d'exploració necessita xarxa (Wikidata, Wikipedia). Aquest document i el [02](02_motor_exploracio.md) són la definició; l'aprovació és la decisió [D16](03_decisions_proposades.md#d16).

## Respostes directes al brief

- **Serveix l'arquitectura actual per al Xen que explora?** Sí com a patró (nucli pur, diari, WASM, Lab reproduïble). No com a model de dades. El motor ha de ser un paquet nou (`explore/`) amb un contracte nou, i el contracte v1 queda congelat.
- **Què falta per desbloquejar el Builder?** Un contracte de trajectòria, un graf fixture versionat i una taula de regles. Això és l'[encàrrec 01](05_encarrec_builder_01.md), que no necessita xarxa ni cap decisió oberta excepte l'aprovació de l'encàrrec mateix.
