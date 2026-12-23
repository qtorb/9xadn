# 9xADN · Lliurament 15 · Alta i pantalles de la beta

23/12/2026 · Versió 0.4 (encaixada amb el doc 33 i amb la PR 194) · Claude (marca, UX i UI), **per al CTO** · Estat: **proposat**, pendent de l'OK de l'Albert

L'Albert (23/12/2026): «beta oberta el Dl 4/1, en lloc del pilot amb provadors. 50 places i només repos públics de GitHub.» I per abans del 28/12: «pantalles i textos de l'alta oberta: avís, correu, contrasenya, TOTP, triar fins a 3 repos públics, i «no queden places». Mòbil primer, el mínim de passos.»

**Canvi de calendari.** El [doc 33 del CTO](https://github.com/qtorb/9xadn/pull/157) (PR 157) cita l'Albert, el mateix dia: «TAN AVIAT COM HI SIGUI, objectiu Dl 28/12: alta oberta amb compte». També hi ha una beta al navegador, a 9xadn.com/beta, sense compte ni servidor, que té un encàrrec a part i no és aquí. Per construir l'alta mana el doc 33. Aquest lliurament en dona les pantalles i els textos.

- [Pantalles](pantalles.html), en mòbil: les dotze de l'alta i les del compte adaptades a la beta
- [Textos](textos.md) en català, castellà i anglès

Substitueix l'entrada per invitació del [lliurament 13](../13_pantalles_pilot/README.md). L'avís i la política són al lliurament 14, i la portada al 16.

## 1. L'alta, en quatre passos

| Pas | Pantalla | Què demana |
|---|---|---|
| Abans | B1 | Llegir l'avís. Si no queden places surt B10, i si les altes estan aturades, B12. No es demana res |
| 1 | B2 | Correu, contrasenya i 18 anys |
| 2 | B3 | El codi de 6 xifres que arriba al correu |
| 3 | B4 o B5, i B6 | App d'autenticació i desar els 10 codis |
| 4 | B7 | D'1 a 3 repositoris públics |
| Fet | B9 | Res |

**El que he tret per fer-la curta:** la pantalla d'«Ara no», la casella «Els he desat», la pregunta de les xifres d'ús i entrar amb GitHub.

**El que no es pot treure:** confirmar el correu. L'alta és oberta, i sense això qualsevol podria crear un compte amb l'adreça d'un altre i ocupar les 50 places.

## 2. Què s'ensenya el dia que s'obri

| Peça del doc 33 | A les pantalles |
|---|---|
| Alta, places i repositoris (B1–B4) | B1–B12. Imprescindible |
| Baixar (B5) | E1–E3. Imprescindible |
| Esborrar (B6) | D1–D6, i D7 per a qui encara no ha triat cap repositori. Imprescindible |
| Enllaços dels correus (B7) | R1–R5, i R6 dins de l'app. Imprescindible |
| Obertures (B8) | O1–O4. Si no hi és, la fila de Compte no surt i ningú no obre cap registre |
| Canviar de repositoris | Després d'obrir. C2 diu que es demani per correu |
| Obrir el fitxer (MARCA44), xifres d'ús, lectures sense anotar (O5) | Després d'obrir. E1 i E2 diuen que el fitxer encara no es pot obrir |
| Final de la beta (X1, X2) | Cal abans del 14/2, quan sortiria el primer avís. Les dates (28/2, 14/3 i 30/3) són **pendents** (MARCA47): l'Albert va triar el 28/2 per al pilot i no l'ha confirmat per a la beta. Els correus de final són al lliurament 14, a `correus_final.md` |

## 3. Què queda pendent

**Per al CTO, trobat llegint la PR 194 i `main` (sense executar res):**

- **Els correus del compte només surten en català.** L'alta sap la llengua, però el compte no la desa. Els textos en castellà i anglès ja hi són.
- **`motiu` de la contrasenya és una frase en català,** i l'app no la pot traduir. Cal un codi fix.
- **Si la resposta del pas 3 es perd, el compte existeix i ningú no ha vist els 10 codis.** Pot entrar amb l'app d'autenticació, i `/api/codis` ja en fa de nous, però cap pantalla hi arriba. Proposo una fila a Compte per després d'obrir.
- **L'app diu «Torna-ho a provar» quan el registre és massa gran** (413 `massa_gran`). El text bo és a E3.

**La resta:**

- **Que l'Albert signi l'avaluació d'impacte** (doc 35, PR 145). Sense la signatura no s'obren les altes.
- **El proveïdor de correu:** OVHcloud si passa la prova, i si no, Brevo.
- **La còpia d'OVHcloud:** quina té el servidor i on es desa. D'això depenen els «30 dies» de D1 i la data de D3, que van amb traç discontinu.
- **La llista d'espera.** B10 promet «t'escriurem si n'obrim més», i la llista es va fer per avisar del llançament. Cal comprovar que el seu text de privacitat també ho cobreix. B10 porta a `9xadn.com/ca/estat/#llista`, `/es/estado/#llista` o `/en/status/#llista`. Aquestes pàgines encara diuen «Xen» i parlen de 10 persones: s'han de canviar abans d'obrir (GTM).
- **La beta al navegador.** B10 i B12 hi porten. Si encara no és oberta, aquest botó no surt.

## 4. Què ha respost el CTO

| Pregunta | Resposta (doc 33) | On es veu |
|---|---|---|
| Quan s'ocupa una plaça? | Es reserva 30 minuts en confirmar el correu. Jo havia proposat 24 hores | B4, B5, B11 |
| I si es tanca a mig fer? | Es torna a començar. El compte neix sencer o no neix | B4, B5, B11 |
| Codi o enllaç al correu? | Codi de 6 xifres, 15 minuts i 5 intents | B3, B11 |
| Es pot començar sense cap repositori? | Sí. L'app torna a ensenyar B7 | B7 |
| Quan és la primera lectura? | De seguida, i després una cada dia | B9 |
| Hi caben 50 lectures al dia? | Sí, amb un token de només repositoris públics | — |
| On viu l'alta? | `app.9xadn.com/beta?l=ca`, `es` o `en` | — |

He tret l'avís de «fa 30 dies que no s'hi mou res»: demanava una comprovació que el doc 33 no té.

## 5. Criteris d'acceptació

- Sense places, «Prova la beta» porta a B10 i no es demana ni es desa res.
- Amb una sola plaça i dues persones que confirmen alhora, n'entra una i l'altra veu B10.
- Cap resposta, ni cap temps de resposta, diu si una adreça ja té compte.
- El mòbil veu B4 i l'ordinador B5. «Afegeix 9xADN a l'app» obre l'enllaç `otpauth://`. Si no passa res, «Copia la clau» sempre funciona.
- Els camps de codi accepten enganxar les 6 xifres i porten `autocomplete="one-time-code"`. El de contrasenya, `new-password`.
- B7 accepta `propietari/nom` i l'enllaç sencer de GitHub. No en deixa afegir un quart.
- Si es tanca abans d'acabar el pas 3, no queda cap compte. A partir del pas 4, en entrar es torna a B7.
- Si falla un repositori en tocar «Comença», els altres continuen escrits i es veu quin ha fallat.
- «Massa coneguda» surt al pas 2, amb el camp per canviar-la a la mateixa pantalla. No gasta cap intent del codi.
- R6 surt a dalt de tot mentre hi ha una recuperació en marxa, i no té «Entesos».
- Compte només ensenya files que funcionen. Cap text no diu «Xen» ni «pilot».
- Accessibilitat: la del lliurament 13 (§5).

## Tancament

- **Recomanació (MARCA49):** alta en quatre passos, amb el correu confirmat per codi i els repositoris escrits a mà, sense entrar a GitHub. Continua pendent la MARCA43, la pantalla «Compte»: aquí es dona per bona.
- **Risc principal:** perdre la persona al pas del segon codi. Si surt a buscar una app i triga més de 30 minuts, ha de tornar a començar.
- **Evidència que falta:** ningú no ha fet aquesta alta. Recomano que dues persones que no coneguin el projecte la facin al mòbil a l'assaig, abans d'obrir.
- **Decisió concreta:** MARCA49 i MARCA43, per a l'Albert.
