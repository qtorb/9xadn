# 44 · B5 (2 de 2): baixar l'organisme des de l'app

23/12/2026 · Builder · branca `claude/b5-navegador` (surt de `claude/b5-exporta`, PR 188).

Encàrrec: [doc 33, B5](../tech/33_encarrec_beta.md) i [doc 31, P2](../tech/31_encarrec_pilot.md), punt 3: el navegador xifra amb una frase que no surt de la pàgina. Les pantalles i els textos són del [lliurament 13 de Marca](../brand/lliuraments/13_pantalles_pilot/textos.md): C1, E1, E2 i E3.

## Què fa

1. **Capçalera:** «Compte» en lloc de «Surt» (MARCA43). «Surt» passa a la pantalla «El teu compte».
2. **«El teu compte» (C1):** només la fila que funciona, «Baixa el teu organisme», i «Surt». Les altres files arriben amb B6, B7 i B8.
3. **«Baixa el teu organisme» (E1):** dues vegades la frase, de 12 caràcters o més. L'app demana els blocs a `GET /api/xen/exporta`, els xifra al navegador amb `ninex.mjs` i desa el fitxer `9xadn-AAAA-MM-DD.9x`.
4. **«Comprova que tens el fitxer» (E2):** «Ja el tinc» i «Torna'l a baixar».
5. **La frase** no va a cap petició, no es desa enlloc i s'esborra dels camps tan bon punt s'ha fet servir o es surt de la pantalla.
6. **E2 no diu on s'obre el fitxer.** El text de Marca hi té un «[PENDENT: MARCA44]» i el doc 33 mana que la pantalla no digui que es pot obrir sense nosaltres. Hi diu només «Et caldrà la frase.»

## Decisions del Builder (pendents d'Albert)

- **BUILDER364. Tres textos que no són al lliurament 13.** Són propostes per a Marca, marcades al codi:
  - Límit de l'hora: «Ja l'has baixat 6 vegades en una hora. Torna-ho a provar d'aquí a N minuts.»
  - Sorteig cec (només el Xen #1): «Encara no es pot baixar. Es podrà quan s'acabi el sorteig.»
  - Plaça buida: «Encara no hi ha cap organisme per baixar.»
- **BUILDER365. `web/xen/ninex.mjs` és una còpia** de `adapter/ninex/web/ninex.mjs`, perquè l'app l'ha de servir des de la seva carpeta. Una prova falla si deixen de ser iguals byte per byte: continua havent-hi una sola implementació, la dels vectors.
- **BUILDER366. El fitxer xifrat es guarda en memòria fins a «Ja el tinc».** Així «Torna'l a baixar» no demana res al servidor, no gasta una de les 6 baixades de l'hora i no torna a demanar la frase. La frase no es guarda.
- **BUILDER367. L'app no reintenta una baixada refusada.** Cada petició compta contra les 6; si el motor està ocupat, es diu i la persona hi torna.
- **BUILDER368. `xen-local` amaga «Compte».** L'app del portàtil del Xen #1 no té compte ni ruta d'exportació; abans amagava «Surt».

## El que no és aquí i convé saber

- **El lliurament 13 diu que cada baixada envia un correu** al titular, perquè una sessió robada es noti. Ni el doc 31 ni el doc 33 ho encarreguen: la baixada s'anota al registre de seguretat i prou. No l'he afegit. És una decisió d'Albert.
- **La capçalera encara diu «El teu Xen».** El doc 33 (B7, MARCA45) mana que cap text visible digui «Xen»; ho deixo per a B7, que és on s'encarrega.
- **El navegador pot oferir de desar la frase** al seu gestor de contrasenyes. És cosa del navegador de la persona.
