# Verificació · B7 · L'avís de la recuperació no menteix si el servidor falla

23/12/2026 · branca `claude/project-thread-pozfh4` · Linux, Go 1.27.5, Chromium amb Playwright 1.62.0 (Python). Compte SINTÈTIC.

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | Amb un 500, l'app diu que ha fallat; amb un 202, que arribaran els passos | `TestEnllacosAlNavegador`. Amb el `xen.js` d'abans, la prova falla |
| passed | `go test -race -count=1 . ./cmd/xen-id` | `ok` |
| not_run | Contra un servidor que falla de veritat | La resposta 500 la posa la prova |
