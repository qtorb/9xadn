# Verificació · P1 (segona part) · més d'un compte a `xen-id`

- **Commit:** a0263c3, sobre `main` e267efc. Branca `claude/p1-mes-d-un-compte`.
- **Plataforma:** Linux amd64 (contenidor de la sessió). Go 1.26.12.
- **Dades:** comptes sintètics (`example.org`). Cap xarxa, cap correu enviat, cap dada real.
- Encàrrec: doc 31 del CTO, P1, punt 8. Detall: [doc 32 del Builder](../builder/32_p1_mes_d_un_compte.md).

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l identitat cmd/xen-id` | Cap fitxer |
| passed | `go vet ./...` | Sense avisos |
| passed | `go test -race -count=1 . ./cmd/xen-id ./identitat/...` | Tots `ok` |
| passed | Dos comptes per l'ordre `alta`, amb referències diferents; la mateixa adreça (també en majúscules) es refusa | `TestAltaVerifica` |
| passed | `compte --correu` escriu només la referència d'aquell compte; una adreça sense compte dona error sense repetir-la | `TestAltaVerifica` |
| passed | Dues sessions en un mateix servidor: contrasenya, segon factor, registre, canvi, sortida i restabliment d'un compte no toquen l'altre | `TestDosComptes` |
| passed | Mutacions: registre sense filtrar, adreça repetida acceptada, `alta` amb un sol compte, `compte --correu` que torna la primera referència | Les 4 fan fallar alguna prova |
| not_run | Temps d'espera d'una entrada mentre una altra calcula l'Argon2id | No mesurat |
| not_run | Res al VPS | No es desplega res |
