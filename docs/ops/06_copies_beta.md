# 06 · Còpies i instantànies de la beta: res de més de 30 dies

23/12/2026 · CTO (Claude) · Val des que entra la primera persona fins que s'esborra l'última còpia. Completa el [runbook 05](05_beta.md) (desplegament de la beta).

**Per què:** la [política de la beta](../brand/lliuraments/14_privacitat_beta/politica_beta.md) promet que un esborrat és complet en 30 dies, còpies incloses, i que al final de la beta no queda res després del 30/3/2027. Una sola instantània oblidada ho faria fals.

## 1. Instantànies manuals del VPS

- **Abans de la primera alta** se'n pot fer una i guardar-la: no porta dades de ningú més que Albert. Apunta-la igualment.
- **Després de la primera alta**, només amb un motiu escrit (un canvi arriscat o una bretxa) i **mai més de 30 dies**. L'objectiu són 7.
- **Qui la fa i qui l'esborra:** Albert, al panell d'OVHcloud. Cap script del repositori no en fa.
- **On s'anota:** a la taula del §4, el mateix dia, amb la data d'esborrat ja posada. Qui fa el resum del matí la mira i avisa Albert el dia abans.
- **Si es restaura una còpia,** abans d'obrir el servei s'hi tornen a aplicar els esborrats dels últims 30 dies (peça B6).
- **En una bretxa** (runbook [04](04_bretxes.md)) la instantània serveix de prova. Abans del dia 30, se'n treu només el que calgui per a la investigació i s'esborra la resta. Si no es pot, Albert ho decideix i ho deixa escrit.

## 2. Les còpies que es fan soles

| Còpia | Quant dura | Porta dades de la gent? |
|---|---|---|
| Automàtica d'OVHcloud, de tot el disc | 7 dies, segons la [guia](https://docs.ovhcloud.com/en/guides/bare-metal-cloud/virtual-private-servers/using-automated-backups-on-a-vps). **Per confirmar al panell** quina opció hi ha | Sí, i també les còpies xifrades de sota |
| `/var/lib/xen-beta-copies`, xifrada, al servidor | 14 dies, i fins a un més fins que passa la neteja | Sí |
| La del portàtil d'Albert | 60 dies | No: només el seu compte i el Xen #1 |

**Els terminis se sumen.** La còpia d'OVHcloud guarda també les nostres. En el pitjor cas, un esborrat són 7 dies d'espera, 15 de còpia nostra i 7 d'OVHcloud: **29 dies**. Compleix, però amb un sol dia de marge. Per això les nostres han de passar a **10 dies** (25 en total) a la pròxima PR del desplegament.

## 3. Al final de la beta

- **14/3/2027, el mateix dia que s'esborren els organismes i els comptes:** s'esborra també tot `/var/lib/xen-beta-copies`. Si es deixés caducar sola, una còpia d'OVHcloud encara la tindria a l'abril, després del 30/3 promès.
- **22/3/2027:** es comprova al panell que la còpia automàtica és posterior al 14/3 i que no hi ha cap instantània manual anterior.
- **Entrades de seguretat (90 dies i fins a 14 més en còpies):** quan es construeixi l'esborrat, ha de treure-les als 80 dies, perquè amb les dues còpies no passin de 104.

## 4. Instantànies manuals fetes

| Data | Qui | Motiu | S'ha d'esborrar abans del | Esborrada |
|---|---|---|---|---|
| | | | | |
