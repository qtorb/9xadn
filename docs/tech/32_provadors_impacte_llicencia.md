# 32 · Beta oberta: CTO54–CTO59, avaluació d'impacte i llicència

23/12/2026 · CTO (Claude) · Versió 2, després del canvi de rumb d'Albert del 23/12 (08:12 UTC): «no fem pilot amb provadors. Obrim una BETA OBERTA el Dl 4/1. Substitueix V01-cal, el calendari del doc 31 i les CTO56 a CTO59 v2.» El literal sencer és a la fila BETA-4-1 del [registre](../brand/03_Registre_decisions.md). La versió 1, amb les opcions per a un pilot per invitació, és a l'historial de la [PR 145](https://github.com/qtorb/9xadn/pull/145).

## 0. En poques paraules

| Decisió | Estat |
|---|---|
| **CTO54**, punt 3 (auditoria externa) | **Canviada per Albert.** Ja no és condició per obrir. Es demana igualment i es fa amb la beta oberta |
| **CTO55 v2** · Com es llegeixen els repos | **Aprovada l'opció C per obrir:** només repos públics, amb un token nou. La GitHub App per a repos privats, després |
| **CTO56–CTO59 v2** | **Substituïdes** per la beta oberta |
| **CTO30.5 bis** · Avaluació d'impacte | **Proposada.** Continua sent condició i s'ha de refer per a la beta (§4) |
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
| CTO58 v2 · Dates | Obrir el 4/1, si els sis punts d'Albert són a punt el 3/1. 50 places i llista d'espera |
| CTO59 v2 · Invitació | Alta pública amb correu verificat, contrasenya, TOTP i tria de repos, amb límit i interruptor |

**La data de fi es manté: Dg 28/2** (V01-pilot-2). Albert la va triar per al pilot i el missatge de la beta no en diu res. La mantinc perquè la CTO30.2 només permet que 9xadn pugui llegir els registres si hi ha una data de final, i l'avís l'ha de portar (MARCA39). Per continuar després caldrà una decisió nova i preguntar-ho a cada persona.

## 4. CTO30.5 bis · Avaluació d'impacte (proposada)

**No és a la llista dels sis punts, però segueix sent una condició aprovada** (CTO30.5), i una alta pública la fa més necessària. No demana feina del Builder. Marca ja n'ha escrit una de bona per al pilot ([PR 149](https://github.com/qtorb/9xadn/pull/149)), i **tal com és no val per a la beta**:

| Què hi diu | Què ha canviat |
|---|---|
| L'auditoria externa és una mesura del risc R2 (algú entra al servidor), i sense ella no es pot signar | Ja no és abans d'obrir. S'ha de tornar a valorar amb la revisió interna, l'aïllament i el fet que tot el que es llegeix és públic |
| «És un pilot petit, per invitació» | 50 places obertes a qualsevol |
| Els provadors obren el fitxer baixat | La pàgina per obrir-lo (P2b) arriba després. L'avís ho ha de dir |
| Prova de l'avís amb 5 persones, del 4/1 al 10/1 | Queda després d'obrir |
| Procediment de bretxes, a l'E24 | L'E24 va després d'obrir, però l'obligació de les 72 hores comença el primer dia |
| Permís de GitHub que pot llegir codi privat (R8) | Desapareix: només repos públics. Baixa també el risc de secrets de feina |
| Fi el 14/3 i esborrat el 13/4 | 28/2 i 30/3 |

| Opció | Pros | Contres |
|---|---|---|
| **A · Marca la refà per a la beta, el CTO en revisa la part tècnica i la signes tu el 2–3/1, sense advocat** | Coherent amb la MARCA39. Cap cost i cap dia de retard si es comença ara | Ningú de fora comprova que compleixi, i la responsabilitat és teva |
| B · Obrir i signar-la després | Una cosa menys el 3/1 | Si és obligatòria, s'ha de fer **abans** de tractar les dades. Retira una condició aprovada |
| C · Un consultor extern | Mirada independent | No hi arriba el 4/1 |

**Recomanació: A.** El calendari: Marca, versió nova el 30/12; jo, la revisió tècnica amb el que hi hagi desplegat el 31/12; tu, la signatura després de l'assaig del 2/1.

**El que ho podria aturar.** Si, un cop feta la revisió de seguretat, el risc R2 continua sent alt, cal consultar l'AEPD abans d'obrir (art. 36 del RGPD), i pot trigar vuit setmanes o més. No ho espero, perquè només es llegeixen repos públics, però no ho puc prometre fins a veure la revisió.

**Tres coses petites que una alta pública sí que necessita**, i que proposo fer sense ampliar els sis punts:

1. **Majors d'edat.** La política ja ho diu. A l'alta hi cal una declaració: una casella, o una frase al costat del botó.
2. **Procediment de bretxes, en una pàgina,** abans del 2/1: a qui s'avisa, com es tanquen les altes i qui escriu a l'AEPD en 72 hores. L'esborrany ja és a [docs/ops/04](../ops/04_bretxes.md); l'E24 sencer continua després.
3. **La política no pot prometre res que no hi sigui el 4/1:** ni xifres d'ús, ni la pàgina per obrir el fitxer, ni la detecció de lectures directes.

## 5. CTO72 · Llicència (proposada)

**Què decideix i què no.** La beta és un servei al nostre servidor. **Obrir el 4/1 no depèn de la llicència.** Cal decidir-la ara per dues coses: la MARCA22 ja diu «codi obert», i a Hacker News, el mateix 4/1 que s'obre, és una pregunta segura.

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

La resta d'aquest document ja la va decidir el 23/12.
