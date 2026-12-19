# 10 · Encàrrec 03 per al Builder · Experiència pròpia del Xen (B3b)

19/12/2026 · CTO (Claude) · Estat: **derivat de la [CTO12](03_decisions_proposades.md#cto12), aprovada per Albert el 19/12/2026** («CTO12 aprovada tal com està a la PR 21 […] Passa-li al Builder quan toqui segons l'sprint»). Aquest document només concreta l'abast de la CTO12; si el Builder hi troba alguna cosa que la contradigui, ho reporta i no ho resol pel seu compte.

**Quan es passa.** El dia 4 de l'sprint, quan el Lab de graf (B3, `lab/graph`) estigui fusionat a `main`. Va en paral·lel a B4 i abans de B5.

**No hi ha xarxa.** Tot funciona sobre `adapter/fixture` i el Lab.

Disseny de referència, que mana sobre aquest resum: [09 · Evolució pròpia](09_evolucio_propia.md). També [02 §3.3–§3.6](02_motor_exploracio.md#33-puntuació) (puntuació i ADN) i [06](06_arquitectura_hexagonal.md) (el domini no fa E/S).

## Objectiu

Que el Xen canviï el seu criteri per la seva pròpia experiència, sense que ningú el configuri, d'una manera determinista, fitada, explicable i que es pot desfer.

## Abast

**Dins:**

1. **`rules` v2** a `explore/rules.go`: la v1 més el bloc `Experiencia` amb les fórmules i constants del [09 §2.3](09_evolucio_propia.md#23-ritme-i-límits) (`Cap = 2 + 4·Pla/100`, `Repòs = 1 + Con/25`, pas ±1 per cicle, unitats 3 i 2, llindars dels senyals: Jaccard ≥ 50 amb les 5 troballes anteriors, `Rel < RelacióMin + 10`). Els valors són del CTO: el Builder no els ajusta per fer passar proves (vegeu CTO11).
2. **`rules` v2-control**: idèntica amb `Experiencia` desactivada, amb hash propi. Només per al Lab.
3. **Registre de regles per `RulesHash`**: el motor reprodueix un diari amb la taula que indica el seu `RulesHash` (v1, v2 o v2-control). Un hash desconegut és un error explícit. `EngineVersion = "explore/2"`.
4. **Domini (`explore/`)**:
   - Tendències `Obertura` i `Tenacitat` a l'`State`, recalculades sempre del diari i mai desades com a estat.
   - Senyals del [09 §1.1](09_evolucio_propia.md#11-senyals-que-sí). Els del [09 §1.2](09_evolucio_propia.md#12-senyals-que-no-i-per-què) no hi entren: en especial, `font_fallida` i `sense_troballa` per `pressupost` són cicles **neutres** (no són senyal ni compten per al repòs).
   - Esdeveniment `ajust` (camps `Axis`, `Delta`, `Signal`, `Value`, `Ref`), que el domini emet en tancar el cicle. Les tendències s'apliquen en obrir el cicle següent.
   - Pesos efectius = derivats de l'ADN + experiència, limitats al rang de la seva fórmula. Només `w_nov`, `w_rel` i `LlindarPas`.
   - `checkScore` comprova els pesos efectius del cicle. `Replay` recalcula cada `ajust` i invalida el diari si no coincideix.
   - Esdeveniment `restaura` (`Ref` = cicle; 0 = a zero), fora de cicle, que validen `Replay` i `verify`.
5. **Cas d'ús i CLI** (`app/`, `cmd/xen-run`): `show` explica cada pes retocat i el seu motiu ([09 §3.3](09_evolucio_propia.md#33-explicació-al-desglossament)) amb frases d'una taula fixa; `show --experiencia`; `experiencia restaura --cicle N`. Cap canvi a la PWA.
6. **Lab**: fixture sintètic `testdata/graph/twins-v1.json` i la variant amb la regió R erma, i la prova bessona del [09 §5](09_evolucio_propia.md#5-prova-al-xen-lab-bessons) amb `Seed` 1–30 contra `rules` v2-control. Informe local inert, etiquetat «sintètic».

**Fora:** IA, xarxa, PWA o UI, canvis a l'ADN o al Life v1 (CTO5), canvis a `rules` v1, qualsevol senyal que no sigui dels quatre, `.9x` v2 (B6).

## Criteris d'acceptació

| ID | Criteri |
|---|---|
| F1 | Els diaris amb `rules` v1 de B1–B2 es continuen reproduint byte a byte, sense cap `ajust` |
| F2 | E1 del 09: bessons al mateix món ⇒ diaris idèntics byte a byte |
| F3 | E2 del 09: Jaccard A–B a la fase 2 amb evolució ≤ control − 0,15 de mitjana i menor en ≥ 25 de 30 llavors; `Obertura` de B > A en ≥ 25 de 30 |
| F4 | E3 del 09: tot pes diferent de l'ADN té una cadena d'`ajust` amb `Ref` vàlids |
| F5 | E4 del 09: 10.000 cicles al món erm sense sortir de `Cap` ni dels rangs; retorn a 0 en ≤ `Cap · Repòs` cicles al món normal |
| F6 | E5 del 09: amb `rules` v2 continuen passant les proves del 02 §5.2 (motor contra atzar ≥ 25 de 30, divergència per predisposició) |
| F7 | E6 del 09: `restaura` torna als pesos esperats i `verify` l'accepta |
| F8 | `verify` rebutja un `ajust` modificat, un `ajust` que falta, un pes retocat a mà i un `restaura` a un cicle inexistent |
| F9 | Un cicle amb `font_fallida` o amb `pressupost` no mou cap tendència ni compta per al repòs |
| F10 | `FuzzReplay` amb els tipus nous; `TestArchitecture` continua passant (el domini sense E/S) |

**Si F3 o F5 fallen**, no s'ajusten les constants: es reporta a VERIFICATION.md i B5 comença amb `rules` v2-control. El CTO decideix si cal una v3 i ho porta a Albert.

## Lliurament

- Una sola PR contra `main` des d'una branca nova creada a partir de `main` després de fusionar B3.
- A la descripció: què fa, què no fa, les decisions BUILDERn noves (les decideix Albert; fusionar no les aprova) i els resultats de F1–F10 etiquetats com a sintètics.
- VERIFICATION.md amb `passed`, `failed`, `blocked` o `not_run`.
- Sense distribució pública.

## Què miraré a la revisió

Que el domini no llegeixi res que no sigui al diari o a les observacions, que cap pes surti del rang, que `font_fallida` sigui realment neutre, que `restaura` no reescrigui res, i que les constants siguin exactament les del 09.

## Pendent del CTO abans de B4

Fixar per escrit, amb les àncores reservades de la CTO11, que el calibratge amb dades reals inclou les constants d'experiència de `rules` v2.
