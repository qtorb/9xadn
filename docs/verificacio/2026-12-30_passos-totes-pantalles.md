# Passos a totes les pantalles del panell

- Branca: `cursor/passos-totes-pantalles-1b67` (base `cursor/integracio-v0067`)
- Abast: disseny de passos a totes les pantalles de `cmd/xen-node/panell/nou` per a v0.06.7. Sense fusió, sense etiqueta, sense text de la web pública.

| Prova | Estat | Notes |
|---|---|---|
| `go vet ./...` | passed | local, Linux |
| `go test -race ./cmd/xen-node` | passed | local |
| `CGO_ENABLED=0` windows/amd64 build i `go test -c` | passed | local; el diàleg natiu de desinstal·lació no s’ha obert en aquest Linux |
| `CGO_ENABLED=0` darwin/amd64, darwin/arm64, linux/amd64, linux/arm64 | passed | local |
| Playwright `e2e_passos.py` 50 pantalles, 390/768/1280, un botó primari | passed | `tot bé 50`; la 36 és el diàleg natiu de Windows i no es captura aquí |
| Playwright `e2e_avis.py` | passed | `tot bé` |
| Playwright `e2e_v0052.py` | passed | `Tot be` |
| Playwright `e2e_v0062.py` | passed | `Tot be` |
| Captures CA 390 i 1280 de les pantalles del panell | passed | 49 pantalles del navegador; la 36 no té captura de navegador |
| Captures EN i ES a 390 de tria, Inici, Memòria, Les teves IA i Ajustos | passed | també Inici amb lectura feta |
| Diàlegs 19, 42 i 47 | passed | «Tanca» tanca el diàleg i es mostra també al navegador |
| Pantalla 09 al navegador | passed | sense botó «Tanca»; el text diu que es pot tancar la pestanya |
| `revisio-seguretat` | blocked | cal l’etiqueta `seguretat-revisada`; aquesta PR no la posa |
