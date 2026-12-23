# 9xADN · Lliurament 15 · Alta i pantalles de la beta

23/12/2026 · Versió 0.1 · Claude (marca, UX i UI), **per al CTO** · Estat: **proposat**, pendent de l'OK de l'Albert

L'Albert (23/12/2026): «beta oberta el Dl 4/1, en lloc del pilot amb provadors. 50 places i només repos públics de GitHub.» I per abans del 28/12: «pantalles i textos de l'alta oberta: avís, correu, contrasenya, TOTP, triar fins a 3 repos públics, i «no queden places». Mòbil primer, el mínim de passos.»

- [Pantalles](pantalles.html), en mòbil: les onze de l'alta i les del compte adaptades a la beta
- [Textos](textos.md) en català, castellà i anglès

Substitueix l'entrada per invitació del [lliurament 13](../13_pantalles_pilot/README.md). L'avís i la política són al lliurament 14, i la portada al 16.

## 1. L'alta, en quatre passos

| Pas | Pantalla | Què demana |
|---|---|---|
| Abans | B1 | Llegir l'avís. Si no queden places, surt B10 i no es demana res |
| 1 | B2 | Correu, contrasenya i 18 anys |
| 2 | B3 | El codi de 6 xifres que arriba al correu |
| 3 | B4 o B5, i B6 | App d'autenticació i desar els 10 codis |
| 4 | B7 | D'1 a 3 repositoris públics |
| Fet | B9 | Res |

**El que he tret per fer-la curta:** la pantalla d'«Ara no», la casella «Els he desat», la pregunta de les xifres d'ús i entrar amb GitHub.

**El que no es pot treure:** confirmar el correu. L'alta és oberta, i sense això qualsevol podria crear un compte amb l'adreça d'un altre i ocupar les 50 places.

## 2. Què hi ha d'haver el dia 4

Les dates són les del [doc 31](../../../tech/31_encarrec_pilot.md), escrit abans del canvi a beta. Cap d'aquestes peces era a `main` quan ho he mirat (e267efc).

| Peça | Data al doc 31 | Si no hi és el dia 4 |
|---|---|---|
| Alta oberta, confirmar el correu i comptar places | Sense encàrrec | **No es pot obrir** |
| Enviar correus de debò | Per provar | **No es pot obrir** |
| Un motor per organisme (P1) | 29/12 | **No es pot obrir** |
| Enllaços dels correus, R1–R5 (P3.8) | 3/1 | **Recomano no obrir:** qui perdi la contrasenya no podria tornar a entrar |
| Baixar (P2) | 31/12 | La fila no surt. Es demana per correu (C2) |
| Esborrar (P3) | 3/1 | La fila no surt. Es demana per correu (C2) |
| Obertures (P4) | **5/1** | La fila no surt. Cada obertura s'apunta i s'avisa per correu, a mà |
| Canviar de repositoris | Sense encàrrec | Es demana per correu (C2) |
| Obrir el fitxer (MARCA44) | Després d'obrir | E1 i E2 ho diuen |
| Xifres d'ús (T1, T2) | 10/1 | No surten enlloc i no es compta res |

Tampoc no surten les pantalles de final del pilot (X1, X2): la beta encara no té data de fi.

## 3. Tres coses que cal resoldre abans d'obrir

**Les lectures no caben sense un token de GitHub.** Sense token, GitHub dona [60 peticions per hora i IP](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api). Amb tres repositoris, una lectura en gasta fins a 33 ([doc 30](../../../tech/30_encarrec_fonts.md)). Només n'hi cap una per hora, 24 al dia, i són 50 organismes. **Recomano un token propi del servidor que només pugui llegir repositoris públics.** Comprovar un repositori a B7 gasta del mateix límit.

**La regla de no tocar el VPS arriba fins al 12/1.** El doc 31 (§1) no hi deixa desplegar res durant la validació, i la beta obre el dia 4. El CTO ha de dir com conviuen, o on viu la beta.

**La llista d'espera ha de continuar oberta.** B10 hi envia qui es queda sense plaça i promet: «t'escriurem si n'obrim més». La llista es va fer per avisar del llançament. Cal comprovar que el seu text de privacitat també cobreix aquest avís. B10 porta a `9xadn.com/ca/estat/#llista`, `/es/estado/#llista` o `/en/status/#llista`. El text d'aquestes pàgines encara diu «Xen» i parla de 10 persones: s'ha de canviar abans d'obrir (GTM).

## 4. Què demano al CTO

| Pregunta | Què recomana Marca |
|---|---|
| Quan s'ocupa una plaça? | En confirmar el correu. Si l'alta no s'acaba en 24 hores, s'allibera i s'esborra tot. En esborrar un compte, també queda lliure |
| Codi o enllaç per confirmar el correu? | Codi de 6 xifres, 15 minuts i 5 intents. Al mòbil, un enllaç obre sovint un altre navegador i la persona perd el que havia fet |
| Què veu qui ja té compte? | El mateix que tothom (B3). El correu que rep li diu que ja en té |
| Com es comprova un repositori? | Una lectura a `/repos/{o}/{r}`, que el client ja permet. Privat i inexistent surten igual, i B8 ho diu així. Si la resposta diu que és privat, no s'afegeix, encara que el token el pugui llegir |
| Es pot començar amb zero repositoris? | Sí, amb «Ho faré després». L'app ensenya B7 cada cop que entra, fins que n'hi ha un |
| Quan és la primera lectura? | L'endemà. B9 ho diu amb traç discontinu fins que es confirmi |
| Cal un captcha? | No d'entrada: seria un tercer que veu la IP. Límit per IP i per adreça, i les places només s'ocupen amb el correu confirmat |
| On viu l'alta? | `app.9xadn.com/beta`. El botó de la portada (PR 166) hi va directe, amb l'idioma: `?l=ca`, `es` o `en`. La portada és estàtica i no sap quantes places queden: ho diu l'app |

Les respostes del lliurament 13 (§4) sobre baixar, esborrar i obertures continuen valent.

## 5. Criteris d'acceptació

- Sense places, «Prova la beta» porta a B10 i no es demana ni es desa res.
- Amb una sola plaça i dues persones que confirmen alhora, n'entra una i l'altra veu B10.
- Cap resposta, ni cap temps de resposta, diu si una adreça ja té compte.
- El mòbil veu B4 i l'ordinador B5. «Afegeix 9xADN a l'app» obre l'enllaç `otpauth://`. Si no passa res, «Copia la clau» sempre funciona.
- Els camps de codi accepten enganxar les 6 xifres i porten `autocomplete="one-time-code"`. El de contrasenya, `new-password`.
- B7 accepta `propietari/nom` i l'enllaç sencer de GitHub. No en deixa afegir un quart.
- Si es tanca la pantalla després del pas 2, en entrar es continua on s'era.
- Compte només ensenya files que funcionen. Cap text no diu «Xen» ni «pilot».
- Accessibilitat: la del lliurament 13 (§5).

## Tancament

- **Recomanació (MARCA49):** alta en quatre passos, amb el correu confirmat per codi i els repositoris escrits a mà, sense entrar a GitHub. Continua pendent la MARCA43, la pantalla «Compte»: aquí es dona per bona.
- **Risc principal:** obrir el dia 4 amb persones que no poden recuperar el compte, o amb lectures que s'aturen pel límit de GitHub.
- **Evidència que falta:** ningú no ha fet aquesta alta. El pas del segon codi és on espero més abandonaments. Recomano que dues persones que no coneguin el projecte la facin al mòbil abans del 4/1.
- **Decisió concreta:** MARCA49 i MARCA43, per a l'Albert.
