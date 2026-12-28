# Tornar a programar els esborrats després de restaurar una còpia

23/12/2026 · Linux, Go · Adreces sintètiques · Runbooks [06 §5](../ops/06_copies_beta.md) i [07](../ops/07_esborrats_aturats.md)

| Estat | Prova | Evidència |
|---|---|---|
| passed | `TestReprograma` | Un esborrat vençut fa 7 dies. 5 dies sense poder enviar el correu: ningú no el tanca. Els 3 dies compten des del correu; l'enllaç vell ja no val; el nou l'atura fins a l'últim segon |
| passed | `TestReprogramaSegueix` | Sense resposta, es tanca als 3 dies i s'acaba. L'últim correu diu la data de veritat. Un compte ja tancat no torna enrere |
| passed | `TestReprogramaNoEscurca` | Qui tenia més de 3 dies els conserva. Dos cops: un altre correu, i val l'últim enllaç |
| passed | `TestReprogramaCorreuNoSurt` | Si el correu espera un dia a la cua, ho sap l'administrador |
| passed | `TestEsborraReprograma` | El guió de root i els binaris de veritat: si `xen-id` falla, la tasca continua aturada; si va bé, s'atura amb l'enllaç o s'acaba |
| passed | `smtp`, `cua` | El text i la vida del correu: 48 hores, i en queda un dia per fer servir l'enllaç |
| not_run | Restaurar una màquina virtual sencera amb una còpia vella | Pendent, després d'obrir |
| not_run | Navegador: la pantalla de `#esborrat=` | No canvia: és la mateixa ruta |

El text del correu és provisional: l'ha de mirar Marca.
