# 07 · Experiència pròpia (B3b) · lliurament del Builder

19/12/2026 · Builder (Claude). Encàrrec: [docs/tech/10](../tech/10_encarrec_builder_03.md) (B3b), amb el disseny del [09](../tech/09_evolucio_propia.md), aprovat per Albert. Es reprèn sobre main després de les PR 29 i 31 (CTO18–23), tal com demana el doc 16 §5.1. **Totes les xifres són virtuals i sintètiques:** grafs generats amb QID ficticis, cicles virtuals i cap xarxa. No diuen res de Wikidata ni del valor per a persones.

## Què fa

- **Regles v2 i v2-control.**
  - v2 = v1 (revisió 2, `72146f94…2cce`) més el bloc `Experiencia` amb les constants del 09 §2.3: `Cap = 2 + 4·Pla/100`, `Repòs = 1 + Con/25`, pas ±1, unitats 3/3/2, Jaccard ≥ 50 amb les 5 troballes anteriors i `Rel < RelacióMin + 10`.
  - v2-control és el mateix bloc desactivat.
  - Registre de regles per hash (`RulesByHash`): v1 → `explore/1`, v2 i v2-control → `explore/2`. Un diari amb un hash de la revisió 0 o 1 continua donant `RulesRevisionError`.
- **Domini.** Esdeveniments `ajust` i `restaura`, tendències obertura i tenacitat, pesos efectius, i `Replay` que torna a calcular els senyals i rebutja tot `ajust` que no en surti.
- **App i CLI.** `xen-run new --rules v1|v2|v2-control` (v1 per defecte), `show --experiencia` i `experiencia restaura`. `verify` comprova els `ajust` i els `restaura`.
- **Lab.** Prova dels bessons (E1–E4 i E6 del 09 §5) amb Seed 1–30 contra v2-control, i `--rules` per a T i R5 (E5).
- **Diari de referència v1 regenerat** amb el codi de main `3065255` (revisió 2). **És decisió d'Albert:** «quan reprenguis B3b, regenera el diari de referència amb les regles vigents a main en aquell moment i aplica-hi la F1». El diari de B2 era de la revisió 0, que ara es rebutja amb `RulesRevisionError`. El nou cobreix `pas`, `troballa`, `sense_troballa`, `feedback`, `pausa` i `represa` (no hi surt cap `torna`).
- **Mons dels bessons nous** (doc 16 §5.1): `gen-v2.go -twins` i `-twins -erm`, llavor 20261221.
  - La regió A és una illa R; S és l'àncora Q940001, a la regió B.
  - Àncores R = Q930001 i S = Q940001, amb la regla de les àncores (`anchors-twins-v2.json`).
  - `TestCapacityTwins` (només atzar): C-a–C-d al món normal per a R i S, i al món erm per a S, més la C-d. Comprova també que S és la mateixa als dos fitxers i que no toca R.
  - **Ordre:** el commit `277e2a1` (generador, mons, àncores i capacitat) es va pujar abans de la primera execució del motor sobre aquests mons.
  - Sense `-twins`, el v2 i el v3 surten idèntics byte a byte. El CI ho comprova amb `cmp`, i també els dos mons nous.

## Què no fa

No toca les constants del 09 §2.3, els pesos, els llindars, la porta, `RelacióMin`, el llindar de 25/30, la regla «guanya les tres», `gen.go` ni la CTO24. No hi ha xarxa ni `wd-sample-v1`. No migra diaris. B5 no comença.

## Criteris F1–F10 · virtual · sintètic

| Criteri | Estat | Resultat |
|---|---|---|
| F1 · diaris v1 byte a byte, sense `ajust` | passed | `TestV1Unchanged` amb el diari de referència regenerat (decisió d'Albert). `TestRulesRegistry` fixa el hash de la revisió 2 |
| F2 · E1 | passed | 30 de 30 parells idèntics byte a byte |
| F3 · E2 | **failed** | Jaccard A–B a la fase 2: 0,455 amb evolució i 0,823 amb control (cal ≤ 0,673): passa. Menor en 30 de 30: passa. **Obertura de B > A en 0 de 30** (cal 25): els dos bessons comencen la fase 2 amb obertura 4, que és el `Cap` |
| F4 · E3 | passed | 5.844 passos de la fase 2 amb pesos retocats, tots amb una cadena d'`ajust` vàlida |
| F5 · E4 | **failed** | 10.000 cicles al món erm: obertura 0…4, tenacitat ≤ 0, `Cap` 4, pesos dins del rang: passa. **Retorn a 0:** en els 60 cicles de tornada a S no hi ha cap tram de `Cap·Repòs` = 12 cicles seguits sense senyal amb la tendència fora de 0, de manera que el retorn no es demostra (0 trams, 0 violacions). El Lab ha comprovat els senyals de 80 cicles |
| F6 · E5 | failed (com v1) | T amb v2 sobre el v3 (validació): **0 de 30** (troballes 30, relació 30, diversitat 0). R5: 30 de 30. Amb v1 al mateix món: T 0 de 30 (29/30/0), R5 30 de 30. A9 amb v2: 23 de 30, informativa com la A9 |
| F7 · E6 | passed | `restaura` a 0 i a un cicle intermedi tornen als pesos esperats, i `verify` ho accepta |
| F8 · `verify` | passed | `TestV2Tampering` i `TestVerifyAdjustTampered` |
| F9 · cicles neutres | passed | `TestNeutralCycles` |
| F10 · fuzz i arquitectura | passed | `FuzzReplay` amb els tipus nous i `TestArchitecture` |

**F3 i F5 fallen.** Seguint el doc 10, no s'ha ajustat res (ni constants, ni mons, ni àncores, ni llindars), i **B5 ha de començar amb `rules` v2-control.** El CTO decideix si cal una v3 i ho porta a Albert.

**F6** es mesura sobre el v3 perquè ara és el món de validació. El doc 16 §5.1 deia el v2, que era el de validació quan es va escriure. Com a desenvolupament: v2 → T 1 de 30 i R5 30 de 30; v1 → T 1 de 30 i R5 30 de 30. Amb v2-control sobre el v3: T 0 de 30 i R5 30 de 30. T falla igual amb v1, i aquesta fallada és la que tracta la CTO24.

## Decisions BUILDER58–BUILDER73

Les decideix Albert; fusionar la PR no n'aprova cap. Les candidates 43–49 de la B3b aturada passen a ser 58–64, com va acceptar el CTO. La regeneració del diari de referència no és cap BUILDER: és decisió d'Albert.

| ID | Decisió | Motiu |
|---|---|---|
| BUILDER58 | La versió del motor va per regles: `explore/1` per a v1 i `explore/2` per a v2 i v2-control | Un diari v1 no canvia. Un diari v2 amb `explore/1` es rebutja |
| BUILDER59 | `Create` continua fent v1, i `CreateWith` tria les regles | Els cridadors de B1–B2 no canvien |
| BUILDER60 | La validació incompleta (sense observacions) d'un `ajust` en comprova la forma i la continuïtat | Sense observacions no es poden recalcular els senyals. `Verificar` amb el magatzem complet sí que ho fa |
| BUILDER61 | Si dos senyals oposats cauen en el mateix cicle, es cancel·len, però compten com a senyal. Un senyal limitat pel sostre no mou la tendència, però reinicia el repòs | El 09 no diu res del cas. Així la tendència no es mou i el repòs no avança |
| BUILDER62 | `xen-run new --rules` té v1 per defecte; v2 i v2-control també es poden triar | B5 ha de poder triar v2-control sense tocar codi |
| BUILDER63 | Mons dels bessons a partir de la recepta del v2/v3 (`gen-v2.go -twins`, llavor 20261221): la regió A és una illa R, amb les seves pròpies classes genèriques, i els sorteigs que la creuarien es queden dins (A) o van a l'altra regió (B ↔ C). Amb `-erm`, les entitats d'A no tenen descripció ni article | Doc 16 §5.1: mons regenerats amb C-a–C-d i llavor fixada. Substitueix la recepta antiga (`gen-twins.go`, `twins-v1`) |
| BUILDER64 | A la fase 2, cada bessó continua al seu món, i S és idèntica als dos fitxers | Compleix la BUILDER40: cap entitat ja llegida no canvia |
| BUILDER65 | El `Ref` del senyal de repòs és l'esdeveniment que tanca el cicle | És l'esdeveniment que el fa possible |
| BUILDER66 | Els `ajust` porten el `Cycle` i el `Day` del cicle i van just després del tancament | `Replay` els pot lligar al cicle sense ambigüitat |
| BUILDER67 | `restaura` reinicia el repòs, només s'admet amb l'experiència activada i fora de cicle | Un cicle a mitges no té tendències tancades |
| BUILDER68 | Les cadenes d'explicació (F4) compten des de l'últim cop que la tendència era 0 | Abans d'aquest punt, la tendència no explica cap pes |
| BUILDER69 | E4 es fa amb un bucle sobre `State`, sense diari | 10.000 cicles superarien `MaxEvents` |
| BUILDER70 | El Lab torna a calcular la regla dels senyals pel seu compte i la compara amb els `ajust` del motor | És una comprovació creuada, no una còpia que es validi a si mateixa |
| BUILDER71 | La línia base d'atzar continua sense experiència | T compara el motor amb un atzar fix |
| BUILDER72 | El `findQ` de B3b s'unifica amb el `found` de main (QID de les troballes) | Són la mateixa llista. Main ja la fa servir per a la novetat (CTO19) |
| BUILDER73 | A9 amb v2 (`TestPredispositionV2`) és informativa, com la A9 | Decisió d'Albert a la PR 31 per a la A9. La F6 la demana amb v2 |

## Riscos

- **F3 i F5 fallen als mons nous.** Als dos bessons, l'obertura arriba al sostre durant la fase 1, de manera que la condició «B > A» no es pot complir. No he fet cap diagnosi més enllà del que mesura el protocol.
- **La F5 demana veure el retorn, i aquí no s'ha vist.** No hi ha cap violació, però tampoc cap tram de repòs complet a S.
- **Diari de referència.** El de B2 ja no es pot reproduir (revisió 0). El nou és del codi de main, no de B2: la F1 ara vol dir que B3b no canvia el v1 de main.
- **Els mons dels bessons els ha dissenyat el Builder.** Tenen capacitat mesurable (C-a–C-d), però no diuen res de Wikidata.
- **T falla igual amb v1 i amb v2.** La CTO24 i el v4 vindran en un encàrrec a part.
