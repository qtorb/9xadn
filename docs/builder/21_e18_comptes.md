# 21 · E18 · Comptes: `identitat/` i `xen-id`

21/12/2026 · Builder (Claude). L'encàrrec és l'E18 del doc 25: comptes com a la CTO53 de la versió 1, ara amb un sol compte (CTO54.2). Albert el va passar el 21/12/2026 amb l'E19. Ha de ser a `main` el Ds 26/12. Les especificacions són el doc 20 (§1, §4, §7.1, §10 i annexos A i B, sense els trossos de clau) i el doc 21 (§1.6, §4.2–4.5).

Totes les proves fan servir dades sintètiques: adreces `example.org`, IP de documentació (RFC 5737) i contrasenyes inventades.

## 1. Què hi ha

| Peça | On | Què fa |
|---|---|---|
| Domini | `identitat/` | Les regles i res més: contrasenya, TOTP, codis, sessions, límits, restabliment, recuperació diferida, registre de seguretat. Sense `net/http`, `database/sql`, `time`, `os` ni `crypto/rand`: `arch_test.go` ho comprova |
| Ports | `identitat/ports.go` | `Comptes` (comptes i registre, amb comprovació de versió), `Correu`, `Caixa`, `Rellotge`, `Atzar`, `Hash`, `Comunes` |
| Comptes | `adapter/comptes/sqlite`, `adapter/comptes/memoria` | SQLite (`modernc.org/sqlite`, sense cgo): mode WAL, fitxer 0600, `synchronous=FULL`, consultes sempre amb paràmetres. Memòria per a les proves |
| Caixa | `adapter/caixa` | AES-256-GCM amb la clau del servidor, llegida d'un fitxer (credencial de `systemd`). Refusa un fitxer que puguin llegir altres |
| Hash | `adapter/argon2id` | Argon2id amb 64 MiB, 3 passades i 1 fil (annex A), com a màxim 4 alhora (doc 21 §4.3) |
| Contrasenyes comunes | `adapter/contrasenyes` | 10.000 contrasenyes de 12 o més caràcters, dins del binari (BUILDER207) |
| Correu | `adapter/correu/smtp`, `adapter/correu/fitxer` | SMTP amb STARTTLS obligatori (TLS 1.3, o 1.2 només amb ECDHE i xifrat autenticat) i autenticació. Fitxers JSON per a les proves |
| Servidor | `cmd/xen-id` | API JSON a 127.0.0.1, darrere de Caddy. Ordres `alta`, `serveix` i `verifica` |

### 1.1 Regles (doc 20 §1 i §4.3)

- **Contrasenya.** De 12 a 128 caràcters, sense regles de composició, i no pot ser a la llista local. Es desa amb Argon2id i una sal pròpia.
- **TOTP.** Obligatori des de l'alta. Segueix l'RFC 6238: 6 xifres, passos de 30 s i ±1 pas de tolerància. Un codi no serveix dues vegades, ni tampoc un d'anterior al darrer acceptat. El secret es desa segellat per la caixa, amb la referència del compte com a dades associades.
- **Codis de recuperació.** 10 codis de 16 caràcters base32 (80 bits), que es mostren una sola vegada en grups de quatre. Cada codi serveix una vegada, i fer-ne servir un envia un correu d'avís.
- **Entrada en dos passos.** La contrasenya dona un testimoni de 5 minuts. Després cal el TOTP o un codi; amb 5 errors, es torna a començar per la contrasenya.
- **Sessió.** Galeta `__Host-xen-sessio` amb `HttpOnly`, `Secure`, `SameSite=Strict` i `Path=/`. El servidor en desa el SHA-256. Caduca als 30 dies, o als 14 sense ús.
- **Què tanca totes les sessions:** canviar la contrasenya, canviar el TOTP o generar codis nous, també la sessió actual (BUILDER216).
- **Contrasenya errònia.** Espera creixent d'1, 2, 4… fins a 60 s. Amb 10 errors en una hora, bloqueig de 15 minuts i correu. No hi ha mai bloqueig permanent. L'espera es comprova abans del hash lent.
- **Canvis al compte** (contrasenya, codis, TOTP, recuperació diferida): demanen la sessió, la contrasenya i un codi. Els errors compten com a contrasenyes errònies.
- **Restabliment per correu.**
  - L'enllaç dura 30 minuts i serveix una sola vegada. Cada enllaç nou anul·la l'anterior.
  - L'enllaç sol no basta: també cal el TOTP o un codi, i amb 5 errors l'enllaç deixa de servir.
  - Com a màxim 3 correus per hora i compte.
  - La resposta és la mateixa tant si el compte existeix com si no.
- **Correus d'avís:** canvi de contrasenya, canvi de segon factor (TOTP, codis o recuperació diferida), ús d'un codi i bloqueig.

### 1.2 Recuperació diferida de 7 dies (doc 20 §10, sense trossos de clau: CTO54.2)

Màquina d'estats: `en espera → confirmada → alliberada`, i en qualsevol moment `aturada` o `caducada`. No hi ha cap ordre ni cap ruta que alliberi o escurci una recuperació.

1. **Sol·licitud** amb el correu. La resposta és la mateixa sempre. No passa res si:
   - el compte no existeix;
   - la recuperació diferida està desactivada;
   - ja n'hi ha una en curs;
   - el compte està bloquejat per massa sol·licituds.
2. **Avisos** els dies 0, 1, 3, 5, 6 i 7.
   - Cada avís porta un enllaç «No he estat jo» nou.
   - L'avís del dia 7 també porta l'enllaç final.
   - El servidor fa la ronda cada minut. Si ha estat aturat, envia un sol avís, el del darrer dia que tocava.
3. **Com s'atura:**
   - amb l'enllaç «No he estat jo» de qualsevol avís;
   - amb el botó d'una sessió oberta (`estat` mostra la recuperació en curs);
   - en entrar amb contrasenya i segon factor;
   - en desactivar la recuperació diferida.
4. **Enllaç final.** Només existeix des del dia 7, i és vàlid durant 7 dies més.
   - En obrir-lo, la persona rep un secret TOTP nou i un testimoni de 30 minuts.
   - Després posa una contrasenya nova i un codi del TOTP nou. Llavors rep 10 codis nous i es tanquen totes les sessions.
5. **Límit.** Com a màxim 3 sol·licituds en 30 dies. A la quarta, 30 dies sense poder-ne demanar cap i correu d'avís.
6. **Fre global.** Si en 24 hores hi ha `--fre` sol·licituds o més (per defecte, 3) d'entre tots els comptes, les noves esperen 14 dies i s'envia una alerta a `--alerta`. El fre només allarga l'espera.
7. **Activació.** Activada per defecte. Es desactiva des del compte, amb contrasenya i codi.

### 1.3 Registre de seguretat

- Cada pas és una entrada encadenada amb el SHA-256 de l'anterior: alta, contrasenya, segon factor, entrada, sortida, canvis, restabliment, cada pas de la recuperació i el fre.
- `VerificaRegistre` detecta una entrada canviada o esborrada, i `xen-id verifica` comprova la cadena sencera.
- Les entrades no porten l'adreça sinó una referència aleatòria del compte, i mai porten contrasenyes, codis ni testimonis.
- La persona veu les seves entrades a `GET /api/registre`.

### 1.4 HTTP (doc 21 §4.2–4.3)

- **Capçaleres a totes les respostes:**
  - `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'`;
  - `X-Content-Type-Options: nosniff`;
  - `Referrer-Policy: no-referrer`;
  - `Cross-Origin-Resource-Policy: same-site`;
  - `Cache-Control: no-store`.
- **Peticions que canvien coses (POST):**
  - han de portar `Origin` igual a l'origen exacte de l'app, i `Content-Type: application/json`;
  - el JSON ha de ser un sol objecte, sense camps desconeguts;
  - mida màxima de 64 KB.
- **CORS:** només l'origen exacte, amb credencials.
- **Límits per IP:** 30 peticions d'entrada o d'enllaç per minut, i 300 de qualsevol mena. La IP és la que passa Caddy (`X-Forwarded-For`), però només si la petició arriba per loopback.
- **Errors:** respostes curtes (`credencials`, `espera` amb `Retry-After`, `sessio`, `enllac`, `contrasenya` amb el motiu, `estat`, `mida`, `peticio`). Un error intern s'anota sense el cos de la petició.
- **Servidor:**
  - escolta només en una adreça de loopback (refusa qualsevol altra);
  - l'origen ha de ser `https://host`;
  - temps màxims de lectura i d'escriptura, i capçaleres de 16 KB com a màxim.

Rutes:

| Ruta | Què fa |
|---|---|
| `POST /api/entrada`, `POST /api/entrada/segon` | Contrasenya; després TOTP o codi, i la galeta |
| `POST /api/sortida`, `GET /api/estat`, `GET /api/registre` | Amb la sessió |
| `POST /api/contrasenya`, `/api/codis`, `/api/totp`, `/api/totp/confirma`, `/api/diferida` | Canvis, amb la sessió, la contrasenya i un codi (`totp/confirma`, amb un codi del TOTP nou) |
| `POST /api/restabliment`, `/api/restabliment/fi` | Restabliment |
| `POST /api/recuperacio`, `/atura`, `/confirma`, `/completa` | Recuperació diferida |

Els enllaços dels correus porten el testimoni al fragment: `https://<app>/#restabliment=…`, `#atura=…` i `#confirma=…`. Així no arriben mai als registres de cap servidor ni a cap `Referer`. L'app (E19) els llegeix i crida l'API.

## 2. Decisions del Builder (les aprova Albert; fusionar no les aprova)

| # | Decisió | Per què |
|---|---|---|
| BUILDER205 | **Un sol compte, creat amb `xen-id alta`** al servidor. No hi ha alta pública ni correu de verificació. La contrasenya entra per l'entrada estàndard; el TOTP (`otpauth://`) i els 10 codis es mostren una sola vegada. Una segona alta dona `ja_hi_ha` | CTO54.2: a la v0.1 només hi ha el compte d'Albert. Una pàgina d'alta oberta seria superfície sense ús. La contrasenya no va com a argument perquè sortiria a la llista de processos |
| BUILDER206 | **Codis de recuperació i testimonis amb SHA-256**, no amb Argon2id: els codis porten una sal del compte i els testimonis no en porten. **Ajusta l'annex A**, que deia Argon2id per als codis | Els codis tenen 80 bits a l'atzar i els testimonis 256: cap atac de diccionari no hi arriba, i un hash lent no hi afegeix res. Amb Argon2id, cada intent costaria 10 hashos de 64 MiB, i això és una porta a la saturació (A9) |
| BUILDER207 | **Llista de contrasenyes comunes:** les 10.000 primeres de 12 o més caràcters de la llista `xato-net-10-million-passwords-1000000` de SecLists (MIT), en minúscules (141 KB dins del binari). La llicència i l'origen són a `adapter/contrasenyes/LLICENCIA.md` | Les més curtes ja les refusa la longitud. La llista viu dins del binari, i per tant no surt cap consulta a fora |
| BUILDER208 | **La contrasenya arriba al servidor per TLS** i el servidor en fa l'Argon2id. A la v0.1 no hi ha la derivació PBKDF2 + HKDF del client que demana l'annex A | La derivació al client existeix per embolcallar la clau del Xen, i a la v0.1 no hi ha custòdia (CTO54.2: el registre és al VPS). El domini rep uns bytes: quan arribi la custòdia, el client hi enviarà la clau d'entrada sense canviar el domini. **Risc:** la contrasenya és en clar a la memòria de `xen-id` durant la petició |
| BUILDER209 | **Primeres dependències del repo:** `golang.org/x/crypto` v0.62.0 (Argon2id, de l'equip de Go) i `modernc.org/sqlite` v1.64.0 (SQLite en Go pur, sense cgo). La segona n'arrossega 9 d'indirectes (`modernc.org/libc`, `mathutil`, `memory`, `golang.org/x/sys`, `go-humanize`, `google/uuid`, `go-isatty`, `go-strftime` i `bigfft`), totes amb llicència BSD o MIT. Només les fa servir `cmd/xen-id`: ni `xen-run` ni la PWA no en compilen cap | Les dues les recomana el doc 20 §4.2. Sense cgo, el binari és estàtic i el desplegament, simple. L'alternativa (PostgreSQL) demana un servidor més. El gate `seguretat` hi passa `govulncheck` i en fa l'SBOM; aquí no s'ha pogut executar `govulncheck` (la xarxa no hi arriba) |
| BUILDER210 | **Textos dels correus** funcionals i en català, sense marca, a `adapter/correu/smtp`. Els testimonis van al fragment dels enllaços. Els ha de revisar Marca/UX | Els textos són de Marca. Aquests només diuen el necessari perquè la persona pugui actuar |
| BUILDER211 | **Límits per IP en memòria** al procés (com a màxim 10.000 IP). Els límits per compte són a la base de dades | Els límits per compte són els que importen per a la seguretat del compte, i amb un reinici no es perden. Els per IP protegeixen el procés; amb un sol servidor no cal compartir-los |
| BUILDER212 | **Cada compte és una fila JSON amb una columna de versió.** Un testimoni es busca recorrent els comptes | Un sol compte: una taula per sessió o testimoni seria més codi i més errors possibles. Amb més comptes caldrà un índex pel hash, i és només un canvi a l'adaptador |
| BUILDER213 | **Un sol fil a la vegada** dins del servei (un *mutex*), i l'Argon2id amb un semàfor de 4 | El mutex evita curses en els comptadors d'intents. Amb un compte, el coll d'ampolla és el hash, i el límit per IP ja frena les entrades falses |
| BUILDER214 | **`ErrEspera` revela** que el compte existeix a qui ja hi ha fallat una contrasenya. Una adreça sense compte no espera mai | Sense l'espera visible, el titular no sabria per què falla una contrasenya bona. Amb un sol compte d'una adreça coneguda, no hi ha res a amagar. Per al restabliment i la recuperació, la resposta és idèntica (doc 20 §1.3) |
| BUILDER215 | **Detalls de la recuperació** que el doc 20 no fixa: dies d'avís per a 14 dies (0, 1, 3, 5, 7, 9, 11, 13 i 14); l'enllaç final, vàlid 7 dies; el pas d'alliberament, 30 minuts i 5 intents; cal provar el TOTP nou amb un codi; el fre compta les sol·licituds en espera de les darreres 24 hores i el llindar és `--fre` (per defecte 3) | El doc 21 §4.5 deixa el llindar per a quan hi hagi volum real. Demanar un codi del TOTP nou evita quedar fora per un QR mal llegit |
| BUILDER216 | **Generar codis o canviar el TOTP tanca totes les sessions**, també la que ho fa. La resposta porta els codis o el TOTP nou abans de tancar-la | El doc 20 §1.1.6 ho diu per al 2FA, i els codis en formen part |
| BUILDER217 | **El registre de seguretat desa la IP i una referència aleatòria del compte, no l'adreça.** La retenció de 90 dies (doc 21 §4.7) encara no està feta | La IP la demana el doc 20 §10.1.7. L'adreça no fa falta per comparar registres |
| BUILDER218 | **`cmd/xen-id` i `adapter/comptes/sqlite` porten `//go:build !js`**: no es compilen per al navegador | `modernc.org/sqlite` no existeix per a `js/wasm`, i el gate `seguretat` passa `govulncheck` també amb `GOOS=js GOARCH=wasm ./...`. Un servidor no té res a fer a la PWA; així el gate no s'ha de tocar |
| BUILDER227 | **Les fallades del segon factor es compten per compte** (`FalladesSegon`), i una contrasenya correcta no les esborra. Hi compten les del repte d'entrada i les de l'enllaç de restabliment. La desena en una hora bloqueja el compte 15 minuts (el mateix `BloquejatFins` que les contrasenyes), invalida el repte i l'enllaç pendents i envia el correu `avis_segon_factor`. Només una entrada completa, o un restabliment o una recuperació completa, les esborra | Revisió de seguretat del CTO a la PR 106 (punt 1): abans, qui tenia la contrasenya podia repetir sense fi «contrasenya → 5 codis», i només el frenaven els límits per IP, que són en memòria. Els 5 intents per repte es mantenen |

## 3. Què no hi és (i on va)

- **Desplegament:** la unitat de `systemd` amb l'enduriment del doc 21 §4.4, Caddy, la credencial de la clau, el tallafoc de sortida i la còpia `age`. Són de l'**E21b** (Dt 29/12).
- **Connexió amb `xen-api`:** com valida `xen-api` la sessió. És de l'**E19**.
- **No es fan a la v0.1:** l'alta pública amb verificació de correu, el correu secundari opcional i les operacions `Exportar` i `Esborrar` del compte. Només hi ha un compte, que es crea al servidor.
- **Retenció del registre de seguretat:** 90 dies, encara no feta (BUILDER217).

## 4. Proves

- **`identitat`:**
  - vectors SHA-1 de l'RFC 6238 (amb 8 i 6 xifres);
  - tolerància i reutilització del TOTP;
  - alta i política de contrasenyes;
  - entrada en dos passos;
  - espera 1, 2, 4… 60 s i bloqueig de 15 minuts amb correu;
  - caducitat de les sessions (14 i 30 dies);
  - canvis que tanquen sessions;
  - restabliment (adreça sense compte, 3 per hora, segon factor, 5 intents, caducitat, un sol ús);
  - recuperació: els 6 avisos; el camí sencer; que no es pot confirmar abans de 7 dies amb cap enllaç; aturar-la de tres maneres; límit de 3 en 30 dies; desactivada; fre de 14 dies amb alerta; caducitat;
  - registre: cadena, detecció d'un canvi i d'un esborrat, i cap secret ni cap adreça.
  - Tot amb rellotge fals.
- **Adaptadors:**
  - SQLite: 0600, WAL, versió, una alta repetida, registre, tornar a obrir;
  - caixa: nonce aleatori, AD, manipulació, clau equivocada, permisos del fitxer;
  - Argon2id: paràmetres, i mai més de 4 alhora;
  - llista de contrasenyes comunes;
  - SMTP: totes les plantilles, testimonis al fragment, refús d'adreces amb salts de línia.
- **`cmd/xen-id`:**
  - capçaleres a totes les respostes (també a 404 i a 405);
  - `Origin`, `Content-Type`, camps desconeguts, dos objectes, 64 KB, CORS;
  - flux sencer amb la galeta i els seus atributs;
  - límit per IP i lectura de `X-Forwarded-For`;
  - enumeració de rutes;
  - `alta` i `verifica` amb SQLite i l'Argon2id real;
  - fuzz de les peticions a totes les rutes POST (cap pànic i cap 500).
