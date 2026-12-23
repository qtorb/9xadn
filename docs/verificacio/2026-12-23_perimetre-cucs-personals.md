# Verificació · Domini pur `perimetre/` per a cucs personals autorreplicables (ARTEX + Latte)

- **Base:** `main` (`ea07fe8`). Branca `feat/perimetre-cucs-personals`.
- **Plataforma:** Linux amd64. Go 1.27.3.
- **Dades:** fixtures sintètics purs en memòria (cap xarxa, cap fitxer, cap token, cap lectura de GitHub).

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l perimetre arch_test.go` | Cap fitxer |
| passed | `go vet ./...` | Sense avisos |
| passed | `GOOS=js GOARCH=wasm go vet ./cmd/web ./cmd/xen-navegador/...` | Sense avisos |
| passed | `go test -v -race . ./perimetre` | `TestArchitecture`, `TestOnlyXenRunChangesSources` i 6 suites de `perimetre` `PASS` |
| passed | `pkgs=$(go list ./... \| grep -v '/lab/graph$'); go test -race $pkgs` | Tots els paquets del CI `ok` (`exit_code: 0`) |
| passed | `go test ./perimetre -run '^$' -fuzz FuzzNormalitzaDesti -fuzztime 3s` | 309.620 execucions, 0 fallades |
| passed | `go test ./perimetre -run '^$' -fuzz FuzzConteSecret -fuzztime 3s` | `PASS`, 0 fallades |
| passed | Contenció dura de perímetre i denegació de tercers | `TestPerimetreDuraDenegacioTercers` |
| passed | Aïllament de secrets (lliçó ARTEX) i zero filtració al registre | `TestAillamentSecretsARTEX` |
| passed | Doble graf coneixement + intents i refredament (lliçó ARTEX) | `TestDobleGrafConeixementIIntents` |
| passed | Porta d'aprovació remota d'un sol ús, antireplay i `atura_tot` (lliçó Latte) | `TestLatteAprovacioRemotaIAturadaEmergencia` |
| passed | Frens físics de bateria i sostres absoluts no superables | `TestFrensFisicsISostresAbsoluts` |
| passed | Caducitat d'aprovacions i detecció d'alteració a la cadena SHA-256 | `TestCaducitatAprovacioICadenaAlterada` |
| not_run | Integració amb adaptadors de notificació mòbil/Telegram i `.9x` | Pendent d'una PR posterior un cop aprovat el contracte del domini |
