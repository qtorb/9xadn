# Builder · Encàrrec 01 · Nucli `explore` sobre fixture sintètic

18/12/2026 · 9xADN_Builder1 · Encàrrec: [docs/tech/05](../tech/05_encarrec_builder_01.md) · Disseny: [docs/tech/02](../tech/02_motor_exploracio.md) §2–5.

Decisions aprovades per Albert que s'apliquen a aquest increment: **CTO1** (Wikidata com a graf, Wikipedia com a pàgina) i **CTO5** (`core` v1 congelat i `explore` nou al costat). Numeració per rols (confirmada per Albert el 19/12/2026): les decisions del CTO són CTOn (les antigues D15–D23 del document 03 són CTO1–CTO9) i les del Builder són BUILDERn.

Totes les xifres d'aquest document són **sintètiques**. Demostren capacitat tècnica (T) sobre un graf fet a mà, no valor per a persones (V).

## Què hi ha

| Peça | Fitxer | Paper hexagonal |
|---|---|---|
| Contracte `Trajectory` v1 | `explore/types.go` | Domini |
| Taula de regles v1 i `RulesHash()` | `explore/rules.go` | Domini (dades) |
| Port `Source` i validació d'`Observation` | `explore/source.go` | Port |
| `Cycle` | `explore/engine.go` | Cas d'ús |
| `Parse`, `Replay`, `New` i `Encode` | `explore/replay.go` | Domini |
| Adaptador de fixture | `source/fixture/fixture.go` | Adaptador (fora del nucli) |
| Graf sintètic i el seu generador | `explore/testdata/graph/` | Dades de prova |

El nucli no importa `os`, `net`, `time` ni cap paquet de fora de la biblioteca estàndard (`TestPurity`). Tot el que ve de fora hi entra pel port `Source` o per paràmetres explícits (`day`, `cycle`, `budget`). No hi ha xarxa, UI, IA ni `.9x`, i no s'ha tocat `core/`, `lab/`, `discovery/`, `app.tsx` ni `storage.ts`.

## Decisions dins l'abast

| ID | Decisió | Motiu |
|---|---|---|
| BUILDER1 | L'adaptador de fixture viu a `source/fixture`, no a `explore/` | L'encàrrec permetia totes dues opcions. Així el nucli no conté cap adaptador i les proves l'importen com ho farà qualsevol runner |
| BUILDER2 | Camps nous a `Event`: `Path` (seqs del camí d'una troballa) i `Reason` (regla que tanca el cicle: `passos`, `pressupost`, `sense_candidats` o `condicio_troballa`). `Observation.Sitelinks` és un mapa `cawiki → títol` | El 02 §3.4 demana el camí i el motiu, però el §4 no tenia cap camp on desar-los. Amb un mapa, «té article en una llengua acceptada» es pot comprovar sense haver d'analitzar cap text |
| BUILDER3 | `Score` desa els factors bruts (0–100) i els pesos aplicats, i `Total = Σ factor·pes` | Així A5 comprova la suma i `Parse` comprova que els pesos corresponen a l'ADN. Un diari manipulat es rebutja |
| BUILDER4 | Un cicle acaba en arribar a la primera troballa (`MaxFound = 1`) | És la proposta de la CTO9 (≤ 1 troballa per cicle) i encara no hi ha runner on configurar-ho |
| BUILDER5 | `torna` torna al pare, no a «l'avantpassat amb més candidats no explorats», i el node que es deixa queda vetat (`Dead`) per sempre | Per saber quin avantpassat té més candidats cal tornar a consultar-los, cosa que gasta pressupost. Vetar el node garanteix que la cerca acaba |
| BUILDER6 | La novetat i la memòria cau de les observacions són locals a cada cicle. Entre cicles només es conserva el diari | Si `State` depengués de les observacions, `Parse` no el podria reconstruir sense el magatzem de la CTO4. Com que els cicles són igual de llargs en tots dos casos, A3 es compleix byte a byte |
| BUILDER7 | Relació = classes directes compartides amb l'àncora (sense profunditat 2) | Amb profunditat 2 caldria consultar les classes de les classes, i això gasta pressupost. Es pot afegir com a regla v2 |
| BUILDER8 | La llavor de l'encàrrec és el `XenID`. El desempat fa servir PCG(SHA-256(XenID)[0:8], seq). A les proves, cada llavor *n* genera un UUID v4 fix | Ho diu el 02 §3.3. A A9, la llavor també tria l'àncora dins de la regió A (vegeu els riscos) |
| BUILDER9 · **provisional** (19/12/2026, Albert) | Per ajustar la v1 he passat `RelUnit` de 50 a 34 i `NovPenalty` de 40 a 30 | Amb 50, compartir només la classe genèrica de la regió ja superava el llindar de relació (40). Llavors qualsevol node de la regió era una troballa a distància 2, i A9 donava 19 de 30. Amb 34 cal compartir una classe específica. **Risc de calibratge circular:** he fet el fixture i també he ajustat els valors fins que A9 ha passat, de manera que el 30/30 no demostra res fora d'aquest graf. Els valors no es poden donar per bons fins que es tornin a validar amb dades reals (CTO2) |
| BUILDER10 | El graf «fet a mà» el produeix un generador determinista amb regles escrites a mà (`gen.go`), no cap extracció. Els nodes tenen QID ficticis `Q900000+`. Els únics QID reals que apareixen són els vetats (Q5, Q6256, Q4167410, Q13406463), i només com a referència: el fixture no els serveix | Amb ~300 nodes, editar el fitxer a mà provocaria errors. El CI regenera el fitxer i comprova que és idèntic |
| BUILDER11 | Al CI, el fuzz fa servir `-fuzzminimizetime 50x` | Amb el valor per defecte (60 s), la minimització d'entrades grans deixava `FuzzParse` en ~200 execucions en 5 s. Ara en fa ~375.000 |

## Taula de regles v1

`RulesHash` = `1c02642a9a704355b21c04d7da35d90632fd52bca0713f59311088e5e0740ea6`

Llista blanca de propietats (pes = força 0–100):

| Tipus | Propietats | Pes | Explicació |
|---|---|---|---|
| Taxonomia | P31, P279 | 40 | és un tipus de |
| Composició | P361, P527 | 70 | forma part de |
| Causa | P828, P1542 | 90 | hi porta / ve de |
| Influència | P737 / P135 | 85 / 60 | va influir en |
| Ús | P366, P2283 | 80 | es fa servir per a |
| Persones i obres | P61, P800, P170 / P101 | 75 / 60 | ho va fer |
| Nom | P138 | 65 | porta el nom de |
| Tema | P921 / P1269 | 70 / 60 | tracta de |

- **Hubs vetats per identitat:** Q5, Q6256, Q515, Q577, Q48264, Q11862829.
- **Classes vetades:** desambiguació Q4167410, llista Q13406463, categoria Q4167836, plantilla Q11266439.
- **Porta:** queda fora tot node sense etiqueta en `ca`, `es` o `en`, amb grau d'entrada > 30, que ja és al camí, que s'ha abandonat amb `torna` o que té una propietat fora de la llista.
- **Límits per cicle:** 12 moviments (`pas` + `torna`), sostre dur de 200 consultes i 1 troballa.
- **Pas:** cal `Total ≥ 300`.
- **Troballa:** profunditat ≥ 2, novetat ≥ 40, relació ≥ 30 + prudència/5, i descripció i article en una llengua acceptada.

| Factor (0–100) | Càlcul | Pes a partir de l'ADN |
|---|---|---|
| Relació | 34 per cada classe compartida amb l'àncora | 1 + especialització/10 |
| Novetat | 0 si ja s'ha visitat. Si no, 100 − 30 per cada classe ja vista en el camí del cicle | 1 + curiositat/10 |
| Força | pes de la propietat | 3 |
| Preferència | 0 (feedback encara no es fa servir) | 2 |
| Repetició (resta) | 25 per cada ús anterior del mateix tipus de relació al camí | 1 + (100 − persistència)/20 |
| Generalitat (resta) | grau d'entrada × 100 / 30 | 1 + prudència/10 |

ADN d'E3:

- **Aprofundir:** curiositat 20, especialització 90, la resta 50.
- **Desviar-se:** curiositat 90, especialització 20, la resta 50.

## Resultats (sintètics)

| Criteri | Prova | Resultat |
|---|---|---|
| A2 | `TestDeterminism` | 3 llavors × 5 cicles, idèntic byte a byte |
| A3 | `TestResume` | 3 llavors × 3 ADN: 3 cicles = 1 + `Parse` + 2 |
| A4 | `TestGate` | 1.000 cicles (llavors 1–1.000, àncores i ADN rotatius): 6.084 passos, 694 troballes i cap violació |
| A5 | `TestExplanation` | 200 llavors × 3 cicles: 481 troballes amb el camí reconstruït |
| A6 | `TestSilence` | 30 llavors × 3 ADN a la zona Z: sempre `sense_troballa` |
| A7 | `TestSourceFailure` | Fallada a cada crida *k* del cicle: `font_fallida`, el prefix és idèntic al de l'execució sense fallada i no hi ha `sense_troballa` |
| A8 | `TestBudget` | Pressupostos 1–80 × 2 àncores × 2 cicles: les crides ≤ pressupost, i quan s'esgota surt `sense_troballa/pressupost` |
| A9 | `TestPredisposition` | Desviar-se va més lluny que Aprofundir en 30 de 30 llavors (BFS mitjana ~1,8 contra ~2,9) |
| A10 | `TestReject` | 22 mutacions rebutjades. Exactament 20.000 esdeveniments s'accepten i 20.001 es rebutgen |
| A11 | `FuzzParse`, `FuzzObservation` | 5 s cadascun: ~375.000 i ~396.000 execucions, sense pànic |
| A12 | `TestNoMagicNumbers` | `engine.go` no conté cap número que no sigui 0 o 1 |

Dada per a la CTO9: en 900 cicles amb pressupost 200, les consultes per cicle tenen mediana 19, p90 52 i màxim 59. Cap cicle no supera les 60 que proposa la D23. Són dades sintètiques i un graf real pot ser més dens.

## Riscos i límits

- **BUILDER9 (provisional):** `RelUnit` 34 i `NovPenalty` 30 estan calibrats sobre un fixture sintètic que he fet jo mateix, i A9 és circular: valida els valors amb el mateix graf amb què els he ajustat. No és l'experiment E3. Abans de la primera execució amb dades reals cal recalibrar-los o confirmar-los, i si canvien, el `RulesHash` canvia i els diaris v1 deixen de ser vàlids.
- **Llavors:** amb una àncora fixa gairebé no hi ha empats, i les 30 llavors donen el mateix recorregut. Per això, a A9 la llavor també tria l'àncora.
- **Mida del diari:** `Obs` desa el hash de totes les observacions avaluades a cada pas. Un any de cicles hauria de cabre en 4 MB, però no ho he mesurat amb dades reals.
- **govulncheck** no s'ha pogut executar en local, perquè la xarxa de l'entorn bloqueja `vuln.go.dev`. Ha passat al CI de la PR 16.
- No hi ha ni xarxa, ni runner, ni Lab, ni WASM, ni feedback actiu. És el que diu l'encàrrec.
