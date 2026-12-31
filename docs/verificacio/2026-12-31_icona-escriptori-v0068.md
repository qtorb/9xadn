# v0.06.8: icona a l’escriptori

- Branca: `cursor/icona-escriptori-v0068-77e0` (des de `main`, v0.06.7)
- Abast: icona d’escriptori per usuari a Windows, macOS i Linux, activada per defecte; opció a la primera arrencada; interruptor a Ajustos; la tria es desa; la desinstal·lació treu només la icona pròpia. Sense etiqueta, sense release, sense winget.

| Prova | Estat | Notes |
|---|---|---|
| `go vet ./...` i `GOOS=js GOARCH=wasm go vet ./cmd/web ./cmd/xen-navegador/...` | passed | |
| `go test -race` dels paquets del job `verify` | passed | 205 s |
| `go test -race ./cmd/xen-run` | passed | 142 s |
| `go test ./cmd/xen-node` | passed | 59,8 s. Un intent anterior va fallar per neteja de `TempDir` a `TestTelemetriaServidorCaigutNoBloqueja`; el reintent de la bateria ha passat |
| Compilació Windows amd64, macOS arm64, macOS amd64, Linux amd64 | passed | `CGO_ENABLED=0` |
| Tests Linux d’icona: camí, crear, treure, no duplicar, no recrear en actualització, desinstal·lació | passed | `TestCamiIconaEscriptori`, `TestIconaEscriptoriCreaITrea`, `TestActualitzacioNoRecreaIconaEsborrada`, `TestDesinstallacioTreaNomesIconaNostra`, `TestInstallacioAPILinuxODarwin`, `TestLinux*` |
| Flux Linux real: crear, toggle, desinstal·lar | passed | `9xADN.desktop` amb Comment EN i `Comment[ca]` / `Comment[es]` |
| Playwright `e2e_passos.py` | passed | `tot bé 50`; la pantalla 01 mostra «Posa una icona a l’escriptori» marcada |
| Playwright `e2e_v0050` `v0051` `v0052` `v0061` `v0062` `v0064` `v0065` `v0066` `e2e_avis` `e2e_execucio` `e2e_seguretat_panell` | passed | |
| `e2e.py` | passed | 360 i 1366 |
| `e2e_nou.js` | failed | espera el títol antic «What should your AIs know?»; la pantalla actual diu «What do you want your organism to do?». No forma part del CI de navegador |
| Captures Linux CA/EN de la primera arrencada | passed | `/opt/cursor/artifacts/linux-benvinguda-ca.png`, `linux-benvinguda-en.png` |
| Captures simulades Windows CA/EN | passed | `/opt/cursor/artifacts/install-windows-sim-ca.png`, `install-windows-sim-en.png` |
| Runner Windows: instal·lar, `.lnk` a l’escriptori, toggle, desinstal·lar, captures | passed | commit `ec0cc48`; el job `windows` ha comprovat la drecera, el toggle i la desinstal·lació |
| Runners macOS arm64 i Intel: crear, toggle, treure i captures | passed | commit `5511b90`; els tests aïllats i les captures de primera arrencada han passat. La captura del bundle ha fallat: `POST /api/installacio` ha tornat 409 |
| Runner Linux: captura de l’escriptori real amb la icona | passed | commit `5511b90`; `linux-escriptori.png` mostra la icona 9xADN |
| Còpia del bundle a `~/Applications` i icona a l’escriptori real del runner macOS | failed | commit `e39ccda`: la instal·lació tornava `icona aliena` abans de crear res. `creaAliasFinder` escrivia sempre a l’escriptori real del Finder, i els tests deixaven un àlies trencat a `~/Desktop/9xADN` |
| Paquet `.deb` / `.mcpb` / Info.plist de la release | not_run | l’empaquetat de release no viu en aquest repositori; el `.desktop` canònic és a `packaging/linux/` |
| `revisio-seguretat` | blocked | cal l’etiqueta `seguretat-revisada` del propietari; aquesta PR no la posa |
