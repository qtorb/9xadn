# S34, segona part: proposta de disseny

23/12/2026. Resposta a l'alternativa del revisor (issue 167, comentari de les 14:54 UTC). No hi ha codi. Les xifres són de proves petites amb ext4 de veritat en un contenidor (nucli 6.18). No s'ha provat ni a la màquina virtual ni al VPS.

## Resum

Un volum propi per als comptes és millor que sobreescriure el disc principal. Però **omplir-lo de zeros no n'hi ha prou**: ext4 es guarda un 2 % de l'espai i no el dona a ningú, tampoc a root. En la prova, després d'omplir-lo del tot, hi quedaven 5.166 dels 5.500 rastres.

El que sí que els treu tots és **canviar de volum**: copiar els fitxers vius a un volum net i posar a zero tot el volum vell, sencer. En la prova, de 5.500 a 0 en 0,3 segons, amb les dades vives intactes i sense cap `fstrim`.

## Comptes i cua de correus

- Dues imatges iguals de 256 MiB al disc principal, A i B, escrites senceres amb zeros quan es creen. Una està en ús i l'altra és buida. Contenen `/var/lib/xen-id` i `/var/lib/xen-cua`.
- Després d'un esborrat: es paren xen-id, els correus i les còpies; es copien els fitxers vius a la imatge buida; es comprova la còpia; es canvia el muntatge; s'engeguen els serveis; i es posa a zero la imatge vella, inclòs el diari.
- Sempre hi ha una còpia sencera: la vella no es toca fins que la nova està comprovada i en marxa. Si es talla a mig fer, es continua amb la que hi havia.
- Les imatges ocupen sempre els mateixos blocs del disc principal (comprovat). No s'omple cap disc: són 512 MiB fixos.
- Cost: l'entrada als comptes s'atura uns segons per esborrat. El Xen #1 no s'atura, però Albert tampoc no hi pot entrar durant aquests segons.
- Aquestes imatges no s'han de muntar mai amb `discard` ni retallar amb `fstrim`.

## Places

Una imatge per plaça en lloc d'un volum compartit. Quan s'esborra un organisme, la seva plaça està parada i buida: es posa a zero la imatge sencera i es torna a formatar. No es toca cap altra plaça ni es deixa ningú sense espai, i el nom de carpeta que ara queda al diari també desapareix. En la prova, amb una imatge de 120 MiB: de 261 rastres a 0 en 0,2 segons.

- Cost: 50 places de 120 MiB són uns 6 GB, els mateixos que ara. Durant el canvi calen les dues coses alhora. **Cal saber l'espai lliure del VPS.**
- Si no hi cap, les imatges es poden crear només per a les places ocupades i per a cada alta nova.

## Moure els comptes que ja hi ha

1. Comprovar l'espai lliure i fer la còpia xifrada de sempre.
2. Parar xen-id, els correus, les còpies i la tasca d'esborrar.
3. Copiar-ho tot al volum nou i comparar cada fitxer, i passar `xen-id verifica` i el recompte de places.
4. Muntar-lo a la mateixa ruta. Les unitats i les ordres no canvien.
5. Engegar i provar una entrada. Fins aquí, tornar enrere és desmuntar.
6. Només llavors, sobreescriure els fitxers vells i esborrar-los.

xen-id no ha d'arrencar mai si el volum no està muntat: podria crear una base buida. Cal una condició a la unitat i una prova que ho demostri.

Les places es mouen d'una en una, amb l'organisme parat uns segons.

## Tornar enrere

- Abans del pas 6: es desmunta i no s'ha perdut res, si ningú no ha escrit al volum nou. Si algú hi ha entrat, val el punt següent.
- Després: es paren els serveis i es copien els fitxers **del volum nou** a la carpeta. No es torna mai a la base vella: hi faltarien els canvis d'aquelles hores i podrien reaparèixer comptes esborrats.
- Tornar enrere torna a deixar pàgines al disc principal, i caldria repetir la neteja única.

## Què queda sense cobrir

- **El que ja hagi quedat al disc principal abans del canvi:** pàgines velles i les còpies en clar que es feien abans de la primera part. El `fstrim` en treu la major part, però no garanteix 0. Proposo una sola passada supervisada: un fitxer de zeros d'una mida fixada per deixar sempre 2 GiB lliures o més, i esborrar-lo. Tampoc no arriba a 0 segur, pel mateix 2 % i pel que es deixa lliure.
- Com menys dies passin fins al canvi, menys n'hi haurà. Cap esborrat no venç abans del 30/12.
- El swap del VPS, si n'hi ha.
- El que és així per disseny: el registre de seguretat (90 dies), la llista de referències esborrades, les còpies xifrades (10 dies) i les del proveïdor.

Per això, el «0» del 15/1 es pot prometre per als comptes que s'esborrin després del canvi. Per a les restes anteriors només es pot dir que s'han netejat fins on es pot. Si el CTO vol 0 també per a aquestes, l'únic camí segur que hi veig és un servidor nou.

## Decisions per al CTO

1. Canviar de volum (recomanat) en lloc d'omplir-lo de zeros.
2. Acceptar una aturada d'uns segons de l'entrada per cada passada d'esborrat.
3. Una imatge per plaça, si l'espai lliure del VPS ho permet.
4. Quin «0» s'exigeix per a les restes anteriors al canvi.

Ordre: comptes i cua primer, que és on hi ha l'adreça; places després, en una PR a part.
