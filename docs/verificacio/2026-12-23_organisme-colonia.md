# Verificació · l'organisme que descobreix, es replica i actua

- **Commit:** el d'aquesta PR, sobre `main` 96c271a.
- **Plataforma:** Linux amd64 (contenidor de la sessió). Go 1.27.5.
- **Dades:** les proves fan servir repos sintètics locals i un GitHub fals. L'execució real ha llegit els repos d'Albert i ha obert tres incidències.

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l colonia cmd/organisme` | Cap fitxer |
| passed | `go vet ./...` | Sense avisos |
| passed | `go test ./...` | Tots `ok`; els darrers canvis de `cmd/organisme`, amb les proves del paquet i `arch_test` |
| passed | Una regla només entra si avui es compleix literalment, dins del territori i amb la porta oberta | `TestAprovaEsLaFrontera` |
| passed | Calla si està en pausa, si el fill està aturat, si la regla ha caducat o si un repo no es pot llegir | `TestPontNomesAmbProves` |
| passed | Mai a la branca principal, mai en un repo públic, mai fora del repo | `TestActua` |
| passed | El registre tocat es detecta; el que s'ha desfet no es torna a obrir | `TestRegistre` |
| passed | Ordres de la web: demanar no toca res, el cicle les compleix o les refusa amb resposta, i una pausa val abans de mirar res; una altra instància continua amb la mateixa carpeta | `TestOrdres` |
| passed | Execució real: 15 repos des d'un de sol, 3 fills, 3 incidències (una ja convertida en PR) | rosmarops-vigil#1397, 9xadn#182, 9xadn#184 |
| passed | Obrir una PR de veritat en una branca `organisme/…` (permís d'Albert, 23/12) | 9xadn#186, que tanca la incidència 184 quan es fusioni |
| not_run | Un model que proposi regles | Encara no hi és: les tres regles les ha proposades la sessió de l'Advisor |
| not_run | Continuar en una altra màquina de veritat; res al VPS | No es desplega res |
