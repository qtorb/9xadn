# Rèplica xifrada d’extrem a extrem (v0.06.4)

Aquest document descriu el model d’amenaça i el disseny de la rèplica entre ordinadors del mateix propietari. No és una auditoria formal ni una prova de seguretat mesurada en equips reals.

## Què protegeix

Fins a v0.06.3 cada ordinador emparellat signava `snapshot.json` amb Ed25519, però el contingut (noms, missions, regles i notes) viatjava en JSON clar dins una carpeta que l’usuari ja sincronitza (Dropbox, iCloud, Syncthing, NAS, etc.). Qui podia llegir la carpeta podia llegir els organismes.

A partir de v0.06.4, tot el que 9xADN escriu en aquesta carpeta va xifrat. Només els ordinadors emparellats del propietari poden desxifrar-ho. Les signatures Ed25519 es mantenen per autenticitat.

## Model d’amenaça

**Actius.** Contingut dels organismes (noms, missions, regles humanes, notes), noms visibles dels dispositius, claus privades locals.

**Adversaris considerats.**

- El proveïdor de sincronització, o qualsevol persona amb accés de lectura a la carpeta compartida.
- Un fitxer deixat a la carpeta per un tercer (manipulació, replay, injecció de claus, baixada de versió).
- Un ordinador que el propietari ha tret de la llista d’autoritzats.

**Adversaris fora d’abast.**

- Algú amb accés al disc local d’un ordinador ja desbloquejat, o a la memòria del procés.
- Un ordinador emparellat i encara autoritzat: pot desxifrar les instantànies noves. Això és el funcionament previst.
- Còpies antigues que un dispositiu ja havia descarregat abans de ser revocat.
- Metadades que el servei de sync veu igualment (mida, temps, nombre de fitxers).

**Garanties.**

- Confidencialitat del contingut davant de qui només veu la carpeta.
- Autenticitat: només un `device_id` autoritzat amb la clau Ed25519 emparellada.
- Integritat: AEAD + signatura.
- Anti-replay: comptador monòton per emissor, lligat a les dades associades.
- Un dispositiu revocat no pot desxifrar instantànies **noves**.

## Disseny

### Claus

| Clau | Ús | On es desa |
|---|---|---|
| Ed25519 per ordinador | Signar el sobre xifrat i el lligam del codi d’emparellament | `replica-ed25519.clau`, mode 0600, mai a la carpeta de sync |
| X25519 per ordinador | Desembolicar la clau de contingut | `replica-x25519.clau`, mode 0600, mai a la carpeta de sync |
| Clau de contingut aleatòria de 32 bytes | Xifrar una instantània | Només en memòria; s’embolcalla per a cada destinatari |

La clau X25519 es genera el primer cop que cal (en configurar la carpeta o en veure la vista de rèplica).

### Emparellament

El codi d’emparellament existent passa a ser:

```
<device_id> <ed25519_pub_b64> <x25519_pub_b64> <lligam_b64>
```

`lligam` és una signatura Ed25519 de `9xadn/replica/parell-v2 || device_id || x25519_pub`. Així la clau d’encaix queda lligada a la identitat Ed25519. Un fitxer a la carpeta **no** pot injectar una clau: les claus públiques només s’accepten quan la persona enganxa el codi al panell local.

Un codi antic de dos camps (només Ed25519) es rebutja. Els ordinadors ja emparellats a v0.06.x han de tornar a enganxar el codi nou.

### Ordre: xifrar i després signar

Es fa servir **encrypt-then-sign**:

1. Es genera una clau de contingut aleatòria.
2. El payload (i el nom del dispositiu) es xifra amb XChaCha20-Poly1305.
3. La clau de contingut s’embolcalla per a cada destinatari (estil age: X25519 efímer + HKDF + AEAD).
4. Es signa amb Ed25519 el sobre canònic **ja xifrat** (capçalera, destinataris, embolcalls, nonce i text xifrat).

Per què no sign-then-encrypt: si la signatura viatgés dins del xifrat, caldria desxifrar abans de saber si el fitxer és autèntic. Amb encrypt-then-sign el receptor rebutja un fitxer sense signatura vàlida **abans** de desembolicar claus o obrir l’AEAD. La signatura també cobreix el conjunt de destinataris, de manera que no es pot afegir o treure un embolcall sense trencar l’autenticitat. L’AEAD continua autenticant el text clar després de desxifrar.

### Primitives

Només biblioteca estàndard de Go i `golang.org/x/crypto` (ja era dependència del mòdul):

- Acord de claus: X25519 (`crypto/ecdh`)
- KDF: HKDF-SHA-256 (`crypto/hkdf`), salt = clau pública efímera ‖ clau pública del destinatari, info = `9xadn/replica/embolcall-v2`
- AEAD de contingut i d’embolcall: XChaCha20-Poly1305 (`chacha20poly1305.NewX`), nonce aleatori de 24 bytes
- Signatura: Ed25519

No hi ha criptografia pròpia. `CGO_ENABLED=0` continua sent vàlid.

### Dades associades (AD)

AEAD del contingut:

```
9xadn-replica-x1
2
<device_id emissor>
<revisio>
<creat_el>
<destinatari_1>
<destinatari_2>
...
```

Els identificadors de destinatari van ordenats.

AEAD de cada embolcall:

```
9xadn-replica-x1
<device_id emissor>
<device_id destinatari>
<revisio>
```

Això lliga emissor, conjunt de destinataris, versió/seqüència i versió de format. Un canvi en qualsevol d’aquests camps fa fallar la signatura o l’obertura AEAD.

### Format del fitxer

`9xadn-replica/<device_id>/snapshot.json` (versió 2):

- En clar, perquè cal encaminar i verificar: `versio`, `format`, `device_id`, `revisio`, `creat_el`, llista de `destinataris`, embolcalls, nonce, text xifrat, signatura.
- Xifrat: `device_name`, `sha256` del payload, `payload` (organismes, regles, notes).

El nom visible del dispositiu ja no es llegeix del fitxer de sync.

### Diversos ordinadors i revocació

Cada instantània embolcalla la mateixa clau de contingut per a l’emissor i per a cada dispositiu autoritzat que tingui clau X25519. En revocar un dispositiu, 9xADN esborra la seva clau X25519 local, torna a escriure la instantània amb una clau de contingut nova i un conjunt de destinataris sense el revocat. El revocat no pot desxifrar instantànies noves. Encara podria haver desxifrat còpies anteriors que ja tingués.

### Integritat, replay i baixada de versió

Es rebutja una instantània si:

- no és versió 2 / format `9xadn-replica-x1`
- la signatura Ed25519 no verifica
- l’emissor no és a la llista autoritzada
- el `device_id` del fitxer no coincideix amb la carpeta
- la revisió no és estrictament superior a la darrera importada d’aquell emissor
- l’AEAD o l’embolcall fallen
- el format és el JSON clar de v0.06.x (baixada de versió)

### Migració

- v0.06.4 **mai** no escriu instantànies en clar.
- Si llegeix un `snapshot.json` antic en clar, **signat** per un ordinador emparellat, **no l’importa**. El panell mostra: «The other computer must update to v0.06.4 to keep replicating.» Un fitxer en clar sense signatura vàlida es rebutja sense aquest avís.
- Quan ja ha escrit la seva instantània xifrada, esborra de forma segura el seu `snapshot.json` antic en clar (sobreescriptura aleatòria i unlink). No s’esborra cap dada de l’organisme local.

### Què encara pot veure el servei de sync

- Que existeix la carpeta `9xadn-replica` i els identificadors de dispositiu (UUID) com a noms de subcarpeta
- Mida dels fitxers, hora de modificació, freqüència d’escriptura
- Versió de format, revisió, llista de destinataris (UUID) i material criptogràfic públic del sobre
- El trànsit i els comptes del proveïdor de sync

No ha de veure noms d’organismes, missions, regles, notes ni el nom visible del dispositiu.

## Límits honestos

Això no amaga que hi ha rèplica, ni protegeix un ordinador ja compromès. La revisió en Windows i macOS reals, i una revisió de seguretat independent, queden pendents. Aquesta PR no s’ha de fusionar sense la revisió de seguretat del propietari.
