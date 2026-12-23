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
| passed | Carpeta: què es proposa i què no, segons els fitxers de git; un «no» fa callar; aturat, no mira | `TestMira` |
| passed | Disc sencer, carpeta personal, carpetes l'una dins de l'altra i camins relatius, refusats | `TestTriaRefusa` |
| passed | Còpia: un sol ús, sense claus ni enllaços simbòlics, original intacte, apuntada | `TestCopia` |
| passed | Projecte canviat, sí caducat, organisme aturat, còpia tallada i registre tocat: cap còpia ni cap tros | `TestCopiaRefusa` |
| passed | Al navegador: triar carpetes, copiar un projecte i aturar una còpia d'1,5 GB a mitges | Guió manual amb Chromium a Linux |
| passed | Una subcarpeta o un fitxer que no es pot llegir: es diu, i el projecte no es copia. Abans quedava com a buida i la còpia constava com a feta. Amb els permisos de Linux, com a usuari sense privilegis | `TestCarpetaIllegible`, `TestSensePermis` |
| passed | Un projecte copiat amb la segona versió es torna a proposar | `TestCopiaAntiga` |
| not_run | Un fitxer obert per un altre programa a Windows | `TestFitxerBlocat`, a la feina `windows` del CI |
| not_run | Una carpeta de OneDrive o Google Drive de veritat | Cal un ordinador que en tingui |
| not_run | La mateixa prova anònima contra un repo públic | El contenidor només arriba als repos del projecte, i el seu proxy hi posa credencials |
| passed | Proves del pas 1 a Windows | Feina `windows` del CI, al commit `8a21757` |
| not_run | En un ordinador de veritat amb Windows o macOS | |
| not_run | El cicle de l'endemà amb el rellotge real; una màquina al núvol | Provat només amb rellotge simulat |
| not_run | Revisió de seguretat del CTO | Després d'obrir la beta amb compte |
