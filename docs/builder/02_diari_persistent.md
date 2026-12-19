# 02 · Diari persistent i represa (B2) · lliurament del Builder

19/12/2026 · Builder (Claude). Encàrrec: [docs/tech/07](../tech/07_encarrec_builder_02.md), aprovat per Albert (CTO-E02). Emmagatzematge en fitxers locals segons la CTO4, decidida per Albert el 19/12/2026 (el diari i les observacions; el `.9x` v2 queda per a B6). **Tots els resultats són sintètics**: graf `explore/testdata/graph/synthetic-v1.json`, QID ficticis, sense xarxa.

## Què fa

- **Ports a `explore/ports.go`:** `Graph.Observe(ctx, qids)`, `Journal` (`Create`, `Load`, `Append` i `Lock`), `Clock.Today()` i errors constants (`ErrNoXen`, `ErrExists`, `ErrStale`, `ErrBusy`).
- **Adaptadors:**
  - `adapter/journal/memory`: per a les proves; desa els mateixos bytes que el disc.
  - `adapter/journal/files`: diari en fitxers locals.
  - `adapter/clock/fixed`: rellotge fix.
  - `adapter/fixture`: ara accepta el `ctx`.
- **Casos d'ús a `app/`:** `CrearXen`, `Ancorar`, `ExecutarCicle(ctx, …)`, `Pausar`, `Reprendre` i `Verificar`. També hi ha `Cicle(ctx, …)`, el cicle en memòria amb la signatura de la BUILDER12 més el `ctx`.
- **`cmd/xen-run`**, amb les ordres `new`, `anchor`, `cycle --day N`, `pause`, `resume`, `verify` i `show`. Només compon el fixture, els fitxers i el rellotge fix: no conté codi de xarxa, i `arch_test.go` ho comprova sobre tot el que importa.
- **Disposició al disc:**
  - `<data>/<XenID>/trajectory.json`: JSON canònic. La versió és el SHA-256 d'aquest fitxer.
  - `<data>/<XenID>/obs/<sha256>.json`: una observació per fitxer, en JSON canònic.
  - `<data>/<XenID>/lock`: només existeix mentre algú escriu.

## Què no fa

No hi ha xarxa, ni adaptadors de Wikidata o Wikipedia, ni `Pages` ni `Writer`, ni `.9x` v2, ni Lab, ni rellotge del sistema, ni programació diària, ni feedback per CLI, ni IA. No toca `core/`, `lab/`, `discovery/`, la PWA, la marca ni el GTM.

La BUILDER14 (pressupost en peticions declarades, `usades + CallMax ≤ pressupost`) i la BUILDER15 (una entitat ja coneguda no es torna a demanar) no canvien, tal com va demanar Albert fins al dia 3.

## Decisions BUILDER19–BUILDER32

Totes estan **proposades**. Les decideix Albert; fusionar la PR no n'aprova cap.

| ID | Decisió | Motiu |
|---|---|---|
| BUILDER19 | **El pressupost i el cost de cada crida queden al diari.** `Event.Budget` va al primer esdeveniment de cada cicle (entre 1 i `MaxBudget`) i a cap altre. `Event.Req` guarda el cost que ha declarat cada crida acceptada, en ordre, al mateix esdeveniment que en porta les observacions. El domini comprova que cada crida es podia pagar abans de fer-la, que `Req` és coherent amb `Obs` i que un `pressupost` només surt quan `usades + CallMax > Budget`. El contracte continua sent `Version` 1: no hi havia cap diari desat abans d'aquest canvi | La CTO demanava el pressupost. Amb la BUILDER14 sense canvis, la decisió d'aturar-se depèn del cost declarat de cada crida: sense aquest cost, `Verificar` no pot reproduir un `sense_troballa/pressupost`. El cost d'una crida fallida no es desa al diari, però surt a `Result.Requests` |
| BUILDER20 | **`Graph.Observe` rep el `ctx`.** `explore` importa `context` només a `ports.go`, i la prova de puresa ho comprova. El cicle mira el `ctx` abans de cada crida i també després, abans de mirar la resposta. Si s'ha cancel·lat, el resultat és `ErrInterrupted` i no s'escriu res | Una font HTTP (B4) necessita poder ser cancel·lada. Mirar el `ctx` després de la crida evita que una crida tallada es converteixi en `font_fallida`, encara que la font hagi retornat un error o dades |
| BUILDER21 | **Port `Journal`:** `Create(t)`, `Load(xenID) (Trajectory, Store, version, err)`, `Append(xenID, expected, anchors, events, obs)` i `Lock(xenID)` | Respecte del 06 §4: cal `Create` per escriure la capçalera, i `Append` porta les àncores perquè viuen a `Trajectory.Anchors` i no als esdeveniments. `Load` retorna el diari ja validat i no els bytes. El repartiment de responsabilitats no canvia |
| BUILDER22 | **Àncores diferides.** Una trajectòria pot començar sense àncores. Una àncora s'aplica a partir del primer cicle que comença amb `seq ≥ Seq`. N'hi pot haver com a màxim una esperant: `Ancorar` retorna `ErrAnchorWaiting` si ja n'hi ha una. Una àncora no pot caure dins d'un cicle | `new` i `anchor` són ordres separades. Abans, la primera àncora havia de tenir `Seq = 1` i no podia haver-hi esdeveniments (pausa) entre `Ancorar` i el cicle |
| BUILDER23 | **La pausa és un estat del domini.** `pausa` només s'admet si el Xen no està en pausa, i `represa` només si hi està. Mentre està en pausa no s'obre cap cicle (`Replay`, `Begin`), i `ExecutarCicle` retorna `ErrPaused` | C6. Fins ara, `pausa` i `represa` només es validaven com a esdeveniments buits |
| BUILDER24 | **Un cicle per dia.** Si el darrer cicle ja és del dia del `Clock`, `ExecutarCicle` retorna `Skipped` sense error i sense escriure res | C4. El número de cicle el calcula el cas d'ús (`LastCycle + 1`), i no el passa la persona |
| BUILDER25 | **`Verificar` torna a executar el mateix bucle (`run`) del cicle real.** Ho fa amb una font interna que només serveix fets desats: les observacions que referencien els esdeveniments del cicle, el cost desat de cada crida i, si el cicle va acabar en `font_fallida`, aquella fallada. Una crida que el diari no registra dona una `font_fallida` que no coincideix amb el diari. Al final es comparen els bytes del diari reconstruït amb els del desat | Sense cap font real, només amb el que hi ha desat. **Límit:** les observacions, els costos i els missatges d'error són fets desats. `Verificar` comprova les decisions que se'n deriven, però no pot demostrar els fets. Un missatge de `font_fallida` canviat passa la verificació (hi ha una prova que ho documenta). Les observacions estan protegides pel seu hash |
| BUILDER26 | **`CrearXen` llegeix `Life.DNA` (l'ADN de naixement) amb `core.Parse`**, i no els trets que han evolucionat. No desa el nom ni els esdeveniments del Life. `app` pot importar `core` (regla 5 del 06 §2), i `arch_test.go` ho permet només a `app` | El 02 §4 diu «còpia del Life». Si s'hagués de fer servir l'ADN que ha evolucionat, ho ha de dir el CTO |
| BUILDER27 | `app.Cicle(ctx, t, store, g, day, cycle, budget)` conserva el cicle en memòria (BUILDER12 més el `ctx`), i `app.ExecutarCicle(ctx, j, g, c, xenID, budget)` és la versió amb `Journal` i `Clock` | Les proves de l'encàrrec 01 i el Lab (B3) no necessiten cap diari |
| BUILDER28 | **`explore.Extend(t, store, anchors, events, obs)`** és la validació pura de qualsevol escriptura: el resultat ha de passar `Replay`, i cada observació nova ha de ser vàlida i estar referenciada per un esdeveniment nou. Tots dos adaptadors la fan servir | Cap adaptador pot desar un diari invàlid, i la regla no es duplica |
| BUILDER29 | **`Lock` és al port.** Els casos d'ús el mantenen des de `Load` fins a `Append`. Si qui crida `Append` no té el bloqueig, `Append` l'agafa per si sol | C4: dos processos no executen mai el mateix cicle, cosa que amb xarxa (B4) seria gastar peticions. La versió esperada (C5) continua protegint l'escriptura |
| BUILDER30 | **Un bloqueig orfe no es trenca mai automàticament.** L'ordre falla amb `busy` i la persona esborra `<data>/<XenID>/lock` després de comprovar que no hi ha cap `xen-run` en marxa | Com que les escriptures són atòmiques, un bloqueig orfe no implica cap diari corrupte. Trencar-lo per antiguitat necessitaria un rellotge i podria deixar escriure dos processos alhora |
| BUILDER31 | **Fitxers:** tot l'accés passa per un `os.Root` sobre `--data`. Es rebutgen els enllaços simbòlics (fitxers i carpetes), qualsevol fitxer que no sigui regular i els fitxers que superen els límits (4 MB el diari i `MaxObservationBytes` cada observació). `trajectory.json` ha de ser JSON canònic. Les observacions s'escriuen abans que `trajectory.json`: si el procés cau entre una cosa i l'altra, queden observacions sense referenciar, que `Load` ignora, i el diari anterior queda intacte. El fitxer temporal té un nom fix (`.tmp`), que és lliure perquè hi ha el bloqueig; si en queda un d'una caiguda, s'esborra | Escriptura atòmica (C8) i res fora de la carpeta de dades (C9) |
| BUILDER32 | **`xen-run`:** `--data` per defecte és `os.UserConfigDir()/9xadn/xens`, fora del repositori. `--day` és obligatori per als cicles: el rellotge fix el pren d'aquí. El pressupost per defecte és 60, la proposta de la CTO9, encara no decidida. `--fixture` apunta per defecte al graf sintètic i s'ha d'executar des de l'arrel del repositori. Els errors surten com a codi (`busy`, `paused`, `no_xen`, `verify_mismatch (seq N)`…), mai amb el missatge intern | C9: als registres només hi ha codis d'error i números de seqüència |

## Criteris d'acceptació (resultats sintètics)

| # | Estat | Prova i resultat |
|---|---|---|
| C1 | passed / CI | `go vet ./...` i `go test -race ./...` passen en local. `govulncheck` corre al CI. No hi ha cap dependència fora de la biblioteca estàndard |
| C2 | passed | `TestPersistAcrossProcesses`: `new`, `anchor` i 3 cicles en 5 processos (el binari de prova es torna a executar a si mateix) donen els mateixos 69 fitxers, byte a byte, que la mateixa feina en un sol procés. Resultat: 22 esdeveniments i 68 observacions. També hi ha `TestPersistence` (memòria) i `TestRoundTrip` (fitxers) |
| C3 | passed | `TestInterrupt`: es cancel·la abans de la primera crida i a cadascuna de les 5 crides del cicle 2, de dues maneres (amb una font que s'atura i amb una que respon igualment). Són 12 execucions: en totes, el diari queda igual, no apareix cap `font_fallida` i tornar a executar el cicle dona el mateix resultat que l'execució contínua |
| C4 | passed | `TestNoDuplicates` (memòria) i `TestNoDuplicateCycles` (CLI): un segon cicle el mateix dia surt amb 0 i no escriu res. Dos processos alhora: un acaba bé i l'altre surt amb `busy`; queda un sol cicle 2 i `verify` passa. `TestLock` (fitxers): amb el bloqueig agafat, `cycle` i `pause` fallen amb `busy` i no escriuen res. Amb un bloqueig orfe passa el mateix fins que s'esborra |
| C5 | passed | `TestStaleVersion` (memòria i fitxers): un `Append` amb una versió antiga dona `ErrStale` i no escriu res. La versió és el SHA-256 del diari canònic |
| C6 | passed | `TestPause`: en pausa, no s'executa cap cicle en 3 dies i no s'escriu res. Una `represa` sense `pausa` i una segona `pausa` es rebutgen. `pausa` i `represa` queden al diari i `Verificar` les accepta |
| C7 | passed | `TestVerify`: verifica 5 cicles (amb troballa o silenci, una `font_fallida`, un `pressupost`, pausa i represa, i una segona àncora): 34 esdeveniments i 52 observacions sense cap font. Detecta un byte canviat en una observació, una observació que falta, uns `Cands` i uns `Ties` canviats que `Replay` accepta, i un `Budget` canviat |
| C8 | passed | `TestHostileFiles` (13 casos: diari truncat, buit o corrupte, hash que no correspon, un byte canviat, observació que falta, enllaç simbòlic a `trajectory.json`, a una observació, a la carpeta `obs` i a la del Xen, fitxers massa grans, i diari que és una carpeta). Tots donen `ErrDamaged` o `ErrUnsafe`, sense pànic ni cap fitxer modificat, ni a dins ni a fora de la carpeta. `TestCrashBeforeRename`: una fallada simulada entre el fitxer temporal i el `rename`, tant a `trajectory.json` com a una observació, deixa el diari anterior intacte i cap `.tmp`, i l'escriptura següent funciona |
| C9 | passed | `TestPermissions`: 69 fitxers amb 0600 i carpetes amb 0700. No s'escriu res fora de `--data` i no queda cap `lock` ni `.tmp`. `TestLogs`: 8 errors de la CLI, tots amb el format `xen-run: codi`, sense el text de l'àncora, cap etiqueta ni cap ruta |
| C10 | passed | `arch_test.go` cobreix `app`, `adapter/journal/*`, `adapter/clock/*` i `cmd/xen-run`, i recorre tot el que importa `cmd/xen-run` dins del projecte. Comprovat a la inversa: falla amb `net/http` a `cmd/xen-run`, amb `net` a `adapter/clock/fixed`, amb `adapter/journal/files` important `memory` i amb `app` important `adapter/fixture`. Les injeccions s'han desfet i no s'ha desat res |

## Riscos i coses obertes

- **Fets i no decisions.** `Verificar` no pot demostrar les observacions, els costos ni els missatges d'error desats (BUILDER25). Les observacions estan protegides pel hash; els costos i els missatges, no.
- **Contracte v1 ampliat sense canviar de versió** (BUILDER19). És correcte mentre no hi hagi cap diari desat d'abans. Si el CTO prefereix `Version: 2`, és un canvi petit.
- **Sistemes operatius.** Només s'ha provat a Linux. El `fsync` de carpetes i els permisos 0600/0700 no s'han provat a Windows ni a macOS.
- **Enllaços simbòlics.** Entre el `Lstat` i l'`Open` hi ha una finestra (TOCTOU). L'`os.Root` impedeix sortir de `--data`, però un enllaç col·locat just en aquell moment dins la carpeta es podria seguir. Ho considero acceptable per a un ús local per part d'una sola persona.
- **Interrupció.** Una font que no respecta el `ctx` acaba la crida, però el resultat es descarta. Les peticions ja fetes compten a `Result.Requests` i no al diari.
- **Pressupost per defecte de 60** (CTO9, encara proposada). La BUILDER14 canvia a B4, tal com indica la revisió del CTO.
- **Observacions sense referenciar** després d'una caiguda: no s'esborren. No fan cap mal, però ocupen espai.
