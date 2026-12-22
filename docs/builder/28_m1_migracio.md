# 28 · M1 · `xen-run` a Windows i les peces de la prova 2

22/12/2026 · Builder (Claude). Encàrrec M1 del [doc 29 del CTO](../tech/29_encarrec_prova_migracio.md), tal com queda després de la [PR 130](https://github.com/qtorb/9xadn/pull/130): la prova mou el Xen de veritat (CTO70), i el que corre pressa és Windows. Aquesta PR fa els punts 2 a 7. El punt 1 (`importa --substitueix`) queda per després de la prova.

El format del registre i el de la `.9x` no es toquen (CTO13): els vectors passen sense canviar-los, a Linux i a Windows.

## 1. Què canvia

| Punt | Què | On |
|---|---|---|
| 2 | Feina `windows` al CI (`windows-latest`) per a `adapter/ninex`, `adapter/journal/files` i `cmd/xen-run` | `.github/workflows/check.yml` |
| 2 | `syncDir` per plataforma | `adapter/journal/files/sync_unix.go`, `sync_windows.go` |
| 2 | Cap conversió de finals de línia | `.gitattributes` |
| 3 | `xen-run identitat --data DIR --xen ID [--conte FITXER]` | `cmd/xen-run/identitat.go` |
| 4 | `pause` i `resume` sense `--day` en un Xen sobre projectes: el dia del rellotge | `cmd/xen-run/main.go` |
| 5, 7 | Prova del recorregut VPS → portàtil → VPS, amb M6, M7 i M9, i res fora de `--data` i `--out` (M10) | `cmd/xen-run/migracio_test.go` |
| 6 | §4 del doc 15 posat al dia | `docs/builder/15_e17_9x_v2.md` |

## 2. Windows: què s'ha trobat

La sospita del CTO era `syncDir`. A Windows no es pot fer `fsync` d'una carpeta, i s'ha separat per plataforma abans de provar-ho. El que la primera execució del CI a Windows va ensenyar va ser una altra cosa:

- **Els modes Unix no hi són.** Les proves que miraven `0600` i `0700` fallaven, perquè Windows no té aquests bits.
- **El bloqueig orfe no es trenca.** Trencar el bloqueig d'un procés mort demana `/proc`, que a Windows no existeix. `xen-run` hi respon `busy`.

`adapter/ninex` va passar a Windows sense canvis, i els vectors `v1.9x` i `v2.9x` hi donen els mateixos bytes.

### Què es perd a Windows

- **`syncDir` (BUILDER260).** Després d'un tall de corrent, NTFS pot tornar el nom d'un fitxer abans que el canvi de nom hagi quedat escrit. El contingut del fitxer sí que es sincronitza. En un tall normal del procés no es perd res.
- **Bloqueig orfe (BUILDER261).** Si `xen-run` mor a mig cicle, cal esborrar el fitxer de bloqueig a mà.
- **Permisos (BUILDER262).** No hi ha modes Unix: qui pot llegir la carpeta de dades ho decideixen els permisos (ACL) de la carpeta on es posa.

Per a la prova 2 (un cicle curt al portàtil, i després s'esborra tot), cap dels tres hi és un risc.

## 3. `xen-run identitat`

Només llegeix. Si la carpeta de dades no hi és, no la crea (`no_data`).

```
XenID: …
capçalera: <SHA-256>
registre: <SHA-256 de trajectory.json>
cicles: N
últim cicle: AAAA-MM-DD
en pausa: sí|no
```

Amb `--conte FITXER` afegeix `conté l'altre registre com a prefix exacte: sí|no`. `FITXER` és una `.9x` (la frase, a la primera línia de l'entrada) o un `trajectory.json`. «Prefix exacte» vol dir la mateixa capçalera, i que els esdeveniments de l'altre fitxer són els primers d'aquest.

No diu mai el mode d'un cicle ni quants esdeveniments o peticions hi ha (CTO62 bis).

## 4. La prova del recorregut (`TestMigracio`)

Els números són els del doc 29 §3 tal com és a `main` des del 22/12. Fa servir el programa de veritat, en processos amb un entorn nu, a Linux i a Windows. Dues «màquines», cadascuna amb les seves carpetes d'usuari, de configuració i temporals buides, i amb un token, un nom de màquina, un usuari i un camí sentinella a l'entorn.

| Criteri | Què comprova |
|---|---|
| M1, M2 | El hash d'`identitat` després de la pausa és el d'`importa` a l'altra banda, i les carpetes són iguals fitxer a fitxer |
| M3 | `verify` acaba amb codi 0 a cada pas |
| M4 | `identitat --conte` amb la `.9x` de l'anada i amb el `trajectory.json` vell diu «sí», amb la mateixa capçalera |
| M5 | Un Xen en pausa refusa el cicle, i just abans de la tornada el del VPS té encara el hash de la sortida |
| M6 | Els blocs de la `.9x` són només `trajectoria` i `obs/…`, i cap sentinella hi surt, ni en clar al fitxer |
| M7 | Un byte canviat i una frase equivocada donen `locked`, i la carpeta de dades no es crea |
| M8 | `show` ensenya un cicle, i només un, cada dia |
| M9 | `identitat --conte` diu «no», amb codi 1, davant d'un registre bifurcat |
| M10 | Les carpetes d'usuari, de configuració i temporals, i la carpeta de treball, queden buides: tot és a `--data` i a `--out` |
| M11 | `verify --sorteig` acaba amb codi 0 després de la tornada, i l'empremta no ha canviat |

Tres mutacions comprovades: si `exporta` escriu un fitxer temporal, M10 falla; si `identitat` accepta un registre més llarg com a prefix, o si no compara els esdeveniments, les proves de M4 i M9 fallen.

## 5. Decisions del Builder (per aprovar)

| Núm. | Decisió | Per què |
|---|---|---|
| BUILDER260 | A Windows, `syncDir` només comprova que la carpeta hi és | No s'hi pot fer `fsync` d'una carpeta. El que es perd és al §2 |
| BUILDER261 | A Windows, un bloqueig orfe no es trenca mai sol: `busy` | Saber si el procés que el tenia és mort demana `/proc`. Trencar-lo sense saber-ho podria deixar dos processos escrivint |
| BUILDER262 | A Windows no es comproven modes Unix; les proves que els miren hi passen de llarg | No existeixen. La protecció és la de la carpeta |
| BUILDER274 | El hash de la capçalera és el SHA-256 del JSON canònic del registre sense esdeveniments | És «qui és» el Xen, a part del que ha viscut. No canvia mai al llarg de la vida |
| BUILDER275 | `identitat --conte` acaba amb codi 1 si la resposta és «no». `identitat` és només per a Xens sobre projectes (v2) | Un guió pot comprovar M4 pel codi. El Xen #1 és v2 |
| BUILDER276 | A la prova del CI, la tornada s'importa en una carpeta nova, i el sorteig comença després del recorregut | És el pas 9 del recorregut (`/var/lib/xen-torna`). El sorteig de veritat comença el 30/12, després de la migració |

## 6. Límits

- Res d'això s'ha executat en un Windows de veritat fora del CI, ni al VPS.
- La prova del CI té dos dies de vida, no tres: el vector només porta dues gravacions. El tercer dia (el cicle del 28 al VPS) no hi és.
- A Windows, `tick` amb el token temporal no s'ha provat: el CI no fa xarxa. La lectura del token d'una credencial és el mateix codi que a Linux.
- `importa --substitueix` no existeix encara.
- M0 (un cicle nou amb lectures de veritat) i el M10 del portàtil (esborrar la carpeta i buscar-hi restes) són de la prova real, no del CI.
