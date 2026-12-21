# 22 · E15 · La vista per a l'app

21/12/2026 · Builder (Claude). Albert ha triat «Primer la vista E15»: abans de l'E19 (`xen-api` i les pantalles), la vista que les pantalles Avui i Agenda del lliurament 10 (MARCA36) necessiten. La vista surt del registre v2 i el doc 25 la posa a l'E15 («vista per a l'app»).

Aquesta PR fa **només la vista**. El servei amb socket local (`vista`, `resposta`, `exporta`, `importa`) i els comptadors de la capa 3 queden per a una PR a part. La vista no toca el format del registre v2, ni els vectors, ni la xarxa. Totes les proves fan servir dades sintètiques.

## 1. Què hi ha

| Peça | On | Què fa |
|---|---|---|
| Paquet `vista` | `vista/vista.go` | Projecció pura (sense E/S, rellotge ni xarxa) del registre v2 i del seu magatzem de nodes sobre un dia: `Build(t, store, Options{Day, Blind, Until}) Day`. Llegeix i no canvia res. A `arch_test.go`, és domini i només pot importar `projectes` i `detect` |
| `xen-run vista` | `cmd/xen-run/vista.go` | `xen-run vista --xen ID [--day N] [--sorteig F [--empremta F]]`: escriu el JSON del dia (per defecte, avui segons el rellotge). Amb `--sorteig`, comprova primer l'empremta, com les altres ordres. No escriu res |
| Proves | `vista/vista_test.go`, `cmd/xen-run/vista_test.go` | Mode cec, textos i acció preparada, respostes, pausa, només lectura |

## 2. El contracte (versió 1)

Un objecte per dia. Les claus van en català perquè l'app és en català.

| Clau | Avui | Agenda | A cegues |
|---|---|---|---|
| `versio`, `xen`, `data` (AAAA-MM-DD, UTC), `cicle` | capçalera | capçalera | sí |
| `estat`: `troballes`, `res`, `sense_cicle` o `pausa` | quina targeta es mostra | — | sí |
| `projectes`: repos del Xen aquell dia | «N projectes» | — | sí |
| `troballes` (fins a 3): `repo`, `tipus`, `titol`, `perque`, `prova`, `enllacos`, `plantilla`, `accio`, `resposta`, `fet`, `issue`, `marca` | targetes amb «Per què ho he mirat:», «Prova: …», «Sí» i «No» | — | sí |
| `per_fer`: troballes sense resposta ni acció | «N coses per fer» | — | sí |
| `fallides`: `codi` i, fora del sorteig, `repo` | «No he pogut llegir X. Ho torno a provar demà.» | — | només el codi |
| `pausa.des_de` | «El teu Xen està en pausa» | — | sí |
| `mirats`, `llegit` (nodes per tipus) | «N projectes mirats», «Avui no hi ha res» amb xifres | — | **no** |
| `agenda.mirat` (`que`, `perque`, `resultat`) i `agenda.no_mirat` (`repo`, `perque`) | — | «Avui he mirat», també el que no | **no**: `amagada.fins` |
| `mode`, `peticions` | — | — | **no** |

L'acció preparada (`accio`):

- **Issue:** `url` és `https://github.com/OWNER/REPO/issues/new?title=…&body=…`. El cos acaba amb la línia `xen-proposta: <marca>`, que el cicle següent troba per escriure l'`accio` (BUILDER170). L'issue la desa la persona; el Xen no escriu mai (CTO53).
- **Encàrrec:** `text` és el text per copiar.

## 3. Decisions del Builder (les aprova Albert; fusionar no les aprova)

| # | Decisió | Per què |
|---|---|---|
| BUILDER219 | El títol de la troballa, el «per què», la prova i l'acció surten **només del detector i dels camps del registre** (ID, números i dies). El títol del node (text de la font, no fiable) no entra mai a la vista. L'única excepció és el camí del fitxer de l'`issue_fitxer_canviat`: surt dels `Paths` de l'issue, que ja han passat `ValidPath` | És la proposta del lliurament 10 («el títol de la troballa surt sempre del detector»). Així la vista no porta text de tercers a la pantalla ni a l'issue preparada |
| BUILDER220 | **Aprovada per Albert el 21/12/2026** («Amaga l'Agenda»). **A cegues** (amb `--sorteig`, fins a l'últim dia del sorteig segons el rellotge, com la BUILDER201) la vista no diu el mode, ni les peticions, ni quants repos o nodes ha llegit, ni l'agenda, ni el repo de cada `font_fallida`. Diu les troballes, les respostes, el codi de cada fallida i la pausa. L'Agenda mostra `amagada.fins` | Un cicle `agenda` i un de `llista` llegeixen coses diferents: qualsevol d'aquestes dades delataria el mode (CTO62 bis). La prova és que dos cicles, un de cada mode i amb les mateixes propostes, donen la mateixa vista byte a byte. **Conseqüència:** durant els 14 dies l'Agenda no es veu; a partir de l'endemà de l'últim dia del sorteig, es veu la de tots els dies |
| BUILDER221 | La vista dona la **data i no l'hora**. Les pantalles mostren «06:00» i l'hora de la fallida i de la pausa, però el registre v2 només guarda el dia | No es toca el format del registre v2. Si cal l'hora, ho ha de decidir el CTO: un camp nou al registre o una nota a part, fora del registre |
| BUILDER222 | Sense `--sorteig`, la vista no és cega, com `show` i `verify` (BUILDER199). El servei de la validació sempre ha de portar `--sorteig` | Sense el sorteig, el programa no sap quins són els 14 dies |
| BUILDER223 | `estat` és `pausa` si el Xen està en pausa al final del dia, encara que aquell dia hi hagi hagut un cicle; les troballes del cicle es continuen donant. `sense_cicle` vol dir que aquell dia no hi ha cicle | L'app decideix si mostra la pausa sola (com a la maqueta) o també les troballes |
| BUILDER224 | Agenda en mode `agenda`: primer el repo d'on surt el camí («el projecte que fa més dies que no miro»), i després cada `pas` («hi arribo des de X (grup)») i cada `torna`. En mode `llista`: un apartat per repo, amb el que ha llegit. `no_mirat`: els repos que el cicle no ha tocat, amb «se m'han acabat les lectures d'avui» si el pressupost ha tallat, o «el camí d'avui no hi ha arribat». Una troballa que cap pas no ha tocat es marca a l'apartat del seu repo | És el que el registre permet dir sense inventar res |
| BUILDER225 | Els textos de les troballes, del «per què» i de l'agenda són una **proposta del Builder**. MARCA36 aprova els textos fixos de les pantalles, no aquests | Els ha de revisar Marca (to, MARCA19 i MARCA28). Viuen en un sol lloc (`vista/vista.go`) i no entren a cap hash ni vector |
| BUILDER226 | La URL de l'issue es codifica a mà (RFC 3986, caràcters no reservats), sense `net/url` | El domini no importa res de xarxa (`arch_test.go`). La prova la descodifica amb `net/url` i comprova el títol, el cos i la marca |

## 4. Punts oberts

- **Agenda durant els 14 dies** (BUILDER220): Albert ha decidit amagar-la (21/12).
- **Hora** (BUILDER221): decisió del CTO.
- **Servei amb socket local** de l'E15 i comptadors de la capa 3: en una PR a part.
- **E19** (`xen-api` i pantalles) llegirà aquest contracte. Fins que l'E19 sigui a `main`, la vista es pot provar a l'ordinador amb la còpia diària (pla B del doc 25).
- **Conflicte petit amb la PR 104:** les dues toquen `isProjectes` i l'ús de `cmd/xen-run/projectes.go`. La que es fusioni després s'ha de rebasar.
