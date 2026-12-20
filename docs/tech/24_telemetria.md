# 24 · Telemetria: port, catàleg, aparador i fases (CTO40–CTO48)

20/12/2026 · CTO (Claude) · Estat: **proposta**. Decideix Albert.

> **Decisió d'Albert (20/12/2026, 14:32–14:33):** no hi haurà cap màquina nova («ni ara ni d'aqui 1 mes») i la telemetria va **tota al VPS del Xen** («ho poses tot a la mateixa màquina, ÉS UNA ORDRE»). Això **modifica la CTO32** (doc 21 §1.8, §4.1 i flux F8) i descarta la CTO42. El disseny vigent és la **[§12](#12-decisió-dalbert-tot-al-vps-del-xen-amb-el-màxim-aïllament)**; les seccions 3, 6, 7 i 9 que parlen de l'aparador queden substituïdes per la §12.

Parteix de les decisions de marca **MARCA9–MARCA13, aprovades per Albert el 20/12/2026** ([lliurament 07](../brand/lliuraments/07_telemetria/README.md), registre des de la PR 60), i de la regla de seguretat **CTO32** ([doc 21 §1.8 i §4.1](21_seguretat_per_disseny.md#18-telemetria-proposta-de-marca-pr-38-pendent-daprovar)): Umami no viu mai al VPS del Xen ni al servidor de comptes.

## 0. En poques paraules

- **Una màquina nova i petita, només per a l'aparador**: la VPS-1 d'OVHcloud (2 vCores, 4 GB, 40 GB NVMe, trànsit il·limitat). Preu publicat avui a la web d'OVHcloud Espanya: **3,81 €/mes sense IVA, 4,61 €/mes amb IVA** (45,72 € / 55,32 € l'any). És un preu «des de»: confirma el final al carro, segons ubicació i compromís.
- **Quan la contractes:** no ara. El dia que fusionis l'encàrrec T1 (porta de telemetria + Umami), i en qualsevol cas **després del dia 13** (fi dels 7 dies reals) i **abans d'anunciar el lloc** o de la primera persona a l'app. Així no pagues una màquina parada i no toques res durant la prova del Xen.
- **El que pots fer ja, sense màquina:** donar d'alta `9xadn.com` a Google Search Console i a Bing Webmaster Tools (una entrada DNS cadascun). El lloc ja és en línia a GitHub Pages.
- **Dues troballes que canvien el disseny del lliurament 07:**
  1. **Umami sol no compleix la MARCA11.** Desa marques de temps exactes, calcula un identificador de sessió a partir de la IP i del navegador, pot desar la ciutat i no valida el catàleg. Proposo posar davant d'Umami una **porta pròpia petita** (`xen-porta`, en Go) que valida el catàleg, llença la IP, posa el país i neutralitza el que Umami desaria de més (CTO43).
  2. **«La marca d'enviat d'avui viu al diari local» xoca amb «enviar o no enviar no canvia cap byte del diari»** i amb la congelació del diari (CTO13). Proposo que la marca visqui al mateix emmagatzematge local però **fora del diari de la trajectòria i fora de la `.9x`** (CTO44).
- **Comptadors del motor (capa 3) sense obrir el VPS del Xen:** el VPS escriu un fitxer d'agregats que ja arriba a l'ordinador d'Albert amb la còpia diària, i és l'ordinador d'Albert qui l'envia a l'aparador (CTO45). Cap flux nou cap al VPS del Xen ni des d'ell.
- **La telemetria mai decideix res**: el port només té `Emit`. Cap codi del Xen pot llegir-ne res (CTO40, CTO47).

| # | Decisió | Recomanació |
|---|---|---|
| CTO40 | Port `Telemetry` | Interfície a `app/`, tipus a un paquet fulla `telemetry/`; adaptadors `none`, `memory`, `queue`, `umami`; `explore/` i `core/` no l'importen mai; enviar és «dispara i oblida» |
| CTO41 | Catàleg `telemetry/catalog.v1.json` | Llista tancada, cada propietat enum o enter en trams; vectors compartits Go/TS; proves (a) camp fora del catàleg, (b) arquitectura, (c) bessona `none`/`memory`, (d) adaptador que falla |
| CTO42 | On viu | Màquina d'aparador pròpia (VPS-1 d'OVHcloud, UE). Caddy + `xen-porta` + Umami + Postgres. Panell només per túnel SSH. Mentre el lloc sigui a GitHub Pages, ruta d'enviament a `u.9xadn.com` |
| CTO43 | Capa 1 sense permís | Porta pròpia davant d'Umami (opció A); script propi de < 2 KB en lloc del d'Umami; sense galetes ni res desat; IP llençada; 13 mesos |
| CTO44 | Capa 2 amb permís | Interruptor a O5 apagat fins al sí, adaptador `queue` per a «Què enviem», `actiu` com a màxim un cop al dia, marca d'enviat fora del diari |
| CTO45 | Capa 3 del motor | `xen-run comptadors` al VPS, fitxer agregat dins la còpia diària, enviament des de l'ordinador d'Albert (opció A) |
| CTO46 | Robots i cercadors | Search Console i Bing ara; GoAccess sobre el registre de Caddy sense IP quan el lloc passi a l'aparador |
| CTO47 | `/estat` i «només informa» | Fitxer d'agregats públic generat un cop al dia, amb la proporció de sí i n ≥ 20; regla de codi: res llegeix la telemetria per decidir |
| CTO48 | Fases i calendari | T0 ara (docs i cercadors), T1 abans d'anunciar el lloc, T2 abans de la primera persona a l'app, T3 a partir de ~50 persones |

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
| **c** | `app/` | **Bessona:** 30 llavors × 20 cicles sobre fixture amb `none` i amb `memory`. El diari ha de ser idèntic byte a byte i totes les decisions iguals. Amb `memory` hi ha d'haver senyals (si no, la prova no prova res) |
| **d** | `app/` | El mateix amb un adaptador que **retorna error**, un que **panica** (recuperat dins l'adaptador) i un que **dorm** 10 s: diari idèntic i el cicle no tarda més d'1 s de més |

**Recomanació: tal com és aquí.**

## 3. CTO42 · On viu: màquina d'aparador pròpia

### 3.1 La màquina

| | |
|---|---|
| Proveïdor i model | OVHcloud **VPS-1** (gamma «VPS 2027»): 2 vCores, 4 GB de RAM, 40 GB NVMe, trànsit il·limitat, 500 Mb/s, còpia setmanal inclosa |
| Preu (web d'OVHcloud Espanya, 20/12/2026) | **3,81 €/mes + IVA · 4,61 €/mes IVA inclòs** (és «des de»; el carro dona el preu final) |
| Ubicació | Un centre de dades de la UE. Proposo un de diferent del VPS del Xen (Estrasburg), per exemple Gravelines, perquè una avaria d'un centre no s'emporti les dues coses |
| Sistema | El mateix Ubuntu i els mateixos guions d'enduriment (`/mnt/project-files/cto/vps/`), amb **una clau SSH pròpia** d'aquesta màquina (F7) i 2FA al compte d'OVHcloud |
| Encaix amb la CTO32 | És l'opció **A** del doc 21 §4.1. Aprovar la CTO42 resol aquest punt de la CTO32.4 per a pàgines i telemetria |

Per què n'hi ha prou: Umami amb Postgres demana pocs recursos amb el volum d'un pilot; GoAccess i Caddy són lleugers. Si un dia no n'hi ha prou, es puja de model sense reinstal·lar.

### 3.2 Què hi corre

```
internet ──443──► Caddy ──► xen-porta (127.0.0.1) ──► Umami (Docker, 127.0.0.1) ──► Postgres (Docker, xarxa interna)
                     └────► fitxers estàtics del lloc (quan deixi GitHub Pages) i /estat
Albert ──SSH (túnel)──► panell d'Umami (127.0.0.1:3000)
```

- **A internet, només dues coses:** la ruta d'enviament `POST /v1/s` de `xen-porta` i, quan toqui, el lloc estàtic. El panell d'Umami i Postgres **no** escolten fora de `127.0.0.1`; Albert hi entra per túnel SSH (`ssh -L 3000:127.0.0.1:3000 …`).
- **Mentre el lloc sigui a GitHub Pages:** l'aparador només serveix `u.9xadn.com` (ruta d'enviament). Cap tercer al mig: ni CDN ni servei d'analítica.
- **Res de comptes ni de diaris** en aquesta màquina, ni cap credencial del VPS del Xen o del servidor de comptes (F4 i F8 intactes).
- Docker només aquí, mai al servidor de comptes (doc 21 §4.1).
- Còpia de Postgres xifrada amb `age` (com doc 21 §4.6), retenció 30 dies; les dades brutes viuen 13 mesos a la base (CTO43).

### 3.3 Opcions

| Opció | Pros | Contres |
|---|---|---|
| **A · VPS-1 pròpia d'aparador** | Un error a Umami, Docker o Postgres no toca cap clau ni cap diari. Barata | Una màquina més per mantenir (4,61 €/mes) |
| B · Al servidor de comptes | Cap màquina nova | Docker i Postgres al costat de les claus. La CTO32 ho exclou |
| C · Al VPS del Xen | Cap màquina nova | Obre a internet la màquina del diari en clar. La CTO32 ho exclou |
| D · Umami Cloud o un altre servei | Res a mantenir | Tercer amb les dades; contradiu MARCA11 («cap eina de tercers») |

**Recomanació: A.**

## 4. CTO43 · Capa 1 sense permís

### 4.1 El problema d'Umami sol

Umami és bona eina per veure gràfiques, però tal com ve:

- desa **l'hora exacta** de cada esdeveniment (la MARCA11 diu «el servidor arrodoneix al dia»);
- calcula un **identificador de sessió** a partir de la IP, el navegador i una sal que canvia periòdicament: no desa la IP, però sí una empremta estable durant setmanes (contra MARCA11 i MARCA12);
- pot desar **ciutat i regió** si té base de geolocalització (MARCA11: només país);
- accepta **qualsevol esdeveniment amb qualsevol dada**: no valida el catàleg ni limita per IP (amenaça A10).

El Builder ha de confirmar aquests punts sobre la versió exacta d'Umami que es fixi (etiqueta i SHA de la imatge), però el disseny següent els neutralitza igualment.

### 4.2 `xen-porta`: una porta pròpia davant d'Umami

Servei Go petit (`cmd/xen-porta`, ~300 línies), a l'aparador, darrere de Caddy:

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
| **A · Umami darrere de `xen-porta`** | Compleix MARCA11 i A10; Albert té el panell d'Umami | Una peça pròpia a mantenir; dues tasques nocturnes sobre la base d'Umami (s'han de revisar a cada versió) |
| B · Només col·lector propi (sense Umami) | Encara més petit: desa directament comptadors per dia; sense Docker ni Postgres | Sense panell: Albert veu `/estat` i taules. El lliurament 07 ja el preveia «a partir de ~50 persones» |
| C · Umami sol, com deia el lliurament | Res a programar | Hores exactes, empremta de sessió, ciutat, sense catàleg al servidor: trenca MARCA11 i la CTO32 §1.8 |

**Recomanació: A.** Si en implementar-la la neutralització d'Umami resulta fràgil (punts 4 i 5 de §4.2), passar a B sense canviar ni el port ni el catàleg.

**Conseqüència que cal acceptar:** sense identificador, no hi ha embuts «per persona». O1→O6 es llegeix com a recomptes per pas i per dia. És el que demana la MARCA12.

## 5. CTO44 · Capa 2 amb permís

- **Interruptor propi a O5** («Fins on pot anar»), **apagat** fins que la persona diu sí. Fins aleshores, l'adaptador és `none` i no es desa res de telemetria al dispositiu. La resposta a O5 només es compta com a `permis_telemetria` (capa 1, recompte).
- **«Què enviem»**: pantalla que llegeix la cua de l'adaptador `queue` i mostra el JSON literal. L'interruptor es pot apagar sempre; apagar-lo buida la cua.
- **`actiu`** com a màxim un cop al dia: `cohort` (setmana ISO de naixement), `dia_de_vida` en trams (0, 1, 2-3, 4-7, 8-14, 15-30, 31+), `origen` i `pregunta_nova`. Sense identificador del Xen, la persona ni el dispositiu. El dia de vida es calcula al dispositiu a partir del naixement del diari; el diari es **llegeix**, no s'escriu.
- **On viu la marca «avui ja enviat».** El lliurament 07 diu «al diari local». Però el diari és la trajectòria que es reprodueix byte a byte i que es congela (CTO13), i la prova c exigeix que enviar o no enviar no en canviï cap byte. Opcions:

| Opció | Pros | Contres |
|---|---|---|
| **A · Al mateix emmagatzematge local, en un registre a part** (`telemetria.json` a la carpeta del Xen, o una clau pròpia a IndexedDB), **fora del diari i fora de la `.9x`** | La prova c es manté; la marca no viatja enlloc; es crea només després del sí | No es restaura en un dispositiu nou: com a molt, un `actiu` de més aquell dia |
| B · Com a esdeveniment del diari | Una sola font | Trenca la prova c i el format congelat (CTO13); la telemetria entraria a la `.9x` |

**Recomanació: A.** Es manté el sentit de MARCA12 («la marca viu al dispositiu, no al servidor»).

- **Percentatges només amb n ≥ 20**; per sota, recomptes (CTO47).
- **Enviament:** l'adaptador `queue` envia el lot en un moment a l'atzar del dia, no a l'hora del cicle ni a l'obrir l'app, perquè ni l'hora d'arribada a la porta digui res.

## 6. CTO45 · Capa 3: comptadors del motor sense obrir el VPS del Xen

Avui l'únic Xen que fa cicles és el d'Albert, al VPS del Xen, que no serveix res a internet i només surt cap a Wikidata i Wikipedia (CTO2, doc 14). Els comptadors es fan **a partir del diari**, no a dins del cicle:

1. **`xen-run comptadors --data DIR --dia D`**: llegeix el diari i escriu `comptadors/AAAA-MM-DD.json` amb un senyal `cicle` per cicle del dia (`resultat`, `peticions` en tram contra els 60 de la CTO9, `durada_s` en tram, `error` amb codi fix). Validat amb `telemetry.Validate`. Cap camí, QID, títol ni hora.
2. Aquest fitxer viatja **amb la còpia diària** que ja porta la carpeta del Xen a l'ordinador d'Albert per `rsync` (doc 14 pas 12, CTO4 v2).
3. A l'ordinador d'Albert, **`xen-run envia-comptadors`** el torna a validar i l'envia a `xen-porta` per HTTPS.

| Opció | Pros | Contres |
|---|---|---|
| **A · Via l'ordinador d'Albert** | Cap flux nou cap al VPS del Xen ni des d'ell: F4 i F8 intactes, CTO2 intacta | Un dia de retard; si l'ordinador no s'engega, s'acumulen fitxers i s'envien després |
| B · El VPS del Xen envia directament a l'aparador | Al dia | Afegeix un host a la llista de sortida (CTO2) i una credencial d'escriptura al VPS del diari |
| C · L'aparador va a buscar els comptadors per SSH | Al dia | Una màquina oberta a internet amb una clau per entrar al VPS del diari. **No** |

**Recomanació: A.** Quan hi hagi Xens que corrin en dispositius de persones, la capa 3 d'aquells Xens va per la capa 2 (amb permís); la capa 3 «de servei» només compta el que corri en màquines de 9xadn.

## 7. CTO46 · Robots de cerca i d'IA per pàgina de troballa

- **Ara:** Google Search Console i Bing Webmaster Tools per a `9xadn.com`, verificats amb una entrada DNS cadascun (no cal res a la pàgina). Miren el lloc des de fora i diuen consultes, indexació i errors per pàgina. Ho fa Albert (els comptes són seus).
- **GitHub Pages no dona registres.** Mentre el lloc hi sigui, no hi ha recompte de robots d'IA.
- **Quan el lloc passi a l'aparador:** Caddy escriu un registre **sense IP** (filtre que esborra l'adreça remota) amb data, camí, estat i agent; retenció 30 dies. **GoAccess** en fa un informe estàtic per agent (GPTBot, ClaudeBot, PerplexityBot, Google-Extended, Bingbot, Googlebot…) i per pàgina de troballa, vist per túnel SSH o publicat agregat a `/estat`.
- Sense IP no es poden distingir robots falsos que diuen ser GPTBot. S'accepta: és una mesura orientativa, i `/estat` ho diu.

**Recomanació: tal com és aquí.**

## 8. CTO47 · `/estat` i «la telemetria només informa»

- **Dades:** un cop al dia, `xen-porta` (o una tasca al costat) genera `estat.json` agregat: recomptes per setmana, D1/D7/D30 per cohort, proporció de sí a O5 al costat de cada xifra de la capa 2, i la incertesa (n i, si n < 20, cap percentatge). La pàgina `/estat` (aspecte i textos) és cosa de marca i UX; aquí només fixo les dades.
- **Regla de codi:** el port només té `Emit`; cap paquet de `explore/`, `app/` ni `adapter/` llegeix res de l'aparador, i `xen-porta` no té cap ruta de lectura cap al Xen. Cap llindar, alarma ni canvi de comportament automàtic surt de la telemetria. Si mai es vol, és una decisió nova d'Albert.

**Recomanació: tal com és aquí.**

## 9. CTO48 · Fases i què necessito d'Albert

| Fase | Quan | Què | Qui |
|---|---|---|---|
| **T0** | Ara (pot ser durant els dies reals: no toca el Xen) | Aquest document; alta a Search Console i Bing | CTO; Albert (15 min) |
| **T1** | Després del dia 13 i **abans d'anunciar el lloc** | Encàrrec T1: `telemetry/` + catàleg + vectors + proves a–d (Go), `xen-porta`, desplegament de l'aparador (Caddy, Umami, Postgres, tasques nocturnes), script propi a les pàgines, `u.9xadn.com` | Builder (2–3 dies); Albert contracta la VPS-1 i crea l'entrada DNS |
| **T1b** | Amb T1 | `xen-run comptadors` i `envia-comptadors` (capa 3) | Builder (0,5 dia) |
| **T1c** | Quan el lloc deixi GitHub Pages | Lloc estàtic a l'aparador, registre de Caddy sense IP, GoAccess, `/estat` | Builder, i marca/UX per a `/estat` |
| **T2** | **Abans de la primera persona a l'app** (amb la UI represa, D13) | Port en TypeScript, O1–O6, interruptor a O5, «Què enviem», errors amb codi fix, cohorts | Builder |
| **T3** | A partir de ~50 persones | Bugsink a l'aparador amb permís propi; valorar passar a l'opció B de la CTO43 | CTO proposa, Albert decideix |

**El que necessito d'Albert:**

1. **Ara:** alta de `9xadn.com` a Search Console i a Bing Webmaster Tools (una entrada TXT al DNS cadascun).
2. **A T1:** contractar la **VPS-1 d'OVHcloud** (3,81 €/mes + IVA, 4,61 € amb IVA), a la UE i en un centre diferent del VPS del Xen; 2FA al compte d'OVHcloud (ja hauria d'estar); una clau SSH nova per a aquesta màquina; i una entrada DNS `u.9xadn.com` cap a la IP de la màquina (la IP mai al repo).
3. **Abans de publicar res amb telemetria:** la revisió jurídica curta de la política de privacitat que ja demana el lliurament 07.

**Impacte a l'sprint:** cap. Res d'això entra abans del dia 13 excepte T0.

---

## 10. Materials afectats

- [06 §7](06_arquitectura_hexagonal.md#7-què-guanyem-i-què-costa): la frase sobre el port de telemetria s'actualitza en aquesta PR.
- [21 §1.8](21_seguretat_per_disseny.md#18-telemetria-proposta-de-marca-pr-38-pendent-daprovar): el títol deia «pendent d'aprovar»; ara les MARCA9–13 són aprovades i el detall és aquí. La ruta d'enviament passa a ser la de `xen-porta`. S'actualitza en aquesta PR.
- Lliurament 07 de marca: no el toco. Les dues troballes (§0) les ha de tenir en compte el rol de marca: «Umami sol» no compleix la MARCA11, i la marca d'enviat no va dins el diari.

## 11. Què ha de decidir Albert

1. **CTO40** port `Telemetry` (A). Recomano A.
2. **CTO41** catàleg tancat i proves a–d. Recomano tal com és.
3. **CTO42** màquina d'aparador VPS-1 d'OVHcloud (A). Recomano A.
4. **CTO43** Umami darrere de `xen-porta` (A), amb B com a sortida. Recomano A.
5. **CTO44** capa 2, amb la marca d'enviat fora del diari (A). Recomano A.
6. **CTO45** comptadors via l'ordinador d'Albert (A). Recomano A.
7. **CTO46** cercadors ara, GoAccess quan el lloc sigui a l'aparador. Recomano tal com és.
8. **CTO47** `/estat` i regla «només informa». Recomano tal com és.
9. **CTO48** fases T0–T3. Recomano tal com és.

Es pot aprovar sencera:

```
CTO40–CTO48 aprovades tal com estan al doc 24 (telemetria).
```

---

## 12. Decisió d'Albert: tot al VPS del Xen, amb el màxim aïllament

**Decisió (20/12/2026):** «de moment NO HI HA NOU VPS», «no penso contractar nova màquina», «ni ara ni d'aqui 1 mes» i «ho poses tot a la mateixa màquina, ÉS UNA ORDRE». Queda registrada com a decisió seva (fila **CTO32-tel** del registre). **Modifica la CTO32:** la regla «Umami mai a la mateixa màquina que el diari» (doc 21 §1.8, §4.1, F8) deixa de valer per a la telemetria. La resta de la CTO32 no canvia.

El que segueix és **com fer-ho amb el màxim aïllament possible dins d'una sola màquina** (proposat, CTO49).

### 12.1 El risc que s'accepta, dit clar

- El VPS del Xen deixa de ser una màquina sense res obert a internet: hi haurà un port **443** obert.
- Si algú trobés una falla en el programa que escolta aquest port i aconseguís ser administrador de la màquina, podria llegir el diari d'Albert en clar. L'aïllament de sota fa que calgui trencar **dues** barreres (el programa i després el sistema), no una.
- L'adreça IP del VPS del Xen passa a ser pública al DNS (`u.9xadn.com`).

### 12.2 CTO49 · Disseny dins la mateixa màquina

```
internet ──443──► Caddy (usuari caddy) ──socket local──► xen-porta (usuari porta) ──127.0.0.1──► Umami (usuari umami) ──socket──► Postgres
                                                                                                    ▲
Albert ──SSH (túnel)──────────────────────────────────────────────────────────────────────────────┘  panell
xen-run (usuari xen, diari a /var/lib/xen, 0700) ──escriu només──► /var/lib/telemetria/entrada (bústia)
```

1. **Només una porta oberta, i Umami no hi és.** A internet només hi ha Caddy al 443, que passa la ruta `POST /v1/s` a `xen-porta` i res més (qualsevol altra ruta: 404). Umami i Postgres escolten només dins la màquina; el panell d'Umami s'obre per túnel SSH.
2. **Un usuari per peça.** `xen`, `caddy`, `porta`, `umami`, `postgres`. Cap pot llegir el diari: `/var/lib/xen` és de `xen` amb permisos 0700, i els serveis de telemetria tenen `InaccessiblePaths=/var/lib/xen` a `systemd`, així que ni tan sols hi veuen la carpeta.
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

Proposo muntar-ho **després del dia 13**, quan acaben els 7 dies reals, per no tocar el VPS mentre el Xen fa la prova. Si el vols abans, és decisió teva.

1. **Ara:** alta de `9xadn.com` a Search Console i a Bing (una entrada DNS cadascun).
2. **Després del dia 13:** el Builder fa l'encàrrec T1 (port, catàleg, porta, guió d'instal·lació a `deploy/` amb tot el §12.2). El CTO el revisa.
3. **Tu:** crees l'entrada DNS `u.9xadn.com` cap a la IP del VPS (la IP mai al repo) i executes el guió al VPS, com vas fer amb l'enduriment.
4. **Comprovació:** des de fora, només respon el 443 i només a `/v1/s`; el panell s'obre només per túnel; un servei de telemetria no pot llegir `/var/lib/xen`; el cicle del Xen surt igual que abans.

### 12.5 Què ha de decidir Albert

La decisió de lloc ja és seva i està registrada. Queda per aprovar el **com**:

```
CTO49 aprovada tal com està al doc 24 §12.
```
