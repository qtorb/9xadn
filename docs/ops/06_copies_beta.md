# 06 · Còpies i instantànies de la beta: res de més de 30 dies

23/12/2026 · CTO (Claude) · Val des que entra la primera persona fins que s'esborra l'última còpia. Completa el [runbook 05](05_beta.md) (desplegament de la beta).

**Per què:** la [política de la beta](../brand/lliuraments/14_privacitat_beta/politica_beta.md) promet que un esborrat és complet en 30 dies, còpies incloses, i que al final de la beta no queda res després del 30/3/2027. Una sola instantània oblidada ho faria fals.

## 1. Instantànies manuals del VPS

- **Abans de la primera alta** se'n pot fer una i guardar-la: no porta dades de ningú més que Albert. Apunta-la igualment.
- **Després de la primera alta**, només amb un motiu escrit (un canvi arriscat o una bretxa) i **mai més de 30 dies**. L'objectiu són 7.
- **Qui la fa i qui l'esborra:** Albert, al panell d'OVHcloud. Cap script del repositori no en fa.
- **On s'anota:** a la taula del §4, el mateix dia, amb la data d'esborrat ja posada. Qui fa el resum del matí la mira i avisa Albert el dia abans.
- **Restaurar:** mai una de més de 7 dies un cop s'ha completat el primer esborrat. Podria tornar algú sense cap marca. Com es fa, al §5.
- **En una bretxa** (runbook [04](04_bretxes.md)) la instantània serveix de prova. Abans del dia 30, se'n treu només el que calgui per a la investigació i s'esborra la resta. Si no es pot, Albert ho decideix i ho deixa escrit.

## 2. Les còpies que es fan soles

| Còpia | Quant dura | Porta dades de la gent? |
|---|---|---|
| Automàtica d'OVHcloud, de tot el disc | 7 dies, segons la [guia](https://docs.ovhcloud.com/en/guides/bare-metal-cloud/virtual-private-servers/using-automated-backups-on-a-vps). **Per confirmar al panell** quina opció hi ha | Sí, i també les còpies xifrades de sota |
| `/var/lib/xen-beta-copies`, xifrada, al servidor | 10 dies, i fins a un més fins que passa la neteja | Sí |
| La del portàtil d'Albert | 60 dies | No: només el seu compte i el Xen #1 |

**Els terminis se sumen.** La còpia d'OVHcloud guarda també les nostres. En el pitjor cas, un esborrat són 7 dies d'espera, 11 de còpia nostra i 7 d'OVHcloud: **25 dies**.

## 3. Al final de la beta

- **14/3/2027, el mateix dia que s'esborren els organismes i els comptes:** s'esborra també tot `/var/lib/xen-beta-copies`. Si es deixés caducar sola, una còpia d'OVHcloud encara la tindria a l'abril, després del 30/3 promès.
- **22/3/2027:** es comprova al panell que la còpia automàtica és posterior al 14/3 i que no hi ha cap instantània manual anterior.
- **Entrades de seguretat (90 dies i fins a 14 més en còpies):** quan es construeixi l'esborrat, ha de treure-les als 80 dies, perquè amb les dues còpies no passin de 104.

## 4. Instantànies manuals fetes

| Data | Qui | Motiu | S'ha d'esborrar abans del | Esborrada |
|---|---|---|---|---|
| | | | | |

## 5. Restaurar el servidor

La llista de comptes esborrats no surt del servidor. Per això, després de restaurar una còpia, no se sap què va demanar cadascú des d'aquell dia.

1. **Només una còpia de 7 dies o menys.** Apunta de quin dia i de quina hora és.
2. **El primer que es fa quan el servidor respon** (una imatge restaurada arrenca amb tot en marxa): `sudo rm -f /etc/xen-run/altes` i `sudo systemctl stop caddy`.
3. **Els esborrats pendents no s'executen sols.** La tasca que esborra (peça B6) s'atura si la seva última passada és de fa més de 3 hores, i avisa. **No la confirmis després de restaurar:** algú podria haver aturat el seu esborrat després de la còpia. Es tornen a programar al pas 8. Si només s'ha restaurat la base de comptes, la tasca no ho sap: abans de restaurar-la, `sudo systemctl stop xen-beta-esborra.path xen-beta-esborra.timer`, i després `sudo rm -f /var/lib/xen-beta-esborra/passada`.
4. **Tanca totes les sessions** (runbook 04, pas 5). Una còpia fa tornar les contrasenyes i les sessions d'aquell dia, també les robades que algú ja havia canviat. Tornen igualment el token de GitHub i la contrasenya de la bústia: si s'havien canviat des d'aleshores, torna a posar els nous.
5. **Escriu a tots els comptes** abans d'obrir: de quin dia és la còpia, que el que van demanar després s'ha perdut, i que qui hagués demanat esborrar el compte o aturar-ho ho torni a fer. També qui hagués canviat la contrasenya o l'app d'autenticació.
6. **És una bretxa:** s'han perdut dades. Segueix també el [runbook 04](04_bretxes.md).
7. Obre: `sudo systemctl start caddy` i, quan tot estigui comprovat, les altes (runbook 05 §5).
8. **Torna a programar els esborrats pendents,** amb Caddy ja en marxa, perquè l'enllaç del correu funcioni:

   ```
   sudo /usr/local/sbin/xen-beta-esborra reprograma
   ```

   Ha de dir «Esborrats tornats a programar: N.», també si N és 0. Cada persona rep un correu amb un enllaç nou i té, com a mínim, 3 dies des del correu per aturar-ho. Fins que el correu no és a la cua, ningú no tanca aquell compte. Els que a la còpia ja eren tancats continuen: no es podien aturar. Si l'ordre falla, la tasca es queda aturada: repeteix-la. Si havies aturat la tasca al pas 3, engega-la: `sudo systemctl start xen-beta-esborra.path xen-beta-esborra.timer`.

**El termini de 30 dies es pot passar.** En el pitjor cas, un esborrat demanat el dia 0, amb una còpia del dia 7 restaurada el dia 14, s'esborra el dia 17 i l'última còpia caduca el dia 35. L'últim correu a la persona diu la data de veritat. La política promet 30 dies sense cap excepció: si passa, digues-ho al CTO el mateix dia.

Si el servidor ha estat aturat més de 3 hores **sense restaurar res**, la tasca també s'espera. Aleshores sí que es pot confirmar, perquè no s'ha perdut cap petició. Com es fa: [runbook 07](07_esborrats_aturats.md).
