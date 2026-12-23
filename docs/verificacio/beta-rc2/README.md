# Registres de l'assaig de `beta-rc2`

**En curs.** 23/12/2026, màquines virtuals sense internet i amb dades sintètiques. Els registres són sencers: el que falla no es treu. L'assaig comença a cada màquina des de `beta-rc1` amb tres comptes que ja hi eren, tots amb l'app de codis.

- Codi de les màquines 1 a 3: `e031e9b`. Fins a `cf05cdb` (`beta-rc2`) només canvia una línia d'una prova. Màquina 4: el paquet definitiu de `cf05cdb`.
- Paquet: `beta.tar.gz` `df704c0ce2cf4c784273b828a1f11cc44d847404b07b05066a944027a0ef1fc2`, `beta-vps.sh` `915148eb2bab7b9124defc939dcb6a6ee96e570b307ff4694fd5f7113df48d38`. Refets aquí, amb el mateix resultat.
- Guions: `deploy/assaig/`.

| Registre | Què hi ha |
|---|---|
| `maquina1_servidor.log` | Actualitzar amb un doble clic; actualitzacions que fallen amb gent; tanques; reinici; desfer; tornar a rc1 i a rc2 |
| `maquina2_persones.log` | Alta, entrada, contrasenya nova i esborrat amb un navegador; el primer dia; les comprovacions de fora (`curta.py`); bretxa; esborrat sencer |
| `maquina3_falla_i_reinici.log` | De rc1 a un rc2 que no s'engega, i torna a rc1; després el bo, i un reinici durant els 45 minuts |
| `maquina4_paquet_definitiu.log` | El paquet de `cf05cdb` sobre rc1, i una alta amb una entrada |

## Línies en vermell que són dels guions

- Màquina 2, primera `pantalles.js, alta`: el guió ha intentat obrir les altes quan el GitHub fals encara s'engegava. `xen-beta-obre` s'hi ha negat perquè la política no responia, que és el que ha de fer. Es repeteix a la mateixa màquina i passa.
- Màquina 1, `FALLA estat: (502, 502)`: el guió ha demanat l'alta del compte 4 just després de reiniciar `xen-id`. El compte 4, doncs, no existeix en aquesta màquina, i les seves entrades de més avall fallen per això; el compte 5 fa el mateix paper.
- Màquina 2, `curta.py`, «i no s'envia cap codi: esperava 4 i és 5»: el cinquè correu del compte 22 és l'avís «Canvi en el segon factor del teu compte», que surt en activar l'app i ha arribat mentre es comptava. No porta cap codi: s'ha mirat la bústia (`maquina2_correus_compte22.log`). Ara el guió només compta els correus amb un codi.
