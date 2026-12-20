# 06 · Arquitectura hexagonal: ports i adaptadors

19/12/2026 · CTO (Claude) · Estat: **proposta**, decisió [CTO10](03_decisions_proposades.md#cto10). Concreta l'arquitectura del [motor](02_motor_exploracio.md) i el principi d'AGENTS.md («arquitectura hexagonal, domini independent»).

## 1. La idea en una frase

**El nucli del Xen és el domini.** Wikidata, Wikipedia, la IA opcional, l'emmagatzematge i la còpia `.9x` són **adaptadors** darrere de **ports** que el domini defineix. Qualsevol adaptador es pot substituir, apagar o simular sense tocar el domini. Si s'apaga el model d'IA o canvia la font, la identitat i la trajectòria continuen sent les mateixes.

```
                    ADAPTADORS D'ENTRADA (qui fa servir el Xen)
          cmd/xen-run (CLI)      lab/graph (Lab)      cmd/web (PWA, WASM)
                     \                 |                 /
                      ▼                ▼                ▼
             ┌──────────────── PORTS D'ENTRADA (casos d'ús) ────────────────┐
             │  app: CrearXen · Ancorar · ExecutarCicle · DonarFeedback ·    │
             │       Exportar · Importar · Verificar                         │
             │   ┌──────────────────── DOMINI ──────────────────────────┐    │
             │   │  explore: Trajectòria, Regles, ADN→pesos, Need, Step, │    │
             │   │           Replay, porta de qualitat, desempat         │    │
             │   │  core (Life v1, congelat)                             │    │
             │   └───────────────────────────────────────────────────────┘    │
             └──────────────── PORTS DE SORTIDA (el que el Xen necessita) ────┘
                 Graph      Pages      Writer      Journal      Archive    Clock
                   │          │          │            │            │          │
                   ▼          ▼          ▼            ▼            ▼          ▼
               wikidata   wikipedia   none (per     fitxers      .9x Go     sistema
               fixture    fixture     defecte)      memòria      .9x Web-   fix (proves)
               record     record      IA (futur)    IndexedDB*   Crypto*
                    ADAPTADORS DE SORTIDA          (* en TypeScript, al navegador)
```

## 2. Regla de dependències

1. **`explore/` (domini)** només importa la biblioteca estàndard, i dins d'aquesta, cap paquet d'E/S: ni `net`, ni `os`, ni `io/fs`, ni `time`, ni `syscall/js`. No té rellotge ni xarxa ni disc. Defineix els tipus del contracte i les interfícies dels ports.
2. **`app/` (casos d'ús)** importa `explore` i res més del projecte. Orquestra els ports: és qui crida `Graph`, aplica el pressupost, demana el dia al `Clock` i escriu al `Journal`.
3. **`adapter/…`** importa `explore` (per als tipus) i el que necessiti de fora (`net/http`, `crypto/…`, `os`). Un adaptador **no** importa cap altre adaptador ni `app`. Única excepció: `adapter/record`, que embolcalla qualsevol `Graph` o `Pages` a través de la interfície, no del paquet concret.
4. **`cmd/…`, `lab/…`** són la composició: instancien adaptadors i els passen a `app`. És l'únic lloc on es decideix «aquest Xen fa servir Wikidata en directe» o «aquest fa servir el fixture».
5. **`core/`** (Life v1) es queda com a domini d'identitat congelat. `app` en llegeix l'`ID` i l'ADN per crear una trajectòria; `core` no en sap res.

La regla es comprova amb un test (`arch_test.go` a l'arrel) que llegeix els `import` de cada paquet amb `go/parser` i falla si algun paquet trenca una de les cinc regles. Entra al CI com qualsevol altra prova.

## 3. Per què el domini no crida els ports directament

En una hexagonal clàssica, el domini cridaria `Graph` a dins del cicle. Aquí no: el domini exposa dues funcions pures, `Need(state) → []QID` i `Step(state, obs) → Decision`, i el bucle que crida el port és a `app`. Tres motius:

- **Reproducció.** El que entra al domini sempre és una observació ja desada. Reproduir és tornar a passar les mateixes observacions; no cal simular cap port.
- **WASM.** Al navegador, la xarxa és asíncrona. Si el domini no espera mai cap port, el mateix codi funciona igual en natiu i en WASM.
- **Pressupost i errors.** Els límits de peticions (CTO9) i la diferència entre `font_fallida` i `sense_troballa` es decideixen en un sol lloc, `app`, i no s'escampen pel domini.

## 4. Ports de sortida

Definits a `explore/ports.go`. Signatures orientatives; el Builder pot ajustar noms si ho justifica, però no el repartiment de responsabilitats.

| Port | Per a què | Contracte | Adaptadors |
|---|---|---|---|
| `Graph` | Graf de coneixement per decidir salts | `Observe(qids []string) (obs []Observation, requests int, err error)`. Retorna observacions completes, amb sortints i entrants ([02 §3.7](02_motor_exploracio.md#37-enllaços-entrants)), i quantes peticions ha costat | `fixture` (JSON local), `record` (grava i reprodueix), `wikidata` (HTTP, després de CTO2) |
| `Pages` | Text llegible i font d'una troballa | `Page(qid, lang string) (PageCard, error)` amb títol, resum, URL, revisió i llicència (CC BY-SA). **Només per presentar**: mai intervé en la puntuació | `fixture`, `record`, `wikipedia` (REST de resum, després de CTO2) |
| `Writer` | Redacció opcional d'una troballa a partir del camí | `Write(f FindingView) (text string, err error)`. La sortida es desa com a presentació marcada amb l'adaptador que l'ha feta; mai torna al domini com a fet | `none` (plantilla determinista amb les etiquetes del camí, per defecte), IA (futur, CTO7) |
| `Journal` | Emmagatzematge local de la trajectòria | `Load(xenID) (raw []byte, version string, err)` i `Append(xenID, expected string, events, obs) (version string, err)`. Escriptura amb comprovació de la versió anterior, com fa avui `storage.ts` | `memory` (proves), `files` (CLI i Lab), IndexedDB (TypeScript) |
| `Archive` | Còpia portable `.9x` | `Seal(bundle, pass) ([]byte, error)` i `Open(raw, pass) (bundle, error)`. Format `9X02` amb blocs ([CTO4](03_decisions_proposades.md#cto4)) | `ninex` en Go (`crypto/aes`, `crypto/pbkdf2`), WebCrypto (TypeScript) |
| `Clock` | Dia UTC actual | `Today() int`. Només el fa servir `app`; el domini rep el dia com a paràmetre | `system`, `fixed` (proves i Lab), `virtual` (Lab, avança per cicles) |

**Adaptadors en TypeScript.** IndexedDB i WebCrypto viuen al navegador. Per mantenir un sol contracte, el port es defineix com a **format** (JSON canònic del diari i bytes del `9X02`), no només com a interfície Go. Hi haurà **vectors de prova compartits** a `testdata/`: el mateix `.9x` s'ha d'obrir en Go i en el navegador i donar el mateix diari. Això ja passa avui amb `9X01` entre `storage.ts` i el nucli; només s'hi afegeixen els vectors.

## 5. Ports d'entrada (casos d'ús)

Paquet `app/`. Cada cas d'ús rep els ports per paràmetre o en un `Service` construït per la composició.

| Cas d'ús | Què fa | Ports |
|---|---|---|
| `CrearXen` | Crea una trajectòria a partir del Life v1 (ID i ADN) i fixa `Seed` per defecte | `Journal` |
| `Ancorar` | Registra una àncora amb el text literal, el QID i qui l'ha triat ([CTO6](03_decisions_proposades.md#cto6)) | `Journal` |
| `ExecutarCicle` | Bucle `Need → Graph.Observe → Step` fins a troballa, silenci, font fallida o pressupost. Desa esdeveniments i observacions. Si hi ha troballa, demana `Pages` i `Writer` | `Clock`, `Graph`, `Pages`, `Writer`, `Journal` |
| `DonarFeedback` | Afegeix `segueix`, `guarda`, `per_aqui_no` o `ja_ho_sabia` a una troballa | `Clock`, `Journal` |
| `Exportar` / `Importar` | Còpia `.9x` completa o lleugera | `Journal`, `Archive` |
| `Verificar` | Reprodueix el diari des de zero amb les observacions desades i compara byte a byte | `Journal` |

Adaptadors d'entrada: `cmd/xen-run` (CLI de l'sprint), `lab/graph` (experiments) i, quan es reprengui la UI, `cmd/web` (WASM) cridat per la PWA.

## 6. Estructura de paquets

```
explore/            domini: contracte, regles, Need/Step, Replay, ports.go
app/                casos d'ús
adapter/fixture/    Graph i Pages sobre JSON local
adapter/record/     decorador de gravació i reproducció
adapter/wikidata/   Graph HTTP              (després de CTO2)
adapter/wikipedia/  Pages HTTP              (després de CTO2)
adapter/writer/     none                    (IA: després de CTO7)
adapter/journal/    memory, files
adapter/ninex/      Archive 9X02 en Go
cmd/xen-run/        composició CLI
lab/graph/          composició Lab
core/  lab/  cmd/xen/  discovery/  cmd/digest/   sense canvis
arch_test.go        regla de dependències
```

Substitueix la taula de paquets del [02 §2](02_motor_exploracio.md#2-arquitectura) (`source/…` passa a `adapter/…`).

## 7. Què guanyem i què costa

- **Guanyem:** substituir la font, la IA o l'emmagatzematge no toca el domini; proves sense xarxa amb `fixture` i `memory`; el mateix domini a CLI, Lab i PWA; una regla de dependències que es comprova sola.
- **Costa:** més paquets per a un projecte petit, i dos adaptadors (Go i TypeScript) per a `Journal` i `Archive`. Ho limitem amb vectors de prova compartits i sense crear ports que encara no tenen cap ús (no hi ha port de sincronització ni de notificacions). **Telemetria:** si s'aprova la CTO40 ([doc 24](24_telemetria.md)), hi ha un port `Telemetry` de només sortida, declarat a `app/` i no a `explore/ports.go`, perquè el domini no en sàpiga res; `explore/` i `core/` no l'importen mai (regla 6, comprovada per `arch_test.go`).
