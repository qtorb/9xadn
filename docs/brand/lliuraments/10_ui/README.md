# 9xADN · Lliurament 10 · UI v0.1

20/12/2026 · Claude (marca, UX i UI) per a l’Albert · Estat: **pendent de revisió**. Dades d’exemple.

Fet a partir de l’OK de l’Albert (MARCA34 i MARCA35): «OK als wireframes O1–O8 i a la direcció de portada (lliurament 09, PR 75). Passa a UI. Ajust: la lectura de projectes arriba el 23/12 (PR 74, CTO50–54 aprovades), així que l’O2 ha de connectar els repos reals (començant per qtorb/9xadn i qtorb/rosmarops-web), no el banc de proves. Mantén l’avís honest del fitxer portable fins que la prova de migració passi (publicació a Signals el 28/12).»

**Per veure’l:** obre [ui.html](ui.html) (també com a artifact: https://claude.ai/artifact/Ef5a4CAg4dFyKvb5SfaJpU).

## Què inclou

| Bloc | Pantalles | Per a |
|---|---|---|
| CTO60 | Entrada (correu, contrasenya, codi TOTP), Avui (primera vista, MARCA2), Agenda | E18 i E19; el doc 25 les demana per al 23/12 |
| Estats del dia | Troballa, res nou, font fallida (ambre), pausa (pedra) | E19 |
| Posada en marxa | O2 amb els repos reals (MARCA35), O7 troballa amb prova i acció preparada, E1 exportar amb l’avís «encara no existeix» fins al 28/12 | E19, E17 |
| Portada | Escriptori i mòbil amb el títol de la MARCA25 v2 i els pilars amb estat | Web (PR 72 refeta) |
| Tokens i especificació | Color, tipografia, comportaments i textos fixos per pantalla | Builder |

## Decisions de disseny que hi prenc

- **El «Sí» obre GitHub** amb l’issue ja omplert; el desa l’Albert amb la seva sessió. El Xen no escriu mai (CTO53, opció A del doc 25).
- **El token no s’enganxa a l’app.** O2 només llista els repos que el token de només lectura permet (es configura al servidor, doc 25 §R3).
- **Font fallida en ambre, mai en vermell**; pausa en pedra. «Avui no hi ha res» és un resultat amb xifres.
- **Agenda en primera persona** (MARCA28), també amb el que no ha mirat i per què.
- **Sense comptadors de dies, ratxes ni nivells** (D02, MARCA27).

## Recomanació, risc i evidència

- **Recomanació.** Revisar primer Entrada, Avui i Agenda: el Builder les necessita per a l’E19.
- **Risc principal.** El text de les troballes depèn dels detectors (E14) i, si n’hi ha, del model (E16). Si el model reescriu el títol, pot sortir del to (MARCA19 i MARCA28). Proposta per al CTO: el títol de la troballa surt sempre del detector; el model només pot ordenar i explicar a sota.
- **Línia d’estat de la portada.** «Primera prova: gener» és la teva frase aprovada. Amb el doc 25 v2, les dues proves es publiquen el 28/12 i la validació de 14 dies comença després. Si vols que la línia digui la data de Signals, digues-m’ho; no l’he canviat.
- **Evidència que falta.** Cap persona ha vist aquestes pantalles. Contrastos calculats amb el sistema (lliurament 04), no amb eina en dispositius reals.
