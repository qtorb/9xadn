# Beta al navegador · verificació · 23/12/2026

- passed: `go test . ./cmd/xen-navegador/...` (arquitectura; cicle, segon dia, resposta, `verify` del registre, registre malmès, límit i 404 sense escriure res).
- passed: `go vet` natiu i js/wasm de `cmd/xen-navegador`.
- passed: Chromium real contra api.github.com, sense compte: gohugoio/hugo i caddyserver/caddy (11 peticions, uns 4,5 s), simonw/llm amb el fitxer únic (6 peticions). Només s'ha connectat amb el mateix origen i amb api.github.com.
- passed: recarregar la pàgina conserva el registre; amb el rellotge avançat un dia fa el segon cicle en mode agenda (13 peticions); esborrar el treu.
- not_run: Safari, Firefox, mòbil de veritat, i el lloc publicat a GitHub Pages.
- not_run: revisió de seguretat del CTO.

Revisió del CTO, 23/12/2026, amb Chromium a 360 px i GitHub simulat:

- passed: títols, nom de workflow, camí de fitxer i text `javascript:` hostils: res s'executa, cap element nou, enllaços només a github.com i cap petició a un altre host.
- passed: 404, límit de peticions i xarxa caiguda a mig cicle no desen res. Recarregar no fa cap petició.
- passed: «Xen» no surt al text visible en ca, es ni en. Sense desplaçament lateral.
- passed (corregit després de publicar): si s'esborra el registre en una pestanya, respondre en una altra d'oberta no el fa tornar, i la pàgina demana tornar a carregar.
