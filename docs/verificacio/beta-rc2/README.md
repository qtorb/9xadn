# Registres de l'assaig de `beta-rc2`

**En curs.** 23/12/2026, màquines virtuals sense internet i amb dades sintètiques. Els registres són sencers: el que falla no es treu. L'assaig comença a cada màquina des de `beta-rc1` amb tres comptes que ja hi eren, tots amb l'app de codis.

- Codi de les màquines 1 a 3: `e031e9b`. Fins a `cf05cdb` només canvia una línia d'una prova, i els quatre programes surten iguals byte per byte.
- `cf05cdb` ja no és el paquet definitiu: hi entra el disseny nou d'Avui (PR 240). El paquet i les empremtes noves es posaran aquí, amb una passada curta pròpia.
- Guions: `deploy/assaig/`.

| Registre | Què hi ha |
|---|---|
| `maquina1_servidor.log` | Actualitzar amb un doble clic; actualitzacions que fallen amb gent; tanques; reinici; desfer; tornar a rc1 i a rc2 |
| `maquina2_persones.log` | Alta, entrada, contrasenya nova i esborrat amb un navegador; el primer dia; les comprovacions de fora (`curta.py`); bretxa; esborrat sencer |
| `maquina3_falla_i_reinici.log` | De rc1 a un rc2 que no s'engega, i torna a rc1; després el bo, i un reinici durant els 45 minuts |
| `passada_curta_paquet_definitiu.log` | Pendent. El paquet definitiu sobre rc1: alta, entrada, Avui en Gràfic i Fitxes, CSV i PDF amb títols hostils, i bretxa |

## Línies en vermell que són dels guions

- Màquina 2, primera `pantalles.js, alta`: el guió ha intentat obrir les altes quan el GitHub fals encara s'engegava. `xen-beta-obre` s'hi ha negat perquè la política no responia, que és el que ha de fer. Es repeteix a la mateixa màquina i passa.
- Màquina 1, `FALLA estat: (502, 502)`: el guió ha demanat l'alta del compte 4 just després de reiniciar `xen-id`. El compte 4, doncs, no existeix en aquesta màquina, i les seves entrades de més avall fallen per això; el compte 5 fa el mateix paper.
- Màquina 2, `curta.py`, «i no s'envia cap codi: esperava 4 i és 5»: el cinquè correu del compte 22 és l'avís «Canvi en el segon factor del teu compte», que surt en activar l'app i ha arribat mentre es comptava. No porta cap codi: s'ha mirat la bústia (`maquina2_correus_compte22.log`). Ara el guió només compta els correus amb un codi.
- Màquina 2, «+7 dies», `exit-code` i `xen-beta-esborra.service` fallat: el guió ha fet saltar el rellotge un dia i després set. Amb un esborrat pendent i més de 3 hores des de l'última passada, la tasca s'atura fins que algú ho confirma ([ops/07](../../ops/07_esborrats_aturats.md), §1). És el que ha de fer. Després de `confirma`, la passada següent buida `b04` i acaba bé.
- Màquina 2, `bretxa.sh`, «tornen les altes: tancades»: conseqüència de l'anterior. `xen-beta-obre` no obre res mentre hi hagi un servei fallat. Tancar-ho tot i tornar la web ha funcionat; **tornar a obrir les altes després d'una bretxa queda per provar amb rc2** i es repeteix a la passada curta.
- Màquina 3, `revisa: 1` després del reinici: Caddy no ha arrencat en 90 segons i systemd l'ha donat per fallat. Tampoc no han arrencat a temps `chrony`, `udisks2` ni `networkd-dispatcher`, que són d'Ubuntu: en aquell moment s'engegava una altra màquina al mateix ordinador, amb una càrrega de més de 30 per a 4 processadors. Els 50 motors funcionaven i les altes eren tancades, que és el que el reinici havia de deixar. **No es dona per bo:** el reinici es repeteix amb menys màquines. També ensenya que, si Caddy falla en arrencar, no es torna a provar sol: la seva unitat, la d'Ubuntu, no porta `Restart=`.
