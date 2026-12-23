# Verificació · B1 · El motor d'una plaça no arrenca sense `--client`

23/12/2026 · branca `claude/b1-motor-client` (surt de `main`) · Linux, Go 1.26.12. Ho demana el CTO a la revisió de la PR 172; bloqueja obrir les altes.

Què canvia: `xen-motor serveix` sense `--xen` (el motor d'una plaça) i sense `--client` és un error d'ús (sortida 2) i no obre cap socket. El motor d'un Xen amb nom (`--xen`), com el del Xen #1, continua arrencant sense `--client` amb l'avís d'abans. No hi ha cap decisió nova del Builder.

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l cmd/xen-motor`, `go vet ./cmd/xen-motor` | Nets |
| passed | `go test -race -count=1 . ./cmd/xen-motor` | `ok` |
| passed | Plaça sense `--client`: sortida 2, missatge i cap socket | `TestRunPlace` |
| passed | Plaça amb `--client`: arrenca buida i respon | `TestRunPlace`. En aquest contenidor les proves corren com a root, que no pot ser client: el client és un altre usuari i la resposta comprovada és `forbidden`. Al CI, amb un usuari normal, es comprova `sense_organisme` |
| passed | El motor amb `--xen` i sense `--client` arrenca com abans | `TestPeer` i les proves d'abans, sense canvis |
| passed | Mutacions: treure la comprovació, i exigir-la també amb `--xen` | Totes dues fan fallar alguna prova |
| passed | La unitat del Xen #1 (`deploy/e21/`) crida el motor amb `--xen`: no l'afecta | Llegit; no s'ha tocat |
| not_run | Amb `systemd` de veritat | És part de B9, a la màquina virtual |
