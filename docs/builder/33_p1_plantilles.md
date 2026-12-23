# 33 · P1 (tercera part, a) · Plantilles de `systemd` i tallafoc dels Xens de la beta

23/12/2026 · Builder (Claude). Encàrrec P1 del [doc 31 del CTO](../tech/31_encarrec_pilot.md), punts 1, 2, 6 i 7. Les altres parts de la P1 són la PR 156 (llista de `xen-api` i `--client` de `xen-motor`) i la PR 162 (més d'un compte).

**Aquesta PR només porta fitxers a `deploy/pilot/` i les proves que els llegeixen.** No instal·la res, no toca `deploy/e21/` i no s'ha provat amb `systemd` de veritat. L'ordre d'afegir un Xen (punt 9), que és qui posarà aquests fitxers a lloc, va en una PR a part.

**Depèn de la PR 156:** les unitats criden `xen-motor --client` i `xen-api --llista`, que només existeixen amb aquella PR.

## 1. Els fitxers

| Fitxer | On va | Què fa |
|---|---|---|
| `xen-motor@.service` | `/etc/systemd/system/` | El motor del Xen N: usuari `xen-N`, carpeta `/var/lib/xens/N`, socket `/run/xen-motors/N/motor.sock`, sense xarxa, i només respon a `xen-api` |
| `xen@.service` | `/etc/systemd/system/` | El cicle del Xen N, amb el seu usuari i les seves fonts. Sense token i sense model extern |
| `xen@.timer` | `/etc/systemd/system/` | L'hora del cicle. La plantilla no en porta cap |
| `xen-sortida-xens.nft` | `/etc/xen-run/xen-sortida.d/` | Sortida dels usuaris 60100–60355: només el 443 |
| `xen-api-llista.conf` | `xen-api.service.d/` | `xen-api` amb la llista en lloc de `--motor` i `--compte` |
| `xen-motor-1.conf` | `xen-motor.service.d/` | Posa el motor del Xen #1 dins de `/run/xen-motors`, amb `--client` |
| `pilot.env` | `/etc/xen-run/` | L'UID de `xenapi` |
| `xen.env.exemple` | `/etc/xen-run/xens/N.env` | Exemple sintètic de la configuració d'un Xen |

## 2. Com queda cada punt de l'encàrrec

**Punt 1 · Una instància per Xen.** Cada Xen té usuari propi i carpeta pròpia. Cap unitat anomena la carpeta de tots (`/var/lib/xens`): només la seva. La del Xen #1, la dels comptes i les credencials són inaccessibles per a totes dues plantilles.

**Punt 2 · Tallafoc per interval d'UID.** Els usuaris `xen-N` van del 60100 al 60355: 256, el mateix màxim que la llista de `xen-api`. La regla cobreix l'interval sencer. A més, `xen@.service` comprova abans de cada cicle que el seu usuari és dins de l'interval, i no s'engega sense `xen-sortida.service`. Un usuari de fora no fa cicles.

**Punt 6 · Cicles esglaonats.** La plantilla del temporitzador no porta cap hora, i `systemd` refusa carregar-la sense el fitxer de la instància que la posa. Així cap Xen pot quedar amb una hora per defecte compartida. Qui reparteix les hores és l'ordre d'afegir un Xen.

**Punt 7 · Sense model extern.** `xen@.service` no carrega cap credencial ni parla amb `xen-explica`. Una prova falla si algú hi afegeix un token.

## 3. Trobat pel camí

- **`PrivateUsers=yes` i `--client` no poden anar junts.** Dins d'un espai d'usuaris privat, el nucli ensenya qualsevol client de fora com a 65534. Ho he mesurat aquí amb un servidor dins d'un espai privat i un client amb l'UID 1234: el servidor hi veu 65534. Amb `PrivateUsers=yes`, el motor refusaria també `xen-api`. Per això la plantilla del motor no el porta, i el fitxer del Xen #1 el treu. La resta de l'enduriment és el mateix que a `deploy/e21/xen-motor.service`, línia per línia (una prova ho compara).
- **La llista arriba a `xen-api` com a credencial de `systemd`,** no com un fitxer del grup. El grup principal de `xen-api` és `xenapi-sock`, i Caddy també hi és: un fitxer llegible pel grup el podria llegir Caddy. Amb `LoadCredential`, el fitxer és de `root` i 0600, i només el veu `xen-api`.
- **El Xen #1 ha d'entrar a la llista**, i la llista només accepta sockets dins de `/run/xen-motors`. `xen-motor-1.conf` mou el seu socket allà sense tocar `deploy/e21/`.

## 4. Límits que l'encàrrec nou ha de saber

- **Sense token, hi caben 23 Xens a més del Xen #1.** Una hora per Xen i 24 hores: no n'hi ha més. Una beta oberta amb més de 23 comptes necessita un token (5.000 peticions per hora) o una altra manera de repartir les lectures. No he construït res per a això.
- **Tres repos per compte poden passar de 60 peticions.** L'encàrrec diu que un cicle en pot gastar 40. No he mesurat un cicle de tres repos sense token.
- **`Persistent=false`:** si la màquina era aturada a l'hora d'un Xen, aquell dia el Xen no fa cicle. Amb `true`, en arrencar farien el cicle tots alhora i es passarien del límit de GitHub.
- **El mode dels cicles** (`--mode agenda` o `llista`) no el fixa l'encàrrec per als Xens nous. Va a `XEN_OPCIONS` de cada Xen, i buit vol dir el que `tick` faci per defecte.

## 5. Decisions del Builder (les aprova Albert)

| # | Decisió | Per què |
|---|---|---|
| BUILDER299 | Interval d'UID 60100–60355 | 256 Xens, com la llista. És per sobre dels usuaris normals (fins al 59999) i per sota dels usuaris dinàmics de `systemd` (des del 61184) |
| BUILDER300 | Sense `PrivateUsers=yes` als motors amb `--client` | No es poden tenir totes dues coses (mesurat). `--client` és el que demana l'encàrrec |
| BUILDER301 | La llista de `xen-api` és una credencial de `systemd` | Caddy comparteix el grup de `xen-api` |
| BUILDER302 | El temporitzador no té hora per defecte | Una hora compartida és justament el que el punt 6 vol evitar |
| BUILDER303 | `Persistent=false` als Xens de la beta | Vegeu el punt 4 |
| BUILDER304 | El Xen #1 entra a la llista amb un fitxer d'ampliació, com a Xen 1 | `deploy/e21/` no es pot tocar |
| BUILDER305 | Carpetes a `/var/lib/xens/N`, separades de `/var/lib/xen` | La còpia cap al portàtil només coneix `/var/lib/xen` (decisió d'Albert del 23/12: les dades dels altres no hi van) |

Verificació: [`docs/verificacio/2026-12-23_p1-plantilles.md`](../verificacio/2026-12-23_p1-plantilles.md).
