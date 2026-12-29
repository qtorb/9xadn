# v0.06.1: panell pedagògic i pràctic

- Branca: `cursor/v0061-panel-pedagogic-e38f` (des de `main` `2360b68`, v0.06.0)
- Abast: `versioApp` `0.06.1`; botó destacat **+ Nou organisme** a la barra; flux curt de plantilles (inclosa Defensa integral) sense reobrir l'onboarding; introduccions planes a Inici, Memòria, Exploració, Les teves IA i Ajustos; troballes Wi-Fi agrupades i explicades; detall tècnic cru fora de la vista per defecte. Es conserven loopback, ports reservats 8787/8788/8790, comprovacions Host/Origin, lectura només, i la redacció canònica de mètriques anònimes.

| Comprovació | Estat | Com |
|---|---|---|
| `versioApp`, User-Agent `0.06.1` | passed | `TestVersioApp0061`, `GET /api/estat` |
| Crear organisme des de plantilla sense sobreescriure ni reobrir l'onboarding | passed | `TestCreaOrganismePlantillaNoSobreScriu` |
| Panell: botó, intros, ports explicats, sense `fmt.tech` ni `innerHTML` | passed | `TestPanellV0061Pedagogic` |
| Llista de ports darrere «Ver qué puertos»; filtre Ports amb el pas 1 | passed | `e2e_v0061.py` |
| Redacció de mètriques intacta; instal·lació normal amb mètriques ON | passed | `TestPanellV0061Pedagogic`, `e2e_v0061.py` (`activa:true` sense `DO_NOT_TRACK`) |
| `go test ./...` | passed | Linux; xen-node 23.5 s |
| Playwright v0.05.1, v0.05.2 i v0.06.1 | passed | `e2e_v0051.py`, `e2e_v0052.py`, `e2e_v0061.py` contra `xen-node` real |
| Compilació `CGO_ENABLED=0` windows/amd64, darwin/amd64, darwin/arm64, linux/amd64, linux/arm64 | passed | binaris a `/tmp/xn-builds` |
| Mesura UXMachine del panell local | blocked | el panell només accepta Host de loopback; UXMachine no ha pogut obrir el túnel (`El sitio impide la lectura automática`) |
| Revisió en un PC Windows i un Mac reals | not_run | compilat, no executat en aquests sistemes |
| Revisió de seguretat creuada | not_run | la PR queda oberta; `revisio-seguretat` espera l'etiqueta `seguretat-revisada` |
