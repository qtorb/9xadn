# Verificació — el registre anota cada lectura un sol cop

- Branca: `claude/registre-lectures-*` (des de `dc88c06`; `versioApp` es manté a `0.04.2`)
- Data: 27/12/2026 · Plataforma: Linux amd64, Go 1.27.5

| Estat | Ordre o prova | Evidència |
|---|---|---|
| failed | `TestLecturesNoFanForaLesDecisions` amb el codi de `dc88c06` | les lectures fan fora la decisió de desar |
| passed | la mateixa prova amb el canvi | 310 lectures, una entrada, i la decisió hi continua |
| passed | `go vet ./cmd/xen-node` i `go test -race -count=1 ./cmd/xen-node` | ok |
| passed | `go test . -run TestArchitecture` | ok |
| passed | `GOOS=windows GOARCH=amd64 go build ./cmd/xen-node` | compila |
| not_run | Prova a Windows amb Claude Desktop i Grok Build | la fa l'Albert al seu ordinador |
