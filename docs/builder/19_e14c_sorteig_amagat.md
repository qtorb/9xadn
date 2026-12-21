# 19 · E14c · Sorteig amagat fins al 13/1 (CTO62 bis)

21/12/2026 · Builder (Claude). L'encàrrec és l'E14c, la CTO62 bis, que Albert va aprovar el 21/12/2026. Objectiu: el sorteig de modes de la validació queda amagat fins al 13/1 i continua sent verificable. El registre i el doc 26 §1.3 els actualitza el CTO a la PR `claude/cto62-bis`.

Aquesta PR no toca el format del diari v2 ni els vectors. Totes les proves fan servir dades sintètiques.

## 1. Què canvia

| Peça | On | Què fa |
|---|---|---|
| Empremta | `projectes/sorteig.go` | `EncodeDigest` i `CheckDigest`: el SHA-256 dels bytes exactes de `sorteig.json`, en una línia en el format de `sha256sum` |
| `sorteig` | `cmd/xen-run/projectes.go` | Escriu `sorteig.json` amb permisos 0600 i `sorteig.json.sha256` amb 0644. No sobreescriu mai cap dels dos. Diu on és l'empremta, però no diu els modes |
| `cycle`, `tick`, `verify --sorteig` | `cmd/xen-run/projectes.go` | Abans de fer res, comproven el sorteig contra l'empremta. Si no coincideix, donen `sorteig_no_coincideix`. `tick` ho comprova abans de crear la font i abans de mirar si el Xen està en pausa: no fa cap petició, i un sorteig canviat no espera a la represa |
| Sortida a cegues | `printCycle`, `verifyV2` | Dins dels 14 dies, «cicle N: Y fallides, Z propostes», les accions i les propostes: cap mode ni cap nombre de peticions. `verify --sorteig` no diu els esdeveniments ni els nodes (BUILDER201). Fora dels 14 dies, com abans. `show` ja no deia ni el mode ni les peticions |
| Runbook | `docs/ops/01_vps_dia0.md` §12 | El sorteig i l'empremta abans del dia 1; `tick` amb `--sorteig`; durant els 14 dies, còpia diària `.9x` xifrada en lloc del `.tar.gz` en clar; la revelació del 13/1 |

## 2. Decisions del Builder (les aprova Albert; fusionar no les aprova)

| # | Decisió | Per què |
|---|---|---|
| BUILDER196 | `--empremta FITXER` és opcional. Sense l'opció, l'empremta és el fitxer del sorteig més `.sha256`, al seu costat. `--empremta` sense `--sorteig` dona un error d'ús | Al VPS, el servei troba l'empremta sense configurar res més. A la revelació, `verify --empremta validacio/sorteig.sha256` comprova el sorteig contra la còpia publicada al repo |
| BUILDER197 | L'empremta és una línia en el format de `sha256sum`: `<64 hex en minúscula>  sorteig.json` i un salt de línia final. `CheckDigest` compara només el hash, no el nom | **Ajusta el punt 1 de l'encàrrec**, que deia «el hex amb salt de línia final». Amb només el hex, el `sha256sum -c` del punt 6 no funciona. Com que el nom no es compara, el fitxer es pot desar com a `validacio/sorteig.sha256` |
| BUILDER198 | `sorteig.json` amb permisos 0600 i l'empremta amb 0644; els permisos s'apliquen amb `chmod` encara que l'`umask` sigui un altre. Si l'empremta ja existeix, `sorteig` respon `exists` abans de sortejar. Si no pot escriure l'empremta, esborra el sorteig | El sorteig es fa una sola vegada. Mentre no s'ha publicat res, es pot tornar a fer |
| BUILDER199 | La finestra a cegues depèn de `--sorteig`: dins dels seus 14 dies, la sortida no diu les peticions. Amb només `--mode`, el cicle no coneix el sorteig i les diu | Sense el sorteig, el programa no sap quins són els 14 dies. Per això el servei de la validació sempre ha de portar `--sorteig` (runbook §12.2) |
| BUILDER200 | Un sorteig sense empremta, o amb una empremta mal formada, també dona `sorteig_no_coincideix` | Si falta la comprovació, falla tancat |
| BUILDER201 | Amb `--sorteig`, i fins a l'últim dia del sorteig segons el rellotge, `verify` diu només «N cicles, P propostes, A accions», sense esdeveniments ni nodes. A partir de l'endemà de l'últim dia del sorteig, ho torna a dir tot | Un cicle `agenda` escriu `pas` i `torna` i un de `llista` no: la diferència d'un dia a l'altre delataria el mode. Albert ho va aprovar el 21/12 («Sí, amaga-les») |

## 3. Punts oberts (per al CTO)

- **`verify` sense `--sorteig`** dins dels 14 dies continua dient els esdeveniments i els nodes, perquè no sap quins són els 14 dies (com a la BUILDER199). Per això, el runbook §12.2 diu que durant la validació `verify` sempre ha de portar `--sorteig`.
- **Còpia automatitzada del proveïdor.** Porta el diari i `sorteig.json` en clar, com el VPS mateix. El runbook diu que no se'n restauri cap fins al 13/1.
- **El nou `xen-export`** (exporta com a `xen` amb `runuser`) està escrit però **no s'ha provat en un VPS**. Aquí només s'ha comprovat la sintaxi dels guions (`sh -n`).
