# 20 · Comptes d'usuari amb 2FA: identitat i custòdia (CTO30)

19/12/2026 · CTO (Claude) · Estat: **proposta**. El marc ja el va decidir Albert; els set punts de la CTO30 (CTO30.1–CTO30.7) els ha de decidir ell. **Res de codi fins que els decideixi.**

## 0. En poques paraules

- **Què va decidir Albert** (19/12/2026, 17:55): «el Xen tindrà COMPTES d'usuari amb 2FA i recuperació de contrasenya des de l'inici, amb servidor de 9xadn. Rebutjades les passkeys locals.» Això substitueix el principi «sense comptes / cap servidor de 9xADN guarda res» ([02 §1](02_motor_exploracio.md#1-què-ha-de-fer) i `docs/INDIVIDU.md`, «Amenazas y límites»).
- **La idea central de la proposta:** el compte serveix per **entrar** i per **guardar la clau** de la memòria del Xen, però **embolcallada de manera que 9xadn no la pugui obrir**. La memòria (el diari) continua vivint al dispositiu i a la còpia `.9x`.
- **El preu d'aquesta idea**, dit clar: si una persona perd **alhora** la contrasenya, els codis de recuperació i tots els dispositius on té el Xen, recupera el compte pel correu, però **no la memòria**. L'única manera d'evitar-ho és que 9xadn pugui llegir la clau, i llavors també la podria llegir qui entrés al servidor (§2.3).
- **Calendari:** no toca B4 ni B5 ni el primer dia real. Dins l'sprint només canvia una cosa petita al format de B6 (la còpia `.9x` v2 reserva espai per a més d'una clau). La resta va en una línia nova, **C1–C4**, mentre corren els 7 dies reals, en un **VPS a part** (§6).

| Punt | Recomanació |
|---|---|
| CTO30.1 Identitat | Correu + contrasenya (mínim 12 caràcters), 2FA amb TOTP **obligatori**, 10 codis de recuperació d'un sol ús, restabliment per correu **que també demana el TOTP o un codi** |
| CTO30.2 Què guarda el servidor | **Opció a**: només el compte i la clau embolcallada. La sincronització xifrada (b) es decideix a part quan es reprengui la UI |
| CTO30.3 `.9x` v2 i IndexedDB | El diari no es mou. B6 fa el `.9x` v2 amb una clau de dades i **ranures de clau**; el compte hi afegeix ranures, sense `9X03` |
| CTO30.4 Stack i allotjament | Servei Go `cmd/xen-id` en un **segon VPS petit** d'OVHcloud a la UE (no al del Xen), SQLite, correu per SMTP amb un proveïdor europeu, límits d'intents sense bloqueig permanent |
| CTO30.5 RGPD | Contracte (art. 6.1.b) per al compte, interès legítim (6.1.f) per als registres de seguretat; retencions fixades; esborrat en 30 dies; OVHcloud i el proveïdor de correu com a encarregats; revisió legal abans de cap persona que no sigui Albert |
| CTO30.6 Calendari | Zero dies de retard per a B4/B5. Línia C de 4–5 dies del Builder, en paral·lel als dies reals |
| CTO30.7 Hexagonal | Ports nous `Identitat` (servidor) i `Custòdia` (client), amb adaptadors substituïbles; el domini `explore` no en sap res |

## 1. CTO30.1 · Identitat

### 1.1 Alta i entrada

1. **Alta:** correu i contrasenya. El compte no s'activa fins que la persona obre l'enllaç del correu de verificació (vàlid 24 h). Comptes sense verificar s'esborren als 7 dies.
2. **Contrasenya:** mínim **12 caràcters**, sense regles de «majúscula + símbol», comprovada contra una llista local de contrasenyes comunes (sense enviar-la a cap servei extern). Màxim 128.
3. **La contrasenya no surt del dispositiu en clar.** El client en deriva una clau mestra i en fa dues de diferents: una per **entrar** (és el que rep el servidor) i una per **embolcallar** la clau del Xen (no la rep mai). Detall a l'annex A.
4. **2FA amb TOTP** (RFC 6238: 6 xifres, 30 s, ±1 interval de tolerància, un codi no es pot fer servir dues vegades). S'activa a l'alta amb un QR per a qualsevol app d'autenticació.
5. **10 codis de recuperació** d'un sol ús, de 16 caràcters, que es mostren **una sola vegada** en activar el 2FA. El servidor només en guarda el hash. Cada codi també obre la clau del Xen (§3).
6. **Sessions:** galeta `HttpOnly`, `Secure`, `SameSite=Strict`; el servidor en guarda el hash. Caduca als 30 dies, o als 14 sense ús. Canviar la contrasenya o el 2FA tanca totes les sessions.
7. **Avisos per correu:** canvi de contrasenya, canvi o desactivació del 2FA, ús d'un codi de recuperació, bloqueig temporal per intents.

**Passkeys:** rebutjades per Albert. No es proposen ni com a segon factor. Risc acceptat: el TOTP es pot pescar amb una pàgina falsa (una passkey no); ho mitiguen els avisos per correu i el bloqueig per intents.

### 1.2 El 2FA: obligatori o opcional

| Opció | Pros | Contres |
|---|---|---|
| **A · Obligatori des de l'alta** | El compte guarda la clau de la memòria: robar només la contrasenya no basta. Un sol camí, més fàcil de provar. El restabliment per correu pot exigir el segon factor | Més fricció per a públic general (cal una app d'autenticació). Més peticions d'ajuda per mòbil perdut |
| B · Opcional | Alta més fàcil | Un compte sense 2FA amb la contrasenya pescada dona la clau i la memòria. El restabliment per correu sol obre el compte: el correu passa a ser l'única porta |
| C · Obligatori quan s'activa la custòdia de la clau | Alta fàcil; protegeix quan hi ha alguna cosa a protegir | Amb l'opció a del §2, el compte **sempre** guarda la clau, així que a la pràctica és A amb un pas més |

**Recomanació: A** per al pilot. Condició per revisar-ho abans d'obrir a públic general: mesurar quantes persones abandonen l'alta al pas del 2FA (no és tasca del CTO dissenyar la pantalla; D13).

### 1.3 Restabliment de contrasenya per correu

- L'enllaç de restabliment (vàlid 30 min, un sol ús, el servidor en guarda el hash) **no basta sol**: també cal el **codi TOTP o un codi de recuperació**. Si no, el correu salta el 2FA.
- La resposta és sempre la mateixa, existeixi o no el compte (no es pot saber qui hi és registrat). Màxim 3 correus per hora i compte.
- **Si la persona ha perdut el mòbil i els codis:** restabliment amb **espera de 7 dies**, amb correus d'avís cada dia i opció de cancel·lar-lo des d'una sessió oberta. Després es torna a activar el 2FA de zero. Això recupera el **compte**; la **memòria**, segons la taula del §3.3.

## 2. CTO30.2 · Què guarda el servidor i què no

### 2.1 Les dues opcions demanades

| | **a) Compte + clau embolcallada** | **b) a + còpia xifrada del diari (sincronització)** |
|---|---|---|
| Què guarda | Correu, hash de la clau d'entrada, secret TOTP xifrat, hash dels codis de recuperació, sessions, registre de seguretat, i la **clau de dades del Xen embolcallada** (unes desenes de bytes per ranura) | Tot l'(a) més **blocs xifrats del diari** i les observacions, amb versió, per dispositiu |
| Per a què serveix | Obrir qualsevol còpia `.9x` amb la contrasenya actual o un codi, encara que el fitxer s'hagi fet amb una contrasenya antiga. Recuperar la clau en un dispositiu nou | Tot l'(a) i, a més, tenir el Xen a dos dispositius i no dependre d'haver baixat la còpia |
| Pros | Superfície mínima. Poques dades personals. Res de la trajectòria intel·lectual al servidor. Encaixa amb el diari local d'avui | Ningú perd la memòria per perdre el mòbil, si té la contrasenya o un codi. És el que la gent espera d'un compte |
| Contres | Si es perd el dispositiu i no hi ha cap còpia `.9x` guardada, la clau sola no serveix de res | Cal resoldre conflictes entre dispositius en un diari que és una seqüència ordenada (dos dispositius escriuen el mateix dia). Més disc, més còpies, més RGPD. Més feina: 2–3 dies més |

### 2.2 Què podria veure 9xadn o un atacant que entri al servidor

Suposant la custòdia recomanada al §2.3 (Z, «9xadn no pot obrir la clau»):

| Ho veu | a) | b) |
|---|---|---|
| Correus de les persones, data d'alta, últim accés, IP dels últims 90 dies | Sí | Sí |
| Contrasenyes | No. Té un hash d'una clau derivada; pot provar contrasenyes a la força, a un cost alt per intent (annex A). Les contrasenyes febles cauen | Igual |
| Poder entrar com una persona | No només amb la base de dades: li falta el TOTP. Si a més roba la clau del servidor que xifra els secrets TOTP, **sí** podria generar codis. Per això aquesta clau no és a la base de dades (§4.4) | Igual |
| La clau del Xen | No: està embolcallada amb claus que només surten de la contrasenya o d'un codi de recuperació | Igual |
| El contingut del diari (àncores, troballes, ADN, feedback) | No n'hi ha | **No**: només blocs xifrats |
| Patrons d'ús | Quan es demana la clau (pocs cops) | **Sí**: mida del diari, quants dispositius, quan s'escriu i quant (cada dia que el Xen explora). És metadada, però diu molt de l'hàbit |
| Esborrar o corrompre dades | Pot esborrar la clau custodiada; la persona conserva el dispositiu i les `.9x` | Pot esborrar o retenir blocs; el xifratge autenticat detecta qualsevol canvi, però no evita la pèrdua si és l'única còpia |
| Si l'atacant controla el servidor un temps (no només una còpia de la base) | Pot servir una aplicació web modificada que capturi contrasenyes quan s'escriuen. **Cap model sense instal·lació evita això en una web.** El mitiga: aplicació instal·lada (PWA amb fitxers fixats i verificats), servidor endurit, i el VPS a part (§4.1) | Igual |

### 2.3 Qui pot obrir la clau del Xen (custòdia)

És la part que més pesa. Si la memòria s'ha de poder recuperar **només amb coses que el servidor ja coneix o verifica** (el correu, el TOTP, el secret del qual guarda el servidor), llavors **el servidor la pot obrir**. No hi ha manera tècnica d'evitar-ho.

| Opció | Com | Pros | Contres |
|---|---|---|---|
| **Z · 9xadn no la pot obrir** | La clau de dades s'embolcalla amb la clau de la contrasenya i amb cada codi de recuperació. El servidor guarda els embolcalls | Ni 9xadn ni un atacant amb la base llegeixen res. RGPD més lleuger (§5). Coherent amb «la memòria és de la persona» | Contrasenya + codis + tots els dispositius perduts alhora = memòria perduda (el compte es recupera) |
| E · 9xadn en guarda una còpia | A més, la clau s'embolcalla amb una clau del servidor | Recuperació només amb correu + espera | 9xadn i qualsevol que entri amb la clau del servidor poden obrir la memòria, i amb l'opció b el diari sencer. Pot obligar a una avaluació d'impacte (§5) |
| Z+E · Z per defecte, E si la persona ho activa | Ranura del servidor opcional | Cadascú tria | Dues històries per explicar a públic general; la tria la fa el que menys entén les conseqüències |

**Recomanació: a amb Z.** La sincronització (b) i qualsevol E queden com a decisions a part, quan es reprengui la UI (D13), i el format del §3 ja les admet sense canvis.

**Risc obert que cal dir ara:** Z i b només funcionen mentre el Xen explora **al dispositiu**. Si en el futur el Xen d'una persona corre als servidors de 9xadn (les modalitats «gratuïta compartida» o «VPS gestionat» del [CONTEXT_ADVISOR §9](../CONTEXT_ADVISOR.md)), el servidor necessita el diari en clar per fer el cicle, com passa avui al VPS d'Albert (excepció de la CTO4 v2). Aquesta proposta no ho resol; és una decisió de model de servei que caldrà prendre abans.

## 3. CTO30.3 · Com es lliga amb la còpia `.9x` v2 (B6) i amb el diari local

### 3.1 El diari no es mou

- A la PWA (Life v1, `core/`, congelat per la CTO5) el diari continua a **IndexedDB**. Al Xen de l'sprint continua al disc del VPS (CTO4 v2). El compte **no** el copia enlloc amb l'opció a.
- El contracte `Trajectory` v1 (CTO13) no canvia: els comptes no hi afegeixen cap camp. L'identificador del compte **no** entra al diari, perquè la mateixa `.9x` ha de poder viure sense compte.

### 3.2 La `.9x` v2 amb ranures de clau

Avui (`9X01`) la còpia es xifra directament amb una clau derivada de la frase. Proposta per al `.9x` v2 (`9X02`), com fa el xifratge de disc LUKS:

1. Una **clau de dades** aleatòria de 256 bits xifra els blocs amb nom de la CTO16 (`life`, `trajectoria`, `obs`, i els packs). AES-256-GCM, com ara.
2. La capçalera porta una o més **ranures**: cada ranura és la clau de dades embolcallada amb una altra clau. Tipus:
   - `frase`: la d'avui (PBKDF2-SHA-256, 600.000 iteracions). **És l'única que implementa B6.**
   - `compte`: la clau d'embolcallar que surt de la contrasenya (C3).
   - `recuperacio`: una per codi de recuperació (C3).
3. Un tipus de ranura desconegut es conserva intacte en tornar a exportar (mateixa regla que els packs de la CTO16).
4. Cada clau de dades té un identificador. El servidor guarda `(compte, id de clau) → ranures`. Si la persona canvia de contrasenya, el client torna a embolcallar la clau i la puja; les `.9x` antigues s'obren igualment perquè el client troba la clau pel seu identificador.
5. `9X01` es continua llegint.

**Cost per a B6:** la capçalera amb ranures i l'identificador de clau, unes hores dins de la mateixa PR. Si no es fa ara, els comptes obligarien a un `9X03` i a migrar còpies.

### 3.3 Què es recupera en cada cas (amb a + Z)

| La persona té… | Compte | Memòria del Xen |
|---|---|---|
| Contrasenya + mòbil del TOTP | Sí | Sí |
| Contrasenya + un codi de recuperació | Sí | Sí |
| Correu + TOTP (ha oblidat la contrasenya) i encara té el dispositiu amb el Xen | Sí, amb contrasenya nova | Sí: el dispositiu torna a embolcallar la clau amb la contrasenya nova |
| Correu + un codi de recuperació, sense dispositiu | Sí | Sí, si té alguna `.9x` (el codi obre la clau) |
| Correu + TOTP, sense dispositiu ni codis | Sí | **No** |
| Només el correu | Sí, després de 7 dies d'espera | Només si encara té el dispositiu |

## 4. CTO30.4 · Stack i allotjament

### 4.1 On corre

| Opció | Pros | Contres |
|---|---|---|
| A · El mateix VPS-2 d'OVHcloud (Estrasburg) on corre el Xen | Sense cost nou. Una sola màquina | El doc 14 diu «no serveix res a internet»: caldria obrir 80/443 a la màquina que guarda el diari d'Albert en clar. Un error al servei web dona accés al Xen. La llista de sortida de la CTO2 es complica (correu, certificats). Tocar-lo durant els 7 dies reals posa en risc la prova |
| **B · Un segon VPS petit d'OVHcloud a la UE** (el més petit de la gamma) | El Xen continua sense ports oberts. Si cau el servei de comptes, el Xen no ho nota. Es pot muntar mentre corren els 7 dies. És on aniran també les pàgines públiques (MARCA5) i la telemetria, si s'aprova (PR 38) | Una màquina més per mantenir i pagar (cal confirmar el preu actual a OVHcloud). Cal repetir l'enduriment (els guions de `cto/vps/` serveixen) |
| C · Un servei de comptes gestionat (de tercers) | Menys feina | Albert ha demanat servidor de 9xadn. Un tercer més com a encarregat i, sovint, transferències fora de la UE |

**Recomanació: B.**

### 4.2 Peces

| Peça | Recomanació | Alternativa |
|---|---|---|
| Servei | `cmd/xen-id` en Go (com la resta del repo), API JSON per HTTP | — |
| HTTPS | Caddy davant del servei (certificats automàtics, capçaleres de seguretat) | `autocert` dins del binari |
| Base de dades | **SQLite** en un fitxer, mode WAL, còpia xifrada diària fora de la màquina. Un sol servidor i poques persones: menys coses per administrar | PostgreSQL quan hi hagi més d'un servidor; és només un altre adaptador (§7) |
| Hash | Argon2id al servidor (paràmetres de l'annex A) | — |
| Primeres dependències externes del repo | `golang.org/x/crypto` (Argon2id; mantinguda per l'equip de Go) i un controlador SQLite sense cgo (`modernc.org/sqlite`). Avui `go.mod` no en té cap: és una decisió que el Builder ha de justificar a la PR | PostgreSQL amb `pgx` |
| Correu | Per **SMTP** (protocol estàndard), amb un proveïdor transaccional amb seu i servidors a la UE i contracte d'encarregat. Candidats per comparar abans de contractar: Brevo, Mailjet, Scaleway Transactional Email. Domini remitent amb SPF, DKIM i DMARC | Enviar des del propi VPS: mala entrega (les IP de centre de dades van a correu brossa) |
| Domini | Necessari per als correus i el certificat. Mentre la D07 (nom comercial) estigui pendent, un subdomini tècnic d'un domini que Albert ja tingui. **Ho tria Albert**; no és decisió de marca del CTO | — |

### 4.3 Límit d'intents i bloqueig

| Què | Límit |
|---|---|
| Contrasenya errònia, per compte | Espera creixent (1, 2, 4… s, fins a 60 s). 10 errors en 1 h → bloqueig **temporal** de 15 min i correu d'avís. Mai bloqueig permanent (seria una manera fàcil de deixar algú fora) |
| TOTP o codi de recuperació | 5 intents per entrada; després, tornar a començar des de la contrasenya |
| Per IP | 30 peticions d'entrada per minut; 5 altes per hora |
| Correus de restabliment o verificació | 3 per hora i compte; resposta idèntica si el compte no existeix |
| Mida de les peticions | Límit fix (p. ex. 64 KB); la custòdia accepta només ranures, no fitxers |

Els comptadors viuen a la base de dades, darrere del mateix port, perquè es puguin provar amb el rellotge fals.

### 4.4 Secrets del servidor

- La clau que xifra els secrets TOTP **no** és a la base de dades: és un fitxer del sistema (credencial de `systemd`, permisos 0400), fora de les còpies de la base.
- Cap secret al repo, ni IP, ni usuaris (mateixa regla que el VPS del Xen).

## 5. CTO30.5 · RGPD

**Advertiment:** això és un esborrany tècnic, no assessorament jurídic. Cal revisió legal abans que cap persona que no sigui Albert faci servir els comptes. Claude no gestiona dades personals de participants (CONTEXT_ADVISOR).

| Tema | Proposta |
|---|---|
| Responsable | Qui ofereix el servei (Albert o l'entitat que triï). **Ho ha de decidir Albert** |
| Base legal | Compte, sessions i custòdia de la clau: **execució del contracte** (art. 6.1.b). Registres de seguretat i límits d'intents: **interès legítim** (art. 6.1.f), amb la ponderació escrita. Cap ús de màrqueting. La telemetria té la seva pròpia base (PR 38, decisions de marca) |
| Edat | Pilot només per a majors d'edat. Per a públic general, el mínim a Espanya és 14 anys (LOPDGDD art. 7); a revisar amb l'advocat |
| Retenció | Compte actiu: mentre existeixi. Sense verificar: 7 dies. Inactiu 24 mesos: avís per correu i esborrat 30 dies després si no hi entra. Registre de seguretat (IP, esdeveniments): 90 dies. Enllaços i testimonis: s'esborren en caducar |
| Esborrat del compte | Des de l'app, amb contrasenya i TOTP. Bloqueig immediat, esborrat definitiu en ≤ 30 dies, incloses les ranures. Les còpies de seguretat caduquen per rotació (cal confirmar que la rotació d'OVHcloud i la pròpia són ≤ 30 dies). Abans d'esborrar, s'ofereix baixar la `.9x` |
| Altres drets | Accés i portabilitat: exportació de les dades del compte en JSON més la `.9x`. Rectificació: canvi de correu verificat a l'adreça vella i a la nova |
| Encarregats | **OVHcloud** (allotjament i còpies; el contracte inclou l'acord d'encarregat, cal desar-lo), **proveïdor de correu** (acord d'encarregat). Cap transferència fora de l'EEE |
| Documents | Registre d'activitats de tractament, avís de privacitat, procediment de bretxes (72 h a l'AEPD) |
| Avaluació d'impacte | Amb Z, el servidor no veu la trajectòria i probablement no cal. Amb E o amb b sense Z, el diari pot revelar interessos sensibles (salut, religió…) i caldria valorar-la |

## 6. CTO30.6 · Impacte al calendari

**B4, B5 i el primer dia real no es mouen.**

| Quan | Què | Qui |
|---|---|---|
| Dins l'sprint, a la PR de **B6** | Capçalera `9X02` amb clau de dades, identificador i ranures; només la ranura `frase` (§3.2) | Builder, unes hores |
| **C1** (durant els dies reals) | Domini `identitat/` pur: política de contrasenya, TOTP amb els vectors de l'RFC 6238, codis de recuperació, límits d'intents amb rellotge injectat, regles de restabliment. Sense xarxa ni base | Builder, 1 dia |
| **C2** | `cmd/xen-id`: API, adaptador SQLite, sessions, adaptador de correu que escriu a fitxer, proves d'extrem a extrem. Sense desplegar | Builder, 1–2 dies |
| **C3** | `Custòdia` al client: ranures `compte` i `recuperacio`, adaptador HTTP, vectors de prova compartits Go/navegador | Builder, 1 dia |
| **C4** | Desplegament al segon VPS (guions, Caddy, còpies, SMTP), guia per a Albert | Builder 1 dia + Albert 1–2 h (contractar VPS i correu, DNS) |
| Fora del CTO | Pantalles d'alta i entrada (rol UX, en pausa per la D13); textos legals (advocat) | — |

Total: 4–5 dies del Builder, que durant els 7 dies reals no té feina del runner. **El VPS del Xen no es toca durant la prova.** Sense pantalles, C1–C4 es proven amb proves automàtiques i una ordre de línia.

L'opció b del §2 hi afegiria 2–3 dies (C5) i no es proposa ara.

## 7. CTO30.7 · Hexagonal: ports nous

Segueix el [06](06_arquitectura_hexagonal.md). El domini del Xen (`explore/`) i `core/` **no** importen res de comptes; ho comprova `arch_test.go`.

### 7.1 Servidor: `identitat/` (domini) i els seus ports

| Port | Per a què | Adaptadors |
|---|---|---|
| `Comptes` | Desar comptes, sessions, codis, comptadors d'intents i ranures custodiades, amb comprovació de versió | `memory` (proves), `sqlite`, més endavant `postgres` |
| `Correu` | `Send(plantilla, adreça, variables)` | `fitxer` (desenvolupament i proves), `smtp` (qualsevol proveïdor: canviar-ne és canviar configuració) |
| `Caixa` | Xifrar i desxifrar els secrets TOTP amb la clau del servidor | `fitxer` (credencial de `systemd`), més endavant un gestor de claus |
| `Rellotge` | Hora actual | `system`, `fixed` |
| `Atzar` | Testimonis i secrets | `crypto/rand`, `fixed` (proves) |

Casos d'ús (ports d'entrada): `Alta`, `VerificarCorreu`, `Entrar` (contrasenya i després TOTP), `ActivarTOTP`, `RegenerarCodis`, `DemanarRestabliment`, `Restablir`, `CanviarCorreu`, `Exportar`, `Esborrar`. Adaptadors d'entrada: `cmd/xen-id` (HTTP) i una ordre de proves.

`identitat/` no importa `net/http` ni `database/sql`: només les regles, com `explore/`.

### 7.2 Client: port `Custòdia` a `app/`

| Operació | Què fa |
|---|---|
| `Desa(idClau, ranures, versió)` | Puja les ranures embolcallades |
| `Llegeix(idClau)` | Les baixa |
| `Esborra(idClau)` | Les treu del servidor |

Adaptadors: `cap` (avui: res surt del dispositiu; és el valor per defecte i el que fa servir el Xen de l'sprint), `http` (servidor de 9xadn), `memory` (proves). Embolcallar i desembolcallar es fa sempre al client, dins l'adaptador `ninex` del port `Archive`; el servidor només veu bytes opacs.

Si un dia s'aprova la sincronització (b), és un port nou `Rèplica` (pujar i baixar blocs xifrats amb versió), sense tocar cap dels anteriors.

## 8. Materials afectats

- [02 §1](02_motor_exploracio.md#1-què-ha-de-fer): «Cap servidor de 9xADN guarda res» queda substituït pel marc d'Albert; amb la recomanació, el servidor guarda el compte i la clau embolcallada, no la memòria.
- `docs/INDIVIDU.md` («Sin API… cuentas ni sincronización»): antecedent del Life v1; no es modifica, la referència nova és aquest document.
- Instruccions del rol CTO (`docs/rols/CTO.md`, principi «La identitat i la memòria són portables i locals»): caldrà actualitzar-les quan Albert decideixi la CTO30.2; no les toco jo.
- [14](14_vps_desplegament.md): el VPS del Xen continua sense servir res a internet (amb l'opció B del §4.1).
- CTO16: els blocs per pack no canvien; les ranures són a la capçalera.

## 9. Què ha de decidir Albert

1. **CTO30.1**: 2FA obligatori (A), opcional (B) o només amb custòdia (C). Recomano A.
2. **CTO30.2**: opció a o b, i custòdia Z, E o Z+E. Recomano a + Z.
3. **CTO30.3**: B6 amb ranures de clau. Recomano sí.
4. **CTO30.4**: VPS a part (B) o el mateix (A); SQLite; proveïdor de correu a la UE per SMTP; dominis. Recomano B i SQLite. El proveïdor i el domini els tria ell.
5. **CTO30.5**: responsable del tractament, retencions proposades i revisió legal abans de cap altra persona.
6. **CTO30.6**: línia C1–C4 en paral·lel als dies reals.
7. **CTO30.7**: ports `Identitat` i `Custòdia` tal com són aquí.

Es pot aprovar sencera («CTO30 tal com està») o per punts.

## Annex A · Claus i hash (per al Builder)

- **Al client:** `mestra = PBKDF2-HMAC-SHA-256(contrasenya, sal del compte, 600.000)` (WebCrypto i `crypto/pbkdf2` de Go, els mateixos que la `9X01`). `entrada = HKDF-SHA-256(mestra, "9xadn/entrada")`, `embolcall = HKDF-SHA-256(mestra, "9xadn/embolcall")`. El servidor dona la sal abans d'entrar (també per a comptes inexistents, una sal determinista per no revelar-ho).
- **Al servidor:** `Argon2id(entrada, sal pròpia)` amb com a mínim els paràmetres que recomana OWASP (19 MiB, 2 passades, 1 fil); recomano 64 MiB i 3 passades, que el VPS aguanta amb els límits d'intents del §4.3.
- **Codis de recuperació:** 16 caràcters base32 (80 bits). El servidor en guarda Argon2id. Al client, cada codi dona una clau d'embolcall per a la seva ranura amb el mateix PBKDF2.
- **Embolcall de la clau de dades:** AES-256-GCM amb nonce aleatori i l'identificador de la clau i el tipus de ranura com a dades associades.
- **Proves obligatòries:** vectors de l'RFC 6238 (TOTP) i de l'RFC 5869 (HKDF); vectors compartits Go/navegador per a les ranures; proves de temps constant on es comparen secrets; cap secret en els registres.
