# 11 · Runner al VPS · lliurament del Builder (encàrrec 10, B5)

19/12/2026 · Builder (Claude). Encàrrec: [docs/tech/22](../tech/22_encarrec_builder_09_10_b4_b5.md) §3 (encàrrec 10), que és a la PR 46 del CTO.

Es construeix sobre la branca de B4 (PR 53), perquè en fa servir l'adaptador de Wikidata i la resposta a troballes. **Aquesta PR s'ha de fusionar després de la 53.** Totes les proves fan servir un Wikidata fals en memòria o la fixture sintètica: des d'aquest entorn no s'ha fet cap petició real.

## 1. Què fa

- **`xen-run tick --xen ID`**:
  - fa el cicle del dia UTC del rellotge del sistema (`adapter/clock/system`) contra Wikidata (`adapter/wikidata`), amb un pressupost de 60 (CTO9);
  - si el cicle del dia ja està fet, no escriu res (BUILDER24, CTO38);
  - escriu l'informe a `<data>/<XenID>/reports/<AAAA-MM-DD>.txt` i el mateix text a la sortida estàndard, que és la del `systemd`.
- **Informe diari.** Porta:
  - la data i el número de dia, el cicle i les peticions;
  - el tancament: troballa, sense troballa (amb el motiu) o `font_fallida` (amb la QID);
  - cada troballa, amb la QID i l'enllaç `https://www.wikidata.org/wiki/Q…`;
  - els ajustos d'experiència (eix i valor);
  - els dies amb cicle i els dies perduts, amb les dates dels 10 últims;
  - si s'ha trencat un bloqueig orfe.

  Només hi ha QID, codis i xifres. Mai el text de l'àncora ni cap etiqueta.
- **`xen-run feedback --xen ID --troballa SEQ --resposta segueix|guarda|per_aqui_no|ja_ho_sabia`**:
  - fa servir el rellotge del sistema i `app.Respondre` (CTO35);
  - codis d'error: `bad_answer` i `no_finding`.
- **Bloqueig orfe (BUILDER30).**
  - El fitxer `lock` desa el PID, la màquina i l'hora d'inici del procés (camp 22 de `/proc/<pid>/stat`).
  - Es trenca només si és d'aquesta màquina i el procés ja no existeix (o és un zombi), o si el PID és d'un procés que va començar en un altre moment.
  - No es trenca mai:
    - perquè sigui antic;
    - si és d'una altra màquina;
    - si el fitxer és buit o no es pot llegir;
    - fora de Linux.
  - L'informe diu quan s'ha trencat.
- **`deploy/`**:
  - `xen.service`: `Type=oneshot`, `User=xen` i l'aïllament del 14 §4.3 i del 21 §1.5. `systemd-analyze security --offline` dona **1,1** (el límit és 2,0).
  - `xen.timer`: cada dia a les 04:00 UTC, amb `Persistent=true`.
  - `xen-run.env`: `XEN_DATA` i `XEN_ID`.
  - `install.sh`: es pot tornar a executar. Comprova el SHA-256 del binari, no sobreescriu mai `xen-run.env`, posa `ReadWritePaths = XEN_DATA` en un fitxer d'ampliació i no activa el temporitzador.
- **CTO13.** Vectors congelats a `explore/testdata/frozen/`:
  - un diari v2 amb `ajust`, `feedback` i observacions llegides i expandides;
  - un diari v2-control amb `activa_experiencia`.

  `TestFrozenVectors` en fixa el SHA-256, els reprodueix i comprova que es tornen a codificar byte a byte.
- **Prova d'arquitectura.** `cmd/xen-run` arriba a `net` només a través d'`adapter/wikidata`. Cap altre paquet que no sigui `adapter/wikidata` o `cmd/xen-record` importa `net`.

## 2. Què no fa

- No inclou el `.9x` v2 (B6), els comptes (CTO30), Pages ni cap host nou.
- No s'ha instal·lat res en cap VPS. Les unitats s'han comprovat amb `systemd-analyze verify` i amb `systemd-analyze security --offline`. La prova real és el pas 4 de la secció 10 del runbook.

## 3. Criteris

| | Criteri | Estat |
|---|---|---|
| G1 | `go vet`, `-race` i `lab` dins dels límits; cap dependència nova | **passed** en local: `-race` en 3 min 21 s. `lab` no canvia respecte de B4 |
| G7 | Bloqueig orfe (3 proves), `tick` dues vegades el mateix dia, dia perdut a l'informe i tall de xarxa | **passed**: `TestOrphanDeadProcess`, `TestOrphanLiveProcess` (també amb PID reutilitzat), `TestOrphanOtherMachine`, `TestTick`, `TestNetworkCut` i `TestTickOrphanLock` |
| G8 | Vector CTO13 congelat i verificat al CI | **passed**: `TestFrozenVectors` corre a `go test ./...` |
| Criteri 4 de l'sprint | Tall a mig cicle → `font_fallida`, i l'endemà el cicle va bé | **passed**: `TestNetworkCut` |

## 4. Comparació amb la secció 10 del runbook (`docs/ops/01`)

Quadra amb els passos 1–5 i 7:

- `--data ${XEN_DATA}` llegit d'`/etc/xen-run/xen-run.env`;
- `ReadWritePaths` igual que `XEN_DATA` (a `xen.service.d/data.conf`);
- `Persistent=true` i hora 04:00 UTC;
- aïllament comprovat amb `systemd-analyze security`;
- `User-Agent` i llista blanca de hosts (B4).

**No hi quadra, i cal corregir el runbook:**

1. **`XEN_ID`.** El servei necessita saber quin Xen ha d'executar. El runbook només posa `XEN_DATA` a `xen-run.env`. Després del pas 6 cal afegir-hi `XEN_ID=<el que torna xen-run new>`. `install.sh` avisa si encara falta.
2. **Pas 6 (`xen-run new`).** Demana `--day N` (el dia UTC en número) i `--rules v2`. El fitxer `--life` l'ha de poder llegir l'usuari `xen`. Per exemple:

   ```bash
   sudo -u xen xen-run new --data /var/lib/xen --life /var/lib/xen/life.json --rules v2 --day $(( $(date -u +%s) / 86400 ))
   ```

3. **Pas 7 (primer cicle a mà).** És `sudo -u xen xen-run tick --data /var/lib/xen --xen <ID>`, no `cycle`. `cycle` fa servir la fixture sintètica.
4. **Còpia diària.** El paquet de les 06:00 també s'emporta `reports/`, que només porta QID i xifres.

## 5. Decisions (BUILDER105–BUILDER116)

**Aprovades per Albert el 19/12/2026.** La correcció del runbook (secció 4) la fa el CTO en una PR de docs. La millora del bloqueig buit (revisió del CTO a la PR 54) va en una PR pròpia abans del dia 6.

| | Decisió | Per què |
|---|---|---|
| BUILDER105 | `cmd/xen-run` arriba a `net`, però només a través d'`adapter/wikidata`. La prova d'arquitectura ho fa complir (abans, la C10 de l'encàrrec 02 no li en deixava gens) | `tick` ha de llegir Wikidata (encàrrec 10 §3.1) |
| BUILDER106 | Contingut del bloqueig: `{"PID","Host","Start"}` en JSON. Un zombi compta com a mort. **Risc:** si dos processos troben el mateix bloqueig orfe alhora, hi ha una finestra petita en què tots dos el poden trencar | El `systemd` no engega mai dues instàncies del servei. L'execució a mà és excepcional |
| BUILDER107 | L'informe es diu `AAAA-MM-DD.txt` (data UTC) i també surt per la sortida. Si `tick` no fa res perquè el cicle d'avui ja està fet, no es reescriu l'informe. Si `tick` falla (`busy`, `paused`…), no hi ha informe, només el codi a la sortida d'error (que va al diari del `systemd`) | Es llegeix millor una data que un número de dia, i l'informe del dia no s'ha de perdre |
| BUILDER108 | Dies perduts: tots els dies des del primer cicle fins avui sense cicle, també els de pausa | CTO38: «si un dia no hi ha cicle, aquell dia es perd» |
| BUILDER109 | `tick` i `feedback` fan servir el rellotge del sistema. Les altres ordres conserven `--day` | Són les ordres del VPS. Les altres són del Lab i de les proves |
| BUILDER110 | `show` ja no diu «dades sintètiques», perquè el diari no permet saber d'on venen les dades. `cycle` continua dient «(sintètic)» | Amb el Xen real, aquella etiqueta seria falsa |
| BUILDER111 | `SIGTERM` es tracta com `Ctrl-C`: el cicle s'interromp i no s'escriu res | Quan el `systemd` atura el servei (temps màxim de 15 minuts), s'envia `SIGTERM` |
| BUILDER112 | Aïllament addicional: `PrivateUsers`, `ProtectProc=invisible`, `SystemCallFilter=~@privileged @resources` i `IPAddressDeny=link-local multicast`. `localhost` queda obert | El DNS d'Ubuntu és `systemd-resolved` a 127.0.0.53 |
| BUILDER113 | `install.sh` no activa el temporitzador, no sobreescriu mai `xen-run.env`, s'atura si el SHA-256 no coincideix i només accepta un `XEN_DATA` absolut i sense caràcters estranys | Runbook §10, passos 2 i 7, i doc 21 §1.5 (T) |
| BUILDER114 | `XEN_ID` va a `xen-run.env` | El servei necessita un sol lloc de configuració (CTO4) |
| BUILDER115 | Els vectors congelats es regeneren només amb `XEN_FROZEN_WRITE=1`, i canviar-ne el SHA-256 vol una decisió explícita | «Congelar» vol dir que no es poden reescriure sense que ningú se n'adoni |
| BUILDER116 | L'informe s'escriu a través d'un `os.Root` sobre la carpeta de dades | No pot escriure fora de `XEN_DATA` ni seguir enllaços |

## 6. Riscos

- **Encara no s'ha provat en una màquina real** amb `systemd`: ni el temporitzador, ni el `ReadWritePaths`, ni el DNS dins de l'aïllament. Es comprova el dia 6 amb el primer cicle a mà (`systemctl start xen.service` i `journalctl -u xen`).
- `ProtectProc=invisible` amaga els processos d'altres usuaris. Un `xen-run` d'un altre usuari no pot fer servir la carpeta (0700). L'excepció és `root`: si algú executa `xen-run` amb `sudo` sense `-u xen` mentre corre el servei, el servei no veuria aquell procés i en podria trencar el bloqueig. El runbook diu sempre `sudo -u xen`.

## 7. Naixement de laboratori (CTO39, BUILDER117–BUILDER128)

Albert va aprovar la CTO39 el 19/12/2026 ([docs/tech/23](../tech/23_naixement_laboratori.md)). Havia d'entrar a la PR 54, però aquella PR es va fusionar abans que hi arribés aquest commit. Per això va en una PR pròpia des de `main`, que s'ha de fusionar abans del dia 6: canvia el format del diari, i el Xen real ha de néixer amb `neix` i amb aquest format.

**Què fa:**

- **`Trajectory.Birth`** és un camp nou de la capçalera, amb dos valors possibles:
  - `laboratori` si el Xen ha nascut amb `xen-run neix`;
  - `life` si ha nascut amb `xen-run new` a partir d'un Life extern.

  És obligatori: `Replay` rebutja qualsevol altre valor, també el buit. Surt a `show` i a `show --experiencia` («naixement laboratori»).
- **`xen-run neix --data DIR --name NOM --rules v2`**:
  - sorteja amb `crypto/rand` els 9 valors de l'ADN i els 3 interessos, cadascun uniforme entre 0 i 100;
  - genera un `ID` UUID v4 nou;
  - pren `Born` del dia UTC del rellotge del sistema;
  - escriu `DIR/<XenID>/life.json` (0600) i el diari amb `Birth = laboratori`, tot alhora;
  - treu per la sortida l'`ID` i l'ADN.

  Si `DIR` ja té un Xen, s'hi nega amb el codi `exists`. No té cap opció per donar l'ADN, els interessos, una llavor o el dia.
- **`xen-run new`** posa `Birth = life`. Les regles i els seus hashos no canvien.

**Decisions** (aprovades per Albert el 19/12/2026):

| Decisió | Què | Per què |
|---|---|---|
| BUILDER117 | `Birth` va just després de `XenID` a la capçalera, i per tant també al JSON canònic. Els valors són les constants `explore.BirthLab` (`laboratori`) i `explore.BirthLife` (`life`). Un diari sense `Birth` ja no es llegeix | La CTO39 el fa obligatori. Encara no hi ha cap diari real: només les fixtures, que es regeneren aquí |
| BUILDER118 | `CreateWith`, `Create` i `New` posen `life`. La funció nova `CreateBorn` rep el naixement. Els Xens del Lab (`lab/graph`) també són `life` | `laboratori` vol dir «nascut amb `neix`» (doc 23 §2.3). Els diaris del Lab són en memòria i el camp no canvia cap resultat seu |
| BUILDER119 | A la fixture `explore/testdata/journal/v1-b2.json` només s'hi afegeix `"Birth":"life"`. Les observacions no canvien. `TestV1Unchanged` continua comparant byte a byte | És el diari de referència de B2. Cal que continuï essent llegible, i el canvi ha de quedar a la vista |
| BUILDER120 | Els vectors CTO13 es regeneren en aquest mateix commit, i l'única diferència és `"Birth":"life"`. Ara `v2.json` és `ee3d772b…` i `v2-control.json` és `6b40d5d5…`. Les observacions no canvien (`c6317d0e…`, `93ef2d54…`) | CTO39 §3.4. S'ha comprovat que, si es treu `Birth`, els fitxers nous són idèntics als anteriors |
| BUILDER121 | Tot alhora: `neix` crea la carpeta oculta `DIR/.neix` (`Mkdir`, que falla si ja existeix) i hi escriu `life.json`, `obs/` i `trajectory.json`, amb `fsync`. Després la reanomena a `DIR/<XenID>` i fa `fsync` de `DIR`. Si alguna cosa falla abans de reanomenar-la, l'esborra | Reanomenar una carpeta és atòmic. Mentre no es reanomena, a `DIR` no hi ha cap Xen |
| BUILDER122 | Si el procés mor a mitges (un `kill -9` o un tall de corrent), pot quedar-hi `.neix`. En aquest cas `neix` es nega amb `exists` i no l'esborra mai: ho ha de fer la persona, a mà | Esborrar sol una carpeta que pot ser d'un altre `neix` en marxa seria pitjor. A més, es veu (doc 23 §2.2) |
| BUILDER123 | «`DIR` ja té un Xen» vol dir que hi ha qualsevol entrada amb nom de XenID, completa o no, o bé la carpeta `.neix`. Dos `neix` alhora a la mateixa carpeta: el segon troba `.neix` i surt amb `exists` | Un Xen només neix una vegada a cada carpeta (MARCA3) |
| BUILDER124 | Valor uniforme entre 0 i 100: es llegeix un byte, es rebutgen els valors de 202 a 255 i es fa `mod 101`. Cada valor surt exactament de 2 dels 202 bytes acceptats (`TestUniform101`). L'UUID v4 surt de 16 bytes aleatoris (RFC 9562). La font és `crypto/rand.Reader`, fixada a `cmd/xen-run`. `app.Neixer` rep un `io.Reader` | Uniforme sense biaix i fàcil de comprovar. El `io.Reader` serveix per provar una font que falla a mitges, mai per donar l'ADN |
| BUILDER125 | `neix` només accepta `--data`, `--name` i `--rules`. `--name` i `--rules` són obligatoris: no hi ha valor per defecte, i fora de `neix` el valor per defecte és v1. Qualsevol altra opció (`--day`, `--life`, `--xen`, `--dna`, etc.) és un error d'ús (codi 2) i no escriu res | No hi ha cap camí per donar l'ADN, la llavor o el dia (doc 23 §2.2). Que un Xen real nasqués amb v1 per oblit seria un error |
| BUILDER126 | La sortida té dues línies. La primera és només l'`ID`, perquè es pugui copiar a `XEN_ID`. La segona és `ADN sortejat: a b c … · naixement laboratori · dia N`. Els interessos i el nom no hi surten: són a `life.json` | Doc 23 §2.1 demana l'`ID` i l'ADN |
| BUILDER127 | `life.json` és `json.Marshal(core.Life)`, amb `Events: []`. Abans d'escriure'l, es valida amb `core.Parse`. Després, el programa no el torna a llegir: com amb `new`, el diari només en copia l'`ID` i l'ADN, amb `Seed = DefaultSeed(ID)` | Només és la còpia del naixement (doc 23 §2.4) |
| BUILDER128 | Codi nou, `bad_name`: el nom és buit, només té espais o passa de 100 bytes | Són els límits de `core.Parse` |

**Riscos:**

- Un `new` que s'executi mentre un `neix` és a mitges, a la mateixa carpeta, hi pot deixar dos Xens. El runbook fa servir només `neix`, una sola vegada i a mà.
- `.neix` pot quedar-hi després d'un tall de corrent: llavors cal esborrar-lo a mà (BUILDER122).

## 8. Annex · bloqueig sense finestra buida (BUILDER129)

Ho va demanar el CTO a la revisió de la PR 54, i Albert ho va encarregar el 19/12/2026 perquè fos a `main` abans del dia 6. **Aprovada per Albert el 19/12/2026.**

- **Abans:** el bloqueig es creava buit (`O_EXCL`) i el contingut s'hi escrivia després. Un procés que morís just entre totes dues coses deixava un bloqueig buit, que no es trenca mai (BUILDER30), i el Xen perdia dies fins que algú l'esborrava a mà.
- **Ara:** el contingut s'escriu primer a un fitxer temporal amb nom aleatori (`lock.<hex>.tmp`, amb `fsync`), i després se'n fa un enllaç dur a `lock`. L'enllaç falla si `lock` ja existeix, igual que `O_EXCL`. Finalment s'esborra el temporal.
  - Un procés que mor abans de l'enllaç no deixa cap bloqueig. Com a molt queda un fitxer temporal petit, que només porta el PID, la màquina i l'hora d'inici, i que no llegeix ningú.
  - Un bloqueig buit d'abans d'aquest canvi continua sense trencar-se (`busy`).
- **Prova:** `TestLockNeverEmpty`. Simula una mort entre l'escriptura i l'enllaç, comprova que no queda cap bloqueig, que el cicle següent funciona i que no queda cap temporal. També comprova que un segon escriptor rep `busy` i que el bloqueig del primer queda intacte.
