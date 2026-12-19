# 22 · Encàrrecs 09 (B4, Wikidata real) i 10 (B5, runner al VPS)

19/12/2026 · CTO (Claude) · Estat: **aprovat**. Albert va aprovar les CTO33–CTO38 i els encàrrecs 09 i 10 el 19/12/2026, tal com són aquí. Venen després de l'encàrrec 08 ([PR 42](https://github.com/qtorb/9xadn/pull/42), a `main`) i porten el Xen al **primer dia real, el dia 6**, amb regles v2 (fila DIA6-v2).

**Primer cop amb xarxa real (CTO2).** Només `www.wikidata.org` i `*.wikipedia.org`, només des del VPS, i només amb el `User-Agent` amb https://qtorb.com.

## 0. Resum per a Albert

- **Què falta per al dia 6:** que el Xen llegeixi Wikidata de veritat (B4) i que corri sol cada dia al VPS (B5). Després es congela el format del diari (CTO13) i es fa el primer cicle.
- **Dos encàrrecs en paral·lel.** El 09 (B4) toca el motor i la xarxa. El 10 (B5) toca el runner i la màquina, i no depèn de la xarxa fins al final. El 10 es fusiona després del 09.
- **Per què hi ha sis decisions.** En preparar B4 he trobat tres coses que el motor no pot fer amb Wikidata tal com és avui:
  - preguntar qui apunta a cada candidat costaria una petició per candidat (CTO33 i CTO34);
  - el que respons a una troballa (`per_aqui_no`…) encara no canvia res (CTO35).

  Totes tres toquen les regles, i les regles s'han de tancar abans de congelar el diari. Les altres tres decisions (CTO36–CTO38) fan el pla més curt perquè el dia 6 es mantingui.
- **Recomanació:** aprovar les sis tal com estan. Cap d'elles canvia el que s'ha validat als mons sintètics, i el Builder ho ha de demostrar (§3, criteri G2).

## 1. Decisions

<a id="cto33"></a>
### CTO33 · Contracte `Graph`: llegir o expandir

**Problema.** Ara `Observe` demana els entrants (`In`) de **totes** les entitats. Amb Wikidata, això vol dir una cerca per entitat: un lot de 50 candidats costaria 51 peticions, i el pressupost és de 60 per cicle. Era el pendent de la [revisió de la BUILDER14](08_revisio_builder_12_18.md).

| Opció | Pros | Contres |
|---|---|---|
| A · **Dues menes de petició.** `Observe(ctx, read []string, expand string)`: les de `read` venen sense `In`; només la de `expand` (com a molt una per crida) porta `In` i `InDegree` | `CallMax = 2` passa a ser cert (un lot de lectura i una cerca). Un pas costa unes 2–3 peticions, i 12 passos caben en 60 | Canvia el port, els adaptadors i `Need`. Una entitat pot tenir dues observacions (llegida i, després, expandida) |
| B · Mantenir-ho i limitar els candidats a 2–3 per pas | Cap canvi de contracte | El motor deixaria de triar amb criteri: veuria només una part del que hi ha |

**Recomanació: A.** `Need` diu quina entitat cal expandir (l'àncora o el node on és el camí) i quines només cal llegir. L'observació expandida substitueix la llegida a `Known`. Les dues queden al diari, i la reproducció no torna a demanar res.

<a id="cto34"></a>
### CTO34 · Com es mesura un «hub» entre els candidats

**Problema.** La porta (`CapGrau`) i la penalització `Hub` fan servir l'`InDegree` de cada candidat. Amb la CTO33, el candidat només es llegeix, i l'`InDegree` només se sap del node expandit.

| Opció | Pros | Contres |
|---|---|---|
| A · Una cerca per candidat | Mesura exacta | Inviable: és el mateix cost que la CTO33 vol evitar |
| B · **Nombre de Viquipèdies** on té article (`Wikis`, tots els `sitelinks`). Surt de la mateixa lectura i no costa cap petició | Determinista, a cost zero i guardat a l'observació. Mesura el que volem evitar: el que és massa genèric o massa conegut | És una aproximació. El límit (`WikisCap`) s'ha de fixar sense haver vist dades reals |
| C · Penalitzar només amb la llista fixa de hubs | Res a fer | Perdem la penalització gradual. Els hubs que no són a la llista passen |

**Recomanació: B**, amb `WikisCap = 250`: un candidat amb article a més de 250 Viquipèdies no passa la porta (és el nivell de país o de persona molt famosa), i per sota es penalitza en proporció. **Mons sintètics:** l'adaptador de fixture dona `Wikis = InDegree·250/5000`, amb divisió entera. Així la porta i la penalització donen el mateix que avui (tots els nodes sintètics tenen grau ≤ 7 o ≥ 7.000). L'`InDegree` continua al node expandit, però ja no puntua.

<a id="cto35"></a>
### CTO35 · El feedback canvia el camí

**Problema.** El terme `Pref` de la puntuació és sempre 0: cap resposta de la persona canvia res. El criteri 5 de l'sprint («després d'un `per_aqui_no`, aquell tipus de relació baixa») no es pot complir, i després de congelar el diari ja no es podrà afegir.

| Opció | Pros | Contres |
|---|---|---|
| A · **Preferència per grup de relació, amb oblit diari.** Es fixa la fórmula de sota | Compleix el 02 §3.5 i el criteri 5. Es reconstrueix del diari i surt al desglossament | Una regla nova. Encara no la tenen les proves dels bessons |
| B · Deixar-ho per després dels 7 dies | Res a fer ara | Els 7 dies no tindrien adaptació. Després caldria un diari v2 i migrar-lo |

**Recomanació: A**, amb aquesta fórmula (enters, `Scale` = 1000):

- Cada troballa té el grup de la propietat de l'últim pas que hi va portar.
- `segueix`: +250 al grup. `guarda`: +125. `per_aqui_no`: −250. `ja_ho_sabia`: res a la preferència (la troballa ja compta a la novetat, CTO19).
- Cada grup queda entre −1000 i +1000.
- **Oblit:** a cada cicle d'un dia nou, cada grup s'acosta a 0 en `25·Oblit` (`Oblit = (100 − Con)/25`; amb l'ADN 50, 50 per dia: un `per_aqui_no` dura 5 dies).
- `Pref` del candidat = el valor del grup de la seva propietat. Pesa amb `w_pref` (10–50), que ja és a les regles.
- **Sense cap feedback, `Pref = 0` i tot dona el mateix que avui.**

Les CTO33–CTO35 canvien les regles: una sola revisió nova per a v1, v2 i v2-control, amb hashos nous. No hi ha cap diari real que es perdi.

<a id="cto36"></a>
### CTO36 · Comprovació amb dades reals abans del dia 6 (substitueix la CTO11 per a aquest sprint)

**Problema.** La CTO11 (calibrar amb 3 àncores reals i validar amb 2 de reservades) no està decidida, i calibrar vol dir tornar a canviar les regles, cosa que no hi cap abans del dia 6.

| Opció | Pros | Contres |
|---|---|---|
| A · CTO11 tal com és | Calibratge honest | Un dia més com a mínim. Pot obligar a una altra revisió de regles |
| B · **Mesurar sense calibrar.** Es grava un tros real de Wikidata al voltant de 5 àncores fixades aquí, una sola vegada, i s'hi passa T (motor contra atzar, 30 llavors per àncora) amb les regles tancades. És informatiu, i té una alarma | No toca les regles. Diu si el motor funciona amb dades reals abans del dia 6 | Si surt malament, l'únic que podem fer és avisar-te. Ajustar seria per a després dels 7 dies |
| C · No mesurar res | El més ràpid | Arribem al dia 6 sense saber si funciona fora dels mons sintètics |

**Recomanació: B.** Àncores, fixades abans de gravar res (el Builder comprova l'etiqueta anglesa; si no coincideix, para i ho reporta, i no la substitueix):

| QID | Etiqueta (en) | Mena |
|---|---|---|
| Q90 | Paris | lloc |
| Q7186 | Marie Curie | persona |
| Q12418 | Mona Lisa | obra |
| Q7378 | elephant | animal |
| Q2736 | association football | activitat |

**Alarma:** si el motor no supera l'atzar en troballes en almenys 3 de les 5 àncores (amb el criteri de 25 de 30 llavors per àncora), te'l porto abans del dia 6, i tu decideixes si es comença igualment.

<a id="cto37"></a>
### CTO37 · Una entitat llegida no es torna a llegir durant els 7 dies

La BUILDER15 es va aprovar «fins a B4». Recomano mantenir-la durant tota l'execució dels 7 dies, sense refrescar res. En una setmana, els canvis a Wikidata no importen, i refrescar faria més cars els cicles i més difícils les reproduccions. La política de refresc es decideix després dels 7 dies.

<a id="cto38"></a>
### CTO38 · Dies perduts en lloc de cicles recuperats

El [14 §4.2](14_vps_desplegament.md#4-què-ha-dafegir-b5-encàrrec-del-runner) demanava marcar al diari els «cicles recuperats». Recomano no fer-ne:

- Mai hi ha més d'un cicle per dia UTC (BUILDER24).
- Si el temporitzador s'endarrereix però corre el mateix dia, és un cicle normal.
- Si un dia no hi ha cicle, aquell dia es perd. L'informe ho diu, i l'execució s'allarga un dia per tenir-ne 7.

No cal cap camp nou al diari abans de congelar-lo, i el criteri 1 de l'sprint (7 dies amb cicle, cap de duplicat) es compleix igual.

**Fora d'aquest sprint:** la CTO6 (buscar l'entitat a partir del text). Albert dona el QID de la seva curiositat a `xen-run anchor`, com ara. La pàgina de Viquipèdia (port `Pages`) tampoc és necessària per al dia 6.

## 2. Encàrrec 09 · B4 · Wikidata real

**Dins:**

1. **CTO33.** `Need` distingeix `read` i `expand`. Nou contracte de `Graph`. `Step` accepta l'observació expandida d'una entitat ja llegida.
2. **CTO34.** Camp `Wikis` a `Observation` (nombre total de `sitelinks`, amb un màxim validat), porta i `Hub` amb `WikisCap = 250`. L'adaptador de fixture el deriva de l'`InDegree` com diu la CTO34.
3. **CTO35.** Preferència per grup reconstruïda al `Replay`, oblit diari, `Pref` al desglossament. Prova al Lab (criteri d'adaptació del 02 §5.2): amb `per_aqui_no` sintètic sobre un grup, la seva freqüència baixa als cicles següents en ≥ 25 de 30 llavors; sense feedback, no canvia.
4. **Revisió de regles** única per a v1, v2 i v2-control. Els hashos anteriors donen `RulesRevisionError`.
5. **`adapter/wikidata`:**
   - `wbgetentities` en lots de ≤ 50 (`labels|descriptions|claims|sitelinks`, llengües de `Langs`);
   - entrants per a l'`expand`, amb una sola cerca `haswbstatement` amb totes les propietats de la llista blanca unides per `|`, `srlimit = EntrantsMax` i `totalhits` (02 §3.7). Confirmar que l'OR funciona. Si no, parar i reportar-ho (no fer una cerca per propietat);
   - comptador de peticions al client HTTP: es nega a fer-ne més de `CallMax` per crida;
   - **llista blanca de hosts dins el programa**, també per a les redireccions (14 §4.5), amb prova;
   - `User-Agent`: `9xADN-Xen/<versió> (https://qtorb.com)`. Peticions en sèrie, `maxlag=5`, i respecte de `Retry-After`. Un error, un 429 o un temps d'espera esgotat són `font_fallida`, mai un reintent dins del mateix cicle;
   - abans de res, llegir la política d'accés vigent de les API de Wikimedia. Si demana registre o testimoni per a un client com aquest, parar i reportar-ho. Jo no l'he poguda llegir des del meu entorn.
6. **`adapter/record`** (grava i reprodueix) i ordre **`xen-record`**: grava `wd-sample-v1` executant el motor i l'atzar sobre les 5 àncores de la CTO36. Té un sostre de **3.000 peticions** en total i 1 petició per segon, i **Albert l'executa una vegada al VPS** (CTO2), amb les instruccions al doc del Builder. El fitxer es versiona sense cap text d'Albert.
7. **CTO36:** T sobre `wd-sample-v1` (30 llavors per àncora, criteris de la CTO24), amb resultats per àncora i l'alarma. Cap ajust.
8. **Regressió als mons sintètics:** T i R5 al v4, i F1–F10 a `twins-v3`, amb les regles noves i sense feedback.

**Fora:** Pages i Viquipèdia, CTO6, refresc (CTO37), canvis de pesos o de constants, i B5.

## 3. Encàrrec 10 · B5 · Runner al VPS

**Dins:**

1. **`xen-run tick --xen ID`**: rellotge del sistema (`adapter/clock/system`, dia UTC), Graph de Wikidata, pressupost 60 (CTO9), un cicle per dia (BUILDER24, CTO38) i informe.
2. **Bloqueig orfe (BUILDER30, obligatori):** PID, màquina i hora d'inici del procés; es trenca només amb aquestes condicions, mai perquè sigui antic, i l'informe ho diu. Les tres proves del [14 §4.1](14_vps_desplegament.md#4-què-ha-dafegir-b5-encàrrec-del-runner).
3. **`xen-run feedback --xen ID --troballa SEQ --resposta segueix|guarda|per_aqui_no|ja_ho_sabia`** (CTO35).
4. **Informe diari** a `<data>/<XenID>/reports/<dia>.txt` i a la sortida del `systemd`: dia, cicle, tancament, peticions, troballes (QID i enllaç a Wikidata), ajust d'experiència, dies amb cicle i dies perduts (CTO38). Només QID, codis i xifres; mai el text de l'àncora.
5. **`deploy/`:** `xen.service` i `xen.timer` (04:00 UTC, `Persistent=true`), amb l'aïllament del 14 §4.3 i del [doc 21 §1.5](21_seguretat_per_disseny.md#15-vps-del-xen-ovhcloud-vps-2-estrasburg) (`systemd-analyze security` ≤ 2,0), `xen-run.env` amb `XEN_DATA`, i el guió d'instal·lació, que es pugui tornar a executar. Ha de quadrar amb la [secció 10 del runbook](../ops/01_vps_dia0.md#10-dia-5-installar-el-xen-pendent-de-b5); si no hi quadra, el Builder ho diu.
6. **CTO13 (congelació), l'últim pas:** un vector de prova a `explore/testdata/`: un diari v2 amb `ajust`, `feedback` i observacions llegides i expandides, i un diari v2-control amb `activa_experiencia` i una prova que el llegeix i el verifica sempre, byte a byte.
7. **Criteri 4 de l'sprint:** una prova que talla la xarxa a mig cicle i comprova que surt `font_fallida` i que el cicle de l'endemà va bé.

**Fora:** `.9x` v2 (B6), comptes (CTO30), Pages i qualsevol host nou.

## 4. Criteris d'acceptació

| # | Criteri |
|---|---|
| G1 | `go vet`, el job `-race` i el job `lab` dins dels seus límits. Cap dependència nova |
| G2 | **Regressió:** amb les regles noves i sense feedback, T i R5 al v4 i F1–F10 a `twins-v3` donen el mateix `passed`/`failed` que a la PR 42 |
| G3 | CTO33: cap crida declara més de `CallMax` peticions, i el client es nega a fer-ne més. Un cicle real de prova (gravat) no passa de 60 |
| G4 | CTO35: criteri d'adaptació en verd i `Pref` al desglossament de `show` |
| G5 | Llista blanca de hosts (també per redirecció) i `User-Agent`, amb proves |
| G6 | CTO36: T per àncora sobre `wd-sample-v1`, amb `passed`/`failed` i l'alarma, sense ajustos |
| G7 | B5: les proves del bloqueig orfe, `tick` dues vegades el mateix dia (`Skipped`), dia perdut a l'informe i tall de xarxa |
| G8 | CTO13: vector de prova congelat i verificat al CI |

**Si un criteri falla, no s'ajusta res:** es reporta.

## 5. Calendari

- **Per mantenir el dia 6:** Albert aprova avui les CTO33–CTO38; B4 i B5 es fan en paral·lel; Albert executa `xen-record` al VPS quan B4 el tingui (uns 50 min); B4 i B5 a `main` i CTO36 sense alarma abans del dia 6.
- **El dia 6:** instal·lar amb el runbook (secció 10), crear el Xen amb v2 i l'àncora d'Albert, fer el primer cicle a mà i activar el temporitzador.
- **Si salta l'alarma de la CTO36** o si un criteri G falla, decideix Albert si el dia 6 es manté.

## 6. Lliurament

- Dues PR contra `main`, cadascuna des d'una branca nova: la del 09 primer i la del 10 després. Decisions a partir de BUILDER89.
- VERIFICATION.md amb els resultats.
- Sense distribució pública.
