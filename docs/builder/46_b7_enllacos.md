# 46 · B7: pantalles dels enllaços dels correus

23/12/2026 · Fil «Abrir hoy el alta con cuenta» del projecte de l'Advisor, amb l'acord del CTO · branca `claude/project-thread-pozfh4`.

Encàrrec: [doc 33, B7](../tech/33_encarrec_beta.md) i [doc 31, P3, punt 8](../tech/31_encarrec_pilot.md). Textos: lliuraments 13 i 15 de Marca, tal com són a la [PR 158](https://github.com/qtorb/9xadn/pull/158) a `1daa3fb`. Només en català.

## Què fa

| Pantalla | Enllaç o entrada | Què fa |
|---|---|---|
| R1 | «Has oblidat la contrasenya?», a l'entrada | Demana l'enllaç. Mateixa resposta amb compte o sense |
| R2 | `#restabliment=` | Contrasenya nova, amb el codi de l'app o un de recuperació |
| R3 | `#atura=` | Atura una recuperació, sense entrar |
| R4 i P5 | `#confirma=` | Acaba la recuperació de 7 dies: contrasenya, segon factor i deu codis nous |
| R5 | Qualsevol enllaç que ja no val | El mateix text per a tots |
| R6 | A dalt de tota l'app | Avís fix si hi ha una recuperació en marxa, amb el botó per aturar-la (S7) |

A més, cap text visible de l'app no diu «Xen» (MARCA45).

El testimoni es treu de la barra d'adreces abans de cap petició i només viatja al cos d'un `POST`, quan es toca el botó.

## Decisions (pendents d'Albert)

- **B7-1. R4 té un pas abans.** Marca hi ensenya el formulari de seguida, però demanar-lo gasta l'enllaç i engega els 30 minuts. Primer hi ha «Continua», amb un text que no és al lliurament.
- **B7-2. El codi és un sol camp,** no sis caselles: accepta enganxar-lo i serveix també per als codis de recuperació.
- **B7-3. R6 es torna a comprovar quan la persona torna a l'app,** no només en carregar-la: una app oberta dies també l'ha de veure.
- **B7-4. Textos nous, per a Marca:** el del pas de R4, «Afegeix aquesta clau a una app d'autenticació…», «Fes servir el codi de l'app», «Escriu el correu del teu compte.» i «No s'ha pogut copiar…».
- **B7-5. A l'entrada es pot fer servir un codi de recuperació.** `xen-id` ja l'admetia, però la pantalla només acceptava 6 xifres: qui perdés el mòbil no podia entrar, i P5 li diu que sí.

## El que no és aquí i convé saber

- **R4 té el QR a l'ordinador, i no al mòbil,** amb la mateixa regla que l'alta (B4 i B5) i el mateix `qr.mjs`. La clau escrita, «Obre l'app» i «Copia la clau» hi són sempre: si el QR no carrega, la recuperació continua, perquè l'enllaç ja s'ha gastat. Text nou, per a Marca: «Si no el pots escanejar, afegeix aquesta clau a l'app. Després escriu el codi de 6 xifres.»
- **Si es tanca la pàgina a mig R4, la recuperació es perd** i cal tornar a esperar 7 dies: l'enllaç és d'un sol ús i l'últim testimoni només viu a la pàgina. La pantalla ho avisa; arreglar-ho és cosa del servidor.
- **Aturar un esborrat (D6)** depèn de la B6.
