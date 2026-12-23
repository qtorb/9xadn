# 9xADN · Lliurament 16 · Portada de la beta

23/12/2026 · Versió 0.1 · Claude (marca, UX i UI), **per al CTO** · Estat: **proposat** (MARCA52), pendent de l'OK de l'Albert · No és publicada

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
| Cada dia, per a 50 organismes | **Desconegut** | C3 |
| Fins a 3 repositoris, 50 places | Decidit, **no comprovat al codi** | Albert, 23/12/2026 |

No diu que el fitxer es pugui baixar, ni que el compte es pugui esborrar, ni que sigui privat o segur.

## 3. Què ha de confirmar el CTO abans de publicar

| # | Condició | Si no es compleix |
|---|---|---|
| **C1** | L'adreça de l'alta. He posat `https://app.9xadn.com/beta`, la que proposa el [lliurament 15](https://github.com/qtorb/9xadn/pull/158), amb `?l=ca`, `es` o `en`. Es canvia a `ALTA`, a textos.py | El botó no porta enlloc: no es publica |
| **C2** | L'alta diu «no queden places» abans de demanar cap dada. La portada és estàtica i no sap quantes en queden | Algú deixaria el correu per a res |
| **C2 bis** | Si no queden places, l'alta envia a la llista d'espera. El formulari surt de la portada, però ja té lloc propi en les tres llengües: `/ca/estat/#llista`, `/es/estado/#llista` i `/en/status/#llista` | GTM ha de conservar aquest formulari i canviar-ne el text, que encara parla del Xen i de 10 persones |
| **C3** | **«Cada dia» és cert amb 50 organismes.** El doc 31 diu que, sense token, GitHub dona 60 peticions per hora i IP, i que un cicle en pot gastar 40. Amb 50 organismes són fins a 2.000 al dia i el límit és de 1.440 | «Cada dia decideix» passa a «Decideix sol», en les tres llengües |
| **C4** | La prova del 23/12 és a Signals abans d'obrir (previst el 28/12) | Es treuen el paràgraf i l'enllaç |
| **C5** | L'enllaç «Privacitat de la beta» porta a la política de la beta. Avui aquella adreça és la de la llista d'espera | S'ha de publicar abans o alhora |

**Quan s'omplin les 50 places,** la línia de sota el botó es canvia per «Ara mateix no queden places.» (`full`, a textos.py). El botó es queda.

## 4. Com es publica

1. **Només amb l'ordre de l'Albert, i quan l'alta respongui.** Abans del 4/1, el botó no portaria enlloc.
2. Passar els textos i la plantilla a `docs/gtm/02_web/generar.py`. **No ho he tocat expressament:** si algú regenera el web per als senyals del 26 o el 28/12, sortiria la portada de la beta abans d'hora.
3. En fer-ho, treure el `noindex`, i mantenir canònica, `hreflang`, dades estructurades i l'`index.md`.
4. Publicar a `qtorb/9xadn-web` alhora que la font.

**La resta del web** encara diu «Xen» i ofereix la llista d'espera: Com funciona, Què és real, Signals, 404 i `llms.txt`. Des de la portada s'hi arriba amb un clic. Ho ha de canviar GTM abans d'obrir (MARCA45).

**Qui ja és a la llista d'espera** té promès un avís quan ho pugui provar (GTM10). Amb 50 places, si l'avís surt després de l'HN, pot arribar tard. Recomano que surti en obrir, abans de l'HN. Ho decideix l'Albert amb GTM.

## 5. Criteris d'acceptació

- Un sol element amb classe `go`, visible sense desplaçar-se a 390 × 844 i a 320 × 640.
- Cap desplaçament horitzontal a 320 px. Tots els enllaços fan 44 px d'alt.
- Es llegeix sencera sense JavaScript, i en mode fosc.
- La paraula «Xen» no hi surt; `genera.py` falla si hi és.

Comprovat amb Chromium el 23/12/2026 a 320, 390 i 1280 px, en clar, i a 390 px en fosc. No s'ha provat en cap telèfon real ni amb lector de pantalla.

## Tancament

- **Recomanació:** aprovar-la així i publicar-la el 4/1, quan l'alta respongui.
- **Risc principal:** prometre «cada dia» a 50 persones si les lectures de GitHub no hi arriben (C3).
- **Evidència que falta:** cap persona l'ha vista. El castellà i l'anglès són meus, sense revisar per ningú més.
- **Decisió concreta:** MARCA52, per a l'Albert.
