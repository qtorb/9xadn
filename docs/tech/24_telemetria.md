> **Document històric (disseny anterior a la v0.04.1).** Aquest document és una proposta de disseny anterior, del 21/12/2026, pensada per a la telemetria al VPS del Xen.
> Ha quedat substituït a la **v0.04.1** per la implementació directa amb opt-out a Umami Cloud de `adapter/telemetria`: 5 esdeveniments anònims, interruptor d'un clic al peu del panell i `DO_NOT_TRACK=1` / `XEN_TELEMETRIA=0` (vegeu el [README](../../README.md)).
> El contingut de sota es conserva tal com era, només com a història.

# 24 · Telemetria: port, catàleg, aïllament i fases, tot al VPS del Xen (CTO40–CTO49)

20/12/2026, actualitzat el 21/12/2026 · CTO (Claude) · Estat: **decidit per Albert el 21/12/2026** ([registre de decisions](../brand/03_Registre_decisions.md), PR 99). CTO40, CTO41 i CTO43–CTO48 **aprovades amb un canvi**: adaptades a la CTO32-tel (tot al VPS del Xen). **CTO42 rebutjada.** **CTO49 aprovada.**

> **On viu (CTO32-tel, decisió d'Albert del 20/12/2026):** no hi ha cap màquina nova («ni ara ni d'aqui 1 mes»). La telemetria va **tota al VPS del Xen** («ho poses tot a la mateixa màquina, ÉS UNA ORDRE»), amb l'aïllament de la **[§12](#12-decisió-dalbert-tot-al-vps-del-xen-amb-el-màxim-aïllament)** (CTO49). Aquesta versió del document ja està escrita així: on abans deia «aparador», ara diu «VPS del Xen». La versió amb aparador és a l'historial de Git.
>
> **Terminologia (CTO67):** el que el Xen escriu cicle a cicle ara es diu **registre** (abans «diari»). Els logs dels serveis (Caddy, `journalctl`) es diuen **logs del sistema**.

Parteix de les decisions de marca **MARCA9–MARCA13, aprovades per Albert el 20/12/2026** ([lliurament 07](../brand/lliuraments/07_telemetria/README.md), registre des de la PR 60), i de la regla de seguretat **CTO32** ([doc 21 §1.8 i §4.1](21_seguretat_per_disseny.md#18-telemetria-proposta-de-marca-pr-38-pendent-daprovar)), tal com la modifica la **CTO32-tel**: Umami i la porta viuen al VPS del Xen, aïllats del registre del Xen.

## 0. En poques paraules

- **Cap màquina nova.** Tot va al VPS del Xen que Albert ja té (OVHcloud VPS-2): Caddy al 443, `xen-porta`, Umami i Postgres, cadascun amb el seu usuari i sense poder veure el registre del Xen (CTO49, §12.2). Cost nou: 0 €.
- **Quan es munta:** després de l'alta oberta, sense data (encàrrec E22 del doc 25, decisió BETA-AVUI d'Albert del 23/12/2026). La beta s'obre **sense telemetria**: és una excepció a la MARCA9. No es toca el VPS durant la validació (30/12–12/1). L'HN del 4/1 es mesura com diu la GTM13: comptadors públics i altes per dia; els enllaços ja porten `?o=` per quan hi hagi telemetria.
- **El que pots fer ja, sense res instal·lat:** donar d'alta `9xadn.com` a Google Search Console i a Bing Webmaster Tools (una entrada DNS cadascun). El lloc ja és en línia a GitHub Pages.
- **Dues troballes que canvien el disseny del lliurament 07:**
  1. **Umami sol no compleix la MARCA11.** Desa marques de temps exactes, calcula un identificador de sessió a partir de la IP i del navegador, pot desar la ciutat i no valida el catàleg. Davant d'Umami hi ha una **porta pròpia petita** (`xen-porta`, en Go) que valida el catàleg, llença la IP, posa el país i neutralitza el que Umami desaria de més (CTO43).
  2. **«La marca d'enviat d'avui viu al diari local» xoca amb «enviar o no enviar no canvia cap byte del registre»** i amb la congelació del format (CTO13). La marca viu al mateix emmagatzematge local però **fora del registre i fora de la `.9x`** (CTO44).
- **Comptadors del motor (capa 3):** `xen-run comptadors` deixa un fitxer d'agregats en una **bústia** local; la porta el valida i l'envia a Umami. Cap camí de la telemetria cap al Xen (CTO45 adaptada, §12.2 punt 7).
- **La telemetria mai decideix res**: el port només té `Emit`. Cap codi del Xen pot llegir-ne res (CTO40, CTO47).

| # | Decisió | Estat (21/12/2026) i com queda |
|---|---|---|
| CTO40 | Port `Telemetry` | **Aprovada.** Interfície a `app/`, tipus a un paquet fulla `telemetry/`; adaptadors `none`, `memory`, `queue`, `umami`; `explore/` i `core/` no l'importen mai; enviar és «dispara i oblida» |
| CTO41 | Catàleg `telemetry/catalog.v1.json` | **Aprovada.** Llista tancada, cada propietat enum o enter en trams; vectors compartits Go/TS; proves (a) camp fora del catàleg, (b) arquitectura, (c) bessona `none`/`memory`, (d) adaptador que falla |
| CTO42 | On viu | **Rebutjada** (CTO32-tel): no hi ha màquina d'aparador. Tot al VPS del Xen, amb l'aïllament de la CTO49 |
| CTO43 | Capa 1 sense permís | **Aprovada, adaptada.** Porta pròpia davant d'Umami, ara al VPS del Xen darrere de Caddy; script propi de < 2 KB en lloc del d'Umami; sense galetes ni res desat; IP llençada; 13 mesos |
| CTO44 | Capa 2 amb permís | **Aprovada.** Interruptor a O5 apagat fins al sí, adaptador `queue` per a «Què enviem», `actiu` com a màxim un cop al dia, marca d'enviat fora del registre |
| CTO45 | Capa 3 del motor | **Aprovada, adaptada.** `xen-run comptadors` al VPS deixa el fitxer a una bústia local; la porta el valida i l'envia. Ja no passa per l'ordinador d'Albert |
| CTO46 | Robots i cercadors | **Aprovada, adaptada.** Search Console i Bing ara. Mentre el lloc sigui a GitHub Pages (GTM7), no hi ha recompte de robots; GoAccess, quan el lloc tingui allotjament amb logs |
| CTO47 | `/estat` i «només informa» | **Aprovada.** Fitxer d'agregats públic generat un cop al dia, amb la proporció de sí i n ≥ 20; regla de codi: res llegeix la telemetria per decidir |
| CTO48 | Fases i calendari | **Aprovada, adaptada.** T0 ara (docs i cercadors); T1 al VPS del Xen, després de l'alta oberta (BETA-AVUI); T2, també després; T3 a partir de ~50 persones |
| CTO49 | Aïllament dins el VPS del Xen | **Aprovada.** Només el 443, sense Docker, un usuari per peça, `InaccessiblePaths=/var/lib/xen`, bústia per a la capa 3 (§12.2) |

---

## 1. CTO40 · Port de sortida `Telemetry`

### 1.1 Per què no és com els altres ports

Al [doc 06 §4](06_arquitectura_hexagonal.md#4-ports-de-sortida), tots els ports es declaren a `explore/ports.go`. Aquest **no**: el domini no ha de saber ni que existeix. Si `explore/` declarés `Telemetry`, la tentació d'emetre des de `Step` hi seria, i amb ella el risc que una decisió depengui d'un enviament. Per això:

- **`telemetry/`** (paquet nou a l'arrel): fulla pura, només biblioteca estàndard, cap E/S (ni `net`, ni `os`, ni `time`). Hi viuen `catalog.v1.json` (incrustat amb `embed`), el tipus `Signal` generat del catàleg i `Validate(Signal) error`.
- **`app/telemetry.go`**: la interfície del port.

  ```go
  // Telemetry és un port de NOMÉS SORTIDA. No té cap mètode de lectura.
  type Telemetry interface {
      Emit(s telemetry.Signal) // mai retorna error, mai bloqueja
  }
  ```

- **`adapter/telemetry/…`**: importen `telemetry` (per al tipus) però no `app` (en Go la interfície es compleix sense importar-la, com la resta d'adaptadors).

### 1.2 Adaptadors

| Adaptador | Per a què | Comportament |
|---|---|---|
| `none` | Per defecte, i sempre que la persona hagi dit no | No fa res. És l'adaptador de totes les proves que no són de telemetria i del Lab |
| `memory` | Proves | Desa els senyals en una llista per comparar-los |
| `queue` | «Què enviem» (capa 2) | Cua local, limitada (p. ex. 200 senyals, les més antigues es descarten). La pantalla ensenya el JSON literal pendent. S'envia per lots com a molt un cop al dia; si la persona apaga l'interruptor, la cua s'esborra |
| `umami` | Enviament real | HTTPS cap a la ruta de `xen-porta` (CTO43), no directament a Umami. Temps màxim curt (2 s), sense reintents en bucle (un sol reintent l'endemà via `queue`) |

**«Dispara i oblida».** `Emit` no retorna error i no pot bloquejar: l'adaptador real escriu en un canal amb memòria limitada i, si és ple, descarta. Un adaptador que falla, panica o tarda no pot tocar el cicle (prova d de la CTO41).

### 1.3 Versió TypeScript (PWA)

El mateix contracte en TypeScript: `telemetry/signal.ts` **generat** del catàleg (no escrit a mà), i els mateixos quatre adaptadors. La part de la PWA s'implementa quan es reprengui la UI (D13); no es toca res de la UI ara.

### 1.4 Regla de dependències (afegit al doc 06 §2)

6. **`telemetry/`** només importa la biblioteca estàndard sense E/S. **`explore/` i `core/` no importen ni `telemetry/` ni cap `adapter/telemetry/…`**. `app/` pot importar `telemetry/`. Ho comprova `arch_test.go`.

I la frase del [doc 06 §7](06_arquitectura_hexagonal.md#7-què-guanyem-i-què-costa) «no hi ha port … de telemetria» passa a dir que el port existeix des de la CTO40, amb aquesta excepció de lloc (vegeu el canvi en aquesta mateixa PR).

### 1.5 Opcions

| Opció | Pros | Contres |
|---|---|---|
| **A · Interfície a `app/`, tipus a `telemetry/`** | El domini no en sap res; el catàleg és compartit Go/TS des d'un sol lloc | Un paquet nou i una regla nova a `arch_test.go` |
| B · Com els altres ports, a `explore/ports.go` | Uniformitat | El domini coneix la telemetria; el test d'arquitectura no pot impedir que `explore/` l'emeti |
| C · Sense port: crides HTTP directes des de `cmd/` i la PWA | Res a dissenyar | Sense `none` per defecte, sense «Què enviem», sense prova bessona, catàleg sense comprovar al client |

**Recomanació: A.**

## 2. CTO41 · Catàleg tancat `telemetry/catalog.v1.json`

### 2.1 Format

```json
{
  "versio": 1,
  "comunes": {
    "idioma": {"enum": ["ca", "es", "en"]},
    "versio_app": {"enum": ["0.1"]},
    "pantalla": {"enum": ["mobil", "escriptori"]}
  },
  "trams": {
    "dia_de_vida": ["0", "1", "2-3", "4-7", "8-14", "15-30", "31+"],
    "peticions": ["0", "1-10", "11-30", "31-59", "60"],
    "durada_s": ["0-5", "6-30", "31-120", "121+"]
  },
  "senyals": {
    "pagina_vista": {"capa": 1, "props": {"tipus": {"enum": ["inici", "troballa", "com_funciona", "estat", "altre"]}, "origen": {"enum": ["cerca", "ia", "invitacio", "directe", "altre"]}}},
    "actiu": {"capa": 2, "props": {"cohort": {"setmana_iso": true}, "dia_de_vida": {"tram": "dia_de_vida"}, "origen": {"enum": ["notificacio", "espontani", "invitacio"]}, "pregunta_nova": {"enum": ["si", "no"]}}}
  }
}
```

(Extracte. El catàleg sencer són els 16 esdeveniments del [lliurament 07](../brand/lliuraments/07_telemetria/README.md#catàleg-desdeveniments-v1), més `cicle` de la capa 3 i `naixement_fet`, que el lliurament fa servir per a D7 però no tenia a la taula.)

Regles:

- **Cada propietat és un `enum` o un tram.** Cap `string` lliure, cap número sense tram, cap URL, cap QID, cap títol. L'únic tipus especial és `setmana_iso` (p. ex. `2027-W03`), validat amb expressió regular i amb un interval de dates plausible.
- **Cap camp opcional desconegut.** Un camp que no és al catàleg fa fallar la validació; no es «neteja» en silenci al client (al servidor sí que es descarta el senyal sencer i es compta com a rebutjat).
- **`v1` es congela** quan es fusiona T1. Afegir un senyal o un valor vol dir `catalog.v2.json`, revisió del CTO i comprovació contra la MARCA11. La porta accepta les versions que conegui.
- **Text que es veu:** «Què enviem» mostra el JSON literal, així que noms i valors són llegibles en català.

### 2.2 Vectors a `testdata/telemetry/`

- `valid/*.json`: un senyal vàlid per esdeveniment.
- `invalid/*.json`: un per cada manera de fallar: camp de més, valor fora d'enum, número sense tram, text lliure, setmana impossible, versió desconeguda, cos > 2 KB.

El **mateix** fitxer ha de donar el **mateix** resultat a Go (`telemetry.Validate`), a TypeScript (`signal.ts`) i a `xen-porta`.

### 2.3 Proves

| Prova | On | Què comprova |
|---|---|---|
| **a** | `telemetry/`, `xen-porta`, TS | Cada vector `invalid` falla al client **i** al servidor; cada `valid` passa als tres |
| **b** | `arch_test.go` | `explore/` i `core/` no importen `telemetry/` ni `adapter/telemetry/…`; `telemetry/` no importa cap paquet d'E/S |
| **c** | `app/` | **Bessona:** 30 llavors × 20 cicles sobre fixture amb `none` i amb `memory`. El registre ha de ser idèntic byte a byte i totes les decisions iguals. Amb `memory` hi ha d'haver senyals (si no, la prova no prova res) |
| **d** | `app/` | El mateix amb un adaptador que **retorna error**, un que **panica** (recuperat dins l'adaptador) i un que **dorm** 10 s: registre idèntic i el cicle no tarda més d'1 s de més |

**Recomanació: tal com és aquí.**

## 3. CTO42 · On viu (rebutjada: tot al VPS del Xen)

Albert va rebutjar la màquina d'aparador el 21/12/2026, per la CTO32-tel: «de moment NO HI HA NOU VPS». Tot el que aquest document posava a l'aparador va al **VPS del Xen**, amb el disseny de la **§12.2 (CTO49)**:

```
internet ──443──► Caddy ──► xen-porta ──► Umami ──► Postgres        (tot dins el VPS del Xen, un usuari per peça)
Albert ──SSH (túnel)──► panell d'Umami (127.0.0.1)
xen-run (usuari xen) ──escriu només──► bústia de la capa 3
```

- **A internet, només una ruta:** `POST /v1/s` de `xen-porta`, a `u.9xadn.com`. El panell d'Umami i Postgres no escolten fora de la màquina; Albert hi entra per túnel SSH (`ssh -L 3000:127.0.0.1:3000 …`).
- **El lloc continua a GitHub Pages** (GTM7: la web viu fora del VPS del Xen). Cap tercer al mig: ni CDN ni servei d'analítica.
- **Sense Docker** (CTO49 punt 3): Umami s'instal·la a partir de la seva versió publicada, amb el seu usuari, i Postgres des d'Ubuntu, només per socket local.
- **Res de comptes** a les peces de telemetria, ni cap credencial del Xen. Cap servei de telemetria pot veure `/var/lib/xen`.
- Còpia de Postgres xifrada amb `age` (com doc 21 §4.6), retenció 30 dies; les dades brutes viuen 13 mesos a la base (CTO43).

## 4. CTO43 · Capa 1 sense permís

### 4.1 El problema d'Umami sol

Umami és bona eina per veure gràfiques, però tal com ve:

- desa **l'hora exacta** de cada esdeveniment (la MARCA11 diu «el servidor arrodoneix al dia»);
- calcula un **identificador de sessió** a partir de la IP, el navegador i una sal que canvia periòdicament: no desa la IP, però sí una empremta estable durant setmanes (contra MARCA11 i MARCA12);
- pot desar **ciutat i regió** si té base de geolocalització (MARCA11: només país);
- accepta **qualsevol esdeveniment amb qualsevol dada**: no valida el catàleg ni limita per IP (amenaça A10).

El Builder ha de confirmar aquests punts sobre la versió exacta d'Umami que es fixi (etiqueta i SHA de la imatge), però el disseny següent els neutralitza igualment.

### 4.2 `xen-porta`: una porta pròpia davant d'Umami

Servei Go petit (`cmd/xen-porta`, ~300 línies), al VPS del Xen, darrere de Caddy (CTO49):

1. **Valida** el cos contra `catalog.v1.json` (el mateix codi que `telemetry.Validate`). Fora de catàleg → `400` i es compta com a rebutjat, sense desar-ne res.
2. **Límits per IP** en memòria (p. ex. 60 senyals/minut i 500/dia per IP) i un límit global. La IP **mai** s'escriu a disc ni als registres; la taula en memòria es buida cada dia.
3. **País**: el calcula la porta amb una base de països local (sense ciutat) i l'afegeix com a propietat `pais` (llista tancada; fora de la UE es pot agrupar en `altre`).
4. **Neutralitza** abans de passar a Umami: IP i navegador **constants** (així l'identificador de sessió d'Umami és el mateix per a tothom i no serveix d'empremta), cap URL completa ni referent (només les propietats del catàleg).
5. **Arrodoneix al dia**: una tasca nocturna posa a les 00:00 UTC l'hora dels esdeveniments del dia anterior a la base d'Umami. Prova d'acceptació: cap fila de més d'un dia d'antiguitat té hora diferent de 00:00.
6. **Retenció**: tasca nocturna que esborra el que tingui més de 13 mesos.
7. Respon sempre igual i ràpid (`204`), sense galetes ni capçaleres d'identificació.

### 4.3 El script de la pàgina

**No** es fa servir el script d'Umami. Es fa servir l'adaptador `umami` en TypeScript (CTO40), que és un script propi:

- < 2 KB comprimit, `async`/`defer`, servit pel mateix domini (o des de `u.9xadn.com` mentre hi hagi GitHub Pages); no compta contra el límit de 60 KB i no afecta l'LCP de 2,0 s del lliurament 05 (s'executa després de pintar);
- **no desa res al dispositiu** (ni galetes, ni `localStorage`, ni `IndexedDB`) abans del sí de la capa 2;
- la pàgina funciona igual sense JavaScript; sense JS simplement no es compta;
- envia `pagina_vista` amb tipus i origen ja classificats al client (l'origen surt del referent, que **no** s'envia);
- passos O1–O6 com a `pas_naixement`, que al panell es veuen com a pàgines virtuals;
- respecta «No em segueixis» del navegador (Global Privacy Control / Do Not Track): si hi és, no envia res.

### 4.4 Opcions

| Opció | Pros | Contres |
|---|---|---|
| **A · Umami darrere de `xen-porta`** (aprovada) | Compleix MARCA11 i A10; Albert té el panell d'Umami | Una peça pròpia a mantenir; dues tasques nocturnes sobre la base d'Umami (s'han de revisar a cada versió) |
| B · Només col·lector propi (sense Umami) | Encara més petit: desa directament comptadors per dia; sense Docker ni Postgres | Sense panell: Albert veu `/estat` i taules. El lliurament 07 ja el preveia «a partir de ~50 persones» |
| C · Umami sol, com deia el lliurament | Res a programar | Hores exactes, empremta de sessió, ciutat, sense catàleg al servidor: trenca MARCA11 i la CTO32 §1.8 |

**Aprovada: A.** Si en implementar-la la neutralització d'Umami resulta fràgil (punts 4 i 5 de §4.2), passar a B sense canviar ni el port ni el catàleg.

**Conseqüència que cal acceptar:** sense identificador, no hi ha embuts «per persona». O1→O6 es llegeix com a recomptes per pas i per dia. És el que demana la MARCA12.

## 5. CTO44 · Capa 2 amb permís

- **Interruptor propi a O5** («Fins on pot anar»), **apagat** fins que la persona diu sí. Fins aleshores, l'adaptador és `none` i no es desa res de telemetria al dispositiu. La resposta a O5 només es compta com a `permis_telemetria` (capa 1, recompte).
- **«Què enviem»**: pantalla que llegeix la cua de l'adaptador `queue` i mostra el JSON literal. L'interruptor es pot apagar sempre; apagar-lo buida la cua.
- **`actiu`** com a màxim un cop al dia: `cohort` (setmana ISO de naixement), `dia_de_vida` en trams (0, 1, 2-3, 4-7, 8-14, 15-30, 31+), `origen` i `pregunta_nova`. Sense identificador del Xen, la persona ni el dispositiu. El dia de vida es calcula al dispositiu a partir de la data de creació del registre; el registre es **llegeix**, no s'escriu.
- **On viu la marca «avui ja enviat».** El lliurament 07 diu «al diari local». Però el registre és la trajectòria que es reprodueix byte a byte i que es congela (CTO13), i la prova c exigeix que enviar o no enviar no en canviï cap byte. Opcions:

| Opció | Pros | Contres |
|---|---|---|
| **A · Al mateix emmagatzematge local, en un fitxer a part** (`telemetria.json` a la carpeta del Xen, o una clau pròpia a IndexedDB), **fora del registre i fora de la `.9x`** | La prova c es manté; la marca no viatja enlloc; es crea només després del sí | No es restaura en un dispositiu nou: com a molt, un `actiu` de més aquell dia |
| B · Com a esdeveniment del registre | Una sola font | Trenca la prova c i el format congelat (CTO13); la telemetria entraria a la `.9x` |

**Aprovada: A.** Es manté el sentit de MARCA12 («la marca viu al dispositiu, no al servidor»).

- **Percentatges només amb n ≥ 20**; per sota, recomptes (CTO47).
- **Enviament:** l'adaptador `queue` envia el lot en un moment a l'atzar del dia, no a l'hora del cicle ni a l'obrir l'app, perquè ni l'hora d'arribada a la porta digui res.

## 6. CTO45 · Capa 3: comptadors del motor, per una bústia

Els comptadors es fan **a partir del registre**, no a dins del cicle, i la telemetria no toca mai el Xen:

1. **`xen-run comptadors --data DIR --dia D`** (usuari `xen`): llegeix el registre i escriu `AAAA-MM-DD.json` a la **bústia** (`/var/lib/telemetria/entrada`), amb un senyal `cicle` per cicle del dia (`resultat`, `peticions` en tram contra el pressupost del cicle, `durada_s` en tram, `error` amb codi fix). Validat amb `telemetry.Validate`. Cap camí, QID, títol, node ni hora.
2. La bústia és d'escriptura per a `xen` i de lectura per a `porta`, i cap dels dos pot esborrar ni llegir res de l'altre (§12.2 punt 7).
3. **`xen-porta`** el torna a validar contra el catàleg i l'envia a Umami per la xarxa local. Un fitxer que no passa la validació es descarta i es compta com a rebutjat.

Això **substitueix l'enviament via l'ordinador d'Albert** que proposava la versió anterior (opció A): amb tot a la mateixa màquina, la bústia és més simple i no afegeix cap flux de xarxa nou. La CTO2 queda intacta: `xen-run` no surt cap a cap host nou.

**Durant la validació (30/12–12/1)** no hi ha telemetria muntada, i els comptadors no s'han de generar: el nombre de peticions per cicle podria delatar el mode del dia (CTO62 bis).

## 7. CTO46 · Robots de cerca i d'IA per pàgina de troballa

- **Ara:** Google Search Console i Bing Webmaster Tools per a `9xadn.com`, verificats amb una entrada DNS cadascun (no cal res a la pàgina). Miren el lloc des de fora i diuen consultes, indexació i errors per pàgina. Ho fa Albert (els comptes són seus).
- **GitHub Pages no dona registres.** Mentre el lloc hi sigui, no hi ha recompte de robots d'IA.
- **Quan el lloc tingui allotjament amb logs** (avui no: GTM7 el manté a GitHub Pages, fora del VPS del Xen): Caddy escriu un log d'accés **sense IP** (filtre que esborra l'adreça remota) amb data, camí, estat i agent; retenció 30 dies. **GoAccess** en fa un informe estàtic per agent (GPTBot, ClaudeBot, PerplexityBot, Google-Extended, Bingbot, Googlebot…) i per pàgina de troballa, vist per túnel SSH o publicat agregat a `/estat`.
- Sense IP no es poden distingir robots falsos que diuen ser GPTBot. S'accepta: és una mesura orientativa, i `/estat` ho diu.

**Aprovada, adaptada** a la CTO32-tel: GoAccess queda per quan el lloc tingui logs.

## 8. CTO47 · `/estat` i «la telemetria només informa»

- **Dades:** un cop al dia, `xen-porta` (o una tasca al costat) genera `estat.json` agregat: recomptes per setmana, D1/D7/D30 per cohort, proporció de sí a O5 al costat de cada xifra de la capa 2, i la incertesa (n i, si n < 20, cap percentatge). La pàgina `/estat` (aspecte i textos) és cosa de marca i UX; aquí només fixo les dades.
- **Regla de codi:** el port només té `Emit`; cap paquet de `explore/`, `app/` ni `adapter/` llegeix res de la telemetria, i `xen-porta` no té cap ruta de lectura cap al Xen. Cap llindar, alarma ni canvi de comportament automàtic surt de la telemetria. Si mai es vol, és una decisió nova d'Albert.

**Aprovada.**

## 9. CTO48 · Fases i què necessito d'Albert

| Fase | Quan | Què | Qui |
|---|---|---|---|
| **T0** | Ara (no toca el Xen) | Aquest document; alta a Search Console i Bing | CTO; Albert (15 min) |
| **T1** | Després de l'alta oberta, sense data (E22, doc 25) | Encàrrec T1: `telemetry/` + catàleg + vectors + proves a–d (Go), `xen-porta`, guió d'instal·lació a `deploy/` amb tot el §12.2 (Caddy, Umami, Postgres, usuaris, `systemd`, tallafoc, tasques nocturnes), script propi a les pàgines, `u.9xadn.com` | Builder (2–3 dies); revisió de seguretat del CTO; Albert crea l'entrada DNS i executa el guió |
| **T1b** | Amb T1 | `xen-run comptadors` i la bústia (capa 3) | Builder (0,5 dia) |
| **T1c** | Quan el lloc tingui allotjament amb logs | Log d'accés sense IP, GoAccess, `/estat` | Builder, i marca/UX per a `/estat` |
| **T2** | Després de l'alta oberta (abans deia: abans de la primera persona a l'app) | Port en TypeScript, O1–O6, interruptor a O5, «Què enviem», errors amb codi fix, cohorts | Builder |
| **T3** | A partir de ~50 persones | Bugsink al VPS del Xen, amb el mateix aïllament i permís propi; valorar passar a l'opció B de la CTO43 | CTO proposa, Albert decideix |

**El que necessito d'Albert:**

1. **Ara:** alta de `9xadn.com` a Search Console i a Bing Webmaster Tools (una entrada TXT al DNS cadascun).
2. **A T1:** una entrada DNS `u.9xadn.com` cap a la IP del VPS del Xen (la IP mai al repo) i executar el guió al VPS, com amb l'enduriment. Cap màquina nova ni cap pagament nou.
3. **Abans de publicar res amb telemetria:** la revisió jurídica curta de la política de privacitat que ja demana el lliurament 07.

**Impacte a la v0.1:** cap. Fins al 13/1 només hi ha T0.

---

## 10. Materials afectats

- [06 §7](06_arquitectura_hexagonal.md#7-què-guanyem-i-què-costa): la frase sobre el port de telemetria ja es va actualitzar.
- [21 §1.8 i §4.1](21_seguretat_per_disseny.md#18-telemetria-proposta-de-marca-pr-38-pendent-daprovar): ja porten la nota de la CTO32-tel.
- [25](25_pla_v0.1_provadors.md): la telemetria és l'encàrrec E22, abans del primer provador, al VPS actual (CTO49).
- Lliurament 07 de marca: no el toco. Les dues troballes (§0) les ha de tenir en compte el rol de marca: «Umami sol» no compleix la MARCA11, i la marca d'enviat no va dins el registre. La PR 61 d'Albert ja treu Umami del «VPS actual» del lliurament.

## 11. Què va decidir Albert (21/12/2026)

Al registre de decisions (PR 99), literal: «ok a totes les decisions», a la llista de pendents amb recomanació.

- **CTO40, CTO41 i CTO43–CTO48: aprovades amb un canvi**, adaptades a la CTO32-tel (tot al VPS del Xen). Aquest document ja les recull així.
- **CTO42: rebutjada.**
- **CTO49: aprovada** (§12.2).

---

## 12. Decisió d'Albert: tot al VPS del Xen, amb el màxim aïllament

**Decisió (20/12/2026):** «de moment NO HI HA NOU VPS», «no penso contractar nova màquina», «ni ara ni d'aqui 1 mes» i «ho poses tot a la mateixa màquina, ÉS UNA ORDRE». Queda registrada com a decisió seva (fila **CTO32-tel** del registre). **Modifica la CTO32:** la regla «Umami mai a la mateixa màquina que el diari» (doc 21 §1.8, §4.1, F8) deixa de valer per a la telemetria. La resta de la CTO32 no canvia.

El que segueix és **com fer-ho amb el màxim aïllament possible dins d'una sola màquina** (CTO49, **aprovada** el 21/12/2026).

### 12.1 El risc que s'accepta, dit clar

- El VPS del Xen deixa de ser una màquina sense res obert a internet: hi haurà un port **443** obert.
- Si algú trobés una falla en el programa que escolta aquest port i aconseguís ser administrador de la màquina, podria llegir el registre del Xen d'Albert en clar. L'aïllament de sota fa que calgui trencar **dues** barreres (el programa i després el sistema), no una.
- L'adreça IP del VPS del Xen passa a ser pública al DNS (`u.9xadn.com`).

### 12.2 CTO49 · Disseny dins la mateixa màquina

```
internet ──443──► Caddy (usuari caddy) ──socket local──► xen-porta (usuari porta) ──127.0.0.1──► Umami (usuari umami) ──socket──► Postgres
                                                                                                    ▲
Albert ──SSH (túnel)──────────────────────────────────────────────────────────────────────────────┘  panell
xen-run (usuari xen, registre a /var/lib/xen, 0700) ──escriu només──► /var/lib/telemetria/entrada (bústia)
```

1. **Només una porta oberta, i Umami no hi és.** A internet només hi ha Caddy al 443, que passa la ruta `POST /v1/s` a `xen-porta` i res més (qualsevol altra ruta: 404). Umami i Postgres escolten només dins la màquina; el panell d'Umami s'obre per túnel SSH.
2. **Un usuari per peça.** `xen`, `caddy`, `porta`, `umami`, `postgres`. Cap pot llegir el registre del Xen: `/var/lib/xen` és de `xen` amb permisos 0700, i els serveis de telemetria tenen `InaccessiblePaths=/var/lib/xen` a `systemd`, així que ni tan sols hi veuen la carpeta.
3. **Sense Docker.** Docker funciona com a administrador i s'obre pas pel tallafoc pel seu compte. Umami s'instal·la a partir de la seva versió publicada (Node) amb l'usuari `umami`, i Postgres des d'Ubuntu, només amb connexió local per socket. Versió d'Umami fixada; el Builder confirma que funciona així.
4. **Cada servei tancat amb `systemd`:** `NoNewPrivileges`, `ProtectSystem=strict`, `ProtectHome`, `PrivateTmp`, `PrivateDevices`, `CapabilityBoundingSet=` (Caddy només `CAP_NET_BIND_SERVICE`), `RestrictAddressFamilies`, `SystemCallFilter=@system-service`, `MemoryDenyWriteExecute` (no a Node), i `systemd-analyze security` ≤ 2,0 per a Caddy i `xen-porta`. S'apunta el valor de cada servei a la PR.
5. **El Xen té prioritat.** Límits de memòria i CPU per a Umami, Postgres i la porta (p. ex. `MemoryMax=1.5G` en total, `CPUQuota=100%`), perquè un pic de visites mai deixi el cicle sense recursos.
6. **Tallafoc.** Entrada: SSH i 443. Sortida: la llista del Xen (Wikidata, Wikipedia) no canvia i continua dins de `xen-run`; Caddy només pot sortir per renovar el certificat; `xen-porta`, Umami i Postgres **sense sortida** (`IPAddressDeny=any` excepte localhost). Umami amb la seva telemetria pròpia apagada.
7. **Capa 3 sense que la telemetria toqui el Xen.** `xen-run comptadors` (usuari `xen`) deixa el fitxer d'agregats a una **bústia** on pot escriure però no llegir ni esborrar res d'altri; la porta el llegeix, el valida contra el catàleg i l'envia a Umami. No hi ha cap camí de la telemetria cap al Xen. Substitueix el pas via l'ordinador d'Albert de la CTO45.
8. **La porta (`xen-porta`) es manté tal com la CTO43:** valida el catàleg, límits per IP en memòria, IP mai escrita, país sense ciutat, IP i navegador constants cap a Umami, hores arrodonides al dia, 13 mesos.
9. **Còpies.** La còpia diària a l'ordinador d'Albert continua sent només la carpeta del Xen (no inclou la telemetria). Les còpies automàtiques d'OVHcloud del VPS sí que la inclouran: s'accepta, perquè són agregats sense dades personals.
10. **Vigilància:** actualitzacions automàtiques de seguretat del sistema; avís si Caddy, la porta o Umami cauen, o si un d'ells intenta llegir `/var/lib/xen` (registre d'auditoria del sistema).

### 12.3 Què canvia de la resta del doc 24

| Decisió | Ara |
|---|---|
| CTO40, CTO41, CTO43, CTO44, CTO47 | Sense canvis |
| CTO42 (aparador) | Descartada per Albert. La substitueix la CTO49 |
| CTO45 (capa 3) | Bústia local (§12.2 punt 7), no via l'ordinador d'Albert |
| CTO46 (robots) | Search Console i Bing ara. El lloc continua a GitHub Pages (GTM7: la web viu fora del VPS del Xen), així que **no hi ha registre de robots**; GoAccess queda per quan el lloc tingui allotjament amb registres |
| CTO48 (fases) | T1 al VPS del Xen en comptes de l'aparador; la resta igual |

### 12.4 Quan i en quin ordre (passos per a Albert)

Es munta **després de l'alta oberta** (E22, doc 25).

1. **Ara:** alta de `9xadn.com` a Search Console i a Bing (una entrada DNS cadascun).
2. **Després de l'alta oberta:** el Builder fa l'encàrrec T1 (port, catàleg, porta, guió d'instal·lació a `deploy/` amb tot el §12.2). El CTO el revisa (camí sensible: revisió de seguretat i etiqueta d'Albert).
3. **Després, tu:** crees l'entrada DNS `u.9xadn.com` cap a la IP del VPS (la IP mai al repo) i executes el guió al VPS, com vas fer amb l'enduriment.
4. **Comprovació:** des de fora, només respon el 443 i només a `/v1/s`; el panell s'obre només per túnel; un servei de telemetria no pot llegir `/var/lib/xen`; el cicle del Xen surt igual que abans.

### 12.5 Decisió

CTO49 **aprovada** per Albert el 21/12/2026 (registre de decisions, PR 99). Amb la CTO32-tel, és el disseny vigent de tot aquest document.
