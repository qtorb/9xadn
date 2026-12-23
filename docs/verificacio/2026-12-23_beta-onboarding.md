# Beta al navegador, sempre amb un pas següent · verificació · 23/12/2026

Disseny: lliurament 17 de Marca (PR 209, MARCA54, proposada). Només toca `web/beta`; el motor no canvia.

- passed: `node web/beta/prova.mjs`, Chromium amb mida d'iPhone 13 i GitHub sintètic: resultat buit en ca, es i en; frases segons el que s'ha llegit; segon projecte sense canviar cap byte del registre del primer; esborrar-ne només un; límit, 404, xarxa i només l'usuari; exemple sense cap petició a GitHub; l'endemà, una PR aturada amb «No» continua sortint; migració del registre únic; registre malmès; esborrat en una altra pestanya; títols hostils com a text; botons de 44 px o més; sense desplaçament lateral; cap «Xen» al text.
- passed: `go test . ./cmd/xen-navegador/...` i `go vet` natiu i js/wasm.
- passed: `exemple.json` és la vista del motor per a `qtorb/rosmarops` (públic) el 23/12/2026, 1 troballa i 11 peticions, sense les llistes `passos` i `mirat`: la pàgina no les ensenya i portaven els títols de 14 PR.
- not_run: Safari, Firefox i un mòbil de veritat; GitHub real des del navegador amb aquesta versió; revisió de seguretat del CTO; revisió de les traduccions.

Correccions menors de la revisió del CTO a la PR 212, 23/12/2026:

- passed: `node web/beta/prova.mjs`. Un registre antic malmès amb dos projectes més s'esborra sol i els altres queden igual.
- not_run: la carrera entre pestanyes en obrir la pàgina no té prova pròpia; ara les claus i els valors es llegeixen en una sola transacció.
