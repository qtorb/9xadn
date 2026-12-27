# Verificació — «Amaga els imports» tapa l'import sencer

- Branca: `claude/amaga-imports-*` (des de `dc88c06`; `versioApp` es manté a `0.04.2`)
- Data: 27/12/2026 · Plataforma: Linux amd64, Go 1.27.5

| Estat | Ordre o prova | Evidència |
|---|---|---|
| failed | `TestAmagaImportsSencers` amb el codi de `dc88c06` | es veuen sencers `12.400 euros`, `12.400 €` amb espai dur o fi i `15 k€`; de `12 400 €` es veu «12» |
| passed | la mateixa prova amb el canvi | els casos queden tapats sencers i els textos sense import no canvien |
| passed | `go vet ./cmd/xen-node` i `go test -race -count=1 ./cmd/xen-node` | ok |
| passed | `go test . -run TestArchitecture` | ok |
| passed | `GOOS=windows GOARCH=amd64 go build ./cmd/xen-node` | compila |
| passed | Expressió d'abans contra la nova, 400.000 textos generats | en 18, l'expressió d'abans tapava un número posterior a un import (`2M£ 12`) que ara es veu; mirats 12 dels 18, cap no destapa un import |
| passed | Motor contra l'expressió proposada per a `acces.js`, 150.000 textos generats | cap diferència |
| passed | Pitjor cas al motor, notes de 16.000 caràcters | menys de 15 ms |
| not_run | Prova a Windows amb Claude Desktop i Grok Build | la fa l'Albert al seu ordinador |
