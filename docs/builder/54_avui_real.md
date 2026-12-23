# 54 · Avui ensenya el que l'organisme sap de debò

23/12/2026. Encàrrec d'Albert: «vull producte real, de l'organisme, sense fake».

## Què passava

S'ha fet el camí d'una persona nova amb el motor real i tres repositoris públics de debò:

- El primer cicle era una agenda i només llegia **un** dels tres repositoris. Els altres deien «el camí d'avui no hi ha arribat».
- Si cap detector saltava, la pantalla deia «Avui no hi ha res.» i res més.
- Una troballa sense resposta **desapareixia l'endemà**. L'endemà abans del cicle, la pantalla era buida.
- Les publicacions de GitHub Pages i les actualitzacions de Dependabot comptaven com a CI del projecte. A la beta del navegador ja es treien.

## Què canvia, només a les places de la beta

1. **El primer cicle és una llista** (`ModeList`): llegeix tots els repositoris triats. Del segon en endavant, agenda, com deia el doc 33 (B4, punt 8). És el que ja fa la beta del navegador.
2. **`vista.Options.Placa`** afegeix a la vista: `fitxes` (el que sap de cada projecte), `trets`, `ultima`, `arreglades`, i les troballes d'altres dies sense resposta, durant 7 dies. Si una lectura posterior demostra que ja no hi són, ho diu un cop. Si la lectura és incompleta, no diu que res s'hagi tancat.
3. **El títol d'una PR o d'un issue** entra a la vista en camps propis, i la pàgina l'escriu com a text. No entra a cap frase, enllaç ni acció. El nom d'un workflow només entra a una frase si és lletres, xifres, espais i `. _ - /`. Canvia la BUILDER219 per a les places.
4. **La pantalla** és provisional: el disseny el porta Marca, UX/UI.

## Xen #1

El codi és compartit, i el comportament no canvia: `Placa` només el posa `xen-motor` quan l'organisme surt de la carpeta d'una plaça, no amb `--xen`. Les proves anteriors de `vista` passen sense tocar-les, i `TestSensePlaca` comprova que una vista sense `Placa`, o a cegues, no porta res de nou. El primer cicle en llista i el filtre de Pages són a `cmd/xen-run/beta.go`, el camí de les places. No cal tornar a compilar els seus binaris.

## Peticions a GitHub

| Moment | Per plaça | 50 places |
|---|---|---|
| Naixement, 3 repositoris | 3 comprovacions + 30 lectures com a màxim = 33 | 1.650 |
| Cada dia, agenda | 3 comprovacions + 40 com a màxim = 43 | 2.150 |
| Tot dins de la mateixa hora | 76 | 3.800 |

El límit del testimoni és de 5.000 per hora. Els tres repositoris de la prova van gastar 30 peticions de lectura.

## Límits

- Una lectura agafa una pàgina de 30. En un repositori molt actiu, `activitat` només cobreix un dia o dos (`sencer: false` als altres).
- Del segon dia en endavant es mira un repositori al dia, i un problema pot trigar fins a tres dies a sortir. Llegir-los tots cada dia hi cabria (33 peticions), però canviaria l'agenda aprovada: queda per decidir.
