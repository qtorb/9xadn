# 9xADN · Lliurament 20 · Avui, «Empremta» construïda

23/12/2026 · Advisor (Claude) · El [lliurament 19](https://github.com/qtorb/9xadn/pull/238), v0.2, a l'app de veritat (`web/xen`). No publica res.

Són captures de l'app amb la lectura real de rosmarops, rosmarops-web i masover (23/12/2026), i la de 9xadn-web quan no hi ha troballa. La pausa (`p1`), la font que falla (`f1`) i l'endemà (`d2`) surten de canviar aquell JSON.

| Fitxer | Què és |
|---|---|
| `m1` `s1` `mobil_girat` | Amb troballa: 390×844, 360×640 i el mòbil de costat |
| `m2` `o2` | Un projecte de prop, mòbil i ordinador |
| `r1` `r2` `n1` | Res per decidir: mòbil, ordinador, fosc |
| `p1` `f1` `d2` | Pausa, font que falla, l'endemà d'haver dit que no |
| `o1` | Ordinador, 1440×900 |
| `webkit_*` | La mateixa app amb WebKitGTK, el motor de Safari però no Safari |

## Contrast de cada text, mesurat sobre la pantalla

Cada text es compara amb els píxels que té a sota de veritat, també damunt del dibuix: 1.808 textos en 102 pantalles (360, 390, 844, 1024 i 1440 px; clar i fosc). La taula diu el pitjor de cada estat. El mínim és 4,5 (3 per a text gran). Queda fora la «x» del logotip, que baixa fins a 2,2 sobre el dibuix. També els textos que la barra de baix tapa fins que es desplaça la pantalla.

| Estat | Mode | Pitjor | On | Mida |
|---|---|---|---|---|
| agenda | dark | 5.68 | Res | 12 px |
| agenda | light | 5.87 | Res | 12 px |
| compte | dark | 7.88 | Esborra l’organisme i el compt | 15 px |
| compte | light | 6.68 | Esborra l’organisme i el compt | 15 px |
| dues | dark | 6.28 | 9 | 32 px |
| dues | light | 6.28 | 9 | 32 px |
| falla | dark | 5.10 | El teu organisme mira 9xadn-we | 21 px |
| falla | light | 8.20 | El teu organisme mira 9xadn-we | 21 px |
| llarg | dark | 6.28 | 9 | 32 px |
| llarg | light | 6.28 | 9 | 32 px |
| pausa | dark | 11.96 | 9xadn-web | 15 px |
| pausa | light | 12.83 | El teu organisme mira 9xadn-we | 21 px |
| project | dark | 6.28 | masover | 42 px |
| project | light | 6.28 | masover | 42 px |
| res | dark | 11.96 | 9xadn-web | 15 px |
| res | light | 16.48 | El teu organisme mira 9xadn-we | 21 px |
| res3 | dark | 11.96 | masover | 15 px |
| res3 | light | 16.48 | El teu organisme mira 3 projec | 21 px |
| text | dark | 7.03 | qtorb/rosmarops · CI | 13 px |
| text | light | 7.63 | qtorb/rosmarops · CI | 13 px |
| tria | dark | 6.28 | 9 | 32 px |
| tria | light | 6.28 | 9 | 32 px |
| zero | dark | 11.96 | 9xadn-web | 15 px |
| zero | light | 17.23 | 9 | 32 px |

`tria`: amb troballa. `dues`: dues troballes. `llarg`: noms i títols llargs. `res`, `res3`: res per decidir, amb un projecte i amb tres. `zero`: cap canvi en set dies. `text`: la vista sense dibuix.

## Diferències amb la v0.2 de Marca

- Un dia llegit a mitges diu «4+», no «4».
- «Tot el que en sé», plegat a baix del projecte, guarda els enllaços que ja hi havia.
- En passar-hi el cursor l'empremta creix un 3 %, a més de l'etiqueta negra.
- Si la pantalla és massa petita per al dibuix, surt la vista en text d'abans.

## Sense provar

Cap telèfon real, cap Safari i cap persona. La prova de cinc segons amb cinc persones del lliurament 19 no s'ha fet. Agenda, Compte i l'alta només en tenen la lletra i els colors.
