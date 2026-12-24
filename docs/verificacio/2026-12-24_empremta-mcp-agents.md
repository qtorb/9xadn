# Verificació: Protocol de Brots .9x (PR 9), cabina única de l'Empremta (porta MCP + auditoria d'agents Git)

Data: 24/12/2026. Branca `feat/empremta-mcp-agents`, creada des de `origin/main` (`6be7bcf`, amb les PR #254 i #255 fusionades).

## Què s'ha fet

- **Estat de la porta MCP a `/api/estat` i a `xen-node estat`** (`cmd/xen-node/agents.go`, `estat.go`):
  - Nou camp `mcp` (només si el node té `mcp-porta.json`, `leases.json` o `memoria.json`): `propostes_pendents` i `propostes_recents` (agent, acció, recurs, resum, creada i estat), `leases_actius` (recurs, agent, propòsit, caduca; **mai el token**), `memoria_entrades` i `memoria_recent` (només clau, autor i data; **mai el valor**).
  - Cada aprovació pendent que ve d'una proposta MCP porta el detall a `aprovacions_pendents[].mcp`, també un cop aprovada. Cap camp existent no canvia.
  - Els leases caducats es descarten en llegir (sense escriure). Claus, recursos, propòsits, accions o resums que semblin contenir un secret (`perimetre.ConteSecret` / `ClauSensible`) es mostren com `[amagat]`. Un fitxer MCP il·legible es mostra buit i no trenca el panell.
- **Panell Empremta** (`cmd/xen-node/panell/`):
  - **Propostes MCP pendents** dins **Acció ara** (Gràfic) i **Pendents del teu sí** (Fitxes): «L'agent `claude` proposa `obrir_pr` sobre `qtorb/9xadn`», el resum de l'agent, i **Aprova** / **Denega** amb el `POST /api/aprova` existent. La frase principal diu «L'agent claude espera el teu sí.» i la proposta surt com a element negre a l'empremta.
  - Un cop aprovada, es diu «Proposta aprovada» (no «falta Pols ara», perquè l'acció la fa l'agent quan consulta `9x_accio_estat`).
  - **Leases d'intents actius** com a elements al voltant de l'empremta («Lease: grok · panell.js», dins del límit de 5, amb prioritat per als pendents i les col·lisions) i, a Fitxes, la targeta **Agents i leases actius** (qui té reservat què, fins quan, memòria compartida i últimes propostes).
  - DOM 100 % segur (`createElement`/`textContent`/`createElementNS`), cap dependència externa, cap estil en línia.
- **Nou `adapter/agents/`** (només biblioteca estàndard + `perimetre`; `go.mod`/`go.sum` intactes):
  - Només lectura: executa `git rev-parse`, `git symbolic-ref` i `git log` amb `--no-optional-locks`, sense paginador, `core.fsmonitor=false`, `core.hooksPath` a `os.DevNull`, sense verificar signatures, sense ajudants de credencials i `protocol.ext.allow=never`; sense shell. No llegeix ni torna continguts de fitxers.
  - Finestra: els últims 20 commits dels últims 7 dies; branca activa; fitxers modificats per commit.
  - Classificació determinista per autor/correu, trailers `Co-Authored-By`, `Generated-By`, `Assisted-By`, `Agent:` i, si no hi ha cap marca, prefix de la branca (`claude/…`): `claude`, `cursor`, `codex`, `grok`, `copilot` o `huma`.
  - **Col·lisions**: fitxers tocats per 2 o més agents diferents a la finestra, creuats amb els leases MCP actius (si un lease és sobre el mateix fitxer, es diu quin agent el té).
  - Assumptes de commit amb secret o nom sensible → `[amagat: l'assumpte sembla contenir un secret]`.
- **`xen-node audita --casa D --repo DIR [--treu]`** i **`POST /api/audita`** (només loopback, mateixes proteccions de Host/Origin/Sec-Fetch-Site/JSON i cos estricte que `/api/vigila`). Desa `audita.json` (0600, escriptura atòmica) amb fins a 10 repositoris; exigeix un repositori Git local amb arbre de treball i refusa que contingui o sigui dins la carpeta privada del node. L'estat porta `auditoria` (per repositori: branca, commits, activitat per agent, col·lisions i els 10 últims commits) i el panell la targeta **Auditoria d'agents**, amb les col·lisions en negre, barres d'activitat per agent i formularis per afegir o treure repositoris sense terminal.
- `arch_test.go`: `adapter/agents` a la llista de paquets obligatoris (no importa xarxa). `security/camins-sensibles.txt`: `adapter/agents/`.

## Límits coneguts

- La classificació per prefix de branca fa servir la branca activa del repositori, no la branca on es va fer cada commit.
- L'auditoria mira `HEAD` del repositori (la branca activa), no totes les branques.
- Cal `git` instal·lat; si no hi és, el repositori es mostra com a no llegible.
- L'empremta mostra com a màxim 5 elements al voltant del node; la resta de leases i col·lisions surten a Fitxes.
- Aprovar una proposta MCP només dona el sí: `xen-node` no executa l'acció (igual que a la PR 8).

## Evidència

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `node --check cmd/xen-node/panell/panell.js` | Sense errors |
| passed | `gofmt -l .` | Cap fitxer |
| passed | `go vet ./...` | Sense avisos |
| passed | `GOOS=js GOARCH=wasm go vet ./cmd/web ./cmd/xen-navegador/...` | Sense avisos |
| passed | `GOOS=windows go vet ./cmd/xen-node ./adapter/agents ./adapter/mcp ./adapter/fitxers` i `GOOS=windows go test -c` (`cmd/xen-node`, `adapter/agents`) | Sense avisos |
| passed | `go test . -run TestArchitecture` | `ok` |
| passed | `go test -race` (52 paquets, sense `lab/graph`) | Tots `ok` |
| passed | Classificació d'agents (autor, coautor, prefix de branca, paraula sencera) | `TestClassifica` |
| passed | Claude + Grok al mateix fitxer → col·lisió, creuada amb lease; repositori intacte (empremta SHA-256 de tot l'arbre, `.git` inclòs); secret a l'assumpte amagat | `TestAuditaColisio` |
| passed | Repositori net → 0 col·lisions; finestra de 7 dies i màxim 20 commits | `TestAuditaNet`, `TestAuditaFinestra` |
| passed | Carpeta no Git, relativa o inexistent refusada; repositori buit acceptat | `TestNoRepo` |
| passed | Proposta MCP i lease a `/api/estat`, detall a l'aprovació pendent, sense token ni valors de memòria ni claus privades; aprovació des del panell | `TestPanellMCPAgents` |
| passed | `xen-node audita`: afegeix, idempotent, `audita.json` 0600, refusa no-Git / carpeta privada / pare / relativa, treu | `TestAuditaCLI` |
| passed | `POST /api/audita`: afegeix, treu, Host/Origin/Sec-Fetch-Site/tipus estranys, cossos incorrectes, no-Git i carpeta privada | `TestPanellAudita` |
| passed | Captures a Chromium (1440, 390 i 360 px), Gràfic i Fitxes, amb proposta MCP pendent, 2 leases, col·lisió Claude+Grok; flux Aprova → «Proposta aprovada»; cap desplaçament horitzontal ni error de JS | revisió visual |
| revisió | `xen-gate revisio` local | Toca 11 camins sensibles: cal `seguretat-revisada` (no posada) |
