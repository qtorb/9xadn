# Verificació · Protocol de Brots `.9x` (PR 2): domini pur del cicle biològic (`brot/`)

- **Base:** `main` (`22d33de`). Branca `feat/brot-cicle-biologic`. `main` congelada per `beta-rc2`: la PR no s'hi fusiona fins després.
- **Plataforma:** Linux amd64. Go 1.27.3. Node v24.22.3.
- **Dades:** colònies, nodes i subgrafs sintètics en memòria. Cap xarxa, cap fitxer real, cap token. Els «secrets» de prova són URLs sintètiques amb credencials incrustades i una capçalera PEM sintètica.
- **Canvis:** `brot/` (nou: `types.go`, `cicle.go`, `ports.go`, `brot_test.go`), `arch_test.go` (`brot` registrat com a domini que només pot importar `perimetre`) i aquest document. `go.mod` i `go.sum` intactes. No toca `adapter/ninex/`, `colonia/` ni `cmd/`.

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l brot arch_test.go` | Cap fitxer |
| passed | `go vet ./...` | Sense avisos (`exit_code: 0`) |
| passed | `GOOS=js GOARCH=wasm go vet ./cmd/web ./cmd/xen-navegador/...` | Sense avisos (`exit_code: 0`) |
| passed | `go test -race . ./brot ./perimetre` | `ok` als 3 paquets; `TestArchitecture` `PASS` |
| passed | `pkgs=$(go list ./... \| grep -v '/lab/graph$'); go test -race $pkgs` | 46 paquets `ok`, 7 sense proves, 0 fallades (`exit_code: 0`) |
| passed | `go test ./brot -run '^$' -fuzz FuzzDescodificaBlocs -fuzztime 5s` | 499.848 execucions, 0 fallades |
| passed | Cicle complet: nínxol, germinació, quarantena, aprovació d'un toc, activació, pol·linització entre 2 nodes, apoptosi per TTL i fre global | `TestCicleBiologicComplet` |
| passed | Contenció: comodí/tercer, fora del perímetre, destí revocat, profunditat, bateria, TTL fora de 1..14, secrets al propòsit, subgraf i intents, aturada global | `TestGerminaContencio` |
| passed | Pressupost del fill mai més permissiu que el del pare | `TestGerminaPressupostFillRetallat` |
| passed | Activació caducada, amb un altre propietari o amb la colònia aturada | `TestActivaCaducatAturatIPropietari` |
| passed | Descodificació estricta: bloc o camp desconegut, dades sobrants, forma no canònica, secret, TTL manipulat, estat inventat; codificar amb secret | `TestDescodificaEstricta` |
| passed | Deltes: secret, altre propietari, altre brot, node d'origen no personal, cadena alterada, prefix, cadena divergent | `TestDeltaRebutja` |
| not_run | Empaquetat real amb les ranures `node_x25519`/`signatura_ed25519` (PR 1, #248) i bústia/notificador (PR 3) | Pendent de fusionar #248 i de la PR 3 |
| not_run | Integració amb `colonia/` (#187) i `cmd/xen-casa` (#211) | Després de rc2 |
