# Verificació · B2 (última part) · Bloqueig per adreça i IP (S4) i BUILDER214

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
| passed | 1.000 entrades dins d'una espera, 1.000 restabliments i 1.000 recuperacions contra un compte escriuen 5 entrades (les que canvien alguna cosa); cap entrada anterior del titular surt de la seva llista; passada l'hora, tres entrades amb el recompte i sense IP | `TestNoEsPotAmagarUnaEntrada` |
| passed | Cua: un restabliment arriba als 29 minuts i es llença als 31; `recuperacio_final` i `recuperacio_avis` arriben 36 hores després i es llencen a les 49 | `TestCuaCaduca` |
| passed | Cua: 400 restabliments l'omplen per a més restabliments, i encara hi caben 100 correus de seguretat; el topall total és 500, també després de reiniciar | `TestCuaPlena` |
| passed | Temps mínim: `entrada` (error, espera i cos il·legible), `restabliment` i `recuperacio`, amb compte i sense, no responen abans del mínim ni gaire després; `/api/estat` no espera; el servidor arrenca amb 1 s, 500 ms i 500 ms | `TestTempsMinim` (amb un mínim de 300 ms a la prova) |
| passed | `TancaSessions`: dues sessions i una entrada a mig fer deixen de valer; una entrada per compte afectat i una de resum; la cadena és vàlida; amb un desat i una anotació que fallen una vegada, ho torna a provar; un magatzem que no desa mai atura l'ordre amb error | `TestTancaSessions` |
| passed | `xen-id tanca-sessions`: sense `--clau` és un error d'ús; diu què ha tancat i deixa l'entrada al registre | `TestTancaSessionsOrdre` |
| passed | Mutacions: 39 regles trencades una a una | 38 fan fallar alguna prova. La que queda (esperar després d'escriure la capçalera en lloc d'abans) no canvia el que surt per la xarxa, perquè Go no envia la capçalera fins que el gestor acaba |
| not_run | `tanca-sessions` amb el servidor engegat en un altre procés | Provat amb un magatzem que falla com ho faria; no amb dos processos de veritat |
| not_run | Temps de resposta amb compte i sense amb l'Argon2id de producció | No mesurat |
| not_run | Memòria de la taula amb 20.000 entrades | Estimada, no mesurada |
| not_run | Res al VPS | No s'ha desplegat res |

Proves d'abans que he canviat: `TestCuaCaduca` i `TestCuaPlena` (reescrites per a la vida per plantilla i la reserva), `TestRegistreAmbMoltsComptes` i `TestVintIntentsAlhora` (comptaven una entrada per cada petició repetida), i a més `TestLimitIP` i `TestLimitIPv6` (enviaven 30 errors a una sola adreça sense compte, que ara espera; fan servir una adreça diferent a cada petició) i dues comprovacions de `identitat/panys_test.go` que llegien els errors del compte.
