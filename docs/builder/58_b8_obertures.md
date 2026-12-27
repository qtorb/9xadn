# 58 · B8: anotar i avisar quan una persona obre un registre

23/12/2026 · Encàrrec: [doc 33, B8](../tech/33_encarrec_beta.md) i [doc 31, P4](../tech/31_encarrec_pilot.md), punts 1 a 4, 6 i 7. Sense `auditd` (punt 5). **Per després de rc2.**

## Com va

`deploy/beta/xen-obre` és l'única ordre. Comprova que hi ha què obrir, demana qui i per què, crida `xen-id obertura` amb l'usuari `xenid` i, només si acaba bé, ensenya el que s'ha demanat amb l'usuari de la plaça.

| Peça | Què fa |
|---|---|
| `xen-id obertura` | Desa l'obertura al compte, l'encadena al registre de seguretat i deixa el correu a la cua. Si el correu no hi pot entrar, treu l'obertura del compte i al registre hi queda `obertura_no_feta` |
| `GET /api/estat` | Hi afegeix `Obertures`, la més nova primera. Si no n'hi ha cap, el camp no surt |
| `POST /api/obertures/vistes` | `{"fins": T}` marca com a vistes les d'abans de `T`. Una que arribi mentrestant continua nova |
| `xen-ordres` | Refusa qualsevol carpeta de `/var/lib/xens`. `xen-local` només parla amb `xen-ordres` |

Qui i per què entren per l'entrada estàndard: a la línia de l'ordre, `sudo` i systemd els desarien 90 dies al diari.

## Decisions

- **El nom i la frase viuen dins del compte** i s'esborren amb ell. Al registre encadenat, que dura 90 dies, només hi ha el motiu i una empremta amb sal: demostra que ningú no ha canviat l'anotació i, sense el compte, no diu res. El CTO ho dona per bo; la revisió independent té l'última paraula.
- **`explica` no hi és:** la beta no té model extern. **`exporta` tampoc:** `show` i `fitxer` ja ensenyen el que cal per a una avaria.
- **Les còpies xifrades no hi són** (CTO, 23/12): mai al portàtil d'Albert; si cal, es restauren i s'obren al servidor.
- El correu surt només en català, com els altres del compte.

## Què falta

- **Les pantalles.** L'esbós, més curt que O1–O4, espera que l'Albert el vegi: un avís a Avui i una fila a Compte, i només si hi ha hagut alguna obertura. **Sense elles la B8 no es pot donar per feta:** l'avís arribaria només per correu.
- **Assaig a la màquina virtual.** `systemd-run`, la credencial de la cua i `setpriv` de veritat no s'han provat: les proves els fan veure.
- Una versió anterior de `xen-id` que desi el compte perd la llista d'obertures. El rastre queda al registre encadenat i al correu.
