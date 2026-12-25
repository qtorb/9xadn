# 9xADN · Lliurament 15 · Alta i pantalles de la beta

23/12/2026 · Versió 0.5 (alta curta) · Claude (marca, UX i UI), **per al CTO** · Estat: **proposat**, pendent de l'OK de l'Albert

L'Albert (23/12/2026): «beta oberta el Dl 4/1, en lloc del pilot amb provadors. 50 places i només repos públics de GitHub.» I per abans del 28/12: «pantalles i textos de l'alta oberta: avís, correu, contrasenya, TOTP, triar fins a 3 repos públics, i «no queden places». Mòbil primer, el mínim de passos.»

**L'alta curta.** Segons el CTO, l'Albert ha decidit el 23/12 a les 15:16 UTC: «Només correu i contrasenya». S'entra amb correu, contrasenya i un codi enviat al correu. L'app d'autenticació passa a ser opcional i arriba després d'obrir. El [doc 53](https://github.com/qtorb/9xadn/blob/claude/alta-curta/docs/builder/53_alta_curta.md) és el contracte i mana.

**Canvi de calendari.** El [doc 33 del CTO](https://github.com/qtorb/9xadn/pull/157) (PR 157) cita l'Albert, el mateix dia: «TAN AVIAT COM HI SIGUI, objectiu Dl 28/12: alta oberta amb compte». També hi ha una beta al navegador, a 9xadn.com/beta, sense compte ni servidor, que té un encàrrec a part i no és aquí. Per construir l'alta mana el doc 33. Aquest lliurament en dona les pantalles i els textos.

- [Pantalles](pantalles.html), en mòbil: les de l'alta, les d'entrar i les del compte adaptades a la beta
- [Textos](textos.md) en català, castellà i anglès

Substitueix l'entrada per invitació del [lliurament 13](../13_pantalles_pilot/README.md). L'avís i la política són al lliurament 14, i la portada al 16.

## 1. L'alta, en tres passos

| Pas | Pantalla | Què demana |
|---|---|---|
| Abans | — | Si no queden places surt B10, i si l'alta està tancada, B12. No es demana res |
| 1 | B2 | Correu, contrasenya i 18 anys. L'avís hi és a la vista: la frase clau, la data i el text sencer desplegable |
| 2 | B3 | El codi de 6 xifres que arriba al correu |
| 3 | B7 | D'1 a 3 repositoris públics |
| Fet | B9 | Res |

**El que he tret per fer-la curta:** la pantalla d'«Ara no», la casella «Els he desat», la pregunta de les xifres d'ús i entrar amb GitHub.

**El que no es pot treure:** confirmar el correu. L'alta és oberta, i sense això qualsevol podria crear un compte amb l'adreça d'un altre i ocupar les 50 places.

**El que es perd amb l'alta curta:** qui controli el correu d'una persona pot canviar-ne la contrasenya i entrar al compte, si no té l'app activada. El doc 35 ho dona com a risc mitjà (R3), i l'Albert l'ha de signar.

### Què ha quedat desfasat

| On | Què deia | Ara |
|---|---|---|
| B1 | L'avís, en una pantalla pròpia | Dins de B2 |
| B2, B3, B7 | «Pas N de 4» | «Pas N de 3» |
| B4, B5, B6 | App d'autenticació i 10 codis, obligatoris | Fora de l'alta. Són A1–A4, a Compte, després d'obrir |
| B11 | Errors del pas 3 i els 30 minuts de la plaça | Fora. El compte neix amb el codi del correu |
| B12 | «Hem aturat les altes una estona» | «L'alta està tancada ara mateix»: també és cert abans d'obrir |
| Entrada | Correu, contrasenya i codi de l'app alhora | N1 i N2 (o N3, amb app) |
| D2, D4, D6 (lliurament 13) | Demanen o esmenten un codi | Sense app, només la contrasenya |
| R1, R2 (13) | El peu parla del mòbil i els codis; R2 demana un codi | R1, peu nou. R7 demana només la contrasenya nova |
| R3, R4, R6 (13 i 15) | Per a tothom | Només amb l'app activada |
| P4, P5 (13) | App i 10 codis | Ja no es feien servir |
| Correu `restabliment` (13) | «Et demanarem també un codi» | `restabliment_correu`, per a qui no té l'app |

## 2. Què s'ensenya el dia que s'obri

| Peça del doc 33 | A les pantalles |
|---|---|
| Alta, places i repositoris (B1–B4) | B2, B3, B7–B12, N1 i N2. Imprescindible |
| Baixar (B5) | E1–E3. Imprescindible |
| Esborrar (B6) | D1–D6, i D7 per a qui encara no ha triat cap repositori. Imprescindible |
| Enllaços dels correus (B7) | R1, R5 i R7. Imprescindible. R2–R4 i R6, per a qui té l'app activada |
| App d'autenticació (doc 53, punt 5) | A1–A4. Després d'obrir |
| Obertures (B8) | O1–O4. Si no hi és, la fila de Compte no surt i ningú no obre cap registre |
| Canviar de repositoris | Després d'obrir. C2 diu que es demani per correu |
| Obrir el fitxer (MARCA44), xifres d'ús, lectures sense anotar (O5) | Després d'obrir. E1 i E2 diuen que el fitxer encara no es pot obrir |
| Final de la beta (X1, X2) | Cal abans del 14/2, quan sortiria el primer avís. Les dates (28/2, 14/3 i 30/3) les ha confirmat l'Albert, segons l'Advisor (MARCA47, PR 221). Els correus de final són al lliurament 14, a `correus_final.md` |

## 3. Què queda pendent

**Per al CTO, trobat llegint la PR 194 i `main` (sense executar res):**

- **Els correus del compte només surten en català.** L'alta sap la llengua, però el compte no la desa. Els textos en castellà i anglès ja hi són.
- **El codi de l'alta val 15 minuts i el d'entrar, 10.** Els textos ho diuen així. Si s'igualen, cal canviar-los.
- **L'app diu «Torna-ho a provar» quan el registre és massa gran** (413 `massa_gran`). El text bo és a E3.

**La resta:**

- **Que l'Albert signi l'avaluació d'impacte** (doc 35, PR 145). Sense la signatura no s'obren les altes.
- **La llista d'espera.** B10 promet «t'escriurem si n'obrim més», i la llista es va fer per avisar del llançament. Cal comprovar que el seu text de privacitat també ho cobreix. B10 porta a `9xadn.com/ca/estat/#llista`, `/es/estado/#llista` o `/en/status/#llista`. Aquestes pàgines encara diuen «Xen» i parlen de 10 persones: s'han de canviar abans d'obrir (GTM).
- **La beta al navegador.** B10 i B12 hi porten. Si encara no és oberta, aquest botó no surt.

## 4. Què ha respost el CTO

| Pregunta | Resposta (doc 33) | On es veu |
|---|---|---|
| Quan s'ocupa una plaça? | En confirmar el correu, que és quan neix el compte (doc 53) | B3 |
| I si es tanca a mig fer? | Es torna a començar. El compte neix sencer o no neix | B3, B11 |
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
- La frase clau i la data de l'avís es veuen a B2 sense desplegar res ni desplaçar la pantalla, en un mòbil de 390 × 844.
- N2 només surt després d'una contrasenya bona. Qui té l'app veu N3 i mai rep un codi al correu.
- Cap pantalla parla de l'app d'autenticació ni dels 10 codis a qui no la té activada, tret del peu de R1.
- Els camps de codi accepten enganxar les 6 xifres i porten `autocomplete="one-time-code"`. El de contrasenya, `new-password`.
- B7 accepta `propietari/nom` i l'enllaç sencer de GitHub. No en deixa afegir un quart.
- Si es tanca abans d'acabar el pas 2, no queda cap compte. Al pas 3 el compte ja hi és, i en entrar es torna a B7.
- Si falla un repositori en tocar «Comença», els altres continuen escrits i es veu quin ha fallat.
- «Massa coneguda» surt al pas 2, amb el camp per canviar-la a la mateixa pantalla. No gasta cap intent del codi.
- R6 surt a dalt de tot mentre hi ha una recuperació en marxa, i no té «Entesos».
- Compte només ensenya files que funcionen. Cap text no diu «Xen» ni «pilot».
- Accessibilitat: la del lliurament 13 (§5).

## Tancament

- **Recomanació (MARCA49):** alta en tres passos, amb el correu confirmat per codi i els repositoris escrits a mà, sense entrar a GitHub. Continua pendent la MARCA43, la pantalla «Compte»: aquí es dona per bona.
- **Risc principal:** que el codi no arribi. Ara tot depèn del correu: apuntar-se, entrar i canviar la contrasenya. Si va a la brossa o l'enviament falla, la persona es queda a fora.
- **Evidència que falta:** ningú no ha fet aquesta alta. Recomano que dues persones que no coneguin el projecte la facin al mòbil a l'assaig, abans d'obrir.
- **Decisió concreta:** MARCA49 i MARCA43, per a l'Albert.
