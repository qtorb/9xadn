# 56 · Com va: les xifres de l'organisme, comptades del registre

23/12/2026. Albert ha preguntat com se sap si l'organisme s'ha expandit, ha crescut o compleix. Aquesta peça compta el que ja hi ha al registre. No demana res més a GitHub ni guarda res de nou. La pantalla la dibuixa un altre fil.

`GET /api/xen/avui` porta un camp nou, `com_va`, només a les places de la beta (`vista.Options.Placa`). El Xen #1 i una vista a cegues no el tenen: ho comprova `TestSensePlaca`.

| Camp | Què és | Quan no es pot dir |
|---|---|---|
| `des_de`, `dies`, `dies_llegits` | Primer cicle, dies fins avui, i dies amb cicle | Abans del primer cicle, `com_va` no hi és |
| `projectes_llegits` | Projectes d'ara llegits algun cop. El total és `projectes` | |
| `canvis` | Commits, PR, execucions i issues diferents, cadascun un cop | És el que ha llegit, no tot el que ha passat: 30 per llista |
| `troballes.total` | Problemes. El mateix problema proposat un altre cop mentre dura és un de sol; si s'acaba i torna, en són dos | |
| `si`, `ara_no`, `soroll`, `sense_resposta` | L'última resposta a cadascun. Sumen el total | |
| `resoltes`, `comprovables` | Les que una lectura posterior demostra que ja no hi són, de les que es poden demostrar: CI i PR aturada | Un issue que cita un fitxer canviat no té prova de tancament. `resoltes` no diu qui ho ha arreglat |
| `avis.dies` | Dies de la primera fallada del CI a la troballa, una xifra per troballa. El mínim és 1, perquè el detector espera un dia | `ja_hi_eren`: fallava abans del primer cicle. `no_se_sap`: no s'ha llegit cap execució bona just abans |
| `per_dia` | Els últims 90 dies: `llegit` i el que hi ha de nou cada dia | Amb `llegit: false`, els zeros no volen dir res |
| `criteri` | Pes que les respostes han donat a cada grup, de −1000 a 1000. Absent si no n'hi ha cap | Canvia l'ordre en què mira. No canvia cap llindar (CTO66) |

Amb menys de 20 respostes, recomptes i mai percentatges (GTM2). El nom «Evolució» no es fa servir en públic (MARCA8).

## Comprovat

- Sis proves noves, amb un registre sintètic: primer dia, dies sense cicle, primera fallada incerta, mateix problema repetit, troballa no comprovable i topall de 90 dies.
- Amb la lectura real de tres repositoris públics feta el 23/12: 174 canvis (70 commits, 14 PR i 90 execucions), una troballa, que ja hi era. És el mateix recompte fet a part, directament dels fitxers.
- `projectes.Preferences` és nova i només llegeix. Les regles, els detectors i els seus resums no canvien, i no cal tornar a compilar els binaris del Xen #1.
