# Verificació · B2 · correccions de la revisió de la PR 183

23/12/2026 · branca `claude/b2-tancament` · Linux, Go 1.26.12. Comptes SINTÈTICS.

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l .`, `go vet ./...` | Nets |
| passed | `go test -race -count=1 . ./identitat/... ./adapter/comptes/... ./cmd/xen-id` | `ok` a tots |
| passed | 10 errors repartits entre /64 d'un mateix /48 bloquegen aquell /48; el titular entra des d'un altre | `TestBloqueigPerBloc48` (per HTTP), `TestParellPerXarxa` |
| passed | Una contrasenya bona oblida els errors de la seva xarxa | `TestParellPerXarxa` |
| passed | 999 errors des de 999 xarxes no bloquegen l'adreça; 1.000 sí | `TestTopallMil`, `TestTopallPerAdreca` |
| passed | 50 contrasenyes errònies no escriuen cap entrada; el bloqueig amb correu, una amb la IP; el segon bloqueig del dia, cap | `TestContrasenyesErroniesAgregades` |
| passed | Les entrades agrupades no porten IP i la cadena del registre es verifica | `TestContrasenyesErroniesAgregades` |
| passed | La xarxa d'una adreça: IPv4, IPv6, la clau /64 de `xen-id`, i el que no és una adreça | `TestXarxaIntents` |
| passed | Obrir la base de dades 60 vegades mentre un altre procés hi escriu | `TestObreMentreEscriuen`; sense `_txlock=immediate` falla a la primera |
| passed | Dos processos desant alhora | `TestDosProcessosAlhora` |
| passed | Mutacions | 13 de 13 fan fallar alguna prova (2 després de reforçar les proves) |
| not_run | `tanca-sessions` amb el servidor de veritat engegat al VPS | B9 |
| not_run | Amb un bloc /48 de veritat a través de Caddy | B9 |

## Proves que ja hi eren i s'han canviat

- `identitat/registre_test.go`, `TestNoEsPotAmagarUnaEntrada`: esperava 5 entrades i ara 4, perquè la contrasenya errònia ja no n'escriu una de pròpia.
- `identitat/intents_test.go`, `TestTopallPerAdreca`: les adreces de prova arriben a 1.000.
- `cmd/xen-id/*_test.go`: els bancs de proves es munten amb `config(...)`, com el programa.
