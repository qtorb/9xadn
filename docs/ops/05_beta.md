# 05 · Beta amb compte: desplegament i tornada enrere

23/12/2026 · peça B9 del [doc 33](../tech/33_encarrec_beta.md). Els fitxers són a [`deploy/beta/`](../../deploy/beta). Demana l'E21 (a i b) instal·lat i en marxa ([runbook 02](02_e21.md)).

**Desplegar al servidor real necessita l'OK d'Albert.** El guió acaba sempre amb les altes tancades. Obrir-les és un pas a part (§5).

## 0. Què hi posa

| Peça | Com queda |
|---|---|
| 50 places, `b01`–`b50` | Usuari propi (`xen-bNN`, UID 60101–60150), carpeta 0700 i motor propi, engegat encara que la plaça sigui buida |
| Xen #1 | És la plaça `x1` del compte d'Albert. Mateix motor, mateix socket i mateixos binaris: `xen-api` hi arriba amb la llista tancada, i el motor no es reinicia |
| Límits per plaça (S10) | Motor: 256 MB, mig processador. Cicle: 768 MB, un processador. Disc: 100 MiB i 20.000 fitxers. Totes juntes, com a màxim la meitat de la memòria |
| Disc de les places | Un volum propi de 6 GiB (`/var/lib/xens.img`). Les places no poden omplir el disc del servidor |
| Correus (S12, S23) | `xen-id` i `xen-avis@` deixen els correus a la cua (`/var/lib/xen-cua`), segellats amb una clau pròpia. `xen-correu`, amb un altre usuari, és l'únic que té la contrasenya de la bústia i qui els envia |
| Còpies (S24) | Al portàtil, només el compte d'Albert. La base sencera i cada plaça, xifrades amb `age`, 10 dies a `/var/lib/xen-beta-copies` (només `root`) |
| Tallafoc | Les places surten només pel 443, i `xen-correu` pel 587. De la mateixa màquina, només el DNS. `xen-id` no té cap sortida |
| Cicles | Un cada 2 min 24 s, de les 05:00 a les 06:58 UTC. El Xen #1 continua a les 04:00 |

## 1. Abans

1. **Paquets del servidor:** `sudo apt install quota curl`. Les quotes necessiten el mòdul `quota_v2` del nucli; el guió ho comprova.
2. **El token de GitHub de la beta:** nou, *fine-grained*, de només repositoris públics i sense cap permís més. **Mai el del Xen #1.** El demana una finestra de Windows i va directe al servidor, sense quedar a cap fitxer de l'ordinador:
   ```powershell
   powershell -ExecutionPolicy Bypass -File deploy\beta\token-beta.ps1 -Servidor xen
   ```
3. **Un repo privat per comprovar el token.** Al servidor, escriu a `/etc/xen-run/beta-privats` un repo privat teu per línia (`propietari/nom`). El desplegament falla si el token en veu cap.
4. **El correu ha de funcionar** (`2-CORREU`): sense, no hi ha codi d'alta.

## 2. Preparar i portar el paquet

A l'ordinador, des de l'arrel del repositori i a l'etiqueta revisada:

```bash
sh deploy/beta/paquet.sh ../beta-paquet
```

Apunta't l'empremta que surt. Porta la carpeta al servidor i, **abans d'executar-ne res**, comprova-la:

```bash
scp -r ../beta-paquet xen:beta-paquet
```

```bash
ssh xen 'cd ~/beta-paquet && sha256sum SHA256SUMS && sha256sum -c --quiet SHA256SUMS && echo BÉ'
```

## 3. Instal·lar

```bash
sudo sh ~/beta-paquet/deploy/install-beta.sh ~/beta-paquet
```

- Primer ho comprova tot, token inclòs. Si falta res, no toca res.
- Si falla a mig fer, es desfà sol i diu si el Xen #1 és com abans.
- Refusa instal·lar-se si una plaça té dades i no és de cap compte (S22).
- Es pot repetir. L'app està aturada mentre canvia `xen-id` i `xen-api`.

## 4. Comprovar abans d'obrir

1. Entra a l'app amb el compte d'Albert, amb la contrasenya i el TOTP de sempre: hi ha de sortir el Xen #1.
2. `systemctl --failed` ha de sortir buit.
3. **Reinicia el servidor** i repeteix 1 i 2.
   Després, `sudo systemctl start xen-avis@prova.service`: ha d'arribar un correu a `XEN_ALERTA`. Prova la cua i `xen-correu` de punta a punta.
4. Obre `https://DOMINI/beta`: hi han de sortir les pantalles de l'alta. Obre les altes (§5), fes una alta nova des del mòbil amb un correu de veritat i torna-les a tancar.
5. Des del mòbil, demana una contrasenya nova i obre l'enllaç del correu (B7: només s'ha provat amb un navegador emulat).
6. **SPF, DKIM i DMARC.** Fes que una de les dues proves d'abans vagi a un correu de fora, per exemple de Gmail. A Gmail, «Mostra l'original» ha de dir `PASS` a les tres línies. No es pot assajar a la màquina virtual, que no té internet: es fa aquí, abans d'obrir.

## 5. L'interruptor

```bash
sudo /usr/local/sbin/xen-beta-obre
```

No obre si la política de privacitat no respon 200 en algun dels tres idiomes o hi queda alguna marca per resoldre, si algun servei o motor no funciona o si hi ha cap unitat fallida. No facis servir `xen-id altes obre` directament.

```bash
sudo xen-id altes tanca --fitxer /etc/xen-run/altes
```

```bash
sudo xen-id altes estat --fitxer /etc/xen-run/altes
```

Té efecte a la petició següent. No s'obren mentre falti res de la llista del doc 33 o hi hagi cap troballa alta oberta.

## 6. Tornar enrere

```bash
sudo /usr/local/sbin/xen-beta-desfes
```

Tanca les altes sempre. Què més fa depèn de si hi ha algú més que Albert (S22):

- **Només hi ha el compte d'Albert:** torna els binaris, les unitats, el tallafoc, Caddy, l'app i la còpia d'abans de la beta.
- **Hi ha algú més, o no es pot saber:** atura les 50 places i els seus cicles, i **deixa `xen-id`, `xen-api` i l'app**. Un `xen-id` d'abans de la beta no coneix les places i les esborraria dels comptes: la plaça d'una persona, amb el seu organisme, aniria a una altra. La gent hi entra, però no veu l'organisme.

**No esborra cap organisme ni cap compte,** i atura els esborrats demanats (a sota). Per tornar a engegar les places, repeteix el §3.

**Si és una actualització la que falla,** l'instal·lador torna sol a la versió anterior de la beta, i només si aquell `xen-id` coneix la taula de places i les altes han estat tancades tota l'estona. Si no, s'atura i avisa.

**Un cop obertes les altes amb beta-rc2, no es torna mai a beta-rc1.** El camí enrere és una rc2 corregida, amb les altes tancades mentrestant.

- `beta-rc1` no coneix els comptes sense app de codis: queden tancats, no hi entra ningú.
- Si algú hi prova la contrasenya bona, `beta-rc1` desa el compte sense la marca del mode. Llavors tampoc no entra en tornar a rc2.
- `xen-beta-desfes` no posa mai rc1: amb algú més que Albert, deixa `xen-id` i l'app i només atura les places.
- El paquet de rc1 (`9xadn-beta-23-12.zip`) ja no es fa servir.

**No posis mai a mà un `xen-id` d'abans de la beta** si hi ha comptes de provadors. Per veure quina plaça té cada compte, sense cap adreça:

```bash
sudo runuser -u xenid -- xen-id places --db /var/lib/xen-id/comptes.db
```

Si l'instal·lador diu que una plaça té dades i no és de cap compte, no les esborris: primer mira, amb la còpia de `/var/lib/xen-beta-copies`, de qui eren.

### Els esborrats demanats, mentre la beta és aturada

Si hi ha algú més que Albert, tornar enrere també atura la tasca que esborra (`xen-beta-esborra`). La política promet que un esborrat acaba en 30 dies, còpies incloses, i en el pitjor cas ja en gasta 25 ([runbook 06](06_copies_beta.md)). Per tant, **la tasca no pot estar aturada més de 4 dies.**

- **Qui torna enrere** (Albert, o Claude amb el seu permís) apunta el dia i l'hora, i avisa el CTO.
- **El CTO** mira el mateix dia si hi ha esborrats demanats. Surt la plaça, i res de qui és:

```bash
sudo runuser -u xenid -- xen-id feines --db /var/lib/xen-id/comptes.db
```

- **Abans que passin 4 dies,** Albert torna a instal·lar la beta (§3): la tasca s'engega sola. Si ha estat aturada més de 3 hores i hi ha esborrats pendents, demana una confirmació (runbook 07).
- **Si no es pot instal·lar** i la llista no és buida, Albert engega la tasca a mà un cop al dia, fins que torni la beta. Primer confirma que res no ve d'una còpia restaurada: després de 3 hores aturada, la tasca no esborra res sense aquesta confirmació ([runbook 07](07_esborrats_aturats.md)). Funciona amb la beta aturada i no engega cap plaça:

```bash
sudo /usr/local/sbin/xen-beta-esborra confirma && sudo systemctl start xen-beta-esborra.service
```

- **Si tampoc no va bé,** el CTO ho tracta com una incidència i ho diu a la persona abans que s'acabi el termini.

### Avisos repetits

Un servei que no para de caure envia, com a molt, 6 avisos per hora, i tots els serveis junts, 12. Així no tapen els correus de les altes. Els que no s'envien surten a `journalctl -u xen-correu` i a `systemctl --failed`. Quan un servei arriba als 6, el seu `xen-avis@` surt a `systemctl --failed` fins que es torna a instal·lar la beta o es fa `sudo systemctl reset-failed 'xen-avis@*'`.

### Un naixement encallat

Quan algú tria els seus repositoris, `xen-neix@bNN.path` engega el procés que crea l'organisme. Si aquell procés mor sempre, als 12 intents en una hora s'atura i arriba un avís. Quan estigui arreglat, amb la plaça que diu l'avís:

```bash
sudo systemctl reset-failed xen-neix@bNN.path xen-neix@bNN.service
```

```bash
sudo systemctl start xen-neix@bNN.path
```

## 7. Recuperar una còpia

Les còpies del servidor estan xifrades cap a la clau `age` d'Albert, que el servidor no té. Porta el fitxer a l'ordinador, desxifra'l amb `age -d -i CLAU` i torna'l a pujar. La base porta tots els comptes: no la deixis a l'ordinador. Una còpia de plaça és un `.tar.gz` amb la carpeta de l'organisme.

La còpia que arriba al portàtil (`comptes-latest.db.age`) té un sol compte, i el seu registre té forats: `xen-id verifica` només val amb la base sencera, i la passa la còpia diària al servidor.

## 8. Què no fa

- **Les còpies d'un compte esborrat no s'esborren a mà:** van xifrades i caduquen als 10 dies.
- **El 14 de març s'han d'esborrar a mà totes les còpies,** al servidor i al portàtil, per complir el 30 de març: `sudo find /var/lib/xen-beta-copies -name '*.age' -delete`.
- **Una còpia sencera del VPS** (les automàtiques d'OVHcloud) porta la credencial del correu i la clau de `systemd` que l'obre. S'ha de saber qui les pot baixar.
- **Si `xen-correu` no funciona**, el seu propi avís també espera a la cua fins que torni.

## 9. Obrir el registre d'una persona: només amb `xen-obre`

La política promet que cada obertura s'anota i s'avisa. Només es pot obrir per dos motius (MARCA40): la persona ho ha demanat (`peticio`) o cal arreglar una avaria (`avaria`).

```sh
sudo xen-obre b07 show                          # què ha fet l'organisme
sudo xen-obre b07 vista                         # les dades del dia d'avui
sudo xen-obre b07 fitxer CAMÍ                   # un fitxer de la carpeta de la plaça
```

Demana quatre respostes, una per línia: nom i cognoms; `persona`, o `agent` si ho fa un agent d'IA a petició d'aquella persona; el motiu; i una frase concreta. **La persona llegeix la frase**, a l'app i al correu. Digues què ha passat («El cicle del 20/01 es va aturar a mig fer.») i mai què hi ha al registre: ni títols, ni noms de projectes, ni respostes.

- **Primer anota i avisa, després obre.** Si no pot anotar o deixar el correu a la cua, no obre res. Si el servidor de correu falla, la cua ho torna a provar durant 48 hores.
- **Mai directament:** `xen-run show`, `vista`, `exporta` o `explica` sobre una plaça, llegir `/var/lib/xens` ni desxifrar `/var/lib/xen-beta-copies`. No hi ha res que ho impedeixi a qui té `root`: és un compromís.
- **Què no és obrir:** l'estat de les unitats, els recomptes que escriuen els cicles, `xen-id places` i `xen-run verify`.
- **Les còpies no s'obren al portàtil d'Albert, tampoc ara.** Si mai calgués, es restaura i s'obre al servidor (runbooks 06 i 07) i s'anota amb `xen-obre`.
- **Abans d'aquesta ordre** no s'havia d'obrir cap registre. Si n'hi va haver cap a mà, ha de constar aquí amb la data, la plaça, qui, per què i quan es va avisar la persona.
