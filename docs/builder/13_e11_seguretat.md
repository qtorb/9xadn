# 13 · E11 · Gate de seguretat al CI (CTO32.3 i CTO32.5)

20/12/2026 · Builder (Claude). L'encàrrec és el [doc 25 v2](../tech/25_pla_v0.1_provadors.md) §4, E11. Segueix el [doc 21](../tech/21_seguretat_per_disseny.md) §3 (llindar B) i §5.1 (opció A).

Albert el va encarregar el 20/12/2026 («Fes-la ara»), abans de decidir la CTO32, amb les recomanacions del CTO. Si la CTO32 canvia res, s'ajusta en aquesta mateixa PR. La continuació dels encàrrecs de la v0.1 és a `docs/builder/12_v01_encarrecs.md`.

## Què fa

- **Workflow nou, `Seguretat`.** Corre a cada PR, al costat de les altres feines, de manera que el CI no triga més. També corre cada dia a les 05:17 UTC a `main` i a mà. Fa aquestes comprovacions:
  - **`govulncheck`** (es mou aquí des de `verify`), a Go natiu i a WASM. Falla amb qualsevol vulnerabilitat que el codi cridi. Si només és al mòdul o al paquet, és un avís.
  - **`npm audit`**: falla amb gravetat alta o crítica. Una de moderada o baixa és un avís (s'ha de corregir en 30 dies).
  - **`gitleaks` 8.30.1** (SHA-256 comprovat): en una PR, revisa els seus commits; a l'execució diària, tot l'historial. Per als secrets no hi ha excepcions.
  - **SBOM CycloneDX** amb `syft` 1.58.0 (SHA-256 comprovat), que es desa 90 dies com a artefacte. En una PR, la llista de dependències noves respecte de la base es mostra al resum, però mai fa fallar res.
- **Workflow nou, `Revisió de seguretat`.** Si la PR toca un camí de `security/camins-sensibles.txt`, queda vermell fins que té l'etiqueta `seguretat-revisada`, que posa Albert després de llegir la revisió del CTO.
- **`cmd/xen-gate`**: decideix què falla a partir dels informes de `npm`, `govulncheck`, la llista de camins i els SBOM, i aplica les excepcions de `security/excepcions.json`.
- **`npm ci --ignore-scripts`** a `verify` i a `Seguretat`. S'ha comprovat que `esbuild` compila sense el seu script.
- **Accions fixades per SHA complet**, amb l'etiqueta en un comentari. **Dependabot** setmanal per a `github-actions`, `gomod` i `npm`.

## Decisions

| Decisió | Què | Per què |
|---|---|---|
| BUILDER143 | La seguretat va en dos workflows nous. `Seguretat` corre a les PR, cada dia i a mà. `Revisió de seguretat` corre també quan es posa o es treu una etiqueta | Posar l'etiqueta no ha de tornar a passar tota la seguretat. Cada dia surten vulnerabilitats noves sense que canviï el codi (A4) |
| BUILDER144 | Llindar B, aplicat per `cmd/xen-gate`. A Go, una vulnerabilitat «cridada» és la que té una traça que arriba a una funció. A npm, la que té gravetat `high` o `critical` | Doc 21 §3.3. La lògica és en Go i té proves, en lloc d'anar repartida en `jq` dins del YAML |
| BUILDER145 | `security/excepcions.json`: cada excepció porta l'identificador, el motiu, la frase d'aprovació d'Albert, una data d'inici i una de caducitat, amb 14 dies com a màxim entre totes dues. Si el fitxer està mal format, el CI falla. Quan una excepció caduca, la vulnerabilitat torna a fallar | Doc 21 §3.4 |
| BUILDER146 | `gitleaks` revisa els commits de la PR i, cada dia, tot l'historial, no un cop per setmana. Els falsos positius van a `.gitleaksignore`, i aquest fitxer es revisa a la PR | Revisar tot l'historial triga menys d'un segon (186 commits) |
| BUILDER147 | `npm ci --ignore-scripts` també a `verify` | És el vector més habitual dels paquets maliciosos, i la compilació no necessita cap script |
| BUILDER148 | Les accions es fixen a l'última versió de la major que ja es feia servir: `checkout` v6.1.0, `setup-go` v6.5.0 i `setup-node` v6.5.0. `upload-artifact` és v6.0.0. No es puja de versió major | Fixar no ha de canviar el comportament. Dependabot proposarà les versions noves en PR a part |
| BUILDER149 | L'SBOM es fa amb `syft dir:.`. Les dependències noves surten de comparar-lo amb l'SBOM de la base (un `git worktree` al commit base) | Doc 21 §3.2. Serveix també per a l'inventari de llicències |
| BUILDER150 | Camins sensibles (`security/camins-sensibles.txt`): els del doc 21 §5.1 més els del doc 25 (`font/`, `adapter/github/`, `adapter/model/`, `cmd/xen-motor/`, `cmd/xen-explica/`, `cmd/xen-api/`), `security/` i el mateix `cmd/xen-gate/` | El doc 25 §4 demana la revisió de seguretat per a fonts, credencials, el model, servidors, `deploy/` i el CI. El gate no s'ha de poder canviar sense revisió |
| BUILDER151 | `revisio-seguretat` compila `xen-gate` i llegeix `camins-sensibles.txt` des de la **base** (un `git worktree` al commit base), no des de la PR. Només mentre la base encara no té `xen-gate` (aquesta mateixa PR) es fa servir la còpia de la PR, i el resum ho diu | Petició del CTO (20/12/2026): una PR no pot canviar la regla que la jutja. La llista ja inclou `cmd/xen-gate/`, `security/` i `.github/` |
| BUILDER162 | `revisio-seguretat` corre amb `pull_request_target`: GitHub executa el workflow tal com és a la **base**, i el job compila `xen-gate` i llegeix `camins-sensibles.txt` d'un checkout de la base. No fa checkout, ni compila, ni executa res de la PR: només porta els seus objectes (`git fetch --no-tags origin refs/pull/N/head`) i en fa `git diff -z --no-renames --name-only BASE...HEAD`. Fora la reserva «la base encara no té xen-gate». En un `synchronize` l'etiqueta no compta (`xen-gate revisio ETIQUETES synchronize`) i una feina a part, amb `pull-requests: write`, la treu. `xen-gate revisio` llegeix l'entrada separada per NUL i refusa un camí entre cometes | Revisió del CTO a la PR 80 (punts 1–5) i missatge d'Albert del 21/12/2026: una PR no pot canviar la regla que la jutja, l'etiqueta no sobreviu a codi nou, i ni un canvi de nom ni un nom no ASCII amaguen un camí sensible. El repo és privat i el checkout no desa credencials: el `fetch` rep el token de només lectura per `GIT_CONFIG_*` (variables d'entorn), no com a argument |

## Què ha de fer Albert

- Activar les alertes de Dependabot a la configuració del repo.
- Si el pla de GitHub ho permet, protegir `main` i fer obligatòries les comprovacions `verify`, `lab`, `seguretat` i `revisio-seguretat`. Sense protecció, una comprovació vermella només avisa: no impedeix fusionar.
- Treure l'etiqueta `seguretat-revisada` i tornar-la a posar si la PR rep commits nous després de la revisió. L'etiqueta no es treu sola.

## Riscos

- **Etiqueta antiga.** Una PR amb l'etiqueta que rep un commit nou continua en verd. La mitigació és el punt anterior.
- **Fonts externes.** `govulncheck` necessita `vuln.go.dev`, i les eines es baixen de GitHub. Si una d'aquestes fonts falla, la feina queda vermella: millor això que un verd fals.
