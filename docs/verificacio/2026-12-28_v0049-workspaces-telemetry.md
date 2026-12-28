# v0.04.9: espais de treball, barra lateral i 10 esdeveniments tancats

- Branca: `cursor/v0049-workspaces-telemetry-6eea` (des de `main` `fa70cdf`, v0.04.8)
- Abast: `versioApp` `0.04.9`; workspaces locals amb migració `personal`; barra lateral agrupada; telemetria Umami de 10 esdeveniments tancats, sense identificador d'instal·lació, amb `channel` i còpia local `last-telemetry.json`. Les mètriques anònimes es mantenen actives per defecte (opt-out).

| Comprovació | Estat | Com |
|---|---|---|
| `versioApp`, User-Agent i winres `0.04.9` | passed | `TestVersioApp0049`, `TestVersioApp0049Estat`, `TestVersionNumeric` |
| `GET /api/estat` exposa `versio: "0.04.9"` | passed | `TestVersioApp0049Estat` |
| Workspace per defecte `personal` / `Personal`; organismes sense `workspace_id` hi pertanyen | passed | `TestWorkspacesDefecteIMigracio` |
| CRUD de workspaces, reanomenar, moure organisme | passed | `TestWorkspacesCRUDIAillament`, `TestWorkspacesMouOrganisme` |
| No es pot esborrar Personal; un espai no buit exigeix confirmació | passed | `TestWorkspacesDeleteProteccio` |
| Validació de nom, XSS, Origin/CSRF, Host, Content-Type PATCH | passed | `TestWorkspacesValidacioIOrigen` |
| Workspace buit: nota, regla i exploració no toquen un organisme d'un altre espai (HTTP 409) | passed | `TestWorkspaceBuitNoTocaAltreEspai` |
| `workspace_id` desconegut o invàlid en crear organisme → 400 i cap alta | passed | `TestCreaOrganismeWorkspaceInvalid` |
| Pas de rèplica de fons idle no emet `replication_done`; Sync now sí | passed | `TestReplicaFonsIdleNoTelemetria` |
| Barra: selector d'espai, grups Organism/System, peu `9xADN v0.04.9` | passed | `TestPanellV0049Sidebar`; panell local 1280x720 sense scroll de barra |
| Llista tancada de telemetria: rebutja nom, clau, text lliure i nom d'organisme | passed | `TestLlistaTancadaRebutja`, `TestTelemetriaClosedListNode` |
| Cubs d'edat `0`, `1`, `2-6`, `7-29`, `30+`; `app_day` un cop per dia; no s'envia `first_run_date` | passed | `TestCubEdat`, `TestArrencaFirstRunIAppDay` |
| `channel: internal` per `XEN_TELEMETRY_CHANNEL` o fitxer `telemetry-internal` | passed | `TestCanalInternal`, `TestTelemetriaCanalInternalFitxer` |
| `last-telemetry.json` 0600 amb el payload exacte | passed | `TestPerDefecteActivaOptOut`, `TestTelemetriaEsdevenimentsOrganismes` |
| Opt-out: zero enviaments i zero `last-telemetry.json` | passed | `TestZeroEnviamentEnOptOutNiTanSolsOptOut`, `TestTelemetriaAPIEstatIToggle` |
| Producció no envia durant les proves | passed | `TestProduccioNoEnviaDurantProves`, `TestTelemetriaProduccioMaiDurantProves` |
| `go test -race ./...` | passed | Linux, 648 s |
| `go vet ./...` | passed | |
| `xen-node` Windows GUI (`-H=windowsgui`), macOS amd64/arm64, Linux amd64 | passed | `file` confirma PE GUI |
| Panell local 1280x720 i 390 px: workspaces, idiomes EN/CA/ES, interruptor de mètriques | passed | Chrome headless contra `127.0.0.1:8790` |
| Revisió en un PC Windows i un Mac reals | not_run | compilat, no executat en aquests sistemes |
| Revisió de seguretat creuada Windows/macOS | not_run | la PR queda oberta per a aquesta revisió |
