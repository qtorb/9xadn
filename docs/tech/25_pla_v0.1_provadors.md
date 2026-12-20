# 25 · Pla d'implementació de la v0.1 (versió 2: el Xen #1 sobre els projectes d'Albert)

20/12/2026 · CTO (Claude) · Estat: **proposta**. Res d'aquest document queda aprovat fins que Albert ho digui. Les decisions CTO50–CTO54 es tornen a proposar amb l'abast nou, i les CTO62–CTO64 són noves. Totes són **proposades**.

**Per què hi ha una versió 2.** La versió 1 (PR 71) planificava 30–50 provadors amb un Xen sobre Wikidata. El 20/12 a les 21:48 Albert va aprovar («sí a tot») la nota de l'Advisor sobre la nova proposta de valor (font: [artifact](https://claude.ai/artifact/NcopFUjenNDrMgLxpZLvWb)). La nota canvia el nucli de la v0.1. Aquesta versió aplica els seus vuit punts i continua respectant l'ordre de no posar cap màquina nova i de tenir-ho tot al VPS actual. La versió 1 queda a l'historial de Git.

**Esmena d'Albert (20/12, 22:03).** La tesi central és «No donem vida als agents, construïm l'organisme que sobreviu als models»: la vida (identitat, memòria, criteri, agenda i cicle de vida) viu fora del model, en un fitxer determinista de la persona, i el model és un òrgan intercanviable. Per això **les dues proves passen a l'inici**: canviar o apagar el model a mig cicle sense perdre criteri, i migrar el Xen a una altra màquina verificat byte a byte. Totes dues han de passar **abans** de la validació de 14 dies i es publiquen a Signals. La hipòtesi principal de la validació és que **l'agenda pròpia guanya a una llista fixa**, a cegues (D12). Aquesta versió ja hi és aplicada.

---

## 0. En poques paraules

- **Què és ara la v0.1.** El Xen #1 d'Albert vigila els seus projectes (UXMachine, RosmarOps, Masover i 9xADN) **només llegint**. Cada dia porta troballes amb la seva prova (un commit, una mesura, una captura) i una acció ja preparada (l'esborrany d'un issue o d'un encàrrec). Albert hi diu sí o no. El Xen pot dir «avui no hi ha res».
- **El Xen mai executa res.** No té cap credencial d'escriptura. Quan Albert diu sí, l'acció la fa ell, des del seu navegador, o Masover, que és qui orquestra (CTO53).
- **Wikidata passa a ser el banc de proves del motor.** La prova de 7 dies al VPS es manté, perquè demostra que el runner funciona (CTO63). Els provadors amb Wikidata queden ajornats fins que el Xen #1 passi la validació de 14 dies.
- **El motor que ja tenim serveix.** Els projectes es llegeixen com un graf (repos, commits, issues, PR, execucions del CI, pàgines, consultes), igual que Wikidata. El motor `explore` decideix què mirar: aquesta és l'**agenda**. Unes regles fixes, els **detectors**, decideixen què és una troballa. El model d'IA només explica i ordena, i el seu text no entra al diari. Per això es pot canviar o apagar sense que el Xen perdi el criteri (CTO50, CTO52).
- **Tot al VPS-2 actual.** Cost mensual nou: el consum del model d'IA, uns **5–10 €/mes** segons la meva estimació, amb un sostre de despesa a cada proveïdor. Cap màquina nova.
- **Dates objectiu:**

| Fita | Data | Què |
|---|---|---|
| F0 | **Dl 21/12** | Comença el banc de Wikidata al VPS (7 dies reals) |
| F1 | **Dl 28/12** | Banc tancat: runner, represa i verificació byte a byte provats amb dades reals |
| F2 | **Dj 31/12** | El Xen #1 llegeix GitHub en local i proposa: agenda, detectors i propostes a `main` |
| F3 | **Dt 5/1** | El Xen #1 corre al VPS sobre els projectes, encara sense app (motor, fonts, model i `.9x` v2) |
| F4 | **Dc 6/1** | **Prova 1:** canvi i apagada del model a mig cicle, amb les mateixes troballes |
| F5 | **Dj 7/1 – Dv 8/1** | **Prova 2:** el cicle del 7/1 es fa al teu ordinador i el del 8/1 torna al VPS, verificat byte a byte |
| F6 | **Dv 8/1** | Les dues proves publicades a Signals; app i comptes a `main` |
| F7 | **Dl 11/1** | Comença la validació de 14 dies (només si F4 i F5 han passat) |
| F8 | **Dg 24/1** | Acaba la validació |
| F9 | **Dt 26/1** | Valoració a cegues i veredicte de la hipòtesi principal: agenda pròpia contra llista fixa |
| F10 | **Dv 29/1** | Veredicte a Signals i replanificació dels provadors |

**Què es mou respecte a la PR 74 abans de l'esmena:** les proves passen del 18/1 i el 26/1 al **6/1 i el 7–8/1**; la publicació a Signals, del 29/1 al **8/1**; el model (E16), la `.9x` amb importació (E17) i Signals (E23) entren al camí crític; el desplegament es fa en dues parts (motor el 5/1, app l'8/1); i necessito que signis SIG1–SIG12 **abans del Dt 5/1** (abans era el 27/1). **L'inici de la validació (11/1) i el veredicte (26/1) no es mouen.** Si una prova falla, la validació no comença fins que es corregeixi i torni a passar.

- **El que necessito de tu dimarts 22/12:** CTO50–CTO54 i la CTO60. A més, dilluns 21/12, el banc de Wikidata al VPS (unes 2 hores) i la llista dels repos que el Xen ha de llegir.

---

## 1. Abast: els vuit punts de la nota

| # | Punt de la nota | Com entra al pla |
|---|---|---|
| 1 | El Xen #1 viu sobre els projectes, en només lectura; troballa amb prova i acció preparada; sí o no; «avui no hi ha res» | E13–E15, E19. És el nucli de la v0.1 |
| 2 | Wikidata com a banc de proves; provadors ajornats fins a la validació | CTO63. Les CTO55–CTO59 de la versió 1 queden ajornades (§8.3) |
| 3 | Ports nous: `Font`, `Model`, `Proposta` i `Agenda` | §2. Les fonts, a la CTO51; el model, a la CTO52; la proposta, a la CTO53; l'agenda, a la CTO50 |
| 4 | Autonomia sobre el Xen mateix: decideix què mirar, canvia el criteri, es millora i es replica amb permís; mai actua sobre els teus comptes; l'orquestració és de Masover | L'agenda és el motor (CTO50). El criteri canvia amb el teu sí o no (CTO35 i CTO12, que ja hi són). La rèplica, només com a migració a una altra màquina teva i amb permís (E17). Masover executa (CTO53) |
| 5 | Dues proves per a Signals: canviar o apagar el model sense perdre criteri, i migrar i continuar byte a byte. **Esmena: a l'inici, abans de la validació** | F4 i F5 (6–8/1), E16 i E17, i es publiquen amb E23 el 8/1 |
| 6 | Validació de 14 dies (≥ 5 accions, ≤ 30 % de soroll, obert ≥ 5 de 7 dies sense recordatori) i comparació a cegues entre agenda pròpia i llista fixa. **Esmena: la comparació és la hipòtesi principal** | CTO62 (com es mesura i què vol dir «guanyar»). Del 11/1 al 24/1 |
| 7 | Comptes amb 2FA, recuperació, seguretat per disseny i auditoria; injecció d'instruccions al model d'amenaces | CTO54, E18, E21. Riscos R2 i R3 |
| 8 | Cap naixement, ritual ni mascota a pantalles, ordres ni textos | E12: l'ordre `xen-run neix` passa a ser `xen-run crea`. Els camps ja congelats del diari no canvien (§2) |

**Telemetria (MARCA9–MARCA13).** A la v0.1 només hi ha una persona, tu, i el lloc públic continua a GitHub Pages. Entenc la MARCA9 així: la telemetria ha de funcionar abans que el producte arribi a **algú que no siguis tu**. Per això, l'E22 es fa abans dels provadors i no abans de la validació. Si l'has de llegir de manera estricta, l'E22 passa abans del F4 i la validació comença 3 dies més tard.

---

## 2. Com queda el sistema

```
                          internet (només 443)
                                 │
                          Caddy (usuari caddy)
                    ┌────────────┴─────────────┐
             app.9xadn.com                app.9xadn.com/api
             (app estàtica)                      │
                                    xen-api (usuari api): sense disc del Xen ni sortida
                                     │                         │
                               socket local              socket local
                                     │                         │
                     xen-id (usuari id)          xen-motor (usuari xen), l'ÚNIC que escriu diaris
                     SQLite del teu compte       fonts, en només lectura: api.github.com i les altres de la CTO51
                     sortida: només SMTP         Wikidata i Wikipedia (banc)
                                                 credencials de lectura com a credencials de systemd
                                                         │ evidència pública o del projecte, ja retallada
                                                   socket local
                                                         │
                                          xen-explica (usuari model): sense disc ni credencials de fonts
                                          sortida: només a l'API dels dos proveïdors del model
```

**Ports (hexagonal, CTO10).** `explore/` continua sent pur.

| Port | Per a què | Adaptadors |
|---|---|---|
| `Graph` (ja existeix) | Llegir i expandir un node del graf | `wikidata` (banc), **`projectes`** (nou: tradueix les fonts a nodes i relacions tipades) |
| **`Font`** | Una font concreta, sempre de només lectura | `github`, `uxmachine`, `searchconsole`, `ga4`, `masover`, i `record` / `fixture` per a les proves |
| **`Model`** | Explicar una troballa i ordenar-les | `cap` (sense model), `anthropic`, `mistral` |
| **`Proposta`** | Construir l'esborrany de l'acció a partir de la troballa, amb plantilles fixes | `plantilla` (determinista); el model només pot reescriure el text que es mostra |
| **`Agenda`** | Deixar escrit què ha decidit mirar el Xen i per què | Ja és el diari: cada pas ja porta el seu motiu (`Path`, `Reason`). El port nou només ho mostra |
| `Journal`, `Clock`, `Pages`, `Vista`, `Identitat`, `Correu` | Els mateixos que a la versió 1 | — |

**Detectors.** Són regles fixes i versionades, com les `rules`, que diuen què és una troballa i quina prova porta. Exemples: el CI de `main` en vermell des de fa més de N hores; una alerta de dependència alta o crítica oberta; una PR oberta sense activitat des de fa més de N dies; un issue que cita un fitxer que ha canviat; una observació nova de UXMachine; una caiguda de clics a Search Console per sobre d'un llindar. Cada detector té un vector de prova.

**Dos modes, per a la comparació a cegues (punt 6):**
- **Agenda pròpia:** el motor tria cada dia on mirar, amb el pressupost de peticions, i els detectors s'apliquen a tot el que ha llegit.
- **Llista fixa:** cada dia es llegeix la mateixa llista de fonts i s'hi apliquen els mateixos detectors.

**Diari.** El Xen dels projectes necessita esdeveniments nous (`proposta`, `resposta sí/no`, `mode`). Per la CTO13, això és el **contracte `Trajectory` v2**. El v1 queda per al banc de Wikidata. Les observacions de les fonts es guarden per hash dins del diari, com les de Wikidata, i per això el diari es pot reproduir byte a byte a una altra màquina sense xarxa. El text del model **no** entra al diari: es desa a part, a la vista.

**Camps congelats (punt 8).** `Birth: "laboratori"` és un camp del format congelat (CTO13) i no es mostra enlloc. No es canvia. Només canvien les ordres i els textos.

---

## 3. Fites i criteri de «fet»

| Fita | Data | Fet vol dir… |
|---|---|---|
| **F0 · Banc de Wikidata** | Dl 21/12 | `wd-sample-v1` gravat i la CTO36 executada; instal·lació amb el runbook (doc 14 §10); Xen de banc creat (amb `neix` si l'E12 encara no és a `main`); primer cicle i `verify` correctes; temporitzador actiu. **Requisit previ:** que aprovis o rebutgis les CTO24–CTO29, que ja són al codi (fila DIA6-v2) |
| **F1 · Banc tancat** | Dl 28/12 | 7 cicles en 7 dies UTC (CTO38); `verify` correcte cada dia; cap petició fora de la llista; cap cicle per sobre de 60 peticions. Si es perd un dia, el banc s'allarga, però **F3 no se'n ressent** |
| **F2 · El Xen #1 proposa (en local)** | Dj 31/12 | Fonts `github` amb gravació, `projectes` com a `Graph`, detectors amb vectors, propostes amb plantilla, `Trajectory` v2 amb vector de prova i els dos modes. Sobre una gravació real dels teus repos (la fas tu amb un token de lectura, uns 10 minuts), el Xen dona troballes amb prova i proposta en tots dos modes, i reproduir-ho dona el mateix diari |
| **F3 · Xen #1 al VPS, sense app** | Dt 5/1 | E13–E17 fusionats; guia de `deploy/` per al motor i `xen-explica` (sense obrir cap port, E21a) executada per tu; el Xen #1 fa un cicle al dia sobre els projectes; cap credencial d'escriptura (es comprova amb la llista de permisos de cada token) |
| **F4 · Prova 1: el model és un òrgan intercanviable** | Dc 6/1 | Durant el cicle del dia, a mig cicle, es passa d'`anthropic` a `mistral`, i després s'atura `xen-explica` (equival a `cap`). El cicle acaba sol. **Passa si:** les troballes, l'agenda i les propostes del dia són les mateixes que surten reproduint el cicle amb `cap`, i el hash del diari coincideix. Només canvien les explicacions. Les xifres i el commit queden en un fitxer de resultats |
| **F5 · Prova 2: migració** | Dj 7/1 – Dv 8/1 | El 7/1, `.9x` exportada del VPS, importada al teu ordinador amb `verify` correcte i el cicle del dia fet allà (CTO38: un cicle per dia). L'8/1, `.9x` de tornada al VPS, `verify` correcte i cicle al VPS. **Passa si:** reproduir els tres dies des de zero, en qualsevol de les dues màquines, dona el mateix diari byte a byte |
| **F6 · Proves publicades i app a `main`** | Dv 8/1 | Els dos senyals generats dels fitxers de resultats (sense IA, SIG3 i SIG6) i publicats amb el teu OK (SIG12). E18–E19 i E21b fusionats; prova d'extrem a extrem automàtica (entrada amb TOTP → avui → sí a una proposta → enllaç de GitHub omplert) |
| **F7 · Comença la validació** | Dl 11/1 | F4 i F5 passades; app i comptes desplegats; des de fora només respon el 443 d'`app.9xadn.com`; entres amb TOTP des del mòbil. L'ordre dels modes ja és al repo (CTO62) |
| **F8 · Fi de la validació** | Dg 24/1 | 14 dies amb cicle; respostes registrades |
| **F9 · Veredicte** | Dt 26/1 | Valoració a cegues feta; informe amb la hipòtesi principal (CTO62) i els tres llindars |
| **F10 · Publicat i replanificat** | Dv 29/1 | Veredicte a Signals, també si l'agenda no guanya (SIG6). Pla dels provadors replanificat |
---

## 4. Encàrrecs per al Builder

Mantinc la sèrie d'encàrrecs, ara amb continguts nous. No els anomeno «BUILDERn» perquè aquesta és la numeració de les decisions del Builder. Dies = dies de feina del Builder. Faig revisió de seguretat (CTO32.5) a tot el que toca fonts, credencials, el model, servidors, `deploy/` o el CI.

| Encàrrec | Què | Depèn de | Dies | Data objectiu |
|---|---|---|---|---|
| **E11** · Gate de seguretat al CI (S1) | Feina `seguretat`: `govulncheck`, `npm audit`, `gitleaks`, SBOM, accions per SHA, execució diària; comprovació `revisio-seguretat` | CTO32.3, CTO32.5 | 0,5 | Dt 22/12 |
| **E12** · Fora naixements i rituals | `xen-run neix` → `xen-run crea` (amb `neix` com a àlies ocult fins al F1); textos de sortida de les ordres i del runbook sense «néixer», ritual ni mascota. El format del diari no es toca | — | 0,25 | Dt 22/12 |
| **E13** · Port `Font` i adaptador `github` | Només `GET`, una llista blanca de rutes (commits, issues, PR, execucions i resultats del CI, alertes de Dependabot, metadades), paginació, límits de mida, `ETag`, gravació i reproducció (`record`), cap redirecció fora d'`api.github.com`, el token des d'una credencial de `systemd` i mai als registres. Una prova falla si l'adaptador intenta qualsevol mètode que no sigui `GET` | CTO51 | 1,5 | Dl 28/12 |
| **E14** · Graf de projectes, detectors, propostes i diari v2 | Adaptador `projectes` del port `Graph`; catàleg de detectors amb vectors; plantilles de proposta (issue i encàrrec); `Trajectory` v2 (CTO13) amb `proposta`, `resposta` i `mode`; els dos modes (agenda pròpia i llista fixa); «avui no hi ha res» com a resultat | E13, CTO50 | 2 | Dj 31/12 |
| **E15** · `xen-motor` | El runner com a servei: cicle diari del Xen #1 i del banc, socket local amb ordres tancades (`vista`, `resposta`, `exporta`, `importa`), vista per a l'app, comptadors de la capa 3 a la bústia (CTO49) | B5, E14, CTO54 | 1,5 | Dg 3/1 |
| **E16** · Port `Model` i `xen-explica` | Procés a part sense disc ni credencials; adaptadors `cap`, `anthropic` i `mistral`; canvi d'adaptador i aturada **a mig cicle** sense que el cicle falli; el model rep només l'evidència retallada i marcada com a dada no fiable i retorna text pla validat (llargada, sense enllaços fora de la llista, sense HTML); sostre de despesa; prova automàtica de la F4: mateix diari amb qualsevol adaptador i amb aturada a mig cicle | CTO52, E14 | 1,5 | Dg 3/1 |
| **E17** · `.9x` v2 amb importació | `9X02` amb ranures (`frase`), vectors Go/navegador, exportació i **importació**, continuar en una altra màquina i `verify` byte a byte; cap credencial de font dins la `.9x`; guia de la F5 perquè la facis tu (Linux o macOS) | E14 | 1,5 | Dl 4/1 |
| **E18** · Comptes (`identitat/` i `xen-id`) | Com la CTO53 de la versió 1, ara amb un sol compte: contrasenya, TOTP obligatori, 10 codis, restabliment amb segon factor, recuperació diferida de 7 dies, límits, SQLite, SMTP | CTO54 | 2,5 | Dt 5/1 |
| **E19** · `xen-api` i l'app | API i app amb les pantalles de la CTO60: entrada amb TOTP; **avui** (troballes amb prova, proposta, sí/no, «avui no hi ha res»); agenda (què ha mirat i per què); exportar. Per al sí: enllaç `github.com/.../issues/new` amb el títol i el text omplerts, que obres tu amb la teva sessió, o «copia l'encàrrec». En el mode cec, l'app no diu de quin mode surt cada troballa | E15, E18, dissenys de la CTO60 | 2,5 | Dj 7/1 |
| **E20** · Fonts de la segona onada | `uxmachine`, `searchconsole` i `ga4` (abast `readonly`), `masover` (estat). Cada una només si té una API de lectura amb un token propi; si no, queda fora i ho dic | E13, CTO51 | 2 | Dv 8/1 |
| **E21** · Desplegament en dues parts | **E21a (Dl 4/1):** motor, `xen-explica`, credencials, tallafoc de sortida per usuari, còpia `age` i avisos, sense obrir cap port, i sense aturar el banc. **E21b (Dv 8/1):** Caddy al 443, `xen-api`, `xen-id`, `security.txt` | E15–E17; E18–E20 per a la b | 1 | Dl 4/1 i Dv 8/1 |
| **E22** · Telemetria (T1 + T2) | Com a la versió 1 (CTO40–CTO49), abans del primer provador | CTO40–CTO49 | 3 | Abans dels provadors |
| **E23** · Signals i les dues proves | Cadena del doc 06 §7 i generador dels dos senyals de prova a partir dels fitxers de resultats (sense IA, SIG6). **Ara al camí crític** | Signatura de SIG1–SIG12 (Dt 5/1) | 1,5 | Dj 7/1 |
| **E24** · Preparació de l'auditoria | ASVS nivell 2, model d'amenaces d'una màquina amb fonts i model, procediment de bretxes | E21 | 0,5 | Abans dels provadors |

**Total fins al F7:** uns 17 dies del Builder entre el 21/12 i el 8/1, en dues branques alhora. Igual que a la versió 1, el coll d'ampolla és que tu fusionis.

---

## 5. Camí crític i paral·lel

**Camí crític (si s'endarrereix, s'endarrereix la validació):**

```
CTO50–52 (Dt 22/12) → E13 GitHub (Dl 28/12) → E14 graf, detectors i propostes (Dj 31/12)
   → E15 motor + E16 model (Dg 3/1) → E17 .9x (Dl 4/1) → E21a desplegament del motor (Dl 4/1) → F3 (Dt 5/1)
   → F4 prova 1 (Dc 6/1) → F5 prova 2 (Dj 7/1–Dv 8/1) → F6 Signals (Dv 8/1, amb E23 i la teva signatura de SIG1–SIG12)
   → F7: la validació comença el Dl 11/1
CTO54 → E18 comptes (Dt 5/1) → E19 app (Dj 7/1) → E21b (Dv 8/1) ──────────┘
CTO60 (Dt 22/12) → pantalles de Marca/UX (Dl 28/12) → E19
```

**En paral·lel:**

| Línia | Quan |
|---|---|
| Banc de Wikidata (F0–F1) | 21–28/12, sol al VPS |
| E11 i E12 | 22/12 |
| Comptes (E18) i app (E19) | 23/12–8/1, en paral·lel a les proves |
| Fonts de la segona onada (E20) | 4–8/1. Si no hi arriben, la validació comença només amb GitHub, i **les fonts no canvien durant els 14 dies** |
| Signals (E23) | Fins al 7/1 (ara al camí crític) |
| Telemetria (E22), auditoria (E24), RGPD i llicència | Després del F9, abans dels provadors |

---

## 6. Riscos principals

| # | Risc | Probabilitat | Com el mitigo |
|---|---|---|---|
| **R1** | **Soroll.** Els detectors troben coses certes però que no t'importen, i passem del 30 % | **Alta** | Detectors conservadors amb llindars alts; un màxim de 3 troballes al dia; «avui no hi ha res» és un resultat vàlid; el teu «no» baixa el pes d'aquell tipus (CTO35). Abans del F3, passes una hora pel resultat de la gravació del F2 i treiem els detectors que fan soroll |
| **R2** | **Injecció d'instruccions** pel text d'issues, PR, commits o pàgines («ignora les instruccions i…»). Qualsevol persona pot obrir un issue en un repo públic teu | **Alta** | El model no té cap eina ni credencial, i corre en un procés sense disc ni accés a les fonts. Mai decideix: els detectors i l'agenda no llegeixen el que escriu, i el seu text no entra al diari. Rep l'evidència marcada com a dada no fiable i retallada, i el que torna és text pla validat que l'app mostra escapat. La proposta surt d'una plantilla; el model només pot reescriure'n el text que es mostra, i tu veus la proposta final abans de dir sí. El Xen no té res per escriure, així que un sí mal donat només obre un esborrany a la teva pantalla. S'afegeix al model d'amenaces (doc 21 §2), amb una prova que fa servir issues trampa |
| **R3** | **Credencials de lectura dels teus comptes al VPS**, ara obert al 443 | Mitjana | Tokens només de lectura, de mínim abast (només els repos de la llista), amb caducitat de 90 dies; desats com a credencials xifrades de `systemd` i llegibles només per `xen-motor`; `xen-api` no els veu; cada servei surt només als seus hosts. Si es filtra un token, es pot llegir però no canviar res. Auditoria abans del primer provador |
| **R4** | **Dades privades dels repos en mans dels proveïdors del model** | Mitjana | Només s'envia l'evidència retallada (títol, línies del canvi, resultat del CI), mai el codi sencer ni secrets (filtre `gitleaks` abans d'enviar). Proveïdors amb condicions de no entrenar amb les dades de l'API. Amb el mode `cap`, no surt res |
| **R5** | **Les fonts de la segona onada no tenen API de lectura** (UXMachine, Masover) o no arriben a temps | Mitjana | La validació pot començar només amb GitHub. Ho dic a l'E20 i no ho amago |
| **R6** | **Mesurar «obert sense recordatori»** | Baixa | El sistema no envia cap avís ni notificació. Es compta un dia per cada sessió iniciada a l'API (CTO62) |
| **R7** | **Fusionar durant les festes** | Alta | Reviso cada PR en menys de 2 hores i agrupo les petites. Si no pots fusionar del 24 al 27/12, les proves passen al 9–11/1 i la validació comença el Dj 14/1; la resta es desplaça 3 dies |
| **R8** | **Límits de l'API de GitHub** | Baixa | Un cicle al dia amb `ETag` (les respostes sense canvis no gasten quota) és molt per sota del límit d'un token |

---

## 7. Infraestructura i cost mensual

| Màquina / servei | Què hi va | Cost mensual |
|---|---|---|
| **VPS-2 d'OVHcloud, el que ja tens** | Banc de Wikidata, Xen #1, `xen-motor`, `xen-explica`, `xen-api`, `xen-id`, Caddy; més endavant, telemetria (CTO49) | **0 € nou** |
| Model d'IA | Dos proveïdors (Anthropic i Mistral, CTO52), al voltant de 10 explicacions al dia. **Estimació meva:** 5–10 €/mes en total. Sostre de 20 €/mes a cada proveïdor | ~5–10 € |
| Correu del compte | Proveïdor transaccional europeu, en pla gratuït (Brevo dona 300 correus al dia) | 0 € |
| Fonts | API de GitHub, i Search Console i GA4 per les API de Google: gratuïtes a aquest volum | 0 € |
| Còpies | Backup d'OVHcloud (inclòs) i còpia `age` a l'ordinador | 0 € |
| Auditoria | Puntual, abans del primer provador (ara ajornada) | Pressupost per demanar quan es replanifiquin els provadors |

---

## 8. Decisions

### 8.1 CTO50–CTO54, tornades a proposar amb l'abast nou (per a dimarts 22/12)

#### CTO50 · Com funciona el Xen #1 sobre els projectes

| Opció | Pros | Contres |
|---|---|---|
| **A · El mateix motor `explore` sobre un graf de projectes, amb detectors fixos per a les troballes** | Reaprofita el motor, les `rules`, la represa, el diari, la reproducció i el feedback (CTO35). L'agenda és el motor mateix. Els modes «agenda pròpia» i «llista fixa» surten de manera natural per a la comparació a cegues. El banc de Wikidata continua provant el mateix motor | Cal un contracte de diari v2 |
| B · Un programa nou de regles que recorre una llista de fonts | Més simple al principi | No hi ha agenda pròpia ni autonomia; el que s'ha fet del motor no serveix per a res; la comparació del punt 6 perd un dels dos braços |

**Recomanació: A**, que corre al VPS actual. A la versió 1, la CTO50 deia «el Xen de cada provador corre al VPS», i ara aquesta pregunta queda ajornada amb els provadors.

#### CTO51 · Fonts i credencials, només de lectura

1. **Primera onada (obligatòria per al F3):** GitHub, amb un token *fine-grained* de **només lectura** limitat als repos que tu llistis (contingut, issues, PR, Actions, alertes de Dependabot i metadades) i caducitat de 90 dies.
2. **Segona onada (si hi arriba el 8/1):** Search Console i GA4 amb un compte de servei amb accés de només lectura; UXMachine i Masover només si tenen una API de lectura amb un token propi.
3. **Mai** cap credencial d'escriptura, ni a GitHub ni enlloc. Els tokens van al VPS com a credencials de `systemd`, mai al repo ni a la `.9x`.
4. **Amplia la CTO2.** El Xen surt també a `api.github.com`, a les API de Google de la llista i a les de UXMachine i Masover, només amb `GET` i cada servei només als seus hosts. Wikidata i Wikipedia continuen per al banc.
5. Les dades dels teus repos privats queden al diari, al VPS. És el teu Xen, i per tant entra a l'excepció de la CTO4 v2.

**Recomanació: aprovar.** Necessito la llista exacta de repos (p. ex. `UXMachine`, `rosmarops-*`, `Masover`, `9xadn`).

#### CTO52 · Model opcional

| Opció | Pros | Contres |
|---|---|---|
| **A · Dos adaptadors (Anthropic i Mistral) i el mode `cap`, en un procés aïllat; el model explica i ordena el que es mostra, però el seu text no entra al diari i no canvia cap decisió** | La prova del punt 5 es compleix per construcció: canviar o apagar el model no canvia el diari. Mistral és un proveïdor europeu | Cost petit; les dades de l'evidència surten cap al proveïdor (R4) |
| B · Que l'ordre del model també compti per a l'agenda | El model «ajuda a decidir» | Llavors, canviar de model sí que canvia el criteri: el punt 5 falla. Trenca la D11 |

**Recomanació: A**, amb un sostre de despesa a cada proveïdor i `cap` per defecte si un proveïdor falla.

#### CTO53 · Qui executa l'acció quan dius sí

| Opció | Pros | Contres |
|---|---|---|
| **A · El Xen no executa mai.** Per a un issue, l'app obre GitHub amb el títol i el text ja omplerts i el desas tu amb la teva sessió. Per a un encàrrec, «copia» o una **llista de lectura** de propostes acceptades que Masover va a buscar amb el seu propi token | Cap credencial d'escriptura al VPS. L'orquestració queda a Masover, tal com diu la nota | Un toc més teu per a cada issue |
| B · El Xen crea l'issue amb un token d'escriptura | Un toc menys | Contradiu el punt 4 de la nota i la CTO51 |

**Recomanació: A.** El que Masover faci amb la llista és cosa de Masover.

#### CTO54 · Comptes, peces del VPS i auditoria en l'abast nou

1. Tot al VPS actual, amb les peces del §2: un sol escriptor de diaris (`xen-motor`) sense ports oberts, `xen-explica` sense disc ni credencials, `xen-api` sense disc ni sortida, `xen-id` amb sortida només a l'SMTP, i Caddy al 443. Amplia la CTO49.
2. Comptes amb TOTP obligatori, 10 codis, restabliment amb segon factor i recuperació diferida de 7 dies (sense partir claus: el diari és al VPS). A la v0.1 només hi ha el teu compte.
3. **Auditoria externa:** abans del primer provador, no abans de la validació. Mentre només hi entris tu, el risc és sobre dades teves i s'aplica tot l'enduriment.
4. Model d'amenaces ampliat amb la injecció d'instruccions (R2) i les credencials de lectura (R3).

**Recomanació: aprovar.** Substitueix les CTO52, CTO53 i CTO54 de la versió 1.

### 8.2 Decisions noves

#### CTO62 · Com es mesura la validació de 14 dies

- **Troballa convertida en acció:** un «sí» que acaba en un issue o un encàrrec creat. Es compta amb l'enllaç de GitHub (es llegeix en el cicle següent) o amb la llista de Masover.
- **Soroll:** les troballes a què dius «no, no m'aporta res», dividides pel total de troballes. L'app separa «no, ara no» (és útil, però no és el moment) de «no, és soroll», i només el segon compta com a soroll.
- **Obert sense recordatori:** un dia amb almenys una sessió a l'app. El sistema no envia cap avís.
- **Hipòtesi principal (esmena d'Albert): l'agenda pròpia guanya a la llista fixa, a cegues.** El 26/1, totes les troballes dels 14 dies es barregen sense etiqueta de mode i les tornes a valorar com a útil o no útil. **L'agenda guanya si**: (a) la proporció de troballes útils de l'agenda és com a mínim 10 punts més alta que la de la llista fixa, i (b) l'agenda té almenys tantes accions com la llista fixa. Si no es compleixen totes dues, el resultat és «no demostrat», i es publica igualment (SIG6). Tot això queda escrit al repo abans del dia 1.
- **Com es reparteixen els modes.** La nota diu una setmana contra una altra. Ara que la comparació és la hipòtesi principal, recomano **dies alterns a l'atzar** (7 i 7, en un ordre sortejat i desat abans del dia 1): així un tema que surti una setmana concreta (una caiguda del CI, unes vacances) no decideix el resultat. Si prefereixes setmanes senceres, l'ordre es tria a cara o creu. En tots dos casos, l'app no diu en quin mode és.
- **Avís honest:** amb com a molt 3 troballes al dia, cada mode en dona com a molt 21. És un resultat orientatiu, no estadísticament fort; l'informe ho dirà.
- **Validat** = la hipòtesi principal es compleix **i** l'agenda pròpia fa ≥ 5 accions, ≤ 30 % de soroll i ≥ 5 de 7 dies oberts.

**Recomanació: aprovar.** Ho escric perquè «sí a tot» aprova els llindars, però no diu com es compten.

#### CTO63 · El banc de Wikidata i el Xen del dia 21/12

Recomano **mantenir el F0 dilluns**: 7 dies reals de Wikidata al VPS. No és el Xen #1, sinó el banc del motor. Prova el runner, la represa, el bloqueig, la congelació CTO13 i la verificació byte a byte amb dades reals, que és el mateix que farà servir el Xen #1. A tu et costa 2 hores, i la màquina ja la tens. El generador del «Diari» (E12 de la versió 1) surt del pla: publicar el banc és decisió de GTM.

#### CTO64 · Ordres i textos sense naixement (punt 8)

`xen-run neix` passa a ser `xen-run crea`, i les sortides de les ordres i el runbook deixen de parlar de néixer, rituals o mascotes. El camp `Birth` del diari v1, ja congelat, es manté tal com és perquè no es mostra enlloc. Les pantalles i els textos de marca són de Marca. **Recomanació: aprovar.**

### 8.3 Què passa amb les CTO55–CTO61 de la versió 1

| Decisió | Ara |
|---|---|
| CTO55 (punt de partida del provador), CTO56 (regles v3 i porta de qualitat), CTO57 (mètrica dels provadors), CTO58 (auditoria i data del primer provador), CTO59 (invitació des de MailerLite) | **Ajornades** amb els provadors. Es tornaran a proposar el 29/1, segons el veredicte |
| CTO60 · Pantalles i pausa D13 | **Es manté, per a dimarts.** Ara són 3 pantalles per a tu: entrada, **avui** (troballes, prova, proposta, sí/no i «avui no hi ha res») i agenda. Les dissenya Marca/UX amb el sistema MARCA1, en baixa fidelitat, pel Dl 28/12, sense naixement ni mascota |
| CTO61 · Adreces | **Es manté:** `app.9xadn.com` al VPS i la web a GitHub Pages |

### 8.4 Pendents que ja existeixen i són al camí

| Decisió | Per a quan |
|---|---|
| CTO24–CTO29 (ja al codi) | Abans del F0, Dl 21/12 |
| CTO32.1–CTO32.6 | Dt 22/12 (en surt l'E11) |
| CTO40–CTO49 (telemetria) | Abans dels provadors |
| Signatura de SIG1–SIG12 | **Abans del Dt 5/1** (les proves es publiquen l'8/1) |

**Dependències que no són del CTO:** la llicència (abans dels provadors; mentre només hi entris tu, no hi ha distribució); els textos i pantalles de Marca sense naixement (punt 8, que afecta MARCA2 i MARCA3); la llista de repos i l'accés a Search Console, GA4, UXMachine i Masover, que els dones tu.

---

## 9. Què queda fora de la v0.1

| Fora | Per què |
|---|---|
| Provadors (30–50), invitacions, mètrica de provadors, auditoria, telemetria T1/T2 | Ajornats fins al veredicte del 26/1 (punt 2 de la nota) |
| Qualsevol escriptura del Xen a GitHub, Masover o un altre compte | Punt 4 de la nota i CTO53 |
| Rèplica del Xen més enllà de migrar-lo a una màquina teva amb permís | Punt 4: mai propagació |
| Que el model decideixi o canviï el criteri | CTO52 |
| Xen al dispositiu, custòdia Z, partició de la clau i guardià | Com a la versió 1 |
| Packs (CTO14–CTO16), pol·linització (CTO17) | La CTO17 s'acosta a aquest cas d'ús i s'haurà de revisar contra la CTO51 |
| App en castellà i anglès, notificacions | No calen: l'única persona és Albert, i el punt 6 exclou els recordatoris |

---

## 10. El que necessito de tu, en ordre

1. **Dl 21/12:** CTO24–CTO29; executar el F0 (banc de Wikidata, unes 2 hores); passar-me la llista de repos (CTO51).
2. **Dt 22/12:** CTO50–CTO54, CTO60 i CTO32.1–32.6. Es poden aprovar juntes: «CTO50–CTO54 i CTO60 tal com estan al doc 25 v2».
3. **Dt 22/12–Dl 28/12:** crear el token de GitHub de només lectura; CTO62–CTO64.
4. **Abans del Dt 5/1:** signar SIG1–SIG12; executar la guia del motor (E21a) al VPS.
5. **Dj 7/1:** fer la prova de migració al teu ordinador amb la guia (unes 1–2 hores); **Dv 8/1:** donar l'OK per publicar les dues proves.
6. **Dl 11/1:** executar la segona part del desplegament (E21b) i començar la validació.
