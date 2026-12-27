# Verificació — Notes dels organismes que no són l'inicial, entre dos ordinadors

- Branca: `claude/sync-notes-organismes-*` (des de `984668a`; `versioApp` es manté a `0.04.2`)
- Data: 27/12/2026 · Plataforma: Linux amd64, Go 1.27.5

| Estat | Ordre o prova | Evidència |
|---|---|---|
| failed | `TestNotesDOrganismeArribenEnTotsDosSentits` amb el codi de `984668a` | les notes noves, editades i esborrades a A no arriben a B |
| passed | la mateixa prova amb el canvi | noves, editades, esborrades i tornades a crear arriben en tots dos sentits |
| passed | `TestFusionaOrganismesNotaPerNota` | commutativa i idempotent, no toca les entrades, la làpida guanya i les notes d'un organisme esborrat no tornen si es torna a crear |
| passed | `go vet` i `go test -race -count=1` de `cmd/xen-node`, `perimetre` i `adapter/bustia` | ok |
| passed | `go test . -run TestArchitecture` | ok |
| passed | `GOOS=windows GOARCH=amd64 go build ./cmd/xen-node` | compila |
| not_run | Dos ordinadors reals sincronitzats | fet amb dos nodes de prova a la mateixa màquina |
