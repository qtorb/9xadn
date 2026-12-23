# 32 · P1 (segona part) · Més d'un compte a `xen-id`

23/12/2026 · Builder (Claude). Encàrrec P1 del [doc 31 del CTO](../tech/31_encarrec_pilot.md), punt 8. Segona de tres PR de la P1; la primera és la PR 156 (llista de `xen-api` i client de `xen-motor`).

Albert va canviar el rumb el 23/12 (beta oberta el 4/1). La P1 no canvia. L'alta pública amb correu verificat és un encàrrec nou del CTO i **no és en aquesta PR**: l'alta continua sent només l'ordre `xen-id alta`, al servidor.

## 1. Què canvia

- **`xen-id` ja no es limita a un compte.** `serveix` i `alta` deixen de posar `UnSolCompte`. Cada adreça té un compte, i la mateixa adreça (amb majúscules o sense) no en pot tenir dos.
- **`xen-id alta`** ensenya la referència del compte que acaba de crear, no «l'única que hi ha».
- **`xen-id compte --correu A`** escriu la referència d'aquell compte i res més. Sense `--correu`, continua escrivint-les totes, una per línia, i mai una adreça. És el que farà servir l'ordre d'afegir un Xen per omplir la llista de `xen-api` (tercera PR).
- **El domini `identitat/` no canvia**, tret d'un comentari: ja estava escrit per a més d'un compte, i l'opció `UnSolCompte` es queda per a qui la vulgui.

## 2. Què s'ha comprovat amb dos comptes sintètics

- La contrasenya i el segon factor d'un compte no n'obren un altre.
- Cada sessió veu el seu compte i la seva referència.
- El registre de seguretat de cada compte només ensenya les seves entrades.
- Un canvi de contrasenya o un restabliment amb el segon factor de l'altre compte es refusa.
- Sortir d'un compte o restablir-lo no tanca la sessió de l'altre.

## 3. Per decidir amb el CTO

- **El fre de les recuperacions és de tot el servidor.** `--fre 3` compta les peticions de recuperació de tots els comptes junts en 24 hores. Amb un sol compte era el mateix que per compte; amb una alta pública, tres persones que demanin recuperació el mateix dia activen el fre per a tothom. No l'he tocat: és una decisió de seguretat (CTO54) i afecta l'encàrrec de l'alta pública.
- **Tot `xen-id` passa per un sol pany**, i l'Argon2id es calcula amb el pany agafat (el doc 31 ja ho avisa). Amb més comptes, una entrada fa esperar les altres. No s'ha mesurat en aquesta PR.

## 4. Decisions del Builder (les aprova Albert)

| # | Decisió | Per què |
|---|---|---|
| BUILDER296 | `UnSolCompte` es queda al domini, sense que `xen-id` la posi | Treure-la tocaria `identitat/` i les seves proves sense cap guany |
| BUILDER297 | `compte --correu` respon «no hi ha cap compte amb aquesta adreça» sense repetir l'adreça | L'adreça no ha d'anar als logs de qui crida l'ordre |
| BUILDER298 | El missatge de `ja_hi_ha` passa a ser «aquesta adreça ja té compte» | És una ordre de `root` al servidor; no revela res a ningú de fora |

Verificació: [`docs/verificacio/2026-12-23_p1-mes-d-un-compte.md`](../verificacio/2026-12-23_p1-mes-d-un-compte.md).
