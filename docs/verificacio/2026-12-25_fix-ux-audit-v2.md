# Verificació — xen-node: auditoria UX/UI v2 (i18n, focus, rebuig en 1 clic, poda del dia 1)

- Branca: `fix-ux-audit-v2` (des de `bdf867d`, v0.02.10)
- Data: 25/12/2026 · Plataforma: Linux (box), Google Chrome headless per al panell

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `go test ./...` | tots els paquets ok |
| passed | `go test -race -count=1 ./cmd/xen-node/... ./adapter/mcp/...` | ok |
| passed | `go test . -run TestArchitecture` | ok |
| passed | `go vet ./...` | sense avisos |
| passed | `node --check cmd/xen-node/panell/panell.js` | ok |
| passed | windows/amd64, darwin/arm64, darwin/amd64, linux/amd64 `go build ./cmd/xen-node` | compilen |
| passed | i18n EN/ES, totes les pestanyes (Inici amb proposta pendent, formulari de condició, Memòria amb menú ⋯, Assistents, Activitat, Configuració amb detalls oberts) | cap text visible coincideix amb una cadena catalana dels diccionaris; `<title>` = «9xADN · my computer» / «9xADN · mi ordenador»; avís després de rebutjar amb condició en anglès; «Ús local» i confirmació de reinici traduïts; descartes «claude proposes … on …» / «claude propone … sobre …» |
| passed | Focus amb teclat amb aprovació pendent (`body.estat-espera`) | Approve: outline 3px solid rgb(15,118,110); Reject: 3px solid rgb(153,27,27) |
| passed | Rebuig en 1 clic | un clic a Reject treu la targeta sense obrir cap formulari; «Reject with condition…» obre «Reconsider if… (optional)» |
| passed | Capçalera de Memòria | «+ New rule», «Copy Markdown summary», «⋯» (dins: + New note, Why did this happen again?, Copy assistant instruction); Escape i clic fora tanquen el menú |
| passed | Filtre per projecte | amagat amb un sol projecte o només notes sense projecte; visible amb 2 projectes o 1 projecte + notes sense projecte |
| passed | Comparador Abans / Ara | per defecte només camps canviats + «Show all fields» / «Mostrar todos los campos» / «Mostra tots els camps» |
| passed | Mides | `.pastilla`, botons, pestanyes, píndoles de projecte, idioma i «⋯»: 44 px |
| passed | 1024×700 | `.hub-centre` 160 px, sense desplaçament horitzontal |
| not_run | Prova manual a Windows/macOS | pendent de les proves al PC |
