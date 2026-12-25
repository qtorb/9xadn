# Revisió de marca de la PR 240 (Avui construïda)

23/12/2026 · Marca (Claude) · Commit revisat: `199e32b`. Mirades les 14 captures del lliurament 20 i, a més, l'app d'aquell commit oberta amb Chromium a 360×640, 360×740, 390×844, 768×1024, 1024×768, 1440×900 (captures) i 1920×1080. Les lectures són les reals de rosmarops, rosmarops-web i masover; la font que falla és simulada.

**Veredicte: fidel a l'Empremta v0.2. No surt fins que es corregeixin tres coses, totes del mòbil petit.**

![A l'esquerra, B1 (amb el gruix de B2 ja corregit). Al mig, B2 tal com és. A la dreta, B2 amb la correcció](revisio_240.png)

## Bloqueja la sortida

| | Què passa | On | Correcció |
|---|---|---|---|
| B1 | Si una font falla i hi ha tres projectes, l'etiqueta «no l'he pogut llegir» surt de la pantalla i tapa el titular | 360×640 | Si `colloca` no troba lloc, ha de tornar `null` i sortir la vista en text. Ara l'última línia torna l'intent fallit. I a l'etiqueta, «sense llegir avui», que és més curt |
| B2 | L'empremta de la pregunta deixa de ser negra: el gruix mínim de 0,6 px omple el dibuix de turquesa, i la blanca es torna verda. Es perd l'únic senyal visual de «aquí hi ha la pregunta» | 360×640 | Treure el mínim: `stroke-width` = `p.pas * 0.3` (0.24 a l'ordinador), amb dos decimals i sense `Math.max(0.6, …)`. Provat: torna a ser negra, i a 390 px no es nota cap canvi |
| B3 | «L'avís ja és escrit. L'envies tu.» queda sota la barra de baix. És la frase que treu la por de prémer «Sí» (MARCA56) i ha d'anar sempre amb el botó | 360×640 | Per sota de 700 px d'alt, `#org-lloc` amb `min-height` 296 px i la frase de dalt en una línia, a 18 px. Aquesta mida no l'hem provada: comproveu que B1 no hi torna |

## Pot anar després

1. «Tot el que en sé» → «Tots els detalls». La interfície parla en tercera persona (MARCA28); la primera, només al que l'organisme explica que ha fet.
2. «PR obertes · 1» → «PR oberta · 1».
3. L'etiqueta es mesura per nombre de lletres i de vegades sobra blanc abans de la fletxa. Mesureu el text amb `getComputedTextLength`.
4. Amb un sol projecte al mòbil queda un buit gran entre l'etiqueta i el titular: baixeu el dibuix o feu-lo créixer.
5. «Compte» queda 4 px més endins que la resta del marge dret.
6. A la vista d'un projecte, a 360 px, «‹ Avui» toca la vora de l'empremta: 12 px d'aire.
7. L'anell puntejat de la font que falla surt tallat pels costats al mòbil.

## El que està bé i no s'ha de tocar

El dibuix, les etiquetes, el fons segons l'estat, el fosc, l'ordinador, la tauleta, la pausa, tornar enrere i el cursor. Les quatre diferències que declara el lliurament 20 són bones: «4+» és més honest que «4».

## Contrastos

La taula del lliurament 20 és correcta en el que mesura: cap text per sota de 4,5. No l'hem repetida sencera. No mesura el dibuix: la blanca sobre la taca fa 2,55 i la quieta, 2,24, per sota del 3 que es demana als gràfics. S'accepta perquè el nom i l'estat són sempre a l'etiqueta, i això obliga que l'etiqueta no falti mai.

## Què no s'ha comprovat

Cap telèfon real, cap Safari, cap lector de pantalla i cap persona.

---

# Segona revisió: Gràfic i Fitxes

23/12/2026, 17:27 · Commit revisat: `d4dde59`. **Sí: marca no hi veu res que n'impedeixi la sortida.** Aquest sí no autoritza a publicar; falten la revisió de seguretat del CTO i l'etiqueta que posa l'Albert.

Comprovat amb Chromium: 140 pantalles (7 estats, 10 mides de 320 a 1920 px, els dos modes) sense text fora de la pantalla, sense textos que es tapin i sense errors; i el recorregut sencer a 360, 390 i 1440 px. B1, B2 i B3 estan corregits en Gràfic.

Per a la versió següent, per ordre:

1. En Fitxes, a 360×640 i 375×667, «L'avís ja és escrit. L'envies tu.» queda sota la barra fins que es desplaça la pantalla. Que vagi damunt dels botons.
2. Quan el dibuix no hi cap (320 px, o 360 px amb una font que falla), «Gràfic» no fa res en tocar-lo. S'ha d'amagar el commutador.
3. A l'ordinador amb dues troballes, la primera fitxa negra s'estira i queda mig buida.
4. Els punts 3 a 7 de dalt.

Sense comprovar: cap telèfon real, cap Safari, cap lector de pantalla i cap persona.
