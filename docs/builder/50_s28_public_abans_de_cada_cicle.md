# S28: cada repositori ha de continuar sent públic abans de cada cicle

Encàrrec del CTO del 23/12 (missatge, després de la revisió de la PR 213). Peça de la beta, doc 33, B4.

## Què fa

`xen-run tick --data DIR --beta` comprovava que un repositori era públic només en néixer. Un repositori públic ahir pot ser privat avui, i el testimoni de la beta no n'hauria de veure cap de privat: si un dia en veiés, el cicle el llegiria.

Ara, abans de la primera petició de cada cicle, es demana a GitHub cada repositori de l'organisme (`GET /repos/propietari/nom`) i es llegeix la resposta:

| Resposta | Què passa aquell dia |
|---|---|
| `private: false` i el mateix nom | es llegeix |
| `private: true`, un altre nom, 404, 451 o redirecció | tancat: no es demana res de sota; l'app diu «Ja no trobem…» |
| sense `private`, `private` que no és un booleà, 5xx, límit, 403 | tancat: no es demana res de sota; l'app no diu res (no sabem què ha passat) |

Tancat vol dir que `observa`, la font que el cicle fa servir, respon ella mateixa les rutes de sota del repositori sense demanar res a GitHub. El cicle hi anota una font fallida, sense contingut, com qualsevol altra fallada. L'endemà es torna a comprovar: si torna a ser públic, es torna a llegir.

La comprovació és la mateixa funció (`comprova`) que fa servir el naixement. El naixement no la repeteix abans del seu primer cicle: l'acaba de fer.

## Decisions (pendents d'Albert)

- **BUILDER416.** Si GitHub no diu si el repositori és públic (fallada, límit, resposta sense `private`), aquell dia no es llegeix. Es tanca per defecte: «públic» no se suposa mai.
- **BUILDER417.** La comprovació es fa a la primera petició del cicle, i no abans de cridar-lo: un dia que ja té el cicle fet no demana res a GitHub. Cost: de 1 a 3 peticions més per plaça i dia (150 al dia amb 50 places plenes de 3 repositoris).
- **BUILDER418.** Un repositori tancat per «no ho sabem» respon 503 al cicle i un de «no disponible», 404. Al registre tots dos són una font fallida amb el codi de sempre; no hi entra cap nom ni cap contingut nous. Formats, vectors i `RulesHash` no canvien.

## Què no fa

- No treu el repositori de l'organisme ni n'esborra el que ja s'havia llegit quan era públic. Si cal, és una decisió a part.
- No ho comprova entre dues peticions del mateix cicle: un repositori que es fa privat a mig cicle es llegeix fins que el cicle acaba (segons).
- No s'ha provat amb GitHub de veritat ni amb un testimoni que vegi un repositori privat: és la prova del desplegament de la B9.
