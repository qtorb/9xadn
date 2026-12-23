# 02 · Estat

**Foto del 23/12/2026, 17:40 (Madrid). Comprova-ho abans de fer-ho servir.** ✔ vist per mi · ↪ ho diu un altre fil o document · ≈ estimació.

## Què hi ha en marxa

| Peça | Estat | |
|---|---|---|
| [9xadn.com](https://9xadn.com/ca/), en tres llengües | Respon | ✔ |
| [Beta al navegador](https://9xadn.com/beta/), sense compte | Respon. No s'ha provat en un mòbil real | ✔ ↪ |
| [Política de la beta amb compte](https://9xadn.com/ca/privacitat/beta/) | Publicada, amb el codi per correu | ✔ |
| [app.9xadn.com](https://app.9xadn.com/) | Respon. Hi ha instal·lada la rc1 (`bf5b780`) | ✔ ↪ |
| Altes amb compte | **Tancades** | ↪ |
| Xen #1, l'organisme de l'Albert | En marxa al servidor, a les 04:00 UTC | ↪ |

«Respon» vol dir que la pàgina carrega. No he provat cap alta ni cap entrada.

## Obrir la beta: rc2

rc2 = `main` a `dca8fe8` (alta curta i disseny d'Avui, [PR 240](https://github.com/qtorb/9xadn/pull/240)) + un arranjament petit perquè Caddy es torni a engegar sol, en una PR pròpia ↪.

| Pas | Estat a les 17:40 |
|---|---|
| Codi de l'alta curta revisat | Fet, sense cap troballa alta ni mitjana ([issue 167](https://github.com/qtorb/9xadn/issues/167#issuecomment-7999132534)) ✔ |
| Codi de la PR 240 revisat | Fet, sense cap troballa ([comentari](https://github.com/qtorb/9xadn/issues/167#issuecomment-8000279956)) ✔ |
| Assaig llarg a la màquina virtual | Passat amb `e031e9b`. Fins a `cf05cdb` només canvia una prova ↪ |
| PR 240 fusionada | Fet ✔ |
| Arranjament de Caddy, revisat i fusionat | Pendent |
| Paquet i empremtes nous | Pendent: les de `cf05cdb` ja no valen |
| Passada curta amb el paquet definitiu | Pendent. Ha d'incloure tornar a obrir després d'una bretxa |
| Signatura del revisor a l'issue 167 | Pendent |
| El CTO avisa l'Albert | Pendent |
| L'Albert: doble clic, prova al mòbil, sí per escrit i doble clic per obrir | Pendent |

El CTO calculava obrir cap a les 19:30 ≈.

El sí de l'Albert ha de dir: «Sí, es pot obrir. Accepto els riscos R1, R2, R3, R9, R10 i R11.» Els riscos són al [document 35, v0.4](https://github.com/qtorb/9xadn/blob/claude/doc35-signatura/docs/tech/35_avaluacio_impacte_beta.md), que només és en aquella branca.

**No s'ha provat:** mòbil real, Safari, persones, Excel, impressora, ni GitHub i correu reals dins de la màquina virtual.

## Quan sigui oberta, per ordre

1. **Mirar el primer dia:** altes, organismes nascuts, correus que no surten, serveis fallats. Sense obrir cap registre.
2. **[PR 241](https://github.com/qtorb/9xadn/pull/241):** un compte no pot gastar més de 10 dels 60 codis de cada hora (S35). Avui, tres comptes els poden gastar tots.
3. **Tornar a programar els esborrats després de restaurar** i la **B8** (anotar i avisar cada obertura d'un registre). Tenen data i encara cap PR. La primera la fa el fil «Esborrar el compte de la beta»; la B8, «Simplificar el alta con cuenta» ↪. **Fins que la primera hi sigui, ningú no confirma esborrats pendents després de restaurar.**
4. **Còpia xifrada fora del servidor** amb la clau de `xen-id` i els comptes. Avui no n'hi ha cap ([05](05_configuracio_i_servidor.md#còpies)).
5. **Segona part de la S34**, el rastre dels comptes esborrats al disc: [pegat](fora/s34-part2-comptes.patch) i [disseny](fora/proposta-s34-part2.md).
6. **Retocs d'Avui:** [PR 244](https://github.com/qtorb/9xadn/pull/244).
7. **«Com va»:** dades a la [PR 242](https://github.com/qtorb/9xadn/pull/242), esbossos a la PR 244 ([dades reals](fora/avui-real/com-va-dades.md)).
8. **Objectiu per projecte i lectura diària de tots.** Proposta a la PR 242, `docs/builder/57`.
9. **Proves que deixen de sortir a la llista de GitHub:** [pegat](fora/0001-ci-amagat.patch). Compte amb el límit: el pitjor cas són 4.300 de les 5.000 peticions per hora ↪.
10. **Pausar i canviar de projectes** des de Compte, i activar-hi l'app de codis.
11. **Organisme a casa** ([PR 211](https://github.com/qtorb/9xadn/pull/211)), quan l'hagi revisat el CTO.
12. **Documents de marca:** PR 206, 221 i 238.

Si jo dirigís, després dels punts amb data posaria **7 i 8 davant de tot**: són la resposta al que l'Albert va preguntar.

## Dates que no es poden passar

| Data | Què | Per què |
|---|---|---|
| 24–27/12 | No comptis amb cap acció de l'Albert ↪ | Res que demani el seu doble clic |
| **29/12** | Ordre que reprograma els esborrats després de restaurar, a `main`. Primera part de la S34, instal·lada (és dins de rc2 ↪) | [ops/06 §5](../ops/06_copies_beta.md) |
| **30/12** | B8 a `main` | Pot vèncer el primer esborrat ([ops/05 §9](../ops/05_beta.md)) |
| 15/1/2027 | Segona part de la S34, instal·lada | Ho va fixar el CTO |
| 22/1 | 30 dies dels esborrats que es demanin avui | La política ho promet |
| 14/2 | Avís del final de la beta | MARCA47 |
| 28/2 | Final de la beta | MARCA47 |
| **14/3** | S'esborra tot, i les còpies a mà | [ops/06 §3](../ops/06_copies_beta.md) |
| 22/3 | Comprovar la còpia d'OVHcloud | Igual |
| 30/3 | No pot quedar cap còpia | La política ho promet |
| 4/4 | Les primeres entrades de seguretat fan 90 dies: han de sortir als 80 | ops/06 §3 |

També caduquen els dos tokens de GitHub. El del Xen #1 dura 90 dies (CTO51). **Pendent del CTO:** les dates exactes.

## Pendent que contesti el CTO

1. Què hi ha a la carpeta del seu projecte que no sigui al repositori (paquets, `2-CORREU`, scripts).
2. Els valors no secrets de `/etc/xen-run/e21.env`: si n'hi ha còpia i on.
3. Quan caduquen els dos tokens.
4. Si s'ha provat de restaurar una còpia, i quan.
5. Si el servidor té swap, si el disc accepta `fstrim` i quant espai lliure hi queda.
6. On són les etiquetes `beta-rc1` i `beta-rc2`: a GitHub no n'hi ha cap ✔.
7. Quin dia surt la pròxima imatge d'OVHcloud.
8. Una llista dels registres DNS, de fora del proveïdor.
