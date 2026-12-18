# Materials de prova · Especificació

18/12/2026 · Versió 0.1 · Pendent de revisió · Versió visual: [materials.html](materials.html)

Els materials són **estímuls de recerca neutres**, no proposta d’interfície (D13). Tots els exemples són ficticis i s’han de substituir per sortides reals abans de les sessions.

## 1. La targeta de troballa

Una targeta per troballa, idèntica per a totes les procedències.

| Camp | Regla |
|---|---|
| Codi | 3 lletres opaques (p. ex. `KTV`). La taula de correspondència la guarda la tercera persona |
| La teva curiositat | Literal de la sessió 1 |
| Troballa | Títol de l’article o entitat, tal com apareix a la font |
| En una frase | Màxim 25 paraules, extretes o parafrasejades de la primera frase de la font. Sense adjectius valoratius |
| Camí | De 2 a 5 passos, cadascun amb el nom de l’entitat i la relació (p. ex. «es troba a», «enllaçat des de») |
| Font | Wikipedia o Wikidata, amb l’enllaç, la llengua i la data de lectura |
| Veu | Impersonal. Mai «he trobat» ni «m’ha semblat», per no atribuir personalitat de manera desigual |

**Igualació entre procedències.** Mateixa longitud (±5 paraules), mateix nombre de passos quan sigui possible (si no, es registra la diferència), mateixa llengua de font i mateix format visual. La P4 (cerca) té un camí d’un sol pas: «resultat de cercar: *curiositat literal*».

**Filtre de seguretat.** Abans de codificar, una persona revisa totes les targetes només per contingut sensible o inadequat i ho registra. El mateix filtre s’aplica a les quatre procedències. Si se’n descarta una, es genera la següent de la mateixa procedència.

## 2. Procedències (E2)

| Codi | Com es genera | Qui | Registre obligatori |
|---|---|---|---|
| P1 · Motor | Nucli determinista des de l’entitat inicial, 12 passos, predisposició *Equilibrada*. Es pren l’entitat del pas amb puntuació més alta segons les regles del nucli | Codex | Versió del codi, llavor, entitats visitades, regles aplicades |
| P2 · Curació | Una persona, des de la mateixa entitat inicial, segueix enllaços de Wikipedia i Wikidata durant 20 minuts i tria la troballa que creu que més aportaria | Curador | Passos seguits, temps, motiu de la tria |
| P3 · Atzar | Passeig aleatori uniforme sobre el mateix graf, mateixa distància en passos que P1 | Codex | Llavor i entitats |
| P4 · Cerca | Primer resultat de Wikipedia per a la curiositat literal, en la llengua de la participant | Curador | Consulta exacta, data |

**Mapatge humà.** L’entitat inicial la tria el curador a partir de la curiositat literal. Es registra com a intervenció humana i no compta com a mèrit del motor a la validació T. Si Codex pot automatitzar-lo, es prova a part.

## 3. Ordre contrabalançat (quadrat llatí 4×4)

| Participant | 1a | 2a | 3a | 4a |
|---|---|---|---|---|
| P01, P05 | P1 | P2 | P4 | P3 |
| P02, P06 | P2 | P3 | P1 | P4 |
| P03, P07 | P3 | P4 | P2 | P1 |
| P04, P08 | P4 | P1 | P3 | P2 |

L’ordre s’aplica tant al lliurament durant la setmana com a la disposició inicial sobre la taula a la sessió 2.

## 4. Experiment de divergència (E3)

**Configuració.** Mateixa entitat inicial, mateixes fonts, 12 passos, mateix pressupost de consultes.

| Execució | Predisposició | Llavor |
|---|---|---|
| A1 | Aprofundir: prioritza relacions directes i entitats properes al tema inicial | s1 |
| B1 | Desviar-se: prioritza salts a àmbits llunyans dins del graf autoritzat | s1 |
| A2 | Aprofundir | s2 |
| B2 | Desviar-se | s2 |

Codex ha de mapar «Aprofundir» i «Desviar-se» als trets existents del nucli i documentar-ho. Si no hi ha trets equivalents, s’ha de dir abans de generar res.

**Mesures tècniques (validació T).**

- Solapament d’entitats (Jaccard) entre A1–B1 i A2–B2 (predisposició diferent), comparat amb A1–A2 i B1–B2 (mateixa predisposició, llavor diferent).
- Evolució del solapament pas a pas: la divergència creix, s’estabilitza o es col·lapsa?
- Reproductibilitat: la mateixa configuració i la mateixa llavor han de donar exactament el mateix recorregut.
- Distància mitjana a l’entitat inicial per pas.

**Material per a participants (validació V).** A1 i B1 dibuixats com a «Recorregut 1» i «Recorregut 2», amb l’ordre alternat entre participants. Mostren els noms de les entitats i els salts, sense puntuacions ni el nom de la predisposició.

## 5. Diari voluntari

Una línia per troballa rebuda: codi · data · *La vaig llegir? (sí/no)* · *Què en vaig fer? (res, la vaig obrir, la vaig guardar, la vaig explicar a algú, altres)* · *Hi vaig tornar després? (sí/no)*. Res més.

## 6. Material de prova per a l’observació

Per a qui no vulgui ensenyar el seu mòbil: una curiositat neutra preparada («els rellotges de sol») amb tres pàgines enciclopèdiques impreses, per observar com navega i com decideix si una cosa és fiable.
