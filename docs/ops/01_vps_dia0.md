# VPS del Xen · Runbook del dia 0

19/12/2026 · Advisor (Claude) per a Albert · Màquina: **OVHcloud VPS-2, Estrasburg**, 4 vCore, 8 GB, 75 GB NVMe, Ubuntu 26.04, còpia automatitzada estàndard.

Aplica el [doc 14](../tech/14_vps_desplegament.md) (passos 2–6 i 12) i els controls del VPS del Xen del [doc 21 §1.5](../tech/21_seguretat_per_disseny.md#15-vps-del-xen-ovhcloud-vps-2-estrasburg) (CTO32). No hi ha res que els contradigui; les diferències són a la [secció 11](#11-diferències-amb-el-doc-14-per-al-cto).

**Resultat en acabar (unes 1–1,5 h):** només SSH obert i només amb clau; `root`, `ubuntu` i contrasenyes tancats; tallafoc, fail2ban, actualitzacions automàtiques i hora UTC; usuari `xen` sense permisos i carpeta `/var/lib/xen` (configurable); i una còpia diària que arriba sola al teu portàtil Windows. El Xen encara **no** s'instal·la: això és el dia 6, quan B4 i B5 siguin a `main` ([secció 10](#10-dia-6-installar-el-xen)).

**Com llegir-lo:** els blocs `PowerShell` van al portàtil (PowerShell normal, no cal administrador si no ho diu). Els blocs `bash` van al VPS. Copia cada bloc sencer i comprova el resultat abans de passar al següent. On posa `IP_DEL_VPS`, posa-hi la IP del correu d'OVHcloud.

> **Regla d'or:** mentre toques l'SSH, deixa **una sessió oberta** i prova en una **finestra nova**. Si et tanques fora, entra per la consola KVM del panell d'OVHcloud amb l'usuari `albert` i la seva contrasenya.

---

## 0. Abans que arribi (al portàtil, 10 min)

### 0.1 Clau d'administració, amb frase de pas

Una clau **només per a aquesta màquina** (doc 21, F7). Quan et demani la frase de pas, posa'n una de llarga i desa-la al gestor de contrasenyes.

```powershell
ssh -V
ssh-keygen -t ed25519 -a 100 -C "admin xen-vps" -f "$env:USERPROFILE\.ssh\xen_admin"
```

### 0.2 Clau de la còpia diària, sense frase de pas

Aquesta clau la fa servir la tasca programada, que no pot escriure cap frase. Per això el servidor només li deixarà **descarregar la còpia**, res més (secció 7). Quan et demani la frase, prem **Intro dues vegades**.

```powershell
ssh-keygen -t ed25519 -C "copia diaria xen-vps" -f "$env:USERPROFILE\.ssh\xen_copia"
```

### 0.3 Agent SSH (perquè no t'hagi de demanar la frase a cada ordre)

En un **PowerShell com a administrador**:

```powershell
Get-Service ssh-agent | Set-Service -StartupType Automatic
Start-Service ssh-agent
```

Després, en un PowerShell normal:

```powershell
ssh-add "$env:USERPROFILE\.ssh\xen_admin"
```

---

## 1. Quan arribi el correu d'OVHcloud

El correu porta la **IP**, l'usuari (`ubuntu`) i un enllaç per veure la contrasenya inicial. A Ubuntu, OVHcloud no et dona `root` per SSH.

### 1.1 Dreceres SSH al portàtil

Canvia `IP_DEL_VPS` a la primera línia i enganxa el bloc sencer:

```powershell
$IP = "IP_DEL_VPS"
@"

Host xen
    HostName $IP
    User albert
    IdentityFile ~/.ssh/xen_admin
    IdentitiesOnly yes

Host xen-ubuntu
    HostName $IP
    User ubuntu

Host xen-copia
    HostName $IP
    User copia
    IdentityFile ~/.ssh/xen_copia
    IdentitiesOnly yes
    BatchMode yes
"@ | Add-Content -Encoding ascii "$env:USERPROFILE\.ssh\config"
```

### 1.2 Pujar les dues claus públiques

Et demanarà acceptar l'empremta del servidor (escriu `yes`) i la contrasenya del correu.

```powershell
scp "$env:USERPROFILE\.ssh\xen_admin.pub" "$env:USERPROFILE\.ssh\xen_copia.pub" xen-ubuntu:
```

*Opcional però recomanat:* abans d'escriure `yes`, obre la consola KVM del panell, entra-hi i executa `ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub`. L'empremta ha de ser la mateixa que et mostra el portàtil.

### 1.3 Primera entrada

```powershell
ssh xen-ubuntu
```

Si et demana canviar la contrasenya, canvia-la (serà temporal).

---

## 2. Sistema al dia, nom i hora (al VPS, com a `ubuntu`)

```bash
sudo hostnamectl set-hostname xen-vps
sudo timedatectl set-timezone Etc/UTC
sudo apt update && sudo apt -y full-upgrade
sudo apt -y install ufw fail2ban python3-systemd unattended-upgrades
```

Si `full-upgrade` ha instal·lat un nucli nou, reinicia ara (`sudo reboot`), espera un minut i torna a entrar amb `ssh xen-ubuntu`.

---

## 3. El teu usuari `albert` (al VPS, com a `ubuntu`)

`adduser` et demanarà una contrasenya: és la de `sudo` i la de la consola KVM. Llarga, i al gestor de contrasenyes. Prem Intro a la resta de preguntes.

```bash
sudo adduser --gecos "" albert
sudo usermod -aG sudo albert
sudo install -d -m 700 -o albert -g albert /home/albert/.ssh
sudo install -m 600 -o albert -g albert /home/ubuntu/xen_admin.pub /home/albert/.ssh/authorized_keys
```

**Prova en una finestra nova del portàtil** (no tanquis la d'`ubuntu`):

```powershell
ssh xen
```

Ja dins, comprova que `sudo` funciona (et demanarà la contrasenya d'`albert`):

```bash
sudo -v && echo SUDO_OK
```

Si surt `SUDO_OK`, a partir d'ara treballa **sempre** com a `albert` (`ssh xen`). Ja pots tancar la finestra d'`ubuntu`.

---

## 4. Tancar l'SSH (al VPS, com a `albert`)

El fitxer comença per `00-` perquè guanyi el `50-cloud-init.conf` d'OVHcloud, que pot tornar a activar les contrasenyes.

```bash
sudo tee /etc/ssh/sshd_config.d/00-9xadn.conf >/dev/null <<'EOF'
PermitRootLogin no
PasswordAuthentication no
KbdInteractiveAuthentication no
PubkeyAuthentication yes
AuthenticationMethods publickey
AllowUsers albert copia
MaxAuthTries 3
LoginGraceTime 30
X11Forwarding no
AllowAgentForwarding no
AllowTcpForwarding no
PermitTunnel no
ClientAliveInterval 300
ClientAliveCountMax 2
EOF
sudo sshd -t && sudo systemctl restart ssh
sudo sshd -T | grep -Ei '^(permitrootlogin|passwordauthentication|kbdinteractiveauthentication|authenticationmethods|allowusers|x11forwarding|allowtcpforwarding) '
```

Ha de sortir `permitrootlogin no`, `passwordauthentication no`, `kbdinteractiveauthentication no`, `authenticationmethods publickey`, `allowusers albert` i `allowusers copia`, i `no` a les dues últimes.

**Prova en una finestra nova:** `ssh xen` ha d'entrar; `ssh xen-ubuntu` ha de dir `Permission denied`. Si tot va bé, bloqueja `ubuntu`:

```bash
sudo passwd -l ubuntu
sudo usermod -s /usr/sbin/nologin ubuntu
```

---

## 5. Tallafoc, fail2ban, actualitzacions, hora i registres (al VPS)

### 5.1 Tallafoc: només SSH entrant

`limit` frena qui prova moltes connexions seguides.

```bash
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw limit OpenSSH
sudo ufw --force enable
sudo ufw status verbose
```

Ha de sortir `Status: active`, `deny (incoming)` i `22/tcp (OpenSSH) LIMIT IN`, també per a `(v6)`.

### 5.2 fail2ban

Amb només claus, ningú no pot endevinar res; fail2ban serveix per treure soroll i bloquejar escanejos.

```bash
sudo tee /etc/fail2ban/jail.local >/dev/null <<'EOF'
[DEFAULT]
backend = systemd
banaction = ufw
bantime = 1h
bantime.increment = true
findtime = 10m
maxretry = 5

[sshd]
enabled = true
EOF
sudo systemctl enable fail2ban
sudo systemctl restart fail2ban
sleep 3; sudo fail2ban-client status sshd
```

### 5.3 Actualitzacions de seguretat automàtiques

Reinicia sol si cal, a les **02:30 UTC**, abans del cicle del Xen (secció 10).

```bash
sudo tee /etc/apt/apt.conf.d/20auto-upgrades >/dev/null <<'EOF'
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
APT::Periodic::AutocleanInterval "7";
EOF
sudo tee /etc/apt/apt.conf.d/52-9xadn-upgrades >/dev/null <<'EOF'
Unattended-Upgrade::Automatic-Reboot "true";
Unattended-Upgrade::Automatic-Reboot-Time "02:30";
Unattended-Upgrade::Remove-Unused-Kernel-Packages "true";
EOF
sudo unattended-upgrade --dry-run 2>&1 | tail -3
systemctl list-timers apt-daily-upgrade.timer --no-pager
```

### 5.4 Hora

```bash
timedatectl
```

Ha de dir `Time zone: Etc/UTC`, `System clock synchronized: yes` i `NTP service: active`. Si `NTP service` no és `active`:

```bash
sudo timedatectl set-ntp true || sudo apt -y install chrony
```

### 5.5 Registres amb límit de mida

```bash
sudo mkdir -p /etc/systemd/journald.conf.d
printf '[Journal]\nSystemMaxUse=500M\n' | sudo tee /etc/systemd/journald.conf.d/9xadn.conf
sudo systemctl restart systemd-journald
```

### 5.6 Swap

No en cal: 8 GB de RAM i el cicle fa servir desenes de MB. Només comprova-ho:

```bash
free -h
```

---

## 6. Usuari `xen` i carpeta del registre (CTO4)

Usuari de sistema **sense intèrpret ni contrasenya**; la carpeta és seva i ningú més la pot llegir (0700). La ubicació del registre és **configurable** en un sol lloc: `/etc/xen-run/xen-run.env`. `xen-run` ja accepta `--data <carpeta>`, i el servei de B5 l'ha de llegir d'aquí.

```bash
sudo useradd --system --user-group --home-dir /var/lib/xen --no-create-home --shell /usr/sbin/nologin xen
sudo install -d -m 0700 -o xen -g xen /var/lib/xen
sudo install -d -m 0755 /etc/xen-run
echo 'XEN_DATA=/var/lib/xen' | sudo tee /etc/xen-run/xen-run.env
sudo chmod 0644 /etc/xen-run/xen-run.env
```

Per moure el registre a una altra carpeta més endavant: crea-la amb els mateixos permisos (`install -d -m 0700 -o xen -g xen`), canvia `XEN_DATA` en aquest fitxer i, a B5, posa la mateixa carpeta a `ReadWritePaths=` del servei.

---

## 7. Còpia diària al portàtil

**Com funciona:** cada dia a les 06:00 UTC, el VPS empaqueta la carpeta del registre en un `.tar.gz` (`xen-export`). Un usuari `copia`, que **només pot fer una cosa** (enviar aquest paquet), el dona al portàtil quan el portàtil el demana. La clau `xen_copia` no obre cap intèrpret, ni túnels, ni res més. Windows no porta `rsync`; amb aquest sistema n'hi ha prou amb `ssh` i `tar`, que ja hi són.

Fins a B6 el registre va **en clar**: no posis la carpeta de còpies dins de Dropbox ni Proton Drive, i tingues el disc xifrat (secció 9).

### 7.1 Al VPS: usuari `copia`, paquet i temporitzador

```bash
sudo useradd --system --user-group --create-home --home-dir /var/lib/xen-copia --shell /bin/sh copia
sudo install -d -m 0750 -o root -g copia /var/lib/xen-export
sudo install -d -m 0700 -o copia -g copia /var/lib/xen-copia/.ssh
echo "restrict,command=\"/usr/local/sbin/xen-copia-envia\" $(sudo cat /home/ubuntu/xen_copia.pub)" | sudo tee /var/lib/xen-copia/.ssh/authorized_keys
sudo chown copia:copia /var/lib/xen-copia/.ssh/authorized_keys
sudo chmod 0600 /var/lib/xen-copia/.ssh/authorized_keys

sudo tee /usr/local/sbin/xen-copia-envia >/dev/null <<'EOF'
#!/bin/sh
exec cat /var/lib/xen-export/xen-latest.tar.gz
EOF
sudo chmod 0755 /usr/local/sbin/xen-copia-envia

sudo tee /usr/local/sbin/xen-export >/dev/null <<'EOF'
#!/bin/sh
# Empaqueta la carpeta del Xen per a la copia diaria (lectura nomes per al grup copia).
set -eu
. /etc/xen-run/xen-run.env
OUT=/var/lib/xen-export
tmp=""
trap 'rm -f "$tmp"' EXIT
umask 077
tmp=$(mktemp "$OUT/.xen.XXXXXX")
tar -C "$XEN_DATA" -czf "$tmp" .
chgrp copia "$tmp"
chmod 0640 "$tmp"
mv -f "$tmp" "$OUT/xen-latest.tar.gz"
tmp=""
EOF
sudo chmod 0755 /usr/local/sbin/xen-export

sudo tee /etc/systemd/system/xen-export.service >/dev/null <<'EOF'
[Unit]
Description=9xADN: paquet diari del Xen per a la copia

[Service]
Type=oneshot
ExecStart=/usr/local/sbin/xen-export
NoNewPrivileges=yes
ProtectSystem=strict
ReadWritePaths=/var/lib/xen-export
ProtectHome=yes
PrivateTmp=yes
PrivateNetwork=yes
EOF
sudo tee /etc/systemd/system/xen-export.timer >/dev/null <<'EOF'
[Unit]
Description=9xADN: paquet diari del Xen, 06:00 UTC

[Timer]
OnCalendar=*-*-* 06:00:00 UTC
Persistent=true

[Install]
WantedBy=timers.target
EOF
sudo systemctl daemon-reload
sudo systemctl enable --now xen-export.timer
sudo systemctl start xen-export.service
ls -l /var/lib/xen-export
```

Ha de sortir `xen-latest.tar.gz`, de propietari `root` i grup `copia`, amb `-rw-r-----`. Ara és gairebé buit: el Xen encara no hi és.

### 7.2 Al portàtil: prova a mà

```powershell
cmd /c "ssh xen-copia > %TEMP%\prova-xen.tar.gz"
tar -tzvf "$env:TEMP\prova-xen.tar.gz"
```

Ha de llistar `./` sense errors. (El `cmd /c` és a propòsit: la redirecció de PowerShell 5 espatlla els fitxers binaris.)

### 7.3 Al portàtil: guió de còpia

Desa les còpies a `C:\Users\<tu>\9xadn-copies`, una per dia, i en guarda 60 dies. Deixa constància a `copia.log`.

```powershell
New-Item -ItemType Directory -Force "$env:USERPROFILE\9xadn-copies" | Out-Null
@'
@echo off
setlocal
set "DEST=%USERPROFILE%\9xadn-copies"
for /f %%d in ('powershell -NoProfile -Command "Get-Date -Format yyyy-MM-dd"') do set "D=%%d"
set "F=%DEST%\xen-%D%.tar.gz"
ssh xen-copia > "%F%.part" 2>> "%DEST%\copia.log"
if errorlevel 1 goto error
tar -tzf "%F%.part" > nul 2>> "%DEST%\copia.log"
if errorlevel 1 goto error
move /y "%F%.part" "%F%" > nul
forfiles /p "%DEST%" /m "xen-*.tar.gz" /d -60 /c "cmd /c del @path" > nul 2>&1
echo %D% %TIME% OK >> "%DEST%\copia.log"
exit /b 0
:error
del "%F%.part" > nul 2>&1
echo %D% %TIME% ERROR >> "%DEST%\copia.log"
exit /b 1
'@ | Set-Content -Encoding ascii "$env:USERPROFILE\9xadn-copies\copia-xen.cmd"

& "$env:USERPROFILE\9xadn-copies\copia-xen.cmd"
Get-Content "$env:USERPROFILE\9xadn-copies\copia.log" -Tail 3
```

L'última línia ha d'acabar en `OK`.

### 7.4 Al portàtil: tasca diària

Cada dia a les 08:30 (hora del portàtil). Si l'ordinador estava apagat, s'executa en engegar-lo.

```powershell
$a = New-ScheduledTaskAction -Execute "$env:USERPROFILE\9xadn-copies\copia-xen.cmd"
$t = New-ScheduledTaskTrigger -Daily -At "08:30"
$s = New-ScheduledTaskSettingsSet -StartWhenAvailable -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
Register-ScheduledTask -TaskName "9xADN copia diaria del Xen" -Action $a -Trigger $t -Settings $s
Start-ScheduledTask -TaskName "9xADN copia diaria del Xen"
Start-Sleep 10; Get-Content "$env:USERPROFILE\9xadn-copies\copia.log" -Tail 1
```

**Restaurar una còpia** (quan calgui): `tar -xzf xen-AAAA-MM-DD.tar.gz -C <carpeta buida>`.

---

## 8. Comprovació final (al VPS)

```bash
sudo sshd -T | grep -Ei '^(permitrootlogin|passwordauthentication|authenticationmethods|allowusers) '
sudo ufw status verbose | head -5
sudo fail2ban-client status sshd | tail -3
timedatectl | grep -E 'Time zone|synchronized|NTP'
systemctl list-timers --all --no-pager | grep -E 'apt-daily-upgrade|xen-export'
ls -ld /var/lib/xen /var/lib/xen-export /var/lib/xen-copia
cat /etc/xen-run/xen-run.env
sudo ss -tulpn
```

A `ss`, l'única cosa escoltant fora de `127.0.0.x`/`::1` ha de ser el port **22**. Si n'hi ha cap altra, para i digues-m'ho.

**Còpia del proveïdor:** al panell d'OVHcloud, al VPS, comprova que la **còpia de seguretat automatitzada** està activa i apunta't a quina hora es fa i quants dies guarda. Si el panell deixa fer una instantània manual, fes-ne una ara: és el «dia 0 net».

Envia'm (o al CTO) la sortida d'aquest bloc i del `copia.log`, i el dia 0 queda tancat.

---

## 9. Fora del servidor (ho fas tu, 20 min)

Són les portes que se salten tot l'anterior (doc 21: F7, A7, A8).

1. **2FA a OVHcloud.** Compte → Seguretat → doble autenticació amb una app TOTP (i una clau de seguretat si en tens). **Imprimeix o desa els codis de recuperació.** Qui entri al panell pot obrir la consola KVM, reinstal·lar el VPS o llegir les còpies.
2. **2FA al correu** al qual arriben els avisos i restabliments d'OVHcloud i GitHub. És la clau mestra de tot: si el perden, es pot restablir la resta.
3. **2FA a GitHub** (`qtorb`) i repàs de Settings → SSH keys, Personal access tokens i Applications: treu el que no reconeguis o ja no facis servir.
4. **Gestor de contrasenyes** amb: frase de pas de `xen_admin`, contrasenya d'`albert` al VPS, codis de recuperació d'OVHcloud i GitHub.
5. **Disc del portàtil xifrat.** En un PowerShell d'administrador, `manage-bde -status C:` ha de dir `Protection On`. Si el Windows és Home: Configuració → Privadesa i seguretat → Xifratge del dispositiu.
6. **Còpia de la clau `xen_admin`**, xifrada (és a dir, amb la frase de pas), en un lloc fora del portàtil. Si la perds, encara pots entrar per la consola KVM amb `albert` i la seva contrasenya, i afegir-hi una clau nova.
7. **Avisos d'OVHcloud** al correu bo (incidències, facturació i fi de contracte), perquè una targeta caducada no apagui el Xen.

---

## 10. Dia 6: instal·lar el Xen

> **No executar fins que les PR 53 (B4) i 54 (B5) siguin a `main`.** Els fitxers bons són a `deploy/`. Detall: [doc del Builder 11 §4](../builder/11_runner_b5.md). Primer dia real: el dia 6, amb regles **v2** (fila DIA6-v2 del registre).

1. Compilar `xen-run` per a Linux amd64 a partir d'una **etiqueta revisada** de `main`, i apuntar-se'n el SHA-256.
2. Copiar al VPS el binari i la carpeta `deploy/` (`scp`).
3. Instal·lar-ho amb `sudo sh deploy/install.sh ./xen-run <SHA-256>`. Si el SHA-256 no coincideix, no instal·la res. Fa servir `XEN_DATA` d'`/etc/xen-run/xen-run.env`, posa `ReadWritePaths` igual i **no** activa el temporitzador.
4. Comprovar que `systemd-analyze security xen.service` dona ≤ 2,0 (`install.sh` ja ho ensenya).
5. El `User-Agent` (https://qtorb.com) i la llista blanca de hosts els porta el programa (B4): no cal tocar res.
6. Crear el Xen (CTO39, CTO64). L'ADN surt a l'atzar, no es tria i no es torna a sortejar. Posa-hi el nom que vulguis:

   ```bash
   sudo -u xen xen-run crea --data /var/lib/xen --name "NOM" --rules v2
   ```

   Escriu l'identificador del Xen i l'ADN que li ha tocat. Si respon `exists` i a `/var/lib/xen` no hi ha cap Xen, vol dir que un `crea` anterior es va tallar abans d'acabar, i l'ADN no es va arribar a ensenyar. En aquest cas, esborra la carpeta `/var/lib/xen/.crea` (`sudo rm -r /var/lib/xen/.crea`) i torna-ho a fer. El `life.json` queda a `/var/lib/xen/<identificador>/` i viatja amb la còpia diària; el primer dia, desa'n també una còpia a part (per exemple, al gestor de contrasenyes). Afegeix `XEN_ID=<identificador>` a `/etc/xen-run/xen-run.env` (`sudo nano /etc/xen-run/xen-run.env`) i ancora la teva curiositat:

   ```bash
   sudo -u xen xen-run anchor --data /var/lib/xen --xen <identificador> --qid Q… --text "…"
   ```

7. Primer cicle a mà, **amb el servei** (així es prova també l'aïllament):

   ```bash
   sudo systemctl start xen.service
   journalctl -u xen --no-pager | tail -n 30
   sudo -u xen xen-run show --data /var/lib/xen --xen <identificador>
   sudo -u xen xen-run verify --data /var/lib/xen --xen <identificador>
   ```

   Si tot és correcte, activa el temporitzador: `sudo systemctl enable --now xen.timer`. **Aquí comença el dia 1 dels 7.** Si surt `font_fallida` per la xarxa, el primer que cal mirar és l'aïllament del servei. Fes sempre servir `sudo -u xen`, mai `xen-run` com a `root`.
8. L'endemà, comprova que `copia.log` diu `OK`. El paquet porta el registre i també `reports/` (l'informe de cada dia, només amb QID i xifres).

Per respondre a una troballa: `sudo -u xen xen-run feedback --data /var/lib/xen --xen <identificador> --troballa <núm.> --resposta segueix|guarda|per_aqui_no|ja_ho_sabia`.

---

## 11. Diferències amb el doc 14 (per al CTO)

- **Usuari inicial `ubuntu`, no `root`**: és el que dona la imatge d'Ubuntu d'OVHcloud. Es bloqueja al pas 4.
- **fail2ban** afegit (el doc 14 no el demana). Amb `banaction = ufw`.
- **Còpia al portàtil**: el portàtil és Windows i no té `rsync`. En comptes d'`rsync` per SSH amb l'usuari d'administració, un usuari `copia` amb una clau limitada a una sola ordre (`restrict,command=`) que entrega un `.tar.gz` fet per root a les 06:00 UTC. La clau de la còpia no pot llegir res més ni obrir cap intèrpret, i la carpeta del Xen continua amb 0700. A B6 el paquet passa a ser la `.9x` xifrada.
- **Hores fixades**: reinici automàtic 02:30 UTC, cicle proposat 04:00 UTC, paquet 06:00 UTC, descàrrega 08:30 hora local.
- **Carpeta configurable (CTO4)**: `/etc/xen-run/xen-run.env` amb `XEN_DATA`. El servei de B5 l'ha de fer servir.
- Si el CTO ja havia lliurat els guions `1-preparar.sh` i `2-tancar-ssh.sh` (PR 25), aquest runbook en fa la mateixa feina. **Fes servir un dels dos, no tots dos.** A B5 el Builder pot convertir aquest document en guió dins de `deploy/`.

---

## 12. Validació a cegues: sorteig amagat fins al 13/1 (CTO62 bis, E14c)

Durant els 14 dies de la validació, cap sortida ha de dir el mode del dia (`agenda` o `llista`), ni el nombre de peticions, que el podria delatar. El sorteig es fa abans del dia 1. Al repo només s'hi publica la seva **empremta** (SHA-256). El fitxer es queda al VPS fins al **13/1**, i aquell dia es publica perquè qualsevol pugui comprovar que és el mateix.

> El registre del VPS **porta el mode de cada cicle** (el necessita `verify`). Per això, durant els 14 dies, la còpia diària al portàtil és la `.9x` xifrada, no el `.tar.gz` en clar (12.3). No obris el registre ni `sorteig.json` al VPS. La còpia automatitzada d'OVHcloud també els porta en clar: no en restauris cap fins al 13/1, tret que sigui una emergència.

Les ordres d'aquesta secció es fan al VPS, com a `albert`, i suposen que `/etc/xen-run/xen-run.env` porta `XEN_DATA` i `XEN_ID` (secció 10).

### 12.1 Abans del dia 1: el sorteig i la seva empremta

```bash
sudo install -d -m 0700 -o xen -g xen /var/lib/xen-sorteig
. /etc/xen-run/xen-run.env
sudo -u xen xen-run sorteig --data "$XEN_DATA" --xen "$XEN_ID" --inici 2026-12-30 --out /var/lib/xen-sorteig/sorteig.json
```

Escriu dos fitxers i **cap mode per pantalla**:

- `sorteig.json`, amb `-rw-------` i propietari `xen`. **No l'obris.**
- `sorteig.json.sha256`, l'empremta. Té una sola línia: `<64 hex>  sorteig.json`.

L'ordre no sobreescriu mai res. Si ja existeixen, respon `exists`: el sorteig es fa una sola vegada.

L'empremta sí que es pot mirar:

```bash
sudo cat /var/lib/xen-sorteig/sorteig.json.sha256
```

Desa aquesta línia, exactament igual, al repo com a `validacio/sorteig.sha256` (amb una PR, abans del dia 1). **Mai `sorteig.json`.**

### 12.2 El servei: `tick` amb el sorteig

La línia `tick` del servei v2 és a [`deploy/xen-v2.conf`](../../deploy/xen-v2.conf), que s'instal·la com a `/etc/systemd/system/xen.service.d/v2.conf` (secció 13). Per a la validació, en lloc de `--mode agenda` hi va:

```text
--sorteig /var/lib/xen-sorteig/sorteig.json
```

El fitxer porta les dues línies: la del mode fix, activa, i la del sorteig, comentada. Al VPS, el canvi del 29/12 a les 12:00 UTC el fa `/usr/local/sbin/xen-canvi-sorteig`, que reescriu `v2.conf` sencer amb un text fix. **Els `--permet` d'aquell text han de ser els mateixos tres del fitxer**; si no, tots els cicles de la validació acabarien amb `font_no_permesa` ([doc 30](../tech/30_encarrec_fonts.md), §3, passos 4 i 7).

**Les fonts no es canvien durant la validació.** Del 30/12/2026 al 12/1/2027 (UTC, tots dos inclosos), `xen-run fonts` es nega sempre amb `fonts_congelades` i no escriu res. Les dates són dins del programa: cap opció, variable ni fitxer ho treu. A més, `verify --sorteig` acaba amb `verify_mismatch` si troba un esdeveniment `fonts` dins dels 14 dies del sorteig.

Sense `--empremta`, `xen-run` fa servir l'empremta que hi ha al costat (`sorteig.json.sha256`). Cada dia, abans de fer cap petició, comprova que el sorteig coincideix amb l'empremta. Si no coincideix, `tick` acaba amb `sorteig_no_coincideix` i no llegeix res.

Dins dels 14 dies, la sortida del servei només diu «cicle N: Y fallides, Z propostes», les accions i les propostes. `show` no diu mai el mode.

Si durant els 14 dies vols comprovar el registre, fes servir sempre `verify` **amb** `--sorteig /var/lib/xen-sorteig/sorteig.json`. Així només diu cicles, propostes i accions. Sense `--sorteig`, `verify` diu també quants esdeveniments i nodes té el registre, i això pot delatar el mode.

El mateix val per a `show`: amb `--sorteig`, dins dels 14 dies, una font fallida surt només amb el codi (`font_fallida no_gravat`), sense el node. I dins dels 14 dies no passis mai `--mode` amb `--sorteig`: `cycle` i `tick` el refusen amb `bad_flags`, sigui quin sigui el mode.

### 12.3 Còpia diària xifrada durant els 14 dies

**Frase de pas de la còpia.** Ha de tenir 12 caràcters o més. Desa-la al gestor de contrasenyes: sense ella, la còpia no s'obre.

```bash
sudo install -m 0600 -o root -g root /dev/null /etc/xen-run/frase-copia
sudo nano /etc/xen-run/frase-copia
```

**Carpeta on `xen` escriu la `.9x`.** La carpeta de la còpia és de `root` i `copia`, i `xen` no hi pot entrar.

```bash
sudo install -d -m 0700 -o xen -g xen /var/lib/xen-export-xen
```

**Substitueix el paquet en clar per la `.9x`.**

```bash
sudo tee /usr/local/sbin/xen-export >/dev/null <<'FI'
#!/bin/sh
# Copia diaria durant la validacio: la .9x xifrada (xen-run exporta), mai la carpeta en clar.
set -eu
. /etc/xen-run/xen-run.env
OUT=/var/lib/xen-export
STAGE=/var/lib/xen-export-xen/xen.9x
tmp=""
trap 'rm -f "$tmp" "$STAGE"' EXIT
umask 077
rm -f "$STAGE" "$OUT/xen-latest.tar.gz"
runuser -u xen -- /usr/local/bin/xen-run exporta --data "$XEN_DATA" --xen "$XEN_ID" --out "$STAGE" < /etc/xen-run/frase-copia
tmp=$(mktemp "$OUT/.xen.XXXXXX")
runuser -u xen -- cat "$STAGE" > "$tmp"
chgrp copia "$tmp"
chmod 0640 "$tmp"
mv -f "$tmp" "$OUT/xen-latest.9x"
tmp=""
FI
sudo tee /usr/local/sbin/xen-copia-envia >/dev/null <<'FI'
#!/bin/sh
exec cat /var/lib/xen-export/xen-latest.9x
FI
sudo mkdir -p /etc/systemd/system/xen-export.service.d
printf '[Service]\nReadWritePaths=/var/lib/xen-export-xen /var/lib/xen\n' | sudo tee /etc/systemd/system/xen-export.service.d/validacio.conf
sudo systemctl daemon-reload
sudo systemctl start xen-export.service
ls -l /var/lib/xen-export
```

- `/var/lib/xen` és `XEN_DATA`. Si la teva és una altra carpeta, canvia-la a `validacio.conf`: `exporta` hi escriu el bloqueig mentre llegeix.
- Ha de sortir `xen-latest.9x` (grup `copia`, `-rw-r-----`) i **cap** `xen-latest.tar.gz`.
- `xen-export` corre com a `root`, però llegeix la `.9x` de `xen` **amb els permisos de `xen`** (`runuser -u xen -- cat`). Així, si el procés del Xen fos compromès, un enllaç a un fitxer de `root` no el faria copiar a `xen-latest.9x`.

**Al portàtil, el guió de còpia en versió `.9x`.** Comprova que el fitxer comença per `9X02` en lloc de fer-ne `tar -t`.

```powershell
@'
@echo off
setlocal
set "DEST=%USERPROFILE%\9xadn-copies"
for /f %%d in ('powershell -NoProfile -Command "Get-Date -Format yyyy-MM-dd"') do set "D=%%d"
set "F=%DEST%\xen-%D%.9x"
ssh xen-copia > "%F%.part" 2>> "%DEST%\copia.log"
if errorlevel 1 goto error
powershell -NoProfile -Command "$b=[IO.File]::ReadAllBytes('%F%.part'); if ($b.Length -lt 4 -or [Text.Encoding]::ASCII.GetString($b,0,4) -ne '9X02') { exit 1 }"
if errorlevel 1 goto error
move /y "%F%.part" "%F%" > nul
forfiles /p "%DEST%" /m "xen-*.9x" /d -60 /c "cmd /c del @path" > nul 2>&1
echo %D% %TIME% OK 9x >> "%DEST%\copia.log"
exit /b 0
:error
del "%F%.part" > nul 2>&1
echo %D% %TIME% ERROR >> "%DEST%\copia.log"
exit /b 1
'@ | Set-Content -Encoding ascii "$env:USERPROFILE\9xadn-copies\copia-xen.cmd"

& "$env:USERPROFILE\9xadn-copies\copia-xen.cmd"
Get-Content "$env:USERPROFILE\9xadn-copies\copia.log" -Tail 1
```

- L'última línia ha d'acabar en `OK 9x`. La tasca diària (7.4) no canvia.
- **Restaurar** una `.9x`: `xen-run importa --data <carpeta buida> --in xen-AAAA-MM-DD.9x`, amb la frase a la primera línia de l'entrada.

### 12.4 Revelació: el 13/1

1. Treu el sorteig del VPS.

   ```bash
   sudo cat /var/lib/xen-sorteig/sorteig.json
   ```

   Desa'l al repo com a `validacio/sorteig.json`, al costat de `validacio/sorteig.sha256`, amb una PR.
2. Comprova l'empremta. Es fa des de la carpeta `validacio/` del repo, en Linux o en Git Bash:

   ```bash
   sha256sum -c sorteig.sha256
   ```

   Ha de dir `sorteig.json: OK`.
3. Verifica tot el registre contra el sorteig publicat.

   ```bash
   . /etc/xen-run/xen-run.env
   sudo -u xen xen-run verify --data "$XEN_DATA" --xen "$XEN_ID" --sorteig /var/lib/xen-sorteig/sorteig.json --empremta /ruta/al/repo/validacio/sorteig.sha256
   ```

   Ha d'acabar en «verificat sense cap font». Si respon `sorteig_no_coincideix`, el sorteig del VPS no és el de l'empremta publicada. Si respon `verify_mismatch`, algun cicle no té el mode sortejat. En els dos casos, **no s'ajusta res**: es reporta.
4. Torna a la còpia en clar: torna a escriure `xen-export` i `xen-copia-envia` de la secció 7.1 i el guió de 7.3. Després, esborra els fitxers que ja no calen:

   ```bash
   sudo rm /etc/systemd/system/xen-export.service.d/validacio.conf /etc/xen-run/frase-copia /var/lib/xen-export/xen-latest.9x
   sudo systemctl daemon-reload
   ```

---

## 13. Registre: Xen #1 posat en marxa (21/12/2026)

Fet per Claude des del portàtil d'Albert. Encara **no** s'ha fet el sorteig ni la còpia `.9x` de la secció 12: s'han de fer abans del 30/12.

- **Binari:** `xen-run` de `main` 13d1df8 (codi igual que 4f3e6e3), `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath ./cmd/xen-run`, SHA-256 `d88123e6a4c476bd805a752eba0fea54c67d3a57b60a7fef84df090583a747da`. Instal·lat amb `deploy/install.sh`. No hi havia cap etiqueta revisada.
- **Token:** credencial `github-token` (el nom que llegeix `xen-run`, no `github` com deia la guia del token), xifrada amb la clau de la màquina perquè el VPS no té TPM: `systemd-creds encrypt --with-key=host --name=github-token … /etc/credstore.encrypted/github-token` (0400). El fitxer de pas s'ha esborrat amb `shred`. El token no s'ha mostrat enlloc.
- **Servei v2:** el `deploy/xen.service` de `main` encara crida `tick` a la manera v1. S'hi ha afegit `/etc/systemd/system/xen.service.d/v2.conf`:

  ```ini
  [Service]
  LoadCredentialEncrypted=github-token:/etc/credstore.encrypted/github-token
  ExecStart=
  ExecStart=/usr/local/bin/xen-run tick --data ${XEN_DATA} --xen ${XEN_ID} --permet github:qtorb/9xadn --permet github:qtorb/rosmarops-web --mode agenda
  ```

  Des de l'E25, aquest fitxer és al repo: [`deploy/xen-v2.conf`](../../deploy/xen-v2.conf), ja amb les tres fonts noves (vegeu el final d'aquesta secció).

  `--mode agenda` només fins al 30/12. Per a la validació, canvia'l per `--sorteig /var/lib/xen-sorteig/sorteig.json` (12.2): amb `--mode` dins dels 14 dies, `tick` falla si no coincideix amb el sorteig. `systemd-analyze security xen.service`: 1,1.
- **Xen #1:** `crea --graph projectes --font github:qtorb/9xadn --font github:qtorb/rosmarops-web`. `XEN_ID=5534215c-cca2-4d11-9972-5c9ceaa94595`. Primer cicle amb el servei, 21/12 09:49 UTC: 13 peticions, 0 fallides, 0 propostes, sense avís `sense_token`. `verify`: 1 cicle, 10 esdeveniments, 110 nodes. `xen.timer` actiu (04:00 UTC). Sense `HTTPS_PROXY`: el VPS arriba a `api.github.com` directament.
- **Carpeta del sorteig:** `/var/lib/xen-sorteig` ja creada (0700, `xen`).
- **sudo sense contrasenya, només per al Xen** (decisió d'Albert, 21/12): `/etc/sudoers.d/xen-ordres`:

  ```text
  albert ALL=(xen) NOPASSWD: /usr/local/bin/xen-run
  albert ALL=(root) NOPASSWD: /usr/bin/systemctl start xen.service, /usr/bin/systemctl start xen-export.service, /usr/bin/journalctl --no-pager -u xen.service -n 100
  ```

  Per tant, `sudo -u xen xen-run …` (sorteig, `verify`, `show`, `resposta`, `fet`) ja no demana contrasenya. Qualsevol altra ordre de root sí, i la contrasenya de `sudo` d'`albert` **no es coneix** (la desada no funciona i el restabliment per KVM no va sortir). Per a la 12.3 o la migració caldrà restablir-la abans.
- **KVM d'OVH, per a la propera vegada:** la consola perd la tecla Maj en els símbols (`"`→`'`, `(`→`9`, `>`→`.`, `:`→`;`), però les majúscules funcionen. Per escriure un fitxer sense símbols amb Maj: `sed -n 's,xen-vps,TEXT,w FITXER' /etc/hostname`, amb `\d040` = `(`, `\d041` = `)`, `\d058` = `:`. Per entrar al GRUB: «Send CtrlAltDel» i, de seguida, Esc moltes vegades; arrencar l'entrada editada amb F10.

**21/12, 14:08 UTC · còpia .9x (12.3) i PR 104.** Binari de `main` 327a337 instal·lat (SHA-256 `acc123e34e511d9a928eac27542c9afa047df15d4e9f8df88868626cb4ec550b`). `frase-copia` creada (la frase és a Proton Pass, «xen-vps frase copia»; ha arribat al VPS pel porta-retalls i `scp`, sense mostrar-se). `xen-export`, `xen-copia-envia` i `validacio.conf` com a la 12.3, amb `runuser -u xen -- cat`. Prova: `xen-latest.9x` comença per `9X02`; `importa` en una carpeta buida amb la frase i `verify` donen el mateix registre (1 cicle, 110 nodes). El portàtil ja baixa la `.9x` (`copia.log`: `OK 9x`; el guió vell, a `copia-xen.cmd.targz-abans`). Per fer-ho sense la contrasenya de `sudo`: consola KVM, regla temporal de `sudoers` només per a un guió, i la regla es treu sola en acabar. Encara falta el sorteig (12.1) i passar el servei a `--sorteig` (12.2).

**22/12, 05:33 UTC · `sudo` complet sense contrasenya per a `albert`** (decisió d'Albert, 22/12, després que la contrasenya de `sudo` es perdés). `/etc/sudoers.d/zz-albert`, 0440 `root:root`:

```text
albert ALL=(ALL:ALL) NOPASSWD: ALL
```

- **Què vol dir:** la clau SSH d'administració, protegida amb frase, és l'única barrera fins a `root`. Qui controli el portàtil amb la clau carregada controla el VPS. La contrasenya de `sudo` ja no fa falta per a res. L'SSH continua només amb clau i sense `root`.
- **Com s'ha fet:** consola KVM, GRUB amb `console=tty1 init=/bin/bash` només per a aquella arrencada, `visudo -cf` abans d'instal·lar la regla i `visudo -c` després. Tres reinicis entre les 05:30 i les 05:33 UTC, perquè al primer no es va arribar a temps al GRUB.
- **Comprovat després:** `sudo -n true` per SSH, cap unitat fallida, temporitzadors actius i `xen-run verify` amb codi 0.
- **Per tornar enrere:** `sudo rm /etc/sudoers.d/zz-albert`. La regla limitada `xen-ordres` continua al seu lloc.

**E25 · canvi de fonts del Xen #1 (previst el 25/12; encara no fet).** Aprovat per Albert el 23/12: entren `qtorb/masover-lab` i `qtorb/rosmarops`, i surt `qtorb/rosmarops-web`. Els vuit passos, les condicions i la marxa enrere són al [doc 30](../tech/30_encarrec_fonts.md), §3. El que hi posa aquest repo:

- **L'ordre.** Dona la llista sencera nova, no fa cap petició i no demana pausa:

  ```bash
  . /etc/xen-run/xen-run.env
  sudo -u xen xen-run fonts --data "$XEN_DATA" --xen "$XEN_ID" --font github:qtorb/9xadn --font github:qtorb/masover-lab --font github:qtorb/rosmarops
  ```

  Ha de respondre amb dues línies: `fonts abans: github:qtorb/9xadn github:qtorb/rosmarops-web` i `fonts després: github:qtorb/9xadn github:qtorb/masover-lab github:qtorb/rosmarops`. Si la llista ja és la que hi ha, diu «les mateixes; no s'ha escrit res».
- **El servei.** [`deploy/xen-v2.conf`](../../deploy/xen-v2.conf), amb els tres `--permet`. Durant el canvi, el `--permet` nou s'obre abans de l'ordre i el vell es tanca després (passos 5 i 7 del doc 30).
- **Què s'ha de veure després:** `verify` amb codi 0; `identitat --conte` amb la còpia `.9x` d'abans del canvi diu «sí», i la línia `capçalera:` és la mateixa d'abans; `show` porta una línia `#N fonts: …`.
- **El binari vell no serveix després del canvi.** Un `xen-run` d'abans de l'E25 llegeix les fonts de la capçalera, que continuen sent les dues de `crea`. Amb els `--permet` nous acabaria amb `font_no_permesa`, sense fer cap petició. La marxa enrere és una altra ordre `fonts` amb la llista vella, no el binari vell.
- **Quan s'hagi fet,** s'apunta aquí la data, el SHA-256 del binari, el `Seq` de l'esdeveniment i els dos hashos d'`identitat`.

