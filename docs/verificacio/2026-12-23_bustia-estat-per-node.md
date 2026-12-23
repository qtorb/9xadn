# Verificació: Protocol de Brots .9x (PR 5), estat de colònia per-node segellat en `.9x`

Data: 23/12/2026. Branca `feat/bustia-estat-per-node`, creada des de `origin/main` (`ae69390`, amb les PR #248, #249, #250 i #251 fusionades). Plataforma: `linux/amd64`, Go `go1.27.3`. Zero dependències noves (`go.mod` i `go.sum` sense canvis).

## Què s'ha fet

- `perimetre/fusio.go`: funció pura `FusionaEstats(estats ...*EstatColonia)` per fusionar deterministament (commutativa, associativa i idempotent) múltiples estats de colònia de la mateixa propietat:
  - Verifica prèviament la cadena SHA-256 (`VerificaCadena`) de cada estat d'entrada; qualsevol cadena alterada o propietari diferent falla en tancat.
  - Combina `Pressupost` (sostres més estrictes), `Destins` (unió ordenada, denegació/només-lectura en cas de conflicte), `Instancies`, `Coneixement`, `Intents`, `Pendents` (denegació guanya sobre aprovació, consumides sincronitzades) i `AprovacionsConsumides`.
  - `Registre`: via ràpida sense rehash si tots els estats són prefix del més llarg; en cas de bifurcació concurrent, conserva el prefix comú i reencadena deterministament la cua deduplicada mantenint `VerificaCadena(out.Registre) == nil`.
- `adapter/bustia/bustia.go`:
  - Nou port `SegelladorEstat` i opcions funcionals `AmbNode(nodeID)` i `AmbSegellador(s)` a `Obre(dir, opts...)` (sense importar `adapter/ninex`, respectant l'arquitectura hexagonal).
  - Cada node escriu atòmicament només el seu propi fitxer dins `estat/<propietari>/<node>.9x` (o `.json` sense segellador), de manera que dos dispositius sincronitzats via Dropbox/iCloud/OneDrive/Syncthing mai no es trepitgen.
  - En lectura (`Carrega`), tots els fitxers vàlids del propietari es verifiquen (signatura Ed25519 abans de desxifrar, vinculació `signant == e.Node` i `clau(signant) == nom_fitxer`, i cadena SHA-256) i es fusionen deterministament; qualsevol fitxer alterat, substituït entre nodes o signat per un tercer desconegut és rebutjat amb `ErrEstatNoValid`.
  - Reconciliació d'`Aturat` mitjançant versió Lamport `aturat_versio` (desempat fail-closed a `true`), perquè `repren` en un node prevalgui sobre un `atura_tot` anterior sense perdre aturades concurrents.
  - Compatibilitat enrere mantinguda per `bustia.Obre(dir)` sense opcions (mode llegat `.json` per a proves existents).
- `cmd/xen-node/node.go`: `obreBustia` configura `bustia.Obre` amb `AmbNode(n.cfg.Node)` i `AmbSegellador(segelladorEstat{...})`, segellant l'estat per a tots els nodes personals coneguts (fins a 13 ranures `.9x`) i verificant la signatura abans de desxifrar.

## Límits coneguts

- Com la resta de fitxers multi-destinatari del Protocol de Brots `.9x`, cada fitxer d'estat per-node admet fins a 13 nodes personals destinataris (límit de ranures del format `.9x`).
- Quan s'aparella un node nou en una colònia ja existent, els nodes previs re-segellen el seu fitxer d'estat quan executen `aparella --bustia` (o qualsevol operació de desat posterior).

## Evidència

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l .` | Cap fitxer pendent de format |
| passed | `go vet ./...` | Sense avisos |
| passed | `GOOS=js GOARCH=wasm go vet ./cmd/web ./cmd/xen-navegador/...` | Sense avisos |
| passed | `GOOS=windows go vet ./cmd/xen-node` | Sense avisos |
| passed | `go test -run TestArchitecture .` | Arquitectura hexagonal i regles d'importació en verd |
| passed | `go test -race -v ./perimetre/... ./adapter/bustia/... ./cmd/xen-node/...` | Totes les proves noves i existents en `PASS`, incloent-hi `TestFusionaEstatsDeterministaIBifurcacio`, `TestEstatPerNodeConcurrenciaSensePerdues`, `TestEstatSegellat9xOpacitatIRebuigAlteracio`, `TestEstatColoniaPerNodeSegellatIRebuigAlteracio`, `TestDosNodesCLI` i `TestPanellSeguretatIFlux` |
| passed | `PKGS=$(go list ./... \| grep -v '/lab/graph'); go test -race $PKGS` | 49 paquets `ok`, codi de sortida 0 |
| passed | `git diff --stat go.mod go.sum` | Cap canvi (0 dependències noves) |
| not_run | `gitleaks` | Eina `gitleaks` no instal·lada a la màquina local (s'executa al check `seguretat` del CI) |
