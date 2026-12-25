# S35: cap compte no gasta més de 10 dels 60 codis d'una hora

23/12/2026 · Linux, Go · Adreces sintètiques · [Troballa](https://github.com/qtorb/9xadn/issues/167#issuecomment-7999132534)

| Estat | Prova | Evidència |
|---|---|---|
| passed | `TestCodisPart` | 3 comptes gasten 5 codis, restableixen i en gasten 5 més. Després de restablir un altre cop ja no en reben cap fins a l'hora següent, sense avís a l'operador, i un quart compte rep el seu |
| passed | La mateixa prova amb el codi d'abans | Falla: l'onzè codi surt |
| passed | `TestCodisPartRestableix` | Qui ha gastat els 5 codis de l'hora i restableix la contrasenya entra tot seguit |
| passed | `go test ./identitat` i `./cmd/xen-id` | Els límits de 5 per hora i 15 per dia i compte no canvien |

**Límit:** amb 6 comptes encara es poden gastar els 60. Una xarxa només en pot crear 3 al dia (S19).
