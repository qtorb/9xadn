# Verificación de 9xadn v0.1.0-alpha

18 de diciembre de 2026. Ejecución local en Debian 13, Linux 6.18.64 amd64, UID 1000, Go 1.25.5, AMD EPYC 9V74. Solo datos sintéticos y directorios temporales. Las comprobaciones de GitHub Actions se asocian al commit en el [PR 1](https://github.com/qtorb/9xadn/pull/1/checks). No se distribuyen ejecutables.

## Reproducción desde la raíz

```bash
make build vet
bash scripts/check.sh
go test -race -v -count=1 ./...
make e2e
bash scripts/negative.sh
go test -fuzz FuzzContribution -parallel 2 -fuzztime 5s ./internal/domain/contribution
go test -fuzz FuzzInventory -parallel 2 -fuzztime 5s ./internal/domain/strict
go test -bench Sort -benchmem ./internal/domain/snapshot
python3 scripts/measure.py
GOOS=windows GOARCH=amd64 go build -o bin/windows/ ./cmd/...
GOOS=darwin GOARCH=amd64 go build -o bin/darwin/ ./cmd/...
trace=$(mktemp)
strace -f -qq -e trace=network -e inject=socket:error=EACCES -e signal=none -o "$trace" bash scripts/e2e.sh
test ! -s "$trace"
```

Build, vet, dependencias, 29 pruebas Go con detector de carreras sin omisiones, E2E y control negativo **passed**. El control negativo exige el fallo de observe con salida 2 al sustituir el fixture en una copia temporal. Fuzzing **passed** en dos sesiones breves de 182.017 ejecuciones de aportación y 90.299 de inventario. Los cuatro esquemas se comprobaron con jsonschema Draft 2020-12 contra sus ejemplos válidos. El primer control local de dependencias falló al incluir los analizadores de texto transitivos de html/template. Tras revisar el árbol se permitieron exclusivamente net/url y net/netip dentro de net y se repitió el control con éxito.

## Aceptación

| Prueba | Estado | Evidencia |
|---|---|---|
| T01 | passed | E2E con socket bloqueado por strace |
| T02 | passed | TestClassify y Codex en E2E |
| T03 | passed | TestClassify y Synthetic en E2E |
| T04 | passed | TestAmbiguous |
| T05 | passed | E2E comprueba read desconocido |
| T06 | passed | E2E verifica directorio vacío tras rechazo |
| T07 | passed | TestLimitsAndNoOverwrite, TestRejectOversize y archivo de 65.537 bytes en E2E |
| T08 | passed | TestMultiInstanceVersionChange, TestAddedRemovedProducts y compare en E2E |
| T09 | passed | TestReview y cancelación con salida 5 en E2E |
| T10 | passed | E2E compara el cuerpo mostrado byte a byte con la copia y comprueba claves |
| T11 | passed | TestImportDedupConflict y recuento activo E2E |
| T12 | passed | E2E cambia entorno manteniendo ID y exige conflict |
| T13 | passed | invalid.json y salida 2 |
| T14 | passed | TestSuppressionAndOrder con diez aportaciones vacías |
| T15 | passed | TestSuppressionAndOrder verifica escape de script en HTML |
| T16 | passed | TestWriteErrorNoPartial, TestRollbackAndCorruption y TestLimitsAndNoOverwrite |
| T17 | passed | E2E cancela, confirma y verifica la instantánea restante |
| T18 | passed | Cero llamadas de red en la traza del E2E Linux |
| T19 | passed | UID 1000, prueba de permisos 0555 sin omisión |
| T20 | passed | TestSmallCohortSuppressed, TestPerCellSuppression y TestSuppressionAndOrder en ambos formatos |
| T21 | blocked | Faltan tres equipos voluntarios con inventarios reales y aportaciones aprobadas |
| T22 | passed | TestDeterministicOrder y TestSuppressionAndOrder con orden inverso |

H0 preparado. H1 y H3 superan las puertas sintéticas locales. H2 supera T09 y T10 y la revisión técnica de campos, pendiente de aprobación de privacidad por Albert. H4 bloqueado por T21. Las trazas solo cubren el flujo ensayado. No se demuestra representatividad, crecimiento autónomo ni unicidad de participantes.

## Revisión técnica

| ID | Estado local | Control |
|---|---|---|
| R01 | passed | make e2e obligatorio y control negativo en CI |
| R02 | passed | Filtrado antes de JSON y HTML, sin etiquetas reservadas. Inferencias residuales en ADR 001 |
| R03 | passed | Estado transaccional y rollback del lote por error de acceso |
| R04 | passed | Contadores sin rutas, comprobación de stderr y estado en E2E |
| R05 | passed | Mes UTC de captura y lista cerrada de campos |
| R06 | passed | Una serialización y confirmación de la misma propuesta |
| R07 | passed | Pruebas ejecutadas, sin simular T21 |
| R08 | passed | Lstat, lectura limitada, validación estricta, fuzzing |
| R09 | passed | Claves completas precalculadas y benchmark comparativo |
| R10 | passed | E2E extrae snapshot_id y comprueba duplicate y conflict |
| R11 | passed | UID sin privilegios y escritura fallida verificada |
| R12 | passed | E2E verifica salidas 2, 3 y 4 y TestRollbackAndCorruption cubre corrupción |
| R13 | passed | Informe idéntico tras invertir el orden con fecha fija |
| R14 | passed | Medición de 1.000 entradas |
| R15 | passed | scripts/check.sh, TestReview en memoria y adaptadores en directorios temporales |

## Mediciones y límites

Una ejecución de observe --save con 1.000 entradas sintéticas Codex y versiones distintas, salida a /dev/null, tardó 0,01674 s de pared incluyendo arranque, validación, clasificación y escritura. RSS máximo del proceso hijo según wait4 de Linux de 10.112 KiB. La medición puede incluir el coste inicial heredado del lanzador. Ordenar 1.000 entradas en BenchmarkSort costó 571.161 ns/op y 3.005 asignaciones frente a 6.207.906 ns/op y 41.585 asignaciones del comparador original. No son garantías.

| Plataforma amd64 | Build | Ejecución | aadn bytes | aadn-observatory bytes |
|---|---|---|---:|---:|
| Linux | passed | passed | 3.933.833 | 5.718.482 |
| Windows | passed | not_run | 4.062.720 | 5.845.504 |
| macOS | passed | not_run | 3.985.680 | 5.795.520 |

go list -m all devolvió solo aadn. Escaneo especializado de secretos y vulnerabilidades, SBOM y firma de artefactos **not_run**. Pendientes antes de distribución junto con revisión de licencia y seguridad. No se ha aprobado publicación. Véase [ADR 001](docs/adr/001-integracion.md) para procedencia, migración y riesgos.
