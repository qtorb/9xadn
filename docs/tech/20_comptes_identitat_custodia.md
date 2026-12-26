# 20 · Comptes d'usuari amb 2FA: identitat i custòdia (CTO30)

19/12/2026, actualitzat el 22/12/2026 · CTO (Claude) · Estat: **CTO30.1–CTO30.7, CTO31 i el lligam Xen–compte, aprovats per Albert el 22/12/2026**, tal com diu el [§0 bis](#0-bis-què-ha-decidit-albert-el-22122026).

**On el §0 bis i la resta del document no coincideixen, val el §0 bis.** El text de sota és la proposta del 19/12, d'abans de l'ordre «cap màquina nova» (CTO32-tel) i de la CTO54.

**Ajust d'Albert (19/12/2026, després de fusionar la PR 39):** «perdre tota la memòria no és acceptable, encara que la persona hagi perdut la contrasenya, els codis de recuperació i tots els dispositius. Cal un darrer mecanisme de recuperació en diferit.» La proposta és la **CTO31**, al [§10](#10-cto31--recuperació-en-diferit). Allà on aquest document diu que, si es perd tot, la memòria es perd, ara cal llegir-ho amb la CTO31.

## 0 bis. Què ha decidit Albert el 22/12/2026

### CTO30.2 · Durant el pilot, 9xadn pot llegir el registre

El motor necessita el registre obert per fer el cicle diari al servidor. Per això, durant el pilot, el registre de cada provador viu al servidor de 9xadn, que tècnicament el pot llegir, i se li diu clarament abans d'entrar. La custòdia «9xadn no la pot obrir» (Z, §2.3) torna quan el Xen pugui viure al dispositiu.

Albert hi posa dues condicions. Totes dues s'han de complir **abans de convidar ningú**:

| Condició | Què vol dir | Estat |
|---|---|---|
| **Data de final: la fi del pilot** | L'excepció s'acaba amb el pilot. Continuar-la vol una decisió nova d'Albert. El provador coneix la data abans d'entrar | **Falta la data.** El pilot encara no en té: es fixa en replanificar els provadors, després del veredicte del 13/1 |
| **Exportar el Xen en qualsevol moment** | El provador es pot baixar el seu `.9x` des de l'app, sense demanar-ho a ningú, també amb el Xen en pausa | **Falta construir-ho.** Avui només exporta `xen-run`, des del servidor: `xen-motor` no té l'ordre (BUILDER228) ni `xen-api` la ruta (BUILDER234) |

Marca ajusta la promesa de privacitat. La MARCA11 diu que el registre no surt mai del dispositiu, i durant el pilot això no serà cert per als provadors.

**Proposta tècnica per a l'exportació (per decidir amb l'encàrrec):** el navegador xifra el `.9x` amb una frase que el servidor no rep. El navegador ja sap crear un `9X02` (BUILDER160).

### CTO31 · Recuperació en diferit de 7 dies

Aprovada tal com és construïda (E18, [doc 21 del Builder §1.2](../builder/21_e18_comptes.md)). Queden fora la clau partida, el guardià, la còpia xifrada a part i el contacte de confiança (§10.2, §10.3 i §10.5). La frase pública del §10.7 parla de la clau partida i **no es pot fer servir**.

### Lligam entre Xen i compte: un motor per Xen

- **Fet (BUILDER259, PR 118):** `xen-api` només serveix el Xen al compte `XEN_COMPTE`. Una sessió d'un altre compte rep un 403 i no arriba cap ordre al motor.
- **Falta, abans del primer provador:** passar d'un Xen a diversos. Avui `xen-api` té un sol `--compte` i un sol `--motor`. Caldrà una unitat de `xen-motor` per Xen, cadascuna amb el seu socket, i que `xen-api` porti una llista tancada «compte → socket». Un compte que no hi sigui rep un 403.

### CTO30.1 i CTO30.3–CTO30.7

| Punt | Què queda aprovat |
|---|---|
| CTO30.1 | TOTP obligatori, 10 codis i restabliment amb segon factor, com a l'E18 |
| CTO30.3 | `.9x` v2 amb ranures de clau, com a l'E17 |
| CTO30.4 | Comptes al VPS actual, aïllats, amb SQLite i SMTP. **No** en un segon VPS (§4.1) |
| CTO30.5 | Els terminis del §5. Abans del primer provador: avaluació d'impacte (l'advocat, que hi constava, surt per la MARCA39), exportar i esborrar el compte, i esborrar els registres de seguretat als 90 dies. El responsable del tractament és Albert Garcia Pujadas, com ja diu la [privacitat de la llista d'espera](../gtm/04_privacitat_llista_espera.md) |
| CTO30.6 | El calendari C1–C4 (§6) queda tancat: l'han substituït l'E18 i l'E21 |
| CTO30.7 | Port `Identitat` ara. `Custòdia`, quan el Xen pugui viure al dispositiu |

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
| Correu + TOTP, sense dispositiu ni codis | Sí | **No** sense la CTO31. **Sí, després de 7 dies**, amb la CTO31 activada |
| Només el correu | Sí, després de 7 dies d'espera | Sense la CTO31, només si encara té el dispositiu. **Sí, en els mateixos 7 dies**, amb la CTO31 activada |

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
- Instruccions del rol CTO (`docs/rols/CTO.md`, arxivat: retirat de `main`; principi «La identitat i la memòria són portables i locals»): caldrà actualitzar-les quan Albert decideixi la CTO30.2; no les toco jo.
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

## 10. CTO31 · Recuperació en diferit

19/12/2026 · Estat: **proposta**. El termini de 7 dies ja el va fixar Albert; la resta la decideix ell.

### 10.0 En poques paraules

- Si la persona ho perd tot (contrasenya, codis i dispositius), demana la recuperació amb el seu correu. Durant **7 dies** se l'avisa per correu i a tots els seus dispositius, i la pot aturar des de qualsevol. Si ningú l'atura, la memòria s'obre sola al seu dispositiu nou.
- Perquè hi hagi **memòria** a recuperar, el servidor ha de guardar també una **còpia de seguretat xifrada del diari**. Amb l'opció a de la CTO30.2 no n'hi havia cap. És un canvi a la CTO30.2 (§10.2): no és sincronització entre dispositius, és només una còpia.
- La clau de recuperació es parteix en **dos trossos, en dos servidors separats**. Cap dels dos no la pot obrir sol, i els trossos només s'ajunten al dispositiu de la persona. No hi ha cap botó perquè ningú de 9xadn l'alliberi a mà.
- **Dit honestament:** qui controlés alhora els dos servidors i la còpia del diari podria obrir la memòria sense avisar. La partició i el registre ho fan difícil i visible; no ho fan impossible. Per això la frase pública ha de canviar (§10.6).
- **Calendari:** B4, B5 i el primer dia real no es mouen. Són uns 3–4 dies més de feina del Builder (C5–C7), que han d'arribar **abans del primer usuari extern**.

### 10.1 Com funciona

1. **En activar el compte**, el dispositiu de la persona crea una **clau de recuperació** a l'atzar, hi embolcalla la clau de dades del Xen (una ranura nova, `diferit`, a la `.9x` v2 i a la custòdia) i la **parteix en dos trossos**. Envia un tros a cada servidor. Cap servidor no veu mai la clau sencera.
2. **Còpia de seguretat:** el dispositiu puja periòdicament la seva `.9x` xifrada al servidor de comptes (§10.2).
3. **Sol·licitud:** la persona la demana amb el correu (§10.3). Els dos servidors l'anoten, cadascun amb **el seu propi rellotge**, i comencen a avisar.
4. **Espera de 7 dies.** Correus d'avís el dia 0, 1, 3, 5, 6 i 7, i un avís a cada dispositiu que s'obri. Qualsevol sessió oberta o l'enllaç «No he estat jo» de qualsevol correu **atura** la sol·licitud als dos servidors.
5. **Alliberament automàtic.** Passats 7 dies sense cancel·lació, i després de confirmar un darrer enllaç al correu, cada servidor lliura el seu tros **al dispositiu nou** de la persona (sessió autenticada amb la contrasenya nova). El dispositiu ajunta els trossos, obre la clau de dades, baixa la còpia, posa la contrasenya nova, crea codis nous i **una clau de recuperació nova** (els trossos vells s'esborren).
6. **Mai a mà:** cap dels dos servidors té cap ordre, pantalla o via d'administració per alliberar un tros o escurçar l'espera. Només hi ha la màquina d'estats: `sol·licitada → en espera → alliberada | cancel·lada | caducada`.
7. **Registre d'auditoria** a cada servidor: cada pas (sol·licitud, avís enviat, obertura de cada dispositiu, cancel·lació, alliberament), amb hora, IP i resultat, encadenat amb hash perquè no es pugui esborrar un pas sense que es noti. La persona el veu des del seu compte, i els dos registres s'han de poder comparar.

### 10.2 Canvi a la CTO30.2: còpia de seguretat xifrada

Sense una còpia del diari al servidor, recuperar la clau no serveix de res a qui ha perdut tots els dispositius.

| Opció | Què és | Pros | Contres |
|---|---|---|---|
| **a + còpia** | El dispositiu puja la `.9x` v2 sencera (xifrada) cada dia que el Xen canvia. El servidor en guarda les **3 darreres**. Un sol escriptor per Xen; si n'hi ha dos, guanya la més recent i es conserva l'altra | Petita: cap fusió de diaris. Fa possible la CTO31. És la mateixa `.9x` que ja existeix | El servidor guarda la memòria xifrada, i amb la CTO31 algú que controlés tot el sistema la podria obrir. Veu la mida i quan canvia |
| b · Sincronització | El que ja descrivia la CTO30.2 b | Dos dispositius alhora | 2–3 dies més i conflictes. No cal per a la CTO31 |

**Recomanació: a + còpia.** La sincronització continua per a més endavant.

### 10.2b Què guarda el servidor ara (substitueix la columna a del §2.2)

| | Sense CTO31 (desactivada) | Amb CTO31 |
|---|---|---|
| Còpia xifrada del diari | Sí, si la persona deixa activada la còpia | Sí (és condició de la CTO31) |
| Trossos de la clau de recuperació | No | Un a cada servidor |
| Qui pot obrir la memòria | Només qui tingui la contrasenya o un codi | També qui completi una recuperació de 7 dies, o qui controli **els dos** servidors alhora |

### 10.3 Dos trossos: on i com

| Opció | Com | Pros | Contres |
|---|---|---|---|
| **2 de 2** | Tros A al servidor de comptes; tros B en un **servei guardià** en una altra màquina, d'un **altre proveïdor** de la UE i amb una altra credencial d'administració. El guardià té el seu rellotge, envia els seus propis avisos i porta el seu registre | Simple (la clau és A ⊕ B). Robar una base de dades no basta. El guardià no es fia del servidor de comptes per comptar els 7 dies | Si es perd un tros (avaria del guardià sense còpia), aquella recuperació no funciona: cal còpia xifrada del guardià. Una màquina més |
| 2 de 3 | A + B + C, on C és en un tercer lloc (un altre proveïdor, o el contacte de confiança del §10.4) | Tolera perdre un lloc | Cal un tercer lloc automàtic per mantenir «sense intervenció manual»; si C és el contacte, ja no és només automàtic |

**Recomanació: 2 de 2** ara. Quan arribi el contacte de confiança, el dispositiu pot tornar a partir la clau en 2 de 3 (Shamir) sense canviar res més, perquè la clau la crea i la reparteix sempre el dispositiu.

Condicions perquè «separats» sigui real:

- El guardià **no** comparteix màquina, proveïdor, credencials d'administració ni claus SSH amb el servidor de comptes.
- El servidor de comptes **no** guarda cap còpia del tros B, ni el guardià del tros A.
- Les còpies de seguretat de cada lloc es xifren amb claus diferents.
- Cap dels dos no té cap camí per demanar a l'altre el seu tros: els trossos només viatgen cap al dispositiu.

Què queda fora del nostre abast: Albert administra totes dues màquines. Contra un error, un robatori d'una sola màquina o un empleat curiós d'un proveïdor, la partició protegeix. Contra l'operador que decideix entrar a totes dues, no; el que el frena és el registre i que hauria de saltar-se el codi. Per tancar això caldria un tercer independent que guardés un tros (un notari digital o un altre servei), i no ho recomano per al pilot.

### 10.4 Com es demostra que és el titular

La persona ho ha perdut tot menys, com a màxim, el correu. No hi ha cap altra cosa que el servidor pugui comprovar sense guardar més dades personals.

| Opció | Pros | Contres |
|---|---|---|
| **Correu + 7 dies + avisos + confirmació final al correu** | No demana dades noves. L'atacant ha de controlar el correu **tota la setmana** sense que el titular ho vegi | Si el titular ha perdut també l'accés al correu i un atacant el té, no es distingeixen |
| + mòbil per SMS | Un segon canal | Guardar el telèfon (més RGPD), un proveïdor més; el SMS es pot robar amb un duplicat de SIM |
| + document d'identitat | Fort | Molt intrusiu, dades sensibles, un altre proveïdor; desproporcionat |
| + preguntes sobre el Xen (nom, àncora) | Res nou a guardar si es comproven al dispositiu… | …però el servidor no les coneix (Z), així que no les pot comprovar |
| + **correu secundari opcional** | Tots dos reben els avisos i qualsevol dels dos pot cancel·lar | Una dada més, només si la persona la dona |

**Recomanació: correu + 7 dies + avisos + confirmació final al correu**, amb **correu secundari opcional** a l'alta. A més:

- Una sola sol·licitud activa per compte. La cancel·lació no castiga el titular (pot tornar a demanar-la).
- Màxim 3 sol·licituds en 30 dies; després, 30 dies sense poder-ne obrir de noves, i correu d'avís.
- En alliberar: es tanquen totes les sessions, es canvia la contrasenya, es crea 2FA i codis nous, i es fa una clau de recuperació nova.
- Si en els 7 dies algú entra amb la contrasenya + TOTP, la sol·licitud s'atura sola: el titular encara té accés.

### 10.5 Contacte de confiança (opcional)

Un altre compte de 9xadn que la persona tria i que pot **aprovar** (escurçar l'espera a 24 h) o **aturar** una recuperació.

**Recomanació: més endavant**, abans d'obrir a públic general si les primeres recuperacions ho demanen. Motius: obliga el contacte a tenir compte i a entendre-ho; obre una porta nova (algú que enganya el contacte); i per al pilot, amb poques persones, 7 dies són acceptables. El format ja ho permet (2 de 3, §10.3).

### 10.6 Activada per defecte, i qui la desactiva

- **Per defecte, activada.** Es pot desactivar des del compte, amb contrasenya i TOTP. En desactivar-la, els dos servidors **esborren** el seu tros (i ho anoten al registre), i la ranura `diferit` desapareix de les còpies noves.
- **Què perd qui la desactiva:** si algun dia perd **alhora** la contrasenya, els 10 codis i tots els dispositius, **la memòria del Xen es perd per sempre**. Ningú, tampoc 9xadn, la podrà recuperar. El compte sí.
- **Què guanya:** cap combinació de servidors de 9xadn no pot obrir la seva memòria.
- Es pot tornar a activar quan vulgui (el dispositiu crea una clau nova i la reparteix).
- La còpia de seguretat xifrada (§10.2) és un interruptor diferent: qui vol privacitat total també la pot desactivar, i llavors la memòria només viu als seus dispositius i a les `.9x` que es baixi.

### 10.7 Què canvia a la promesa pública

Ja **no** es pot dir: «ningú pot obrir mai la teva memòria», ni «ni tan sols nosaltres».

Frase nova proposada (honesta i curta):

> «La memòria del teu Xen viatja xifrada. La clau de recuperació està partida entre dos servidors separats: cap dels dos la pot obrir sol, i si algú demana recuperar-la, t'avisem durant 7 dies perquè ho puguis aturar. Si prefereixes que aquesta porta no existeixi, la pots tancar.»

Límit que ha de constar en la informació detallada: «Si tanques la recuperació i ho perds tot, la memòria no es pot recuperar.»

La redacció final i on va és cosa del rol de marca i de l'advocat; aquí només fixo què és tècnicament cert.

### 10.8 RGPD (s'afegeix a l'esborrany del §5)

| Tema | Proposta |
|---|---|
| Què es guarda de nou | Còpia xifrada del diari (3 versions), tros A (servidor de comptes), tros B (guardià), correu secundari opcional, registre de recuperacions (hora, IP, esdeveniment) |
| Naturalesa | Amb la CTO31, 9xadn **té mitjans tècnics** per obrir el diari (els dos trossos i la còpia). El diari passa a ser dada personal que 9xadn tracta, i pot revelar interessos sensibles (salut, religió, política…). **Recomano fer l'avaluació d'impacte (art. 35)** abans del primer usuari extern |
| Base legal | Execució del contracte (art. 6.1.b): és una funció del servei que la persona pot desactivar. Registre de recuperacions: interès legítim (6.1.f), per seguretat |
| Retenció | Còpia: les 3 darreres versions. Trossos: mentre la CTO31 estigui activada; esborrats en desactivar-la o en cada recuperació (es fan de nous). Sol·licituds i registre: mentre existeixi el compte, i 12 mesos després de tancar-lo, sense la IP a partir dels 90 dies |
| Esborrat del compte | Bloqueig immediat; còpia, trossos i correu secundari esborrats en ≤ 30 dies als dos servidors, també a les còpies de seguretat per rotació. Es conserva només el registre mínim de l'esborrat |
| Encarregats nous | El proveïdor del guardià (un altre proveïdor de la UE, amb acord d'encarregat), i el seu servei de correu si és diferent |
| Transparència | L'avís de privacitat ha d'explicar la recuperació en diferit, que 9xadn hi té mitjans tècnics i com es desactiva |

### 10.9 Calendari

**B4, B5 i el primer dia real no es mouen.** Res de la CTO31 entra a l'sprint, tret que B6 reservi el tipus de ranura `diferit` (ja hi cap: un tipus desconegut es conserva, §3.2).

| Quan | Què | Qui |
|---|---|---|
| **C5** | Còpia de seguretat xifrada: pujar i baixar la `.9x`, 3 versions, port `Còpia` | Builder, 1 dia |
| **C6** | Recuperació en diferit: partició de la clau al client, ranura `diferit`, màquina d'estats amb rellotge injectat, avisos, cancel·lació, registre encadenat, servei `cmd/xen-guardia` | Builder, 2 dies |
| **C7** | Desplegar el guardià en un altre proveïdor, proves d'extrem a extrem amb les dues màquines | Builder 0,5–1 dia + Albert (contractar la màquina) |
| Abans del primer usuari extern | Avaluació d'impacte i revisió legal | Albert i advocat |

Ordre: C1–C4 (CTO30) → C5 → C6 → C7. Tot plegat, 7–9 dies del Builder, començant amb els dies reals. **Cap usuari extern abans que C7 estigui fusionat i provat.**

Els avisos «a tots els dispositius» funcionen ara quan el dispositiu s'obre (la PWA no té notificacions push i la UI està en pausa, D13). Les notificacions push fan servir servidors de Google, Apple o Mozilla com a intermediaris; es decidirà quan es reprengui la UI.

### 10.10 Hexagonal

| Port | On | Per a què | Adaptadors |
|---|---|---|---|
| `Còpia` | client (`app/`) | Pujar i baixar la `.9x` xifrada | `cap`, `http`, `memory` |
| `Guardià` | client | Desar, demanar i esborrar el tros B | `http`, `memory` |
| `Recuperacions` | servidors (`identitat/` i `guardia/`) | Estat de cada sol·licitud i registre encadenat | `memory`, `sqlite` |
| `Avisos` | servidors | Correus i avisos pendents per als dispositius | reutilitza `Correu` |

`guardia/` és un domini pur com `identitat/` (màquina d'estats i regles de temps), i **no** importa res d'`identitat/`: només es parlen pel client. Ho comprova `arch_test.go`.

### 10.11 Què ha de decidir Albert

1. Còpia de seguretat xifrada al servidor (a + còpia, §10.2). Recomano sí: sense ella la CTO31 no recupera res.
2. 2 de 2 amb guardià en un altre proveïdor (§10.3). Recomano sí.
3. Verificació: correu + 7 dies + avisos + confirmació final, amb correu secundari opcional (§10.4). Recomano sí.
4. Contacte de confiança: més endavant (§10.5).
5. Activada per defecte, amb opció de desactivar-la (§10.6). Ja ho has decidit; confirma el text del que es perd.
6. Frase pública nova (§10.7), que hauran de revisar marca i l'advocat.
7. RGPD: avaluació d'impacte abans del primer usuari extern (§10.8).
8. Calendari C5–C7, abans del primer usuari extern (§10.9).

Es pot aprovar sencera («CTO31 tal com està») o per punts.

## Annex A · Claus i hash (per al Builder)

- **Al client:** `mestra = PBKDF2-HMAC-SHA-256(contrasenya, sal del compte, 600.000)` (WebCrypto i `crypto/pbkdf2` de Go, els mateixos que la `9X01`). `entrada = HKDF-SHA-256(mestra, "9xadn/entrada")`, `embolcall = HKDF-SHA-256(mestra, "9xadn/embolcall")`. El servidor dona la sal abans d'entrar (també per a comptes inexistents, una sal determinista per no revelar-ho).
- **Al servidor:** `Argon2id(entrada, sal pròpia)` amb com a mínim els paràmetres que recomana OWASP (19 MiB, 2 passades, 1 fil); recomano 64 MiB i 3 passades, que el VPS aguanta amb els límits d'intents del §4.3.
- **Codis de recuperació:** 16 caràcters base32 (80 bits). El servidor en guarda Argon2id. Al client, cada codi dona una clau d'embolcall per a la seva ranura amb el mateix PBKDF2.
- **Embolcall de la clau de dades:** AES-256-GCM amb nonce aleatori i l'identificador de la clau i el tipus de ranura com a dades associades.
- **Proves obligatòries:** vectors de l'RFC 6238 (TOTP) i de l'RFC 5869 (HKDF); vectors compartits Go/navegador per a les ranures; proves de temps constant on es comparen secrets; cap secret en els registres.

## Annex B · Recuperació en diferit (CTO31, per al Builder)

- **Clau de recuperació:** 256 bits de `crypto/rand` (WebCrypto `getRandomValues` al navegador), creada al client. Ranura `diferit` = clau de dades embolcallada amb AES-256-GCM, amb l'identificador de la clau i el tipus de ranura com a dades associades.
- **Partició 2 de 2:** `A` aleatori de 256 bits, `B = clau ⊕ A`. El client envia A al servidor de comptes i B al guardià, cadascun per TLS, amb un identificador de compte opac **diferent** a cada servidor (el guardià no coneix el correu: rep una adreça d'avís xifrada que només el client i el guardià poden llegir, o bé l'adreça mateixa si Albert ho prefereix; cal decidir-ho a C6).
- **Temps:** cada servidor compta els 7 dies des de la seva pròpia anotació, amb `Rellotge` injectat. L'alliberament exigeix que **tots dos** els hagin complert.
- **Registre encadenat:** cada entrada porta `hash(entrada anterior)`; el client guarda l'últim hash que ha vist de cada servidor per detectar un registre reescrit.
- **Proves obligatòries:** no es pot alliberar abans de 7 dies amb cap rellotge del servidor avançat sol; una cancel·lació en un servidor atura l'altre; no existeix cap ruta HTTP d'administració que alliberi un tros (prova que enumera les rutes); els trossos vells s'esborren després d'una recuperació; vectors compartits Go/navegador per a la ranura `diferit`.
