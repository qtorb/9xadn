# 12 · Superpoders com a packs d'expansió

19/12/2026 · CTO (Claude) · Estat: **CTO14, CTO15 i CTO16 aprovades per Albert** el 19/12/2026, tal com estan en aquest document (vegeu el [registre](../brand/03_Registre_decisions.md)). Literal: «CTO14, CTO15 i CTO16 aprovades tal com estan a la PR 23.» El format `.9x` v2 continua pendent (CTO4). És disseny per **després** de l'sprint de 7 dies i no en canvia el calendari.

> **Terminologia (CTO67, 21/12/2026):** on aquest document diu «diari», ara es diu **registre** (en: log). El nom del fitxer es manté perquè els enllaços no es trenquin. A més (CTO67.2): el «registre del Xen» dels packs passa a dir-se **índex de packs** (`xen-run show --packs`, bloc `index` al `.9x`), i el «diari per pack», **registre per pack** (bloc `pack/<id>/registre`).

## 0. En poques paraules

Avui el Xen només sap fer una cosa: explorar a partir d'una curiositat. Albert vol que en el futur pugui tenir més «superpoders», i que la curiositat sigui el primer.

La proposta és tractar cada superpoder com una **peça que s'endolla** al Xen:

- **El Xen** és el que no canvia: qui és (identitat i ADN), el seu llibre de registre i els límits (pressupost, pausa).
- **Cada pack** és un superpoder: té les seves regles, el seu diari i les seves proves. S'endolla sempre pel mateix **endoll**, que diu què pot fer i què no.
- **L'endoll** és el contracte. Un pack només pot llegir l'ADN (sense canviar-lo), demanar dades als ports que ja existeixen (Wikidata, Wikipedia…) i escriure al seu propi diari. No té xarxa, ni rellotge, ni IA que decideixi.

Tres coses que es mantenen igual que ara:

1. **Determinista.** Cada pack, amb el mateix diari i les mateixes dades, fa exactament el mateix. Es pot comprovar amb `verify`.
2. **Explicable.** Cada decisió d'un pack porta el motiu i els números, en frases d'una taula fixa, sense IA.
3. **Portable.** Cada pack viatja dins la còpia `.9x` com un bloc propi. Si obres la còpia en un equip que no té aquell pack, el Xen i els altres packs funcionen igual, i el bloc es guarda intacte fins que hi torni a haver el pack.

Els packs **no es descarreguen**: venen dins del programa i els activa la persona. Res de codi de tercers mentre no hi hagi llicència i model d'amenaces (AGENTS.md).

Tres decisions, aprovades per Albert el 19/12/2026:

| ID | Pregunta | Recomanació |
|---|---|---|
| [CTO14](#3-cto14--quina-forma-té-un-pack) | Quina forma té un pack? | Mòdul de codi dins del programa, amb un endoll comú i proves comunes |
| [CTO15](#5-cto15--on-sescriu-el-que-fa-cada-pack) | On s'escriu el que fa cada pack? | Un diari per pack, més un registre petit del Xen |
| [CTO16](#9-cto16--els-packs-a-la-còpia-9x) | Com viatgen els packs al `.9x`? | Un bloc per pack; un pack desconegut es guarda intacte |

## 1. Què és un pack i què no

**És** una capacitat del Xen amb criteri propi, que s'executa en cicles, fa servir ports de dades ja aprovats i deixa un diari reproduïble. La curiositat (el motor `explore`) és el primer.

**No és:**

- Un connector descarregat ni codi que arriba d'un altre equip. AGENTS.md prohibeix executar codi rebut i instal·lar remotament; la llicència és pendent.
- Una IA. La regla de [CTO7](03_decisions_proposades.md#cto7) val per a tots els packs: la IA, si mai n'hi ha, només redacta a través del port `Writer`; mai decideix.
- Una mecànica de joc (D02). El disseny tècnic no preveu desbloquejar, pujar de nivell ni col·leccionar packs. Com es presenten i com es diuen davant la persona és feina de marca i UX, no d'aquest document. «Pack» és el nom tècnic.
- Configuració. Activar o retirar un pack és una decisió explícita de la persona; el pack no deixa triar pesos ni regles (com a [CTO12](09_evolucio_propia.md), l'evolució continua sent del Xen).

**Exemples hipotètics** per comprovar que l'endoll serveix per a més d'una cosa. **No** són propostes de producte:

| Pack (hipotètic) | Què faria | Ports | Què caldria abans |
|---|---|---|---|
| Curiositat (existeix) | Explora el graf a partir d'una àncora | `Graph`, `Pages`, `Writer` | Res: és el primer |
| Retorn | Recupera una troballa antiga quan una de nova hi connecta («recupera una idea antiga quan una dada nova li dona sentit», CONTEXT_ADVISOR §3) | Cap de nou; llegeix troballes de la curiositat | Lectura entre packs (fora de la v1, §4.6) |
| Lectura de recerca | Llegeix novetats d'arXiv a partir del que ha trobat (com `cmd/digest`) | Port nou `Feed` | Decisió de connectivitat i model d'amenaces |
| Vigilància d'un canvi | Avisa quan canvia una cosa concreta | `Graph` | D10: és capacitat futura, no la hipòtesi central |

## 2. Les tres peces

```
   ┌──────────────────────────────── XEN ────────────────────────────────┐
   │  Identitat: Life v1 (ID, ADN) · congelat (CTO5)                     │
   │  Registre del Xen: quins packs té actius, des de quan, qui ho va dir │
   │  Límits: pressupost total del dia (CTO9), pausa general             │
   │                                                                     │
   │   ENDOLL (contracte pack)   ENDOLL                 ENDOLL           │
   │        │                      │                      │              │
   └────────┼──────────────────────┼──────────────────────┼──────────────┘
            ▼                      ▼                      ▼
     ┌─────────────┐        ┌─────────────┐        ┌─────────────┐
     │ Curiositat  │        │ (pack 2)    │        │ (pack 3)    │
     │ regles+hash │        │ regles+hash │        │ regles+hash │
     │ diari propi │        │ diari propi │        │ diari propi │
     └──────┬──────┘        └──────┬──────┘        └──────┬──────┘
            │ demana dades         │                      │
            ▼                      ▼                      ▼
   PORTS DE DADES (catàleg tancat): Graph · Pages · Writer · (nous, només amb decisió)
            │
   ADAPTADORS: wikidata · wikipedia · fixture · record · none
```

- **Xen (nucli).** Identitat, registre i límits. No sap explorar: només sap quins packs té i quant poden gastar.
- **Endoll.** Un paquet Go petit (`pack/`) amb el contracte: el manifest, la interfície i les proves comunes. És l'únic que coneixen l'amfitrió i els packs.
- **Pack.** Domini pur, com `explore` avui: no fa E/S, no té rellotge, no crida mai cap port. Diu què necessita i decideix amb el que li donen (el mateix patró `Need`/`Step` del [06 §3](06_arquitectura_hexagonal.md#3-per-què-el-domini-no-crida-els-ports-directament)).

## 3. CTO14 · Quina forma té un pack

| Opció | Pros | Contres |
|---|---|---|
| A · **Mòdul de codi Go dins del programa**, amb un endoll comú (manifest + interfície + proves de conformitat). Registre estàtic: la llista de packs es decideix en compilar (`cmd/xen-run`, `lab/…`, `cmd/web`) | Cada superpoder pot tenir la lògica que necessiti. Mateixa disciplina que `explore`: pur, enter, reproduïble. Funciona igual en natiu i en WASM. Res d'executar codi rebut | Afegir un pack vol una versió nova del programa. Només packs propis |
| B · **Pack com a dades**: un motor genèric i cada pack és una taula de regles (JSON) | Sense codi nou per pack. Fàcil de compartir i d'auditar | El motor genèric acaba sent un petit llenguatge de programació. Cada superpoder nou que no hi encaixa obliga a canviar el motor de tots. Serveix per a variants de la curiositat, no per a capacitats diferents |
| C · **Connectors carregats en execució** (per exemple mòduls WASM aïllats, descarregats) | Packs de tercers; expansió sense publicar programa | Executa codi rebut (contra AGENTS.md). Cal llicència, signatura, model d'amenaces i cadena de subministrament. El determinisme depèn de codi que no controlem |
| D · **Sense packs**: anar afegint coses al motor `explore` | Zero feina ara | El motor creix com un bloc. No es pot treure una capacitat sense tocar les altres. La còpia `.9x` no sap separar-les |

**Recomanació: A.** La B es pot fer servir *dins* d'un pack (la curiositat ja té `rules` com a dades) però no com a forma general. La C queda descartada fins que hi hagi llicència i un model d'amenaces aprovat; l'endoll d'A és el mateix que caldria per a C, de manera que no es tanca la porta.

**Condició per revisar.** Si apareix un tercer que vol fer packs, o si cal publicar packs sense publicar el programa, es torna a Albert amb la C i el seu model d'amenaces.

## 4. L'endoll

### 4.1 Manifest

Cada pack declara, en codi i amb hash, què és i què necessita. L'amfitrió el llegeix abans d'activar-lo i el desa al registre del Xen.

| Camp | Què és | Exemple (curiositat) |
|---|---|---|
| `ID` | Nom estable, `^[a-z][a-z0-9_]{1,23}$`. No canvia mai | `curiositat` |
| `Contract` | Versió del format del seu diari | `1` (Trajectory v1) |
| `Engine` | Versió del codi | `explore/2` (amb CTO12) |
| `RulesHash` | Hash de la seva taula de regles | el `RulesHash` actual |
| `Ports` | Ports de dades que fa servir, del catàleg tancat | `graph`, `pages`, `writer` |
| `Traits` | Trets de l'ADN que llegeix (índexs 0–8) | 0, 1, 2, 3, 5, 6, 7, 8 |
| `Budget` | Peticions màximes per cicle que demana | `MaxBudget` de `rules` |
| `Kinds` | Tipus d'esdeveniment que pot escriure | `pas`, `troballa`, `torna`, … `ajust`, `restaura` |

### 4.2 Interfície

Paquet `pack/`. Signatures orientatives: el Builder pot ajustar noms si ho justifica, però no el repartiment.

```go
type Identity struct {
    XenID string
    DNA   [9]int // còpia; el pack no la pot canviar
}

type Pack interface {
    Manifest() Manifest
    Start(id Identity) ([]byte, error)                      // diari nou: versió, llavor, regles
    Replay(id Identity, journal []byte, obs Store) (State, error) // reconstrueix i valida, com explore.Replay
    Need(s State) []Request                                 // què necessita i de quin port
    Step(s State, in []Delivery) (State, Decision)          // decideix amb el que li donen
    Failure(s State, port, key, msg string) (State, Decision) // font fallida, sempre diferent de «res»
    OutOfBudget(s State) (State, Decision)
    Feedback(s State, ref int, answer string) (State, Decision)
    Explain(s State, seq int) (Explanation, error)          // motiu i números, de taula fixa
}

type Request     struct { Port string; Keys []string }      // p. ex. {"graph", ["Q…","Q…"]}
type Delivery    struct { Port string; Hash string; Data []byte }
type Decision    struct { Events []byte; Done bool; Err error } // esdeveniments en JSON canònic
type Explanation struct { Reason string; Text string; Factors []Factor; Refs []int }
type Factor      struct { Name string; Value, Weight int }
```

`State` és opac per a l'amfitrió: només el pack el sap llegir. `Data` d'una `Delivery` és l'observació tal com la desa el diari, adreçada pel seu hash, com avui.

### 4.3 Què pot i què no pot fer un pack

| Pot | No pot |
|---|---|
| Llegir l'ADN i l'`XenID` | Canviar l'ADN o la identitat |
| Demanar dades als ports del seu manifest | Obrir xarxa, disc o rellotge, o fer servir un port que no ha declarat |
| Escriure els tipus d'esdeveniment del seu manifest al **seu** diari | Escriure al diari d'un altre pack o al registre del Xen |
| Tenir les seves regles, la seva llavor i la seva experiència (com CTO12 a la curiositat) | Tenir atzar que no surti de la seva llavor registrada |
| Rebre feedback de la persona sobre les seves troballes | Decidir amb IA o amb el text d'un `Writer` |
| Gastar fins al `Budget` declarat per cicle | Gastar el pressupost d'un altre pack |

### 4.4 Regla de dependències

S'afegeix a les cinc regles del [06 §2](06_arquitectura_hexagonal.md#2-regla-de-dependències) i es comprova al mateix `arch_test.go`:

6. **`pack/`** (endoll) només importa la biblioteca estàndard, amb les mateixes prohibicions que `explore/` (sense `net`, `os`, `io/fs`, `time`, `syscall/js`).
7. **`packs/<id>/`** importa `pack/` i el seu domini (la curiositat, `explore/`). No importa cap altre pack, ni `app/`, ni cap adaptador.
8. **`app/`** importa `pack/` i no cap pack concret. Només la composició (`cmd/…`, `lab/…`) sap quins packs existeixen.

### 4.5 L'amfitrió (bucle de `app`)

`app.ExecutarCicle` passa a ser genèric:

1. Llegeix el registre del Xen i obté els packs actius, **en l'ordre en què es van activar**. Aquest ordre és un fet del registre, no depèn de mapes ni del sistema.
2. Per a cada pack: `Replay` del seu diari, i després el mateix bucle d'avui (`Need → port → Step`) fins que el cicle es tanca o s'acaba el **seu** pressupost.
3. Si un port falla, el pack escriu la seva `font_fallida` i els altres continuen.
4. Si un pack retorna un error intern (`Decision.Err`), l'amfitrió no escriu res al seu diari, afegeix al registre un `pausa` amb motiu `error_intern` i continua amb els següents. La persona ho veu i el pot reprendre.
5. Pressupost: el registre té un total per dia (el sostre de [CTO9](03_decisions_proposades.md#cto9)). L'activació d'un pack es refusa si la suma dels `Budget` dels actius el supera. Mai es reparteix el que sobra d'un pack a un altre: així el que fa un pack no depèn de com li ha anat a l'altre.

### 4.6 Lectura entre packs (fora de la v1)

A la v1 un pack **no llegeix** res d'un altre pack. És el que garanteix l'aïllament (prova K2). Un pack com «Retorn» necessitaria llegir les troballes de la curiositat. La porta que queda oberta: el manifest declararia quins tipus d'esdeveniment són **públics** i quins packs en llegeixen, amb referències `(pack, seq)`. Si el pack llegit no hi és, el pack que en depèn queda en repòs. Es proposaria amb el primer pack que ho necessiti, amb una decisió pròpia.

## 5. CTO15 · On s'escriu el que fa cada pack

| Opció | Pros | Contres |
|---|---|---|
| A · **Un diari per pack** + un **registre del Xen** petit (activacions, pauses, retirades) | La Trajectory v1 d'avui **és** el diari del pack curiositat, sense migrar res. Cada pack es verifica sol. Treure o desconèixer un pack no toca els altres. Encaixa amb blocs separats al `.9x` | No hi ha una sola línia de temps: `xen-run show` les ha d'ordenar per (dia, cicle, ordre d'activació). Les referències entre packs, quan n'hi hagi, són `(pack, seq)` |
| B · **Un sol diari compartit** amb esdeveniments etiquetats per pack | Una sola línia de temps i referències simples | Cal un contracte nou i migrar la Trajectory v1. Afegir un pack canvia la numeració (`seq`) dels esdeveniments dels altres, i per tant els seus diaris deixen de ser idèntics. Un error d'un pack pot fer invàlid tot el diari. Sense tots els packs no es pot verificar res |
| C · **Cada pack com un Xen a part** que comparteix l'ADN | Aïllament total | Ja no és un Xen amb superpoders, són diversos Xens. Duplica identitat i còpia |

**Recomanació: A.**

### 5.1 Registre del Xen

Contracte nou i petit, `XenRegister` v1, JSON canònic, `DisallowUnknownFields`, només d'afegir:

```go
type Register struct {
    Version int        // 1
    XenID   string
    Budget  int        // peticions totals per dia (CTO9)
    Events  []RegEvent
}
type RegEvent struct {
    Seq, Day  int
    Kind      string   // activa | pausa | represa | retira
    Pack      string   // ID del manifest
    Contract  int      // de l'activació (copiats del manifest)
    Engine    string
    RulesHash string
    By        string   // person | migracio | amfitrio
    Reason    string   // pausa: persona | error_intern
}
```

- **Activa**: la decideix la persona (`By = person`). Durant proves, Albert per CLI (`xen-run pack activa curiositat`).
- **Retira**: el pack deixa de córrer; el seu diari es conserva i viatja al `.9x`. Esborrar-lo de debò és el disseny d'oblit pendent ([02 §4](02_motor_exploracio.md#4-model-de-dades-de-la-trajectòria)), no aquest.
- **Canvi de versió d'un pack.** Un diari es reprodueix sempre amb el `RulesHash` amb què es va escriure (com ja preveu CTO12). Un pack nou que no sap llegir un diari antic falla amb error de versió i queda en repòs; no es reprodueix a mitges.

### 5.2 Llavor de cada pack

- La curiositat conserva la seva `Seed` (la de la Trajectory v1). No canvia res.
- Un pack nou rep `Seed = 8 primers bytes de SHA-256(XenID + "/" + ID)`, calculada una sola vegada en `Start` i desada al seu diari, igual que avui. Dos packs del mateix Xen no comparteixen atzar.

## 6. Explicable

Requisit de l'endoll, no recomanació: **cada esdeveniment que escriu un pack s'ha de poder explicar** amb `Explain`.

- `Reason` és un codi d'una taula fixa del pack (com els `Reason` d'`explore`), i `Text` surt d'aquella taula, sense IA.
- `Factors` és el desglossament enter (com `Score`). Si el pack té experiència pròpia, hi surt d'on ve cada pes (com a [09 §3.3](09_evolucio_propia.md#33-explicació-al-desglossament)).
- `Refs` apunta als esdeveniments que justifiquen la decisió.
- `xen-run show` mostra la línia de temps de tots els packs, amb el nom del pack davant de cada línia: `[curiositat] pas 42 · Q… → Q… (P361, forma part de)`. És CLI, no UI (D13).
- `xen-run show --registre` mostra quins packs té el Xen, des de quan, qui els va activar i quant poden gastar.

Les proves de conformitat (§10) fallen si algun esdeveniment no té explicació o té un motiu que no és a la taula.

## 7. Determinisme

- Un pack és una funció pura del seu diari, les seves observacions, l'ADN i la seva llavor. Tot enter.
- L'amfitrió no introdueix res nou: l'ordre dels packs és el del registre, el dia el dona el `Clock` com avui, i el pressupost és per pack.
- `xen-run verify` reprodueix el registre i cada diari per separat i compara byte a byte. Un pack desconegut surt com a «no verificable en aquest equip», no com a error del Xen.

## 8. Ports de dades

El catàleg és **tancat** i el fixa el CTO: avui `Graph`, `Pages` i `Writer` ([06 §4](06_arquitectura_hexagonal.md#4-ports-de-sortida)). `Clock`, `Journal` i `Archive` són de l'amfitrió; cap pack els veu. Un port nou (per exemple `Feed` per a arXiv) és una decisió del CTO amb aprovació d'Albert i model d'amenaces actualitzat, perquè canvia la connectivitat (AGENTS.md). Un pack no pot portar el seu propi port.

## 9. CTO16 · Els packs a la còpia `.9x`

El format `.9x` v2 és pendent (CTO4, segona part). Aquesta decisió **no el tria**: diu què ha de complir perquè els packs hi càpiguen.

| Opció | Pros | Contres |
|---|---|---|
| A · **Un bloc per pack** dins del `.9x` v2, amb nom (`pack/curiositat/diari`, `pack/curiositat/obs`), més `life` i `registre`. La llista de packs va **dins** de la part xifrada. Un pack desconegut es guarda intacte i es torna a exportar idèntic. Còpia lleugera per pack (sense observacions) | Portable entre equips amb packs diferents sense perdre res. Ningú veu quins packs té un Xen sense la contrasenya. Treure un pack no obliga a refer la còpia | Format més ric. Un pack desconegut no es pot verificar fins que hi és |
| B · **Un sol bloc** amb tot | Format simple | Tot o res: un pack desconegut fa que la còpia no s'obri o que es perdi |
| C · Exportar **només els packs que el programa coneix** | Simple | Perd dades en silenci. Contradiu la promesa de portabilitat |

**Recomanació: A.** Si Albert decideix el `.9x` v2 abans que aquesta proposta, n'hi ha prou que els blocs tinguin **nom** (avui seria només `life`, `trajectoria` i `obs`): costa zero i evita un `9X03` més endavant. Xifrat igual que el v1 (AES-256-GCM, PBKDF2-SHA-256 600.000). `9X01` es continua llegint.

## 10. La curiositat com a primer pack

Sense canvi de comportament:

- `explore/` no es mou. Es crea `packs/curiositat/`, que embolcalla `explore` i compleix l'endoll.
- La Trajectory (v1, o amb `rules` v2 si s'aplica la CTO12) és el diari del pack, amb el contracte que quedi congelat abans del primer cicle real (CTO13, proposada a la PR 22). L'endoll no hi afegeix cap camp. No es reescriu cap diari.
- Un Xen que només té una Trajectory (com el de l'sprint) s'obre com un Xen amb el pack curiositat actiu des de l'inici. En la primera escriptura, l'amfitrió afegeix al registre un `activa` amb `By = migracio`. Es veu i es pot verificar.
- L'experiència de CTO12 és **de la curiositat**. No hi ha experiència compartida entre packs a la v1.

## 11. Proves

**Proves de conformitat** (`pack/packtest`): una bateria que tot pack ha de passar per entrar al programa.

| Prova | Criteri |
|---|---|
| Puresa | Imports dins de la regla 7 (`arch_test.go`) |
| Determinisme | Mateix diari + observacions + llavor ⇒ mateix resultat byte a byte, en natiu i en WASM |
| Contracte | Diari amb camps desconeguts o versions que no toquen ⇒ error, no reproducció a mitges. Fuzz de `Replay` sense pànics |
| Explicació | Cada esdeveniment té `Explain` amb motiu de la taula |
| Pressupost | Mai declara més peticions que el seu `Budget` |
| Errors honestos | Una font fallida queda diferent de «res trobat» |

**Proves de l'arquitectura** al Lab, amb un pack de prova `eco` (sintètic, només a `testdata`, no és producte: demana dades del fixture, gasta pressupost i escriu esdeveniments):

| Prova | Criteri |
|---|---|
| **K1 · Equivalència** | La curiositat per l'endoll i `explore` directe donen diaris idèntics byte a byte, `Seed` 1–30, fixture sintètic i bessons de CTO12 |
| **K2 · Aïllament** | Curiositat + `eco` ⇒ el diari de la curiositat és idèntic al de la curiositat sola. Amb `eco` forçat a error intern, igual, i `eco` queda en pausa amb el motiu al registre |
| **K3 · Pressupost** | La suma mai supera el total del dia. Una activació que el superaria es refusa |
| **K4 · Portabilitat** | Un `.9x` amb curiositat + `eco`, obert per un programa sense `eco`: Life i curiositat es verifiquen; `eco` surt com a no verificable; en tornar a exportar, el bloc d'`eco` és idèntic. Reobert amb `eco`, tot es verifica |
| **K5 · Migració** | El diari real de l'sprint s'obre com a pack curiositat, es verifica i no es reescriu res |
| **K6 · Retirar** | Retirar `eco` no canvia cap byte del diari de la curiositat i el d'`eco` es conserva |

Totes són proves de capacitat (T) sobre dades sintètiques i s'etiqueten així. No diuen res del valor per a persones (V).

## 12. Encaix al calendari

Res d'això entra a l'sprint. L'endoll toca `app/`, que és el que fa córrer el Xen dels 7 dies, i no s'ha de canviar el programa a mitja execució. Per tant, **comença quan acabi l'execució de 7 dies transcorreguts (dia 12)**.

| Increment | Què | Proves | Depèn de |
|---|---|---|---|
| PK1 · Endoll i curiositat com a pack | `pack/`, `pack/packtest`, `packs/curiositat`, `app` genèric, regles 6–8 a `arch_test.go`. Sense canvi de comportament | K1, K5, conformitat | CTO14 |
| PK2 · Registre del Xen i diversos packs | `XenRegister` v1, activar/pausar/retirar per CLI, pressupost per pack, pack de prova `eco` | K2, K3, K6 | PK1, CTO15 |
| PK3 · Packs al `.9x` | Blocs amb nom, pack desconegut conservat, verificació per pack | K4 | PK2, CTO16 i `.9x` v2 (CTO4) |

Amb les decisions preses, l'encàrrec per al Builder (PK1) es prepara abans del dia 12, amb criteris d'acceptació com els anteriors.

## 13. Fora d'aquesta proposta

Qualsevol pack concret que no sigui la curiositat; lectura entre packs (§4.6); packs de tercers o descarregats; ports nous; IA; experiència compartida entre packs; interacció entre Xens; com es diuen o es mostren els superpoders a la persona (marca i UX); oblit i esborrat; i el format `.9x` v2 en si (CTO4).
