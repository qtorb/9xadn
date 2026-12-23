# 9xADN · Lliurament 16 · Portada de la beta

23/12/2026 · Versió 0.2 (dates i respostes del CTO) · Claude (marca, UX i UI), **per al CTO** · Estat: **proposat** (MARCA52), pendent de l'OK de l'Albert · No és publicada

**Quan surt: el dia que obri l'alta oberta amb compte**, amb objectiu el dl 28/12 i no el 4/1 ([doc 33](https://github.com/qtorb/9xadn/pull/157) i fila BETA-AVUI, [PR 160](https://github.com/qtorb/9xadn/pull/160)). La beta al navegador, `9xadn.com/beta`, és una altra cosa: no té compte, el registre no ens arriba i no treballa sola cada dia. Aquesta portada no la descriu.

L'Albert (23/12/2026): «Abans del 2/1: portada de 9xadn.com amb un sol botó, «Prova la beta», en ca, es i en.» «50 places i només repos públics de GitHub.»

- [vista.html](vista.html): les tres llengües en mòbil, i l'amplada completa. També a https://claude.ai/artifact/9ptuA5Tmw2TzDtZyJy9AJs
- [ca.html](ca.html) · [es.html](es.html) · [en.html](en.html), amb [portada.css](portada.css): HTML i CSS, sense JavaScript ni galetes
- [textos.md](textos.md): els textos de costat. S'editen a [textos.py](textos.py) i es regeneren amb `python3 genera.py`
- `og_ca.png`, `og_es.png`, `og_en.png`: imatges per compartir. Les d'ara diuen «Un Xen, no.» (MARCA45)

## 1. Què hi ha

| Banda | Què diu |
|---|---|
| Primera pantalla | Títol i lema de la MARCA25 v2, el botó i «50 places. Només repositoris públics de GitHub.» |
| Com va | Tries fins a 3 repositoris, cada dia decideix què hi mira, t'ensenya què ha vist. Amb una targeta marcada «Exemple» |
| Tesi | La frase sencera, el dibuix de l'organisme amb el model a fora, i la prova del 23/12 |
| Abans d'entrar | Viu al nostre servidor i el podem llegir, cap auditoria externa, dies sense res, cap model extern |

**Un sol botó de debò.** És un únic element: en baixar, es queda a dalt i no cal repetir-lo. «Entra» és un enllaç de text per a qui ja té compte.

**Què surt de la portada d'avui:** el formulari de la llista d'espera, «10 persones amb projectes vius», el calendari de desembre, els quatre pilars i el Signal del dia. Com funciona, Signals i Què és real queden al peu.

## 2. En què es basa cada frase

| Frase | Estat | Font |
|---|---|---|
| Títol, lema i tesi | Aprovat | MARCA25 v2 |
| Només llegeix | Comprovat al codi per al primer organisme | CTO53, CTO65 |
| Una PR sense moviment 7 dies és una troballa | Comprovat al codi | Detectors `detectors-v1`, [doc 26 §2](../../../tech/26_diari_v2_projectes.md) |
| Canviar i apagar el model no toca el registre | Comprovat, amb tres dies de laboratori | [Doc 28 §8, PR 159](https://github.com/qtorb/9xadn/pull/159) |
| Decideix amb regles, cap model extern | Decidit per a la beta; el nucli ja va sense model | Albert, 23/12/2026; [doc 31, P1.7](../../../tech/31_encarrec_pilot.md) |
| Cada dia, per a 50 organismes | Dissenyat, **encara no construït** | [Doc 33, B4.5 i B4.7](https://github.com/qtorb/9xadn/pull/157): token propi de només repos públics, 2.000 peticions com a màxim d'un límit de 5.000 per hora |
| Fins a 3 repositoris, 50 places | Decidit, **no comprovat al codi** | Albert, 23/12/2026 |

No diu que el fitxer es pugui baixar, ni que el compte es pugui esborrar, ni que sigui privat o segur.

## 3. Condicions abans de publicar

**Resoltes pel CTO el 23/12/2026** (doc 33, PR 157):

- **C1.** L'adreça del botó és `app.9xadn.com/beta?l=ca|es|en`.
- **C2.** Es diu que és ple abans de demanar cap dada, i s'envia la persona a la llista d'espera. El formulari surt de la portada, però ja té lloc a `/ca/estat/#llista`, `/es/estado/#llista` i `/en/status/#llista`.
- **C3.** «Cada dia» se sosté amb 50 organismes.

**Pendents:**

| # | Condició | Si no es compleix |
|---|---|---|
| **C4** | La prova 1 és a Signals (previst el 26/12, amb el «publica» de l'Albert) | Es treuen el paràgraf i l'enllaç |
| **C5** | «Privacitat de la beta» porta a la política de la beta amb compte. Avui aquella adreça és la de la llista d'espera, i la [PR 170](https://github.com/qtorb/9xadn/pull/170) hi afegeix només la beta al navegador | S'ha de publicar abans o alhora |
| **C6** | El castellà i l'anglès diuen que part de l'app és només en català (doc 33, §4) | Si l'app surt sencera en tres llengües, es treu |

**Quan s'omplin les 50 places,** la línia de sota el botó es canvia per «Ara mateix no queden places.» (`full`, a textos.py). El botó es queda.

## 4. Com es publica

1. **Només amb l'ordre de l'Albert, i quan l'alta respongui.** Abans, el botó no portaria enlloc.
2. Passar els textos i la plantilla a `docs/gtm/02_web/generar.py`. **No ho he tocat expressament:** si algú regenera el web per als senyals o per a la beta al navegador, sortiria la portada de la beta abans d'hora.
3. En fer-ho, treure el `noindex`, i mantenir canònica, `hreflang`, dades estructurades i l'`index.md`.
4. Publicar a `qtorb/9xadn-web` alhora que la font.

**Mentrestant.** Quan `9xadn.com/beta` sigui oberta, el botó de la portada d'avui («Avisa'm quan el pugui provar») quedarà antic. N'hi ha prou de canviar-ne el text per «Prova la beta» i que porti a `/beta/`, sense tocar res més.

**La [PR 161](https://github.com/qtorb/9xadn/pull/161) de GTM** proposa retocar la portada antiga, amb el botó «Entra a la beta». Xoca amb aquesta: l'Albert ha demanat un sol botó, «Prova la beta». Els seus textos per a la pàgina d'estat i la llista d'espera sí que hi encaixen.

**La resta del web** encara diu «Xen» i ofereix la llista d'espera: Com funciona, Què és real, Signals, 404 i `llms.txt`. Des de la portada s'hi arriba amb un clic. Ho ha de canviar GTM abans d'obrir (MARCA45).

**Qui ja és a la llista d'espera** té promès un avís quan ho pugui provar (GTM10). Recomano que surti en obrir, abans de l'HN del 4/1. Ho decideix l'Albert amb GTM.

## 5. Criteris d'acceptació

- Un sol element amb classe `go`, visible sense desplaçar-se a 390 × 844 i a 320 × 640.
- Cap desplaçament horitzontal a 320 px. Tots els enllaços fan 44 px d'alt.
- Es llegeix sencera sense JavaScript, i en mode fosc.
- La paraula «Xen» no hi surt; `genera.py` falla si hi és.

Comprovat amb Chromium el 23/12/2026 a 320, 390 i 1280 px, en clar, i a 390 px en fosc. No s'ha provat en cap telèfon real ni amb lector de pantalla.

## Tancament

- **Recomanació:** aprovar-la així i publicar-la el dia que obri l'alta amb compte.
- **Risc principal:** que surti abans que l'alta amb compte, o que es confongui amb la beta al navegador: diuen coses contràries sobre on viu el registre.
- **Evidència que falta:** cap persona l'ha vista. El castellà i l'anglès són meus, sense revisar per ningú més.
- **Decisió concreta:** MARCA52, per a l'Albert.
