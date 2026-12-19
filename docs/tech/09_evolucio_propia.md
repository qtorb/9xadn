# 09 · Evolució pròpia del Xen

19/12/2026 · CTO (Claude) · Estat: **aprovat per Albert el 19/12/2026** tal com està ([CTO12](03_decisions_proposades.md#cto12) al [registre](../brand/03_Registre_decisions.md)). Encàrrec per al Builder: [10](10_encarrec_builder_03.md).

## 0. En poques paraules

Avui el Xen canvia de camí per dues coses: el que ja ha vist (memòria del recorregut) i el que la persona li respon (feedback, [02 §3.5](02_motor_exploracio.md#35-feedback)). L'ADN no es mou.

Proposo que el Xen tingui, a més, una **experiència pròpia**: dues tendències petites que es mouen soles segons com li han anat els cicles i que retoquen tres valors del motor dins de marges fixos.

- **Obertura.** Si fa dies que no troba res, o troba sempre el mateix tipus de cosa, s'obre: valora més el que és nou i s'aferra menys a l'àncora. Si les troballes se li escapen massa lluny de la curiositat, es tanca una mica.
- **Tenacitat.** Si topa sovint amb atzucacs (ha de tornar enrere fins al límit), accepta passos una mica més febles abans de rendir-se.

L'ADN no canvia: és la identitat i la predisposició. L'experiència és una capa a sobre que es calcula del diari, s'hi apunta cada canvi amb el seu motiu, té sostre, torna sola cap a zero quan les coses van bé i es pot desfer. Sense IA, sense xarxa nova i sense UI.

## 1. Senyals

Criteri per acceptar un senyal: ha de ser **experiència del Xen amb el món**, ha d'estar ja al diari (per tant, reproduïble) i no pot dependre de la màquina, de la xarxa ni de l'atenció de la persona.

### 1.1 Senyals que sí

| Senyal | Com es detecta (tot surt del diari) | Què vol dir |
|---|---|---|
| **Sequera** | El cicle es tanca amb `sense_troballa` (qualsevol motiu excepte `pressupost`) | No ha trobat res que valgui la pena amb el seu criteri actual |
| **Zona repetida** | El cicle es tanca amb `troballa` i les classes directes de la troballa tenen `jaccard ≥ 50` amb les d'alguna de les 5 troballes anteriors | Està donant voltes al mateix racó |
| **Troballa llunyana** | El cicle es tanca amb `troballa` i el seu `Rel` (relació amb l'àncora) és `< RelacióMin + 10` | Ha trobat, però gairebé fora de la curiositat |
| **Atzucac** | Durant el cicle, el nombre de `torna` arriba a `TornadesMax` | El camí es tanca sovint; és massa exigent amb els passos |

### 1.2 Senyals que no, i per què

| Senyal | Per què no |
|---|---|
| `font_fallida` | Depèn de la xarxa i de si l'ordinador està encès, no del món. Un tall de connexió faria el Xen més tímid. El cicle amb `font_fallida` és **neutre**: no compta ni com a senyal ni com a cicle de repòs |
| `sense_troballa` per `pressupost` | És un límit de càrrega (CTO9), no un resultat de l'exploració. Neutre |
| Troballes guardades (`guarda`) i la resta de respostes | Ja són feedback de la persona i tenen el seu canal (preferència, `w_pref`). Comptar-les aquí les comptaria dues vegades i barrejaria «el que la persona vol» amb «el que el Xen ha viscut» |
| Troballes ignorades (sense resposta) | El silenci depèn de l'atenció de la persona, no de l'experiència del Xen. Penalitzar-lo empenyeria el Xen a agradar, no a explorar millor |
| Hora real, cicles recuperats, retard, peticions consumides | Infraestructura. Dos ordinadors diferents donarien Xens diferents |
| Empats i desempat | És atzar registrat, no experiència |
| Rebutjos de la porta de qualitat (hubs, llistes) | Descriuen l'estructura del graf, no el resultat del Xen; ja els tracta `w_hub`. Candidat per a una versió posterior si el Lab ho justifica |
| Text de la curiositat o contingut de Wikipedia | Sense IA (D11) i no és criteri estructural |

## 2. Què canvia

### 2.1 Opcions

| Opció | Pros | Contres |
|---|---|---|
| A · **L'ADN deriva** amb l'experiència | Un sol lloc. «El caràcter li canvia» és fàcil de dir | L'ADN és la identitat del Life v1, que és congelat (CTO5), i la PWA el mostraria canviat. Un tret mou molts paràmetres alhora (Curiositat mou `w_nov` i `w_rep`). Es perd la predisposició de partida que fa servir l'experiment E3. Desfer-ho és confús |
| B · **Pesos de `rules` propis de cada Xen** | Directe: es toca el número que importa | `rules` és la taula global i versionada del CTO (CTO11): si cada Xen en té una, el `RulesHash` deixa de voler dir res i el calibratge amb àncores reservades no serveix |
| C · **Perfil d'experiència nou** (dues tendències enteres) que es calcula del diari i retoca uns quants paràmetres derivats de l'ADN, dins de marges fixats a `rules` | ADN i `rules` intactes. La regla d'evolució és la mateixa per a tots els Xens i té hash. Fàcil d'explicar i de desfer. Es reconstrueix al `Replay` com tota la resta | Un concepte nou al domini. Versió nova de `rules` (v2) i d'esdeveniments al contracte |
| D · **Sense evolució** (com ara) | Zero cost | No respon al que demana Albert. Queda com a **control** al Lab |

**Recomanació: C.** Opció D com a control del Lab.

### 2.2 El perfil d'experiència (opció C)

Dues tendències enteres, que són part de l'`State` i **no** es desen com a estat: es recalculen sempre del diari.

| Tendència | Rang | Puja amb | Baixa amb | Què retoca |
|---|---|---|---|---|
| **Obertura** `O` | `−Cap … +Cap` | Sequera, zona repetida | Troballa llunyana | `w_nov + 3·O` i `w_rel − 3·O` |
| **Tenacitat** `T` | `0 … +Cap` | Atzucac | (només repòs) | `LlindarPas − 2·T` |

Cada valor retocat es limita al **rang de la seva fórmula de l'ADN** a [02 §3.6](02_motor_exploracio.md#36-correspondència-adn--pesos-i-llindars): `w_nov` i `w_rel` dins de 20–80, `LlindarPas` dins de 10–30. La porta de qualitat, `LlindarTroballa`, `NovetatMin`, `RelacióMin`, `PassosMax`, `TornadesMax` i el pressupost **no** es toquen mai. Per tant, l'experiència pot canviar cap on mira el Xen, però no el que accepta com a troballa ni quant consumeix.

### 2.3 Ritme i límits

Tots els valors van a `rules` v2 i surten de l'ADN, com la resta:

| Paràmetre | Fórmula | Rang | Què vol dir |
|---|---|---|---|
| `Cap` | `2 + 4·Pla/100` | 2–6 | Com més plàstic, més lluny pot portar-lo l'experiència. Amb ADN 50: 4 |
| `Repòs` | `1 + Con/25` | 1–5 | Cicles seguits sense senyal en una tendència perquè torni 1 pas cap a 0. Com més conservador, més li dura l'experiència |
| Pas per cicle | `±1` | fix | Cada tendència es mou com a molt una unitat per cicle (si dos senyals s'oposen al mateix cicle, s'anul·len) |
| Unitat de pes | `3` (`w_nov`, `w_rel`), `2` (`LlindarPas`) | fix | |

Què garanteix:

- **No es dispara.** Com a màxim es mou ±18 punts de pes (Plasticitat 100) en 6 cicles com a mínim. Amb ADN 50, ±12 en 4 cicles.
- **Torna sola.** Quan el Xen troba coses noves dins de la curiositat (cap senyal), cada tendència tornarà a 0 en `Cap · Repòs` cicles com a molt.
- **No inverteix la predisposició de referència.** Aprofundir passa com a màxim de `w_rel 74 / w_nov 32` a `56 / 50`; Desviar-se, de `32 / 74` a `50 / 56`. Els dos Xens de l'E3 continuen sent qui són.
- **No toca la identitat.** L'ADN, la llavor i `rules` són els mateixos el primer dia i el dia 365.

## 3. Determinisme, `verify` i explicació

### 3.1 Contracte

- `rules` v2 = v1 + bloc `Experiencia` (senyals, fórmules de la secció 2.3). `RulesHash` nou. `EngineVersion = "explore/2"`.
- El motor ha de continuar llegint diaris de `rules` v1 **sense** experiència: la regla es tria pel `RulesHash` del diari, no per la versió del codi. Un diari v2 obert per un motor que només coneix v1 falla amb error de versió, no es reprodueix a mitges.
- Esdeveniment nou **`ajust`**, que el domini emet en tancar un cicle si alguna tendència es mou:

```go
// Event, camps nous (buits en la resta de tipus)
Axis   string // "obertura" | "tenacitat"
Delta  int    // −1 | +1
Signal string // "sequera" | "zona_repetida" | "troballa_llunyana" | "atzucac" | "repos"
Value  int    // valor de la tendència després de l'ajust
Ref    int    // seq de l'esdeveniment que és el senyal (troballa, sense_troballa o darrer torna)
```

- Esdeveniment nou **`restaura`** (secció 4), l'únic que no emet el motor.

### 3.2 Reproducció i `verify`

- `Replay` recalcula les tendències des de zero amb els esdeveniments i les observacions, i **comprova** que cada `ajust` del diari coincideix amb el que toca (mateix eix, delta, senyal, valor i `Ref`). Si no coincideix, el diari és invàlid, igual que avui un `Score` mal sumat.
- `checkScore` ja comprova que els pesos del desglossament són els de l'ADN. Passa a comprovar que són els de **ADN + experiència vigent en aquell cicle**. Un pes retocat a mà falla.
- Les tendències s'apliquen en **obrir** el cicle següent i no canvien dins d'un cicle. Així cada cicle té uns pesos únics i el desglossament no varia a mig camí.
- Tot és enter i no hi ha cap rellotge ni atzar nou: dos ordinadors amb el mateix diari i les mateixes observacions donen el mateix byte a byte. `xen-run verify` no canvia d'ús; només valida més coses.

### 3.3 Explicació al desglossament

`xen-run show` (CLI, no UI) afegeix a cada pas el detall dels pesos retocats i el motiu, tret del diari:

```
pas 42 · Q… → Q… (P361, forma part de)
  w_nov 56 = ADN 50 + experiència +6
    obertura +2: cicle 3 sense troballa (seq 31), cicle 5 zona repetida (seq 40)
  w_rel 44 = ADN 50 − 6 (mateix motiu)
```

I a cada `ajust`: «obertura +1 perquè el cicle 5 ha trobat una cosa massa semblant a la troballa del cicle 2». La frase surt d'una taula fixa per senyal, sense IA.

## 4. Veure i desfer, i còpia `.9x`

- **Veure.** `xen-run show --experiencia` llista el valor actual de cada tendència, l'historial d'`ajust` i quins pesos queden retocats. Res de PWA (D13).
- **Desfer.** `xen-run experiencia restaura --cicle N` afegeix un esdeveniment `restaura` que torna les tendències al valor que tenien en tancar el cicle `N` (`--cicle 0` = experiència a zero). No esborra res: el diari continua sent només d'afegir, el `restaura` es veu i es pot desfer amb un altre `restaura`. A partir d'aquí l'experiència torna a acumular-se normalment. No és configuració: no deixa triar valors, només tornar a un punt on el Xen ja va ser.
- **Exportar.** No cal cap bloc nou al `.9x` v2 (encara pendent de CTO4): `ajust` i `restaura` són esdeveniments del diari i viatgen amb ell. En importar en un altre equip, `Replay` recalcula l'experiència i comprova que coincideix. Amb una còpia **lleugera** (sense observacions) els `ajust` es conserven però el senyal «zona repetida» no es pot verificar, com ja passa amb la resta de la reproducció en aquesta modalitat. El `.9x` v1 (`9X01`, només Life) no es veu afectat.

## 5. Prova al Xen Lab: bessons

Objectiu: demostrar que dos Xens **idèntics** (mateix ADN, mateixa llavor, mateixa `rules` v2, mateixa àncora) divergeixen **només** perquè han viscut coses diferents, i que sense evolució la divergència és menor.

**Fixture.** `testdata/graph/twins-v1.json`, sintètic i etiquetat: el graf sintètic actual amb dues regions noves de la mateixa mida, R i S, i una variant `twins-v1-erm.json` on la regió R és **erma** (els nodes no tenen article ni descripció, per tant no poden ser troballa).

**Protocol** (per a cada `Seed` 1–30, ADN Equilibrada):

1. **Fase 1, cicles 1–20.** El bessó A explora la regió R al món normal; el bessó B, la mateixa àncora al món erm. Experiències diferents: B acumula sequeres.
2. **Fase 2, cicles 21–40.** Els dos reben la mateixa àncora nova a la regió S, que cap dels dos ha visitat, **al mateix món** normal.
3. Es repeteix tot amb `rules` v2-control: idèntica però amb el bloc `Experiencia` desactivat (un altre hash). És l'opció D.

| Prova | Criteri |
|---|---|
| **E1 · Sense experiència diferent, sense divergència** | Dos bessons amb el mateix món a les dues fases ⇒ diaris idèntics byte a byte (evolució activada). Demostra que no hi ha cap atzar ni estat amagat |
| **E2 · Divergència per experiència** | A la fase 2, Jaccard d'entitats visitades A–B: mitjana amb evolució ≤ mitjana del control − 0,15, i menor que el control en ≥ 25 de 30 llavors. A més, `O` de B > `O` de A en començar la fase 2 en ≥ 25 de 30 |
| **E3 · Tot s'explica** | Cada pes diferent de l'ADN a la fase 2 té una cadena d'`ajust` amb `Ref` a esdeveniments de la fase 1 |
| **E4 · Fitat i homeostàtic** | 10.000 cicles al món erm: cap tendència supera `Cap`, cap pes surt del rang de la fórmula. En tornar al món normal, les tendències tornen a 0 en ≤ `Cap · Repòs` cicles sense senyal |
| **E5 · No espatlla el que ja funciona** | Amb `rules` v2, les proves del [02 §5.2](02_motor_exploracio.md#52-proves) continuen passant: motor contra atzar en ≥ 25 de 30, i la divergència per predisposició (Aprofundir contra Desviar-se) més gran que la dels bessons de la mateixa predisposició |
| **E6 · Desfer** | Amb un `restaura --cicle 0` a l'inici de la fase 2, tots els desglossaments del cicle 21 del bessó B porten exactament els pesos de l'ADN, i `verify` accepta el diari. Amb `restaura --cicle 10`, les tendències valen el que valien en tancar el cicle 10 |

Per què a la fase 2 també divergeix el control: la memòria del recorregut (`Visited`) és diferent. Per això la mesura és la **diferència** entre evolució i control, i la fase 2 va a una regió que cap dels dos ha vist, perquè la memòria pesi el mínim. Els resultats són **sintètics** i s'etiqueten així: demostren capacitat (T), no valor per a persones (V).

## 6. Encaix a l'sprint

Depèn del Lab de graf (B3) i no depèn de cap decisió de xarxa. El canvi al domini és petit (dues tendències, dos esdeveniments, `checkScore`), però toca el contracte i la `rules`, i les proves bessones són noves.

| Opció | Què passa | Què endarrereix |
|---|---|---|
| A · **Increment B3b dins l'sprint**, el dia 4, després de B3 i en paral·lel a B4 | El Xen dels 7 dies ja corre amb experiència (`rules` v2) des del primer cicle real | Aproximadament 1 dia del Builder. B5 i l'inici dels 7 dies transcorreguts passen del dia 4 al dia 5, i el final, del dia 11 al 12. El calibratge de CTO11 ha d'incloure les constants d'experiència, fixades abans de gravar `wd-sample-v1` |
| B · **Després de l'sprint** (B7, dies 8–9) | Cap retard. El Lab demostra l'evolució sobre 365 dies virtuals | El Xen dels 7 dies no evoluciona. Passar-lo a v2 vol començar una trajectòria nova (canviar de `rules` a mig diari no està dissenyat) |
| C · Dins de B5 (runner) | Una PR menys | Barreja dues coses a revisar en la PR més delicada de l'sprint, i la prova bessona no es veuria separada |

**Recomanació: A**, amb una sortida: si E2 o E4 fallen al Lab, B5 comença amb `rules` v2-control (sense experiència) i no s'endarrereix res més. Amb 7 cicles reals l'efecte serà petit (com a molt 4 unitats amb ADN 50), però ja es veurà al diari i al desglossament.

## 7. Fora d'aquesta proposta

Qualsevol IA, qualsevol canvi a la PWA o a la UI, experiència compartida entre Xens, senyals de la persona que no siguin el feedback actual, canviar `rules` a mig diari, i el format `.9x` v2 (CTO4, pendent).
