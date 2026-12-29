# v0.06.2: onboarding per plantilles i activació des del web

- Branca: `cursor/v0062-plantillas-activables-2ed3` (des de `main` `82b607e`, v0.06.1)
- Abast: `versioApp` `0.06.2`; primera vegada a Inici amb cartes de plantilla i un clic per crear; enllaç `/?activa=<id>` que només preselecciona i demana confirmació; sense notes de demostració Tramuntana a la primera arrencada. Una actualització no esborra notes existents. `lang` només accepta `en`, `ca` o `es`. Les regles de plantilla es mostren sense etiquetes crues. A Inici, el pas següent del recorregut és l'única acció primària. Es conserven loopback, ports reservats 8787/8788/8790, Host/Origin/Sec-Fetch-Site, lectura només i telemetria.

| Comprovació | Estat | Com |
|---|---|---|
| `versioApp`, User-Agent `0.06.2` | passed | `TestVersioApp0062`, `GET /api/estat` |
| GET `/?activa=` no crea organisme | passed | `TestActivacioNoCreaAmbGET`, `e2e_v0062.py` |
| POST `/api/organismes` des d'un altre origen: 403 | passed | `TestActivacioPOSTProtegit` |
| Primera creació des de plantilla no desa la llavor Multi-LLM | passed | `TestCreaOrganismePlantillaNoSobreScriu` |
| Una actualització no esborra notes existents | passed | `TestUpgradeNoEsborraNotes` |
| `lang`/`idioma` només `en`/`ca`/`es`; `constructor` i `__proto__` refusats | passed | `TestIdiomaNomesLlistaBlanca`, `e2e_v0062.py` |
| Plantilles sense `[EVIDENCE]`/`[HYPOTHESIS]` a les regles visibles | passed | `TestPlantillesV0044CarregaISubstitucio`, `e2e_v0062.py` |
| Inici després de crear: un sol CTA primari al recorregut | passed | `e2e_v0062.py` |
| Panell: cartes, whitelist, sense `innerHTML` ni Tramuntana | passed | `TestPanellV0062PlantillesIActivacio` |
| Playwright v0.05.0, v0.05.1, v0.05.2, v0.06.1 i v0.06.2 | passed | scripts `e2e_v00*.py` contra `xen-node` real |
| `go test ./...` | passed | Linux; `lab/graph` 474.8 s |
| Compilació `CGO_ENABLED=0` windows/amd64, darwin/amd64, darwin/arm64, linux/amd64, linux/arm64 | passed | binaris a `/tmp/xn-builds` |
| Mesura UXMachine del panell local | blocked | el panell només accepta Host de loopback |
| Revisió en un PC Windows i un Mac reals | not_run | compilat, no executat en aquests sistemes |
| Revisió de seguretat creuada | not_run | la PR queda oberta; `revisio-seguretat` espera l'etiqueta `seguretat-revisada` |
