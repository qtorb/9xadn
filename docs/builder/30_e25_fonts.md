# 30 · E25 · `xen-run fonts`: canviar les fonts d'un Xen

23/12/2026 · Builder (Claude). Encàrrec E25 del [doc 30 del CTO](../tech/30_encarrec_fonts.md), aprovat per Albert el 23/12/2026. Una sola PR des de `main` (40289ad).

No canvia el format del registre, la `.9x`, els vectors, `projectes-v1`, `detectors-v1` ni el pressupost (CTO13): les proves dels vectors passen sense tocar-les. Aquest repo no ha executat res al VPS: l'entrada del 25/12 és al §3 del doc del CTO.

## 1. Què canvia

| Punt | Què | On |
|---|---|---|
| 1 | `xen-run fonts --data DIR --xen ID --font github:OWNER/REPO …` | `cmd/xen-run/projectes.go` |
| 1 | El cas d'ús, amb les dates de la validació a dins | `app/fonts_v2.go` |
| 2 | Les àncores, derivades en un sol lloc | `projectes.Anchors` (`projectes/journal.go`) |
| 2 | `AppendV2` posa l'àncora de cada repo nou | `adapter/journal/files/v2.go` |
| 3 | `identitat`: hash de capçalera i `--conte` | `cmd/xen-run/identitat.go` |
| 4 | `verify --sorteig` falla amb un `fonts` dins dels 14 dies | `projectes.CheckDrawSources`, `cmd/xen-run/projectes.go` |
| 5 | Fitxer del servei amb els tres `--permet` | `deploy/xen-v2.conf` |
| 5 | Runbook 01, seccions 12.2 i 13 | `docs/ops/01_vps_dia0.md` |
| 6 | Proves que `xen-ordres`, `xen-motor` i `xen-api` no poden cridar `fonts` | les seves proves i `arch_test.go` |

## 2. L'ordre

```text
xen-run fonts --data DIR --xen ID --font github:OWNER/REPO [--font …]
```

- `--font` dona la **llista sencera** nova, amb les regles de `crea`: es passa a minúscules, s'ordena, se'n treuen els repetits i n'hi ha d'haver d'1 a 20.
- Escriu un sol esdeveniment `fonts`, fora de cicle, amb el bloqueig del Xen. No fa cap petició i no demana pausa: també funciona amb el Xen en pausa.
- La sortida són dues línies: `fonts abans: …` i `fonts després: …`. Si la llista ja és la que hi ha, la segona diu «les mateixes; no s'ha escrit res» i el registre no canvia.
- **No té cap altra opció.** `--day`, `--sorteig`, `--mode`, `--empremta` o qualsevol altra donen l'error d'ús (codi 2). El dia és el del rellotge.

| Codi | Quan |
|---|---|
| `fonts_congelades` | Del 30/12/2026 al 12/1/2027 (UTC, tots dos inclosos), sempre |
| `bad_font` | Una font que no és `github:OWNER/REPO`, cap font o més de 20 |
| `registre_buit` | El Xen encara no ha escrit cap esdeveniment (BUILDER285) |
| `busy` | Un altre procés té el bloqueig del Xen |

## 3. Les dates de la validació

Són dues constants d'`app/fonts_v2.go`: `FreezeFirst` (30/12/2026) i `FreezeLast` (12/1/2027), en dies UTC. El refús és dins de `CanviarFontsV2`, no a l'ordre, i passa **abans** de mirar si la llista és la mateixa: dins d'aquells dies ni tan sols es diu quines fonts hi ha.

- **Cap opció, variable ni fitxer el treu.** L'ordre no llegeix el sorteig ni cap variable d'entorn.
- **Es miren dos dies** (BUILDER284): el del rellotge i el que portaria l'esdeveniment, que és el més gran entre el del rellotge i l'últim del registre. Així, endarrerir el rellotge del servidor a mitja validació no obre la porta.
- **Per a una altra validació** amb altres dates, es canvien les dues constants, amb revisió.

**Segona tanca.** `verify --sorteig` acaba amb `verify_mismatch` («fonts dins dels 14 dies del sorteig») si el registre té un esdeveniment `fonts` amb data dins dels 14 dies del sorteig, l'hagi escrit qui l'hagi escrit. Sense `--sorteig`, `verify` no mira dates: el registre és ben format.

## 4. Les àncores

`projectes.Anchors(fonts de crea, esdeveniments)` és l'únic lloc on es fan:

- una per cada repo de `crea`, amb `Seq` 1;
- una per cada repo que un esdeveniment `fonts` porta **per primer cop**, amb el `Seq` d'aquell esdeveniment;
- un repo que surt conserva la seva, i si torna no en rep cap altra.

La criden `Create`, `AppendV2` i `Validate`. La capçalera continua dient a `Sources` les fonts de `crea` (doc 26 §1.1): les que valen en cada moment surten de reproduir els esdeveniments.

**`Validate` ara exigeix que les àncores siguin exactament aquestes** (BUILDER283). Abans acceptava qualsevol àncora d'un repo que fos font en aquell `Seq`. Els vectors i el Xen #1 ja ho compleixen, perquè les seves àncores les va fer `Create`.

## 5. `identitat`

- **`capçalera:`** es calcula només amb les àncores de `Seq` 1. El hash del Xen #1 d'avui no canvia, ni abans ni després d'afegir fonts.
- **`--conte`** diu «sí» si la resta de la capçalera és idèntica, les àncores de la còpia són un prefix exacte de les del registre, i cada àncora afegida té un `Seq` posterior a l'últim esdeveniment de la còpia. Diu «no» amb un registre bifurcat, amb les àncores en un altre ordre, i amb una còpia que digui tenir una àncora que el registre va afegir més tard.
- `importa --substitueix` no existeix encara. Quan es faci, ha de fer servir la mateixa funció (`holds`).

## 6. El que he trobat pel camí

- **`tick` comparava `--permet` amb les fonts de la capçalera**, no amb les fonts en vigor. Sense arreglar-ho, després d'un `fonts` el servei hauria demanat a GitHub els repos vells. Ara fa servir les fonts en vigor (BUILDER287). El cicle ja les feia servir.
- **El binari d'abans de l'E25 no serveix després d'un canvi de fonts.** Llegeix les fonts de la capçalera; amb els `--permet` nous acaba amb `font_no_permesa`, sense cap petició. La marxa enrere és una altra ordre `fonts`, no el binari vell. És al runbook.
- **«Un repo nou passa al davant» a l'agenda val respecte dels cicles en mode agenda.** L'agenda tria el repo on fa més dies que no hi ha començat un cicle *en mode agenda*. Si els repos vells només han tingut cicles en mode llista, tots empaten i desempata la llavor. No he tocat res: és com ja funcionava.
- **`deploy/xen-v2.conf` porta la línia de `--mode agenda` activa** i la del sorteig comentada (BUILDER290). `/usr/local/sbin/xen-canvi-sorteig` no és al repo: no l'he pogut llegir ni corregir. El pas 7 del doc del CTO l'ha de fer qui tingui accés al VPS.
- **El doc 26 no l'he tocat.** La seva taula de la capçalera (§1.1) diu que afegir una font «no és un canvi de capçalera»; des de l'E25 hi ha una excepció, que és l'àncora del repo nou. Ho deixo per al CTO.

## 7. Decisions del Builder (les aprova Albert)

| # | Decisió | Per què |
|---|---|---|
| BUILDER283 | `Validate` exigeix que les àncores siguin exactament les de `projectes.Anchors` | Era l'única part de la capçalera que podia créixer; ara només creix d'una manera, i es comprova |
| BUILDER284 | El refús mira el dia del rellotge i el dia que portaria l'esdeveniment | Un rellotge endarrerit no ha de poder escriure un `fonts` amb data de dins de la validació |
| BUILDER285 | `fonts` es nega en un registre sense cap esdeveniment (`registre_buit`) | L'esdeveniment tindria `Seq` 1, les àncores noves no es distingirien de les de `crea` i el hash de capçalera canviaria. Un Xen que no ha viscut res es torna a crear |
| BUILDER286 | La mateixa llista no escriu res i acaba amb codi 0; dins de la validació es nega igualment | Repetir l'ordre no ha d'embrutar el registre; el refús no ha de dependre de què s'hi posi |
| BUILDER287 | `tick` compara `--permet` amb les fonts en vigor | Vegeu §6 |
| BUILDER288 | `show` escriu una línia `#N fonts: …` per esdeveniment; la línia `fonts:` de dalt continua sent la de `crea` | El canvi s'ha de poder veure sense obrir el fitxer |
| BUILDER289 | `fonts` no té `--day`: el dia és sempre el del rellotge | Una opció de dia seria una manera de saltar-se les dates |
| BUILDER290 | `deploy/xen-v2.conf` amb `--mode agenda` actiu i la línia del sorteig comentada | És l'estat del 25/12; el canvi del 29/12 el fa un guió del VPS que no és al repo |

## 8. Criteris F1–F8

| # | Criteri | Prova | Estat |
|---|---|---|---|
| F1 | De 2 fonts a 3; `verify` amb codi 0 abans, després i després d'un cicle en cada mode | `TestFontsChange`, `TestFontsCommand` | passed |
| F2 | El cicle següent no demana res al repo que ha sortit; en llista llegeix els tres | `TestFontsChange` (camins demanats), `TestFontsCommand` (repos de `tick`) | passed |
| F3 | Es respon una proposta antiga d'un repo que ja no és font | `TestFontsChange` (`resposta` i `fet`), `TestFontsCommand` | passed |
| F4 | 30/12 i 12/1: es nega amb qualsevol línia d'ordres i el registre queda igual byte a byte; 29/12 i 13/1 funciona; un `fonts` escrit a mà fa fallar `verify --sorteig` | `TestFontsFrozen` (cada dia del 30/12 al 12/1), `TestFontsCommand`, `TestFontsInsideDraw` | passed |
| F5 | `tick` amb una font fora de `--permet`: `font_no_permesa` sense cap petició | `TestFontsCommand` | passed |
| F6 | `identitat --conte`: «sí» amb una còpia d'abans (`.json` i `.9x`), «no» amb un registre bifurcat | `TestFontsCommand` | passed |
| F7 | Un repo que surt i torna no duplica l'àncora | `TestFontsChange`, `TestAnchorsOfSources` | passed |
| F8 | Una `.9x` de després del canvi s'importa en una carpeta buida amb el mateix hash | `TestFontsCommand` | passed |

Les proves fan servir repositoris **sintètics** i les gravacions del vector v2, sense tocar-les. El detall, amb el commit i les versions, és a [`docs/verificacio/2026-12-23_e25-fonts.md`](../verificacio/2026-12-23_e25-fonts.md).

## 9. El que no s'ha fet

- **Res al VPS.** Ni el token dels repos nous, ni l'ordre, ni el servei. Aquesta sessió no hi arriba.
- **`xen-canvi-sorteig`** (vegeu §6).
- **La simulació de soroll** del §4 del doc del CTO: és seva, amb lectures reals.
- **`importa --substitueix`.**
