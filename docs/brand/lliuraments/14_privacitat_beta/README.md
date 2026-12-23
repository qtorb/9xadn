# 9xADN · Lliurament 14 · Privacitat de la beta amb compte

23/12/2026 · Versió 0.2 · Claude (marca, UX i UI) per a l'Albert i **per al CTO** · Estat: **proposat**

Per a l'alta oberta amb compte, amb objectiu el Dl 28/12, 50 places i només repositoris públics de GitHub ([doc 33, PR 157](https://github.com/qtorb/9xadn/pull/157)). La beta al navegador, sense compte, té el seu propi text de privacitat ([PR 170](https://github.com/qtorb/9xadn/pull/170)).

- Avís, en mòbil: [català](avis.html), [castellà](avis_es.html), [anglès](avis_en.html)
- Política: [català](politica_beta.md), [castellà](politica_beta_es.md), [anglès](beta_policy_en.md)
- [Correus de final](correus_final.md), en els tres idiomes

L'avaluació d'impacte que val és la del CTO: doc 35, a la [PR 145](https://github.com/qtorb/9xadn/pull/145). El [lliurament 12](../12_privacitat_pilot/README.md), del pilot, queda substituït. L'alta és al lliurament 15.

## 1. Què dona per fet el text

Segons el doc 33, la beta no s'obre sense aquestes peces. Si se n'obrís alguna sense, el text seria fals i s'hauria de canviar abans.

| El text diu | Peça |
|---|---|
| El baixes des de l'app, en un fitxer xifrat | B5 |
| Ho esborres des de l'app: 7 dies per aturar-ho i 30 com a màxim | B6 |
| Recuperes el compte en 7 dies, i ho pots aturar | B7 |
| Cada obertura s'anota i s'avisa | B8. Si no hi és, ningú obre cap registre, i la frase continua sent certa |
| No s'envia res a cap model, i l'app no mesura l'ús | B4, i E22 sense instal·lar |
| La beta al navegador existeix | 9xadn.com/beta en marxa |

## 2. Punts oberts

| Marca | Qui | Què falta |
|---|---|---|
| **B1** | Albert | Confirmar per a la beta les dates que va triar per al pilot: últim dia 28/2, baixada fins al 14/3 i cap còpia el 30/3 (MARCA47) |
| **B5** | CTO | Proveïdor de correu: OVHcloud si passa la prova; si no, Brevo |
| **B6** | Albert, al panell | Quina còpia automàtica d'OVHcloud té el servidor i on es desa |

**Per al CTO, una data:** el doc 33 diu que la primera entrada del registre de seguretat fa 90 dies el 4/4. Si s'obre el 28/12, els fa el **28/3**. Esborrar-les ha d'estar construït abans, perquè la política ho promet.

**I un avís:** el calendari del doc 31 envia el segon correu el 25/2, tres dies abans de l'últim dia. Proposo enviar-lo l'**11/3**, tres dies abans d'esborrar, i només a qui no ha baixat el fitxer. El 28/2 surt el de l'últim dia.

## 3. Termes

Els del [lliurament 12 §4](../12_privacitat_pilot/README.md#4-termes-que-han-de-coincidir-a-tot-arreu), amb aquests canvis: **la beta**, no «el pilot»; **persona** o **tu**, no «provador»; **repositoris públics de GitHub**, no «projectes» ni «fonts». No es diu «segur», «privat» ni «auditat».

## Tancament

- **Recomanació:** publicar aquests textos amb l'alta, quan no quedi cap marca.
- **Risc principal:** que s'obri sense alguna de les peces del §1.
- **Evidència que falta:** ningú de fora ha llegit l'avís. La prova amb 5 persones és per després d'obrir.
- **Decisió:** MARCA47.
