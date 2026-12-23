# Verificació · L'organisme a casa (`cmd/xen-casa`)

- **Base:** `main` (`9779975`). Linux amd64, Go 1.27.5, Chromium amb Playwright.
- **Dades:** repositori sintètic i GitHub fals a les proves. La prova al navegador va llegir `qtorb/9xadn` de veritat.

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l cmd arch_test.go`, `go vet` dels paquets tocats, també per a Windows | Nets |
| passed | `go test . ./cmd/xen-casa` | `ok` |
| passed | Neix, un sol cicle al dia, resposta i pausa; `VerificarV2` | `TestNeixIMira` |
| passed | Sense xarxa o sense quota no es desa cap cicle, i es torna a provar | `TestSenseGitHubNoDesaRes` |
| passed | Anada i tornada entre dues carpetes, amb un cicle a cadascuna, frase dolenta i byte canviat refusats | `TestDAnadaITornada` |
| passed | Dues vides separades no s'ajunten; un altre organisme no se substitueix; un de despert no entra | `TestDosCaminsNoSAjunten` |
| passed | Una arribada tallada s'acaba o es descarta | `TestArribadaTallada` |
| passed | Altres `Host`, orígens i tipus refusats; només loopback | `TestPorta`, `TestNomesLoopback` |
| passed | Dos programes engegats: neix al primer, surt en un fitxer i arriba al segon, al navegador | Guió manual amb Chromium |
| not_run | La mateixa prova anònima contra un repo públic | El contenidor només arriba als repos del projecte, i el seu proxy hi posa credencials |
| not_run | En un ordinador de veritat amb Windows o macOS | Les proves del paquet s'afegeixen a la feina `windows` del CI |
| not_run | El cicle de l'endemà amb el rellotge real; una màquina al núvol | Provat només amb rellotge simulat |
| not_run | Revisió de seguretat del CTO | Després d'obrir la beta amb compte |
