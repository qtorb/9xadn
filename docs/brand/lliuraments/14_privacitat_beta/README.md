# 9xADN · Lliurament 14 · Privacitat de la beta amb compte

23/12/2026 · Versió 0.5 · Claude (marca, UX i UI) per a l'Albert i **per al CTO** · Estat: **proposat**

Per a l'alta oberta amb compte, amb objectiu el Dl 28/12, 50 places i només repositoris públics de GitHub ([doc 33, PR 157](https://github.com/qtorb/9xadn/pull/157)). La beta al navegador, sense compte, té el seu propi text de privacitat ([PR 170](https://github.com/qtorb/9xadn/pull/170)).

> **L'avís no surt a l'alta** (l'Albert, 23/12/2026 a les 16:27, segons el [CTO](https://github.com/qtorb/9xadn/pull/233)). Hi queda l'enllaç a la política. Els fitxers de l'avís es guarden només com a referència.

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
| Entres amb contrasenya i un codi al correu, i canvies la contrasenya amb un enllaç | Alta curta (branca `claude/alta-curta`, doc 53 del Builder). La política no diu res de l'app d'autenticació fins que hi hagi la pantalla |
| Cada obertura s'anota i s'avisa | B8. Si no hi és, ningú obre cap registre, i la frase continua sent certa |
| No s'envia res a cap model, i l'app no mesura l'ús | B4, i E22 sense instal·lar |
| La beta al navegador existeix | 9xadn.com/beta en marxa |

## 2. Punts oberts

**Les dates** (28/2, 14/2, 14/3 i 30/3) són la MARCA47, confirmada per l'Albert el 23/12 al projecte de l'Advisor, segons l'Advisor.

**La còpia d'OVHcloud.** No sabem quina té el servidor, i el text és cert amb totes dues. Segons la [guia d'OVHcloud](https://docs.ovhcloud.com/en/guides/bare-metal-cloud/virtual-private-servers/using-automated-backups-on-a-vps) (actualitzada el 16/12/2026):

| Opció | Què guarda | «Fins a uns 7 dies» perduts |
|---|---|---|
| Estàndard | Una de setmanal; la nova substitueix l'anterior | Cert |
| Prèmium | Una al dia, les 7 últimes | Cert: s'hi perd menys |

**«30 dies, còpies incloses».** Els terminis se sumen, perquè la còpia d'OVHcloud també guarda les nostres còpies xifrades: 7 dies d'espera, fins a 14 de còpia nostra i fins a 7 d'OVHcloud. El CTO en compta fins a 29 ([revisió de la PR 216](https://github.com/qtorb/9xadn/pull/216)), i baixarà les nostres de 14 a 10 dies.

El text només és cert si es compleix això, que porta el CTO:

1. **La còpia automàtica està activa.** Si no ho fos, una avaria ho podria perdre tot; el text ja ho diu.
2. **Cap instantània manual feta després que entri la primera persona passa de 30 dies.** Una d'anterior no porta dades de ningú.
3. **El 14/3 s'esborren a mà totes les còpies xifrades.** Si no, el 30/3 encara n'hi hauria.
4. **Les entrades de seguretat es treuen als 80 dies,** perquè amb les còpies no passin del que promet el text. Encara no és construït i ha de ser-hi abans del març.

**Quan publicar.** Ja es pot, sense esperar esborrar (B6) ni triar repositoris (B4): ho ha canviat el CTO el 23/12. L'alta sí que els espera.

El correu surt per OVHcloud (doc 33 §6). Si la prova real falla i es fa servir Brevo, s'ha d'afegir a «On són i qui hi intervé».

**Les tres xifres (GTM18) no hi són.** L'Albert va aprovar comptar altes, retorns del dia 7 i sís, i dir-ho a l'avís. El codi que les compta encara no hi és, i el doc 35 §4 no vol promeses que no hi siguin. Per això la política diu que l'app no mesura l'ús. **Abans de comptar res**, s'hi posa el text de [GTM 12 §4](../../../gtm/12_xifres_beta.md), una frase a l'avís, i es torna a avisar qui ja hagi entrat.

**Per al CTO:** el calendari del doc 31 envia el segon correu el 25/2, tres dies abans de l'últim dia. Proposo enviar-lo l'**11/3**, tres dies abans d'esborrar, i només a qui no ha baixat el fitxer. El 28/2 surt el de l'últim dia.

## 3. On es publica

| Idioma | Adreça |
|---|---|
| Català | `https://9xadn.com/ca/privacitat/beta/` |
| Castellà | `https://9xadn.com/es/privacidad/beta/` |
| Anglès | `https://9xadn.com/en/privacy/beta/` |

Són les que ja feia servir el GTM. La pàgina surt d'aquests fitxers amb `generar.py`. Encara no és publicada: les tres adreces donen 404.

**Pot sortir abans que s'obri l'alta**, perquè el doc 35 §4 la vol publicada abans de signar. Amb `POLITICA=1`, el generador només hi afegeix la política i un enllaç a la pàgina de privacitat general: la portada no canvia.

**A l'app:** l'alta enllaça aquestes adreces, i el camp `avis` porta la versió de la política vigent (ara, la 0.5).

**Per publicar-la** (ho fa el fil de la web de l'Advisor): generar `site/` amb `POLITICA=1`, copiar-la a `qtorb/9xadn-web` sense tocar-hi `beta/`, fusionar a `main` d'aquell repo i comprovar que les tres adreces donen 200.

## 4. Termes

Els del [lliurament 12 §4](../12_privacitat_pilot/README.md#4-termes-que-han-de-coincidir-a-tot-arreu), amb aquests canvis: **la beta**, no «el pilot»; **persona** o **tu**, no «provador»; **repositoris públics de GitHub**, no «projectes» ni «fonts». No es diu «segur», «privat» ni «auditat».

## Tancament

- **Recomanació:** mantenir la política publicada al dia amb l'alta.
- **Risc principal:** que s'obri sense alguna de les peces del §1.
- **Evidència que falta:** ningú de fora ha llegit la política, i sense avís pot ser que qui s'hi apunti no sàpiga que podem llegir el registre.
- **Decisió:** cap de pendent.
