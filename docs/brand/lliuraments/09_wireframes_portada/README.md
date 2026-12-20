# 9xADN · Lliurament 09 · Direcció de portada i wireframes de la posada en marxa

20/12/2026 · Claude (marca, UX i UI) per a l’Albert · Estat: **aprovat per l’Albert el 20/12/2026** (MARCA33, «ok»). Tanca la revisió de wireframes (D05). No és UI final (D13).

Fet a partir de l’aprovació de l’Albert (20/12/2026): «Aprovo MARCA25–MARCA32 tal com són a la PR 75 (…). Portada: tesi com a títol, lema i descriptor a sota, versió curta al mòbil («Els agents moren quan canvia el model. Un Xen, no.»), i una línia d’estat honesta: «Primera prova: gener. La seguirem a Signals.» El fitxer portable encara no existeix: res a la web pot donar-lo per fet. Lliura la direcció de portada i els wireframes O1–O8 sense naixement.»

**Per veure’l:** obre [wireframes.html](wireframes.html) (també com a artifact: https://claude.ai/artifact/6i3Uw5twmP5zMiCFeAGdx6).

## Portada de 9xadn.com (MARCA31)

**Canvi del 20/12/2026:** la línia d’estat passa a «Primera prova: desembre. La seguirem a Signals.», perquè les dues proves es publiquen el 28/12. Albert: «desembre!».

**Canvi del 20/12/2026 (MARCA25 v2).** Albert: «començar una h1 amb una negació es molt mala idea. Revisa i modifica». El títol passa a ser la meitat afirmativa de la tesi, «Construïm l’organisme que sobreviu als models.», també en mòbil (6 paraules). La tesi sencera, amb «No donem vida als agents», va a la segona banda, on fa de contrast. «Els agents moren quan canvia el model. Un Xen, no.» queda per a la imatge per compartir i les xarxes. A sota del títol, el descriptor passa davant del lema perquè la línia tampoc no comenci per «No».

| # | Banda | Text (ca) | Estat que porta |
|---|---|---|---|
| 1 | Títol | **«Construïm l’organisme que sobreviu als models.»** (MARCA25 v2, aprovada: sense negació, igual en escriptori i en mòbil). A sota: «Vida artificial que és teva. No espera ordres.» Línia d’estat: **«Primera prova: desembre. La seguirem a Signals.»** Botó: «Avisa’m quan el pugui provar» | — |
| 2 | Per què | «Els agents moren quan canvia el model. Un Xen, no.» i, a sota, la tesi sencera: «No donem vida als agents: construïm l’organisme que sobreviu als models.» Un agent viu dins del model o de la plataforma; un Xen guarda identitat, memòria, criteri i agenda fora del model | Tesi, no fet |
| 3 | Avui, de debò | Registre del Xen en primera persona (MARCA28) | **Exemple, marcat** fins a la prova de desembre |
| 4 | Quatre pilars | Autònom · Lliure · Teu · Demostrable, cadascun amb la seva prova | Autònom: en prova al desembre · Lliure: ja funciona al motor · **Teu: en construcció, encara no existeix** · Demostrable: ja funciona al laboratori |
| 5 | Dues capes | El Xen és teu · 9xADN és el laboratori. «El teu Xen és teu; el que aprenem de tots els Xens és de tots.» | — |
| 6 | Signals | Tot el que aprenem, en públic, amb data; la prova de desembre s’hi segueix | — |
| 7 | El contrari d’un cuc | Només llegeix; no escriu, no envia, no executa; mai als teus comptes | Dissenyat |
| 8 | Llista d’espera | «Primer, 10 persones amb projectes vius, com a co-investigadores» | — |

**Regla per a tota la web:** el que no és al codi i provat porta l’estat al costat. «Te l’emportes» només com a «en construcció»; «viu sobre els teus projectes», en futur; «es millora» i «es replica», només com a hipòtesi. La taula completa és a la pàgina, secció «Què és real».

## Wireframes (MARCA30)

| ID | Abans | Ara | Què és real |
|---|---|---|---|
| O1 | Abans de néixer | Posada en marxa · què és: no espera ordres, només llegeix, és teu (amb «el fitxer encara no existeix») | Text |
| O2 | Punt de partida | Hàbitat: els repos reals en només lectura, primer qtorb/9xadn i qtorb/rosmarops-web (MARCA35); sense banc de proves | Lectura de GitHub: des del 23/12 (PR 74) |
| O3 | Per on comença | Què no pot tocar: escriure, enviar, executar, comptes, sortir del lloc | Dissenyat |
| O4 | Naixement (ADN) | Criteri inicial: nou trets a l’atzar, sense cerimònia (MARCA26) | Real (CTO39) |
| O5 | Fins on pot anar | Grau d’entrada (1 per defecte), un cicle al dia, model: cap per defecte, pausa | Sense model i grau 1: real al motor |
| O6 | Primer cicle en directe | Es manté (MARCA2): pas a pas, descartats amb motiu, es pot aturar | Real amb dades de prova |
| O7 | Primera troballa | Troballa amb la prova, «per què he mirat això» i l’acció preparada; Guarda · Segueix · Per aquí no | Font i camí: real |
| O8 | Demà torna a sortir | Demà torna sol; avisos opcionals aquí, mai a l’entrada | Prova de desembre |
| A1 | — | Agenda pròpia: què mirarà avui i per què | Dissenyat |
| C1 | R4 ADN i experiència | Com ha canviat el criteri, amb data, motiu i «desfés» | CTO12 sense codi |
| G1 | R5 Poders | Permisos i graus guanyats; petició amb prova, Concedir · Ara no (MARCA29) | Dissenyat; llindars: CTO |
| E1 | — | Exportar i migrar, **marcada «encara no existeix»** a l’app fins que la prova de migració passi (Signals, 28/12; MARCA35) | `.9x` v2 a `main` el 23/12; prova el 26–27/12 |

Els projectes, dates i xifres de les pantalles són d’exemple, sobre els projectes de l’Albert.

## Recomanació, risc i evidència

- **Recomanació.** Revisar la portada i les dotze pantalles. Si hi estàs d’acord, la web (PR 72) es pot refer amb la portada d’aquí, i el CTO pot fer servir O2, G1 i E1 per dimensionar la lectura de projectes, els permisos i el `.9x` v2.
- **Risc principal.** La posada en marxa depèn de la lectura de projectes (O2), que arriba el 23/12 (PR 74). Si s’endarrereix, O2 no té alternativa: el banc de proves ja no hi és (MARCA35).
- **Evidència que falta.** Cap persona ha vist aquestes pantalles. No sabem si un títol de 12 paraules s’entén en 5 segons, ni si «organisme» sona a biologia.
- **Decisió.** Aprovats (MARCA33). Següent: la UI detallada, quan aixequis la D13, i la PR 72 refeta amb aquesta portada.
