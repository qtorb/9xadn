# Registres de l'assaig de `beta-rc2`

**El paquet que compta ara és `22d33de`, i és el de la secció següent. L'assaig és acabat.** 23/12/2026, màquines virtuals sense internet i amb dades sintètiques. Els registres són sencers: el que falla no es treu. L'assaig comença a cada màquina des de `beta-rc1` amb tres comptes que ja hi eren, tots amb l'app de codis.

- Codi de les màquines 1 a 3: `e031e9b`. Fins a `cf05cdb` només canvia una línia d'una prova, i els quatre programes surten iguals byte per byte.
- **Paquet `e9ea693`** (als registres i més avall, «el paquet definitiu»; signat, i substituït per `22d33de`): `e9ea6933b921f5b4cb0e4acf7ea5247c2d73fa21`. `beta.tar.gz` `e8fb8bbf1543b3b864a5462185e0263635854251b322429bee2701848fb53f97`, `beta-vps.sh` `43fe2c4e5f725ccdb4f09cec906da0bd65f74d5d45974aafe5d3da241ffdde3d`. Refet aquí, amb el mateix resultat. Contra `cf05cdb` només hi canvien `web/` (PR 240) i tres fitxers de `deploy/beta` (PR 245). Els quatre programes, sense el segell del commit, són iguals byte per byte.
- Guions: `deploy/assaig/`.

## El paquet `22d33de`: el dibuix que cap en mòbils petits

Commit `22d33def7132abc8a173a118fa96d86e160aac68` (PR 247). `beta.tar.gz` `709de26064706f99e8c1722294fa15dda4d880286840400ca64546e7376456da`, `beta-vps.sh` `8c295278d7f0657b72b930f67e27b62149f4fa1eccd29f4ed8439fe72fdd4201`. Refet aquí, amb el mateix resultat. Contra `e9ea693` només hi canvien `organisme.js` i `xen.js`: `deploy/` és idèntic i no canvia cap fitxer de Go. Els quatre programes només es diferencien pel segell del commit.

Una passada a cada màquina, sense cap línia vermella: `curta-web.sh`.

| | Des d'`e9ea693` | Des de `beta-rc1` |
|---|---|---|
| Registre | `paquet_22d33de_des_de_e9ea693.log` | `paquet_22d33de_des_de_rc1.log` |
| Actualitzar amb un doble clic | surt 0, en 332 s | surt 0, en 362 s |
| `revisa` | 0 | 0 |
| Comptes, organismes, token i Xen #1 | iguals; el servidor no es reinicia | iguals; el servidor no es reinicia |
| Instal·lat contra el paquet | igual | igual |
| Alta nova, i entrada amb el codi del correu | bé (compte 82) | bé (compte 83) |
| Avui, 3 projectes, en Gràfic i en Fitxes; CSV i impressió | bé | bé |
| Gràfic a 390 × 664, 375 × 667, 360 × 640 i 412 × 839 | bé | bé |

A cada mida es prova amb les dades del servidor, amb una setmana molt activa, i amb una setmana molt activa i noms llargs. Les dues últimes es posen a la resposta que rep el navegador, perquè els projectes de prova són massa tranquils. **Amb `e9ea693` la mateixa prova falla en 5 de les 9 que compten** (`avui_mides_e9ea693.log`): veu, doncs, el defecte que el paquet nou corregeix. El navegador és un Chromium amb la mida posada, no un iPhone.

La màquina de rc1 havia engegat amb Caddy, `chrony`, `udisks2` i `networkd-dispatcher` fallats, perquè n'engegaven dues alhora; s'han engegat a mà abans de l'actualització. És el cas de «El reinici que ha fallat», més avall, i rc1 encara no té la correcció de la PR 245.

| Registre | Què hi ha |
|---|---|
| `maquina1_servidor.log` | Actualitzar amb un doble clic; actualitzacions que fallen amb gent; tanques; reinici; desfer; tornar a rc1 i a rc2 |
| `maquina2_persones.log` | Alta, entrada, contrasenya nova i esborrat amb un navegador; el primer dia; les comprovacions de fora (`curta.py`); bretxa; esborrat sencer |
| `maquina3_falla_i_reinici.log` | De rc1 a un rc2 que no s'engega, i torna a rc1; després el bo, i un reinici durant els 45 minuts, dues vegades |
| `maquina5_de_zero.log` | `e9ea693` en un servidor sense la beta: vuit instal·lacions seguides, les sis que han de ser refusades i les bones; obrir 45 minuts, obrir, tancar i desfer. Els `MAL` amb `sortida 1` són els refusos esperats (token absent, mal escrit o que no toca; política que no respon). Amb `22d33de` no s'ha repetit: només hi canvien dos fitxers de `web/` |
| `maquina3_caddy_torna_sol.log` | La correcció de la PR 245: Caddy i l'avís tornen sols |
| `previ_disseny_d4dde59.log` | Prova prèvia de la passada curta amb `d4dde59`. No compta per a la signatura |
| `passada_curta_paquet_definitiu.log` | El paquet definitiu sobre rc1: actualització, alta, entrada, Avui en Gràfic i Fitxes, CSV i impressió amb títols hostils, bretxa, tanques i reinici durant els 45 minuts |
| `passada_curta_repeticions.log` | A la mateixa màquina i amb el mateix paquet: Avui, CSV i impressió, i una alta amb entrada, que a la passada havia tallat el guió |
| `avui_mides.log` | Avui amb el teclat obert, el mòbil girat i una finestra massa petita |

## Línies en vermell que són dels guions

- Màquina 1, després de desfer i tornar a rc1 i a rc2, `FALLA entrada: 401` dels comptes 4 i 5: el 4 no existeix en aquesta màquina, com s'explica a sota. El 5 entra amb el codi del correu, i sota rc1, que no el coneix, només en rep un repte; en tornar a rc2 l'entrada li és refusada. **És un límit conegut de tornar a rc1 amb altes fetes amb rc2**, i per això, un cop obert, la tornada és un rc2 corregit. Els comptes 1, 2 i 3 entren sempre.
- Màquina 2, primera `pantalles.js, alta`: el guió ha intentat obrir les altes quan el GitHub fals encara s'engegava. `xen-beta-obre` s'hi ha negat perquè la política no responia, que és el que ha de fer. Es repeteix a la mateixa màquina i passa.
- Màquina 1, `FALLA estat: (502, 502)`: el guió ha demanat l'alta del compte 4 just després de reiniciar `xen-id`. El compte 4, doncs, no existeix en aquesta màquina, i les seves entrades de més avall fallen per això; el compte 5 fa el mateix paper.
- Màquina 2, `curta.py`, «i no s'envia cap codi: esperava 4 i és 5»: el cinquè correu del compte 22 és l'avís «Canvi en el segon factor del teu compte», que surt en activar l'app i ha arribat mentre es comptava. No porta cap codi: s'ha mirat la bústia (`maquina2_correus_compte22.log`). Ara el guió només compta els correus amb un codi.
- Màquina 2, «+7 dies», `exit-code` i `xen-beta-esborra.service` fallat: el guió ha fet saltar el rellotge un dia i després set. Amb un esborrat pendent i més de 3 hores des de l'última passada, la tasca s'atura fins que algú ho confirma ([ops/07](../../ops/07_esborrats_aturats.md), §1). És el que ha de fer. Després de `confirma`, la passada següent buida `b04` i acaba bé.
- Màquina 2, `bretxa.sh`, «tornen les altes: tancades»: conseqüència de l'anterior. `xen-beta-obre` no obre res mentre hi hagi un servei fallat. Tancar-ho tot i tornar la web ha funcionat; **tornar a obrir les altes després d'una bretxa queda per provar amb rc2** i es repeteix a la passada curta.
- Màquina 2, `esborra.sh`, «després del fstrim»: el límit de la S34 que ja es coneix i es va acceptar amb la part 1. S'han buscat al disc, un per un, els 8 rastres amb l'adreça o l'organisme: 5 són en blocs lliures de la partició i 3 al diari del sistema de fitxers de les places. Cap és dins d'un fitxer viu. A `comptes.db` hi ha la referència del compte, sense l'adreça: són les entrades del registre de seguretat, com diu el document 51.
- Màquina 3, `maquina3_caddy_torna_sol.log`, «els avisos, com a molt 6 per hora»: el guió comptava també dos avisos d'abans de la prova, dels reinicis de debò. A la prova en surten 6 i systemd refusa el setè. El guió ja està corregit.
- Prova prèvia amb `d4dde59`: dos errors del guió, que buscava un text de la pantalla d'abans i demanava una adreça que només coneix el navegador. Se n'ha tret el valor de la galeta de sessió, que era sintètica.

- Passada curta, `pantalles.js, alta` i `avui` (i `baixats.py`, que en depèn): és la captura del guió. Per fotografiar la pàgina sencera, Playwright posa la finestra a 4 × 4 píxels un moment. El dibuix no hi cap i Avui passa a Fitxes, com està dissenyat, i s'hi queda. S'han registrat les crides al dibuix: a 412 × 839 surt bé i la següent arriba a 4 × 4. Amb captures només del que es veu, totes dues fases passen (`passada_curta_repeticions.log`).
- Passada curta, després del reinici, `FALLA entrada: 429 espera`: el compte 80 ja havia demanat els 5 codis d'aquella hora amb les repeticions. És el límit, que aguanta un reinici. El compte 1 hi entra, i després del reinici un compte nou, el 81, fa l'alta i l'entrada.

## Avui, segons la mida de la finestra

Amb el paquet definitiu i el compte 81 (`avui_mides.log`): el dibuix es queda en girar el mòbil i tornar-lo, amb el teclat obert en entrar o a Avui, i en carregar amb la finestra curta. Només una finestra de 300 × 500 que després creix el deixa a Fitxes; **un toc a Gràfic el torna.**

A part, la funció del dibuix s'ha provat sola amb 60 organismes inventats per mida, 3 projectes, una pregunta pendent i una setmana amb molta activitat. A 412 × 839 hi cap sempre. A 390 × 664 (un iPhone amb les barres de Safari) no hi cap en 40 de 60 amb noms curts, ni en cap dels 60 amb noms llargs, i es veuen les Fitxes. Amb un sol projecte hi cap sempre. Són dades inventades i més carregades del normal: és un avís, no una freqüència.

## El reinici que ha fallat

La primera vegada, a la màquina 3 (`revisa: 1`), Caddy no ha arrencat en 90 segons i systemd l'ha donat per fallat. Tampoc no han arrencat a temps `chrony`, `udisks2` ni `networkd-dispatcher`, que són d'Ubuntu: s'engegava una altra màquina al mateix ordinador. Ha tornat a passar en engegar-la per a la repetició, també amb altres màquines en marxa.

**La repetició, amb el mateix rc2 i les altres màquines aturades, passa:** altes tancades, 50 motors, la web respon i els comptes entren. La causa era la càrrega, no rc2. Però Ubuntu no torna a provar Caddy si falla en engegar; ho corregeix la PR 245, que és al paquet definitiu.
