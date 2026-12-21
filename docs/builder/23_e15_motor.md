# 23 · E15 · `xen-motor`: el servei del Xen per a l'app

21/12/2026 · Builder (Claude). Segona part de l'E15 (doc 25 §2 i tasca E15), després de la vista (doc 22, PR 108). L'E19 la necessita: `xen-api` no té disc ni sortida i arriba al Xen només per aquest socket.

No toca el format del registre v2, ni els vectors, ni `xen-run`. Totes les proves fan servir dades sintètiques.

## 1. Què fa

`xen-motor serveix --data DIR --xen ID --socket PATH [--sorteig F [--empremta F]]` escolta en un socket Unix local, amb permisos 0660. Per cada connexió, rep una ordre en JSON i en retorna la resposta:

| Ordre | Què fa | Escriu |
|---|---|---|
| `{"ordre":"vista","dia":N}` | La vista del dia (doc 22), cega dins del sorteig segons el rellotge. `dia` 0 o absent vol dir avui | No |
| `{"ordre":"resposta","proposta":SEQ,"resposta":"si"}` | El «Sí» o el «No» de la persona (`si`, `no_ara` o `soroll`) | Una `resposta` |
| `{"ordre":"fet","proposta":SEQ}` | Un encàrrec marcat com a fet | Una `accio` de la persona |
| `{"ordre":"represa"}` | El botó de la pantalla de pausa | Una `represa` |

La resposta és `{"ok":true}`, a vegades amb `vista`, o bé `{"ok":false,"error":"codi"}`. Els codis són `bad_request`, `no_proposal`, `bad_answer`, `not_paused`, `busy`, `no_xen`, `sorteig_no_coincideix`, `bad_draw` i `refused`, i mai porten cap missatge.

Abans d'obrir el socket, el motor comprova que el Xen existeix i que el sorteig coincideix amb la seva empremta. Si alguna de les dues coses falla, no obre res.

## 2. Decisions del Builder (aprovades per Albert el 21/12/2026, tal com són aquí)

| # | Decisió | Per què |
|---|---|---|
| BUILDER228 | **Ordres tancades:** `vista`, `resposta`, `fet` i `represa`, i res més. No n'hi ha cap de cicle, de font, de pausa ni d'exportar, cap camí de fitxer i cap altre Xen que el de `--xen`. Una ordre desconeguda, un camp de més, dos objectes, un dia negatiu o més de 4 KB donen `bad_request` i no escriuen res. `exporta` i `importa` (doc 25) no hi són | El cicle continua amb `xen-run tick` i el seu temporitzador (B5). L'exportació la fa el runbook (§12.3), i la pantalla E1 diu «encara no» fins que passi la prova de migració. `represa` hi és perquè la pantalla de pausa té un sol botó: tornar-lo a posar en marxa |
| BUILDER229 | **Sense sortida.** `cmd/xen-motor` importa `net` només per al socket Unix. `arch_test.go` comprova que cap paquet que hi arriba importa `net` ni `net/…`, i que el motor no importa `net/…` | El motor llegeix i escriu el registre; no ha de poder parlar amb cap font ni amb GitHub |
| BUILDER230 | **La tanca és el socket:** 0660, creat amb `umask` 0117. El grup el posarà l'E21 (només l'usuari de `xen-api`). No es comproven les credencials de l'altre procés (`SO_PEERCRED`). Un fitxer que no és un socket no s'esborra mai | Amb els permisos del sistema n'hi ha prou, i és el que es pot revisar al desplegament. `SO_PEERCRED` es pot afegir a l'E21 si el CTO ho vol |
| BUILDER231 | **Una escriptura agafa el bloqueig del registre**, com `xen-run`. Si el `tick` el té, la resposta és `busy` i l'app ho torna a provar | Hi ha un sol escriptor alhora, sense res nou al registre |
| BUILDER232 | Com a màxim **8 ordres alhora**, 10 s per connexió, i el registre s'obre a cada ordre | `xen-run tick` ha de poder agafar el bloqueig entre ordres. Amb una sola persona, el cost no es nota |

## 3. Punts oberts

- **El desplegament (E21)**, amb les notes de la revisió del CTO a la PR 109:
  - unitat systemd per a l'usuari `xen` amb `RestrictAddressFamilies=AF_UNIX` i `IPAddressDeny=any`;
  - el socket a `RuntimeDirectory=xen-motor` (0750, grup de `xen-api`), mai a `/tmp`;
  - `sorteig.json`, de l'usuari del motor i amb permisos 0600, perquè `xen-api` no el pugui llegir;
  - al grup del socket només hi ha `xen-api`, i el runbook ho ha de dir.
- **`xen-api` (E19)** farà servir aquest socket.
