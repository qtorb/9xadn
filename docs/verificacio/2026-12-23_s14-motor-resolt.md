# Verificació · S14 i S16 · el motor d'una plaça amb organisme arrenca

23/12/2026 · branca `claude/s14-motor-resolt` · Linux, Go 1.26.12. Organismes SINTÈTICS. Troballes de la revisió independent (issue 167).

**S14 (alta).** En arrencar, `xen-motor` demanava la vista amb el nom de l'organisme buit en lloc del que acabava de trobar a la carpeta de la plaça. El motor d'una plaça que ja tenia organisme no arrencava: un reinici del servidor ho hauria deixat tot parat. Ara la comprovació d'arrencada fa servir el motor amb l'organisme trobat.

**S16.** L'usuari que hi ha a l'altra banda del socket es mira abans d'agafar una de les 8 connexions. Qui no és el client té 8 llocs propis per rebre «forbidden»; si són plens, se li tanca la connexió.

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l .`, `go vet ./...` | Nets |
| passed | `go test -race -count=1 . ./cmd/xen-motor ./cmd/xen-api` | `ok` |
| passed | El motor d'una plaça amb organisme arrenca, respon la vista i torna a arrencar després d'aturar-lo | `TestRunPlaceAmbOrganisme`. Executada aquí com a root: l'arrencada és la mateixa i la resposta és «forbidden», perquè root no pot ser client. La vista es comprova al CI, que no corre com a root |
| passed | La comprovació d'arrencada: plaça amb organisme, amb `--xen`, plaça buida, registre trencat i dos organismes | `TestArrenca` |
| passed | Amb 20 connexions d'un altre usuari obertes, el client rep resposta de seguida; 8 reben «forbidden» i 12 es tanquen | `TestRefusatsNoOcupen` |
| passed | Desfent cada correcció, les proves fallen | 5 mutacions. Una (no tancar la connexió refusada quan els llocs són plens) passava al principi: la prova s'ha reforçat i ara falla. Dues fan que un motor que no hauria d'arrencar arrenqui, i la prova es queda penjada en lloc de passar |
| not_run | Un reinici de debò amb systemd i organismes nascuts | El CTO el demana a l'assaig de la B9 |

Cap prova que ja hi era ha canviat.
