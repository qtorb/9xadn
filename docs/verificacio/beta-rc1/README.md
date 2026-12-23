# Assaig de beta-rc1: registres

Registres de l'assaig de `bf5b780` en dues màquines virtuals, tal com els deixa el fil «Preparar el despliegue del alta con cuenta». Aquesta branca no es fusiona. Cada fitxer es publica sense cap canvi, també amb les fallades.

**Dades inventades:** els tokens amb `SINTETIC`, les adreces `@assaig.test`, `app.assaig.localhost`, els repositoris `exemple/…`, l'usuari `ubuntu`, l'ordinador `assaig`, els identificadors d'organisme, i les IP 127.x i 10.x.

| Fitxer | SHA-256 | Resultat | Què cal saber |
|---|---|---|---|
| `maquina1_01_installacio-amb-beta-vps-sh.log` | `986117079e6a…` | Acaba en «BÉ» | **No és la sortida sencera, tot i que la capçalera ho diu:** només hi ha les últimes línies. La sencera és a `maquina2_02_vps-sh-installa.log` |
| `maquina1_02_recorregut-sh.log` | `263a455f5ef8…` | El guió no escriu cap codi de sortida; el resultat és a les línies | La màquina no té internet: per això la política «no respon 200» i `xen-beta-obre` es nega a obrir. Després, `deploy/assaig/obre.sh` canvia a la màquina virtual les tres adreces de la política de `beta.js` per unes de prova, i torna a cridar `xen-beta-obre`, que obre. **Això no prova que les pàgines reals responguin:** s'ha de mirar al servidor, abans d'obrir |
| `esborra.sh` | `0ba4942d851f…` | És el guió, no un registre | Difereix del de `dabc4df` (PR 232) només en la cerca al disc en brut |
| `maquina1_03_tanques-sh.log` | `e587a45f0916…` | Codi de sortida 0, cap fallada | Sencer. El guió és el de `dabc4df` (PR 232) |
| `maquina2_01_primera-sh.log` | `bb44e53d2c21…` | Codi de sortida 0 | Sencer. Són instal·lacions que han de fallar (token equivocat, token que veu un repo privat, binari alterat, `xen-api` que no s'engega): els errors són el que s'hi prova |
| `maquina1_04_s22-sh.log` | `ec1377932736…` | Codi de sortida 0 | Sencer. «Ha fallat; es desfà» i «NO S'HA POGUT DESFER DEL TOT» són errors provocats a posta: comptes i organisme hi continuen. A «fallides» surten dues unitats `xen-avis@` en error, abans de reinstal·lar. Segons el fil de l'assaig, que ha mirat el journal de la màquina, és el límit de 6 avisos per hora: els sis primers de cada servei van acabar bé i systemd va refusar els següents. El journal no és aquí |
| `maquina1_05_gran-sh.log` | `07da9c290118…` | Codi de sortida 0 | Sencer. Un cicle gran a la plaça b40 |
| `maquina2_02_vps-sh-installa.log` | `72ac2a643e40…` | Codi de sortida 0 | Sencer. Els «MAL» del començament són els tokens dolents que ha de refusar |
| `maquina2_03_vps-sh-obertura.log` | `5f9a7e491844…` | Codi de sortida 0 | Sencer. El «MAL» és la negativa esperada quan la política no respon; després es posen les adreces de prova i obre |
| `maquina1_07_despres-del-reinici.log` | `9be38f1ce8ab…` | Cap fallada; «comprova» surt amb 0 | Sencer. Reinici amb places ocupades. El compte 9 no té organisme, i per això contesta 409. El registre `maquina1_06` és només un títol i no es publica |
| `maquina1_08_tanques-sh-despres-del-reinici.log` | `57cd6cf170f5…` | Codi de sortida 0, cap fallada | Sencer. Les mateixes comprovacions que `maquina1_03`, després de reiniciar |
| `maquina2_04_reinici-durant-la-prova.log` | `4d354e63e47c…` | «prova» surt amb 0 | Sencer. Les altes són obertes en reiniciar |
| `maquina2_05_despres-del-reinici.log` | `1d0c44df9258…` | «comprova» surt amb 0 | Sencer. Les altes tornen tancades, i una alta rep 503 |
| `maquina2_06_vps-sh-desfes.log` | `29d176774e9f…` | Codi de sortida 0 | Sencer. Des de la línia «CA 200» ja no és desfer: és preparar una màquina nova per a la prova de les pantalles |
| `maquina2_07_pantalles-js-demana.log` | `2704ce6d0dee…` | Codi de sortida 0, cap fallada | Sencer. Les pantalles d'esborrar el compte contra xen-api, xen-id i un motor de debò, amb Chromium que emula un mòbil: no és cap mòbil real ni Safari. Aturar l'esborrat amb l'enllaç del correu no és en aquest registre |
| `maquina2_08_pantalles-js-enllac.log` | `27fe3ecc744a…` | Codi de sortida 0, cap fallada | Sencer. Aturar l'esborrat amb l'enllaç del correu, amb Chromium que emula un mòbil. Després, amb el rellotge avançat 7 dies i 1 hora, la tasca buida la plaça. El «Confirmat» és el pas del runbook quan fa més de 3 hores de l'última passada, i aquí és pel salt del rellotge |
| `maquina1_09_esborra-sh.log` | `14427e341528…` | **Codi de sortida 1: falla la cerca al disc en brut** | Sencer. El guió és l'`esborra.sh` d'aquesta carpeta. Després del `fstrim` hi queden rastres que n'haurien de ser 0: l'adreça (7), la referència del compte (121) i l'identificador de l'organisme (6). Als fitxers, l'adreça només surt a la bústia de proves; la referència surt a `comptes.db` i al seu WAL. La resta de comprovacions passen. Vegeu «Els rastres de `maquina1_09`», a sota |
| `maquina2_09_pantalles-js-tancat.log` | `ed54d2ab18c3…` | Codi de sortida 0, cap fallada | Sencer. El que veu qui torna a un compte ja esborrat |
| `maquina2_10_bretxa-sh.log` | `660dfed7520a…` | Codi de sortida 0, cap fallada | Sencer. Simulacre de bretxa amb una sessió oberta: la tanca, i tot plegat dura 21 segons |

## Els rastres de `maquina1_09`

Ho ha mirat el fil de l'assaig amb la màquina 1 apagada (`debugfs`: `testb`, `icheck` i `ncheck`; blocs de 4096). La sortida d'aquesta comprovació no és en cap registre d'aquesta carpeta.

- **Adreça, 7 rastres:** tots en blocs lliures de la partició arrel, sense cap fitxer (599661, 608829, 608830 i 636469).
- **Organisme, 6 rastres:** 3 en blocs lliures de la partició arrel (599657, 2388994 i 2389000) i 3 al diari intern d'ext4 de `/var/lib/xens.img` (inode 8; 562797, 562859 i 562863), que són noms de carpetes ja esborrades.
- Cap d'aquests 13 és en un fitxer viu. Per llegir-los cal ser root i anar al disc en brut.
- **Referència, 121 rastres:** `comptes.db` la conserva 90 dies al registre de seguretat, per disseny (`docs/tech/35`). Esperar-hi 0 era un error de la prova. **Els 121 no s'han classificat un per un:** no es pot dir que siguin tots d'aquí.
- **Per què el `fstrim` no va netejar els blocs lliures és una inferència, no està provat:** cadascun comparteix un tros de 64 KiB del disc virtual amb algun bloc ocupat, i aquest disc només descarta trossos sencers. Al servidor real la mida pot ser una altra.

La millora prevista és la S34, abans del 29/12/2026. El resultat del registre continua sent una fallada.
