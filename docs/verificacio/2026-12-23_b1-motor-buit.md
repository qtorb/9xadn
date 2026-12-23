# Verificació · B1 · El motor d'una plaça arrenca buit

23/12/2026 · branca `claude/b1-motor-buit` · Linux, Go 1.26.12. Tots els organismes de les proves són sintètics.

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l cmd`, `go vet ./...` | Nets |
| passed | `go test -race -count=1 . ./cmd/xen-api ./cmd/xen-motor` | Tots tres `ok` |
| passed | Plaça buida: les quatre ordres responen `sense_organisme` i no deixen cap fitxer a la carpeta | `TestEmptyPlace` |
| passed | Neix un organisme a la carpeta: el mateix motor, sense reiniciar, en dona la mateixa vista que amb `--xen` | `TestEmptyPlace` |
| passed | Fitxers i carpetes que no són un `XenID` no compten com a organisme | `TestEmptyPlace` |
| passed | Dos organismes: `refused` amb el motor engegat, i el motor no arrenca | `TestEmptyPlace`, `TestRunPlace` |
| passed | Plaça que es buida: torna a `sense_organisme` | `TestEmptyPlace` |
| passed | El motor de veritat (`run`) obre el socket sobre una carpeta buida, respon i s'atura amb sortida 0 | `TestRunPlace` |
| passed | `--sorteig` sense `--xen`: error d'ús. `--xen` sobre una carpeta buida: no arrenca (`no_xen`), com abans | `TestRunPlace` |
| passed | `xen-api`: `sense_organisme` del motor surt com a 409 amb el mateix codi | `TestMotorCodes` |
| passed | Mutacions: 8 regles trencades una a una | 7 fan fallar alguna prova. La vuitena era una condició redundant (amb `--xen` no es pot donar mai) i s'ha tret del codi |
| not_run | El motor sota `systemd`, amb la plantilla de la plaça | No hi ha plantilla encara (B9) ni `systemd` en marxa en aquesta sessió |
| not_run | Memòria amb 50 motors engegats | Es mesura amb les plantilles (doc 33 §1) |
| not_run | L'app amb `sense_organisme` | La pantalla és de B4 |
