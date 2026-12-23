# Verificació: Protocol de Brots .9x (PR 4), dimoni pull-first `cmd/xen-node` i panell local

Data: 23/12/2026. Branca `feat/xen-node-panell`, creada des de `feat/brot-adaptadors` (#250), apilada sobre #248 (PR 1), #249 (PR 2) i #250 (PR 3). No es toca `main` (congelada per `beta-rc2`).

## Què s'ha fet

- `cmd/xen-node/`: dimoni *pull-first* d'un node personal. Ordres:
  - `inicialitza`: genera les claus X25519 i Ed25519 del node, desades amb permisos 0600 a la carpeta del node i mai escrites al registre ni a la sortida; escriu `node.json` (node, propietari, classe, òrgans i claus **públiques**) i imprimeix les claus públiques en JSON per aparellar un altre node.
  - `aparella`: registra les claus públiques d'un altre node personal i, amb `--bustia`, l'autoritza al perímetre de la colònia (`AfegeixDesti`).
  - `germina`: executa `brot.Germina` sobre l'estat de la colònia de `adapter/bustia`; si queda pendent, desa la petició i envia l'avís remot amb `adapter/notifica` si està configurat (variables `XEN_NODE_NOTIFICA_*`); un cop aprovada, el pols (o un nou `germina`) segella i signa el brot amb `adapter/ninex` i el publica a la safata del node destí.
  - `pols [--cada 30s]`: un pols *pull-first* (o bucle fins a SIGINT/SIGTERM). Primer mira les ordres `atura_tot` signades per un node personal conegut i, si n'hi ha de noves, congela la colònia i els brots vius; després recull els brots adreçats al node, en verifica la signatura Ed25519 **abans** de desxifrar, els obre amb la clau X25519, comprova que l'origen declarat és qui signa, i aplica quarantena/activació (`brot.Activa`) i apoptosi per TTL (`brot.AvaluaApoptosi`); finalment absorbeix els deltes (`brot.FusionaDelta`) i desa l'estat local i el de la colònia de manera atòmica.
  - `aprova --decisio aprova|denega|atura_tot`: resol una aprovació o publica una ordre global `atura_tot` signada i segellada per a tots els nodes personals coneguts.
  - `repren`: aixeca l'aturada després de la confirmació del propietari i marca com a vistes les ordres d'aturada que ja hi ha a la bústia, perquè el pols següent no torni a congelar. Els brots aturats no es reactiven mai.
  - `delta` i `completa`: publiquen un delta només d'afegir d'un brot i marquen un brot actiu com a completat.
  - `estat`: resum de nodes, brots per estat, aprovacions pendents, estat d'aturada i integritat de la cadena SHA-256 (`perimetre.VerificaCadena`).
- `panell`: tauler web local en català, incrustat amb `//go:embed`. Només escolta a loopback (127.0.0.1, localhost o [::1]); comprova `Host` i `Origin` a cada petició com `cmd/xen-local`, i les mutacions només per POST amb `Origin` propi i `Content-Type: application/json`. Mostra l'estat de la colònia amb la insígnia de la cadena (`verificada`/`alterada`), el bàner d'aturada, els nodes i òrgans, els brots amb estat, llinatge i TTL, les aprovacions amb **Aprova**/**Denega**, i els botons **Atura tot**, **Reprèn** i **Fes un pols ara**. Cap resposta HTTP no conté claus privades.
- Escriptures concurrents (CLI, bucle i panell) serialitzades amb un fitxer de pany creat amb O_EXCL a la carpeta del node.
- `arch_test.go`: `cmd/xen-node` a la llista de paquets obligatoris i a la llista de paquets que poden importar xarxa.
- `security/camins-sensibles.txt`: `cmd/xen-node/`.

## Límits coneguts

- L'estat de la colònia és un sol fitxer compartit a la bústia (heretat de la PR 3): dos nodes que escriguin alhora poden perdre canvis de l'altre. El pany només protegeix processos del mateix node.
- Una ordre `atura_tot` es reconeix per la signatura d'un node personal conegut; no porta data, així que cada node recorda quines ha vist en reprendre.
- Els deltes i les ordres es segellen per a tots els nodes coneguts (fins a 13 destinataris per fitxer, límit de ranures del .9x).

## Evidència

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l cmd/xen-node arch_test.go` | Cap fitxer |
| passed | `go vet ./...` | Sense avisos |
| passed | `GOOS=js GOARCH=wasm go vet ./cmd/web ./cmd/xen-navegador/...` | Sense avisos |
| passed | `GOOS=windows go vet ./cmd/xen-node` | Sense avisos |
| passed | `go test -v -race . ./cmd/xen-node` | `TestArchitecture` i les 7 proves de `cmd/xen-node` en `PASS` |
| passed | `pkgs=$(go list ./... \| grep -v '/lab/graph$'); go test -race $pkgs` | 49 paquets `ok` |
| passed | Claus amb 0600 i cap clau privada a `node.json` ni a la sortida | `TestInicialitzaPermisosIAparellament` |
| passed | Flux CLI de dos nodes: inicialitza ×2, aparella, germina, aprova, pols, activació, delta absorbit, `atura_tot` global, reprèn, completa | `TestDosNodesCLI` |
| passed | Germinació amb `--aprovacio`, denegació, tercer fora del perímetre i secret al propòsit | `TestGerminaAmbAprovacioExplicitaIDenegacio` |
| passed | Brot alterat, brot signat per un node no aparellat i ordre d'aturada estranya descartats | `TestBrotIOrdreFalsificatsDescartats` |
| passed | Notificador: http sense TLS i amfitrió fora de la llista blanca no envien res | `TestNotificadorRemot` |
| passed | Panell: refusa adreces fora de loopback, `Host`/`Origin` estranys, POST sense Origin o sense JSON | `TestAdrecaLoopback`, `TestPanellSeguretatIFlux` |
| passed | Panell: GET `/` i `/api/estat` sense claus privades; POST `/api/pols`, `/api/aprova`, `/api/atura-tot` i `/api/repren` d'extrem a extrem | `TestPanellSeguretatIFlux` |
