# 42 · B5 (1 de 2): l'ordre `exporta`, la ruta i el recompte

23/12/2026 · Builder · branca `claude/b5-exporta` (surt de `claude/b2-bloqueig-ip`, amb `main` fusionat).

Encàrrec: [doc 33, B5](../tech/33_encarrec_beta.md), que remet al [doc 31, P2](../tech/31_encarrec_pilot.md). Aquesta PR fa els punts 1, 2, 4, 5, 6 i 7: la part del servidor. El punt 3 (el navegador xifra amb la frase) i la pantalla van a la PR següent.

## Què fa

1. **`xen-motor`, ordre `exporta`.** Torna els blocs de `Journal.Export` (`trajectoria`, `obs/…` i `life` si n'hi ha), byte per byte. Només llegeix, amb el bloqueig del cicle agafat: si un cicle escriu, respon `busy`. No mira si l'organisme està en pausa i no escriu cap esdeveniment.
2. **Sorteig cec.** Mentre el sorteig és cec respon `sorteig_actiu` i no dona cap bloc. Només afecta l'organisme que té sorteig.
3. **`xen-api`, `GET /api/xen/exporta`.** Passa la resposta del motor tal com arriba, sense llegir-la.
4. **`xen-id`, `POST /api/exportacio`.** Compta la baixada contra el compte de la sessió i l'escriu al seu registre de seguretat. Com a màxim 6 per hora i compte; la setena rep 429 amb els segons que falten.

## Mida

Un organisme sintètic de 90 cicles diaris (dues fonts del vector, mode `agenda`) pesa **336 KB** en 776 blocs, i **507 KB** al fil. És el vector de proves, no un repositori de debò: un de gran pesarà més.

El límit és de 44 MiB al fil, que són uns 32 MiB d'organisme. Si es passa, el motor respon `massa_gran` i `xen-api` un 413; mai un fitxer tallat. Les altres ordres continuen amb el límit d'1 MiB.

## Decisions del Builder (pendents d'Albert)

- **BUILDER355.** El motor respon un JSON amb els blocs en base64 i `xen-api` el passa byte per byte. No hi ha cap format nou: el navegador en treu els blocs i fa la `9X02`.
- **BUILDER356.** El límit de mida es compta sobre el que va pel fil (44 MiB), no sobre els bytes de l'organisme. Així el motor i `xen-api` tallen al mateix punt i `xen-api` no veu mai una resposta a mitges.
- **BUILDER357.** `xen-api` pregunta primer a `xen-id` i després al motor. Una baixada que el motor refusa (`busy`, per exemple) també gasta una de les 6.
- **BUILDER358.** `xen-api` té com a màxim 2 exportacions en memòria alhora. La tercera rep 503 i ha de tornar-ho a provar; no gasta cap de les 6.
- **BUILDER359.** Les baixades refusades pel límit no escriuen una entrada cadascuna: s'agrupen en una per hora, com la resta de peticions repetides de B2.
- **BUILDER360.** El recompte es llegeix del registre, no de la memòria: no es perd en reiniciar. L'hora és mòbil i compta des de la primera baixada.
- **BUILDER361.** `xen-api` es presenta a `xen-id` amb la sessió de la persona, l'origen de l'app i la seva IP. No hi ha cap credencial nova entre els dos serveis.

## Límits que queden escrits

- Caddy i `xen-api` tallen una resposta als 30 s. Amb una connexió lenta i un organisme molt gran, la baixada es pot tallar; el navegador ho veurà com un error, no com un fitxer.
- Durant l'espera de l'esborrat (B6) l'exportació ha de continuar funcionant. El codi d'aquí no mira cap estat del compte, però B6 encara no existeix i no s'ha pogut provar.
