# Verificació · P1 (primera part) · llista de `xen-api` i client de `xen-motor`

- **Commit:** 022c077, sobre `main` 40289ad. Branca `claude/p1-llista-motors`.
- **Plataforma:** Linux amd64 (contenidor de la sessió, com a `root`). Go 1.26.12.
- **Dades:** Xens i comptes sintètics. Cap xarxa, cap token, cap dada real.
- Encàrrec: doc 31 del CTO (PR 150), P1, punts 3, 4 i 5. Detall: [doc 31 del Builder](../builder/31_p1_llista_motors.md).

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l cmd` | Cap fitxer |
| passed | `go vet ./...` | Sense avisos |
| passed | `GOOS=darwin go vet ./cmd/xen-motor ./cmd/xen-api` | Sense avisos (`peer_other.go`) |
| passed | `go test -race -count=1 . ./cmd/xen-api ./cmd/xen-motor` | Tots `ok` |
| passed | Les proves d'abans de `xen-api` i `xen-motor` | Passen sense tocar-les, tret d'una línia de `start` a `cmd/xen-motor/main_test.go` |
| passed | Tres Xens: les quatre rutes per a cada compte arriben al seu motor i a cap altre | `TestThreeXens` |
| passed | Compte viu fora de la llista: 403 a cada ruta, cap socket obert | `TestThreeXens`, `TestCompte` |
| passed | `?xen=`, `?compte=`, `?motor=`: 400; capçaleres `X-Xen`, `X-Compte`, `X-Forwarded-User`: ignorades | `TestThreeXens` |
| passed | Cap referència de compte al log ni als errors | `TestThreeXens`, `TestLlista`, `TestFlagsLlista` |
| passed | Un motor aturat i un d'espatllat no afecten el que va bé | `TestOneXenDown` |
| passed | Llista: 20 fitxers incorrectes refusats (buida, repetits, fora de la carpeta, prefix de carpeta, punts, permisos, massa gran, massa Xens) | `TestLlista` |
| passed | Opcions: les dues formes alhora, mitja forma i cap forma donen l'error d'ús | `TestFlagsLlista`, `TestFlags` |
| passed | `--client`: l'usuari propi és servit; un altre rep `forbidden` a cada ordre i no s'escriu res | `TestClientOnly` |
| passed | Un procés d'un altre usuari del sistema (`setpriv`, UID 65534), amb el socket obert a tothom, és refusat; amb aquell UID com a client, servit | `TestClientOfAnotherUser` |
| passed | `--client` 0, negatiu o no numèric: error d'ús | `TestClientFlag` |
| passed | Mutacions: 10 regles trencades una a una (motor equivocat, compte fora de la llista, prefix, permisos, repetits, llista buida, dues formes, client sense comprovar, `--client 0`) | Les 10 fan fallar alguna prova (dues, perquè el servei arrenca i la prova no acaba) |
| not_run | `TestClientOfAnotherUser` al CI | Demana `root`, `setpriv` i `python3`; si el CI no és `root`, se salta. Es veurà a la PR |
| not_run | Dos motors amb usuaris diferents sota `systemd` | Tercera PR de la P1 i assaig de l'11/1 en una màquina virtual |
| not_run | Ruta `exporta` | No existeix encara (P2) |
| not_run | Res al VPS | No es desplega res fins al 13/1 |
