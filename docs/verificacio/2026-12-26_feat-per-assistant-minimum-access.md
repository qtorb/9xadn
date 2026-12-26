# Verificació — accés mínim per assistent (`acces_assistents`)

- Branca: `feat/per-assistant-minimum-access` (des de `ebc9868`, v0.04.1; `versioApp` es manté a `0.04.1`)
- Data: 26/12/2026 · Plataforma: Linux (box)

## Què fa

- `governancaOrganisme.acces_assistents`: mapa opcional amb claus `claude-desktop`, `grok-build`, `other` i `*`. Cada política té `nivell_maxim` (`""`/`"tot"` o `"core"`), `projectes_permesos` (≤ 20, ≤ 120 bytes cadascun), `amaga_imports` i `amaga_correus`.
- L'assistent es dedueix del `clientInfo.name` de `initialize`: conté «claude» → `claude-desktop`; conté «grok» o «cursor» → `grok-build` (només coincidència interna); altrament `other`. Es busca primer la clau exacta i després `*`.
- `9x_memoria_llegeix`: amb `nivell_maxim: "core"` no surt cap nota d'arxiu (ni amb `inclou_arxiu` ni cercant) i `arxiu_total` és 0; amb `projectes_permesos` només surten les notes d'aquests projectes (sense distingir majúscules, espais retallats; les notes sense projecte queden fora). La redacció substitueix imports (`1.200 €`, `€1,200`, `900.50€`, `$500`, `1200 EUR`, `500 USD`, `900 EUR/USD`…) per `[import amagat]` i correus per `[correu amagat]` a les notes (clau, valor, projecte, superseded_by), regles humanes, descartes i nom/missió/estil/temes/trets de l'organisme. Només a la resposta: el disc no es toca.
- Si es redacta una nota, el seu `sha256` (del valor original) no surt. Amb redacció, `cerca`, `clau` i `prefix` es comparen amb el text redactat, perquè una cerca no serveixi per endevinar un import o un correu.
- Si hi ha hagut filtre o redacció, la resposta inclou `acces_aplicat: {assistent, notes_omeses, camps_redactats}` i s'afegeix a `harness-decisions.json` una decisió `lectura_filtrada` només amb l'organisme, l'assistent normalitzat i els recomptes.
- Sense `acces_assistents` (o amb una política sense cap restricció), la lectura és idèntica a abans.
- Porta HTTP loopback compartida: si hi han fet `initialize` dos assistents diferents, la identitat és ambigua i s'aplica la combinació més restrictiva de les polítiques aplicables.
- Panell: `POST /api/organismes/edita` accepta `acces_assistents` (darrere la protecció existent de localhost/Host/Origin/Sec-Fetch-Site). Secció plegable «Accés per assistent» / «Acceso por asistente» / «Access per assistant» dins l'edició de l'organisme.
- `acces_assistents` viatja a la plantilla `.9x-template.json` i al paquet `.9x` complet (exportació i importació), amb validació estricta.

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `go vet ./...` | sense avisos |
| passed | `go test -race -count=1` (tots els paquets menys `lab/graph` i `cmd/xen-run`, com el job `verify`) | tots ok |
| passed | `go test -race -count=1 -skip '^TestTwins$' ./lab/graph` | ok |
| passed | `go test . -run TestArchitecture` | ok, cap dependència nova |
| passed | `node --check cmd/xen-node/panell/panell.js` | ok |
| passed | `GOOS=windows/darwin/linux go build ./cmd/xen-node` i `go vet` | compilen |
| passed | `TestAccesAssistents*`: sense política la lectura no canvia; clau exacta `claude-desktop` i `grok-build`; `*` de reserva; core exclou arxiu; projectes; redacció d'imports i correus sense canviar fitxers de memòria; cerca que no revela imports; ledger `lectura_filtrada` amb recomptes, sense valors i 0600; identitat ambigua restrictiva; validació (claus desconegudes o duplicades, `nivell_maxim` invàlid, llistes massa grans, origen extern); exportació/importació de plantilla i paquet | ok |
| not_run | Prova manual del panell al navegador i a Windows/macOS | pendent (prova al PC real) |

## Revisió de seguretat multiplataforma

- Escriptura de `organismes.json` i `harness-decisions.json`: es mantenen `escriuPrivat`/`desaJSON` (0600, temporal + rename, `Lstat` sense seguir enllaços).
- La lectura MCP no escriu cap fitxer de memòria; la redacció només actua sobre la resposta.
- El ledger no desa mai imports, correus ni text de notes: només recomptes i l'identificador normalitzat de l'assistent.
- Límits: màxim 4 claus d'assistent, 20 projectes per política, noms de projecte ≤ 120 bytes; claus desconegudes refusades.
- Límit conegut: `clientInfo.name` el declara el mateix client MCP local; un client local que es presenti amb un altre nom rebria la política d'aquell nom. La identitat no és una autenticació.
- Límit conegut: la redacció d'imports reconeix imports amb símbol o codi de moneda (€, $, £, EUR, USD, GBP); un import escrit sense moneda («1200») no es redacta.
