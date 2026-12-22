# 26 · E21 · Desplegament: sockets, tallafoc, còpies i avisos

21/12/2026 · Builder (Claude). Encàrrec E21 del doc 25 §4, amb l'enduriment del doc 21 §4.2–4.7 i les notes del CTO del doc 24 §3. Inclou l'IPv6 per /64 i el tancament de l'`X-Forwarded-For`. El pas a pas per al VPS és el [runbook 02](../ops/02_e21.md).

No toca el registre, ni els vectors, ni `xen-run`, ni el motor, ni l'app. Totes les proves fan servir dades sintètiques.

## 1. Què canvia

**Codi:**

- `xen-id` i `xen-api` escolten en un socket Unix (`--escolta unix:/run/…`) o en loopback, que queda per al desenvolupament.
- Només confien en l'`X-Forwarded-For` quan escolten en un socket.
- Compten l'IPv6 per /64.
- `xen-api` parla amb `xen-id` pel seu socket (`--id unix:/run/xen-id/id.sock`).
- `xen-id` té dues ordres noves:
  - `copia`: una còpia coherent de la base mentre el servidor funciona;
  - `avisa`: el correu «Avís del servidor: X ha fallat».

**Desplegament (`deploy/e21/`):**

- unitats de `systemd` per a `xen-motor`, `xen-id`, `xen-api`, els avisos, la còpia dels comptes i el certificat;
- el Caddyfile;
- el tallafoc de sortida per usuari (`nftables`);
- els registres a 90 dies;
- `security.txt`;
- `install-e21.sh`, amb les fases `a` i `b`.

### 1.1 Qui parla amb qui

```
Internet ──443──▶ Caddy (usuari caddy)
                    │  /api/xen/*  ──▶ /run/xen-api/api.sock  (xenapi:xenapi-sock 0660)
                    │  /api/*      ──▶ /run/xen-id/id.sock    (xenid:xenid-sock 0660)
                    │  la resta    ──▶ /srv/xen-web/app (fitxers)
xen-api (usuari xenapi) ──▶ /run/xen-id/id.sock
                        ──▶ /run/xen-motor/motor.sock         (xen:xen-motor 0660)
```

| Usuari | Grup principal | Grups addicionals (`SupplementaryGroups`) | Sortida de xarxa |
|---|---|---|---|
| `xen` (banc i motor) | `xen` (banc), `xen-motor` (motor) | cap | Banc: TCP 443 (api.github.com; Wikidata i Wikipedia al banc). Motor: cap (`PrivateNetwork`) |
| `xenid` | `xenid-sock` | cap | Només TCP 587 (SMTP) |
| `xenapi` | `xenapi-sock` | `xen-motor`, `xenid-sock` | Cap (`PrivateNetwork`, només `AF_UNIX`) |
| `caddy` | `caddy` | `xenapi-sock`, `xenid-sock` | TCP 80 i 443 (ACME i OCSP) |
| `copia` | `copia` | cap | Cap |

## 2. Decisions

**Aprovades per Albert el 21/12/2026** (BUILDER248–258), tal com són en aquest document. La BUILDER252 inclou el tallafoc que falla tancat que va demanar el CTO a la PR 114.

| # | Decisió | Per què |
|---|---|---|
| BUILDER248 | **L'`X-Forwarded-For` només es creu en un socket Unix.** Al socket només hi entren Caddy i, a `xen-id`, també `xen-api`, gràcies als grups. Caddy el reescriu sempre amb `header_up X-Forwarded-For {remote_host}`, i `xen-id` i `xen-api` en prenen l'última entrada. En loopback (desenvolupament) no se'l creuen mai: la IP és la de la connexió | Tanca la nota del CTO del doc 24 §3: en un VPS compartit, qualsevol procés local podia inventar-se la IP i esquivar el límit. Un socket 0660 amb grup és un control del nucli, no una convenció. Provat amb un Caddy de veritat i dos sockets de prova: un `X-Forwarded-For` inventat pel client no arriba als serveis |
| BUILDER249 | **L'IPv6 es compta per /64,** tant a `xen-id` com a `xen-api`. L'IPv4, per adreça. A `xen-id`, la mateixa clau /64 va al límit i al registre de seguretat. `xen-api` passa a `xen-id` la IP sencera, i fa servir el /64 només per al seu propi límit | Un client IPv6 normalment té un /64 sencer, i podria canviar d'adreça a cada petició. El registre de seguretat guarda menys detall de la persona (minimització) |
| BUILDER250 | **Un usuari per servei, i grups per als sockets.** El grup `xen-motor` no té cap membre: `xen-api` hi entra amb `SupplementaryGroups`. Els sockets són 0660 dins de carpetes 0750 de `RuntimeDirectory` | Compleix la nota del CTO («`xen-api` ha de ser l'únic membre del grup del socket del motor») sense afegir ningú a `/etc/group`: el grup només el té el procés |
| BUILDER251 | **`xen-api` sense xarxa** (i, com a segona barrera, `xen-id` i `xen-avis@` sense accés a les carpetes que no necessiten): `PrivateNetwork=yes`, només `AF_UNIX` i `IPAddressDeny=any`. És més estricte que la nota del CTO (`AF_INET` amb `IPAddressAllow=localhost`). No porta `PrivateUsers`, perquè amb usuaris privats els grups addicionals no hi són | Al desplegament, `xen-api` només fa servir sockets Unix. El motor fa el mateix |
| BUILDER252 | **El tallafoc de sortida filtra per usuari i port,** no per host. Taula `inet xen_sortida` al ganxo `output`. Passen sempre el loopback (DNS local inclòs) i les respostes. Per a la resta: `xen` només 443; `xenid` només 587; `caddy` només 80 i 443; `xenapi` i `copia`, res. Les regles de Caddy són en un fitxer a part (`xen-sortida.d/caddy.nft`), que s'afegeix a l'E21b. `root` i el sistema (actualitzacions) no hi entren. **Falla tancat** (revisió del CTO a la PR 114): `xen.service`, `xen-id`, Caddy i `xen-avis@` porten `Requires=` i `After=xen-sortida.service`. Si el tallafoc no es carrega o s'atura, ells tampoc no funcionen | `nftables` no pot seguir hosts que canvien d'IP. Els hosts ja els limita cada programa (CTO2, CTO51; adaptadors amb llista blanca i sense redireccions). El tallafoc limita el mal si un procés queda compromès |
| BUILDER253 | **Avisos per correu (doc 21 §4.7):** cada unitat del Xen porta `OnFailure=xen-avis@%n.service`, que crida `xen-id avisa`. També hi entren `xen.service` i `xen-export.service`, amb un fitxer d'ampliació. `avisa` fa servir la mateixa credencial SMTP, una plantilla fixa i un nom de servei limitat a `[a-z0-9@._-]` (fins a 64 caràcters). El certificat es comprova cada dia i falla si li queden menys de 14 dies. El fre global ja l'avisa `xen-id` | Un sol camí de correu, el que ja està provat (E18). El nom de la unitat no pot canviar el correu |
| BUILDER254 | **Còpia dels comptes:** `xen-id copia` fa `VACUUM INTO` cap a un fitxer nou (0600, `O_EXCL`), i `xen-id-copia` el xifra amb `age` cap a la clau pública d'Albert. La còpia surt per la mateixa ordre forçada de l'usuari `copia` (`ssh xen-copia comptes`). El portàtil en guarda 30 dies | El servidor fa la còpia, però no la pot llegir (doc 21 §4.6). No cal cap clau ni cap canal nous. La còpia en calent no atura `xen-id` |
| BUILDER255 | **Caddy:** sense API d'administració (`admin off`); sense accés a les dades del Xen, dels comptes, de les còpies ni a les credencials (`InaccessiblePaths`, `ProtectHome`; revisió del CTO a la PR 114); només TLS 1.3; HSTS d'un any sense `preload` (D07); `nosniff`, `no-referrer` i sense `Server`. L'app té la mateixa CSP que ja porta a l'HTML, més `frame-ancestors 'none'`. Cossos de com a molt 64 KB, temps límit al servidor, i les respostes d'error també porten les capçaleres | Doc 21 §4.2. Sense API d'administració no hi ha cap port local que canviï la configuració. Provat amb Caddy 2.11.9: 200, 404 i 413 amb HSTS, i un cos de 70 KB refusat |
| BUILDER256 | **`security.txt` es genera en instal·lar,** amb `Expires` d'aquí a 365 dies. L'adreça de contacte surt d'`e21.env` (la tria Albert, doc 21 §5.3), i `Preferred-Languages` és `ca, es, en` | El fitxer no pot caducar més enllà d'un any. Per renovar-lo, es torna a executar la fase b |
| BUILDER257 | **`install-e21.sh` comprova el SHA-256 de tots els binaris de la fase, de tots els fitxers de `deploy/` (unitats i scripts que corren com a `root`) i de l'app abans d'instal·lar-ne cap.** Refusa un fitxer que no sigui a `SHA256SUMS`. Albert, abans d'executar-lo, compara una sola empremta, la de `SHA256SUMS`, i fa `sha256sum -c` amb les eines del sistema (revisió del CTO a la PR 114). No activa ni engega res, es pot tornar a executar i valida `e21.env`. El fitxer es llegeix amb `sed`, no s'executa com a shell. Valida el Caddyfile amb `caddy validate` abans de posar-lo, i desa el que hi havia abans | Com `deploy/install.sh` (B5): Albert engega cada servei a mà, i comprova cada pas al runbook |
| BUILDER258 | **Registres del sistema: 90 dies** (`MaxRetentionSec=90day` a `journald`) | Doc 21 §4.7. Afecta tot el `journald` del VPS |
| BUILDER259 | **Cada Xen només es serveix al seu compte** (condició del CTO abans del primer provador). `GET /api/estat` de `xen-id` diu de quin compte és la sessió: la referència aleatòria `Compte.Ref` (16 xifres hex), no l'adreça. `xen-api` arrenca amb `--compte REF` (`XEN_COMPTE` a `e21.env`) i no arrenca sense. Una sessió viva d'un altre compte rep 403 `compte` i no envia cap ordre. Una resposta de `xen-id` sense compte és un error (502), mai un pas. `xen-id alta` mostra la referència, i `xen-id compte` la torna a mostrar, sense l'adreça. L'app, amb un 403, mostra l'error de xarxa que ja té: un text propi és de Marca | Amb un sol compte (BUILDER205) avui no canvia res. Quan n'hi hagi més, un compte no pot veure ni tocar un Xen que no és seu. La referència no és cap dada personal, i no surt mai al registre (log) de `xen-api` |

## 3. El que no és a l'E21

- **`xen-explica`:** és de l'E16, que encara no existeix. L'E21a l'instal·larà quan hi sigui.
- **Lligar cada Xen al seu compte:** fet a la BUILDER259 (PR a part, abans del primer provador).

## 4. Punts oberts (per a Albert)

- **Contrasenya de `sudo`:** cal restablir-la abans del Dj 24/12 (runbook 02 §0).
- **Adreça de `security.txt`:** triada per Albert el 21/12/2026: `albert@9xadn.com` (`SEGURETAT_CONTACTE`).
- **Avís per «pic d'entrades fallides»** (doc 21 §4.7): no s'ha fet. `xen-id` ja limita, bloqueja i registra els intents, però no envia cap correu per un pic. Proposta: un llindar al domini, com el fre. És un canvi a `identitat/`, i per tant cal aprovar-lo.
- **Còpia del Xen amb `age`:** la còpia del registre continua com al runbook 01 §7, en clar cap al disc xifrat del portàtil. Xifrar-la amb `age` canviaria la prova 2 (F5), que fa servir la `.9x` entre les dues màquines. Proposta: decidir-ho després de la validació.
- **`runuser` dins d'una unitat endurida:** `xen-id-copia`, com `xen-export`, fa servir `runuser`. S'ha de provar al VPS abans del 30/12.
- **Caddy d'Ubuntu:** la configuració està validada amb la 2.11.9. La versió del paquet d'Ubuntu la valida `install-e21.sh` al VPS.
