# Verificació — xen-node v0.04.1: mètriques d'ús anònimes (opt-out)

- Branca: `feat/anonymous-umami-telemetry` (des de `3b5d92c`, v0.04.0)
- Data: 26/12/2026 · Plataforma: Linux (box), Google Chrome headless per al panell

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `go test -race -count=1` (tots els paquets menys `lab/graph` i `cmd/xen-run`, com el job `verify`) | tots ok |
| passed | `go test . -run TestArchitecture` | ok (s'afegeix `adapter/telemetria` a la llista de paquets que poden importar xarxa) |
| passed | `go vet ./...` | sense avisos |
| passed | windows/amd64, darwin/amd64, linux/amd64 `go build ./cmd/xen-node`; `GOOS=windows` i `GOOS=darwin` `go vet` | compilen |
| passed | `adapter/telemetria`: per defecte activa (opt-out), payload Umami (`type: event`, website, hostname `app.9xadn.com`, `/app/<event>`), User-Agent `9xADN/0.04.1 (…)`, desactivar persisteix i atura l'enviament, 0600, `DO_NOT_TRACK=1`, `XEN_TELEMETRIA=0/false`, enllaç simbòlic rebutjat (Lstat, lectura i escriptura), preferència malmesa desactiva, sanejament (mai noms, rutes ni text lliure), servidor caigut o lent no bloqueja, producció no envia durant les proves | ok, contra `httptest.Server` local |
| passed | `cmd/xen-node` `TestTelemetria*`: API GET/POST, CSRF/Origin/Host/Sec-Fetch-Site/Content-Type, enllaç simbòlic a l'API, esdeveniments de creació i exportació sense dades privades, bloqueig per entorn, servidor caigut no bloqueja, normalització d'assistent, interruptor al panell | ok |
| passed | Panell al navegador (EN/CA/ES, 1280 i 390 px): interruptor al peu, 1 clic apaga, persisteix després de recarregar; sense desplaçament horitzontal | ok |
| not_run | Prova manual a Windows/macOS | pendent |
| not_run | Recepció real a Umami Cloud des del binari | no s'ha enviat cap esdeveniment real durant les proves |
