# Verificació · B2 (tercera part) · Cua de correus

23/12/2026 · branca `claude/b2-cua-correus` · Linux, Go 1.26.12, contenidor de 4 nuclis. Tots els correus i comptes de les proves són sintètics (`example.org`, enllaços inventats).

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l adapter cmd`, `go vet ./...` | Nets |
| passed | `go test -race -count=1 . ./adapter/correu/... ./identitat/... ./cmd/xen-id` | Tots `ok` |
| passed | **La prova que tanca S1:** servidor de correu de 5 s, 40 peticions alhora (20 amb compte i 20 sense) que demanen un restabliment, i 50 `Sessio` d'un altre compte: cap sessió passa de 100 ms i cap petició espera el correu | `TestCorreuLentNoAturaNingu` |
| passed | Els 20 correus queden en espera o enviant-se, cap de perdut | `TestCorreuLentNoAturaNingu` |
| passed | **S6:** amb un servidor de correu de 800 ms, restabliment i recuperació responen en menys de 200 ms amb compte i sense | `TestTempsNoDiuSiHiHaCompte` |
| passed | Al disc: fitxers 0600, sense l'enllaç, l'adreça ni el tipus de correu en clar | `TestCua` |
| passed | Els correus surten sencers i per ordre, i la carpeta queda buida | `TestCua` |
| passed | Reinici amb correus en espera: surten després | `TestCuaReinici` |
| passed | Un correu que falla dues vegades surt al tercer intent, després de les dues esperes, i els de darrere no l'esperen | `TestCuaReintents` |
| passed | Esperes entre intents: 5, 10, 20, 40, 80, 160 s i després 5 min | `TestEsperaDe` |
| passed | Un correu de més d'una hora es descarta i no s'envia | `TestCuaCaduca` |
| passed | El correu 501 és refusat, també després d'un reinici | `TestCuaPlena` |
| passed | Fitxer alterat, fitxer copiat amb un altre nom i fitxer xifrat amb una altra clau: descartats, mai enviats. Altres fitxers de la carpeta: ignorats | `TestCuaFitxersEstranys` |
| passed | Una carpeta 0755 o un fitxer com a carpeta: refusats, i `xen-id serveix` no arrenca | `TestCuaFitxersEstranys`, `TestCuaDirOberta` |
| passed | El log no porta cap adreça ni cap enllaç | `TestCuaReintents` |
| passed | Mutacions: 12 regles de la cua trencades una a una | Totes fan fallar alguna prova. Una va sobreviure al primer intent (reintentar de seguida) i la prova ara mesura l'espera |
| not_run | `xen-id serveix --cua-dir` sencer, amb el treballador engegat pel servidor | Només està provat que refusa una carpeta oberta. El treballador i el servei estan provats junts, però muntats per la prova, no per `serveix` |
| not_run | SMTP de veritat | No hi ha servidor de correu en aquesta sessió |
| not_run | Res al VPS | No s'ha desplegat res |
