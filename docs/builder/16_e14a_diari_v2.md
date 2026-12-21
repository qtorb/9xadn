# 16 · E14a · Diari v2, detectors i mode llista

21/12/2026 · Builder (Claude). Encàrrec E14a del [doc 26](../tech/26_diari_v2_projectes.md) §3 (opció B, dividida en E14a i E14b). Albert: «CTO65 i CTO66 aprovades tal com estan al doc 26» i «Aprovo CTO65 i CTO66 (opció B) tal com són a la PR 83. Pots començar l'E14a.»

Tots els repositoris, issues, PR, alertes i fitxers de les proves són **sintètics** (`sintetic/alfa`, `sintetic/beta`). Cap lectura real de GitHub en aquesta PR.

## 1. Què hi ha

| Peça | On | Què fa |
|---|---|---|
| Contracte v2 | `projectes/types.go`, `journal.go`, `node.go` | Capçalera, esdeveniments i nodes del §1.1–§1.4. Lectors estrictes: cap camp desconegut, forma canònica, i cada tipus d'esdeveniment només amb els seus camps (`exactFields`) |
| Regles | `projectes/rules.go` | `projectes-v1` (pressupost 40, llista, pesos de relació). El hash va a la capçalera |
| Traducció | `projectes/github.go` | Resposta de GitHub → nodes, amb el retall del §1.2: no es descodifica cap `patch` ni cap cos; d'una issue només en surten els camins que el cicle ja ha vist en commits i la marca `xen-proposta` |
| Detectors | `detect/` | Els 4 de `detectors-v1` (CTO66), el límit de 3 per cicle, l'ordre per llavor i els silencis |
| Diari a fitxers | `adapter/journal/files/v2.go` | `CreateV2`, `LoadV2`, `AppendV2`; els nodes a `obs/<sha256>.json` |
| Casos d'ús | `app/projectes.go` | `CrearProjectes`, `CicleLlista`, `VerificarV2` |
| CLI | `cmd/xen-run/projectes.go` | `crea --graph projectes --font github:OWNER/REPO …`, `cycle --gravacio`, `tick`, `verify`, `show` |
| `.9x` | `adapter/journal/files/portable.go` | `exporta` i `importa` d'un diari v2, byte a byte (E17) |
| Vector | `app/testdata/trajectory-v2/` | Dues gravacions sintètiques, dos cicles amb una resposta entre ells, i el diari que en surt |

## 2. El cicle `llista`

Per a cada repositori, per ordre:

1. `GET /repos/{o}/{r}`: el node `repo` i la branca per defecte (que no es desa).
2. `GET …/actions/runs?branch=<per defecte>&per_page=30`.
3. `GET …/commits?since=<dia−7>&per_page=30` i el detall dels 5 primers (els més nous): només els noms dels fitxers.
4. `GET …/pulls?state=open&per_page=30`.
5. `GET …/issues?state=open&since=<dia−7>&per_page=30` (les PR que hi surten se salten).
6. `GET …/dependabot/alerts?state=open&per_page=30`.

Cada petició és una `lectura` amb els hash dels nodes, o una `font_fallida` amb un codi. Quan el pressupost (40) s'acaba, la darrera lectura porta `Reason: pressupost` i no se'n fa cap més. Després, els detectors, i `proposta` (com a màxim 3) o `sense_troballa cap_detector`. Tot el cicle s'escriu de cop. Si s'interromp, no s'escriu res.

`verify` torna a passar els detectors per cada cicle amb els nodes del diari i les respostes anteriors al cicle, sense cap font. Les propostes han de ser les mateixes, camp a camp.

## 3. Com provar-ho (sense xarxa)

```bash
xen-run crea  --data /tmp/x --graph projectes --font github:sintetic/alfa --font github:sintetic/beta
```

```bash
xen-run cycle --data /tmp/x --xen ID --day 20808 --gravacio app/testdata/trajectory-v2/recording-1.json
```

```bash
xen-run verify --data /tmp/x --xen ID
```

```bash
xen-run show --data /tmp/x --xen ID
```

`tick` llegeix `api.github.com` (només GET, CTO51) amb el token de la credencial de systemd `github-token`. Sense credencial, llegeix com a anònim (només repos públics) i ho avisa per la sortida d'error (`sense_token`). No s'ha fet cap lectura real.

## 4. Decisions del Builder (d'Albert; fusionar no les aprova)

| # | Decisió | Per què |
|---|---|---|
| BUILDER163 | `crea` passa les fonts a minúscules, les ordena i en treu les repetides | GitHub no distingeix majúscules als noms. Un sol ID per repo |
| BUILDER164 | `CreateV2` fa servir la carpeta `.crea`, com el `crea` v1: una carpeta de dades té un sol Xen | La mateixa regla que CTO39 i MARCA3 |
| BUILDER165 | El node `run` porta l'atribut `workflow` (l'ID numèric) | `ci_vermell` agrupa per workflow sense llegir-ne el nom |
| BUILDER166 | Títols, `Rev` i textos: cap caràcter de control ni de format (Cf). La traducció els canvia per espais i talla a 255 bytes | Un títol no pot amagar text (p. ex. U+202E) ni seqüències de terminal a `show` |
| BUILDER167 | Valors de `projectes-v1` que el doc 26 no fixa: pesos de relació (te_issue 70, te_pr 80, cita_fitxer 60, te_execucio 90, execucio_de 50, te_alerta 90, te_commit 60, toca_fitxer 50), preferències (si 250, no_ara 0, soroll −250, màx. 1000) i fórmules copiades d'`explore.RulesV1` | Hi són perquè el hash de regles no canviï a l'E14b. El CTO els confirma (revisió de la PR 91); després del primer cicle real, qualsevol canvi és una taula nova. El mode `llista` no els fa servir |
| BUILDER168 | Una proposta amb resposta `si` no es repeteix fins que el node canvia (`Rev`), sense límit de dies | Ja s'ha acceptat; repetir-la seria soroll |
| BUILDER169 | Els camins d'una issue són només els que el cicle ha vist en els fitxers dels commits | El cos d'una issue no és de confiança: no pot fer aparèixer cap camí ni text al diari |
| BUILDER170 | `Marker` de la proposta = 12 hex de SHA-256(`"xen-proposta|"` + XenID + `"|"` + seq). El node `issue` porta la marca que hi troba, només si és la darrera línia exacta `xen-proposta: <12 hex>` | Així l'E14b reconeix una issue creada per una proposta sense desar cap text |
| BUILDER171 | `font_fallida` porta només un codi (`no_gravat`, `resposta_invalida`, `font`), mai el missatge. També pot portar `Reason: pressupost` | Un missatge podria portar dades. Una petició fallida també gasta pressupost |
| BUILDER172 | El mode `agenda` es refusa fins a l'E14b. El vector ja porta una `resposta`, escrita directament (l'ordre arriba amb l'E14b) | Validar només el que ja existeix |
| BUILDER173 | El `Rev` del node `repo` és l'`ETag` de la resposta | Cap detector el fa servir; és una marca de canvi. Si no n'hi ha, buit |
| BUILDER174 | `Day` refusa dates que no existeixen (30 de febrer); `since` és la mitjanit UTC del dia −7 | La traducció ha de ser exacta |
| BUILDER175 | `cycle --gravacio FILE --day N` llegeix una gravació (cap xarxa). `tick` llegeix GitHub amb el dia del rellotge del sistema | La mateixa divisió que la v1: `cycle` per provar, `tick` per al dia a dia |
| BUILDER176 | `show` i la sortida de `cycle` no mostren títols: només IDs, detectors, camps i marques | Res del contingut d'un repo surt per pantalla ni als registres del servei |
| BUILDER178 | `xen-run` arriba a la xarxa per dues portes: `adapter/wikidata` (ja hi era) i `adapter/github` (només GET a `api.github.com`, rutes i repos de la llista, CTO51). `TestArchitecture` ho comprova | El doc 26 §1.5 fa llegir GitHub a cada cicle (40 peticions). Sense aquesta porta, la F4 i la F5 no tindrien cicles reals. **Canvi de connectivitat: el revisa el CTO** |
| BUILDER177 | Les ordres v1 (`pause`, `resume`, `anchor`, `feedback`, …) sobre un diari v2 donen `journal_v2` | Pausa i represa v2 arriben amb l'E14b |

## 5. Què no fa (encara)

- Mode `agenda`, `xen-run resposta`, l'esdeveniment `accio` des del cicle i la prova amb issues trampa: E14b (24/12).
- Cap lectura real d'`api.github.com`.
- El vector té 2 cicles en `llista` i una `resposta`; el cicle en `agenda` i l'`accio` que demana el §1.6 s'hi afegeixen a l'E14b (el format queda fixat després del primer cicle real, no abans).
- `tick` v2 no escriu l'informe diari a `reports/` (el format és de la v1).
- `fonts`, `pausa` i `represa` es validen però cap ordre els escriu encara.
