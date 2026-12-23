# Verificació: Protocol de Brots .9x (PR 3), adaptadors

Data: 23/12/2026. Branca `feat/brot-adaptadors`, apilada sobre #248 (PR 1, `adapter/ninex` ranures de node i signatura) i #249 (PR 2, domini `brot/`). No es toca `main` (congelada per `beta-rc2`).

## Què s'ha fet

- `adapter/ninex/brot.go`: `EmpaquetadorBrots` implementa `brot.Empaquetador`; `SegellaBrot`, `ObreBrot` i `ObreBrotAmbFrase` segellen per a la clau X25519 del node destí (amb ranura `frase` opcional de reserva) i signen amb Ed25519. En obrir, la signatura es comprova **abans** de desxifrar, i els blocs es descodifiquen amb `brot.DescodificaBlocs`. Els errors són sentinelles fixos.
- `adapter/bustia/`: `brot.BustiaBrots` i `perimetre.MagatzemEstat` sobre una carpeta local o sincronitzada. Tot accés passa per `os.Root`; els identificadors es validen i es desen pel seu SHA-256; els fitxers es nomenen pel SHA-256 del contingut (idempotent, i un fitxer parcial o alterat es descarta); escriptura atòmica (temporal a la mateixa carpeta, 0600, fsync, rename).
- `adapter/notifica/`: `perimetre.NotificadorAprovacio` per ntfy/webhook (només HTTPS, llevat de loopback explícit; llista blanca d'amfitrions; cap redirecció; temps màxim curt; `InspeccionaSecrets` abans d'enviar; botons aprova / denega / atura_tot) i `Registre` en memòria.
- `arch_test.go`: els adaptadors poden importar `perimetre` i `brot`; `adapter/notifica` s'afegeix als paquets que poden importar xarxa (cap `cmd/` el compon encara).
- `security/camins-sensibles.txt`: `adapter/bustia/` i `adapter/notifica/`.

## Evidència

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l adapter/ninex adapter/bustia adapter/notifica arch_test.go` | Cap fitxer |
| passed | `go vet ./...` | Sense avisos |
| passed | `GOOS=js GOARCH=wasm go vet ./cmd/web ./cmd/xen-navegador/...` | Sense avisos |
| passed | `node adapter/ninex/web/check.mjs` | `webcrypto vectors: passed (v2 written byte for byte, v2 and v1 opened)` |
| passed | `go test -v -race . ./adapter/ninex ./adapter/bustia ./adapter/notifica ./brot ./perimetre` | 52 proves `PASS`, inclosa `TestArchitecture` |
| passed | `pkgs=$(go list ./... \| grep -v '/lab/graph$'); go test -race $pkgs` | 48 paquets `ok` |
| passed | `go test ./adapter/ninex -run '^$' -fuzz FuzzObreBrot -fuzztime 8s` | 1.535.857 execucions, 0 fallades |
| passed | Brot segellat i signat, obert pel node i per la frase de reserva | `TestSegellaIObreBrot` |
| passed | Signatura d'un altre, absent o amb bits girats; la signatura es comprova abans que la clau del node | `TestSignaturaAbansDeDesxifrar` |
| passed | Errors sense frase ni contingut | `TestErrorsSenseSecrets` |
| passed | Camins: `..`, barres invertides, absoluts, controls, llargs; enllaços fora de l'arrel | `TestIdsNoValids`, `TestEnllacosFora` |
| passed | Fitxer parcial o alterat descartat; sobreescriptura atòmica amb lector concurrent; concurrència | `TestFitxerAlteratOParcial`, `TestSobreescripturaAtomica`, `TestConcurrencia` |
| passed | Viatge complet entre dos nodes (VPS → bústia → portàtil, quarantena, activació, delta, aturada global) | `TestDosNodes` |
| passed | Notificador: botons, HTTPS, llista blanca, redireccions, secrets, temps màxim | proves de `adapter/notifica` |
| not_run | Dimoni `cmd/xen-node` que compongui els adaptadors | PR 4 |
