# Verificació · Carpeta de traspàs (`docs/traspas`)

23/12/2026 · Només documents, sobre `main` a `cf05cdb`. Cap canvi de codi.

| Estat | Prova | Evidència |
|---|---|---|
| passed | Enllaços i àncores relatius dels vuit documents | Guió propi: 0 de trencats |
| passed | Cerca de tokens, claus privades, claus SSH, claus `age`, adreces IP i correus | Cap secret ni cap IP. Correus: només els de `9xadn.com` que ja eren al repositori i els d'exemple dels pegats |
| passed | `git apply --check` dels tres pegats | S34 i proves amagades, sobre `cf05cdb`; retocs d'Avui, sobre `d4dde59` |
| passed | `go test .` | `ok` |
| not_run | Les llistes de «Reiniciar de zero» | Surten dels runbooks; ningú no les ha executat senceres |
| not_run | Proves dels tres pegats | Hi són com a còpia, sense revisar |
| blocked | Dades que només té el CTO | Marcades «Pendent» als documents |
