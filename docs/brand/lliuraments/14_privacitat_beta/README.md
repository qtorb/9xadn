# 9xADN · Lliurament 14 · Privacitat de la beta amb compte

23/12/2026 · Versió 0.3 · Claude (marca, UX i UI) per a l'Albert i **per al CTO** · Estat: **proposat**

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

| Marca | Qui | Què falta | Quan se sàpiga |
|---|---|---|---|
| **B1** | Albert | Confirmar per a la beta el 28/2, el 14/2, el 14/3 i el 30/3 (MARCA47) | `python3 tanca.py dates` |
| **B6** | Albert, al panell | Quina còpia automàtica d'OVHcloud té el servidor. En depenen «30 dies, còpies incloses» i «fins a uns 7 dies» | `python3 tanca.py copia` |

El correu surt per OVHcloud (doc 33 §6). Si la prova real falla i es fa servir Brevo, s'ha d'afegir a «On són i qui hi intervé».

**Les tres xifres (GTM18) no hi són.** L'Albert va aprovar comptar altes, retorns del dia 7 i sís, i dir-ho a l'avís. El codi que les compta encara no hi és, i el doc 35 §4 no vol promeses que no hi siguin. Per això la política diu que l'app no mesura l'ús. **Abans de comptar res**, s'hi posa el text de [GTM 12 §4](../../../gtm/12_xifres_beta.md), una frase a l'avís, i es torna a avisar qui ja hagi entrat.

**Per al CTO, una data:** el doc 33 diu que la primera entrada del registre de seguretat fa 90 dies el 4/4. Si s'obre el 28/12, els fa el **28/3**. Esborrar-les ha d'estar construït abans, perquè la política ho promet.

**I un avís:** el calendari del doc 31 envia el segon correu el 25/2, tres dies abans de l'últim dia. Proposo enviar-lo l'**11/3**, tres dies abans d'esborrar, i només a qui no ha baixat el fitxer. El 28/2 surt el de l'últim dia.

## 3. On es publica

| Idioma | Adreça |
|---|---|
| Català | `https://9xadn.com/ca/privacitat/beta/` |
| Castellà | `https://9xadn.com/es/privacidad/beta/` |
| Anglès | `https://9xadn.com/en/privacy/beta/` |

Són les que ja feia servir el GTM. La pàgina surt d'aquests fitxers amb `generar.py`, i falla si hi queda cap marca. Encara no és publicada.

**Pot sortir abans que s'obri l'alta**, perquè el doc 35 §4 la vol publicada abans de signar. Amb `POLITICA=1`, el generador només hi afegeix la política i un enllaç a la pàgina de privacitat general: la portada no canvia.

**A l'app** (`web/xen/beta.js`) queden tres coses, per a qui porta B3: posar aquestes adreces a `FORA.politica`, posar les de la beta al navegador a `FORA.navegador`, i treure les marques `m` de les dates de l'avís.

## 4. Termes

Els del [lliurament 12 §4](../12_privacitat_pilot/README.md#4-termes-que-han-de-coincidir-a-tot-arreu), amb aquests canvis: **la beta**, no «el pilot»; **persona** o **tu**, no «provador»; **repositoris públics de GitHub**, no «projectes» ni «fonts». No es diu «segur», «privat» ni «auditat».

## Tancament

- **Recomanació:** publicar aquests textos amb l'alta, quan no quedi cap marca.
- **Risc principal:** que s'obri sense alguna de les peces del §1.
- **Evidència que falta:** ningú de fora ha llegit l'avís. La prova amb 5 persones és per després d'obrir.
- **Decisió:** MARCA47.
