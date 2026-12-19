# 14 · El Xen en un VPS: especificació i pla de desplegament

19/12/2026 · CTO (Claude) · Estat: **proposta per executar**, derivada de la [CTO3](03_decisions_proposades.md#cto3) en la versió que Albert va decidir el 19/12/2026 («el Xen correrà en un VPS, no al meu portàtil […] Ha d'estar llest abans del primer dia real (dia 5)»). Albert contracta el VPS.

## 1. Què ha de fer el VPS (i què no)

- Executar **un cicle al dia** de `xen-run` a una hora fixa, sol, amb el rellotge real.
- Guardar el diari i les observacions al seu disc (vegeu la CTO4, secció 5).
- Fer peticions de **sortida** només a `www.wikidata.org` i `*.wikipedia.org`, quan B4 estigui fusionada i la CTO2 aprovada.
- **No serveix res a internet.** No hi ha web, ni API, ni base de dades. L'única porta oberta és SSH, i només per a Albert.

Per això n'hi ha prou amb el VPS més petit, sense domini.

## 2. Especificació mínima

| Element | Mínim | Comentari |
|---|---|---|
| CPU | 1 vCPU x86_64 (amd64) | Un cicle dura segons. amd64 perquè el binari es compila igual que al CI |
| RAM | 1 GB (2 GB si costa el mateix) | El procés fa servir desenes de MB |
| Disc | 20 GB SSD | Un any de diari són ~10–25 MB. La resta és el sistema i els registres |
| Sistema | **Ubuntu Server 26.04 LTS** (o 24.04 LTS si el proveïdor encara no l'ofereix) | Suport llarg i actualitzacions de seguretat automàtiques |
| Xarxa | IPv4 pública (IPv6 opcional) | Sense domini: s'hi accedeix per IP. No cal cap certificat |
| Ubicació | Unió Europea | Les dades (l'àncora i el diari) són d'Albert. Millor dins de la UE |
| Extres | Còpies (*snapshots*) del proveïdor, si en té | Segona còpia a més de la còpia diària a l'ordinador d'Albert |
| Accés | Clau SSH, sense contrasenya | Albert puja la seva clau pública en crear-lo |

Qualsevol proveïdor europeu amb aquest perfil serveix. No cal un pla gestionat ni cap servei addicional.

## 3. Pla de desplegament

### Abans del dia 5: ho fa Albert (unes 1–2 hores)

1. **Contractar el VPS** amb les característiques de la secció 2. En crear-lo, afegir-hi la clau SSH pública. Apuntar-se la IP.
2. **Primera entrada i usuari propi.** Entrar com a `root`, crear un usuari d'administració amb `sudo` i la mateixa clau, i comprovar que s'hi pot entrar abans de continuar.
3. **Tancar l'SSH:** sense contrasenyes (`PasswordAuthentication no`) i sense `root` (`PermitRootLogin no`).
4. **Tallafoc:** `ufw default deny incoming`, `ufw allow OpenSSH` i `ufw enable`. Opcionalment, limitar l'SSH a la IP de casa.
5. **Actualitzacions automàtiques de seguretat** (`unattended-upgrades`) i hora sincronitzada (`timedatectl`: zona UTC i NTP actiu).
6. **Usuari del servei** `xen`, sense intèrpret d'ordres ni contrasenya, i la carpeta de dades `/var/lib/xen` (propietari `xen`, permisos 0700).

Els passos 2–6 estan escrits en dos guions que el CTO ha lliurat a Albert fora del repositori: `1-preparar.sh` (usuari, tallafoc, fail2ban, actualitzacions, hora i usuari `xen`) i `2-tancar-ssh.sh` (SSH només amb clau i sense `root`, que només s'executa després d'haver comprovat que es pot entrar amb l'usuari nou). A B5, el Builder els copia a `deploy/` sense cap IP ni nom d'usuari, i els manté.

### El dia 5: quan B5 estigui fusionada

7. **Compilar** `xen-run` per a Linux amd64 a partir de l'etiqueta de `main` que s'hagi revisat, i apuntar-se'n el SHA-256.
8. **Copiar-lo** al VPS (`scp`) a `/usr/local/bin/xen-run`, i comprovar-hi el SHA-256.
9. **Instal·lar el servei i el temporitzador** de `deploy/`: el `systemd` executa `xen-run cycle` cada dia a la mateixa hora UTC, amb `Persistent=true` (si el VPS estava apagat, el cicle s'executa en tornar i queda marcat com a **recuperat**).
10. **Crear el Xen i l'àncora** (`xen-run new`, `xen-run anchor`) per SSH, amb l'ADN de naixement (CTO12/BUILDER26).
11. **Primer cicle a mà**, mirant-ne el resultat (`xen-run show`), i després `xen-run verify`. Si tot és correcte, s'activa el temporitzador. **Aquí comença el dia 1 dels 7.**
12. **Còpia diària a l'ordinador d'Albert:** una ordre (o una tasca programada) que porta la carpeta del Xen del VPS a l'ordinador d'Albert amb `rsync` per SSH. A B6 passarà a ser la còpia `.9x` xifrada.

### Cada dia, durant els 7 dies

- Albert entra per SSH i fa `xen-run show` o llegeix l'informe diari, i hi dona el feedback per CLI (B5).
- Si el cicle no s'ha executat, `systemctl status` i l'informe diuen per què.

## 4. Què ha d'afegir B5 (encàrrec del runner)

Són requisits nous perquè el Xen corre sol en una màquina remota:

1. **Detecció automàtica de bloquejos orfes (BUILDER30), obligatòria.** El `lock` desa el PID, el nom de la màquina i l'hora d'inici del procés (a Linux, `/proc/<pid>/stat`). Un bloqueig es trenca només si és d'aquesta màquina i el procés ja no existeix, o si el PID s'ha reutilitzat (l'hora d'inici no coincideix). **Mai** es trenca només perquè és antic. Quan es trenca, l'informe diari ho diu. Proves: un procés que mor amb el bloqueig (el cicle de l'endemà funciona), el bloqueig d'un procés viu (`busy`) i el d'una altra màquina (no es toca).
2. **Cicle recuperat** (BUILDER24): marcat al diari, i no compta com a dia transcorregut.
3. **`deploy/`**: unitats `systemd` (servei i temporitzador) amb aïllament (`User=xen`, `NoNewPrivileges`, `ProtectSystem=strict`, `ReadWritePaths=/var/lib/xen`, `PrivateTmp`, `ProtectHome`) i el guió dels passos 2–6, que es pugui tornar a executar sense efectes duplicats.
4. **Informe diari** a `/var/lib/xen/<XenID>/reports/` i a la sortida del `systemd`, amb només QID, codis i xifres. Mai el text de l'àncora.
5. **Llista blanca de hosts dins el programa:** l'adaptador HTTP de B4 es nega a connectar a cap host que no sigui `www.wikidata.org` o `*.wikipedia.org`, i hi ha una prova que ho comprova.

## 5. Què canvia en altres decisions

- **CTO4 (emmagatzematge).** **Resolt:** CTO4 v2, aprovada el 19/12/2026. El diari viu al VPS, i l'ordinador d'Albert en rep una còpia diària.
- **Principi «memòria local i portable»** (02 §1 i §6: «Cap servidor de 9xADN guarda res»). El VPS és d'Albert i guarda el seu propi Xen per a la prova, no és cap servei per a altres persones. **Resolt:** Albert hi va donar l'acord el 19/12/2026 i queda registrat com a excepció només per a aquesta prova.
- **CTO2 (xarxa).** Continua **sense aprovar**, i B4 la necessita el dia 3. Amb el VPS, les peticions surten d'una IP de centre de dades. Per això el `User-Agent` ha de portar un contacte del projecte (una adreça o URL), tal com demana la política d'ús de Wikimedia. **Resolt:** CTO2 aprovada el 19/12/2026, amb el contacte https://qtorb.com (cap correu personal). La política vigent s'ha de revisar abans de B4: des d'aquest entorn no hi tinc accés.
- **CTO9 (pressupost).** **Resolt:** aprovada el 19/12/2026 (un cicle al dia, 60 peticions per cicle).
- **AGENTS.md** («evitar infraestructura prematura») i l'Advisor («començar sense VPS»): ara hi ha una decisió explícita d'Albert que hi va en contra, i el registre ho ha de dir.
