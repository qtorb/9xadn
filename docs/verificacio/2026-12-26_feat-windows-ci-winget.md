# Verificació — build de Windows, Defender i winget (preparació de la v0.04.3)

- Branca: `feat/windows-ci-winget` (des de `f598c24`, v0.04.2; `versioApp` es manté a `0.04.2`)
- Data: 26/12/2026 · Plataforma local: Linux (box)
- Origen: bloc signat del 26/12/2026 (Windows per a la v0.04.3, advisor de RosmarOps)

| Estat | Comprovació | Evidència |
|---|---|---|
| passed | Icona `assets/windows/9xadn.ico` generada des de `icon-512.png` de `qtorb/9xadn-web` (`aef4b38`), només reescalant (Lanczos) | 5 entrades: 16, 24, 32 i 48 px en DIB de 32 bits (alçada doble, amb màscara AND) i 256 px en PNG (profunditat 8, tipus de color 6 = RGBA); SHA-256 `938c080ed9d6354c1478b67f125d4b9f9f816cc588f358eb34db33b8ceec7034` |
| passed | `go test -count=1 -v ./tools/winres/` | 7 tests ok, inclòs `TestVersionNumeric`: `0.04.3` → cadenes `"0.04.3"` i numèric `0.4.3.0`; `0.04.2` → `0.4.2.0` |
| passed | Recepta local: `go run ./tools/winres -version "0.04.2"` + `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath` | l'exe té `.rsrc` amb `9xADN`, `xen-node-windows-amd64.exe`, `All rights reserved.` i `0.04.2`; subsistema 3 (consola); el `.syso` queda ignorat per git |
| passed | `go vet ./...` | sense avisos |
| passed | `go test -race` (tots els paquets menys `lab/graph` i `cmd/xen-run`, com el job `verify`) | tots ok |
| passed | `go test -race -skip '^TestTwins$' ./lab/graph` i `go test -race ./cmd/xen-run` | ok |
| passed | `go test . -run TestArchitecture` | ok |
| passed | `actionlint` sobre els tres workflows nous | sense avisos |
| passed | `scripts/winget/make-manifests.ps1 -Version 0.04.2` (pwsh 7.4.6, sortida fora del repo) amb la release `xen-node-v0.04.2` | tres fitxers amb la capçalera d'esquema 1.10.0; `InstallerSha256` `381C09AC…7832`, igual que la línia de `xen-node-windows-amd64.exe` de `SHA256SUMS.txt`; mateix resultat amb `-Sha256Sums` local i descarregant |
| passed | `windows-exe.yml` en `pull_request`: `build` | [execució 51990646919](https://github.com/qtorb/9xadn/actions/runs/51990646919) (commit `b795912`), versioApp `0.04.2`, artefacte `xen-node-windows-0.04.2`, SHA-256 `e02dcb3db37f1ee38bd17bc557c405fa07d7eae758824682a3be36d1ed15e33a` |
| passed | `windows-exe.yml` en `pull_request`: `defender` | SHA-256 baixat igual que el de `build`. Abans: AMServiceEnabled True, AntivirusEnabled True, AMRunningMode Normal, RealTimeProtectionEnabled False, AMEngineVersion 1.1.26110.10, AntivirusSignatureVersion 1.467.186.0, AntivirusSignatureLastUpdated 12/26/2026 11:43:35 (hora del runner), ExclusionPath `C:\`, `D:\`. Després de treure-les: cap. `-SignatureUpdate` codi 0; motor i signatures iguals. Control EICAR: codi 2, `Virus:DOS/EICAR_Test_File`. Escaneig de l'exe: codi 0, «found no threats» |
| not_run | `attest` | fins al pas 2 de l'ordre de la v0.04.3 (execució manual a `main`) |
| not_run | `winget-check` | fins al pas 4 (manifests de la 0.04.3) |
| not_run | `winget-submit` | només el llança Albert (pas 5) |

## Notes

- La primera execució de `windows-exe.yml` al PR ([51990488193](https://github.com/qtorb/9xadn/actions/runs/51990488193), commit `577d70f`) va fallar a `build` en pujar l'artefacte: les expressions dels workflows nous tenien una barra invertida literal davant, i el nom de l'artefacte era `xen-node-windows-\0.04.2`. Corregit a `b795912`.
- `RealTimeProtectionEnabled` és False al runner, però l'escaneig sota demanda funciona: el control EICAR el detecta.
- `revisio-seguretat` falla perquè el PR toca tres camins sensibles (els tres workflows nous): «Falta la revisió de seguretat del CTO i l'etiqueta seguretat-revisada, que posa Albert.»
- `tools/winres`: els tests portats s'han adaptat a la icona, els camins i les cadenes de 9xADN. El generador només canvia en els punts del bloc. `ueda el camí arm64 amb `cmd/rosmarops/rsrc_windows_arm64.syso` i els comentaris originals de RosmarOps, sense tocar perquè el bloc limita els canvis; la recepta només fa servir amd64.
