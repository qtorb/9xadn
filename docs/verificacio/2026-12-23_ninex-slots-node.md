# Verificació · Protocol de Brots `.9x` (PR 1): ranures X25519 per node i signatura Ed25519 a `adapter/ninex`

- **Base:** `main` (`22d33de`). Branca `feat/ninex-slots-node`. `main` congelada per `beta-rc2`: la PR no s'hi fusiona fins després.
- **Plataforma:** Linux amd64. Go 1.27.3. Node v24.22.3.
- **Dades:** blocs i frases sintètics; claus X25519 i Ed25519 generades a cada prova amb `crypto/rand`. Cap xarxa, cap fitxer real, cap token.
- **Canvis:** `adapter/ninex/node.go` i `adapter/ninex/node_test.go` (nous). `ninex.go`, `ninex_test.go`, `testdata/` i `web/` intactes; `go.mod` i `go.sum` intactes (només biblioteca estàndard: `crypto/ecdh`, `crypto/hkdf`, `crypto/ed25519`).

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l adapter/ninex` | Cap fitxer |
| passed | `go vet ./...` | Sense avisos |
| passed | `GOOS=js GOARCH=wasm go vet ./cmd/web ./cmd/xen-navegador/...` | Sense avisos |
| passed | `node adapter/ninex/web/check.mjs` | `webcrypto vectors: passed (v2 written byte for byte, v2 and v1 opened)` |
| passed | `go test -v -race . ./adapter/ninex` | `TestArchitecture`, `TestVectors`, `TestUnknownSlotKept` i les proves noves `PASS` |
| passed | `pkgs=$(go list ./... \| grep -v '/lab/graph$'); go test -race $pkgs` | 45 paquets `ok` (`exit_code: 0`) |
| passed | `go test ./adapter/ninex -run '^$' -fuzz FuzzOpen -fuzztime 5s` | 501.739 execucions, 0 fallades |
| passed | `go test ./adapter/ninex -run '^$' -fuzz FuzzNodeAndSignature -fuzztime 5s` | 2.616 execucions, 0 fallades |
| passed | Brot només per a un node, i node + frase mestra (obert per totes dues vies) | `TestNodeOnly`, `TestNodeAndPassphrase` |
| passed | Brot per a tres nodes; un altre node no l'obre (`ErrLocked`) | `TestMultiNode` |
| passed | Claus de mida incorrecta, destinatari d'ordre baixa, límit de 16 ranures, `9X01` | `TestNodeLimitsAndKeys` |
| passed | Cada bit girat del fitxer, `eph` d'ordre baixa, base64 no estricte o de mida incorrecta, altre KDF, camp desconegut | `TestNodeTamperAndMalformed` |
| passed | Signatura: absència, altre signant, cada bit girat, signatura treta, dues signatures, altre algorisme; tornar a segellar invalida la signatura | `TestSignAndVerify` |
| passed | Fitxer amb ranura `frase`, dues ranures `node_x25519` i signatura obert al navegador (WebCrypto) amb la frase | `TestNodeSlotsInBrowser` |
| not_run | Integració amb `colonia/`, `perimetre/` i la bústia de brots | PR 2 i PR 3 del Protocol de Brots |
