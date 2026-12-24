# Verificació: Protocol de Brots .9x (PR 8), porta MCP local de `xen-node`

Data: 23/12/2026. Branca `feat/xen-node-mcp`, creada des de `origin/main` (`4f3001e`, amb la PR #253 fusionada).

## Què s'ha fet

- `adapter/mcp/` (nou adaptador, només biblioteca estàndard, cap paquet del projecte):
  - Servidor MCP mínim sobre JSON-RPC 2.0: `initialize` (respon `2025-03-26`, o `2024-11-05` si el client la demana), `notifications/initialized` i la resta de notificacions (sense resposta), `ping`, `tools/list` i `tools/call`. Les eines les dona una interfície `Handler` (`Tools`, `Call`), de manera que l'adaptador no coneix el node.
  - **stdio** (`ServeStdio`): un missatge JSON-RPC per línia; a la sortida només hi van respostes JSON-RPC (els registres van a stderr). Línia màxima 256 KiB. És el transport de Claude Desktop, Claude Code, Cursor i Codex.
  - **HTTP loopback** (`Escolta` + `ServeHTTP`): `POST /mcp`. Refusa qualsevol adreça que no sigui `127.0.0.1`, `localhost` o `[::1]`; refusa un `Host` que no sigui loopback amb el port del servidor (DNS rebinding), un `Origin` que no sigui `http://` loopback, `Sec-Fetch-Site` diferent de `same-origin`/`none` i una connexió que no vingui de loopback; exigeix `Content-Type: application/json` i limita el cos a 256 KiB. Les notificacions reben `202`.
- `cmd/xen-node/mcp.go` i la subordre `xen-node mcp --casa D [--bustia B] [--addr 127.0.0.1:8792]` (a `main.go` només s'hi afegeix el `case` i la línia d'ús). Sense `--addr`, stdio; amb `--addr`, HTTP loopback.
  - Estat local a la carpeta privada del node, 0600, escriptura atòmica (temporal + rename, sense seguir enllaços), protegit per un mutex i pel pany entre processos del node:
    - `memoria.json`: memòria compartida entre agents i sessions (`clau`, `valor`, `autor`, `actualitzat`, `versio`, `sha256`).
    - `leases.json`: leases d'intents estil ARTEX (`recurs`, `agent`, `proposit`, `reclamat`, `caduca`, `token`). TTL per defecte 30 min, retallat a 1–120 min. Els caducats es treuen en llegir o reclamar.
    - `mcp-porta.json`: detall local de les propostes (agent, acció, recurs, resum), perquè el propietari sàpiga què s'ha proposat.
  - **7 eines**: `9x_estat`, `9x_memoria_llegeix`, `9x_memoria_desa`, `9x_intent_reclama`, `9x_intent_allibera`, `9x_accio_proposa`, `9x_accio_estat`.
  - `9x_memoria_desa` refusa secrets a la clau o al valor (`perimetre.ConteSecret`, `perimetre.ClauSensible`) abans de desar res, i afegeix una entrada d'auditoria a la cadena SHA-256 de la colònia (mateix càlcul de hash que `perimetre`; la cadena segueix verificada).
  - `9x_accio_proposa` crida `perimetre.Avalua` amb `TipusExecuta` i el node com a destí: obre una sol·licitud `apr-…` real, registrada a la cadena, que surt a `xen-node estat`, `xen-node aprova` i el panell. Cap eina no aprova: només el propietari.
  - **Atura tot**: abans de cada escriptura de memòria, reclam o alliberament de lease i proposta, es torna a llegir l'estat de la colònia i les ordres de congelació signades de la bústia. Si està aturat, es torna `aturat_pel_propietari` sense modificar res. `9x_accio_estat` també ho informa.
- `arch_test.go`: `adapter/mcp` a la llista de paquets obligatoris i a la llista de paquets que poden importar `net` (només loopback). `security/camins-sensibles.txt`: `adapter/mcp/`.

## Límits coneguts

- Sense `--bustia` no es pot comprovar **Atura tot** ni obrir aprovacions: les lectures funcionen, però tota escriptura, lease o proposta es refusa amb `cal_bustia` (tancat per defecte).
- Les propostes MCP surten a la llista d'aprovacions pendents amb el tipus `executa` i el cuc `mcp:<agent>`; el detall (acció, recurs, resum) es desa a `mcp-porta.json` i el torna `9x_accio_estat`, però el panell encara no el mostra (la PR 7 toca el panell; es pot afegir després).
- Aprovar una proposta MCP només la marca com a aprovada: `xen-node` no executa l'acció proposada; l'agent la pot executar un cop `9x_accio_estat` diu `aprovada`.
- L'entrada d'auditoria de la memòria es calcula a `cmd/xen-node` amb el mateix format que `perimetre` perquè el domini no exposa un registre lliure; la prova comprova que la cadena queda verificada.
- HTTP no implementa sessions ni fluxos SSE del transport *Streamable HTTP*; respon cada petició amb un sol JSON.

## Evidència

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l .` | Cap fitxer |
| passed | `go vet ./...` | Sense avisos |
| passed | `GOOS=js GOARCH=wasm go vet ./cmd/web ./cmd/xen-navegador/...` | Sense avisos |
| passed | `GOOS=windows go vet ./cmd/xen-node ./adapter/mcp` i `GOOS=windows go test -c` | Sense avisos |
| passed | `go test . -run TestArchitecture` | `ok` |
| passed | `go test -race` (sense `lab/graph`) | Tots `ok` |
| passed | Handshake stdio, notificacions, errors JSON-RPC, missatge gran | `TestStdioHandshake`, `TestStdioVersioPerDefecteIMissatgeGran` |
| passed | HTTP: loopback acceptat, adreces no loopback refusades, Host/Origin/Sec-Fetch-Site estranys, tipus, mida, concurrència | `TestHTTPLoopback`, `TestHTTPConcurrent` |
| passed | Memòria: versions, prefix, cerca, 0600, secrets refusats sense persistir, cadena verificada, cap clau privada | `TestMCPEines` |
| passed | Leases: claude → conflicte grok → renovació claude → alliberament → grok; caducitat; token no exposat | `TestMCPLeases` |
| passed | Proposa → pendent a `estat` → `aprova` → `aprovada`; denegació; secrets | `TestMCPAccionsIAturada` |
| passed | Atura tot bloqueja memòria, leases, propostes i estat d'acció sense modificar res; reprendre ho torna a permetre | `TestMCPAccionsIAturada` |
| passed | Sense bústia, escriptures refusades; ordre d'aturada remota encara no aplicada vista per la porta | `TestMCPSenseBustiaIOrdreRemota` |
| passed | 16 agents concurrents: un sol lease concedit, 16 entrades de memòria, cadena verificada | `TestMCPConcurrencia` |
| passed | CLI stdio i CLI HTTP loopback; `--addr 0.0.0.0` refusat | `TestMCPStdioCLI`, `TestMCPHTTPCLI` |
