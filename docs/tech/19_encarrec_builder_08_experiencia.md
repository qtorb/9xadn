# 19 · Encàrrec 08 per al Builder · Sequera per ratxes, retorn demostrable i activació posterior

19/12/2026 · CTO (Claude) · Estat: **proposta**. Albert ha de decidir la CTO26, la CTO27, la CTO28 i la CTO29 i aprovar l'encàrrec. Va després de la [PR 35](https://github.com/qtorb/9xadn/pull/35) (B3b) i **abans de B5**. Es pot fer en paral·lel amb l'[encàrrec 07](18_encarrec_builder_07_no_inferioritat.md).

Prové de la [revisió de la PR 35](https://github.com/qtorb/9xadn/pull/35#pullrequestreview-6423720868). **No hi ha xarxa.** Les constants del 09 §2.3 (`Cap`, `Repòs`, pas i unitats) i els criteris F1–F10 no canvien.

## 1. Diagnosi

- **F3: el problema és el ritme del senyal de sequera.** Ara, cada cicle sense troballa suma +1 d'obertura. Amb les regles de main, el motor no troba en més de la meitat dels cicles, també en un món normal. Per això el bessó A, al món normal, també arriba al sostre, i «B > A» no es pot complir.
  - No és el sostre: amb un `Cap` més alt, tots dos hi arribarien igual.
  - No és el criteri: «B > A» és el que s'ha de demostrar.
- **La part del Jaccard de la F3 passa per un altre motiu.** Amb els dos bessons a obertura 4, els pesos són iguals. La divergència surt de la memòria de troballes (CTO19), que pesa més quan `w_nov` és més alt. Per això la part que demostra l'experiència és «B > A».
- **F5: el món no deixa estar quiet al Xen.** Amb la sequera a cada cicle, a S gairebé no hi ha cap tram de `Cap·Repòs` cicles sense senyal. El retorn a 0 ja està demostrat al domini, amb una prova que recorre tots els ADN. El que falta és veure'l en un món.
- **Prova local** sobre `twins-v2`, que ara és de desenvolupament (no s'ha pujat res), amb la sequera comptada només en ratxes de 3 cicles: la F3 passa 30/30 (obertura de B 4; d'A, entre 1 i 3). La F5 passa, però amb una sola finestra de repòs, cosa que no és una demostració sòlida.

<a id="cto26"></a>
## 2. CTO26 · La sequera es compta per ratxes

| Opció | Pros | Contres |
|---|---|---|
| A · Cada cicle sense troballa (ara) | Res a canviar | Com que no trobar és el cas normal, l'obertura va sempre al sostre. L'experiència deixa de distingir |
| B · Ratxa fixa de 3 cicles seguits sense troballa | Simple. Provat en local: F3 30/30 | Per a un ADN poc conservador (`Repòs` 1–2), en un món erm la tendència pujaria i baixaria |
| C · **Ratxa de `Repòs` cicles seguits sense troballa** (`Repòs = 1 + Con/25`, de 1 a 5). El senyal salta en cada múltiple de la ratxa | Lligat a l'ADN: un Xen conservador necessita més dies de sequera per canviar, i també li dura més. En un món erm sempre es manté al sostre, perquè entre dos senyals hi ha `Repòs − 1` cicles quiets, menys dels que calen per tornar. Amb l'ADN 50 dona 3, el valor provat | Concepte nou (comptador de ratxa), que s'ha de reconstruir al `Replay` |

**Recomanació: C.** Una troballa reinicia la ratxa. Els cicles neutres (`font_fallida` i pressupost) ni la reinicien ni la fan créixer, com ara (09 §1.2). Regles v2, revisió nova, amb hash nou. Encara no hi ha cap diari v2 real.

<a id="cto27"></a>
## 3. CTO27 · F5 que pugui demostrar el retorn

- **F5a (domini, obligatòria):** la prova interna que ja existeix, per a tots els ADN de `Cap` 2–6 i `Repòs` 1–5, des de qualsevol valor de la tendència: torna a 0 en ≤ `Cap·Repòs` cicles quiets. Aquesta és la garantia.
- **F5b (Lab):** el protocol dels 10.000 cicles al món erm continua igual. Després, la tornada a S es fa amb **les 30 llavors** i **120 cicles** cada una. Passa si:
  - no hi ha cap violació (cap finestra de `Cap·Repòs` cicles quiets que no acabi a 0);
  - i en ≥ 25 de 30 llavors hi ha almenys una finestra completa.
- No es toca el món per fer-la passar. Si amb 120 cicles no hi ha prou finestres, es reporta com a `failed`.

<a id="cto28"></a>
## 4. CTO28 · Mons bessons de validació v3

El mateix generador i la mateixa recepta de la BUILDER63, amb la llavor **20261222**. Les àncores es trien amb la mateixa regla, i la capacitat (C-a–C-d) es comprova en un commit anterior a la primera execució del motor. `twins-v2` passa a ser de desenvolupament.

<a id="cto29"></a>
## 5. CTO29 · Començar amb control i activar l'experiència més endavant

Albert vol començar els dies reals amb evolució pròpia, si és segura. Si no hi arribem a temps, ha de poder començar amb control i activar-la després sense trencar el diari. Avui, les regles es trien en crear el Xen i no es poden canviar.

| Opció | Pros | Contres |
|---|---|---|
| A · No fer res | Res | Si comencem amb `v2-control`, l'evolució només es pot activar amb un Xen nou, i es perden els dies viscuts |
| B · **Esdeveniment `activa_experiencia`**, fora de cicle. Només permet passar de `v2-control` a `v2` (la mateixa base) i desa el `RulesHash` nou. A partir d'aquí, `Replay` aplica la v2, amb les tendències a 0 | El diari continua sent només d'afegir. `verify` ho comprova. Es veu i s'explica. Només va endavant: no es pot desactivar ni saltar a unes altres regles | Un tipus d'esdeveniment més. **Ha d'entrar abans de congelar el diari (CTO13)** |
| C · Un Xen nou amb v2 quan estigui a punt | Simple | Es perden la història i la continuïtat dels 7 dies |

**Recomanació: B, sigui quina sigui la sortida de la F3 i la F5.** És una assegurança barata: el dia real no depèn de les proves dels bessons.

## 6. Abast

**Dins:**

1. **CTO26** al domini i al recàlcul del Lab (BUILDER70). La prova interna de senyals també ha de cobrir la ratxa.
2. **CTO27**: la F5a com a prova obligatòria i la F5b amb 30 llavors i 120 cicles.
3. **CTO28**: `twins-v3.json`, `twins-v3-erm.json` i `anchors-twins-v3.json`, amb la capacitat abans del motor.
4. **CTO29**: l'esdeveniment `activa_experiencia` al domini, a l'app (`xen-run experiencia activa`), a `verify` i a `show`.
5. **CI:**
   - un job `-race` per a tot excepte el protocol llarg de `lab/graph`, que amb `-race` corre reduït al mínim;
   - un job sense `-race` per al Lab complet (T, R5 i bessons), amb el seu propi límit de temps.
   - Cap prova es desactiva.
6. F1–F10 sobre `twins-v3` (validació) i `twins-v2` (desenvolupament).

**Fora:** les constants del 09 §2.3, pesos, llindars, porta, els criteris F1–F10 (tret de la forma de la F5 descrita aquí), la CTO24, la xarxa i B5. **Si un criteri falla, no s'ajusta res.**

## 7. Criteris d'acceptació

| # | Criteri |
|---|---|
| G1 | `go vet ./...`, `go test -race` (job 1) i el Lab complet (job 2) passen dins dels seus límits. Cap dependència nova |
| G2 | Prova: amb `Repòs` r, el senyal de sequera salta a la r-èsima, 2r-èsima… sequera seguida. Una troballa reinicia la ratxa, i un cicle neutre no la toca. El Lab ho recalcula igual |
| G3 | F5a en verd per a tots els ADN. F5b reportada amb el recompte de finestres per llavor |
| G4 | `activa_experiencia`: un diari `v2-control` → activació → v2 es reprodueix byte a byte, i `verify` l'accepta. Es rebutja si va al revés, si es repeteix, si es fa dins d'un cicle o cap a unes altres regles |
| G5 | Capacitat de `twins-v3` en un commit anterior a la primera execució del motor sobre aquests mons |
| G6 | F1–F10 sobre `twins-v3`, amb `passed` o `failed`, sense ajustos |

## 8. Calendari i dies reals

- **Què cal per començar amb evolució:** aquest encàrrec (mig dia), amb la F3 i la F5 en verd sobre `twins-v3`, i T en verd sobre el v4 (encàrrec 07). Els dos encàrrecs es poden fer el mateix dia.
- **Previsió del CTO:** si Albert aprova avui els encàrrecs 07 i 08, el primer dia real es manté al **dia 6** (7 dies reals del 6 al 13), amb B4 i B5 al davant.
  - Si la F3 o la F5 fallen sobre `twins-v3`, es comença igualment el dia 6 amb `v2-control`, i l'experiència s'activa amb la CTO29 quan passin, sense perdre cap dia.
  - Si T falla sobre el v4, el dia real es mou (decisió ja presa a l'encàrrec 07).

## 9. Lliurament

- Una PR contra `main` des d'una branca nova creada a partir de `main` (amb la PR 35 fusionada), amb decisions des de BUILDER74.
- VERIFICATION.md amb els resultats.
- Sense distribució pública.
