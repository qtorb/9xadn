# 02 · Motor d'exploració oberta

18/12/2026 · CTO (Claude) · Estat: **proposta d'arquitectura**, pendent d'aprovació d'Albert. Les decisions que en depenen són a [03](03_decisions_proposades.md).

## 1. Què ha de fer

A partir d'una curiositat oberta ancorada a una entitat (per exemple «mercats medievals» → `Q…`), el Xen fa passos per un graf de coneixement públic. A cada pas tria el següent tema **amb un criteri que es pot explicar, reproduir i corregir**. Quan un tema compleix les condicions de troballa, el retorna amb el camí complet i la font. Si en un cicle no troba res que valgui la pena, ho diu. Si una font falla, també ho diu, i diferent.

Requisits fixats:

- **Nucli determinista** (D04, D11). Mateixa història + mateixes observacions + mateixa llavor ⇒ mateix recorregut, byte a byte.
- **IA opcional i substituïble.** El motor funciona sense IA. Si algun dia n'hi ha, només redacta o resumeix; mai tria el salt (vegeu [D21](03_decisions_proposades.md#d21)).
- **Memòria local i portable.** La trajectòria és un diari exportable en `.9x`. Cap servidor de 9xADN guarda res.
- **Separar valor i capacitat** (D12). El motor ha de poder generar P1 (motor) i P3 (atzar) de l'estudi E2, i les execucions A/B de l'experiment E3, amb el mateix codi.

## 2. Arquitectura

```
                 ┌─────────────────────────── shell (E/S, rellotge, xarxa) ───────────────────────────┐
                 │                                                                                    │
  curiositat ──► │  runner (cmd/xen-run, Lab, o PWA)                                                  │
  feedback   ──► │     │  1. demana al nucli: Need(state) → llista d'entitats que necessita            │
                 │     │  2. les obté d'una Source (fixture | registre | Wikidata en directe)          │
                 │     │  3. passa observacions al nucli: Step(state, obs, seed) → Decision            │
                 │     │  4. afegeix Decision i observacions al diari                                  │
                 │     ▼                                                                               │
                 │  ┌──────────────────── explore/ (Go pur, sense E/S ni rellotge) ────────────────┐  │
                 │  │ Journal → Replay → State (visitats, perfil, pressupost)                      │  │
                 │  │ Candidates(obs) → Gate (qualitat) → Score (regles versionades) → Tie (PCG)   │  │
                 │  │ Decision {pas | troballa | sense troballa | torna enrere | font fallida}     │  │
                 │  └──────────────────────────────────────────────────────────────────────────────┘  │
                 └────────────────────────────────────────────────────────────────────────────────────┘
```

**Nucli funcional, shell imperativa.** El nucli no fa xarxa: diu què necessita (`Need`) i decideix amb el que li donen (`Step`). Això permet:

- Executar el mateix nucli al Lab (natiu), al CLI de l'sprint (natiu) i a la PWA (WASM).
- **Gravar i reproduir.** Wikidata canvia cada minut. Per això el diari guarda les observacions que el nucli ha fet servir (compactades i amb hash). La reproducció no necessita xarxa i sempre dona el mateix resultat. Això resol el conflicte entre «font viva» i «nucli determinista».

### Paquets proposats

| Paquet | Contingut | Depèn de |
|---|---|---|
| `explore/` | Tipus del contracte, `Replay`, `Need`, `Step`, puntuació, porta de qualitat, desempat | Només biblioteca estàndard |
| `explore/rules/` | Taula de regles v1 (propietats permeses, pesos, llindars, hubs vetats) com a dades Go, amb hash SHA-256 | — |
| `source/fixture` | Graf local versionat (JSON) per a proves i Lab | `explore` |
| `source/record` | Embolcall que grava a disc el que retorna una altra font, i la reprodueix | `explore` |
| `source/wikidata` | Adaptador HTTP real. **No s'escriu fins que s'aprovi [D16](03_decisions_proposades.md#d16)** | `explore` |
| `cmd/xen-run` | Runner de cicles per a l'sprint: rellotge, pressupost, pausa, represa, exportació | tot l'anterior |
| `lab/graph` | Hàbitat de graf per a experiments massius (E3, comparació amb atzar) | `explore`, `source/fixture` |

`core/` (Life v1) no es toca. El pont `cmd/web` afegirà `exploreStep` quan es reprengui la PWA.

## 3. Criteri de salt

### 3.1 Graf

**Wikidata és el graf; Wikipedia és la pàgina.** Proposta a [D15](03_decisions_proposades.md#d15).

- Les arestes surten de declaracions de Wikidata amb **propietats d'una llista blanca**, agrupades per *tipus de relació*. Cada tipus és un camí que es pot explicar amb paraules.
- Wikipedia aporta el títol, la frase de resum i l'enllaç de la font en la llengua de la persona (sitelinks `cawiki`, `eswiki`, `enwiki`, en aquest ordre configurable). Una entitat sense article en cap llengua acceptada no pot ser troballa, però sí pas intermedi.
- Els enllaços interns de Wikipedia **no** entren a la v1: són molt més sorollosos i no tenen tipus. Es poden afegir més endavant com a font de candidats amb un pes baix.

Llista blanca inicial (pesos i textos definitius a `rules` v1):

| Tipus | Propietats (exemples) | Com s'explica |
|---|---|---|
| Taxonomia | P31 instància de, P279 subclasse de | «és un tipus de» |
| Composició | P361 part de, P527 té part | «forma part de» |
| Causa i efecte | P828 té causa, P1542 té efecte | «hi porta» / «ve de» |
| Influència | P737 influït per, P135 moviment | «va influir en» |
| Ús i tècnica | P366 té ús, P2283 fa servir | «es fa servir per a» |
| Persones i obres | P61 descobridor, P800 obra destacada, P170 autor, P101 camp de treball | «ho va fer» |
| Nom | P138 nom en honor de | «porta el nom de» |
| Tema | P921 tema principal, P1269 faceta de | «tracta de» |

Excloses expressament: país, idioma, data, identificadors externs, P1889 «diferent de», i tot el que és llista, desambiguació, categoria o plantilla.

### 3.2 Porta de qualitat (abans de puntuar)

Un candidat es descarta si:

- És una classe de la **llista de hubs** (ésser humà, país, ciutat, any, gènere, disciplina acadèmica genèrica…). Llista versionada a `rules`.
- Té més de *N* declaracions d'entrada en la font enregistrada (*hub* per grau). N a `rules`.
- No té etiqueta en cap llengua acceptada.
- Ja és al camí actual (evita bucles) o és el mateix node que el pas anterior.

### 3.3 Puntuació

Tot són **enters**, com al nucli actual, per evitar diferències de coma flotant entre WASM i natiu. Per a cada candidat *c* des del node actual:

```
score(c) = w_rel  · relació(c, ancora)          // continua tenint a veure amb la curiositat?
         + w_nov  · novetat(c, visitats)        // no hi he estat ni a prop
         + w_str  · força(aresta)               // tipus de relació més explicable
         + w_pref · preferència(c, feedback)    // el que la persona ha valorat
         − w_rep  · repetició(tipus, camí)      // no fer 5 passos de «subclasse de»
         − w_hub  · generalitat(c)              // com més genèric, pitjor
```

- `relació`: classes compartides (P31/P279 fins a profunditat 2) entre *c* i l'àncora, escalada 0–100.
- `novetat`: 100 si no s'ha vist mai; baixa si comparteix classes amb nodes ja visitats o rebutjats.
- `preferència`: perfil derivat del feedback per tipus de relació i per classe, mai inventat.

**Predisposició.** Els pesos surten de l'ADN del Xen, que ja existeix (9 rasgos de 0 a 100). Exemple: curiositat → `w_nov`; especialització → `w_rel`; prudència → `w_hub` i llindar de troballa; persistència → continuar per la mateixa branca. Les predisposicions de l'experiment E3 són dos ADN fixos: **Aprofundir** (`w_rel` alt, `w_nov` baix) i **Desviar-se** (al revés). La taula exacta ADN → pesos és part de `rules` v1 i entra a l'encàrrec 01.

**Desempat.** Permutació PCG amb llavor `hash(XenID) ⊕ seq` (mateix patró que `lab/year.go`). Queda registrat quants empats hi ha hagut.

### 3.4 Accions del motor

| Acció | Quan | Què queda al diari |
|---|---|---|
| `pas` | Hi ha un candidat que supera el llindar de pas | origen, destí, propietat, direcció, desglossament de la puntuació, nre. de candidats i empats |
| `troballa` | El node actual compleix: distància ≥ 2 de l'àncora, novetat ≥ llindar, relació ≥ llindar, té article i descripció | node, camí (seq inicial–final), motiu en termes de regla |
| `torna` | Cap candidat supera el llindar | node al qual torna (l'avantpassat amb més candidats no explorats) |
| `sense_troballa` | S'acaba el pressupost del cicle sense troballa | passos fets, millor candidat no triat i per què |
| `font_fallida` | La Source retorna error o dades invàlides | font, entitat, codi d'error, darrera lectura bona |

`sense_troballa` i `font_fallida` són resultats diferents i el runner no pot confondre'ls (requisit del Builder i del lliurament 01, secció 3).

### 3.5 Feedback

La persona (o, a l'sprint, Albert per CLI) pot respondre a una troballa amb `segueix`, `guarda`, `per_aqui_no` o `ja_ho_sabia`. Cada resposta és un esdeveniment del diari. El perfil de preferència es reconstrueix a partir dels esdeveniments: `per_aqui_no` baixa el pes del tipus de relació i de les classes del darrer salt; `ja_ho_sabia` baixa la novetat percebuda d'aquella zona sense penalitzar la relació. Tot reversible, tot visible al desglossament.

## 4. Model de dades de la trajectòria

Mateix principi que Life v1: **el diari és la veritat i l'estat es reconstrueix**. Contracte nou `Trajectory` v1, JSON canònic, `DisallowUnknownFields`, límits explícits.

```go
type Trajectory struct {
    Version   int        // 1
    XenID     string     // UUID v4, el mateix que Life.ID
    DNA       []int      // 9 enters 0–100, còpia del Life en el moment de crear la trajectòria
    Engine    Engine
    Anchors   []Anchor
    Events    []Event    // només s'hi afegeix, mai es reescriu
}
type Engine struct {
    Version   string     // versió del paquet explore
    RulesHash string     // sha256 de la taula de regles
    Langs     []string   // ordre de llengües de les fonts
}
type Anchor struct {
    Seq       int
    Text      string     // curiositat literal, ≤ 200 caràcters
    QID       string     // ^Q[1-9][0-9]{0,9}$
    By        string     // "person" | "curator" | "engine" (intervenció humana registrada, E2)
}
type Event struct {
    Seq, Day, Cycle int
    Kind   string        // pas | troballa | torna | sense_troballa | font_fallida | feedback | pausa | represa
    From, To string      // QID
    Via    string        // PID, p. ex. "P361"
    Dir    int8          // +1 sortint, -1 entrant
    Score  *Score        // desglossament del guanyador
    Cands  int           // candidats avaluats després de la porta
    Ties   int
    Obs    []string      // hash de cada observació que ha intervingut
    Answer string        // per a feedback
    Ref    int           // seq de la troballa a la qual respon un feedback
    Err    string        // per a font_fallida
}
type Observation struct {    // emmagatzemada a part, adreçada pel seu hash
    QID, Rev  string         // revisió de Wikidata llegida
    Day       int
    Label     map[string]string
    Desc      map[string]string
    Classes   []string       // P31/P279 directes
    Edges     []Edge         // només propietats de la llista blanca
    InDegree  int
    Sitelinks []string       // només les llengües acceptades, amb títol
}
```

**Emmagatzematge.** A IndexedDB, tres magatzems: `life` (v1, intacte), `trajectory` (diari) i `obs` (observacions per hash). A disc (CLI i Lab), el mateix en fitxers JSON.

**Mida.** Una observació compactada fa ~1–2 KB. Amb 1 cicle diari de fins a 40 entitats noves i deduplicació per hash, un any són ~10–25 MB. Massa per al límit actual de 1 MB del `.9x`, però raonable per a IndexedDB. Per això el `.9x` v2 ha de portar blocs separats i poder excloure les observacions (còpia lleugera, la reproducció torna a necessitar xarxa i deixa de ser garantida). Opcions a [D18](03_decisions_proposades.md#d18).

**Identitat.** El `XenID` és el mateix que ja genera la PWA. Una trajectòria pertany a un Xen; un Xen pot tenir diverses àncores al llarg del temps. Migrar de dispositiu = importar el `.9x` v2 i reproduir.

**Esborrar.** Esborrar una àncora o una troballa és un esdeveniment nou (`oblida`, fora de la v1 del motor), no una reescriptura. L'esborrat físic és exportar sense aquell tram. Pendent de dissenyar amb privacitat.

## 5. Proves amb el Xen Lab

El Lab ja fa el que cal: execucions reproduïbles amb llavor, represa verificada byte a byte i informe local. S'hi afegeix un **hàbitat de graf** (`lab/graph`) que fa córrer el motor real sobre un fixture.

### 5.1 Fixtures

- `testdata/graph/synthetic-v1.json`: graf sintètic etiquetat (~300 nodes, tres «regions» temàtiques, hubs artificials, una desambiguació, una llista, un cicle, un node sense article). Fet a mà; serveix per a proves unitàries i propietats.
- `testdata/graph/wd-sample-v1.json` (després de [D16](03_decisions_proposades.md#d16)): subgraf real de Wikidata al voltant de 3–5 àncores, amb data i revisions, extret una vegada i versionat. Llicència de Wikidata CC0; els títols i resums de Wikipedia són CC BY-SA i porten atribució.

### 5.2 Proves

| Prova | Què demostra | Criteri |
|---|---|---|
| Reproductibilitat | Determinisme | Mateix fixture, regles i llavor ⇒ diari idèntic byte a byte. Reprendre al pas *k* ⇒ idèntic a l'execució contínua (com `TestResume`) |
| Porta de qualitat | Els vetos funcionen | Cap pas cap a hub, llista, desambiguació o node repetit en 10.000 passos sobre el fixture sintètic |
| Explicabilitat | Cada pas té motiu | Tots els esdeveniments `pas` tenen `Via`, `Score` i `Cands > 0` |
| Silenci honest | No farceix | Un fixture sense cap node que compleixi la condició de troballa produeix `sense_troballa`, no una troballa |
| Font fallida | No confon errors | Una Source que falla al pas *k* produeix `font_fallida` i el diari anterior queda intacte |
| Motor contra atzar (T, R4) | Hi ha criteri | Passeig aleatori uniforme amb la mateixa distància i pressupost. Mètriques: % de troballes que passen la porta, relació mitjana amb l'àncora, diversitat de tipus de relació. El motor ha de guanyar en les tres en ≥ 25 de 30 llavors |
| Divergència (E3, R5) | La predisposició importa | Jaccard d'entitats A–B (predisposicions oposades) clarament menor que A1–A2 i B1–B2 (mateixa predisposició, llavors diferents), sobre 30 parells, i corba pas a pas |
| Adaptació | El feedback canvia el camí | Amb feedback `per_aqui_no` sintètic sobre un tipus de relació, la freqüència d'aquell tipus baixa en els cicles següents; sense feedback, no canvia |
| Fuzz | Robustesa del contracte | `FuzzReplay` sobre el diari i `FuzzObservation` sobre l'entrada de la Source |

Les xifres que surtin són **sintètiques o reproduïdes** i s'han d'etiquetar així. No demostren valor per a persones (validació V), només capacitat tècnica (T).

## 6. Fronteres de confiança i límits

- **Sortint:** només QID i paràmetres de consulta a `www.wikidata.org` i `*.wikipedia.org`. Mai el text de la curiositat, l'historial ni identificadors del Xen. Un `User-Agent` descriptiu del projecte sense dades personals, tal com demana la política d'ús de Wikimedia (cal revisar la versió vigent abans d'activar xarxa; no l'he pogut llegir des d'aquest entorn).
- **Entrant:** tota resposta és dada inerta, amb límit de mida abans de llegir-la, validada contra un esquema estricte i compactada a `Observation`. Res no s'executa ni es renderitza com a HTML.
- **Càrrega:** pressupost de consultes per cicle i per dia, peticions en sèrie, memòria cau per revisió. Valors a [D23](03_decisions_proposades.md#d23).
- **Pausa:** el runner s'atura en acabar l'esdeveniment en curs; la represa no duplica cap pas perquè el diari porta `Seq`.
- **Model de mòbil:** una PWA no pot explorar amb el telèfon adormit de manera fiable. Opcions a [D17](03_decisions_proposades.md#d17).

## 7. Què queda fora d'aquesta proposta

UI i presentació de troballes (D13), qualsevol IA, sincronització entre dispositius, Xens que es comuniquen, fonts diferents de Wikidata i Wikipedia, i distribució pública (llicència pendent).
