# 30 · Encàrrec E25: canviar les fonts del Xen #1 (entra el 25/12)

23/12/2026 · CTO (Claude) · Estat: **aprovat** (Albert, 23/12/2026, punt 3 del calendari accelerat). Base: CTO51, CTO65 i CTO66 ([doc 26](26_diari_v2_projectes.md)) i CTO62 bis. L'aprovació es registra a la fila CTO51-fonts del registre de decisions, en una altra PR.

## 0. En poques paraules

- **Fonts noves:** `qtorb/masover-lab` i `qtorb/rosmarops`. **Surt** `qtorb/rosmarops-web`, perquè amb quatre repos el pressupost de 40 peticions no arriba (§1). El Xen es queda amb tres.
- **Falta l'ordre.** Confirmat al codi de `main` (40289ad): el validador i la vista ja entenen l'esdeveniment `fonts`, però cap ordre l'escriu. A més, falta crear l'àncora de cada repo nou.
- **Dates:** a `main` el **Dj 24/12**; al VPS el **Dv 25/12**, després que la prova 2 hagi passat. A partir del **30/12 a les 04:00 UTC** no es canvia res fins al 13/1.
- **Soroll previst:** en mode llista, `pr_aturada` ho omple gairebé tot (§4).

## 1. El pressupost

En mode llista, cada repo gasta com a màxim **11 peticions**: repo, execucions, commits, 5 commits amb fitxers, PR, issues i alertes.

| Fonts | Màxim | Hi arriba? |
|---|---|---|
| 4 (amb `rosmarops-web`) | 44 | **No.** Els repos es llegeixen per ordre alfabètic, i `rosmarops-web`, l'últim, es podria quedar sense PR, issues ni alertes |
| **3 (sense `rosmarops-web`)** | **33** | **Sí**, amb 7 de marge |

**Comprovat el 23/12** amb una simulació: el codi de `main`, un Xen d'un sol ús i lectures reals de GitHub, fora del VPS. Els tres repos tenen més de 5 commits en 7 dies, i cada cicle en mode llista fa 33 peticions. El sostre no es toca.

**Límit que ja hi era:** de cada llista només es llegeix una pàgina de 30. De les 93 PR obertes de `masover-lab`, el Xen en veu les 30 creades més recentment.

## 2. Què ha de fer el Builder (E25)

1. **`xen-run fonts --data DIR --xen ID --font github:OWNER/REPO [--font …]`**
   - `--font` dona la **llista sencera** nova, amb les mateixes regles que `crea`: minúscules, ordenada, sense repetits i d'1 a 20.
   - Escriu un sol esdeveniment `fonts`, fora de cicle, amb el bloqueig del Xen. Si la llista és la que ja hi ha, no escriu res i ho diu.
   - **Del 30/12/2026 al 12/1/2027 (UTC, tots dos inclosos) es nega sempre** (`fonts_congelades`) i no escriu res. Les dates són dins del programa, i el refús és a la funció d'`app/`, no a l'ordre. **No hi ha cap opció, variable ni fitxer** que el tregui, i no cal passar el sorteig (condició d'Albert, 23/12).
   - No fa cap petició de xarxa. Escriu a la sortida la llista d'abans i la de després.
2. **Àncores.** Un repo que entra per primer cop rep la seva àncora (`By: person`, `Seq` = el de l'esdeveniment `fonts`). Un repo que surt conserva la seva, i si torna no se'n crea cap altra. Avui `AppendV2` només afegeix esdeveniments i nodes, i `Validate` rebutjaria un repo sense àncora. La derivació ha de ser una funció pura de `projectes`, en un sol lloc.
3. **`identitat`.** Avui compara tota la capçalera, àncores incloses. Després d'afegir una font, `--conte` diria «no» amb qualsevol còpia anterior del mateix Xen. Ha de quedar així:
   - `--conte` accepta que les àncores velles siguin un prefix exacte de les noves, si les afegides tenen un `Seq` posterior a l'últim esdeveniment de la còpia i la resta de la capçalera és idèntica;
   - el SHA-256 de la capçalera es calcula només amb les àncores de `Seq` 1, i el del Xen #1 d'avui no canvia;
   - `importa --substitueix`, quan es faci, segueix la mateixa regla.
4. **`verify --sorteig` també ho comprova.** Un esdeveniment `fonts` amb data dins dels 14 dies del sorteig dona `verify_mismatch`. Així, encara que algú l'escrigui amb un altre programa, el veredicte ho detecta.
5. **`--permet`.** Un fitxer versionat, `deploy/xen-v2.conf`, amb la línia `tick` del servei i els tres `--permet`. Avui només existeix al VPS. Posa al dia les seccions 12.2 i 13 del [runbook 01](../ops/01_vps_dia0.md).
6. **`xen-ordres` i `xen-api` no han de poder cridar `fonts`.** Una prova ho comprova.
7. **Cap canvi** al format del registre, als vectors, a `projectes-v1`, a `detectors-v1` ni al pressupost. Els vectors han de passar sense tocar-los.

**Criteris de superació**

| # | Criteri |
|---|---|
| F1 | De 2 fonts a 3 (n'entren dues i en surt una): `verify` acaba amb codi 0 abans i després, i també després d'un cicle en cada mode |
| F2 | El cicle següent no fa cap petició al repo que ha sortit, i en mode llista llegeix els tres que hi ha |
| F3 | Es pot respondre una proposta antiga d'un repo que ja no és a les fonts, i `verify` passa |
| F4 | Amb el rellotge al 30/12/2026 i al 12/1/2027, `fonts` es nega amb qualsevol combinació d'opcions i el registre queda igual byte a byte. El 29/12 i el 13/1 funciona. Un `fonts` escrit a mà dins dels 14 dies fa fallar `verify --sorteig` |
| F5 | `tick` amb una font fora de `--permet` dona `font_no_permesa` sense fer cap petició |
| F6 | `identitat --conte` diu «sí» amb una còpia d'abans del canvi, i «no» amb un registre bifurcat |
| F7 | Un repo que surt i torna no duplica l'àncora |
| F8 | Una `.9x` exportada després del canvi s'importa en una carpeta buida amb el mateix hash |

**Respostes a les quatre preguntes del Builder** ([PR 143](https://github.com/qtorb/9xadn/pull/143), §1)

| # | Pregunta | Resposta |
|---|---|---|
| 1 | Com sap l'ordre que és dins dels 14 dies? | Amb les **dates dins del programa**, sense cap opció. Si algun dia cal un sorteig amb una altra data, es canvien al codi, amb revisió. El fitxer del sorteig només serveix a `verify`, com a segona comprovació |
| 2 | Un repo afegit pot quedar sense àncora? | **No.** `checkAnchors` ja ho rebutja («repo … without its anchor»). Rep la seva, com diu el punt 2. És l'únic canvi permès a la capçalera. Per a l'agenda, un repo nou no ha tingut mai cap cicle i passa al davant; si n'hi ha dos, desempata la llavor |
| 3 | Què passa amb un repo que surt? | **D'acord amb la teva proposta:** no s'esborra res, no s'hi torna a llegir, i `resposta` i `fet` continuen valent. Una proposta de tipus issue ja acceptada d'aquell repo no tindrà `accio` automàtica, perquè el Xen ja no en llegeix els issues |
| 4 | Cal pausa? Comprova el token? | **D'acord:** ni pausa ni xarxa. Pren el bloqueig, com `resposta`, i també funciona en pausa. El token es prova a part, abans d'entrar (§3, pas 2) |

**Revisió.** `cmd/xen-run`, `app/` i `projectes/` no són a la llista de camins sensibles, però aquest canvi decideix què pot llegir el Xen. Per tant, **cal la revisió del CTO i l'etiqueta `seguretat-revisada`** abans de desplegar. Les decisions noves del Builder comencen a la primera BUILDER lliure.

## 3. L'entrada al VPS: Dv 25/12

**Condicions.** Si en falta una, no s'entra:
- la prova 2 ha passat, inclosos els passos 13 a 15 del [doc 29](29_encarrec_prova_migracio.md);
- l'E25 és a `main`, revisat i amb l'etiqueta;
- el token del VPS pot llegir els dos repos nous.

Si la prova 2 torna a les dates del 26–28/12, les fonts entren després del seu últim pas. **Límit: el 29/12.** Si aquell dia no hi són, la validació comença amb les dues fonts d'ara o bé Albert la mou; no s'afegeix res a mig camí.

| Pas | Què | Passa si |
|---|---|---|
| 1 | `identitat` i una còpia `.9x` nova | Hash apuntat, el cicle del 25 fet i el Xen no és en pausa |
| 2 | Provar el token amb `systemd-run` i la credencial: per a cada repo nou, el repo, els commits, les execucions, les PR, els issues i les alertes. Només s'escriu el codi HTTP | Tot 200 |
| 3 | Instal·lar el `xen-run` de `main` i comprovar-ne el SHA-256. Guardar el binari vell | `verify` amb codi 0 |
| 4 | **Guardar còpia de `v2.conf` i de `/usr/local/sbin/xen-canvi-sorteig`.** Comprovat el 23/12: el 29/12 a les 12:00 UTC aquest guió reescriu `v2.conf` sencer amb un text fix que només té els `--permet` de les dues fonts velles. Sense corregir-lo, tots els cicles de la validació donarien `font_no_permesa` | Les dues còpies existeixen |
| 5 | Afegir els `--permet` nous a `xen.service.d/v2.conf`, sense treure'n cap, i `daemon-reload` | `systemctl cat xen.service` els ensenya |
| 6 | `xen-run fonts` amb les tres fonts | Llista de després = les tres |
| 7 | Treure el `--permet` de `rosmarops-web` de `v2.conf`, posar els tres `--permet` nous al text fix de `xen-canvi-sorteig` i `daemon-reload` | Els `--permet` de `v2.conf` i els del guió són iguals, i són exactament les tres fonts. La resta del guió no canvia |
| 8 | `verify`, `identitat --conte` amb la còpia del pas 1 i còpia `.9x` nova | Codi 0 i «sí» |

**Per què aquest ordre:** el `--permet` s'obre abans i es tanca després. Així, un tall a mig camí no deixa mai el servei amb `font_no_permesa`.

**Marxa enrere, fins al 29/12:** tornar a posar el `--permet` de `rosmarops-web` a `v2.conf` i a `xen-canvi-sorteig`, i executar `fonts` amb la llista vella. Queda al registre com un altre esdeveniment, i no s'esborra res. **El binari vell no serveix per tornar enrere:** llegeix les fonts de la capçalera, no les que hi ha en vigor.

**El 29/12, després de les 12:00 UTC:** tornar a mirar `systemctl cat xen.service`. Hi ha d'haver `--sorteig`, cap `--mode` i els tres `--permet`. És l'última comprovació abans del cicle del 30/12.

## 4. Soroll: què s'ha de veure i què ja sabem

**Simulació del 23/12:** 7 dies seguits amb les dades d'avui congelades i sense cap resposta d'Albert.

| Mode | Propostes en 7 dies | `ci_vermell` | `pr_aturada` | Altres |
|---|---|---|---|---|
| Llista | 21 (el màxim, 3 al dia) | 4 | **17** | 0 |
| Agenda | 7 | 4 | 3 | 0 |

- **`pr_aturada` ho omple gairebé tot en mode llista** a partir del segon dia. Totes surten de `masover-lab`: 68 de les 93 PR obertes no són esborranys i fa 7 dies o més que no es mouen.
- **Tres dels quatre `ci_vermell` són vells:** workflows de `masover-lab` que van fallar entre el 26/11 i el 4/12 i no s'han tornat a executar. El quart és real i recent: la publicació de `rosmarops` del 22/12.
- **Les alertes no es llegeixen.** Dependabot alerts està desactivat als dos repos nous, i cada lectura dona una `font_fallida`.
- **Els cicles del 26 al 29/12 són en mode agenda**, que mira un sol repo al dia. El soroll del mode llista no s'hi veuria. Per això, aquells dies es repeteix aquesta simulació en mode llista, fora del VPS.

**Què es diu el 28/12:** quantes propostes de cada detector, quantes de repetides o velles, peticions i fallides per cicle, en agenda (real) i en llista (simulada). El cicle del 29/12 es mira aquell mateix matí.

**Com es pot reduir sense tocar detectors ni criteris:** tancar o passar a esborrany les PR de `masover-lab` que ja no serveixen, i respondre `soroll` als `ci_vermell` vells, que els silencia 30 dies. Limitar `pr_aturada` seria una taula de detectors nova en un Xen que ja té la seva fixada a la capçalera: no es recomana a set dies de la validació.
