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
| Cua de correus (S12) | `xen-id` corre sempre amb `--cua-dir`, i no arrenca si té SMTP i no té cua |
| Tallafoc | Les places surten només pel 443. De la mateixa màquina, només el DNS |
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
- Es pot repetir. L'app està aturada mentre canvia `xen-id` i `xen-api`.

## 4. Comprovar abans d'obrir

1. Entra a l'app amb el compte d'Albert, amb la contrasenya i el TOTP de sempre: hi ha de sortir el Xen #1.
2. `systemctl --failed` ha de sortir buit.
3. **Reinicia el servidor** i repeteix 1 i 2.
4. Obre les altes, fes una alta nova des del mòbil amb un correu de veritat i torna-les a tancar.
5. Des del mòbil, demana una contrasenya nova i obre l'enllaç del correu (B7: només s'ha provat amb un navegador emulat).

## 5. L'interruptor

```bash
sudo xen-id altes obre --fitxer /etc/xen-run/altes
```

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

Torna els binaris, les unitats, el tallafoc, Caddy i l'app d'abans de la beta. **No esborra cap organisme ni cap compte:** mentre la beta no hi és, els comptes nous entren però no veuen el seu organisme. Tornar a instal·lar-la els torna a servir.

## 7. Què no fa

- **No crea organismes ni n'esborra.** Triar repos (B4) i esborrar (B6) porten les seves pròpies unitats.
- **La còpia diària dels comptes** (`xen-id-copia`) és de l'E21 i portaria al portàtil d'Albert els correus dels provadors, xifrats. El doc 31, P3.4 ho prohibeix: s'ha de tancar a B6 **abans d'obrir**.
- **No hi ha còpia de les places** al servidor. També és de B6.
