# Beta al navegador · verificació · 23/12/2026

- passed: `go test . ./cmd/xen-navegador/...` (arquitectura; cicle, segon dia, resposta, `verify` del registre, registre malmès, límit i 404 sense escriure res).
- passed: `go vet` natiu i js/wasm de `cmd/xen-navegador`.
- passed: Chromium real contra api.github.com, sense compte: gohugoio/hugo i caddyserver/caddy (11 peticions, uns 4,5 s), simonw/llm amb el fitxer únic (6 peticions). Només s'ha connectat amb el mateix origen i amb api.github.com.
- passed: recarregar la pàgina conserva el registre; amb el rellotge avançat un dia fa el segon cicle en mode agenda (13 peticions); esborrar el treu.
- not_run: Safari, Firefox, mòbil de veritat, i el lloc publicat a GitHub Pages.
- not_run: revisió de seguretat del CTO.
