# 05 · Configuració i servidor

23/12/2026. Resum per orientar-se. **Les ordres bones són als [runbooks](../ops/README.md)**; aquí només hi ha les que cal saber trobar de pressa. No he entrat al servidor: tot surt dels documents i de `deploy/`.

L'adreça i l'usuari del servidor no són aquí a posta. Són al panell d'OVHcloud i a la configuració SSH de l'ordinador de l'Albert.

## La màquina

VPS d'OVHcloud, Ubuntu, 4 nuclis, 8 GB de memòria i 75 GB de disc ([ops/01](../ops/01_vps_dia0.md)). Hi ha una sola màquina: no n'hi ha cap de proves. Els assajos es fan en màquines virtuals amb `deploy/assaig`.

| Capa | Què posa | Runbook |
|---|---|---|
| Base | Usuari propi, SSH només amb clau, tallafoc, fail2ban, actualitzacions, Xen #1 | [01](../ops/01_vps_dia0.md) |
| E21 | Comptes, API, correu, Caddy al 443 | [02](../ops/02_e21.md) |
| Beta | 50 places, l'interruptor de les altes, esborrats | [05](../ops/05_beta.md) |

## Serveis

| Servei | Fa |
|---|---|
| `caddy` | HTTPS i l'app. Té l'administració apagada: un canvi demana reiniciar-lo |
| `xen-id` | Comptes, sessions i codis. Sense cap sortida a internet |
| `xen-api` | El que demana l'app |
| `xen-correu` | Envia els correus de la cua. L'únic que té la contrasenya de la bústia |
| `xen-motor`, `xen.timer` | Xen #1. Cicle a les 04:00 UTC |
| `xen-motor@bNN`, `xen@bNN.timer` | Cada plaça, `b01`–`b50`. Cicles de 05:00 a 06:58 UTC |
| `xen-neix@bNN.path` | Fa néixer l'organisme quan algú tria projectes |
| `xen-beta-esborra` | Executa els esborrats demanats |
| `xen-id-copia`, `xen-beta-copia` | Còpies xifrades |
| `xen-avis@`, `xen-certificat`, `xen-sortida` | Avisos per correu, caducitat del certificat i tallafoc de sortida |

## Carpetes

| Camí | Què hi ha |
|---|---|
| `/var/lib/xen` | Xen #1 |
| `/var/lib/xens` | Les places, en un volum de 6 GiB (`/var/lib/xens.img`). **No obrir** |
| `/var/lib/xen-id/comptes.db` | La base de comptes |
| `/var/lib/xen-cua` | Correus per enviar |
| `/var/lib/xen-beta-copies` | Còpies xifrades, 10 dies |
| `/etc/xen-run/e21.env` | Configuració, sense secrets ([taula](../ops/02_e21.md)) |
| `/etc/xen-run/altes` | L'interruptor: si hi és, les altes són obertes |
| `/etc/xen-run/beta-privats` | Repositoris privats que el token de la beta **no** ha de poder veure |
| `/etc/credstore.encrypted` | Secrets xifrats |

## Fer-ho de pressa

| Vull | Com |
|---|---|
| **Tancar les altes** | Doble clic a `TANCA-ALTES`, o `sudo xen-id altes tanca --fitxer /etc/xen-run/altes` |
| Saber si són obertes | `sudo xen-id altes estat --fitxer /etc/xen-run/altes` |
| Obrir-les | Doble clic a `2-OBRE`, o `sudo /usr/local/sbin/xen-beta-obre`. Mai amb `xen-id altes obre` directament |
| Veure si falla res | `systemctl --failed` |
| Instal·lar o actualitzar | Doble clic a `1-ACTUALITZA-I-PROVA`, o [ops/05 §2 i §3](../ops/05_beta.md). Si falla, torna sol a l'anterior |
| Desfer la beta | Doble clic a `DESFES`, o [ops/05 §6](../ops/05_beta.md) |
| Places i esborrats pendents | `xen-id places` i `xen-id feines`, [ops/05 §6](../ops/05_beta.md) |
| Una bretxa | [ops/04](../ops/04_bretxes.md): primera hora, primer dia, 72 hores |
| Esborrats aturats | [ops/07](../ops/07_esborrats_aturats.md) |

Els fitxers de doble clic són a la branca `claude/paquet-beta-obre`, carpeta `deploy/beta-obre`.

## Si ja hi ha gent dins

- **No es torna mai a rc1.** Els comptes nous hi quedarien tancats. S'arregla cap endavant, amb les altes tancades.
- **Ningú no obre el registre de cap plaça** fins que hi hagi la B8 ([ops/05 §9](../ops/05_beta.md)).
- **La tasca d'esborrar no pot estar aturada més de 4 dies.**
- **Restaurar una còpia del servidor és una bretxa**, i té el seu ordre: [ops/06 §5](../ops/06_copies_beta.md).

## Secrets que hi ha

Cap valor, només quins són. «Pendent» vol dir que no està escrit enlloc que jo hagi trobat.

| Secret | Per a què | On viu | Com es renova |
|---|---|---|---|
| Clau SSH d'administració, amb frase | Entrar al servidor | Ordinador de l'Albert | [ops/01 §0.1](../ops/01_vps_dia0.md) |
| Clau SSH de la còpia | Només baixar còpies | Ordinador de l'Albert | ops/01 §0.2 |
| Clau SSH de l'app local | Només quatre ordres | Ordinador de l'Albert | [ops/03](../ops/03_app_al_portatil.md) |
| Contrasenya de `sudo` | Administrar | ops/01 §13 deia que no es coneixia. **Pendent:** com va quedar | Consola d'OVHcloud |
| Token de GitHub del Xen #1 | Llegir els repositoris que l'Albert va triar | Servidor, xifrat | Nou, de només lectura, 90 dies. ops/01 §10 |
| Token de GitHub de la beta | Llegir repositoris públics | Servidor, xifrat, i gestor de contrasenyes de l'Albert | `deploy/beta/token-beta.ps1` |
| Contrasenya de la bústia | Enviar correus | Servidor, xifrada | [ops/02 §3](../ops/02_e21.md) |
| Clau de `xen-id` | Xifrar el secret de les apps de codis | **Només al servidor**, xifrada | [ops/02 §4](../ops/02_e21.md). Amb una clau nova, qui entra amb app de codis no hi pot entrar; l'Albert n'és un (llegit al codi, no provat) |
| Clau de la cua | Segellar els correus | Servidor, xifrada | La crea l'instal·lador si no hi és |
| Clau privada `age` | **Obrir les còpies. Si es perd, no serveix cap còpia** | Fora de línia, l'Albert. **Pendent:** on exactament | Clau nova: les còpies velles demanen la vella |
| Frase de la còpia del Xen #1 | Obrir la `.9x` | Servidor i l'Albert | [ops/01 §12.3](../ops/01_vps_dia0.md) |
| App de codis i codis de recuperació de l'Albert | El seu compte | L'Albert | A l'app |
| Comptes: OVHcloud, GitHub, MailerLite | Màquina, domini i correu; codi i web; llista d'espera | L'Albert | A cada servei |

Els xifrats ho estan amb la clau de la màquina: **en un servidor nou no s'obren** i s'han de tornar a posar.

## Dominis i correu

Comprovat amb DNS públic el 23/12 a les 17:27.

| Què | On va |
|---|---|
| `9xadn.com` | GitHub Pages, repositori `9xadn-web` |
| `app.9xadn.com` | El servidor (registre A, sense AAAA) |
| Correu | OVHcloud (`mx0`–`mx3.mail.ovh.net`) |
| SPF | Autoritza OVHcloud i MailerLite, i ningú més |
| DMARC | `p=none`: només informa |

- Els avisos surten de `notify@9xadn.com`, un àlies de la bústia de l'Albert. Decisió seva, tancada.
- La llista d'espera és a MailerLite. Els formularis surten de `ML_ACTION_*` en generar la web.
- Mira d'on ve el DKIM abans de canviar de proveïdor: no l'he comprovat.

## Còpies

| Què | On | Quant dura |
|---|---|---|
| Xen #1 | Ordinador de l'Albert, cada dia | 60 dies |
| El compte de l'Albert | Ordinador de l'Albert, xifrat | 30 dies segons ops/02, 60 segons ops/06. **Pendent** |
| Tots els comptes i totes les places | **Només al mateix servidor**, xifrat | 10 dies |
| El disc sencer | OVHcloud, automàtica, una de sola | Setmanal. Vista al panell el 23/12: la del 21/12 ↪ |

⚠️ **Si el servidor es perd, dels comptes i organismes de la gent només queda la còpia d'OVHcloud,** de fins a 7 dies enrere. I si es perd també el compte d'OVHcloud, res. Portar una còpia xifrada a un altre lloc ho arreglaria, però xoca amb una decisió de privacitat (al portàtil, només el compte de l'Albert): l'ha de plantejar el CTO. El risc consta al document 35.

⚠️ **Risc obert, acceptat pel CTO per obrir ↪:** la clau de `xen-id` és del 22/12 i l'única imatge d'OVHcloud és del 21/12. Fins a la imatge setmanal següent, **cap còpia de fora del servidor no té ni la clau ni cap compte de la beta.**

- Si es perdés el disc aquests dies, la gent s'hauria de tornar a apuntar, i l'entrada de l'Albert es refaria des del servidor.
- El Xen #1 no hi perd res: la seva còpia xifrada surt cada dia.
- **Arranjament, després d'obrir:** la clau i els comptes en una còpia xifrada fora del servidor, dissenyada amb el revisor independent i sense que cap dada de la gent arribi a l'ordinador de l'Albert.
- Mentrestant, mira al panell quan surt la imatge nova i apunta-ho aquí.

No he trobat cap registre d'una restauració sencera provada. **Pendent del CTO.**
