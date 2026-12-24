# Verificació: Protocol de Brots .9x (PR 7), panell «Empremta» de `cmd/xen-node`

Data: 23/12/2026. Branca `feat/panell-empremta-xen-node`, creada des de `origin/main` (`4f3001e`, amb la PR #253 fusionada).

Principi de l'Albert: «la interfície ha de ser usabilitat (per aconseguir algo), no només efecte wow». Cada element visual del panell serveix una de les quatre tasques: llegir l'estat en 2 segons, decidir en 1 clic, configurar sense terminal i controlar a l'instant.

## Què s'ha fet

- **Sistema visual «Empremta»** (lliurament 19, PR #238, MARCA55 i MARCA56), portat al panell local sense dependències externes:
  - Paleta: tinta `#0b0b0b`, turquesa `#00a39a`, turquesa fosc `#067069`, Boira `#eef0f2`, Aigua `#d3f1ee` i gris de pausa `#dfe2e6`. El fons diu l'estat abans de llegir: turquesa si hi ha res per decidir, Boira si tot està tranquil, gris si està aturat.
  - Tipografia del sistema (`system-ui`), amb els pesos i l'espaiat estret de les pantalles de marca; cap lletra ni recurs de fora (la CSP `default-src 'none'` es manté).
  - Dibuix: anells concèntrics amb un contorn orgànic de nou punts, fix per a cada node (derivat del seu nom), i la taca que ho envolta tot. Cada anell és una dada real (brots actius, entrades del registre, còpies fetes, fitxers pendents, dies que queden); res no simula activitat ni es mou sol. Negre amb el centre blanc = espera el teu sí. Cap text va damunt de les línies: cada empremta té una etiqueta a sota amb el nom i què hi passa, i tota etiqueta es toca (també la mateixa empremta).
  - Commutador **Gràfic | Fitxes**: píndola a la capçalera, el triat en blanc i negreta, `role="group"` i `aria-pressed`, 44 px d'alt. La primera vegada, Gràfic; després, el darrer mode d'aquell navegador (`localStorage`, si hi és).
- **Capçalera i controls**: marca 9xADN i nom del node, pastilla d'estat en català planer (*Tranquil*, *Espera el teu sí*, *Aprovat · falta Pols ara*, *Aturat*), **Pols ara** i **Atura tot** sempre a mà (en pausa, **Reprèn**), i un avís que diu què acaba de passar (*«3 fitxers copiats»*, *«Aprovat — prem Pols ara per executar la còpia»*, *«Denegat — no es farà res»*).
- **Mode Gràfic**: una frase de situació (*«3 fitxers esperen el teu sí.»*), l'empremta amb aquest node al centre i, al voltant, la carpeta vigilada, els brots actius i els altres dispositius (el que espera el teu sí, a la dreta, a prop de l'acció). Al costat (ordinador) o a sota (mòbil), **Acció ara**: la decisió pendent amb *N fitxers · mida · origen → destí*, les rutes relatives i **Aprova la còpia** / **Denega**; si no hi ha res pendent, *Tot al dia* amb l'última còpia i **Configura carpeta** / **Canvia la carpeta**. Tocar l'etiqueta pendent porta a la targeta de decisió; tocar-ne una altra n'ensenya el detall. En pausa, l'empremta passa a grisos, diu *En pausa* i **Acció ara** ofereix **Reprèn**.
- **Mode Fitxes**: **Pendents del teu sí** (a dalt, en negre, si n'hi ha), **Carpetes vigilades** (origen → destí, brot actiu, últimes còpies aprovades, formulari per configurar o canviar la carpeta i **Deixa de vigilar**) i **Brots i colònia** (dispositius i brots en llenguatge planer; identificadors, cadena d'auditoria i registre dins de **Detall tècnic**).
- **`POST /api/vigila`** (nou): amb les mateixes comprovacions de `Host`, `Origin`, `Sec-Fetch-Site` i `application/json` que la resta de rutes POST (embolcall `tanca`). Accepta `{"origen": "...", "desti": "..."}` o `{"treu": true}`; refusa camps desconeguts, dades després del JSON, rutes relatives i `treu` amb carpetes. Crida `configuraFitxers`, la mateixa funció que la CLI `vigila`: exigeix l'òrgan `fitxers_locals`, fa servir `fitxers.ComprovaCarpetes` i refusa carpetes solapades o que continguin (o siguin dins de) la carpeta privada del node; desa `fitxers.json` amb 0600. Torna l'estat del panell, que no conté claus privades ni continguts.
- DOM segur: tot es construeix amb `createElement`/`textContent` i `createElementNS`; cap `innerHTML`.

## Límits coneguts

- El panell demana rutes absolutes (la CLI accepta també relatives), perquè la carpeta de treball del procés no és evident des del navegador.
- No hi ha selector de carpetes del sistema: el navegador no dona la ruta real d'una carpeta triada. Cal escriure o enganxar la ruta.
- L'empremta mostra com a màxim 5 elements al voltant del node; la resta és a Fitxes.
- No s'ha provat amb lectors de pantalla, Safari ni persones.

## Evidència

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `node --check cmd/xen-node/panell/panell.js` | Sense errors |
| passed | `gofmt -l .` | Cap fitxer |
| passed | `go vet ./...` | Sense avisos |
| passed | `GOOS=js GOARCH=wasm go vet ./cmd/web ./cmd/xen-navegador/...` | Sense avisos |
| passed | `GOOS=windows go vet ./cmd/xen-node ./adapter/fitxers` i `GOOS=windows go test -c` | Sense avisos |
| passed | `go test . -run TestArchitecture` | `ok` |
| passed | `go test -race` (sense `lab/graph`) | Tots `ok` |
| passed | `POST /api/vigila`: configura, canvia, treu, 0600, sense òrgan, solapades, carpeta privada, inexistents, cossos incorrectes, Host/Origin/cross-site/tipus estranys, cap clau ni contingut | `TestPanellVigila` |
| passed | `GET /` serveix el panell Empremta, sense `innerHTML` ni recursos externs, sense claus | `TestPanellEmpremta` |
| passed | Flux del panell i seguretat existents | `TestPanellSeguretatIFlux` |
| comprovat a mà | Chromium sense cap: 1440, 390 i 360 px; Gràfic i Fitxes; espera el sí → aprova → Pols ara (*3 fitxers copiats*) → tranquil; Atura tot → pausa → Fitxes | captures revisades durant el desenvolupament |
