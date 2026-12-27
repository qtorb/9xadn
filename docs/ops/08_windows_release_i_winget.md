# 08 · L'exe de Windows, Defender i winget

Com es compila, es comprova i es publica a winget l'exe de Windows de xen-node (`xen-node-windows-amd64.exe`), segons el bloc signat del 26/12/2026 (Windows per a la v0.04.3, origen: advisor de RosmarOps). Aquesta pàgina no publica cap release ni envia res a winget.

## Recepta de compilació

En un runner Linux, des de l'arrel del repositori, amb `VERSION` igual a `versioApp` (`cmd/xen-node/node.go`):

```bash
go run ./tools/winres -version "$VERSION"
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath \
  -ldflags "-H=windowsgui" \
  -o dist/xen-node-windows-amd64.exe ./cmd/xen-node
```

- `tools/winres` escriu `cmd/xen-node/rsrc_windows_amd64.syso` (ignorat per git): la icona `assets/windows/9xadn.ico` i la informació de versió (ProductName i FileDescription `9xADN`, LegalCopyright `© 2026 Albert Garcia Pujadas. All rights reserved.`, OriginalFilename `xen-node-windows-amd64.exe`). ProductVersion i FileVersion són la versió tal qual (p. ex. `0.04.6`); la part numèrica és `0.4.6.0`.
- La icona es va generar una sola vegada a partir de `icon-512.png` de `qtorb/9xadn-web` (`aef4b38`), només reescalant: 16, 24, 32 i 48 px en BMP de 32 bits i 256 px en PNG.
- `-ldflags "-H=windowsgui"`: el doble clic no obre cap consola negra. Es conserven els símbols: **no** s'afegeix `-s` ni `-w`. Sense UPX ni cap empaquetador. `-s`/`-w` són un detonant documentat de falsos positius en binaris Go. Les ordres CLI (`mcp` stdio, `--help`) continuen funcionant: si el pare redirigeix stdin/stdout, els pipes es fan servir; si es crida des d'un terminal, el procés s'enganxa a la consola del pare.

## `.github/workflows/windows-exe.yml`

Disparadors: manual (`workflow_dispatch`, entrada `version`, només des de `main`) i `pull_request` quan canvia el mateix workflow, `tools/winres/**` o `assets/windows/**`. No publica res.

| Job | On | Què prova |
|---|---|---|
| `build` | ubuntu-latest | En execució manual, falla si no és `main` o si `version` no és `versioApp`. En un PR, `VERSION` és `versioApp`. Compila amb la recepta de dalt, escriu el SHA-256 de l'exe al resum i el deixa com a sortida, i puja l'artefacte `xen-node-windows-<version>`. |
| `defender` | windows-latest | Baixa l'artefacte i comprova que el SHA-256 és el de `build`. Anota l'estat de Defender i les exclusions, treu totes les `ExclusionPath` i actualitza les signatures. Control positiu: un fitxer EICAR (muntat en temps d'execució a partir de dos trossos) a la carpeta de l'exe ha de donar codi 2 i «EICAR»; si no, falla amb «Defender is not scanning on this runner». Després escaneja l'exe: ha de donar 0. El resum final diu el veredicte, el motor, les signatures i el SHA-256 escanejat. No toca `MAPSReporting` ni `SubmitSamplesConsent` i no puja l'exe enlloc. |
| `attest` | ubuntu-latest | Només en execució manual des de `main`, i només si `build` i `defender` han passat. Comprova el SHA-256 i crea l'atestació de procedència de GitHub. El resum diu com verificar-la: `gh attestation verify xen-node-windows-amd64.exe --repo qtorb/9xadn`. |

Si el control EICAR falla o Defender marca l'exe, s'informa (valors de `Get-MpComputerStatus`, nom de la detecció, motor i signatures) i no es canvia codi ni flags per esquivar-ho.

## winget

- `pwsh scripts/winget/make-manifests.ps1 -Version 0.04.3` escriu tres fitxers a `packaging/winget/0.04.3/`: `9xADN.9xADN.yaml`, `9xADN.9xADN.installer.yaml` i `9xADN.9xADN.locale.en-US.yaml`. `InstallerSha256` es llegeix de `SHA256SUMS.txt` de la release `xen-node-v0.04.3` de `qtorb/9xadn-web` (línia de `xen-node-windows-amd64.exe`), en majúscules; mai es calcula a mà. Amb `-Sha256Sums <fitxer>` es fa servir una còpia local.
- `.github/workflows/winget-check.yml` (només manual, entrada `version`), a windows-latest: `winget validate --manifest` estricte (un avís és un error), `winget settings --enable LocalManifestFiles`, `winget install --manifest` i `xen-node --help`, que ha de sortir amb 0. No envia res a winget.
- `.github/workflows/winget-submit.yml` (només manual, entrada `version`): falla al primer pas si falta el secret `WINGET_TOKEN`; baixa `wingetcreate.exe` v1.28.1.0 i en comprova el SHA-256 `63D980BA…0413`; valida estricte; comprova que `InstallerSha256` és el de `SHA256SUMS.txt` de la release; i executa `wingetcreate submit --token`. El token no surt al log. Només el llança Albert.

## Ordre per a la v0.04.3

1. Aquest PR fusionat i `versioApp` a `0.04.3`.
2. Execució manual de `windows-exe.yml` a `main` amb `version` `0.04.3`, en verd (inclou `attest`).
3. L'exe que es puja a la release `xen-node-v0.04.3` és l'artefacte d'aquesta execució, amb el mateix SHA-256. Mai una compilació local. La resta d'assets i `SHA256SUMS.txt`, com fins ara.
4. `make-manifests.ps1`, PR amb els tres fitxers, i `winget-check` en verd.
5. Albert llança `winget-submit`.
