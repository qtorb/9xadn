# 07 · Encàrrec 02 per al Builder · Diari persistent i represa (B2)

19/12/2026 · CTO (Claude) · Estat: **aprovat per Albert el 19/12/2026** («aprovat»; vegeu CTO-E02 al [registre](../brand/03_Registre_decisions.md)). La part d'emmagatzematge de la CTO4 es va aprovar el mateix dia: fitxers locals a l'ordinador d'Albert, en una carpeta configurable. Condicions d'inici, ja complertes:

1. ~~la PR 16 (encàrrec 01, B1) estigui fusionada~~ **Fet el 19/12/2026.** La PR 16 es va fusionar amb la segona versió del Builder (`e60b020`), que ja aplica els cinc canvis de la [revisió del CTO](https://github.com/qtorb/9xadn/pull/16#pullrequestreview-6422294389). No cal cap encàrrec de correcció. Les decisions BUILDER2 i BUILDER12–18 continuen **proposades**: fusionar no les aprova;
2. ~~Albert aprovi aquest encàrrec i la part d'emmagatzematge de la [CTO4](03_decisions_proposades.md#cto4)~~ **Fet el 19/12/2026.** El diari i les observacions per hash es desen en fitxers locals, en una carpeta configurable. El format `.9x` v2 de la CTO4 queda per a B6.

**No hi ha xarxa.** No depèn de CTO2 ni de CTO3. Tot funciona sobre `adapter/fixture`.

Disseny de referència: [02 §4](02_motor_exploracio.md#4-model-de-dades-de-la-trajectòria) (diari i observacions), [06 §4–§6](06_arquitectura_hexagonal.md#4-ports-de-sortida) (ports `Journal` i `Clock`, cas d'ús `Verificar`) i [04](04_sprint_autonomia_7_dies.md) (increment B2).

## Objectiu

Que la trajectòria d'un Xen es conservi al disc d'una execució del programa a l'altra. Interrompre un cicle i reprendre'l ha de donar el mateix diari, byte a byte, que una execució contínua. A més, el diari s'ha de poder verificar des de zero sense cap font, només amb el que hi ha desat.

## Abast

**Dins:**

1. **Ports a `explore/ports.go`:**
   - `Journal`: `Load(xenID) (Trajectory, ObsStore, version string, err)` i `Append(xenID, expected string, events []Event, obs []Observation) (version string, err)`. Si la versió esperada no coincideix, l'escriptura es rebutja.
   - `Clock`: `Today() int`.
   - Els noms es poden ajustar si es justifica, però no el repartiment de responsabilitats (06 §4).
2. **`adapter/journal/memory`**, per a les proves.
3. **`adapter/journal/files`**, amb aquesta estructura:
   - `<dir>/<XenID>/trajectory.json` amb el JSON canònic.
   - `<dir>/<XenID>/obs/<sha256>.json`, una observació per fitxer, adreçada pel seu hash.
   - Escriptura atòmica: fitxer temporal, `fsync`, `rename` i `fsync` del directori.
   - La versió és el SHA-256 de `trajectory.json`.
   - Un fitxer de bloqueig creat amb `O_EXCL` impedeix que dos processos escriguin alhora. El Builder proposa què fer amb un bloqueig orfe.
   - Permisos 0700 per als directoris i 0600 per als fitxers. Rebutja els enllaços simbòlics i els fitxers per sobre dels límits del contracte (4 MB el diari, `MaxObservationBytes` cada observació).
   - En carregar, comprova que el hash de cada observació coincideix amb el nom del fitxer.
4. **`adapter/clock/fixed`**. El rellotge del sistema arriba amb B5.
5. **Casos d'ús a `app/`:**
   - `CrearXen`: llegeix un Life v1 amb `core.Parse` (només lectura, CTO5) i en treu l'`ID` i l'ADN. Fixa `Seed = DefaultSeed(ID)`.
   - `Ancorar`: rep un QID i el text literal, amb `By = "person"`. La cerca de candidats de la CTO6 queda per a B4.
   - `ExecutarCicle(ctx, …)`: parteix de la signatura actual, `ExecutarCicle(t, store, g, day, cycle, budget) (Trajectory, Store, error)` (BUILDER12), i hi afegeix el `ctx` i el `Journal`. En acabar el cicle, desa amb un sol `Append` els esdeveniments i totes les observacions llegides. Si el `ctx` es cancel·la, el cicle no escriu res i retorna `ErrInterrupted`, que mai no es converteix en `font_fallida`.
   - `Pausar` i `Reprendre`: esdeveniments `pausa` i `represa`. Mentre el Xen està en pausa no s'executa cap cicle.
   - `Verificar`: tornar a executar cada cicle des de la trajectòria buida, amb un adaptador `Graph` que només serveix observacions desades, i comparar el resultat byte a byte.
6. **`cmd/xen-run`**, amb les ordres `new`, `anchor`, `cycle --day N`, `pause`, `resume`, `verify` i `show`. `show` mostra en text cada pas, amb la propietat, el desglossament i el camí de cada troballa. Només hi ha l'adaptador `fixture`: aquest binari no conté cap codi de xarxa. Les dades viuen fora del repositori (`--data`, per defecte un directori de l'usuari) i s'afegeix el que calgui a `.gitignore`.
7. **Ajust del contracte que cal per verificar** (es registra com a BUILDERn i el reviso). Que cada esdeveniment referenciï les observacions que ha fet servir ja ho resol BUILDER18. Queda pendent això:
   - El pressupost de cada cicle ha de quedar al diari: un camp nou o el primer esdeveniment del cicle. Sense aquesta dada, un `sense_troballa/pressupost` no es pot reproduir.
8. **`arch_test.go`**: s'hi afegeixen `app/`, `adapter/journal/*`, `adapter/clock/*` i `cmd/xen-run`. `cmd/xen-run` no pot importar `net` ni `net/http`.
9. **VERIFICATION.md i CI.** Tots els resultats s'etiqueten com a **sintètics**.

**Fora:** xarxa i adaptadors de Wikidata i Wikipedia (B4); `Pages` i `Writer`; `.9x` v2 (B6); Lab (B3); rellotge real, programació diària i feedback per CLI (B5); IA; qualsevol canvi a `core/`, `lab/`, `discovery/`, `app.tsx` o `storage.ts`; marca, UX/UI i GTM.

## Criteris d'acceptació

| # | Criteri |
|---|---|
| C1 | `go vet ./...`, `go test -race ./...` i `govulncheck ./...` passen. Cap dependència fora de la biblioteca estàndard |
| C2 | **Persistència:** `new`, `anchor` i 3 cicles en 3 processos diferents donen el mateix `trajectory.json` i el mateix conjunt d'observacions que 3 cicles en un sol procés |
| C3 | **Interrupció:** si es cancel·la el `ctx` a cada crida *k* del port `Graph` d'un cicle, el diari no canvia, no apareix cap `font_fallida` i tornar a executar el cicle dona el mateix resultat que l'execució contínua |
| C4 | **Sense duplicats:** `cycle --day N` executat dues vegades produeix un sol cicle, i la segona vegada surt sense error i sense escriure res. Si dos processos executen el cicle alhora, un acaba bé, l'altre falla pel bloqueig i el diari queda vàlid |
| C5 | **Concurrència optimista:** un `Append` amb una versió antiga es rebutja i no escriu res |
| C6 | **Pausa:** mentre el Xen està en pausa, no s'executa cap cicle. `pausa` i `represa` queden al diari i `Verificar` les accepta |
| C7 | **Verificació:** `verify` reprodueix el diari byte a byte només amb el que hi ha desat. Detecta un byte canviat en una observació, un esdeveniment modificat i una observació que falta |
| C8 | **Fitxers hostils:** un diari truncat, un JSON corrupte, una observació amb un hash que no correspon, un enllaç simbòlic o un fitxer massa gran donen un error clar, sense pànic i sense sobreescriure res. S'ha de provar també una fallada simulada entre l'escriptura del fitxer temporal i el `rename` |
| C9 | **Privacitat:** permisos 0600/0700, res escrit fora del directori de dades i, als registres, només QID i codis d'error |
| C10 | **Arquitectura:** `arch_test.go` cobreix els paquets nous i falla si `cmd/xen-run` importa `net/http` o si un adaptador n'importa un altre (comprova-ho a la PR afegint l'import temporalment, sense desar-ho) |

## Proves que s'esperen

`TestPersistAcrossProcesses` (C2; pot fer servir `os/exec` amb el binari, o instàncies separades de l'adaptador sobre el mateix directori), `TestInterrupt` (C3), `TestNoDuplicates` (C4), `TestStaleVersion` (C5), `TestPause` (C6), `TestVerify` (C7), `TestHostileFiles` (C8), `TestPermissions` (C9) i `TestArchitecture` ampliat (C10).

## Lliurament

- Una sola PR contra `main` des d'una branca nova creada a partir de `main` **després** de fusionar B1.
- A la descripció: què fa, què no fa, les decisions BUILDERn (comencen a BUILDER12) i els resultats.
- VERIFICATION.md amb `passed`, `failed`, `blocked` o `not_run`.
- Sense distribució pública.

## Què miraré a la revisió

Que interrompre un cicle no es pugui confondre mai amb una font fallida, que l'escriptura sigui atòmica de debò, que `Verificar` no faci servir cap font, i que el domini continuï sense E/S.

**Memòria cau (BUILDER15).** A B2 es manté així: una entitat ja coneguda no es torna a demanar. Com i quan es refresca una entitat amb Wikidata real es decideix a B4.

## Després d'aquest encàrrec

**Cal corregir el port `Graph` abans de B4 (ho farà el CTO).** El contracte actual demana els entrants (`In`) de **cada** QID que es consulta, però el sostre `CallMax = 2` (BUILDER14) suposa una sola cerca d'entrants per crida. Amb Wikidata, un lot de 50 candidats costaria 1 lectura més 50 cerques. Segons el 02 §3.7, només cal cercar els entrants del node que s'expandeix. Abans de l'encàrrec de B4 actualitzaré el 06 §4 perquè `Need` distingeixi les entitats que només cal llegir de la que cal expandir. A B2 no afecta res, perquè el fixture ja porta els entrants.

| Increment | Xarxa | Decisions que cal tenir preses |
|---|---|---|
| B3 · Lab de graf | No | Cap. Pot anar en paral·lel a B2 |
| B4 · Adaptadors de Wikidata i Wikipedia amb gravació | **Sí, la primera del projecte** | **CTO2**, CTO6 i CTO11 (calibratge amb àncores reservades) |
| B5 · Runner diari | Sí (fa servir B4) | **CTO3** (on corre) i CTO9 (pressupost) |
