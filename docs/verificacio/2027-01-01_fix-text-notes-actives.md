# Correcció del text «notes actives»

- Base: `main` a `01325cb`; proves fetes sobre els canvis d'aquesta branca abans del commit.
- Plataforma: Linux amd64, go1.27.3. Playwright amb Chromium i dades sintètiques.
- Abast: només el text de `pas.readOk` i `avis.readActive` en EN, CA i ES, i la prova de navegador corresponent. Sense canvi de versió.

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l` dels fitxers Go del repositori | Aquesta PR no canvia cap fitxer Go. Sis fitxers ja existents no tenen el format de gofmt; no s'han tocat. |
| passed | `go vet ./...` | Sense errors. |
| passed | `go test -timeout 15m ./cmd/xen-node ./adapter/... ./core/...` | Tots els paquets passen. |
| passed | `node --check cmd/xen-node/panell/nou/i18n.js` i compilació de sintaxi de `cmd/xen-node/panell/e2e_avis.py` | Sense errors. |
| passed | Captures abans/després amb `xen-node panell`, dades temporals i ports 18809 i 18808 | Tres pantalles: Inici després de la lectura, Memòria amb una nota arxivada, i després de copiar el primer encàrrec. Comprovat el text en EN, CA i ES; captures en CA. La lectura l'ha fet una crida MCP de prova. |
| not_run | `cmd/xen-node/panell/e2e_avis.py` complet | La versió del repositori arrenca l'app al port per defecte; s'ha provat localment el tram afectat amb un port aïllat. |
| not_run | CI multiplataforma | Es consulta a la PR. |
