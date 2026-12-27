# Verificació — Nota protegida entre dos ordinadors sincronitzats

- Branca: `claude/nota-protegida-sync-*` (des de `984668a`; `versioApp` es manté a `0.04.2`)
- Data: 27/12/2026 · Plataforma: Linux amd64, Go 1.27.5

| Estat | Ordre o prova | Evidència |
|---|---|---|
| failed | `TestNotaProtegidaEntreDosOrdinadors` amb la norma d'abans | editada a A, B es queda amb «v1» |
| passed | la mateixa prova amb la norma nova, organisme inicial i un altre | el canvi de la persona arriba en tots dos sentits i la versió anterior queda una sola vegada a l'historial de l'organisme de la nota |
| passed | un assistent (també amb `agent: "huma"`) contra la nota protegida | `nomes_lectura`; la versió sense protecció d'un altre ordinador tampoc no la substitueix |
| passed | `TestVersioDelPropietari` | rebutja sense protecció, d'una IA, sense autor, igual d'antiga, més antiga i hora no vàlida |
| passed | `TestNotaProtegidaNoEsTocaSenseHistorialNiAmbFutur` | sense poder guardar la versió anterior, o amb hora futura, la nota no es toca |
| passed | Treure la condició de protecció o la d'autor | les proves fallen, com han de fer |
| passed | `go vet ./cmd/xen-node` i `go test -race -count=1 ./cmd/xen-node ./perimetre` | ok |
| passed | `go test . -run TestArchitecture` | ok |
| passed | `GOOS=windows GOARCH=amd64 go build ./cmd/xen-node` | compila |
| failed | A `984668a`, organisme que no és l'inicial: nota normal editada o creada a A | no arriba a B; error previ i independent, no corregit aquí |
| not_run | Dos ordinadors reals sincronitzats | fet amb dos nodes de prova a la mateixa màquina |
