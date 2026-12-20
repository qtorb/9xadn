# 09 · Sequera per ratxes, retorn demostrable i activació posterior · lliurament del Builder

19/12/2026 · Builder (Claude). Encàrrec: [docs/tech/19](../tech/19_encarrec_builder_08_experiencia.md) (encàrrec 08: CTO26–CTO29), que és a la PR 36 del CTO i encara no és a main. Es fa sobre main `6c7df69` (B3b, PR 35) i també inclou l'encàrrec 07 (PR 37). **Totes les xifres són virtuals i sintètiques:** grafs generats amb QID ficticis, cicles virtuals i cap xarxa. No diuen res de Wikidata ni del valor per a persones.

## Què fa

- **CTO26 · Sequera per ratxes.**
  - El senyal de sequera salta quan s'acumulen `Repòs` cicles seguits sense troballa (`Repòs = 1 + Con/25`), i a cada múltiple de la ratxa.
  - Una troballa reinicia la ratxa. Els cicles neutres (`font_fallida` i pressupost) no la reinicien ni la fan créixer.
  - `Replay` reconstrueix la ratxa. El recàlcul del Lab (BUILDER70) porta la seva pròpia ratxa i la compara amb els `ajust` del motor.
  - Les regles v2 tenen una revisió nova: `Experiencia.Revision` = 1.
    - v2: `194a39e3…f489`.
    - v2-control: `11f05707…f109`.
  - Els hashos de la revisió 0 (`7ea276c7…`, `fbd678aa…`) donen `RulesRevisionError` («CTO26»). Encara no hi havia cap diari v2 real.
- **CTO27 · F5a i F5b.**
  - F5a: `TestReturnAllDNA` recorre tots els ADN (Pla i Con de 0 a 100, és a dir, `Cap` de 2 a 6 i `Repòs` d'1 a 5). Des de qualsevol valor de les tendències, tornen a 0 en ≤ `Cap·Repòs` cicles quiets.
  - F5b: la tornada a S es fa amb les 30 llavors i 120 cicles cada una (`TwinsConfig.Return`). L'informe dona el recompte de finestres i de violacions per llavor.
- **CTO28 · Mons bessons v3.**
  - `gen-v2.go -twins3` (`-erm`), amb la llavor 20261222 i la mateixa recepta de la BUILDER63.
  - Àncores R = Q930001 i S = Q940001, triades amb la mateixa regla (`anchors-twins-v3.json`).
  - **Ordre:** el commit `763708d` (generador, mons, àncores i `TestCapacityTwinsV3`) es va pujar abans de la primera execució del motor sobre aquests mons.
  - `twins-v2` passa a ser de desenvolupament. La CLI i `TestTwins` fan servir `twins-v3` per defecte. El CI comprova els dos mons nous amb `cmp`.
- **CTO29 · `activa_experiencia`.**
  - Esdeveniment fora de cicle que passa un diari v2-control a v2. Desa el `RulesHash` de la v2 vigent al camp `Rules` de l'esdeveniment.
  - Des d'aquí, `Replay` aplica la v2 amb les tendències a 0.
  - Només va endavant i només es pot fer una vegada.
  - App: `ActivarExperiencia`. CLI: `xen-run experiencia activa --xen ID --day N` (codi d'error `not_activable`).
  - `verify` el comprova, i `show` i `show --experiencia` ho expliquen (un Xen v2-control indica que «es pot activar»).
- **CI.**
  - El job `verify` (`-race`, 12 minuts) continua sense `TestTwins` (vegeu BUILDER88).
  - El job `lab` (sense `-race`) executa ara tot `lab/graph`: T, R5 i el protocol complet dels bessons. El límit passa de 15 a 25 minuts.
  - En local, el job `lab` triga 7 min 39 s (`TestTwins` 439 s i `TestExperiments` 17 s).
  - No es desactiva cap prova.

## Què no fa

- No toca les constants del 09 §2.3 (`Cap`, `Repòs`, pas i unitats), els pesos, els llindars, la porta ni els criteris F1–F10 (tret de la forma de la F5 que fixa la CTO27).
- No toca la CTO24, `gen.go`, els mons v1–v4 ni `twins-v2`.
- No hi ha xarxa i B5 no comença.

## Criteris G1–G6 · virtual · sintètic

| Criteri | Estat | Resultat |
|---|---|---|
| G1 · vet, job `-race` i job `lab` | passed (en local) | `go vet ./...` i el vet de wasm passen. En local, `go test -race -skip '^TestTwins$' ./...` passa, i `go test ./lab/graph` (el job `lab`) passa en 459 s. Cap dependència nova. Al CI es comprova a la PR |
| G2 · ratxa de sequera | passed | `TestDroughtRuns` (Con 0/25/50/75/100): el senyal salta a la r-èsima, 2r-èsima… sequera seguida; una troballa reinicia la ratxa, i un cicle neutre no la toca. El Lab ho recalcula pel seu compte (4.200 senyals comprovats a la F5b) |
| G3 · F5a i F5b | passed | F5a: `TestReturnAllDNA`. F5b sobre `twins-v3`: 34 finestres, 0 violacions, 27 de 30 llavors amb almenys una finestra (en calen 25). Taula per llavor més avall |
| G4 · `activa_experiencia` | passed | `TestActivateExperience`: un diari v2-control → activació → v2 es reprodueix byte a byte i `verify` l'accepta. Es rebutja si es repeteix, si es fa des de v2 o des de v1, si va cap a v2-control o cap a v1, si no porta regles, si les regles van en un altre esdeveniment, si es fa dins d'un cicle i si es fa a mig cicle. `restaura` no pot anar a un cicle anterior a l'activació. `TestExperienceCLI` ho comprova a la CLI |
| G5 · capacitat de `twins-v3` abans del motor | passed | Commit `763708d`, al primer intent. R: C-a 11, C-b 304 ‰, C-c 45 ‰. S: C-a 11, C-b 290 ‰, C-c 21 ‰. C-d: 111 ‰ |
| G6 · F1–F10 sobre `twins-v3` | passed | Taula següent |

## Criteris F1–F10 · virtual · sintètic

`twins-v3` és el món de validació. `twins-v2` és de desenvolupament i es dona només com a referència. Seed 1–30, fases de 20 cicles, pressupost 60, E4 amb 10.000 cicles erms i 120 cicles de tornada.

| Criteri | Estat | `twins-v3` (validació) | `twins-v2` (desenvolupament) |
|---|---|---|---|
| F1 · diaris v1 byte a byte, sense `ajust` | passed | `TestV1Unchanged` i `TestRulesRegistry` (v1 continua a la revisió 2) | — |
| F2 · E1 | passed | 30 de 30 parells idèntics | passed |
| F3 · E2 | **passed** | Jaccard A–B a la fase 2: 0,348 amb evolució i 0,638 amb control (cal ≤ 0,488); és menor en 30 de 30. **Obertura de B > A en 30 de 30** (en calen 25) | passed: 0,453 i 0,823, menor en 30, B > A en 30 |
| F4 · E3 | passed | 5.498 de 5.498 passos retocats tenen una cadena d'`ajust` vàlida | passed: 5.484 de 5.484 |
| F5 · E4 | **passed** | 10.000 cicles erms: obertura 0…4, tenacitat ≤ 0, `Cap` 4, pesos dins del rang. Tornada a S: 34 finestres, 0 violacions, 27 de 30 llavors amb una finestra. F5a en verd | **failed**: 12 finestres, 0 violacions, 12 de 30 llavors amb una finestra (en calen 25) |
| F6 · E5 | passed | T amb v2 sobre el v4 (validació): 30 de 30 (troballes 30, relació 30, diversitat no inferior 30). R5: 30 de 30. Amb v1 i amb v2-control al mateix món, el mateix resultat. A9 amb v2 (informativa): 23 de 30 | — |
| F7 · E6 | passed | `restaura` a 0 i a un cicle intermedi tornen als pesos esperats, i `verify` ho accepta | passed |
| F8 · `verify` | passed | `TestV2Tampering`, `TestVerifyAdjustTampered` i els casos d'`activa_experiencia` de G4 | — |
| F9 · cicles neutres | passed | `TestNeutralCycles` i `TestDroughtRuns` (no toquen la ratxa) | — |
| F10 · fuzz i arquitectura | passed | `FuzzReplay` (20 s en local) i `TestArchitecture` | — |

**F5b per llavor sobre `twins-v3`** (finestres de `Cap·Repòs` = 12 cicles quiets / violacions):

| Llavor | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 | 13 | 14 | 15 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Finestres / violacions | 2/0 | 1/0 | 2/0 | 1/0 | 1/0 | 2/0 | 1/0 | 1/0 | 1/0 | 1/0 | 2/0 | 1/0 | 1/0 | 1/0 | **0/0** |

| Llavor | 16 | 17 | 18 | 19 | 20 | 21 | 22 | 23 | 24 | 25 | 26 | 27 | 28 | 29 | 30 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Finestres / violacions | **0/0** | **0/0** | 1/0 | 1/0 | 1/0 | 2/0 | 1/0 | 2/0 | 1/0 | 2/0 | 1/0 | 1/0 | 1/0 | 1/0 | 1/0 |

Sobre `twins-v2` (desenvolupament) hi ha finestra a les llavors 1, 6, 7, 9, 10, 12, 13, 17, 18, 21, 22 i 23, una a cadascuna, totes sense violacions.

**Sobre `twins-v3`, totes les F passen.** No s'ha ajustat res: ni constants, ni mons, ni àncores, ni llindars. A `twins-v2` (desenvolupament), la F5b no arriba a les 25 llavors amb finestra. No n'he fet cap diagnosi.

## Decisions BUILDER77–BUILDER88

**Aprovades per Albert el 19/12/2026, totes tal com són en aquesta taula,** incloses la BUILDER82 (l'activació va cap a la v2 vigent) i la BUILDER83 (en activar, les tendències i els comptadors es posen a 0). La PR 42 es va fusionar abans; fusionar no n'aprovava cap. Comencen a la 77 perquè l'encàrrec 07 va fer servir de la 74 a la 76.

| ID | Decisió | Motiu |
|---|---|---|
| BUILDER77 | `restaura` també reinicia la ratxa de sequera, igual que el repòs (BUILDER67) | Després de restaurar, la ratxa anterior ja no explica cap tendència |
| BUILDER78 | `priorRules` i `RulesRevisionError` porten la versió (`Version`, `Revision`). Els hashos v2 de la revisió 0 donen v2 revisió 0 | El mateix error ha de servir per a v1 i v2, i el missatge cita la CTO que ho canvia |
| BUILDER79 | La revisió de la v2 és un camp del bloc (`Experiencia.Revision`) i forma part del hash, tant per a v2 com per a v2-control | Un canvi de regla canvia el hash sense tocar cap constant del 09 §2.3 |
| BUILDER80 | El camp `Event.Rules` és `omitempty` i només el pot portar `activa_experiencia` | Els diaris v1 i v2 que ja existeixen continuen idèntics byte a byte |
| BUILDER81 | `activa_experiencia` no reescriu la capçalera: el diari continua sent v2-control, i l'estat sap que s'ha activat | El diari continua sent només d'afegir. La capçalera diu com va començar, i l'esdeveniment diu quan canvia |
| BUILDER82 | Només es pot activar cap a la v2 vigent (`RulesHashV2()`) | «Només endavant»: no es pot saltar a una revisió antiga ni a unes altres regles |
| BUILDER83 | L'activació posa a 0 les tendències, el repòs i la ratxa | La CTO29 diu «tendències a 0». Els comptadors també comencen de zero, perquè cap cicle anterior s'ha jutjat amb la v2 |
| BUILDER84 | `restaura` no pot tornar a un cicle anterior a l'activació | Aquests cicles no tenen experiència. Tornar a 0 continua sent possible |
| BUILDER85 | Opció `-twins3` al generador, en lloc de canviar la llavor de `-twins` | `twins-v2` es pot continuar regenerant i comprovant amb `cmp` |
| BUILDER86 | F5b: una finestra és un tram de `Cap·Repòs` cicles seguits sense senyal amb la tendència fora de 0; es compta per llavor, i la llavor «té finestra» si en té almenys una | És la forma de la CTO27, i el recompte per llavor és el que demana la G3 |
| BUILDER87 | La validació incompleta (BUILDER60) no comprova la ratxa | Sense observacions no es pot saber si hi va haver troballa. `Verificar`, amb el magatzem complet, sí que la comprova |
| BUILDER88 | El job `-race` continua amb `-skip '^TestTwins$'`, i el job `lab` (sense `-race`, 25 minuts) executa tot `lab/graph` | Amb `-race`, fins i tot el protocol reduït triga 343 s (120 cicles × 3 llavors), i no cap dins dels 12 minuts. El protocol complet corre al job `lab`, de manera que cap prova queda desactivada |

## Riscos

- **El job `lab` triga uns 8 minuts en local.** Al runner del CI pot trigar més. El límit és de 25 minuts.
- **La F5b passa amb poc marge:** 27 de 30 llavors (en calen 25), i a `twins-v2` no passa (12 de 30). El retorn queda garantit al domini (F5a), però al món depèn de quants trams quiets hi hagi.
- **T no canvia amb v2:** sobre el v4, v1, v2 i v2-control donen el mateix (30 de 30). En 7 cicles, la ratxa de 3 deixa poc marge perquè l'experiència actuï. No ho he mesurat més enllà.
- **Els mons dels bessons els ha dissenyat el Builder.** Tenen una capacitat mesurable (C-a–C-d), però no diuen res de Wikidata.
- **L'activació només es pot fer cap a la v2 vigent.** Si en algun moment hi ha una v2 revisió 2, un diari v2-control antic s'activaria cap a la nova, no cap a la del dia que va començar.
