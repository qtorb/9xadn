# 32 · Provadors, avaluació d'impacte i llicència: CTO55–CTO59 v2, CTO30.5 bis i CTO72

23/12/2026 · CTO (Claude) · Estat: **proposta**. Res d'aquest document queda aprovat fins que Albert ho digui, i fusionar la PR no ho aprova. Encàrrec d'Albert (23/12/2026): «Torna'm a proposar abans del 4/1 les CTO55 a CTO59, l'avaluació d'impacte i la llicència, amb una recomanació a cada una.»

Substitueix les CTO55–CTO59 de la versió 1 del [doc 25](25_pla_v0.1_provadors.md), ajornades al §8.3. Dates segons el calendari d'Albert del 23/12: validació del 30/12 al 12/1, veredicte el Dc 13/1 i primer provador el Dl 18/1, «només si el veredicte és bo i l'auditoria externa està feta».

## 0. En poques paraules

| Decisió | Recomanació | Per a quan |
|---|---|---|
| **CTO55 v2** · Punt de partida del provador | El provador connecta 2 o 3 repos seus amb una **GitHub App de només lectura**. No ens dona mai cap token | Com més aviat millor: és feina del Builder que avui no és a l'encàrrec |
| **CTO56 v2** · Regles i porta de qualitat | Les mateixes regles i detectors que passin la validació, sense canvis, i una comprovació dels repos abans de convidar | 4/1 |
| **CTO57 v2** · Mètrica | Per provador, 14 dies: ≥ 2 accions, ≤ 30 % de soroll i ≥ 8 dies oberts. Pilot bo: ≥ 6 de 10 | 4/1 |
| **CTO58 v2** · Dates | 3 provadors el 18/1 i fins a 10 l'1/2. Si el Dv 15/1 falta una condició, tot es mou una setmana sense tornar-ho a decidir; només l'escrit de l'auditor pot arribar fins al 18/1, abans d'obrir. Fi del pilot: **Dg 28/2** | 4/1 |
| **CTO59 v2** · Invitació | Codi d'un sol ús que envia `xen-id`. MailerLite només fa la crida del 18/1 i no veu cap codi | Com més aviat millor: també és feina del Builder |
| **CTO30.5 bis** · Avaluació d'impacte | L'escric jo, la signes tu, sense advocat. Esborrany el Dv 8/1 i signatura abans de convidar ningú | 4/1 |
| **CTO72** · Llicència | Codi amb **AGPL-3.0**, documents amb CC BY 4.0. Es decideix ara; el repo no s'obre fins després de l'auditoria i de la D07 | 4/1 (Hacker News) |

**El que ha canviat des de la versió 1:** els provadors ja no exploren Wikidata sinó els seus projectes (MARCA22, MARCA23); són 10 i no 30–50; 9xadn pot llegir el seu registre durant el pilot (CTO30.2), i no hi ha revisió d'advocat (MARCA39).

**Dos forats que he trobat.** L'ordre del pilot (punt 7 del missatge d'Albert) no inclou ni com el provador connecta el seu GitHub ni com es dona d'alta. Avui `xen-id alta` s'executa al servidor i hi ensenya el TOTP i els 10 codis (BUILDER205): qui administra veuria els secrets d'un altre. Sense aquestes dues peces no hi ha primer provador, encara que la resta sigui a punt.

## 1. CTO55 v2 · Com connecta el provador els seus projectes

La versió 1 (triar un tema de Wikidata) ja no serveix. La pregunta ara és amb quina credencial llegim repos que no són d'Albert.

| Opció | Pros | Contres |
|---|---|---|
| **A · GitHub App pròpia, de només lectura.** El provador la instal·la i hi marca els repos | El provador tria els repos i la treu des de GitHub quan vol. Els tokens d'instal·lació caduquen en 1 hora. GitHub la recomana per actuar en nom d'altres i per a integracions duradores ([font](https://docs.github.com/en/apps/creating-github-apps/about-creating-github-apps/deciding-when-to-build-a-github-app)) | Feina nova del Builder. La clau privada de l'App obre els repos de **tots** els provadors: ha de ser una credencial xifrada, entrar a l'auditoria i tenir un procediment de canvi |
| B · Cada provador crea un token *fine-grained* | Reaprofita el codi de la CTO51 | Cal una manera segura de fer-nos-el arribar. Cada token val per a un sol propietari i no cobreix bé els repos on només s'és col·laborador ([font](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)). El provador ha de triar bé cada permís |
| C · Només repos públics, sense credencial | Gairebé cap risc de dades | Deixa fora els projectes privats i les alertes de dependències. Límit de peticions baix |

**Recomanació: A.** Condicions:

1. Permisos de lectura per a la llista de la CTO51 i cap més. `Contents` permet llegir tot el codi, i l'avís ho ha de dir. L'adaptador només demana les rutes de la seva llista.
2. **De 2 a 3 repos per provador.** En mode llista, un repo pot gastar fins a unes 11 peticions (sis lectures i fins a cinc commits, doc 26 §1.5). Amb un pressupost de 40, tres hi caben sempre i quatre no.
3. Cada `xen-motor` rep només el token d'una hora de la seva instal·lació, i mai la clau de l'App.
4. **Pla B:** si l'App no és a `main` el 12/1, el lot 1 es fa amb l'opció C i provadors que tinguin repos públics. No es passa a la B.

## 2. CTO56 v2 · Regles i porta de qualitat

Les regles v3 de la versió 1 (tipus de Wikidata, llengües, 2 troballes per cicle) queden sense objecte.

| Opció | Pros | Contres |
|---|---|---|
| **A · Les mateixes regles que passin la CTO62, congelades durant el pilot, i una porta per a cada provador** | El veredicte parla del mateix que rep el provador. Els resultats es poden comparar | Si un detector fa soroll amb altres projectes, no s'arregla fins al final |
| B · Ajustar detectors i llindars per a cada provador | Menys soroll per persona | Trenca la comparació, i per ajustar-los caldria mirar el registre (MARCA40) |
| C · Convidar sense comprovar els repos | Més ràpid | Repos quiets donen «avui no hi ha res» cada dia. Al Xen #1, amb dos repos quiets, no li havia sortit cap proposta fins al 22/12 |

**Recomanació: A.** Les portes:

- **Porta del pilot:** el 13/1 el resultat és «validat» tal com diu la CTO62. És el que entenc per «veredicte bo». Amb «no demostrat» no entra ningú.
- **Porta del provador, abans del codi:** 2 o 3 repos seus, amb commits en els últims 30 dies i almenys un amb PR, issues o CI. Ho confirma ell a la resposta de la invitació; nosaltres no obrim res.
- **Mode:** agenda pròpia per a tothom.
- **Sortida d'emergència:** si un detector dona troballes falses (no avorrides, falses), es treu per a tothom i es registra.

## 3. CTO57 v2 · Com es mesura

| Opció | Pros | Contres |
|---|---|---|
| **A · Els mateixos senyals que la CTO62, amb llindars per a 14 dies** | Ja estan construïts: acció, soroll i dies oberts. Comparable amb el Xen #1 | Els llindars són criteri meu, no una mesura |
| B · La mètrica de la versió 1 (dies valorats i troballes guardades) | Ja estava escrita | «Guardar» i «Segueix» no existeixen a l'app d'ara |
| C · Només conversa amb cada provador | Molt ric amb 10 persones | No permet dir si ha funcionat |

**Recomanació: A, amb una conversa curta de C al final.**

- **Li ha servit a un provador** si en els seus primers 14 dies té ≥ 2 accions, ≤ 30 % de soroll i ≥ 8 dies oberts sense recordatori.
- **El pilot ha anat bé** si li ha servit a ≥ 6 de 10. Amb menys de 10 provadors, no es declara cap resultat: es publiquen els recomptes i prou.
- **Falla del motor:** si un Xen dona troballes en menys de 4 dies dels 14, es compta a part, com a falla nostra (D12).
- **Són menys exigents que la CTO62** (5 accions en 7 dies) a propòsit: el provador té menys repos i no ha construït el producte.
- **Privacitat:** ho calcula el servidor i només en surten recomptes. Amb pocs provadors un agregat assenyala una persona. Per això no es mira cap xifra fins que **cinc** hagin acabat els 14 dies, i no es publica cap percentatge (MARCA12). L'avís ho ha de dir.

## 4. CTO58 v2 · Data del primer provador i fi del pilot

L'auditoria ja és obligatòria (CTO54), i el proveïdor i l'abast es decideixen a part. Aquí només es decideix què passa amb les dates.

**El que veig difícil.** Si res no es desplega fins al 13/1, entre el veredicte i el 18/1 queden tres dies feiners per desplegar, auditar el que hi ha en marxa, corregir i tornar a provar. **No és realista començar l'auditoria el 13/1.** El 18/1 només aguanta si l'auditor comença la setmana del 4/1 amb el codi i un entorn de prova fora del VPS, i si no surt res greu.

| Opció | Primer provador | Pros | Contres |
|---|---|---|---|
| **A · Dl 18/1 amb una regla fixa per moure'l** | 18/1, 25/1 o 1/2 | Manté el teu objectiu sense retallar l'auditoria. No cal tornar-ho a decidir | La data no és ferma fins al Dv 15/1, o fins al mateix 18/1 si només falta l'escrit |
| B · Fixar ja el Dl 1/2 | 1/2 | Marge real per corregir | Perd dues setmanes si tot va bé |
| C · Entrar el 18/1 i auditar després | 18/1 | Data segura | Contradiu la CTO54 i el teu punt 7. Descartada |

**Recomanació: A.** La regla:

1. **Dv 15/1, 18:00:** hi ha d'haver l'escrit de l'auditor que diu que no queda oberta cap troballa alta o crítica, l'avaluació d'impacte signada i totes les condicions de la MARCA39. Si en falta una, el primer provador passa al dilluns següent, i es torna a mirar cada divendres. **Única excepció:** si només falta l'escrit de l'auditor i no hi ha cap troballa alta o crítica coneguda oberta, s'espera fins al mateix dilluns. Cap codi no s'envia abans de tenir-lo.
2. **Lot 1:** 3 provadors. **Lot 2:** fins a 10 en total, dues setmanes després (1/2), si no hi ha hagut cap incident de seguretat ni de dades.
3. **Fi del pilot: Dg 28/2.** El lot 2 acaba els 14 dies el 14/2, i en queden dos de marge. L'esborrat acaba com a molt tard el Dt 30/3. Si el lot 1 es mou, la data es mou igual, i l'avís porta la data definitiva abans que entri ningú.

Havies deixat la data de fi per a després del 13/1. Te la proposo ara perquè l'avís, la política i l'avaluació d'impacte la necessiten; la pots confirmar el mateix 13/1.

## 5. CTO59 v2 · Com es convida

| Opció | Pros | Contres |
|---|---|---|
| **A · `xen-id invita` crea el codi i l'envia per correu. MailerLite només fa la crida** | Cap codi en mans d'un tercer. El TOTP i els 10 codis només els veu el provador | Feina nova: l'ordre, i una pantalla d'alta que només s'obre amb un codi |
| B · Importar els codis a MailerLite (versió 1) | Serveix per a molta gent | Codis d'accés en un tercer, i exportar i importar llistes per a 10 persones |
| C · Alta a mà al servidor amb `xen-id alta` | Ja existeix | Qui administra veu el TOTP i els codis de l'altre. Descartada |

**Recomanació: A.**

1. **Lot 1:** persones que tries i a qui escrius tu. No surten de la llista.
2. **Lot 2:** la crida del correu de novetats del 18/1 (GTM14). Només arriba a qui va marcar la casella de novetats (GTM10), i qui hi vol entrar respon. Qui només va demanar l'avís de llançament no la rep.
3. Tries entre les respostes. El codi caduca en 14 dies, val per a un sol ús i per a aquell correu, i el servidor només en desa el hash.
4. L'avís (MARCA39) es llegeix abans de crear el compte. No s'obre cap alta pública.

Si l'auditoria mou el lot 1, GTM ha de decidir si la crida del 18/1 surt igualment.

## 6. CTO30.5 bis · Avaluació d'impacte

Ja vas aprovar que cal abans del primer provador (CTO30.5). El que falta és qui la fa, què hi entra i què la bloqueja.

**És obligatòria?** No ho puc afirmar. El criteri habitual és que ho és quan es compleixen dos o més criteris de les llistes de les autoritats ([resum d'una consultora](https://summumconsultoria.es/blog/2026-06-01-eipd-evaluacion-impacto); no he pogut obrir la [llista de l'AEPD](https://www.aepd.es/documento/listas-dpia-es-35-4.pdf)). Amb 10 persones no hi ha gran escala, però la tecnologia és nova i el registre pot revelar dades sensibles. Fer-la costa poc i ordena les condicions del pilot. La reforma europea que canviaria aquestes regles no era vigent a primers de novembre ([font](https://www.themio.ai/en/blog/gdpr-digital-omnibus-council-position-sme-2026)); no he trobat res de posterior.

| Opció | Pros | Contres |
|---|---|---|
| **A · L'escriu el CTO, la revisa Marca contra la política i la signes tu com a responsable** | Coherent amb la MARCA39. Cap cost. A punt el 8/1 | Ningú de fora comprova que compleixi, i la responsabilitat és teva |
| B · L'encarregues a un consultor de protecció de dades | Una mirada externa amb experiència | Cost i setmanes, amb festes pel mig |
| C · No fer-la, i escriure per què | Estalvia un dia | Retira una condició aprovada. Si n'hi hagués d'haver una, no tindríem res per ensenyar |

**Recomanació: A.** Si en surt un risc alt que no sabem reduir, el pilot s'atura i cal consultar l'autoritat (art. 36 del RGPD), que pot trigar vuit setmanes o més. Jo no faig d'advocat: ho dic perquè pesi en la tria entre A i B.

**Riscos que ja veig:**

| Risc | Com es redueix | Estat |
|---|---|---|
| 9xadn pot llegir el registre | MARCA40: només a petició o per avaria, anotat i avisat. Contra qui té `root` és un procediment, no una barrera | Per construir |
| La clau de la GitHub App dona accés als repos de tothom | Credencial xifrada, canvi de clau provat, auditoria (§1) | Per construir |
| Dades de tercers als títols d'issues i PR, i a codi que l'adaptador llegeix i no desa | El registre no guarda cossos, comentaris, codi ni autors (CTO65). L'avís demana no connectar repos amb dades de clients | Fet en part |
| Les còpies duren més del que prometem (60 dies al portàtil contra 30) | Els Xens dels provadors no entren a la còpia del portàtil, i es confirma la rotació d'OVHcloud | **Per decidir** |
| El model d'IA envia evidència a un proveïdor | Durant el pilot, sense model (`cap`), com a la validació (CTO68) | **Per decidir** |
| Una bretxa | Procediment de 72 hores (E24), auditoria | Per construir |

**Aprovar aquesta decisió en tanca tres que la política té com a [PENDENT]:**

1. Els Xens dels provadors **no** van a la còpia del teu portàtil. **El preu:** si falla el disc del VPS, un provador pot perdre fins a 7 dies de registre, perquè la còpia estàndard d'OVHcloud és una de setmanal que substitueix l'anterior (dada de l'encàrrec del pilot, [PR 150](https://github.com/qtorb/9xadn/pull/150); falta confirmar al panell quina opció té el VPS). L'avís ho ha de dir i recomanar d'exportar el Xen de tant en tant.
2. Durant el pilot, els provadors **no** tenen model extern.
3. El compte s'esborra **amb** el Xen, en 30 dies com a màxim. Marca ja ho proposava.

**Dates:** esborrany el Dv 8/1; versió final quan el codi del pilot sigui a `main` (12/1) i amb el resultat de l'auditoria; signatura abans del primer codi d'invitació.

## 7. CTO72 · Llicència

**Què decideix i què no.** El pilot és un servei al nostre servidor i no es reparteix cap programa. Per això la llicència no és el que deixa entrar els provadors. Cal ara per dues coses: la MARCA22 ja diu «codi obert», i a Hacker News (4/1) és una pregunta segura.

| Opció | Pros | Contres |
|---|---|---|
| **A · AGPL-3.0** | Codi obert de debò. Qui el modifiqui i l'ofereixi per xarxa ha d'oferir-ne el codi als seus usuaris (§13), i això frena un clon tancat. Com a titular, pots vendre'n a part una altra llicència i mantenir les tres modalitats | Algunes empreses no accepten AGPL. Per conservar la doble llicència, qui contribueixi ha de signar un acord |
| B · Apache-2.0 | La més fàcil d'adoptar. Inclou patents | Qualsevol pot fer-ne un servei tancat sense tornar res |
| C · FSL-1.1 (passa a Apache-2.0 al cap de 2 anys) | Prohibeix el servei competidor durant 2 anys ([text](https://fsl.software/)) | **No és codi obert**: contradiu la MARCA22, i a Hacker News es notaria |
| D · Cap llicència de moment | Totes les portes obertes | No es pot dir «codi obert». Ningú de fora hi pot contribuir ni reutilitzar res |

**Recomanació: A**, amb aquest detall:

- **Codi:** `AGPL-3.0-only`. **Documents públics i especificació del fitxer `.9x`:** CC BY 4.0, com les dades de Signals. Així qualsevol pot escriure un programa que obri el teu Xen, i «te'l pots endur» és més cert.
- **Titular:** Albert Garcia Pujadas.
- **La llicència no cedeix el nom.** «9xADN» i «Xen» van per la D07.
- **Contribucions de fora:** cap fins que hi hagi un acord de contribució.
- **Obrir el repo és un pas a part, i no es pot desfer.** Condicions: D07 decidida, auditoria tancada, i un repo nou i net, sense l'historial d'ara, després de passar-hi `gitleaks` i treure dades d'operació. No abans del primer provador.
- **Fins aleshores,** la frase certa és: «la llicència serà AGPL-3.0; el codi encara no és públic».

**Dependències:** les directes i les de Go que consten al repo són MIT, BSD o Apache-2.0, que es poden combinar amb l'AGPL-3.0. Falta l'inventari complet amb l'SBOM abans de publicar.

**Risc que no puc tancar:** bona part del codi l'ha escrit una IA, i no és clar fins on el protegeixen els drets d'autor. Si la protecció és feble, qualsevol llicència que obligui a tornar els canvis també ho és. No canvia la recomanació, però és un motiu per no basar el negoci només en la llicència.

## 8. Què ha de decidir Albert

```
Aprovo CTO55 v2 a CTO59 v2, CTO30.5 bis i CTO72 tal com són al doc 32.
```

O bé per punts. Les que més corren són la **CTO55** i la **CTO59**: són feina del Builder que ha de ser a `main` abans del 12/1.

**Si ho aproves, qui ha de fer què:** el CTO n'escriu els dos encàrrecs i l'esborrany de l'avaluació; el Builder fa la GitHub App, `xen-id invita` i l'alta amb codi; Marca fa les pantalles de connectar GitHub i de l'alta, i posa al dia l'avís i la política; GTM revisa la crida del 18/1.
