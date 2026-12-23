# 26 · Diari v2 i detectors: el Xen #1 sobre els projectes (CTO65, CTO66)

20/12/2026 · CTO (Claude) · Estat: **CTO65 i CTO66 aprovades (20/12/2026)**. Literal d'Albert: «CTO65 i CTO66 aprovades tal com estan al doc 26». Desbloqueja l'E14 ([PR 82](https://github.com/qtorb/9xadn/pull/82), proposta del Builder). Base: doc 25 v2 (CTO50–CTO54, CTO62), doc 22 (contracte `Graph`, CTO33–CTO35) i CTO13.

> **Terminologia (CTO67, 21/12/2026):** on aquest document diu «diari», ara es diu **registre** (en: log). El nom del fitxer es manté perquè els enllaços no es trenquin.

## 0. En poques paraules

- **Trio l'opció B del Builder:** un diari nou (v2) amb nodes propis dels projectes, el mateix motor per decidir on mirar (l'agenda) i uns detectors fixos que decideixen què és una troballa. No disfressem GitHub de Wikidata (opció A) ni renunciem a l'agenda (opció C), que és la hipòtesi principal de la validació (CTO62).
- **El diari v1 no es toca.** El banc de Wikidata continua amb v1 i els seus vectors congelats. El v2 és un altre format, amb el seu vector, i es congela abans del primer cicle real del Xen #1 (CTO13).
- **El diari guarda el mínim:** títols, números, estats i dates, i els noms dels fitxers. **Mai** el cos dels issues, els comentaris ni el codi dels canvis (`patch`). El text del model no hi entra mai (CTO52).
- **Quatre detectors**, conservadors: CI de la branca principal en vermell més d'1 dia; alerta de dependència alta o crítica oberta més de 2 dies; PR oberta sense moviment 7 dies; issue obert que cita un fitxer que ha canviat després. Com a molt **3 propostes al dia**.
- **Calendari:** el Builder ho estima en 3–4 dies, i el F2 era el 23/12. Proposo partir-ho en dos: **E14a** (diari v2, detectors i mode llista fixa) el **Dc 23/12**, i el primer cicle al teu ordinador es manté aquell dia; **E14b** (mode agenda) el **Dj 24/12**. La prova 1, la 2 i la validació (30/12) **no es mouen**.

---

## 1. CTO65 · El contracte del diari v2 (aprovada 20/12/2026)

### 1.1 Capçalera

| Camp | Què | Canvi respecte a v1 |
|---|---|---|
| `Version` | `2` | — |
| `XenID` | UUID v4 | Igual |
| `Origin` | `crea` | Substitueix `Birth` (CTO64): al v2 no hi ha cap camp que parli de néixer |
| `DNA`, `Seed` | Com a v1: ADN a l'atzar (MARCA3), llavor derivada de l'`XenID` | Igual |
| `Engine` | `Version`, `RulesHash` (taula `projectes-v1`), **`DetectorsHash`** (taula de detectors, §2) | Afegeix `DetectorsHash`; `Langs` desapareix |
| `Graph` | `projectes` | Nou |
| `Sources` | Llista ordenada de fonts, p. ex. `github:qtorb/9xadn`. Només s'hi pot llegir el que hi ha aquí | Nou. Afegir-ne una és un esdeveniment `fonts` (§1.3), no un canvi de capçalera, amb una sola excepció: el repo nou rep la seva àncora (E25, [doc 30](30_encarrec_fonts.md)) |
| `Anchors` | Un per repo: `ID` del node `repo`, `Text` = nom del repo, `By` = `person` | Mateixa estructura; l'`ID` ja no és una `Q` |

### 1.2 Nodes i relacions (l'observació v2)

Cada resposta d'una font es tradueix a **nodes**, que són el que el diari guarda pel seu hash, com ara les observacions de Wikidata.

| Camp | Què | Límits |
|---|---|---|
| `ID` | `gh:OWNER/REPO` (repo), `gh:OWNER/REPO/issue/N`, `…/pr/N`, `…/run/N`, `…/alert/N`, `…/commit/SHA12`, `…/file/HASH12` (hash dels primers 12 hex del camí) | Gramàtica tancada; el validador rebutja qualsevol altra forma |
| `Kind` | `repo`, `issue`, `pr`, `run`, `alert`, `commit`, `file` | Llista tancada |
| `Rev` | `ETag` o `updated_at` de la font | ≤ 200 |
| `Day` | Dia UTC en què es va llegir | — |
| `Title` | Títol de l'issue o la PR, nom del workflow, nom del paquet de l'alerta, camí del fitxer | ≤ 255, UTF-8. **Text no fiable:** no decideix res, només es mostra (escapat) |
| `Attrs` | Enters d'una llista tancada per `Kind` (taula de sota) | Només enters; cap text |
| `Paths` | `issue`: camins de fitxer que cita el títol o el cos, extrets amb una expressió fixa i només si existeixen al repo; `commit` i `pr`: fitxers tocats | ≤ 20 per issue, ≤ 50 per commit o PR; cada camí ≤ 255 |
| `Marker` | Hash de proposta trobat dins d'un issue (§1.4, `accio`) | 0 o 1 |
| `Edges` | `{Rel, To}`, amb `Rel` d'una llista tancada | ≤ 1000 |
| `In`, `InDegree`, `Expanded` | Com la CTO33: només el node expandit porta els fills | Igual que v1 |

**Atributs per tipus (`Attrs`):**

| Kind | Atributs |
|---|---|
| `repo` | `default_branch_ok` (0/1, si s'ha pogut llegir), `open_issues`, `open_prs` |
| `issue` | `open` (0/1), `created_day`, `updated_day`, `comments` |
| `pr` | `open`, `draft`, `created_day`, `updated_day`, `changed_files`, `checks_failing` (0/1, del commit de cap; només si s'ha llegit) |
| `run` | `default_branch` (0/1), `conclusion` (0 èxit, 1 fallada, 2 cancel·lada, 3 altra), `created_day` |
| `alert` | `open`, `severity` (1 baixa, 2 mitjana, 3 alta, 4 crítica), `created_day` |
| `commit` | `day`, `default_branch` |
| `file` | cap |

**Què no es guarda mai:** el cos dels issues i de les PR (només se n'extreuen `Paths` i `Marker`), els comentaris, els `patch` dels commits i de les PR, els noms dels autors i els correus. L'E14 ho retalla **abans** de calcular el hash. L'adaptador `github` (E13) ho pot continuar llegint, però no surt de la traducció a nodes.

**Relacions (`Rel`) i grups de preferència (com la CTO35):**

| Rel | De → a | Grup |
|---|---|---|
| `te_issue`, `te_pr` | repo → issue, pr | `feina` |
| `te_execucio`, `execucio_de` | repo → run, run → commit | `ci` |
| `te_alerta` | repo → alert | `dependencies` |
| `te_commit` | repo, pr → commit | `canvis` |
| `toca_fitxer` | commit, pr → file | `canvis` |
| `cita_fitxer` | issue → file | `feina` |

### 1.3 Esdeveniments

Es mantenen de v1: `pas`, `torna`, `sense_troballa`, `font_fallida`, `pausa`, `represa`. `troballa` i `feedback` **no** existeixen a v2: els substitueixen `proposta` i `resposta`.

| Kind | Quan | Camps |
|---|---|---|
| `mode` | Primer esdeveniment de cada cicle | `Mode`: `agenda` o `llista`; `Budget` (peticions del cicle) |
| `lectura` | Mode `llista`: cada lectura de la llista fixa (en mode agenda, les lectures van als `pas`, com a v1) | `Obs` (hashos), `Req` |
| `proposta` | Quan un detector salta, al final del cicle | `Detector` (nom i versió), `Node` (ID), `Obs` (hashos de l'evidència), `Template` (`issue` o `encarrec`), `Fields` (només IDs, números i dies, mai text), `Ref` (hash curt de la proposta, el `Marker`) |
| `resposta` | Quan Albert respon a l'app | `Answer`: `si`, `no_ara` o `soroll`; `Ref` = seq de la `proposta` |
| `accio` | Quan un cicle troba un issue amb el `Marker` d'una proposta acceptada, o quan Albert marca a l'app «fet» un encàrrec | `Ref` = seq de la `proposta`; `Node` (l'issue creat) o `By: person` |
| `fonts` | Albert afegeix o treu un repo | `Sources` nova (llista sencera). **Mai durant els 14 dies de validació** |
| `sense_troballa` | Cicle sense cap detector que salti | `Reason`: `cap_detector` (nou), o els de v1 |

El sorteig dels dies alterns (CTO62) **no** és al diari: és un fitxer a part, `validacio/sorteig.json`, amb la llavor i la llista de modes. Cada `mode` del diari s'hi ha de correspondre, i la verificació ho comprova.

**Esmena CTO62 bis (aprovada, 21/12/2026): compromís i revelació.** Abans del dia 1, al repo només s'hi publica l'empremta SHA-256 del fitxer (`validacio/sorteig.sha256`). El fitxer es queda al VPS, llegible només per l'usuari del Xen, i es publica al repo el 13/1; `verify --sorteig` comprova que coincideix amb l'empremta. Durant els 14 dies, ni el `tick` ni el registre (`show`, i la vista de l'app) mostren el mode ni el nombre de peticions del cicle. El fitxer del registre al VPS conserva el camp `Mode`, perquè `verify` el necessita; la còpia diària a l'ordinador d'Albert no l'ha de deixar llegir sense voler (encàrrec E14c).

### 1.4 Com sap el Xen que una proposta s'ha convertit en acció

L'enllaç «obrir a GitHub» de l'app porta el títol i el text omplerts (CTO53), i el text acaba amb una línia fixa: `xen-proposta: <Ref>`. Quan un cicle llegeix un issue nou amb aquesta línia, escriu un `accio`. Llegir aquesta línia és una cerca d'un patró fix en text no fiable: només pot crear un `accio` per a una `Ref` que ja existeix i que té un `si`. Qualsevol altra cosa s'ignora.

### 1.5 Regles `projectes-v1` (el motor com a agenda)

El mateix algorisme de v1 (CTO18, CTO19, CTO33, CTO35), amb aquests canvis a la taula:

- **Àncora del cicle:** el repo on fa més dies que no s'ha començat un cicle; empat → llavor. És la rotació de l'agenda.
- **Porta dels candidats:** sense llengües, sense *hubs*, sense classes vetades. Només es poden visitar nodes de repos de `Sources`.
- **Puntuació:** les mateixes components, amb aquest significat:
  - `Rel` = actualitat: `100 − 10·(dies des de updated_day)`, mínim 0.
  - `Nov` = com la CTO19, contra les àncores i els nodes que ja han tingut proposta.
  - `Str` = pes de la relació (taula), `Pref` per grup (CTO35, amb `si` +250, `soroll` −250 i `no_ara` 0), `Rep` com a v1, `Hub` = 0.
- **El motor no fa troballes:** `MaxFound = 0`. Camina fins a `StepsMax` o fins al pressupost, i les propostes les fan els detectors (§2) sobre tot el que ha llegit.
- **Pressupost:** **40 peticions** a GitHub per cicle (una 304 també compta) i **12 passos**, en tots dos modes.
- **Mode llista:** cada cicle llegeix, per a cada repo de `Sources` i en aquest ordre: el repo, les execucions de la branca principal (1 pàgina), els commits de la branca principal dels últims 7 dies amb els fitxers que toquen (1 pàgina i, com a molt, 5 commits), les PR obertes (1 pàgina), els issues oberts actualitzats els últims 7 dies (1 pàgina) i les alertes obertes (1 pàgina). Si el pressupost no hi arriba, s'atura on sigui i el diari ho diu.

### 1.6 Verificació i vector

- `Validate`, `Replay` i `verify` trien el camí pel camp `Version`. El codi de v1 no canvia: els vectors CTO13 de v1 han de continuar passant sense tocar-los.
- Un vector nou `testdata/trajectory-v2/` amb una gravació sintètica de 2 repos i 3 cicles (un en agenda, un en llista i un amb `resposta` i `accio`) fixa el format. Després del primer cicle real, qualsevol canvi és v3.
### 1.7 Les dues proves (model i migració) amb aquest diari

El diari v2 està fet perquè les dues proves de la tesi passin **per construcció**, i el vector de §1.6 les comprova al CI des del primer dia:

- **Prova del model (F4, Dj 24/12).** El diari no guarda res del model: ni el text, ni el nom del proveïdor, ni l'hora de la crida. Les explicacions van a un fitxer a part (`explicacions/`), que no entra al hash. Prova: a meitat d'un cicle es canvia l'adaptador (`anthropic` → `mistral` → `cap`) o s'apaga; el cicle acaba igual i `verify` dona **el mateix hash** que amb `cap` de principi a fi.
- **Prova de migració (F5, Ds 26–Dg 27/12; tu deies 28/12, hi cap).** El diari no conté res de la màquina: cap camí absolut, ni nom d'usuari, ni IP, ni el token, ni el bloqueig (el bloqueig de la BUILDER30, amb PID i màquina, és un fitxer a part que **no** viatja). Les respostes de GitHub hi són guardades per hash, així que a la màquina nova `verify` reprodueix tots els cicles **sense xarxa**. Prova: ordinador → `.9x` v2 (E17) → VPS → `.9x` → ordinador; a cada salt el hash del diari és idèntic byte a byte, i el cicle següent continua la numeració (`Seq`) sense salts.
- **Què ho trenca:** qualsevol camp nou que depengui del model o de la màquina. Per això la validació de v2 **rebutja** camps desconeguts, i el vector inclou un cas que ho comprova.

**Recomanació: aprovar la CTO65 tal com està.**

---

## 2. CTO66 · Els detectors i els seus llindars (aprovada 20/12/2026)

Taula versionada `detectors-v1`, amb hash a la capçalera. Cada detector és una funció pura de les observacions del cicle (i de les respostes anteriors) i té un vector de prova. Cap detector llegeix text, tret dels `Paths` i el `Marker` ja extrets.

| Detector | Salta quan… | Proposta | Prioritat |
|---|---|---|---|
| `ci_vermell` | L'última execució acabada d'un workflow a la branca principal ha fallat **i** la primera fallada seguida és de fa **≥ 1 dia** | Issue: «CI en vermell a la branca principal des del dia D: workflow W» | 1 |
| `alerta_dependencia` | Alerta oberta amb gravetat **alta o crítica**, creada fa **≥ 2 dies** (deixa temps a la PR automàtica de Dependabot) | Encàrrec: «Actualitzar P (gravetat G, alerta N)» | 2 |
| `issue_fitxer_canviat` | Issue obert que cita un fitxer que un commit de la branca principal ha tocat **després** de l'última actualització de l'issue, en els **últims 7 dies** | Issue o comentari per fer a mà: «L'issue #N cita F, que ha canviat al commit C. Potser ja està resolt» | 3 |
| `pr_aturada` | PR oberta, no esborrany, sense actualitzar fa **≥ 7 dies** | Encàrrec: «Revisar o tancar la PR #N» | 4 |

**Límits contra el soroll (R1):**
- Com a molt **3 propostes per cicle**, per prioritat i, dins de la mateixa prioritat, per la llavor.
- La mateixa parella detector + node **no es torna a proposar en 7 dies** si no ha canviat (`Rev`).
- Una resposta **`soroll`** la silencia **30 dies**, i una **`no_ara`**, **7 dies**.
- Cap llindar canvia sol amb les respostes. Les respostes mouen l'agenda (`Pref`), però no els detectors. Canviar un llindar és una taula nova i una decisió teva.

**Fora de la primera onada:** detectors de UXMachine, Search Console, GA4 i Masover (E20, després de la validació).

**Recomanació: aprovar la CTO66 tal com està.** Els llindars són criteri meu, no una mesura. El dia 23/12, amb el primer cicle al teu ordinador, en veurem el resultat. Si alguna cosa és clarament soroll, en treiem el detector **abans** de la validació, no durant.

---

## 3. Encàrrec E14 partit en dos

| Part | Què | Data |
|---|---|---|
| **E14a** | Contracte v2 (§1.1–§1.4, §1.6): tipus, validadors, `Replay` per versió i vector; traducció de les respostes de `font` a nodes, amb el retall de §1.2; paquet pur `detect` amb els 4 detectors i els seus vectors; mode `llista`; `xen-run crea --graph projectes --font github:OWNER/REPO …`; `cycle` i `verify` en v2 | Dc 23/12 |
| **E14b** | Taula `projectes-v1` (§1.5) i mode `agenda`; `xen-run resposta --proposta SEQ --resposta si\|no_ara\|soroll`; `accio` pel `Marker`; prova amb issues trampa (títols i cossos que intenten donar instruccions o colar camins i marcadors falsos) | Dj 24/12 |

**L'E17 (`.9x` v2) es pot començar ara**, en paral·lel: porta qualsevol diari com a blocs, i només cal que la prova final faci servir un vector v1 i un v2.

---

## 4. Què ha de decidir Albert

**Decidit el 20/12/2026:** «CTO65 i CTO66 aprovades tal com estan al doc 26».

```
CTO65 i CTO66 aprovades tal com estan al doc 26.
```

O bé per punts. Si canvies algun llindar de la CTO66, digues-me quin i el poso abans que el Builder hi treballi.
