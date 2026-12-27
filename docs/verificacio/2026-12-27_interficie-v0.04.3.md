# Interfície de la v0.04.3 (PR 2)

27/12/2026. Base: main dc88c06, amb el motor de la PR 296. Dades sintètiques. Linux amb Chromium.

Per repetir-ho: `go build -o /tmp/xn ./cmd/xen-node && node cmd/xen-node/panell/e2e_nou.js /tmp/xn`.
L'assaig arrenca el binari de debò amb una carpeta personal buida i una IA simulada que hi parla
per MCP sobre stdio, amb l'ordre exacta que el panell ha escrit al fitxer de configuració.

| Comprovació | Estat | Com |
|---|---|---|
| De zero a «ja ho sap» sense cap ruta ni JSON, amb Claude Desktop | passed | assaig, client MCP simulat |
| El mateix amb Grok Build (`grok-shell`) | passed | assaig, client MCP simulat |
| Un sol h1 i com a màxim un botó principal per pantalla | passed | assaig, 45 pantalles i els seus desplegables |
| EN, CA i ES a 1366, 720 i 390 px: res no surt de la pantalla ni es veu cap clau de text | passed | assaig |
| Cap error de CSP ni de consola | passed | assaig |
| Cap `9x_`, ruta ni identificador fora de Configuració | passed | assaig |
| Focus al títol en canviar de pas; rebutjar una petició només amb el teclat | passed | assaig |
| Tota la interfície només amb el teclat | not_run | els controls són botons natius; només s'ha recorregut el cas anterior |
| Una nota amb `<img src=x onerror=…>` es veu com a text | passed | assaig |
| Una clau d'accés no es desa i el text no es perd | passed | assaig |
| Els límits del panell són els que rep la IA | passed | assaig i `TestAccesIgualQueElMotor` |
| Els límits de Grok Build | passed | `TestLimitsGrokBuildAmbGrokShell`; al panell, la mateixa funció que Claude |
| Pausar amb peticions pendents ho pregunta; projecte d'una nota; nom d'un organisme; petició sencera | passed | assaig |
| Avís de 3 segons | passed | assaig |
| Avís amb Desfés, 6 segons exactes | not_run | provat que desfà, no la durada |
| Notes: crear, editar, canviar el títol, arxivar, esborrar, desfer, tornar a una versió | passed | assaig |
| Organismes: crear, importar, exportar, hibernar, fer servir, esborrar | passed | assaig |
| El panell anterior funciona a `/tecnic` | passed | proves Go existents, ara contra `/tecnic`, i s'obre a l'assaig |
| `go vet`, `go test -race` de `cmd/xen-node` i prova d'arquitectura | passed | Linux |
| Compilació i `go vet` per a Windows | passed | compilació creuada, sense executar-la |
| Windows, amb Claude Desktop i Grok Build reals | not_run | la fa l'Albert |
| macOS, Safari i Firefox | not_run | |
| Lector de pantalla | not_run | |
| Prova amb cinc persones | not_run | |
| `tokens.css` i `estil.css` són iguals que els de la carpeta congelada `aprovat_v0043/`; `textos.js` hi afegeix les frases `x.` de la revisió de Marca | passed | `cmp`, contra la còpia transcrita del projecte |
| Amagar imports escrits d'una altra manera («12.400 euros», espai dur, «15 k€») | failed | límit del motor (B1 de la revisió), va en una PR pròpia; no s'ha tornat a provar aquí |
