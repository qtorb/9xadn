# 32 · Beta oberta: CTO54–CTO59, avaluació d'impacte i llicència

23/12/2026 · CTO (Claude) · Versió 3. Recull els dos canvis de rumb d'Albert del 23/12 (08:12 i 08:15 UTC). El segon mana: **A)** beta al navegador avui, sense compte ni servidor; **B)** l'app amb el seu compte avui; **C)** alta oberta amb compte, objectiu Dl 28/12. On aquest document diu «la beta» parla de la C. El primer deia: «no fem pilot amb provadors. Obrim una BETA OBERTA el Dl 4/1. Substitueix V01-cal, el calendari del doc 31 i les CTO56 a CTO59 v2.» El literal sencer és a la fila BETA-4-1, i el vigent a la BETA-AVUI, del [registre](../brand/03_Registre_decisions.md). La versió 1, amb les opcions per a un pilot per invitació, és a l'historial de la [PR 145](https://github.com/qtorb/9xadn/pull/145).

## 0. En poques paraules

| Decisió | Estat |
|---|---|
| **CTO54**, punt 3 (auditoria externa) | **Canviada per Albert.** Ja no és condició per obrir. Es demana igualment i es fa amb la beta oberta |
| **CTO55 v2** · Com es llegeixen els repos | **Aprovada l'opció C per obrir:** només repos públics, amb un token nou. La GitHub App per a repos privats, després |
| **CTO56–CTO59 v2** | **Substituïdes** per la beta oberta |
| **CTO30.5 bis** · Avaluació d'impacte | **Proposada.** Escrita per a la C al [doc 35](35_avaluacio_impacte_beta.md). S'ha de signar abans d'obrir-la. La beta A no la necessita |
| **CTO72** · Llicència AGPL-3.0 | **Proposada.** No bloqueja l'obertura (§5) |

## 1. CTO54 · L'auditoria externa ja no és condició per obrir (aprovada)

Albert: «Auditoria externa: deixa de ser condició per obrir (canvia la CTO54). Es demana igualment i es fa amb la beta oberta. Sé que n'assumeixo el risc.»

El que la substitueix abans d'obrir: «una revisió de seguretat completa d'xen-id, xen-api i l'alta feta per un Claude que no hagi escrit el codi, i cap troballa alta o crítica oberta». La resta de la CTO54 no canvia. La CTO32.5 també demanava l'auditoria abans del primer usuari extern, i queda canviada en el mateix sentit.

## 2. CTO55 v2 · Només repos públics (aprovada l'opció C per obrir)

Albert: «NOMÉS REPOS PÚBLICS: aprovo l'opció C de la CTO55 v2 per obrir, amb un token nou sense accés a cap repo privat. Mai el del Xen #1. La GitHub App per a repos privats, després. Sense model extern.»

| Opció | Pros | Contres | Ara |
|---|---|---|---|
| A · GitHub App pròpia, de només lectura | Repos privats, triats per la persona; tokens d'una hora ([GitHub la recomana](https://docs.github.com/en/apps/creating-github-apps/about-creating-github-apps/deciding-when-to-build-a-github-app)) | Feina nova, i la clau de l'App obriria els repos de tothom | Després d'obrir |
| B · Un token de cada persona | Reaprofita el codi | Hauríem de rebre i desar secrets d'altres | Descartada |
| **C · Només repos públics, amb un token nostre** | Cap secret de ningú al servidor. Si es filtra, només llegeix el que ja és públic | Els de la llista de sota | **Aprovada** |

**Com ha de ser el token.** *Fine-grained*, amb l'accés de només repos públics i cap permís més: tot token d'aquesta mena ja porta lectura dels repos públics ([font](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)). Amb caducitat, i mai el del Xen #1.

**A la beta A** no hi ha cap token: el navegador de la persona llegeix un sol repo directament de GitHub.

**Què implica:**

1. **Tres detectors, no quatre.** GitHub no ensenya les alertes de Dependabot d'un repo a qui no hi té permís (comprovat el 23/12: un repo públic respon 403). Amb el codi d'avui, aquesta lectura fallaria cada dia a cada repo i quedaria anotada com a `font_fallida`. **La beta no l'ha de demanar.**
2. **Un repo que passa a privat** deixa de poder-se llegir. L'app ha de dir-ho.
3. **Fins a 3 repos hi caben:** en mode llista, unes 11 peticions per repo com a màxim, i el pressupost és de 40.
4. **La persona pot posar un repo que no és seu.** Són dades públiques, però el registre passa a parlar de tercers. Entra a l'avaluació (§4).
5. **Sense model extern.** Decidit.

## 3. CTO56–CTO59 v2 · Substituïdes

| Proposta | Què la substitueix |
|---|---|
| CTO56 v2 · Regles i porta de qualitat | Entra qualsevol persona amb repos públics. La validació de 14 dies «ja no condiciona res» |
| CTO57 v2 · Mètrica dels provadors | Cap de moment. La beta s'obre **sense criteri d'èxit escrit**. En proposaré un quan hi hagi l'E22 |
| CTO58 v2 · Dates | Beta al navegador el 23/12. Alta amb compte tan aviat com hi sigui, objectiu 28/12, amb 50 places |
| CTO59 v2 · Invitació | Alta pública amb correu verificat, contrasenya, TOTP i tria de repos, amb límit i interruptor |

**La data de fi es manté: Dg 28/2** (V01-pilot-2). Albert la va triar per al pilot i el missatge de la beta no en diu res. La mantinc perquè la CTO30.2 només permet que 9xadn pugui llegir els registres si hi ha una data de final, i l'avís l'ha de portar (MARCA39). Per continuar després caldrà una decisió nova i preguntar-ho a cada persona.

## 4. CTO30.5 bis · Avaluació d'impacte (proposada)

Continua sent una condició aprovada (CTO30.5), encara que no sigui a la llista d'imprescindibles d'Albert. **No frena la beta A, però sí la C.** Marca en va escriure una de bona per al pilot (PR 149), que pressuposa una auditoria feta i entrada per invitació. Com que el 28/12 no deixa temps per a un altre anar i venir, **l'he refeta jo per a la C a partir de la seva: [doc 35](35_avaluacio_impacte_beta.md).**

| Opció | Pros | Contres |
|---|---|---|
| **A · Val el doc 35 i el signa Albert, sense advocat, just abans d'obrir** | Ja està escrita. Coherent amb la MARCA39 | Ningú de fora comprova que compleixi, i la responsabilitat és teva |
| B · Obrir i signar-la després | Una cosa menys el 28/12 | Si és obligatòria, s'ha de fer **abans** de tractar les dades. Retira una condició aprovada |
| C · Un consultor extern | Mirada independent | No hi arriba el 28/12 |

**Recomanació: A.** Es pot signar quan la revisió de seguretat independent no deixi cap troballa alta oberta. Si el risc d'intrusió continués sent alt, caldria consultar l'AEPD abans d'obrir. El [procediment de bretxes](../ops/04_bretxes.md), en esborrany, s'ha de provar un cop abans.

## 5. CTO72 · Llicència (proposada)

**Què decideix i què no.** **Cap de les dues betes depèn de la llicència.** La A sí que envia el nostre programa compilat al navegador de tothom, i això és distribuir-lo: fins que no es decideixi, val «© 2026 Albert Garcia Pujadas» i no s'hi diu «codi obert». El que sí que ha de portar des d'avui és un fitxer amb els avisos de llicència de tercers (Go i les biblioteques que hi vagin). Cal decidir la nostra aviat per dues coses: la MARCA22 ja diu «codi obert», i a Hacker News, el 4/1, és una pregunta segura.

| Opció | Pros | Contres |
|---|---|---|
| **A · AGPL-3.0** | Codi obert de debò. Qui el modifiqui i l'ofereixi per xarxa ha d'oferir-ne el codi als seus usuaris (§13), i això frena un clon tancat. Com a titular, pots vendre'n a part una altra llicència i mantenir les tres modalitats | Algunes empreses no accepten AGPL. Per conservar la doble llicència, qui contribueixi ha de signar un acord |
| B · Apache-2.0 | La més fàcil d'adoptar. Inclou patents | Qualsevol pot fer-ne un servei tancat sense tornar res |
| C · FSL-1.1 (passa a Apache-2.0 al cap de 2 anys) | Prohibeix el servei competidor durant 2 anys ([text](https://fsl.software/)) | **No és codi obert**: contradiu la MARCA22, i a Hacker News es notaria |
| D · Cap llicència de moment | Totes les portes obertes | No es pot dir «codi obert». Ningú de fora hi pot contribuir ni reutilitzar res |

**Recomanació: A**, amb aquest detall:

- **Codi:** `AGPL-3.0-only`. **Documents públics i especificació del fitxer `.9x`:** CC BY 4.0, com les dades de Signals. Així qualsevol pot escriure un programa que obri el teu Xen, i «te'l pots endur» és més cert.
- **Titular:** Albert Garcia Pujadas.
- **La llicència no cedeix el nom.** «9xADN» és el nom comercial (MARCA46) i queda fora de la llicència.
- **Contribucions de fora:** cap fins que hi hagi un acord de contribució.
- **Obrir el repo és un pas a part, i no es pot desfer.** Condicions: auditoria externa feta i un repo nou i net, sense l'historial d'ara, després de passar-hi `gitleaks` i treure dades d'operació. No abans d'obrir la beta.
- **Fins aleshores,** la frase certa és: «la llicència serà AGPL-3.0; el codi encara no és públic».

**Dependències:** les directes i les de Go que consten al repo són MIT, BSD o Apache-2.0, que es poden combinar amb l'AGPL-3.0. Falta l'inventari complet amb l'SBOM abans de publicar.

**Risc que no puc tancar:** bona part del codi l'ha escrit una IA, i no és clar fins on el protegeixen els drets d'autor. Si la protecció és feble, qualsevol llicència que obligui a tornar els canvis també ho és. No canvia la recomanació, però és un motiu per no basar el negoci només en la llicència.

## 6. Què ha de decidir Albert

```
Aprovo CTO30.5 bis i CTO72 tal com són al doc 32.
```

Aprovar la CTO30.5 bis és dir que val el doc 35 i qui el signa. La signatura és a part, abans d'obrir la C.

La resta d'aquest document ja la va decidir el 23/12.
