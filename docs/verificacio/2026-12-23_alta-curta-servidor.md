# Alta curta: la part del servidor

23/12/2026. Contracte: [docs/builder/53](../builder/53_alta_curta.md). Totes les adreces són sintètiques.

## Què s'ha comprovat

`go vet` i `go test` de `identitat`, `cmd/xen-id` i `adapter/correu/...`: passen.

| Condició | Prova |
|---|---|
| El compte neix amb el codi del correu, a la seva plaça i amb sessió | `identitat/alta_publica_test.go`, `TestAltaCurtaHTTP` |
| Codi: 10 minuts, 5 intents, un sol ús, lligat al repte; dos intents alhora només n'obren un | `TestCodiEntrada`, `TestCodiEntradaAlhora` |
| Límits: 5 codis per hora i 15 per dia i compte; 60 per hora entre tots, amb un avís a l'operador | `TestCodisLimit`, `TestCodisTopall` |
| 10 codis dolents en una hora bloquegen 15 minuts, i l'enllaç de contrasenya nova continua servint | `TestCodiBloqueig` |
| Un codi d'entrada no serveix per activar l'app, ni al revés | `TestCodisNoSIntercanvien` |
| Un compte amb app no rep mai cap codi per correu, i els d'administració no la poden treure | `TestAdministradorSempreTOTP`, `TestBaseDeRC1` |
| Un compte sense mode escrit no s'obre | `TestSenseMode` |
| Si el correu no es pot desar a la cua, no es respon 200 | `TestCodiNoEnviat`, `TestEntradaSenseCodi` |
| Sense compte, amb app i amb codis per correu: la mateixa resposta amb la contrasenya dolenta | `TestEnumeracio` |
| Cap codi ni enllaç als registres del servidor | `TestAltaCurtaHTTP` |
| Els correus: el codi al cos i mai a l'assumpte; caduquen a la cua quan caduca el codi | `TestRedactaSenseApp`, `cua_test.go` |

## Una base feta amb rc1

`cmd/xen-id/testdata/rc1.sql` és una base feta amb el codi de beta-rc1 (`bf5b780`), amb un compte d'administració a `x1` i un de públic a `b01`. `TestBaseDeRC1` l'obre amb el codi nou: contrasenya, app, codis de recuperació, plaça i sessió oberta continuen servint, i cap dels dos rep codis per correu.

## Tornar a rc1

Fet a mà amb el codi de les dues versions sobre la mateixa base, dins del banc de proves i no amb els binaris instal·lats:

1. rc2 crea un compte sense app.
2. rc1 l'obre amb la contrasenya bona: dona un repte, però cap codi no hi entra (401 i 500, sense galeta). En desar-lo n'esborra el camp `Segon`.
3. rc2 el torna a llegir: contrasenya bona, 401, i cap correu. Queda tancat, com diu el contracte.

## Què no s'ha comprovat aquí

- Les pantalles: van en una altra branca. Les proves de navegador d'aquesta encara esperen les pantalles velles, i se salten si no hi ha Playwright per a Python.
- L'assaig sencer a la màquina virtual, amb `deploy/assaig/prova.py` nou. El fa el fil del desplegament.
- Cap correu enviat de debò.
