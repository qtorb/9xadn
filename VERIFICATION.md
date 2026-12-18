# Verificación local · Individu

Linux amd64, Go 1.25.5, Node 24.22.3, npm 11.19.1, Python 3.12, Playwright 1.62.0, Chromium 156.0.8078.79. Fixtures sintéticos.

| Estado | Comando o prueba | Evidencia |
|---|---|---|
| passed | npm ci && npm audit && npm run build | 0 avisos de vulnerabilidad npm, compilación WASM, TypeScript estricto y bundle |
| passed | go vet ./... y GOOS=js GOARCH=wasm go vet ./cmd/web | Sin diagnósticos |
| passed | go test -race ./... | TestReplay, TestReject y semillas de fuzz, sin carreras detectadas en núcleo |
| passed | go test ./core -fuzz FuzzParse -fuzztime 3s -parallel 2 | 101526 ejecuciones |
| passed | GOOS=js GOARCH=wasm govulncheck ./... | v1.11.0, 0 vulnerabilidades alcanzables detectadas. 4 avisos en paquetes importados y 49 en módulos, sin llamadas detectadas a los símbolos afectados |
| passed | CHROMIUM=/usr/bin/chromium python3 e2e.py | 360 y 1366 px, nacimiento, guardar, afinidad 70 → 73, recarga offline, copia, borrado, rechazo de frase errónea y recuperación de UUID y afinidad sin red externa |
| not_run | Dispositivos físicos, instalación nativa, Safari, piloto y medición energética | Sin evidencia disponible |

Para ejecutar E2E instala playwright==1.62.0 y Chromium. Alternativamente usa python3 -m playwright install chromium y omite CHROMIUM. La prueba sirve dist en loopback temporal.

Fallos iniciales corregidos y repetidos: extracción de metadatos Git en el worktree (buildvcs desactivado), JSX clásico sin React global (runtime automático) y selector incompleto de afinidad en E2E. El estado remoto de CI se consulta en el PR. Protección de rama no modificada.
