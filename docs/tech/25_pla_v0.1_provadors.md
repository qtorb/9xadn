# 25 · Pla d'implementació de la v0.1 (versió 2: el Xen #1 sobre els projectes d'Albert)

20/12/2026 · CTO (Claude) · Estat: **proposta**. Res d'aquest document queda aprovat fins que Albert ho digui. Les decisions CTO50–CTO54 es tornen a proposar amb l'abast nou, i les CTO62–CTO64 són noves. Totes són **proposades**.

**Per què hi ha una versió 2.** La versió 1 (PR 71) planificava 30–50 provadors amb un Xen sobre Wikidata. El 20/12 a les 21:48 Albert va aprovar («sí a tot») la nota de l'Advisor sobre la nova proposta de valor (font: [artifact](https://claude.ai/artifact/NcopFUjenNDrMgLxpZLvWb)). La nota canvia el nucli de la v0.1. Aquesta versió aplica els seus vuit punts i continua respectant l'ordre de no posar cap màquina nova i de tenir-ho tot al VPS actual. La versió 1 queda a l'historial de Git.

**Esmena d'Albert (20/12, 22:03).** La tesi central és «No donem vida als agents, construïm l'organisme que sobreviu als models»: la vida (identitat, memòria, criteri, agenda i cicle de vida) viu fora del model, en un fitxer determinista de la persona, i el model és un òrgan intercanviable. Per això **les dues proves passen a l'inici**: canviar o apagar el model a mig cicle sense perdre criteri, i migrar el Xen a una altra màquina verificat byte a byte. Totes dues han de passar **abans** de la validació de 14 dies i es publiquen a Signals. La hipòtesi principal de la validació és que **l'agenda pròpia guanya a una llista fixa**, a cegues (D12). Aquesta versió ja hi és aplicada.

**Calendari agressiu (Albert, 20/12, 22:09):** «comencem aquesta nit, no el 5/1». El fitxer portable i el Xen #1 llegint 1–2 projectes, com més aviat millor; les dues proves, just després; i la validació (CTO62, **aprovada**), tan bon punt passin. Les dates d'aquest document ja són les noves, comptades a partir del 20/12.

**Actualització (22/12/2026, CTO68–CTO70 aprovades).** El Xen #1 viu al VPS des del 21/12, no a l'ordinador. Els encàrrecs vigents de les dues proves són el [doc 28](28_encarrec_prova_model.md) (F4, model) i el [doc 29](29_encarrec_prova_migracio.md) (F5, migració VPS → portàtil → VPS). Si aquest pla i aquests dos documents no coincideixen, valen els documents 28 i 29.

## Calendari vigent (Albert, 23/12/2026)

**Beta oberta el Dl 4/1.** Albert, 23/12/2026 (08:12 UTC): «Canvi de rumb: no fem pilot amb provadors. Obrim una BETA OBERTA el Dl 4/1. Substitueix V01-cal, el calendari del doc 31 i les CTO56 a CTO59 v2.» El text sencer és a la fila **BETA-4-1** del [registre](../brand/03_Registre_decisions.md). Si una data d'un altre document no coincideix amb aquesta taula, val la taula. El detall de la construcció és al [doc 31](31_encarrec_pilot.md).

**Què s'obre.** Qualsevol persona s'apunta sola, hi posa fins a 3 repos **públics** de GitHub i cada dia rep què ha trobat el seu organisme. Hi ha 50 places i, quan s'omplen, llista d'espera. Sense model extern.

| Data | Què |
|---|---|
| **Dc 23/12** | Prova 1 (model): **feta, passa** ([PR 159](https://github.com/qtorb/9xadn/pull/159)) |
| **Abans del Dt 29/12, 12:00 UTC** | Fonts noves del Xen #1 (E25): ja no esperen la prova 2. Entren `qtorb/masover-lab` i `qtorb/rosmarops`, i surt `qtorb/rosmarops-web` |
| **Dc 30/12, com a molt tard** | Tot el codi dels sis punts, a `main` |
| **Dj 31/12, com a molt tard** | Desplegat al VPS |
| **Ds 2/1, com a molt tard** | Assaig sencer amb un compte nou |
| **Dg 3/1** | Porta: si falta un dels sis punts, no s'obre i es diu el dia nou. La llista no es retalla |
| **Dl 4/1** | **S'obre la beta.** Si els sis punts són a punt abans, s'obre abans |
| **Dc 30/12 – Dt 12/1** | Validació de 14 dies del Xen #1. Corre sola i **no condiciona res** |

**Els sis punts per obrir, i res més:**
1. Un motor per compte (P1).
2. Alta pública: avís de privacitat, correu verificat, contrasenya, TOTP i triar repos, amb límit d'altes i un interruptor per tancar-les a l'instant.
3. Baixar-se l'organisme des de l'app (P2).
4. Esborrar compte i organisme (P3, punts 1 a 5 i 7) i les pantalles dels enllaços dels correus (P3, punt 8).
5. BUILDER212, 213 i 214 (P5).
6. L'E21 desplegada, amb el correu funcionant.

**Es manté:** la revisió del CTO i l'etiqueta `seguretat-revisada` a tot el que és sensible. Abans d'obrir, una revisió de seguretat completa d'`xen-id`, `xen-api` i l'alta, feta per un Claude que no hagi escrit el codi, i cap troballa alta o crítica oberta.

**Fora del camí, per a després d'obrir:** auditoria externa (es demana igualment), prova 2 (migració), GitHub App per a repos privats, E22 (telemetria), E24, P2b i auditd.

**La validació de 14 dies continua sola.** Pel que he pogut comprovar, només demana dues feines curtes, i cap és d'Albert:
- **En entrar les fonts noves,** canviar també `/usr/local/sbin/xen-canvi-sorteig`. Avui reescriu el servei amb els `--permet` vells, i tots els cicles des del 30/12 fallarien amb `font_no_permesa`. Si això no és fet abans del 29/12 a les 12:00 UTC, la validació s'atura bé: el temporitzador i la vista a cegues de `xen-ordres`.
- **El 13/1,** tornar a posar un `--mode` al servei. Si no, el Xen #1 deixa de fer cicles (`outside_draw`).

**La congelació del VPS queda només per al servei del Xen #1.** Del 30/12 al 12/1 no canvien les seves fonts, regles ni detectors, ni el binari que fa els seus cicles. Els organismes de la beta es despleguen al costat, sense substituir-lo.

---

## 0. En poques paraules

- **Què és ara la v0.1.** El Xen #1 d'Albert vigila els seus projectes (UXMachine, RosmarOps, Masover i 9xADN) **només llegint**. Cada dia porta troballes amb la seva prova (un commit, una mesura, una captura) i una acció ja preparada (l'esborrany d'un issue o d'un encàrrec). Albert hi diu sí o no. El Xen pot dir «avui no hi ha res».
- **El Xen mai executa res.** No té cap credencial d'escriptura. Quan Albert diu sí, l'acció la fa ell, des del seu navegador, o Masover, que és qui orquestra (CTO53).
- **Wikidata passa a ser el banc de proves del motor.** La prova de 7 dies al VPS es manté, perquè demostra que el runner funciona (CTO63). Els provadors amb Wikidata queden ajornats fins que el Xen #1 passi la validació de 14 dies.
- **El motor que ja tenim serveix.** Els projectes es llegeixen com un graf (repos, commits, issues, PR, execucions del CI, pàgines, consultes), igual que Wikidata. El motor `explore` decideix què mirar: aquesta és l'**agenda**. Unes regles fixes, els **detectors**, decideixen què és una troballa. El model d'IA només explica i ordena, i el seu text no entra al diari. Per això es pot canviar o apagar sense que el Xen perdi el criteri (CTO50, CTO52).
- **Tot al VPS-2 actual.** Cost mensual nou: el consum del model d'IA, uns **5–10 €/mes** segons la meva estimació, amb un sostre de despesa a cada proveïdor. Cap màquina nova.
- **Dates objectiu (calendari agressiu, a partir del Dg 20/12):**

| Fita | Data | Què |
|---|---|---|
| F0 | **Dl 21/12** | El Builder comença (E12–E14). El banc de Wikidata al VPS ja no és al camí crític |
| F2 | **Dc 23/12** | **El Xen #1 viu al teu ordinador** i fa el primer cicle llegint el GitHub de 1–2 projectes. El fitxer portable (`.9x` v2 amb importació) és a `main` |
| F4 | **Dc 23/12** (o Dj 24/12) | **Prova 1:** el model es canvia i s'apaga a mig cicle, i les troballes són les mateixes |
| F5 | **Ajornada**, després d'obrir la beta | **Prova 2:** el cicle del 23 es fa al VPS, el del 24 al portàtil i el del 25 un altre cop al VPS, verificat byte a byte |
| F6 | **Dl 28/12** | Les dues proves, publicades a Signals |
| F7 | **Dc 30/12** | Comença la validació de 14 dies (dies alterns a l'atzar, a cegues) |
| F8 | **Dt 12/1** | Acaba la validació |
| F9 | **Dc 13/1** | Valoració a cegues i veredicte |
| F10 | **Dc 13/1** | Veredicte a Signals. Ja no condiciona la beta |

- **Per començar aquesta nit necessito de tu:** «CTO50–CTO54 aprovades» (o com a mínim les CTO50, CTO51 i CTO52), quins 1–2 projectes ha de llegir primer i que passis al Builder el missatge de l'encàrrec. Detall al §10.

---

## 1. Abast: els vuit punts de la nota

| # | Punt de la nota | Com entra al pla |
|---|---|---|
| 1 | El Xen #1 viu sobre els projectes, en només lectura; troballa amb prova i acció preparada; sí o no; «avui no hi ha res» | E13–E15, E19. És el nucli de la v0.1 |
| 2 | Wikidata com a banc de proves; provadors ajornats fins a la validació | CTO63. Les CTO55–CTO59 de la versió 1 queden ajornades (§8.3) |
| 3 | Ports nous: `Font`, `Model`, `Proposta` i `Agenda` | §2. Les fonts, a la CTO51; el model, a la CTO52; la proposta, a la CTO53; l'agenda, a la CTO50 |
| 4 | Autonomia sobre el Xen mateix: decideix què mirar, canvia el criteri, es millora i es replica amb permís; mai actua sobre els teus comptes; l'orquestració és de Masover | L'agenda és el motor (CTO50). El criteri canvia amb el teu sí o no (CTO35 i CTO12, que ja hi són). La rèplica, només com a migració a una altra màquina teva i amb permís (E17). Masover executa (CTO53) |
| 5 | Dues proves per a Signals: canviar o apagar el model sense perdre criteri, i migrar i continuar byte a byte. **Esmena: a l'inici, abans de la validació** | F4 (feta el 23/12) i F5 (ajornada), E16 i E17, i es publiquen amb E23 el 28/12 |
| 6 | Validació de 14 dies (≥ 5 accions, ≤ 30 % de soroll, obert ≥ 5 de 7 dies sense recordatori) i comparació a cegues entre agenda pròpia i llista fixa. **Esmena: la comparació és la hipòtesi principal** | CTO62 (aprovada). Del 30/12 al 12/1 |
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

**Canvi d'ordre:** el Xen #1 comença al teu ordinador, no al VPS. Així, el fitxer portable és el primer que existeix, i la prova de migració fa ordinador → VPS → ordinador. Al teu ordinador només fa un cicle al dia, que llances a mà, durant 3 dies.

| Fita | Data | Fet vol dir… |
|---|---|---|
| **F0 · En marxa** | Dl 21/12 | El Builder té l'encàrrec (E12–E14) i el token de GitHub de només lectura existeix. El banc de Wikidata (CTO63) comença quan tinguis 2 hores. Ja no és al camí crític: si no el fas aquesta setmana, no endarrereix res |
| **F1 · Banc tancat** | 7 dies després del banc | Com abans (CTO38, `verify` cada dia) |
| **F2 · Xen #1 al teu ordinador** | Dc 23/12 | E13, E14 i E17 són a `main`. Amb `xen-run crea` i el token, el Xen #1 fa el primer cicle sobre el GitHub de 1–2 projectes (p. ex. `9xadn` i un altre). Dona troballes amb prova i proposta en tots dos modes, o «avui no hi ha res». La `.9x` v2 s'exporta i es torna a importar en una altra carpeta, i el diari és el mateix |
| **F4 · Prova 1: el model és un òrgan intercanviable** | Dc 23/12 (o Dj 24/12) | L'E16 és a `main`. A mig cicle es passa d'`anthropic` a `mistral` i després s'atura `xen-explica`. **Passa si** les troballes, l'agenda i les propostes són les mateixes que surten reproduint el cicle amb `cap`, i el hash del diari coincideix. Els resultats i el commit queden en un fitxer |
| **F5 · Prova 2: migració** | Ajornada, després d'obrir la beta | El recorregut i els criteris són els del [doc 29](29_encarrec_prova_migracio.md): VPS → portàtil → VPS. **Passa si** reproduir els dies des de zero, a qualsevol de les dues màquines, dona el mateix registre byte a byte |
| **F6 · Proves a Signals** | Dl 28/12 | L'E23 és a `main`. Dos senyals generats a partir dels fitxers de resultats (sense IA, SIG3 i SIG6) i publicats amb el teu OK (SIG12) |
| **F7 · Comença la validació** | Dc 30/12 | Les proves 1 i 2 han passat. L'E18, l'E19 i l'E21b són a `main` i desplegats, i entres amb TOTP des del mòbil a `app.9xadn.com`. Abans del dia 1 es publica al repo l'empremta del sorteig; el fitxer es revela el 13/1 (CTO62 bis). **Pla B** si l'app no és a punt: la validació comença igualment el 30/12, amb la vista de l'app servida al teu ordinador a partir de la còpia diària (sense comptes ni cap port obert). El mòbil s'hi afegeix quan l'app estigui llesta, i l'informe anota els dies que no hi has pogut entrar des del mòbil |
| **F8 · Fi** | Dt 12/1 | 14 dies amb cicle (CTO38: si se'n perd un, la validació s'allarga) i respostes registrades |
| **F9 · Veredicte** | Dc 13/1 | Valoració a cegues i informe (CTO62) |
| **F10 · Publicat** | Dc 13/1 | Veredicte a Signals, també si l'agenda no guanya (SIG6), sense condicionar la beta |

## 4. Encàrrecs per al Builder

Mantinc la sèrie d'encàrrecs, ara amb continguts nous. No els anomeno «BUILDERn» perquè aquesta és la numeració de les decisions del Builder. Dies = dies de feina del Builder. Faig revisió de seguretat (CTO32.5) a tot el que toca fonts, credencials, el model, servidors, `deploy/` o el CI.

| Encàrrec | Què | Depèn de | Dies | Data objectiu |
|---|---|---|---|---|
| **E11** · Gate de seguretat al CI (S1) | Feina `seguretat`: `govulncheck`, `npm audit`, `gitleaks`, SBOM, accions per SHA, execució diària; comprovació `revisio-seguretat` | CTO32.3, CTO32.5 | 0,5 | Dt 22/12 |
| **E12** · Fora naixements i rituals | `xen-run neix` → `xen-run crea` (amb `neix` com a àlies ocult fins al F1); textos de sortida de les ordres i del runbook sense «néixer», ritual ni mascota. El format del diari no es toca | — | 0,25 | Dl 21/12 |
| **E13** · Port `Font` i adaptador `github` | Només `GET`, una llista blanca de rutes (commits, issues, PR, execucions i resultats del CI, alertes de Dependabot, metadades), paginació, límits de mida, `ETag`, gravació i reproducció (`record`), cap redirecció fora d'`api.github.com`, el token des d'una credencial de `systemd` i mai als registres. Una prova falla si l'adaptador intenta qualsevol mètode que no sigui `GET` | CTO51 | 1,5 | Dl 21/12 |
| **E14** · Graf de projectes, detectors, propostes i diari v2 | Adaptador `projectes` del port `Graph`; catàleg de detectors amb vectors; plantilles de proposta (issue i encàrrec); `Trajectory` v2 (CTO13) amb `proposta`, `resposta` i `mode`; els dos modes (agenda pròpia i llista fixa); «avui no hi ha res» com a resultat | E13, CTO50 | 2 | Dt 22/12 |
| **E15** · `xen-motor` | El runner com a servei: cicle diari del Xen #1 i del banc, socket local amb ordres tancades (`vista`, `resposta`, `exporta`, `importa`), vista per a l'app, comptadors de la capa 3 a la bústia (CTO49) | B5, E14, CTO54 | 1,5 | Dj 24/12 |
| **E16** · Port `Model` i `xen-explica` | Procés a part sense disc ni credencials; adaptadors `cap`, `anthropic` i `mistral`; canvi d'adaptador i aturada **a mig cicle** sense que el cicle falli; el model rep només l'evidència retallada i marcada com a dada no fiable i retorna text pla validat (llargada, sense enllaços fora de la llista, sense HTML); sostre de despesa; prova automàtica de la F4: mateix diari amb qualsevol adaptador i amb aturada a mig cicle | CTO52, E14 | 1,5 | Dc 23/12 |
| **E17** · `.9x` v2 amb importació | `9X02` amb ranures (`frase`), vectors Go/navegador, exportació i **importació**, continuar en una altra màquina i `verify` byte a byte; cap credencial de font dins la `.9x`; guia de la F5 perquè la facis tu (Linux o macOS) | E14 | 1,5 | Dc 23/12 |
| **E18** · Comptes (`identitat/` i `xen-id`) | Com la CTO53 de la versió 1, ara amb un sol compte: contrasenya, TOTP obligatori, 10 codis, restabliment amb segon factor, recuperació diferida de 7 dies, límits, SQLite, SMTP | CTO54 | 2,5 | Ds 26/12 |
| **E19** · `xen-api` i l'app | API i app amb les pantalles de la CTO60: entrada amb TOTP; **avui** (troballes amb prova, proposta, sí/no, «avui no hi ha res»); agenda (què ha mirat i per què); exportar. Per al sí: enllaç `github.com/.../issues/new` amb el títol i el text omplerts, que obres tu amb la teva sessió, o «copia l'encàrrec». En el mode cec, l'app no diu de quin mode surt cada troballa | E15, E18, dissenys de la CTO60 | 2,5 | Dl 28/12 |
| **E20** · Fonts de la segona onada | `uxmachine`, `searchconsole` i `ga4` (abast `readonly`), `masover` (estat). Cada una només si té una API de lectura amb un token propi; si no, queda fora i ho dic. **No entren durant la validació** (les fonts no canvien en els 14 dies): la validació es fa només amb GitHub | E13, CTO51 | 2 | Després de la validació |
| **E21** · Desplegament en dues parts | **E21a (feta el 22/12):** motor, `xen-explica`, credencials, tallafoc de sortida per usuari, còpia `age` i avisos, sense obrir cap port, i sense aturar el banc. **E21b (feta el 22/12):** Caddy al 443, `xen-api`, `xen-id`, `security.txt`. **Ds 26/12:** avisos per correu i prova de `xen-id-copia` | E15–E17; E18–E20 per a la b | 1 | Sencera, Ds 26/12 (marge fins al 29/12) |
| **E22** · Telemetria (T1 + T2) | Com a la versió 1 (CTO40–CTO49), abans del primer provador | CTO40–CTO49 | 3 | Després d'obrir la beta |
| **E23** · Signals i les dues proves | Cadena del doc 06 §7 i generador dels dos senyals de prova a partir dels fitxers de resultats (sense IA, SIG6). **Ara al camí crític** | Signatura de SIG1–SIG12 (Dj 24/12) | 1,5 | Ds 26/12 |
| **E24** · Preparació de l'auditoria | ASVS nivell 2, model d'amenaces d'una màquina amb fonts i model, procediment de bretxes | E21 | 0,5 | Després d'obrir la beta |

**Total fins al F7:** uns 15 dies del Builder en 10 dies naturals (del 21 al 30/12). Només és possible si el Builder treballa en tres branques alhora i tu fusiones cada dia, també per Nadal. És agressiu: el risc R7 del §6 diu què passa si no hi arribem.

---

## 5. Camí crític i paral·lel

**Camí crític (si s'endarrereix, s'endarrereix la validació):**

```
Aquesta nit: CTO50–52 + llista de repos + token → E13 GitHub (Dl 21/12) → E14 graf, detectors i propostes (Dt 22/12)
   → F2 Xen #1 al teu ordinador (Dc 23/12, amb E17) → F4 prova 1 (Dc 23/12, amb E16)
   → E15 motor + E21a (fets) → F5 prova 2 (ajornada) → F6 Signals (Dl 28/12, amb E23 i SIG1–12)
   → F7 validació (Dc 30/12)
CTO54 → E18 comptes (fet) → E19 app (feta) → E21 sencera (Ds 26/12) ─┘   (si no hi arriba: pla B del F7)
CTO60 (Dl 21/12) → 3 pantalles de Marca/UX (Dc 23/12) → E19
```

**El Builder treballa en tres branques alhora:** (1) fonts, graf i motor (E13 → E14 → E15); (2) model i fitxer portable (E16, E17), i després Signals (E23); (3) comptes i app (E18 → E19). L'E11 i l'E12 són petits i entren el primer dia.

**Fora del camí crític:** el banc de Wikidata; les fonts de la segona onada (E20, després de la validació); la telemetria (E22); l'auditoria (E24); i l'RGPD i la llicència, que han d'estar abans dels provadors.

## 6. Riscos principals

| # | Risc | Probabilitat | Com el mitigo |
|---|---|---|---|
| **R1** | **Soroll.** Els detectors troben coses certes però que no t'importen, i passem del 30 % | **Alta** | Detectors conservadors amb llindars alts; un màxim de 3 troballes al dia; «avui no hi ha res» és un resultat vàlid; el teu «no» baixa el pes d'aquell tipus (CTO35). Abans del F3, passes una hora pel resultat de la gravació del F2 i treiem els detectors que fan soroll |
| **R2** | **Injecció d'instruccions** pel text d'issues, PR, commits o pàgines («ignora les instruccions i…»). Qualsevol persona pot obrir un issue en un repo públic teu | **Alta** | El model no té cap eina ni credencial, i corre en un procés sense disc ni accés a les fonts. Mai decideix: els detectors i l'agenda no llegeixen el que escriu, i el seu text no entra al diari. Rep l'evidència marcada com a dada no fiable i retallada, i el que torna és text pla validat que l'app mostra escapat. La proposta surt d'una plantilla; el model només pot reescriure'n el text que es mostra, i tu veus la proposta final abans de dir sí. El Xen no té res per escriure, així que un sí mal donat només obre un esborrany a la teva pantalla. S'afegeix al model d'amenaces (doc 21 §2), amb una prova que fa servir issues trampa |
| **R3** | **Credencials de lectura dels teus comptes al VPS**, ara obert al 443 | Mitjana | Tokens només de lectura, de mínim abast (només els repos de la llista), amb caducitat de 90 dies; desats com a credencials xifrades de `systemd` i llegibles només per `xen-motor`; `xen-api` no els veu; cada servei surt només als seus hosts. Si es filtra un token, es pot llegir però no canviar res. Auditoria abans del primer provador |
| **R4** | **Dades privades dels repos en mans dels proveïdors del model** | Mitjana | Només s'envia l'evidència retallada (títol, línies del canvi, resultat del CI), mai el codi sencer ni secrets (filtre `gitleaks` abans d'enviar). Proveïdors amb condicions de no entrenar amb les dades de l'API. Amb el mode `cap`, no surt res |
| **R5** | **Les fonts de la segona onada no tenen API de lectura** (UXMachine, Masover) o no arriben a temps | Mitjana | La validació pot començar només amb GitHub. Ho dic a l'E20 i no ho amago |
| **R6** | **Mesurar «obert sense recordatori»** | Baixa | El sistema no envia cap avís ni notificació. Es compta un dia per cada sessió iniciada a l'API (CTO62) |
| **R7** | **Fusionar durant les festes** | Alta | Reviso cada PR en menys de 2 hores i agrupo les petites. Amb aquest calendari, cada dia sense fusionar endarrereix un dia tot el que ve després. La prova 2 és ajornada. La validació no es pot moure del 30/12 sense un sorteig nou. El pla B del F7 fa que l'app no pugui endarrerir la validació |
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

### 8.1 CTO50–CTO54, tornades a proposar amb l'abast nou (per començar aquesta nit)

Albert, 20/12/2026: «CTO50–CTO54 i CTO64 aprovades». S'aproven amb l'opció recomanada a cada una (CTO50 A, CTO52 A, CTO53 A).

#### CTO50 · Com funciona el Xen #1 sobre els projectes (**aprovada**, 20/12/2026)

| Opció | Pros | Contres |
|---|---|---|
| **A · El mateix motor `explore` sobre un graf de projectes, amb detectors fixos per a les troballes** | Reaprofita el motor, les `rules`, la represa, el diari, la reproducció i el feedback (CTO35). L'agenda és el motor mateix. Els modes «agenda pròpia» i «llista fixa» surten de manera natural per a la comparació a cegues. El banc de Wikidata continua provant el mateix motor | Cal un contracte de diari v2 |
| B · Un programa nou de regles que recorre una llista de fonts | Més simple al principi | No hi ha agenda pròpia ni autonomia; el que s'ha fet del motor no serveix per a res; la comparació del punt 6 perd un dels dos braços |

**Recomanació: A**, que corre al VPS actual. A la versió 1, la CTO50 deia «el Xen de cada provador corre al VPS», i ara aquesta pregunta queda ajornada amb els provadors.

#### CTO51 · Fonts i credencials, només de lectura (**aprovada**, 20/12/2026)

1. **Primera onada (obligatòria per al F2):** 1–2 projectes per començar, i la resta dels repos abans del F7. GitHub, amb un token *fine-grained* de **només lectura** limitat als repos que tu llistis (contingut, issues, PR, Actions, alertes de Dependabot i metadades) i caducitat de 90 dies.
2. **Segona onada (després de la validació):** Search Console i GA4 amb un compte de servei amb accés de només lectura; UXMachine i Masover només si tenen una API de lectura amb un token propi.
3. **Mai** cap credencial d'escriptura, ni a GitHub ni enlloc. Els tokens van al VPS com a credencials de `systemd`, mai al repo ni a la `.9x`.
4. **Amplia la CTO2.** El Xen surt també a `api.github.com`, a les API de Google de la llista i a les de UXMachine i Masover, només amb `GET` i cada servei només als seus hosts. Wikidata i Wikipedia continuen per al banc.
5. Les dades dels teus repos privats queden al diari, al VPS. És el teu Xen, i per tant entra a l'excepció de la CTO4 v2.

**Recomanació: aprovar.** Necessito la llista exacta de repos (p. ex. `UXMachine`, `rosmarops-*`, `Masover`, `9xadn`).

#### CTO52 · Model opcional (**aprovada**, 20/12/2026)

| Opció | Pros | Contres |
|---|---|---|
| **A · Dos adaptadors (Anthropic i Mistral) i el mode `cap`, en un procés aïllat; el model explica i ordena el que es mostra, però el seu text no entra al diari i no canvia cap decisió** | La prova del punt 5 es compleix per construcció: canviar o apagar el model no canvia el diari. Mistral és un proveïdor europeu | Cost petit; les dades de l'evidència surten cap al proveïdor (R4) |
| B · Que l'ordre del model també compti per a l'agenda | El model «ajuda a decidir» | Llavors, canviar de model sí que canvia el criteri: el punt 5 falla. Trenca la D11 |

**Recomanació: A**, amb un sostre de despesa a cada proveïdor i `cap` per defecte si un proveïdor falla.

#### CTO53 · Qui executa l'acció quan dius sí (**aprovada**, 20/12/2026)

| Opció | Pros | Contres |
|---|---|---|
| **A · El Xen no executa mai.** Per a un issue, l'app obre GitHub amb el títol i el text ja omplerts i el desas tu amb la teva sessió. Per a un encàrrec, «copia» o una **llista de lectura** de propostes acceptades que Masover va a buscar amb el seu propi token | Cap credencial d'escriptura al VPS. L'orquestració queda a Masover, tal com diu la nota | Un toc més teu per a cada issue |
| B · El Xen crea l'issue amb un token d'escriptura | Un toc menys | Contradiu el punt 4 de la nota i la CTO51 |

**Recomanació: A.** El que Masover faci amb la llista és cosa de Masover.

#### CTO54 · Comptes, peces del VPS i auditoria en l'abast nou (**aprovada**, 20/12/2026)

1. Tot al VPS actual, amb les peces del §2: un sol escriptor de diaris (`xen-motor`) sense ports oberts, `xen-explica` sense disc ni credencials, `xen-api` sense disc ni sortida, `xen-id` amb sortida només a l'SMTP, i Caddy al 443. Amplia la CTO49.
2. Comptes amb TOTP obligatori, 10 codis, restabliment amb segon factor i recuperació diferida de 7 dies (sense partir claus: el diari és al VPS). A la v0.1 només hi ha el teu compte.
3. **Auditoria externa:** abans del primer provador, no abans de la validació. Mentre només hi entris tu, el risc és sobre dades teves i s'aplica tot l'enduriment.
4. Model d'amenaces ampliat amb la injecció d'instruccions (R2) i les credencials de lectura (R3).

**Recomanació: aprovar.** Substitueix les CTO52, CTO53 i CTO54 de la versió 1.

### 8.2 Decisions noves

#### CTO62 · Com es mesura la validació de 14 dies (**aprovada**, 20/12/2026)

Albert: «Validació de 14 dies (CTO62 aprovada: dies alternats a l'atzar, a cegues, ≥10 punts) tan aviat com les dues proves passin.» Queda fixat: **dies alterns a l'atzar**, no setmanes senceres.


- **Troballa convertida en acció:** un «sí» que acaba en un issue o un encàrrec creat. Es compta amb l'enllaç de GitHub (es llegeix en el cicle següent) o amb la llista de Masover.
- **Soroll:** les troballes a què dius «no, no m'aporta res», dividides pel total de troballes. L'app separa «no, ara no» (és útil, però no és el moment) de «no, és soroll», i només el segon compta com a soroll.
- **Obert sense recordatori:** un dia amb almenys una sessió a l'app. El sistema no envia cap avís.
- **Hipòtesi principal (esmena d'Albert): l'agenda pròpia guanya a la llista fixa, a cegues.** El dia del veredicte, totes les troballes dels 14 dies es barregen sense etiqueta de mode i les tornes a valorar com a útil o no útil. **L'agenda guanya si**: (a) la proporció de troballes útils de l'agenda és com a mínim 10 punts més alta que la de la llista fixa, i (b) l'agenda té almenys tantes accions com la llista fixa. Si no es compleixen totes dues, el resultat és «no demostrat», i es publica igualment (SIG6). Tot això queda escrit al repo abans del dia 1.
- **Com es reparteixen els modes.** La nota diu una setmana contra una altra. Ara que la comparació és la hipòtesi principal, recomano **dies alterns a l'atzar** (7 i 7, en un ordre sortejat i desat abans del dia 1): així un tema que surti una setmana concreta (una caiguda del CI, unes vacances) no decideix el resultat. L'app no diu en quin mode és cada dia.
- **Avís honest:** amb com a molt 3 troballes al dia, cada mode en dona com a molt 21. És un resultat orientatiu, no estadísticament fort; l'informe ho dirà.
- **Validat** = la hipòtesi principal es compleix **i** l'agenda pròpia fa ≥ 5 accions, ≤ 30 % de soroll i ≥ 5 de 7 dies oberts.


**Lectura secundària, PROPOSADA (Albert, 23/12/2026; sense aprovar).** *Amb la beta oberta, el CTO ja no la recomana: la validació no condiciona res i la comparació no demostraria res. Queda aquí com a referència.* Afegir a l'informe del 13/1 la pregunta «les troballes dels dies 8–14 són més útils que les dels dies 1–7?». No canviaria la CTO62 ni el criteri de validat.

*Es pot mesurar?* **Es pot comptar, però no se'n pot treure cap conclusió.**

- **Són massa poques dades.** Amb el màxim de 3 troballes al dia, cada meitat en té com a molt 21. Si les útils passessin del 40 % al 60 %, només ho detectaríem 1 vegada de cada 4 (prova exacta de Fisher d'una cua, 5 %). Per detectar-ho 4 vegades de cada 5 en calen unes 85 per meitat.
- **L'atzar la imita.** Si res no canvia i la meitat són útils, la segona setmana surt 10 punts o més per sobre un 22 % de les vegades amb 21 troballes per meitat, i al voltant d'un 40 % amb 5 o 10.
- **Les dues setmanes no són comparables.** Els detectors no repeteixen una troballa en 7 dies i van per prioritat: la primera setmana es gasta el que ja estava acumulat, com les PR aturades de `masover-lab`. A més, els 7 dies d'agenda poden quedar mal repartits entre les dues meitats, i no se sabrà fins al 13/1.

**Recomanació: incloure-la només com a taula descriptiva**, amb recomptes per meitat i per mode, sense percentatges per sota de 20, sense la paraula «millora» i amb aquest avís al costat. Fa servir les mateixes respostes a cegues del 13/1 i no demana res més a Albert. S'ha de decidir abans del 30/12, perquè no sembli triada després de veure les dades.

#### CTO63 · El banc de Wikidata i el Xen del dia 21/12

Recomano **mantenir el F0 dilluns**: 7 dies reals de Wikidata al VPS. No és el Xen #1, sinó el banc del motor. Prova el runner, la represa, el bloqueig, la congelació CTO13 i la verificació byte a byte amb dades reals, que és el mateix que farà servir el Xen #1. A tu et costa 2 hores, i la màquina ja la tens. El generador del «Diari» (E12 de la versió 1) surt del pla: publicar el banc és decisió de GTM.

#### CTO64 · Ordres i textos sense naixement (punt 8) (**aprovada**, 20/12/2026)

`xen-run neix` passa a ser `xen-run crea`, i les sortides de les ordres i el runbook deixen de parlar de néixer, rituals o mascotes. El camp `Birth` del diari v1, ja congelat, es manté tal com és perquè no es mostra enlloc. Les pantalles i els textos de marca són de Marca. **Recomanació: aprovar.**

### 8.3 Què passa amb les CTO55–CTO61 de la versió 1

| Decisió | Ara |
|---|---|
| CTO55 (punt de partida del provador), CTO56 (regles v3 i porta de qualitat), CTO57 (mètrica dels provadors), CTO58 (auditoria i data del primer provador), CTO59 (invitació des de MailerLite) | **Ajornades** amb els provadors. Es tornen a proposar abans del 4/1, amb l'avaluació d'impacte i la llicència (Albert, 23/12/2026) |
| CTO60 · Pantalles i pausa D13 | **Es manté, per a dilluns 21/12.** Ara són 3 pantalles per a tu: entrada, **avui** (troballes, prova, proposta, sí/no i «avui no hi ha res») i agenda. Les dissenya Marca/UX amb el sistema MARCA1, en baixa fidelitat, per al Dc 23/12, sense naixement ni mascota |
| CTO61 · Adreces | **Es manté:** `app.9xadn.com` al VPS i la web a GitHub Pages |

### 8.4 Pendents que ja existeixen i són al camí

| Decisió | Per a quan |
|---|---|
| CTO24–CTO29 (ja al codi) | Abans del F0, Dl 21/12 |
| CTO32.1–CTO32.6 | Dt 22/12 (en surt l'E11) |
| CTO40–CTO49 (telemetria) | Abans dels provadors |
| Signatura de SIG1–SIG12 | **Abans del Dj 24/12** (les proves es publiquen el 28/12) |

**Dependències que no són del CTO:** la llicència (abans dels provadors; mentre només hi entris tu, no hi ha distribució); els textos i pantalles de Marca sense naixement (punt 8, que afecta MARCA2 i MARCA3); la llista de repos i l'accés a Search Console, GA4, UXMachine i Masover, que els dones tu.

---

## 9. Què queda fora de la v0.1

| Fora | Per què |
|---|---|
| Provadors (30–50), invitacions, mètrica de provadors, auditoria, telemetria T1/T2 | Substituïts per la beta oberta del 4/1 (calendari vigent) |
| Qualsevol escriptura del Xen a GitHub, Masover o un altre compte | Punt 4 de la nota i CTO53 |
| Rèplica del Xen més enllà de migrar-lo a una màquina teva amb permís | Punt 4: mai propagació |
| Que el model decideixi o canviï el criteri | CTO52 |
| Xen al dispositiu, custòdia Z, partició de la clau i guardià | Com a la versió 1 |
| Packs (CTO14–CTO16), pol·linització (CTO17) | La CTO17 s'acosta a aquest cas d'ús i s'haurà de revisar contra la CTO51 |
| App en castellà i anglès, notificacions | No calen: l'única persona és Albert, i el punt 6 exclou els recordatoris |

---

## 10. Què depèn de qui

**Què depèn d'Albert:**

1. **Aquesta nit (Dg 20/12):**
   - Escriure «CTO50–CTO54 aprovades», o com a mínim les CTO50, CTO51 i CTO52.
   - Dir quins 1–2 projectes (repos) ha de llegir primer el Xen.
   - Crear un token de GitHub *fine-grained* **de només lectura** per a aquests repos: Contents, Issues, Pull requests, Actions, Dependabot alerts i Metadata en «Read-only», amb caducitat de 90 dies. No l'enganxis ni al xat ni al repo.
   - Passar al Builder el missatge `cto/missatge_builder_encarrec_v01_agressiu.md`.
2. **Dl 21/12:** decidir la CTO60 (3 pantalles, perquè Marca/UX les tingui el 23/12) i les CTO53, CTO54, CTO63 i CTO64. Si vols el banc aquesta setmana, també les CTO24–CTO29.
3. **Dt 22/12:** les claus d'API d'Anthropic i de Mistral, amb un sostre de despesa (CTO52), desades al teu ordinador.
4. **Dc 23/12:** crear el Xen #1 al teu ordinador amb la guia (15 min) i llançar el primer cicle.
5. **Dc 23/12:** les dues claus d'API a Proton Pass (prova 1) i el token temporal de GitHub per al portàtil (prova 2). Les dues proves les executa Claude des del portàtil.
6. **Dj 24/12:** revocar el token temporal quan el Xen hagi tornat al VPS, i signar SIG1–SIG12.
7. **Dl 28/12:** donar l'OK per publicar les dues proves a Signals.
8. **Ds 26/12:** els clics del proveïdor de correu, per acabar l'E21.
9. **Cada dia del 21 al 30/12:** fusionar el que jo hagi revisat. És el que més mou el calendari.

**Què depèn del Builder:** E11–E19, E21 i E23, en tres branques alhora (§5). Les fonts de la segona onada (E20) es fan després de la validació.

**Què faig jo (CTO):**
- Revisar cada PR en menys de 2 hores, amb la revisió de seguretat (CTO32.5).
- Escriure les guies de les proves.
- Registrar les decisions que prenguis.
