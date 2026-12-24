# Verificació: Protocol de Brots .9x (PR 11), xen-node i Empremta per a persones no tècniques

Data: 24/12/2026. Branca `feat/ux-no-tecnics-xen-node`, creada des de `origin/main` (`c359720`).

## Què s'ha fet

- **Mode aplicació amb doble clic** (`cmd/xen-node/app.go`, `main.go`): `xen-node` sense arguments prepara una carpeta privada per usuari (`%LOCALAPPDATA%\9xADN`, `~/Library/Application Support/9xADN`, `~/.local/share/9xadn`; `XEN_NODE_DADES` la canvia), hi crea `casa/` i `bustia/` (0700) i, si cal, el node `dispositiu:el-meu-pc` amb `fitxers_locals` (fitxers 0600). Obre el panell a `127.0.0.1:8790` o el port lliure següent i el navegador per defecte (sense shell; `XEN_NODE_SENSE_NAVEGADOR=1` o Linux sense entorn gràfic ho salten). `panell.url` (0600) només s'accepta si és `http://` loopback i `GET /api/estat` respon: un segon doble clic torna a obrir el panell existent. `--help`, `-h`, `ajuda` mostren l'ús. Cap ordre de la CLI canvia.
- **Un sol ordinador** (`facil.go`, `web.go`): `POST /api/vigila` des del panell afegeix `fitxers_locals` si falta, accepta `desti_per_defecte` (crea «Copies 9xADN» a la carpeta personal, 0700) i `activa`, i fa néixer un brot local del node cap a ell mateix pel mateix camí del perímetre que `germina` (rèplica + activació), aprovant només les sol·licituds obertes per aquest pas i mai si la colònia està aturada. Després fa un pols perquè la proposta surti.
- **Pols de fons**: al mode aplicació (o amb `XEN_NODE_POLS_FONS=1`), cada 45 s, cancel·lable amb el context. Renova el brot local només si ha caducat (no si s'ha aturat). `xen-node panell` manté el comportament anterior.
- **Aprova immediat**: `POST /api/aprova` fa el pols tot seguit i torna `copia_feta`; el panell diu «Fet: còpia aplicada».
- **`GET /api/carpetes`**: amb les mateixes proteccions loopback. Sense `ruta`, carpetes suggerides existents; amb `ruta` absoluta, només subcarpetes, sense ocultes, sense enllaços simbòlics, mai la casa privada del node ni continguts.
- **`/api/estat`** porta `connexio_mcp` (executable, casa, bústia, arguments): cap clau, token ni valor.
- **Panell**: assistent de 3 passos amb «Salta», vista «Tasques» per defecte + «Vista visual», selector de carpetes amb clics, targeta per connectar Claude Desktop i Cursor amb «Copia», llenguatge planer i «Mode avançat» (localStorage) amb brots, leases, «Pols ara», rutes i ordres. DOM amb createElement/textContent, cap recurs extern.

## Límits coneguts

- A Windows, el doble clic encara obre una finestra de consola (no s'ha compilat amb `-H windowsgui` per no trencar la sortida de la CLI).
- El brot local dura 14 dies i es renova al pols de fons només si ha caducat.
- La branca `origin/claude/paquet-beta-obre` només té scripts `.cmd`/PowerShell de la beta al servidor; no s'ha reutilitzat res.

## Evidència

| Estat | Ordre o prova |
|---|---|
| passed | `go test -count=1 . -run TestArchitecture`, `go vet ./...`, `GOOS=js GOARCH=wasm go vet` |
| passed | `go test -race -count=1 ./perimetre/... ./brot/... ./adapter/... ./cmd/xen-node/...` |
| passed | Windows i wasm build, `node --check` |
| passed | `TestModeAppInicialitza`, `TestModeAppSegonaInstancia`, `TestAjudaCLI`, `TestUnSolPCVigilaIAprovaCopia`, `TestCarpetesSeguretat`, `TestConnexioMCPSenseSecrets` |
| passed | Chromium 1440 i 390 px: assistent, selector, proposta, «Fet: còpia aplicada», sense errors JS ni desbordament horitzontal |
