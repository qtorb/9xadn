# 45 · B3 (1 de 2): alta pública, al servidor

23/12/2026 · Builder · branca `claude/b3-alta` (surt de `claude/b2-tancament`, PR 189, perquè l'avís a Albert compta xarxes amb la mateixa funció del /48).

Encàrrec: [doc 33, B3](../tech/33_encarrec_beta.md). Aquí hi ha el domini, les rutes de `xen-id`, l'interruptor i els correus. **Les pantalles van en una segona PR:** els seus textos són al lliurament 15 de Marca, que encara és a la PR 158, oberta i pendent de l'OK d'Albert.

## Com queda

| Pas | Ruta | Què rep | Què fa |
|---|---|---|---|
| Abans | `POST /api/alta/estat` | res | Diu `obertes`, `tancades` o `plenes`, abans de demanar cap dada |
| 1 | `POST /api/alta` | correu, 18 anys, versió de l'avís, llengua | Envia el codi de 6 xifres i lliga l'alta al navegador amb una galeta. La resposta és la mateixa amb compte o sense |
| 2 | `POST /api/alta/codi` | codi i contrasenya | Si el codi és bo: reserva una plaça 30 minuts i ensenya el TOTP |
| 3 | `POST /api/alta/totp` | primer codi TOTP | El compte neix sencer: contrasenya, TOTP, 10 codis, plaça, declaració i sessió, desats d'un sol cop |

- **Res a mitges es desa.** Una alta sense acabar viu a la memòria del servidor. No hi ha compte, ni plaça ocupada, ni cap entrada al registre fins al pas 3.
- **El codi:** 15 minuts, 5 intents i només val amb la galeta del navegador que l'ha demanat.
- **Amb compte o sense:** mateix codi HTTP, mateix cos, mateixes capçaleres i temps mínim de 500 ms. Qui ja té compte rep un correu que li ho diu. `nom+etiqueta@` compta com `nom@`.
- **Límits:** 5 sol·licituds per hora i IP, 3 correus al dia per bústia, 60 correus d'alta per hora de rellotge entre tots i 2 places reservades alhora per IP.
- **Als 60 correus** les altes es tanquen soles fins a l'hora següent. Albert rep un correu amb quantes IP i quantes xarxes hi ha darrere, i queda una entrada al registre.
- **Ple:** es diu a l'estat i a la sol·licitud, i no surt cap correu. Una plaça reservada compta com a ocupada.
- **L'interruptor:** `xen-id altes obre|tanca|estat --fitxer F`. Té efecte a la petició següent. Tancat si el fitxer no hi és, no es pot llegir, és un enllaç o diu qualsevol altra cosa. Tancat vol dir que tampoc s'acaba cap alta a mitges.
- **Correus:** el del codi viu 15 minuts a la cua i no ocupa els llocs reservats als de seguretat. El topall dels 60 no atura els correus de seguretat.
- **Només la persona veu el TOTP i els codis:** van a la resposta i prou. Una prova busca aquests secrets al log del servidor i als correus.

## Decisions del Builder (pendents d'Albert)

- **BUILDER369. Les altes a mitges i els recomptes dels límits viuen a la memòria.** Si `xen-id` es reinicia, qui estava a mig fer torna a començar i els recomptes tornen a zero. Així es compleix «no desa res per a una adreça sense confirmar».
- **BUILDER370. La contrasenya es comprova al pas 2,** abans de gastar un intent del codi. El doc 33 mana que només viatgi amb el codi. Conseqüència: «Aquesta contrasenya és massa coneguda» surt a la pantalla del codi i no a la del correu. La llargada sí que la pot comprovar el navegador abans.
- **BUILDER371. El compte neix amb la sessió oberta.** Si no, la persona hauria d'entrar amb contrasenya i TOTP just després de posar-los, abans de triar repos.
- **BUILDER372. Les places venen d'un fitxer** (`--places F`, la primera paraula de cada línia), de manera que serveix la mateixa llista de `xen-api`. Que dues persones no tinguin la mateixa plaça ho garanteix un pany dins del procés de `xen-id`, que és l'únic que dona places. La base de dades no ho comprova. `xen-id alta`, la de l'administrador, no dona plaça.
- **BUILDER373. L'interruptor és un fitxer amb una paraula exacta.** `tanca` l'esborra. Res no el crea obert.
- **BUILDER374. La tercera reserva d'una mateixa IP espera** (resposta 429 amb els segons) fins que caduca la primera. No gasta l'intent del codi.
- **BUILDER375. L'estat es demana amb `POST`,** perquè cap `GET` d'aquest servidor respon sense sessió i una prova ho vigila.
- **BUILDER376. Passats els 3 correus del dia** la resposta és la mateixa, no surt cap correu i cap codi és bo. El correu de «ja tens compte» compta igual que el del codi als tres límits.
- **BUILDER377. Els assumptes dels dos correus són meus.** El lliurament 15 només en dona el cos. També és meu el text de l'avís a Albert. Proposta per a Marca: «El teu codi de 9xADN» i «Ja tens un compte a 9xADN». El codi no va a l'assumpte, que es veu amb la pantalla bloquejada.
- **BUILDER378. Només es plega `+etiqueta`.** Els punts de Gmail (`n.o.m@` i `nom@`) compten com dues bústies.
- **BUILDER379. El primer codi TOTP té 10 intents.** Després, l'alta s'ha de tornar a començar.
- **BUILDER380. La versió de l'avís l'envia la pàgina** i el servidor només en comprova la forma (minúscules, xifres, punt i guió, fins a 32 caràcters).
- **BUILDER381. Temps mínim:** 500 ms a `/api/alta` i 1 segon a `/api/alta/codi`.

## Límits que convé saber

- **Mentre es calcula l'Argon2id d'una alta, les altres altes esperen.** Només hi arriba qui ha confirmat un correu. Amb 50 places no ho he vist com un problema; no ho he mesurat amb càrrega.
- **Els textos dels correus són «proposats»:** el lliurament 15 no és a `main`.
- **Falta la ruta de Caddy** per a `/api/alta`. És de B9.
- **Canvi a la PR 190 que en pot sortir:** el lliurament 15 canvia dos textos de baixar l'organisme (E1 i E2: «Encara no hi ha cap pàgina per obrir-lo»). La PR 190 porta els del lliurament 13. Els canviaré quan el 15 sigui aprovat.

## Canvis de la revisió del CTO (PR 194, 23/12)

1. **Una alta pública només rep places `b01`–`b99`.** Qualsevol altra de la llista, com la del Xen #1, no es dona mai, encara que cap compte la tingui. Es comprova al llegir el fitxer, en buscar una plaça lliure i just abans de desar el compte.
2. **Els límits «per IP» es compten per xarxa** (/48 a l'IPv6): les 5 sol·licituds per hora i les 2 reserves.
3. **El topall de 60 correus atura correus, no altes a mitges.** Qui ja té el codi o la plaça reservada acaba l'alta. L'interruptor sí que ho atura tot.
4. **Un error del registre no fa perdre els 10 codis.** Desat el compte, es torna la sessió i els codis encara que l'entrada «alta» no s'hagi pogut escriure. En aquest cas l'entrada es perd: no queda constància de l'alta al registre de seguretat.
5. **`//go:build !js`** als fitxers nous de `xen-id`.

La BUILDER372 queda corregida pel punt 1: el fitxer pot ser la llista de `xen-api`, però només se'n fan servir les places `b01`–`b99`.
