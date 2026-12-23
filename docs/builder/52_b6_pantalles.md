# 52 · B6: pantalles per esborrar el compte i aturar-ho

23/12/2026 · Fil «Abrir hoy el alta con cuenta» del projecte de l'Advisor · branca `claude/project-thread-pozfh4`.

Encàrrec: [doc 33, B6](../tech/33_encarrec_beta.md), amb [doc 31, P3](../tech/31_encarrec_pilot.md). Textos: lliurament 13 de Marca, D1 a D6, amb els canvis i la D7 del 15. La part de servidor és el doc 51 ([PR 223](https://github.com/qtorb/9xadn/pull/223)).

## Què demana al servidor

| Ruta | Què en fa la pantalla |
|---|---|
| `POST /api/esborrat` `{contrasenya, codi}` | 200 `{fi, copies}` en segons: D3. `credencials`, `espera`, `ocupat`, `no_disponible` i `protegit` diuen «No s'ha esborrat res». `estat`: porta a D5 |
| `POST /api/esborrat/atura` `{testimoni}` o `{}` | Des del correu (`#esborrat=`), D6. Amb la sessió, D5. `enllac`: ja no es pot |
| `GET /api/estat` | Si hi ha `Esborrat`, D5 ocupa el lloc d'Avui, Agenda i Compte |
| `GET /api/xen/naixement` amb un esborrat demanat | Diu si hi ha organisme. Amb un 409, ja s'està esborrant |

La pantalla no mira el rellotge per treure els botons: fa cas del servidor. Així, qui entra passat el dia 7, abans que la tasca tanqui el compte, encara ho pot aturar.

## Què convé saber

- **D4 no endevina.** Sense resposta, o amb una que no és de l'API, diu «No sabem si ha arribat».
- **Si no se sap si hi ha organisme, la pantalla en parla** i ofereix baixar-lo: no s'ha d'amagar per un error de xarxa.
- **L'enllaç del correu no fa res en obrir-se.** El testimoni surt de la barra abans de cap petició i només va al cos del POST.
- **La contrasenya no es queda al formulari** en sortir de D2.
- **L'app només és en català,** com la resta.

## Textos per a Marca

Aquests no són a cap lliurament:

| On | Text |
|---|---|
| D2, sense la peça al servidor | Ara no es pot esborrar des de l'app. Escriu a hola@9xadn.com. |
| D2, compte protegit | Aquest compte no es pot esborrar des de l'app. |
| D3, només compte | Hem tancat totes les sessions · Esborrarem el compte el 27 de gener. · Si entres al compte, pots aturar l'esborrat. |
| D5, només compte | Després del dia 27 no podrem recuperar el compte. |
| D5, el dia 7 | Ja no es pot aturar · S'està esborrant tot. T'ho confirmarem per correu. |
| D6, enllaç usat, caducat o inventat | Aquest enllaç ja no val · Ha caducat o ja s'ha fet servir. Si l'esborrat encara es pot aturar, ho podràs fer en entrar al compte. |

El text de D6 per a «ja han passat els 7 dies» no es fa servir: el servidor contesta igual per als tres casos, i dir «estan esborrats» podria ser fals.
