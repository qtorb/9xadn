# Verificació · P1 (tercera part, a) · plantilles de `deploy/pilot/`

- **Commit:** 3b266a2, sobre `main` e267efc. Branca `claude/p1-plantilles`.
- **Plataforma:** Linux amd64 (contenidor de la sessió, com a `root`, sense `systemd` en marxa). Go 1.26.12, systemd 255, nftables.
- **Dades:** cap. Els exemples són sintètics.
- Encàrrec: doc 31 del CTO, P1, punts 1, 2, 6 i 7. Detall: [doc 33 del Builder](../builder/33_p1_plantilles.md).

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l cmd/xen-run`, `go vet ./cmd/xen-run` | Nets |
| passed | `go test -count=1 ./cmd/xen-run -run TestPilot` | `ok` |
| passed | El motor de la plantilla té totes les línies d'enduriment de `deploy/e21/xen-motor.service`, tret de `PrivateUsers=yes`; el cicle, totes les de `deploy/xen.service` | `TestPilotUnits` |
| passed | El cicle no porta credencial, token ni `xen-explica`; cada unitat només escriu a la carpeta del seu Xen | `TestPilotUnits` |
| passed | El tallafoc i la comprovació de `xen@.service` anomenen el mateix interval, de 256 UID | `TestPilotUIDs` |
| passed | `systemd-analyze verify` accepta les plantilles i els dos fitxers d'ampliació, i refusa un temporitzador sense hora | `TestPilotSystemd` |
| passed | `nft -c -f` de la taula de l'E21 amb la cadena nova a dins | A mà: sintaxi correcta |
| passed | Un servidor dins d'un espai d'usuaris privat veu un client de l'UID 1234 com a 65534 | A mà, amb `unshare --user` i `setpriv`: «peer uid seen: 65534» |
| passed | Amb `XEN_API_UID` buit, `xen-motor --client ""` no arrenca (codi 2) | A mà, amb el binari de la PR 156 |
| passed | Mutacions: 8 regles trencades una a una (sense `drop`, interval més ample, `PrivateUsers` de tornada, sense `--client`, temporitzador amb hora, sense dependència del tallafoc, token compartit, comprovació d'UID més ampla) | Les 8 fan fallar `TestPilot…` |
| not_run | Les unitats en marxa sota `systemd` | Aquesta sessió no en té. Assaig a la màquina virtual |
| not_run | Un motor no pot llegir la carpeta d'un altre ni parlar amb el seu socket, amb `systemd` de veritat | El mateix |
| not_run | El tallafoc carregat i un usuari de l'interval sortint per un port que no és el 443 | El mateix |
| not_run | Un cicle de tres repos sense token, comptant peticions | No mesurat |
| not_run | Res al VPS | No es desplega res |
