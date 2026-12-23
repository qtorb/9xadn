# 9xADN · Lliurament 20 · Avui, en Gràfic i en Fitxes, construït

23/12/2026 · Advisor (Claude) · El [lliurament 19](https://github.com/qtorb/9xadn/pull/238), v0.3, a l'app de veritat (`web/xen`). No publica res.

Són captures de l'app amb la lectura real de rosmarops, rosmarops-web i masover (23/12/2026), i la de 9xadn-web quan no hi ha troballa. La pausa (`p1`), la font que falla (`f1`) i l'endemà (`d2`) surten de canviar aquell JSON.

| Fitxer | Què és |
|---|---|
| `m1` `s1` `mobil_girat` | Amb troballa: 390×844, 360×640 i el mòbil de costat |
| `m2` `o2` | Un projecte de prop, mòbil i ordinador |
| `r1` `r2` `n1` | Res per decidir: mòbil, ordinador, fosc |
| `p1` `f1` `d2` | Pausa, font que falla, l'endemà d'haver dit que no |
| `o1` | Ordinador, 1440×900 |
| `fitxes_*` | Les fitxes: mòbil sencer (la barra de baix hi surt pel mig perquè és fixa), ordinador, fosc i pausa |
| `fitxes.pdf` i el `.csv` | El que baixa l'app amb la lectura real |
| `webkit_*` | La mateixa app amb WebKitGTK, el motor de Safari però no Safari |

## Contrast de cada text, mesurat sobre la pantalla

Cada text es compara amb els píxels que té a sota de veritat, també damunt del dibuix: 3.720 textos en 158 pantalles (360, 390, 844, 1024 i 1440 px; clar i fosc). La taula diu el pitjor de cada estat. El mínim és 4,5 (3 per a text gran). Queda fora la «x» del logotip. També els textos que la barra de baix tapa fins que es desplaça la pantalla.

| Estat | Mode | Pitjor | On | Mida |
|---|---|---|---|---|
| agenda | dark | 5.68 | Res | 12 px |
| agenda | light | 5.87 | Res | 12 px |
| compte | dark | 7.88 | Esborra l’organisme i el compt | 15 px |
| compte | light | 6.68 | Esborra l’organisme i el compt | 15 px |
| dues | dark | 5.01 | Fitxes | 16 px |
| dues | light | 5.01 | Fitxes | 16 px |
| falla | dark | 11.11 | Fitxes | 16 px |
| falla | light | 13.14 | Fitxes | 16 px |
| fitxes dues | dark | 5.01 | Gràfic | 16 px |
| fitxes dues | light | 5.01 | Gràfic | 16 px |
| fitxes falla | dark | 11.11 | Gràfic | 16 px |
| fitxes falla | light | 13.14 | Gràfic | 16 px |
| fitxes llarg | dark | 5.01 | Gràfic | 16 px |
| fitxes llarg | light | 5.01 | Gràfic | 16 px |
| fitxes pausa | dark | 10.35 | Gràfic | 16 px |
| fitxes pausa | light | 11.60 | 9xadn-web | 28 px |
| fitxes res | dark | 11.11 | Gràfic | 16 px |
| fitxes res | light | 13.14 | Gràfic | 16 px |
| fitxes res3 | dark | 5.95 | masover | 28 px |
| fitxes res3 | light | 5.95 | masover | 28 px |
| fitxes tria | dark | 5.01 | Gràfic | 16 px |
| fitxes tria | light | 5.01 | Gràfic | 16 px |
| llarg | dark | 5.01 | Fitxes | 16 px |
| llarg | light | 5.01 | Fitxes | 16 px |
| pausa | dark | 10.35 | Fitxes | 16 px |
| pausa | light | 11.60 | Fitxes | 16 px |
| project | dark | 6.28 | masover | 42 px |
| project | light | 6.28 | masover | 42 px |
| res | dark | 11.11 | Fitxes | 16 px |
| res | light | 13.14 | Fitxes | 16 px |
| res3 | dark | 11.11 | Fitxes | 16 px |
| res3 | light | 13.14 | Fitxes | 16 px |
| text | dark | 7.03 | qtorb/rosmarops · CI | 13 px |
| text | light | 7.63 | qtorb/rosmarops · CI | 13 px |
| tria | dark | 5.01 | Fitxes | 16 px |
| tria | light | 5.01 | Fitxes | 16 px |
| zero | dark | 11.11 | Fitxes | 16 px |
| zero | light | 13.14 | Fitxes | 16 px |

`tria`: amb troballa. `dues`: dues troballes. `llarg`: noms i títols llargs. `res`, `res3`: res per decidir, amb un projecte i amb tres. `zero`: cap canvi en set dies. `text`: la vista sense dibuix.

## De la revisió de la #240

Fet: B1 (si no hi cap, surten les fitxes, no la vista en text; l'etiqueta diu «sense llegir avui»), B2 (sense gruix mínim), B3 (a 360×640, «L'avís ja és escrit» es veu sencer: acaba a 547 px i la barra comença a 580), «Tots els detalls» i «PR oberta». Per després: els punts 3 a 7.

## Diferències amb Marca

- **El mode no es recorda d'un dia per l'altre.** L'app no desa res al dispositiu, i una prova ho vigila. El mode va a l'adreça (`#fitxes`): aguanta una recàrrega.
- L'adreça d'un projecte porta el número, `#projecte-2`, perquè cap nom no quedi a l'historial.
- Un dia llegit a mitges diu «4+», no «4».
- A la fitxa negra, el titular va sempre a sota del dibuix, i hi ha «Per què?» amb «No m'ho tornis a dir en 30 dies».
- El CSV separa amb punt i coma, com l'Excel en català. `pr_obertes` porta «+» si no s'han llegit totes. Els salts de línia i els tabuladors passen a espais.
- El PDF escriu el nom sencer, amb el propietari.
- Dos projectes amb el mateix nom porten el propietari a tot arreu.

## Sense provar

Cap telèfon real, cap Safari, cap impressora, cap Excel, cap lector de pantalla i cap persona. La prova de cinc segons amb cinc persones no s'ha fet. Agenda, Compte i l'alta només en tenen la lletra i els colors.
