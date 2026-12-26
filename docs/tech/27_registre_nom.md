# 27 · El diari passa a dir-se «registre» (CTO67)

21/12/2026 · CTO (Claude) · Estat: **CTO67 aprovada per Albert el 21/12/2026, opció A, amb CTO67.1–CTO67.5 tal com són aquí** (registre de decisions, `docs/brand/03_Registre_decisions.md`, arxivat: retirat de `main`; PR 99). Literal: «ok a totes les decisions», a la llista de pendents amb recomanació. Fet pel CTO: glossari a [docs/tech/README](README.md), notes als docs 12 i 26, i encàrrec R1 passat al Builder.

## Resum

- **Un sol nom.** El que el Xen escriu cicle a cicle (avui «diari», també «log d'activitat») es diu **registre** en català, **registro** en castellà i **log** en anglès.
- **Res del disc canvia.** Avui cap fitxer, carpeta, bloc del `.9x` ni camp del JSON porta la paraula «diari»: el Xen escriu `trajectory.json`, `obs/`, `life.json` i `lock`, i la còpia `.9x` porta els blocs `trajectoria`, `life` i `obs/`. Per tant, la compatibilitat amb els fitxers existents no costa res: no es mou cap fitxer i no cal cap migració.
- **Canvia el que es llegeix:** documents vius, missatges i ajuda de `xen-run`, comentaris del codi que es toqui i tot el codi nou.
- **No es reanomenen** els identificadors de Go que ja existeixen (`explore.Journal`, `adapter/journal`, `Trajectory`) ni els noms dels documents antics. Un glossari diu que són el mateix.
- **Calendari:** l'E14a (Dc 23/12) ja escriu el codi nou amb el nom nou, sense cost. La resta (encàrrec R1, mig dia) va en una PR a part, després de l'E14b i abans del 30/12. No toca el camí crític.

## 1. Què és el mateix

«Diari», «diari del Xen», «Trajectory» (el format), «log d'activitat» i el port `Journal` del codi parlen de la mateixa cosa: la llista d'esdeveniments, només afegits, que el Xen escriu i que `verify` reprodueix byte a byte. Des d'ara: **el registre** (en: *the log*). `Trajectory` continua sent el nom del **format** (v1 i v2, CTO65), com «JSON» és el nom d'un format i no de la cosa.

**No canvia l'adjectiu «diari»** (cada dia): «cicle diari», «còpia diària», «paquet diari», `xen.timer` («cicle diari a les 04:00 UTC») es queden igual.

## 2. Col·lisions de nom

| Nom que ja existeix | Què és | Què proposo |
|---|---|---|
| **Registre de decisions** (`docs/brand/03_Registre_decisions.md`, arxivat: retirat de `main`) | On Albert decideix | Es queda. Sempre amb el nom sencer, «registre de decisions», mai «el registre» a seques |
| **«Registre del Xen»** dels packs (CTO15, aprovada), amb `xen-run show --registre` i el bloc `registre` del `.9x` (CTO16, aprovada) | La llista petita d'activacions, pauses i retirades de packs. **Encara no existeix en codi** (PK1 pendent) | Passa a dir-se **índex de packs** (en: *pack index*), `xen-run show --packs` i bloc `index` al `.9x`. És un canvi de nom d'una cosa aprovada: per això és la CTO67.2. No canvia cap fitxer existent, perquè encara no n'hi ha cap |
| «Un diari per pack» (CTO15) | El registre de cada pack | «Un registre per pack». El bloc del `.9x` dissenyat com a `pack/<id>/diari` (no implementat) passa a `pack/<id>/registre` |
| «Registre de seguretat», «registre d'auditoria», «registre encadenat» (CTO30, CTO31) | Logs dels servidors de comptes i del guardià | Es queden, **sempre amb l'adjectiu**. No són el registre del Xen |
| Logs del sistema (`journalctl`, `copia.log`, `slog`) | El que escriuen els serveis per diagnosticar | En català, «logs del sistema». Mai «el registre» |
| Paquet `log` de la llibreria estàndard de Go (ja s'usa a `cmd/xen` i `cmd/digest`) | Logs del programa | Cap paquet nou del Xen es pot dir `log`: l'amagaria i es confondria amb els logs del sistema |

## 3. CTO67 · Com fem el canvi de nom

| Opció | Pros | Contres |
|---|---|---|
| A · **Paraules, no identificadors.** Canvien documents vius, sortides i ajuda de la CLI, comentaris que es toquin i tot el codi nou. Es queden els fitxers del disc, el format, els identificadors de Go existents i els noms dels documents antics. Glossari a `docs/tech` i `docs/builder` | Cap risc per als vectors congelats (CTO13) ni per a l'E14a. Mig dia de feina. Es pot fer ara | Durant un temps el codi tindrà `Journal` (antic) i `Log` (nou) per a la mateixa cosa. El glossari ho tapa |
| B · A **i** reanomenar també `explore.Journal`, `adapter/journal` i `app/journal.go` | Un sol nom també al codi | Toca el nucli i les proves d'arquitectura enmig de l'E14a i l'E17 i abans de les proves del 24/12 i 26–27/12. Conflictes amb les branques obertes. No hi guanya res cap usuari |
| C · Tot, inclosos els noms de fitxer del disc i els blocs del `.9x` | Coherència total | **Contradiu «sense canvis de format»**: trencaria els vectors CTO13, les còpies `.9x` i la prova de migració. Descartada |

**Recomanació: A.** La B té sentit més endavant, si molesta, en una PR pròpia després del veredicte del 13/1 (seria la CTO68 quan toqui).

### Detall

- **CTO67.1 · Termes.** ca **registre**, es **registro**, en **log**. Quan pugui confondre's: «registre del Xen».
- **CTO67.2 · Packs.** El «registre del Xen» de la CTO15/CTO16 passa a **índex de packs** (`show --packs`, bloc `index`). El «diari per pack» passa a «registre per pack» (bloc `pack/<id>/registre`). Només documents: no hi ha codi.
- **CTO67.3 · Registre de decisions.** Es queda, sempre amb el nom sencer.
- **CTO67.4 · Codi nou.** Comentaris i missatges diuen «log» (anglès) o «registre» (català). Identificadors nous amb `Log` (per exemple `LogV2`, `LogEntry`), **mai** un paquet que es digui `log`. Els existents no es toquen (opció A).
- **CTO67.5 · Història.** Les decisions aprovades i els seus literals, els encàrrecs tancats i les revisions no es reescriuen: són història. Els noms de fitxer antics (`26_diari_v2_projectes.md`, `docs/builder/02_diari_persistent.md`) es queden perquè els enllaços (també de Signals) no es trenquin.
- **Textos públics.** La web i Signals són de GTM, i la veu i la terminologia, de Marca. Si Albert aprova la CTO67, cal passar-los el glossari; el CTO no hi toca.

## 4. Compatibilitat

| Peça | Avui | Després | Cal àlies? |
|---|---|---|---|
| Fitxers del Xen | `trajectory.json`, `obs/`, `life.json`, `lock`, `.crea/` | Igual | No: no porten el nom |
| Còpia `.9x` (9X01, 9X02) | Blocs `trajectoria`, `life`, `obs/` | Igual | No |
| Camps JSON de `Trajectory` v1 i v2 | Cap porta «diari» ni «journal» | Igual | No |
| Vectors CTO13 i hashos de regles | — | **Idèntics** byte a byte | — |
| `xen-run`: ordres i opcions | Cap porta «diari» (`--data`, `show`, `verify`…) | Igual | No. Si una branca oberta n'afegeix una amb «diari» (per exemple a l'E14a), es publica amb el nom nou i el vell no s'arriba a publicar |
| `xen-run`: sortides | `exporta`/`importa` diuen «diari <hash>» | «registre <hash>» | No: és text per a persones. Cap script d'Albert ni del VPS el llegeix |
| Variables i camins de desplegament | `XEN_DATA`, `/var/lib/xen`, `/etc/xen-run/xen-run.env` | Igual; només el comentari de `xen-run.env` | No |
| Identificadors de Go | `explore.Journal`, `adapter/journal/…`, `app/journal.go` | Igual (opció A) | — |

## 5. Encàrrec R1 per al Builder

Una PR pròpia, petita, **sense canvis de format**. Després de fusionar l'E14b (Dj 24/12) i **abans del 30/12**; si no hi ha forat, després del 13/1. No bloqueja res.

1. **Sortides de `xen-run`:** `cmd/xen-run/portable.go` («diari» → «registre», dues línies) i el missatge de `app/journal.go` («crida que el diari no registra» → «crida que el registre no recull»). Ajusta les proves que comparen aquests textos.
2. **Comentaris de paquet:** `adapter/journal/files` i el port a `explore/ports.go` diuen «the log (registre)» la primera vegada. La resta de comentaris, només si ja toques el fitxer.
3. **Documents vius:** runbook `docs/ops/01_vps_dia0.md`, `VERIFICATION.md` i el comentari de `deploy/xen-run.env` (avui `README.md`, `AGENTS.md` i `docs/rols/Builder.md` (arxivat: retirat de `main`) no diuen «diari»). Només el nom; no l'adjectiu «diari» (cada dia).
4. **Glossari** d'una línia al principi de `docs/builder/` (el primer document que el Builder llegeix, o un `README.md` nou): «registre (en: log) = diari = Trajectory (format) = `Journal` (port del codi)».
5. **Prova:** a `cmd/xen-run`, cap sortida de cap ordre conté la paraula «diari» com a nom.
6. **No toquis:** noms de fitxer del disc, blocs del `.9x`, camps JSON, vectors CTO13, hashos, identificadors de Go existents, noms de documents, decisions i encàrrecs tancats, web i Signals.
7. **Criteri d'acceptació:** `go test ./...` verd, vectors i hashos idèntics als de `main`, `verify` d'un Xen creat abans del canvi passa igual, i `importa` d'una `.9x` feta abans del canvi funciona.

**Per a l'E14a i l'E14b (ja ara, cost zero):** el codi nou usa el nom nou (CTO67.4): missatges «registre», comentaris «log», identificadors nous amb `Log` si cal un nom nou. El contracte de la CTO65 **no canvia**: `Trajectory` v2 es diu igual i té els mateixos camps.

**El CTO**, quan la CTO67 s'aprovi: glossari a `docs/tech/README.md`, nota de terminologia als docs 12 i 26 (amb la CTO67.2) i fila al registre de decisions.

Decisions del Builder: a partir del següent número BUILDER lliure.
