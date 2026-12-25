# Verificació — xen-node: frontera per projecte, «Reconsidera si…» i «Per què ha tornat a passar?»

- Branca: `feat-projectes-reconsidera-diagnostic` (des de `a12ca3f`, v0.02.8)
- Data: 25/12/2026 · Plataforma: Linux (box), Google Chrome headless per al panell

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `go test ./...` | tots els paquets ok |
| passed | `go test -race -count=1 ./cmd/xen-node/... ./adapter/mcp/...` | ok |
| passed | `go test . -run TestArchitecture` | ok (tot dins `go test ./...`) |
| passed | `go vet ./...`, `GOOS=windows go vet ./cmd/xen-node`, `GOOS=darwin go vet ./cmd/xen-node` | sense avisos |
| passed | `node --check cmd/xen-node/panell/panell.js` | ok |
| passed | `GOOS/GOARCH` windows/amd64, darwin/arm64, linux/amd64 `go build ./cmd/xen-node` | compilen |
| passed | `TestProjecteDeEntrada` | projecte del criteri estructurat (majúscules, espais, CRLF), camp `projecte` desat, notes lliures sense projecte, filtre `-` |
| passed | `TestMemoriaLlegeixFiltreProjecte` | sense filtre es tornen totes les entrades (compatible); amb `projecte` només les d'aquell projecte, també combinat amb `cerca`; cap nota d'un altre projecte; valors no vàlids refusats; el projecte es conserva en actualitzar i en sincronitzar; `memoria.json` antic sense el camp es llegeix igual |
| passed | `TestDescartesReconsideraSi` | rebuig amb i sense `reconsiderar_si`, text normalitzat, `descartes.json` 0600, condició > 300 caràcters o amb salt de línia refusada, condició en aprovar refusada, camp desconegut refusat, origen extern / sense Origin / Host estrany refusats, esborrar-ne un i buidar |
| passed | `TestDescartesFitxerNoSegur` | fitxer massa gran, camp desconegut i enllaç simbòlic refusats; no s'escriu a través de l'enllaç |
| passed | `TestDiagnosticContextDoctor` | els 5 resultats: `criteri_no_desat`, `sense_lectura_mcp`, `versio_antiga`, `possible_conflicte`, `llegit_vigent`; Grok Build; paràmetres no vàlids 400; Host/origen estranys 403 |
| passed | `TestPanellProjectesDescartesDiagnosticJS` | textos EN/CA/ES presents, `#f-descartes`, zero `innerHTML`/`outerHTML`/`insertAdjacentHTML`/`eval(`, cap «Cursor» visible |
| passed | Panell real amb Chrome headless (EN, CA, ES) | filtre de projecte (All/Tots/Todos, projectes detectats, No project/Sense projecte/Sin proyecto), llista filtrada, «+ New rule» amb el projecte preemplenat, Markdown copiat amb «· Project: Tramuntana» i només les regles filtrades, diagnòstic per a Grok Build i Claude Desktop, rebuig amb «Reconsider if… (optional)» confirmat amb Retorn, descart desat i mostrat; cap error de JavaScript |
| not_run | Prova manual a Windows/macOS amb Claude Desktop i Grok Build reals | pendent de les proves al PC |

Notes:
- El filtre `projecte` de `9x_memoria_llegeix` és voluntari: si un assistent no el dona, continua llegint totes les notes, com fins ara. No és un control d'accés.
- El diagnòstic només fa servir l'última lectura registrada de cada assistent (`mcp-activitat.json`), que no distingeix projectes: una lectura filtrada d'un altre projecte també compta com a lectura.
- En aquesta branca, «+ Nou criteri» i «Copia resum en Markdown» de la v0.02.8 s'havien afegit a l'antic `pintaMemoria`, que el quadern nou (`pintaMemoriaNova`) substitueix; ara es mostren al quadern visible, juntament amb la vista estructurada dels criteris.
