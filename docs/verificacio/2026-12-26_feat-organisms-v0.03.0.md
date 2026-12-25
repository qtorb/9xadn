# Verificació — xen-node v0.03.0: creador i gestor d'organismes digitals (.9x)

- Branca: `feat/organisms-v0.03.0` (des de `6a78382`, v0.02.11)
- Data: 26/12/2026 · Plataforma: Linux (box), Google Chrome headless per al panell

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `go test -race -count=1` (tots els paquets menys `lab/graph` i `cmd/xen-run`, com el job `verify`) | tots ok |
| passed | `go test -race -count=1 ./cmd/xen-run` i `go test -race -count=1 -skip '^TestTwins$' ./lab/graph` (com `run-race` i `lab-race`) | ok |
| passed | `go test . -run TestArchitecture` | ok |
| passed | `go vet ./...` | sense avisos |
| passed | windows/amd64, darwin/arm64, linux/amd64 `go build ./cmd/xen-node` | compilen |
| passed | `TestOrganismes*` (sembra `multi-llm-context`, memòria antiga intacta, memòria separada per organisme, estats, esborrat, slugs i rutes, registre enllaçat, registre malmès o > 256 KiB, 0600, exportació/importació de plantilles, secrets, esquemes invàlids, > 64 KiB, col·lisió d'identificadors, CSRF/origen/tipus, regles humanes només des del panell, MCP pausat/hibernat) | ok |
| passed | Panell al navegador (EN/ES/CA, 1280, 1100 i 390 px) | barra d'organisme, diàleg Organismes, creació des de plantilla, regla humana, exportació `project-guardian.9x-template.json`, pausa i importació; sense desplaçament horitzontal; controls ≥ 44 px; cap error de JS |
| not_run | Prova manual a Windows/macOS amb Claude Desktop i Grok Build | pendent de les proves al PC |
