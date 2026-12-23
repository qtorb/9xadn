# Verificació · B2 (setena part) · Bloqueig per adreça i IP (S4) i BUILDER214

23/12/2026 · branca `claude/b2-bloqueig-ip` · Linux, Go 1.26.12. Comptes sintètics; les IP són adreces de documentació. Hash de proves (`argon2id.Lleuger`), no el de producció.

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l .`, `go vet ./...` | Nets |
| passed | `go test -race -count=1 . ./identitat/... ./adapter/comptes/... ./cmd/xen-id` | Tots `ok` |
| passed | Una IP bloquejada: el titular entra a l'acte des d'una altra IP; la IP bloquejada rep espera; als 15 minuts s'acaba | `TestBloqueigPerIP` |
| passed | L'escenari de la revisió (una IP, 12 intents per minut, 24 hores): el titular, des d'una altra IP, és refusat 0 vegades de 1.440 i rep 1 correu de bloqueig (abans: 1.412 de 1.416 i 75 correus) | `TestUnaIPNoDeixaForaElTitular` |
| passed | L'endemà, un correu més com a màxim; la cadena del registre és vàlida | `TestUnaIPNoDeixaForaElTitular` |
| passed | Amb compte i sense: 60 intents amb el rellotge mogut entremig donen el mateix error i la mateixa espera a cada pas, fins al bloqueig | `TestAmbCompteOSenseResponIgual` |
| passed | Per HTTP: entrada (error, espera, bloqueig), restabliment i recuperació responen igual amb compte i sense: codi, cos, capçaleres i `Retry-After` | `TestEnumeracio` |
| passed | Una contrasenya bona neteja els errors de la seva IP i no els d'una altra | `TestEncertNetejaElSeuParell` |
| passed | 100 errors des de 100 IP bloquegen l'adreça 15 minuts per a tothom, amb compte o sense; un sol correu | `TestTopallPerAdreca` |
| passed | Taula de 50: 400 adreces no la fan créixer, s'oblida la més vella i la més nova es compta; una hora després es buida | `TestTaulaDIntentsAcotada` |
| passed | Vint intents alhora contra un compte: un sol hash lent i un sol error comptat (prova d'abans, adaptada) | `TestVintIntentsAlhora` |
| passed | Mutacions: 20 regles trencades una a una | Totes fan fallar alguna prova |
| not_run | Temps de resposta amb compte i sense amb l'Argon2id de producció | No mesurat |
| not_run | Memòria de la taula amb 20.000 entrades | Estimada, no mesurada |
| not_run | Res al VPS | No s'ha desplegat res |

Proves d'abans que he canviat: `TestLimitIP` i `TestLimitIPv6` (enviaven 30 errors a una sola adreça sense compte, que ara espera; fan servir una adreça diferent a cada petició) i dues comprovacions de `identitat/panys_test.go` que llegien els errors del compte.
