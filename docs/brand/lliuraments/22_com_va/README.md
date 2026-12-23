# 9xADN · Lliurament 22 · «Com va», direcció

23/12/2026 · Marca (Claude) per a l'Albert · Estat: **proposada** (MARCA57). No toca `web/` ni publica res.

Respon la pregunta de l'Albert: com sabem si l'organisme ha crescut i si compleix. Parteix de l'esbós de l'Advisor (lliurament 21, PR 244) i de les dades de `com_va` (doc 56 del Builder).

**Per veure-ho:** [llenç, pàgina «Com va»](https://claude.ai/artifact/DYXMP8QvjYBTdDhhuLK3sq) (privat de l'Albert) o [pantalles/](pantalles/).

![Mòbil: primer dia amb dades reals, més endavant i sense troballes](mobil.png)
![Ordinador: primer dia amb dades reals i més endavant](ordinador.png)

Només el primer dia porta dades reals. Les pantalles amb la franja ambre tenen dades inventades: serveixen per dissenyar i no van a l'app.

## Què es pot respondre avui

| Pregunta | Resposta honesta | A la pantalla |
|---|---|---|
| Serveix? | Quantes troballes ha fet i quantes ja no hi són | Títol i dibuix |
| Avisa a temps? | Dies entre la fallada d'una comprovació i l'avís | Sí |
| Ha après de tu? | Les teves respostes, i si ja han canviat l'ordre en què mira | «T'escolta?» |
| S'ha expandit? | Projectes llegits dels triats. No en pot afegir cap sense tu | «Què ha llegit?» |
| Compleix els objectius? | No se sap: no n'hi ha cap de definit | No hi surt |
| S'ha replicat? | No. Aquesta capacitat no existeix | No hi surt |

«Créixer» no té cap mesura que valgui la pena. Més lectures o més dies no volen dir que vagi millor: per això el títol parla de troballes, i les lectures van a baix de tot.

## Les dues decisions

**1. Sense el dibuix d'una línia per dia.** Hi ha dibuix, però d'una altra cosa.

- A Avui una línia és un canvi. Aquí seria un dia: el mateix signe diria dues coses.
- Una figura que es fa gran cada dia premia el pas del temps, i en pausa semblaria que l'organisme es queda petit. És la mecànica de joc que la D02 i la MARCA27 eviten, encara que surti d'un registre.
- **El que hi va:** una forma per troballa, amb el contorn de l'organisme. Negra, encara hi és. Turquesa, ja no hi és. Només contorn, no es pot comprovar. L'espai és sempre el mateix: amb més troballes, formes més petites. El dibuix no creix mai, canvia de color.

**2. Pestanya pròpia, la tercera:** Avui, Agenda, Com va. Avui diu què cal decidir, Agenda què ha mirat i Com va si serveix. A Compte hi viuen les dades i la sessió, i ningú no hi buscaria la resposta. El cost és una pestanya gairebé buida el primer dia, i per això el títol ja respon alguna cosa des d'aquell dia.

## Regles

- **Títol:** una troballa, «1 troballa, encara hi és» o «1 troballa, ja no hi és»; més, «5 troballes, 2 ja no hi són»; cap, «Tot llegit, 0 troballes» si s'han llegit tots els projectes, i si no «2 de 3 projectes llegits, 0 troballes».
- **Color:** `resoltes` en turquesa; `comprovables − resoltes` en negre; `total − comprovables` amb contorn. Sota el dibuix, la llegenda amb xifres; les categories a zero no surten. El color no va mai sol.
- **Més de 40 troballes:** es dibuixen les 40 últimes i es diu «les 40 últimes». Per fer-ho cal saber l'estat de cadascuna, i `com_va` només dona recomptes: fins que hi sigui, es treu el dibuix i queda la llegenda.
- **«No diu qui ho ha arreglat»** surt sempre que n'hi hagi alguna que ja no hi és.
- **Paraules d'Avui:** «canvis» són commits i «comprovacions» són execucions. A l'esbós, «174 canvis» ho sumava tot i no quadrava amb Avui. No es dona cap total.
- **«Avisa a temps?»** compta només comprovacions. Fins a tres casos, els dies un per un; més, «Entre 1 i 4 dies». `ja_hi_eren` i `no_se_sap` es diuen a sota. Sense cap cas, «Encara no se sap».
- **«T'escolta?»** Només el «Sí» i el «No m'ho tornis a dir» canvien l'ordre en què mira. El «No» no el canvia (`PrefLater: 0` a `projectes/rules.go`), i per això el text parla només del «Sí». «L'ordre en què mira ja ha canviat» surt només si hi ha `criteri`.
- **Recomptes, mai percentatges**, amb menys de 20 respostes (GTM2). Tercera persona (MARCA28).
- **Dies sense lectura:** «11 dies de 12 amb lectura», sense marcar-los ni dir-ne ratxa.
- **En pausa:** el fons gris d'Avui i «En pausa des del 23/12» en lloc de la primera frase. Les xifres es queden igual.
- **Fons:** sempre Boira. El turquesa a tota la pantalla vol dir que hi ha res per decidir, i aquí no es decideix res.

## Recomanació, risc i decisió

- **Recomanació:** construir-la així, després d'obrir.
- **Risc principal:** que «ja no hi és» es llegeixi com «ho ha arreglat l'organisme».
- **Evidència que falta:** cap persona l'ha vista. Prova: ensenyar el primer dia a cinc persones i preguntar «serveix, aquest organisme?» i «qui ho ha arreglat?». Més de tres projectes, la pausa i el mode fosc estan descrits, no dibuixats.
- **Decisió per a l'Albert:** aprovar la MARCA57. Si vol que «complir» tingui resposta, cal definir abans un objectiu per projecte (proposta 57 del Builder).

Es genera amb `node com_va.js`.
