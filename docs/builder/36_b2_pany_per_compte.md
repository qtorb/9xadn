# 36 · B2 (segona part) · Un pany per compte

23/12/2026 · Builder · Encàrrec: [doc 33](../tech/33_encarrec_beta.md), B2: la BUILDER213, la part de la troballa S1 que no és el correu, i la S5 de l'[issue 167](https://github.com/qtorb/9xadn/issues/167). Surt de la branca de la [PR 173](https://github.com/qtorb/9xadn/pull/173) i en depèn.

## 1. Què fa

- **Cada compte té el seu pany, i no n'hi ha cap de global.** El que fa una persona, amb el càlcul lent de la contrasenya inclòs, no fa esperar ningú més.
- **Vint intents alhora sobre un compte són vint intents,** un darrere l'altre: el primer es comprova i es compta, i els altres dinou es troben l'espera que el primer engega. Abans es podien calcular en paral·lel.
- **Una adreça sense compte es bloqueja igual** que una amb compte (és part de la BUILDER214).
- **La cua de càlculs lents té final.** Amb 20 entrades calculant-se o esperant, la següent rep un 503 `ocupat` de seguida, igual amb compte que sense. No compta com a contrasenya dolenta.
- **El registre de seguretat,** que és de tots els comptes, té un pany propi i curt.
- **S5:** amb una sessió i la contrasenya, un segon factor dolent es compta on una contrasenya bona no el pot esborrar. El desè en una hora bloqueja el compte i avisa per correu.

**Mesurat** en aquest contenidor (4 nuclis, Argon2id de veritat, no és el VPS), amb quatre entrades en curs contra adreces desconegudes:

| | `Sessio` (el que fa cada petició de l'app), mediana | Màxim |
|---|---|---|
| Abans (PR 173) | 567 ms | 730 ms |
| Després | 0,16 ms | 0,34 ms |

## 2. Què no fa

- **Els correus encara s'envien amb el pany del compte agafat.** Ja no aturen els altres comptes, però sí el compte que l'envia, i el temps de resposta encara diu si hi ha compte (S6). La cua de correus amb un treballador a part és la PR següent, i amb ella es tanca S1.
- S2, S3, S4, S8, S9, `tanca-sessions` i la resta de la BUILDER214: PR següents.
- No s'ha desplegat res.

## 3. Decisions del Builder

Pendents d'Albert. El CTO les pot revisar; no les aprova.

| Núm. | Decisió | Per què |
|---|---|---|
| BUILDER316 | El càlcul de la contrasenya es fa amb el pany del compte agafat | Així vint intents alhora no són vint proves en paral·lel. Només espera el mateix compte, i l'espera que creix amb cada error ho talla de seguida |
| BUILDER317 | Límit de 20 càlculs lents d'entrada alhora (4 corrent i 16 esperant) | Amb 162 ms per càlcul, l'últim de la cua espera menys d'un segon. Per sobre, 503 amb `Retry-After: 5` |
| BUILDER318 | El 503 no compta com a error de contrasenya ni s'anota al registre | No s'ha comprovat res, i anotar-ho faria créixer el registre amb peticions anònimes (S3) |
| BUILDER319 | Canviar la contrasenya no passa per aquest límit | Ve d'una sessió ja oberta i no s'ha de poder refusar per culpa d'altres |
| BUILDER320 | Per saber quin compte bloquejar, una petició amb testimoni mira l'índex dues vegades | Una abans del pany i una després, perquè el que ha llegit abans pot haver canviat. Són dues lectures d'una fila |
