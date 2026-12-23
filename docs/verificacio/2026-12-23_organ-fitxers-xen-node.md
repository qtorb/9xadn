# Verificació: Protocol de Brots .9x (PR 6), òrgan de fitxers a `cmd/xen-node`

Data: 23/12/2026. Branca `feat/organ-fitxers-xen-node`, creada des de `origin/main` (`0e3c75d`, amb les PR #248–#252 fusionades).

## Què s'ha fet

- `adapter/fitxers/` (nou adaptador, només importa `perimetre` del projecte):
  - `Escaneja(origen, desti)` obre les dues carpetes amb `os.Root`, les recorre sense seguir enllaços simbòlics i compara pel SHA-256 del contingut. Només torna fitxers nous o amb contingut diferent; si tot és idèntic, cap canvi (idempotent). Cada canvi porta ruta relativa, mida, resum i, si substituiria una versió del destí, el resum d'aquella versió.
  - Deixa fora per defecte els ocults (`.git`, `.env`, `.ssh`, `.config`...), `node_modules`, `__pycache__`, `.venv`, temporals (`*.tmp`, `~`, `*.swp`, `.xen-tmp-*`), claus i credencials (`id_rsa`, `*.pem`, `*.key`, `*.p12`, `*.9x`, `credentials`...) i qualsevol nom on `perimetre.ConteSecret` o `perimetre.ClauSensible` detectin un secret.
  - `Copia` torna a comprovar cada fitxer aprovat: l'origen ha de tenir encara el resum aprovat i el destí ha de ser exactament com es va ensenyar (absent si era nou, o amb el resum anterior si era una substitució). Si no, el salta. Escriu en un temporal dins la carpeta del destí, el sincronitza, torna a mirar el destí i fa `rename` dins l'arrel; després verifica el SHA-256. Mai no substitueix un enllaç, una carpeta o un fitxer que hagi aparegut pel mig. Una funció `atura` es crida abans de cada fitxer.
  - `ComprovaCarpetes` refusa carpetes inexistents, iguals o l'una dins l'altra.
- `cmd/xen-node/`:
  - `vigila --casa D --origen DIR --desti DIR` (o `--treu`) desa la tasca local a `fitxers.json` (0600) dins la carpeta del node. Només si el node té l'òrgan `fitxers_locals`. Refusa que la carpeta del node (claus) sigui dins de l'origen o del destí.
  - A cada `pols` (CLI, bucle `--cada` o panell), després dels deltes i només si la colònia no està aturada: si hi ha una tasca i un **brot actiu destinat a aquest node** que demana `fitxers_locals` (o cap òrgan concret), es mira. Si hi ha canvis, `perimetre.Avalua` amb `TipusExecuta` obre una sol·licitud d'aprovació (queda a la cadena SHA-256) i, si està configurat, s'envia l'avís remot amb `adapter/notifica`. No es copia res.
  - Amb el sí (`aprova` o **Aprova** al panell), el pols següent consumeix l'aprovació (un sol ús, lligada al brot i al node), desa el consum abans de copiar, copia només els fitxers aprovats, i publica un delta `.9x` del brot amb recomptes, bytes i una empremta (cap nom ni contingut). Abans de cada fitxer es torna a mirar si ha arribat **Atura tot**.
  - Una proposta denegada no es torna a demanar mentre la llista de canvis sigui la mateixa.
  - Un node pot germinar un brot per a si mateix: quan el recull de la seva pròpia safata, el pot activar (flux d'un sol node).
  - `estat` i el panell mostren les carpetes vigilades, el brot actiu que ho autoritza, la proposta (nombre de fitxers, bytes i fins a 20 rutes relatives, marcant les substitucions) dins l'aprovació pendent amb **Aprova**/**Denega**, i les últimes còpies aprovades. Les rutes només surten de la carpeta privada del node cap al panell local; mai van a la bústia.
- `arch_test.go`: `adapter/fitxers` a la llista de paquets obligatoris. `security/camins-sensibles.txt`: `adapter/fitxers/`.

## Límits coneguts

- Només còpia d'origen a destí: no esborra res ni propaga esborrats, i no hi ha sincronització bidireccional.
- La còpia es fa al pols següent al sí, no en el moment d'aprovar.
- L'escaneig llegeix el contingut per calcular el SHA-256 (no el desa ni el mostra).
- Una proposta pendent no s'actualitza si apareixen fitxers nous mentre espera: es proposen després d'executar-la.

## Evidència

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l .` | Cap fitxer |
| passed | `go vet ./...` | Sense avisos |
| passed | `GOOS=js GOARCH=wasm go vet ./cmd/web ./cmd/xen-navegador/...` | Sense avisos |
| passed | `GOOS=windows go vet ./cmd/xen-node ./adapter/fitxers` i compilació de proves | Sense avisos |
| passed | `go test . -run TestArchitecture` | `ok` |
| passed | `go test -race` (sense `lab/graph`) | Tots `ok` |
| passed | Proposa → aprova → copia → segon pols sense feina, delta absorbit pel pare, denegació, Atura tot | `TestOrganFitxersProposaAprovaCopia` |
| passed | Atura tot entre el sí i el pols, i reprendre amb el brot aturat | `TestOrganFitxersAturadaAbansDeCopiar` |
| passed | Un sol node, panell: proposta visible, aprovar i pols des del panell, cap clau privada, Host estrany refusat | `TestOrganFitxersUnSolNode` |
| passed | Adaptador: ocults i secrets fora, no sobreescriure si ha canviat, `..`, absoluts, enllaços fora, carpetes solapades, aturada durant la còpia | `adapter/fitxers` |
