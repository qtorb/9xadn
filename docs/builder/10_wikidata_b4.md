# 10 · Wikidata real, preferència per grup i mostra gravada · lliurament del Builder (encàrrec 09, B4)

19/12/2026 · Builder (Claude). Encàrrec: [docs/tech/22](../tech/22_encarrec_builder_09_10_b4_b5.md) §2 (encàrrec 09: CTO33–CTO36), que és a la PR 46 del CTO i encara no és a main. Es fa sobre main `d911cff`.

- **Les xifres dels mons sintètics són virtuals i sintètiques.**
- **Les de la mostra `wd-sample-v1` encara no existeixen**: la grava Albert al VPS (instruccions a la [secció 4](#4-gravar-wd-sample-v1-al-vps-albert-una-sola-vegada)).
- Des d'aquest entorn no s'ha fet cap petició a Wikidata. Totes les proves de l'adaptador fan servir un servidor fals local.

## 1. Què fa

- **CTO33 · Llegir o expandir.**
  - El port és `Graph.Observe(ctx, read []string, expand string)`. Una lectura torna l'entitat sense entrants (`In`, `InDegree`). Només l'entitat de `expand` (com a molt una per crida) porta els entrants i `Expanded = true`.
  - `Need` torna una `Request`:
    1. expandir l'àncora;
    2. expandir el node de dalt, si encara no s'ha expandit;
    3. si queden passos, llegir els destins desconeguts, ordenats.
  - `Step` només accepta una observació si és la que s'havia demanat: l'expandida per a `Expand` i una llegida per a cada `Read`.
  - Al coneixement del Xen, una expansió substitueix la lectura de la mateixa entitat, i mai a l'inrevés (també a `Replay` i al recàlcul del Lab).
  - El cost d'una crida és d'una petició per a cada lot de 50 lectures, més 1 si hi ha expansió. Una expansió sola costa 2 (entitat i cerca).
- **CTO34 · `Wikis`.**
  - És el nombre de *sitelinks* de l'entitat (tots els projectes), amb un màxim validat de 10.000.
  - La porta exclou `Wikis > WikisCap`, amb `WikisCap = 250`. `Hub = min(Scale, Scale·Wikis/WikisCap)`.
  - `CapGrau` desapareix de les regles.
  - Als mons sintètics, `Wikis = InDegree·250/5000` (`fixture.SyntheticDegreeCap`).
- **CTO35 · Preferència per grup de relació.**
  - Cada resposta mou la preferència del grup de la relació del pas que va arribar a la troballa:
    - `segueix`: +250;
    - `guarda`: +125;
    - `per_aqui_no`: −250;
    - `ja_ho_sabia`: res.
  - Cada grup es queda dins de ±1000.
  - Oblit: en el primer cicle de cada dia nou, cada grup s'acosta a 0 en `25·Oblit`, amb `Oblit = (100−Con)/25`.
  - `Replay` la reconstrueix i comprova el `Pref` de cada pas. `Pref` surt al desglossament de `show`.
  - Cas d'ús `app.Respondre` (codis `ErrNoFinding` i `ErrBadAnswer`). L'ordre `xen-run feedback` és de B5.
- **Una sola revisió de regles** per a v1, v2 i v2-control:

  | Regles | Hash nou |
  |---|---|
  | v1 (revisió 3) | `32132853…bf3ba` |
  | v2 (revisió 2) | `d80382a8…ce561` |
  | v2-control | `87a69ead…4c9c6` |

  Tots els hashos anteriors donen `RulesRevisionError` («CTO33, CTO34, CTO35»).
- **`adapter/wikidata`.**
  - `wbgetentities` en lots de ≤ 50 (`labels|descriptions|claims|sitelinks`, només les llengües acceptades).
  - Una sola cerca `haswbstatement:` amb tota la llista blanca unida per `|`, `srlimit = EntrantsMax` (20) i `srinfo=totalhits`.
  - Comptador per crida que refusa la petició número `CallMax + 1` (`ErrCallMax`).
  - Llista blanca de hosts dins del programa (`https`, sense port ni usuari, `www.wikidata.org` o un sol nivell de `*.wikipedia.org`). Un `RoundTripper` que refusa qualsevol altre host, i redireccions (≤ 3) només dins la llista.
  - `User-Agent: 9xADN-Xen/0.1 (https://qtorb.com)` i `Accept-Encoding: gzip`.
  - Peticions en sèrie, amb ≥ 1 s entre peticions i `maxlag=5`.
  - Respecte de `Retry-After`: mentre dura, la crida falla sense enviar res.
  - Un error, un 429, un 503 o un temps d'espera esgotat fan fallar la crida, i el cicle tanca amb `font_fallida`. No hi ha cap reintent.
- **`adapter/record` i `xen-record`.**
  - `xen-record --out FILE` comprova les etiquetes angleses de les cinc àncores. Si n'hi ha alguna que no quadra, para i no grava res.
  - Després executa T (motor contra atzar, regles v2, 30 llavors, 7 cicles, pressupost 60) contra Wikidata, a través d'un enregistrador que llegeix cada entitat una sola vegada.
  - Sostre: 3.000 peticions en total, repartides a parts iguals entre les àncores.
  - Escriu `wd-sample-v1.json` i no sobreescriu mai un fitxer que ja existeixi.
- **CTO36 al Lab.**
  - `graph.RealT`: T per àncora (CTO24) sobre una font gravada, amb l'alarma: el motor ha de superar l'atzar en troballes en ≥ 3 de les 5 àncores, cadascuna a 25 de 30 llavors.
  - `xen-lab-graph --sample FILE --out DIR` el fa sobre la mostra, sense xarxa, i escriu `real.json`.
- **Prova d'arquitectura.**
  - Només `adapter/wikidata` i `cmd/xen-record` importen `net`.
  - `cmd/xen-run`, `cmd/xen-lab-graph`, `lab/graph` i `adapter/record` continuen sense arribar a `net`.

## 2. Què no fa

- No toca Pages ni la Viquipèdia, la CTO6, el refresc (CTO37), els pesos, les constants, els llindars, `gen.go` ni els mons.
- No fa cap ajust després de veure un resultat. El criteri d'adaptació (G4) es reporta tal com surt i és informatiu ([secció 3](#3-criteris-g1g6)).
- No hi ha cap petició real des d'aquest entorn: `www.wikidata.org` només s'hi arriba des del VPS (CTO2).
- B5 (encàrrec 10) va en una altra PR.

## 3. Criteris G1–G6

| | Criteri | Estat | Detall |
|---|---|---|---|
| G1 | `go vet`, `-race` i `lab` dins dels límits; cap dependència nova | **passed** (en local) | `verify` en 3 min 37 s (límit de 12) i `lab` en 527 s (límit de 25 min). `go.mod` igual. Al CI es confirma a la PR |
| G2 | Regressió sintètica amb les regles noves, sense feedback | **passed** | v4: T 30/30 i R5 30/30 amb v1, v2 i v2-control. twins-v3: F2, F3, F4, F5 i F7 passed. Xifra per xifra igual que la PR 42 |
| G3 | Cap crida declara més de `CallMax`; el client en refusa més; un cicle real gravat ≤ 60 | **passed** (prova) · **blocked** (real) | `TestCallMax` i el control del cicle a `app`. Màxim per cicle en una gravació falsa: 32. El valor real surt a la línia `mostra:` de `xen-record` |
| G4 | Criteri d'adaptació en verd i `Pref` al desglossament de `show` | **failed (informatiu)** | `Pref` a `show`: passed (`TestPreferenceInShow`). Adaptació al v4: el grup baixa en **20 de 30** llavors; no s'exigeix el 25 de 30 (fila G4-info del registre, PR 55). Sense feedback, tots els `Pref` són 0 |
| G5 | Llista blanca de hosts (també per redirecció) i `User-Agent`, amb proves | **passed** | `TestAllowed`, `TestNoOtherHost` (també redirecció), `TestHeaders` |
| G6 | CTO36: T per àncora sobre `wd-sample-v1`, amb l'alarma | **blocked** | Falta la gravació al VPS. L'eina és a punt i provada (`TestRealT`, `TestSample`, `TestRecord`) |

G7 i G8 són de l'encàrrec 10.

### G4 en detall

- Protocol (`lab/graph/preference.go`), al món de validació v4 amb les seves àncores, 30 llavors i pressupost 60. Per a cada llavor:
  1. cicles fins a la primera troballa (com a molt `AdaptFirstMax = 7`);
  2. resposta `per_aqui_no` a aquesta troballa;
  3. 5 cicles més (`AdaptAfter`), en dues branques: amb la resposta i sense.
- Es compara la proporció de passos fets pel grup de la relació que va arribar a la troballa. Passa si és estrictament més baixa amb la resposta en ≥ 25 de 30 llavors.
- **Resultat:**
  - Baixa en 20 de 30 llavors.
  - En algunes llavors queda igual. Exemples: la 9 (34‰ i 34‰) i la 23.
  - En d'altres puja. Exemple: la 7 (grup `us`, 179‰ amb la resposta i 90‰ sense).
  - Cap llavor sense troballa.
- **No s'ha ajustat res.** No faig cap diagnosi sobre el món de validació (CTO11).
- **Decisió d'Albert (19/12/2026), per recomanació del CTO (revisió de la PR 53):** el criteri d'adaptació passa a ser **informatiu**, com l'A9. No exigeix 25 de 30, i la regla no es toca.
- La diagnosi del CTO, feta només al v3 (desenvolupament):
  - la regla actua, però és suau per disseny i s'esvaeix en 5 dies;
  - la comparació llavor per llavor fa soroll, perquè les dues branques exploren llocs diferents.
- Corregir-la ara seria calibrar sobre el món de validació i obligaria a refer els hashos i els vectors congelats.
- L'efecte real es mirarà al diari dels 7 dies. Si es vol més fort, es decideix després.

## 4. Gravar `wd-sample-v1` al VPS (Albert, una sola vegada)

Abans de començar:

- Aquesta PR ha d'estar fusionada, i la compilació s'ha de fer a partir del commit fusionat de `main`.
- Calen uns **50 minuts**: 3.000 peticions com a molt, a una per segon.

1. **Compilar per a Linux amd64**, en qualsevol màquina amb Go 1.26, des de la carpeta del repositori.

   A PowerShell:

   ```powershell
   $env:GOOS="linux"; $env:GOARCH="amd64"; go build -trimpath -o xen-record ./cmd/xen-record; Remove-Item Env:GOOS, Env:GOARCH
   Get-FileHash xen-record -Algorithm SHA256
   ```

   Apunta't el SHA-256.

2. **Copiar-lo al VPS** i comprovar el SHA-256:

   ```bash
   scp xen-record xen:
   ssh xen 'sha256sum xen-record'
   ```

3. **Executar-lo dins de `tmux`**, perquè no s'aturi si es talla l'SSH. Fes-ho com a `albert`, a la teva carpeta, no com a `xen`:

   ```bash
   tmux new -s grava
   ./xen-record --out ~/wd-sample-v1.json 2>&1 | tee ~/xen-record.log
   ```

   Per sortir sense aturar-lo: `Ctrl-b d`. Per tornar-hi: `tmux attach -t grava`.

4. **Què ha de sortir:**
   - Primer, `etiquetes: 5 de 5 coincideixen`.
   - Si surt `etiqueta_no_coincideix Q…`, para i no grava res. Envia'm la línia i no tornis a provar.
   - Després, una línia per àncora amb el seu sostre.
   - Al final, `mostra: {…}` i la línia de T per àncora amb l'alarma.
5. **Tornar-me el fitxer** i el registre:

   ```bash
   scp xen:wd-sample-v1.json xen:xen-record.log .
   ```

   El fitxer només porta dades públiques de Wikidata (QID, etiquetes, descripcions, títols d'articles i declaracions de la llista blanca), més les QID de les àncores. No porta cap text teu.

6. **Esborrar el binari** del VPS: `rm ~/xen-record`.

Amb el fitxer, el poso a `explore/testdata/graph/wd-sample-v1.json` en una PR petita. Hi passo `xen-lab-graph --sample` i hi afegeixo una prova al CI que repeteixi la CTO36 sense xarxa.

Si l'execució s'interromp (`Ctrl-c`, o es perd el VPS), no s'escriu res. Es pot tornar a executar, i seran unes altres 3.000 peticions com a molt.

## 5. Política d'accés de Wikimedia (llegida el 19/12/2026)

S'ha llegit abans de començar l'adaptador, tal com demana l'encàrrec. Fonts: la *Robot policy* i la *User-Agent policy* de la Wikimedia Foundation, i les pàgines d'*API:Etiquette* i de límits de l'API de MediaWiki.

- **No demana registre ni testimoni** per a un client com aquest. Per tant, no s'ha parat.
- Un client sense autenticar amb un `User-Agent` correcte té un límit de 200 peticions per minut. Nosaltres en fem com a molt 60 per minut, i 60 per dia en el funcionament normal.
- A l'API d'accions: una petició alhora i menys de 5 per segon. Nosaltres en fem una cada segon, en sèrie.
- El `User-Agent` ha de portar un contacte (adreça o web). Porta https://qtorb.com. Afegir-hi «bot» és recomanat, no obligatori: no l'hi he afegit perquè la CTO2 en fixa la forma. **Albert ho va aprovar així (19/12/2026).**
- `Accept-Encoding: gzip` (l'envia el transport de Go, que també descomprimeix la resposta; la prova ho comprova al servidor), `maxlag` (5) i `Retry-After` (es respecta, amb un mínim de 5 s si no en diu cap).
- La *Robot policy* demana autenticar-se o publicar les adreces quan es fa un «nombre significatiu» de peticions. El nostre volum és molt per sota dels límits.
- `haswbstatement` amb `|` és la forma documentada de fer una disjunció. Les propietats P1433 i P2860 no estan indexades, i no són a la llista blanca.

## 6. Decisions (BUILDER89–BUILDER104)

**Aprovades per Albert el 19/12/2026**, també el `User-Agent` sense «bot» (secció 5).

| | Decisió | Per què |
|---|---|---|
| BUILDER89 | `Scale` del motor és 100, no 1000. La preferència es desa en mil·lèsimes (±1000) i `Pref = pref·Scale/PrefMax`: −250 surt com a −25 | Les xifres de la CTO35 suposaven escala 1000. Així es manté la proporció: ±1000 ↔ ±`Scale` |
| BUILDER90 | L'oblit s'aplica una vegada, quan s'obre el primer cicle d'un dia més gran que el del cicle anterior | «Per cicle d'un dia nou» (CTO35). Amb un cicle per dia (BUILDER24) és el mateix que per dia |
| BUILDER91 | La resposta mou el grup de la relació del pas que va arribar a la troballa (`Via` del node de dalt) | És la relació que ha portat el Xen fins allà |
| BUILDER92 | Una lectura no substitueix mai una expansió de la mateixa entitat, ni al motor, ni a `Replay`, ni al recàlcul del Lab | Si no fos així, una relectura esborraria els entrants (CTO33) |
| BUILDER93 | Una expansió costa 2 peticions (entitat i cerca), també a l'adaptador de proves | És el cost real a Wikidata, i el Lab mesura amb el mateix comptador |
| BUILDER94 | Una entitat que falta o que Wikidata redirigeix es llegeix com una entitat buida, que no passa mai la porta | No es pot seguir una redirecció sense una altra petició, i una entitat buida no té res a mostrar |
| BUILDER95 | `Retry-After`: mínim 5 s; es llegeix de qualsevol resposta (429, 503 o una altra). Mentre dura, la crida falla sense enviar res i el cicle tanca amb `font_fallida` | La política demana respectar-lo, i l'encàrrec diu «mai un reintent» |
| BUILDER96 | Límits de l'adaptador: textos ≤ 400 bytes, classes ≤ 64, arestes ≤ 1000, `Wikis` ≤ 10.000, cos ≤ 32 MiB, redireccions ≤ 3. Se salten les declaracions amb rang «deprecated» i les que no tenen valor | Minimització i límits de validació del domini |
| BUILDER97 | Gravació: un sol recorregut de T (regles v2) a través de l'enregistrador. Cada entitat es demana una sola vegada. El sostre de 3.000 es reparteix a parts iguals i de manera acumulada entre les àncores (el que en sobra passa a la següent). La comprovació d'etiquetes en gasta 1 | T complet faria desenes de milers de peticions sense memòria cau |
| BUILDER98 | Una entitat fora del sostre, o d'una crida que falla, queda **fora de la mostra** i es respon buida, tant en gravar com en servir. Una lectura que ha quedat fora continua fora encara que després s'expandeixi | Així la mostra respon exactament igual que la gravació, crida per crida, sigui quin sigui l'ordre. **Risc:** les entitats que queden fora poden afavorir el motor o l'atzar. `real.json` en dona el recompte (`LeftOut`) |
| BUILDER99 | La CTO36 es fa amb les regles v2, que són les del Xen del dia 6. Amb `--rules v1` o `v2-control` es pot repetir sobre la mateixa mostra, a títol informatiu | Una sola gravació; les altres regles poden demanar entitats que no hi són i es respondrien buides |
| BUILDER100 | El diari de referència `v1-b2` (i les seves observacions) s'han regenerat amb les regles revisió 3, amb el mateix procediment que `TestV1Unchanged` | Els mateixos 46 esdeveniments en el mateix ordre. Canvien els hashos de les observacions, les peticions (32 → 101, per l'expansió) i dos `Pref` (0 → 7 i 0 → 2, després d'un «guarda») |
| BUILDER101 | Protocol d'adaptació: el de la [secció 3](#g4-en-detall) (7 cicles per trobar, 5 després, proporció de passos del grup, estrictament més baixa) | La CTO35 diu «la freqüència del grup baixa»; aquesta n'és la forma mesurable |
| BUILDER102 | El recàlcul del Lab (`EngineCycles`) segueix el diari esdeveniment a esdeveniment per saber què coneixia el motor | Abans triava a l'atzar entre la lectura i l'expansió d'una mateixa entitat. Amb dades reals, totes dues poden ser diferents |
| BUILDER103 | `xen-record` no sobreescriu mai el fitxer de sortida, i si s'interromp no escriu res | «Una sola vegada»: una mostra a mitges no ha de semblar bona |
| BUILDER104 | `cmd/xen-record` és l'únic comandament que pot arribar a `net`, i només a través d'`adapter/wikidata`. La prova d'arquitectura ho fa complir | CTO2: xarxa real només des del VPS i només amb aquest client |

## 7. Riscos

- **G4 informatiu** (20 de 30). El dia 6 el Xen comença amb v2, i les respostes d'Albert mouen el `Pref`, però al v4 no es demostra que el grup es triï menys en 25 de 30 llavors. Es mirarà al diari dels 7 dies.
- **Mostra amb entitats fora**: vegeu la BUILDER98. Amb 600 peticions per àncora, l'atzar, que s'escampa més, és el que més probablement trobarà entitats fora.
- **Wikidata canvia**: la mostra és d'un dia. La CTO37 diu que no es refresca res durant els 7 dies.
