# 03 · L'app del Xen al portàtil, amb una clau que només fa quatre ordres

22/12/2026 · Advisor (Claude), a petició d'Albert («Vull començar a usar el servei ASAP»). **Posat al dia pel Builder el 22/12/2026** amb les correccions de la [revisió del CTO de la PR 125](https://github.com/qtorb/9xadn/pull/125) i la CTO71 (aprovada per Albert). Ho revisa el CTO abans d'instal·lar-ho.

`xen-local` obre l'app (`web/xen`) al navegador del portàtil i parla amb el Xen de veritat, el del VPS. Ho fa per **una sola connexió SSH**, amb una **clau pròpia** que al VPS només pot fer quatre ordres.

```
navegador ──127.0.0.1:8129──▶ xen-local ══ una connexió ssh ══▶ xen-ordres ──▶ sudo -n -u xen xen-run vista | resposta | fet | resume
            (portàtil)                    clau de l'app           (VPS, usuari xenapp)
```

És un pont fins que l'E21 estigui desplegada. No la substitueix: no serveix per al mòbil ni per als provadors.

## Què hi ha a cada banda

- **Al portàtil:** `xen-local` i la clau `~/.ssh/xen_app`, sense frase. No cal carregar res a l'agent, ni tenir-hi la clau d'administració.
- **Al VPS:** l'usuari `xenapp`, que no té contrasenya. La seva única clau porta `restrict,command="/usr/local/bin/xen-ordres --data /var/lib/xen --xen ID"`: entri el que entri, s'executa `xen-ordres` i res més.
- **`xen-ordres`** rep una ordre per línia i en fa un `xen-run` com a `xen`. Només n'accepta quatre (`vista`, `resposta`, `fet`, `represa`) i en valida cada valor. No és cap intèrpret, i es nega a córrer com a `root`.

## Obrir-la

```
xen-local --obre
```

No té cap opció per dir quin Xen és, ni on són les dades, ni el sorteig: tot això ho fixa el VPS. Per tancar l'app, es tanca la finestra.

## Cec per defecte (CTO62 bis)

Des del **29/12/2026 (UTC)**, `xen-ordres` demana sempre la vista amb `--sorteig /var/lib/xen-sorteig/sorteig.json`. La data i el camí són dins del programa. Cap opció de `xen-local`, cap ordre i cap valor que arribi del portàtil pot demanar la vista sense el sorteig. Quan s'acaben els 14 dies, és `xen-run` qui torna a ensenyar-ho tot.

## Una sola connexió

El VPS limita les connexions SSH noves (`ufw limit`: 6 en 30 s). Abans, obrir l'app i respondre tres troballes en feia 7. Ara és **1**: la connexió s'obre amb la primera lectura i es reaprofita.

- Si la connexió es talla, una **lectura** es torna a demanar en una connexió nova.
- Una **resposta no es repeteix mai**: ningú sap si la primera ha arribat. L'app ensenya l'error, i la lectura següent diu com ha quedat.
- `xen-local` no obre més de 3 connexions en 30 s. Si hi arriba, l'app diu que esperi.
- Passada mitja hora sense cap ordre, el VPS tanca la connexió. La següent ordre n'obre una altra.

## Si no connecta

A la finestra de `xen-local` hi surt quin dels dos casos és:

- «la clau de l'app no s'accepta»: la clau no hi és, o no és la del servidor;
- «no hi ha connexió amb el servidor»: xarxa, o el VPS no respon.

## Instal·lar-ho (ho fa Claude des del portàtil; Albert no ha de fer res)

És la condició d'Albert a la CTO71: «la clau nova es crea i s'instal·la sense que jo hagi de fer res». Cal la clau d'administració carregada **només per a aquests passos**.

0. **Comprovar que el disc del portàtil és xifrat** (condició d'Albert a la BUILDER282). Sense permisos d'administrador, en PowerShell:
   ```
   (New-Object -ComObject Shell.Application).NameSpace('C:').Self.ExtendedProperty('System.Volume.BitLockerProtection')
   ```
   Ha de dir `1`. **Amb qualsevol altre valor, o cap, no es crea ni s'instal·la la clau:** s'atura aquí i es diu a Albert. Es pot contrastar com al runbook 01 §9: `manage-bde -status C:` (com a administrador) amb `Protection On` o, si el Windows és Home, Configuració → Privadesa i seguretat → Xifratge del dispositiu.
1. **Al portàtil, la clau i l'entrada de l'SSH** (PowerShell):
   ```
   ssh-keygen -t ed25519 -N '""' -C "app local xen" -f "$env:USERPROFILE\.ssh\xen_app"
   ```
   I a `~/.ssh/config`, amb la mateixa IP que `Host xen`:
   ```
   Host xen-app
       HostName IP_DEL_VPS
       User xenapp
       IdentityFile ~/.ssh/xen_app
       IdentitiesOnly yes
       BatchMode yes
   ```
2. **Compilar `xen-ordres`** per a linux/amd64 del commit de `main`, apuntar-ne el SHA-256, i pujar-lo al VPS amb `xen_app.pub` i `deploy/app-local/install-clau-app.sh`.
3. **Al VPS:**
   ```bash
   sudo sh install-clau-app.sh xen_app.pub "$XEN_ID" xen-ordres SHA256
   ```
   L'script comprova el SHA-256 abans d'instal·lar res, valida la regla de `sudo` amb `visudo` i la configuració de l'`sshd` amb `sshd -t` (afegeix `xenapp` a `AllowUsers`), i es pot tornar a executar.
4. **Comprovar-ho des del portàtil:**
   ```
   ssh -T xen-app
   ```
   Ha de respondre `{"xen-ordres":1}` i quedar-se esperant. Amb Ctrl+C se surt. Una ordre posada al darrere (`ssh xen-app id`) no s'executa: torna a sortir la mateixa línia.
5. **Obrir l'app** amb `xen-local --obre`, i treure la clau d'administració de l'agent.

**Per desfer-ho**, al VPS: `sudo userdel -r xenapp`, esborrar `/etc/sudoers.d/xen-app` i `/usr/local/bin/xen-ordres`, i treure `xenapp` d'`AllowUsers`.

## Seguretat

- **Què pot fer qui tingui la clau de l'app:** veure la vista del Xen, respondre una proposta, marcar-la com a feta i reprendre un Xen en pausa. Res més: ni `root`, ni un intèrpret, ni llegir cap fitxer, ni túnels (`restrict`), ni triar un altre Xen.
- **La clau d'administració** dona `root` des del 22/12 (PR 129). Ja no cal per fer servir l'app, i només s'ha de carregar per administrar.
- **La clau de l'app no té frase.** És al disc del portàtil, que ha de ser xifrat: es comprova abans d'instal·lar-la (pas 0). Si es perd el portàtil, es treu la seva línia d'`authorized_keys` al VPS.
- **La regla de `sudo` de `xenapp`** deixa executar `xen-run` com a `xen`. `xenapp` només hi pot arribar a través de `xen-ordres`, perquè la clau no li deixa executar res més.
- **Al portàtil**, `xen-local` només escolta en loopback, i refusa qualsevol `Host` o `Origin` que no sigui el seu. Un altre web obert al mateix navegador no hi pot entrar.
- **Sense entrada amb contrasenya:** qui faci servir la sessió de Windows d'Albert mentre l'app és oberta veu el Xen i pot respondre. Amb la clau de l'app, això és tot el que hi pot fer.
- `ssh` es crida amb `-T -a -x`, `BatchMode` i `ClearAllForwardings`: sense terminal, sense reenviar l'agent ni X11, i sense preguntes. `xen-local` no envia res fins que ha llegit la salutació de `xen-ordres`.
- `arch_test.go`: `cmd/xen-local` només importa `web` del projecte, i `cmd/xen-ordres` no importa cap paquet del projecte ni `net`.
- `cmd/xen-local/`, `cmd/xen-ordres/` i `web/app.go` són a `security/camins-sensibles.txt`.

## Decisions del Builder (aprovades per Albert el 22/12/2026)

| Núm. | Decisió | Per què |
|---|---|---|
| BUILDER277 | Una sola sessió SSH amb un protocol de línies (una ordre, una resposta), en lloc de la multiplexació d'OpenSSH | `ControlMaster` no existeix a l'OpenSSH de Windows, que és el del portàtil |
| BUILDER278 | El que la clau pot executar és un programa nou, `cmd/xen-ordres`, amb un usuari propi (`xenapp`) i una regla de `sudo` cap a `xen` | Com l'usuari `copia`. No toca l'usuari `xen` del servei, que no té intèrpret d'ordres |
| BUILDER279 | El cec el decideix el VPS: la data (29/12/2026 UTC) i el camí del sorteig són constants de `xen-ordres`, i `xen-local` perd `--xen`, `--data`, `--sorteig` i `--cec-des-de` | El que no es pot demanar des del portàtil no es pot demanar malament. El Xen i la carpeta queden fixats a la línia de la clau |
| BUILDER280 | Una resposta no es reenvia si la connexió falla després d'enviar-la. Si la connexió ja era morta abans d'enviar res, s'envia en una de nova | El primer cas és ambigu; el segon no és cap repetició |
| BUILDER281 | Com a molt 3 connexions noves en 30 s, i el VPS tanca la sessió després de 30 minuts sense ordres | La meitat del límit del VPS, perquè la còpia diària i l'administració tinguin les seves |
| BUILDER282 | La clau de l'app no té frase | Només pot fer quatre ordres, i així no cal l'agent. És el mateix tracte que la clau de la còpia. **Condició d'Albert:** comprovar que el disc del portàtil és xifrat abans d'instal·lar-la (pas 0) |

## Límits

- **Res d'això s'ha provat contra el VPS**, ni amb l'`ssh` de Windows, ni amb `ufw limit` de veritat. Les proves fan servir un `ssh` simulat que executa el `xen-ordres` de veritat.
- L'script d'instal·lació només s'ha comprovat amb `shellcheck` i `sh -n`: no s'ha executat.
- Fins que la clau nova sigui instal·lada, el `xen-local` nou no connecta. El d'abans continua funcionant amb la clau d'administració.
