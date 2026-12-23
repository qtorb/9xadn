# Verificació · B2 (segona part) · Un pany per compte

23/12/2026 · branca `claude/b2-bloqueig-per-compte` · Linux, Go 1.26.12, contenidor de 4 nuclis. Tots els comptes de les proves són sintètics (`example.org`).

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l identitat cmd`, `go vet ./...` | Nets |
| passed | `go test -race -count=1 . ./identitat/... ./adapter/comptes/... ./cmd/xen-id` | Tots `ok`, sense cap cursa |
| passed | 20 contrasenyes dolentes alhora a un compte: 1 comprovada i comptada, 19 amb espera, cap conflicte de versió, el càlcul lent corre 1 vegada | `TestVintIntentsAlhora` |
| passed | Amb quatre entrades aturades dins del càlcul lent, 50 `Sessio` d'un altre compte responen en menys de 100 ms cadascuna, i demanar un restabliment tampoc espera | `TestUnCompteNoAturaUnAltre` |
| passed | La sessió del compte que s'està comprovant sí que espera | `TestUnCompteNoAturaUnAltre` |
| passed | Amb la cua plena, una entrada rep `ErrSaturat` de seguida, amb compte, sense compte i amb una adreça mal escrita; no es compta cap fallada; 25 refusos no gasten cap lloc de la cua | `TestCuaDEntradesLimitada` |
| passed | 16 comptes escrivint alhora al registre, 400 entrades: hi són totes i la cadena és bona | `TestRegistreAmbMoltsComptes` |
| passed | S5: 9 codis dolents amb sessió i contrasenya, amb una entrada bona entremig cada vegada; el desè bloqueja i envia `avis_segon_factor`; durant el bloqueig ni el codi bo val | `TestSegonFactorAmbSessio` |
| passed | `ErrSaturat` surt com a 503 `ocupat` amb `Retry-After`, mai com a contrasenya dolenta | `TestSaturat` |
| passed | Mesura amb Argon2id de veritat i quatre entrades en curs: `Sessio` passa de 567 ms (mediana) a 0,16 ms | Prova de mesura d'un sol ús, no és al repositori. Contenidor, no el VPS |
| passed | Mutacions: 11 regles trencades una a una | Totes fan fallar alguna prova. Dues van sobreviure al primer intent (el lloc de la cua que no es torna i el pany del registre); ara tenen prova |
| not_run | La prova que tanca S1: un `Correu` que triga 5 s, 20 entrades alhora i `Sessio` en menys de 100 ms | Depèn de la cua de correus, a la PR següent. Avui un correu lent atura el seu compte, no els altres |
| not_run | Prova d'enumeració per temps (S6) | Mateixa dependència |
| not_run | Res al VPS | No s'ha desplegat res |
