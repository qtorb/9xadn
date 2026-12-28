# v0.05.2: favicon, títol de pestanya i recorregut a Inici

- Branca: `cursor/v0052-favicon-journey-5447` (des de `main` `1408b49`, v0.05.1)
- Abast: `versioApp` `0.05.2`; favicon SVG/ICO del panell local; `document.title` localitzat per vista; recorregut de 4 passos amb barra de progrés a Inici, ocultable i recuperable des d'Ajustos; contenidor centrat a 920px. Es conserven les API, les 8 eines MCP, workspaces, rèplica Ed25519, exploració programada, `web_launch_audit`, `wifi_posture`, `POST /api/relleu` i els 10 esdeveniments tancats d'Umami.

| Comprovació | Estat | Com |
|---|---|---|
| `versioApp`, User-Agent i winres `0.05.2` | passed | `TestVersioApp0052`, `TestVersioApp0050`, `TestVersionNumeric` |
| `GET /api/estat` exposa `versio: "0.05.2"` | passed | `TestVersioApp0052` |
| `GET /favicon.svg` i `GET /favicon.ico` retornen 200 | passed | `TestFaviconServitSense404`, `e2e_v0052.py` |
| `index.html` demana `/favicon.svg` | passed | `TestPanellNouServit`, `e2e_v0052.py` |
| `document.title` canvia per vista en EN/CA/ES | passed | `e2e_v0052.py` |
| Recorregut de 4 passos, barra, CTA del pas següent, Hide i reobertura | passed | `TestPanellV0052TitolIRecorregut`, `e2e_v0052.py` |
| Cap 404 de favicon a la consola del navegador | passed | `e2e_v0052.py` |
| Cap `innerHTML`, JSON cru ni `[EVIDENCE]` | passed | `TestPanellNouSenseHTMLNiRecursosExterns`, `e2e_v0051.py`, `e2e_v0052.py` |
| `go test -race ./...` | passed | Linux, 735 s (xen-node 44.8 s; lab/graph 545.6 s) |
| `go vet ./...` | passed | |
| Playwright: onboarding, 5 vistes, idioma (regressió v0.05.1) | passed | `python3 cmd/xen-node/panell/e2e_v0051.py /tmp/xn` |
| Playwright: favicon, títol i recorregut v0.05.2 | passed | `python3 cmd/xen-node/panell/e2e_v0052.py /tmp/xn` |
| Revisió en un PC Windows i un Mac reals | not_run | compilat, no executat en aquests sistemes |
| Revisió de seguretat creuada Windows/macOS | not_run | la PR queda oberta per a aquesta revisió |
