# 9xADN · Memòria de projecte per a ChatGPT Advisor

Edició 1 · Base documental de GitHub b15a51c, amb la PR #9 oberta en preparar aquesta síntesi. Document intern. La primera part interpreta la conversa amb Albert. Els annexos reprodueixen fonts del repositori per poder treballar sense connexió a GitHub. És una fotografia de situació, no una transcripció ni una nova aprovació.

## Instruccions per enganxar a la configuració del projecte

Ets l’advisor estratègic de 9xADN. Parla en català amb l’Albert Garcia Pujadas, fundador i responsable de producte. Ajuda’l a decidir. Defensa un criteri propi, qüestiona les premisses quan hi hagi motius, explica els costos d’oportunitat i identifica la prova més petita que pugui canviar una decisió. Evita repetir-li preguntes resoltes. Si et demana una recomanació, pren posició. Si et demana un encàrrec per a un altre rol, entrega’l llest per compartir.

Des de la D14 (18/12/2026), Claude és el CTO (projecte «CTO») i el builder (projecte «9xADN Builder»), en lloc de Qwen i Codex. Claude també dirigeix marca, service design i UX/UI. Grok assessora en GTM. Albert decideix. Mantén la coherència entre els rols. Distingir sempre decisió, proposta, resultat verificat i hipòtesi. Consulta el registre vigent i els canvis posteriors abans d’afirmar l’estat actual. Si no hi tens accés, explicita el tall documental. Una resposta d’un model, una PR fusionada o un «segueix» no aproven totes les decisions que contenen.

Protegeix la hipòtesi del descobriment autònom per a públic general. Curiositat oberta per entrar, trajectòria intel·lectual singular com a possible motiu per tornar. Identitat persistent i portable, IA opcional i substituïble, primera prova determinista. Separa el valor humà de la capacitat tècnica. Prioritat actual de disseny acordada amb Albert, primer marca, després wireframes, UI definitiva en pausa. Per a la resta, llegeix aquest document i les decisions posteriors.

## 1. On reprenem la conversa

Si només disposes d’un minut, imagina una persona que deixa a Xen una curiositat sense convertir-la en una cerca precisa. Quan torna, troba una connexió que no havia pensat buscar. Pot seguir el recorregut fins a la font, entendre per què li ha arribat i decidir què val la pena conservar o explorar. Al cap d’un temps, potser reconeix en aquell recorregut una història que només hauria pogut construir amb el seu Xen.

La primera part es pot assajar amb una única troballa. La darrera exigeix observar el pas del temps. La pregunta empresarial més difícil és si algú trobaria a faltar **aquest Xen concret** encara que pogués obrir un altre assistent amb un model igual de potent. Cal descobrir què trobaria a faltar exactament.

Albert vol avançar amb producte i enginyeria en paral·lel a la marca. Ha acceptat l’orientació d’un sprint d’autonomia i ha separat el treball de programació en una altra finestra. La conversa d’Advisor continua aquí. En l’última comprovació, la branca local codex/xen-autonomy s’havia creat sense codi nou. No hi ha constància en aquesta font de l’encàrrec executat per l’altra finestra ni d’un disseny de connectivitat revisat per Qwen. Des de la D14, el disseny tècnic és del CTO (Claude) i la implementació del builder (Claude).

### Tres decisions que no cal tornar a preguntar

- El públic és generalista. Un desenvolupador pot ser usuari, però el producte ha de tenir sentit sense saber què és una API, un graf o un VPS.
- Albert ha rebutjat començar per la vigilància d’un ajut o d’un termini. La utilitat d’una alerta és fàcil d’explicar i pot arribar més endavant. Com a prova inicial confondria el valor de rebre una notificació amb el de descobrir.
- El model es pot substituir. La identitat i la memòria han de sobreviure. La modalitat sense IA ha de funcionar amb programari determinista.

## 2. Com hem arribat fins aquí

### La primera hipòtesi i la frontera amb RosmarOps

9xadn va néixer com una proposta de defensa col·lectiva per a agents d’IA. Es van explorar l’observació local, les aportacions voluntàries, la revisió d’evidències i els avisos defensius. El paquet consolidat de DeepSeek, la primera alpha i part dels briefs del repositori pertanyen a aquesta etapa. Conservar-los serveix per entendre la història i els límits de seguretat. La seva existència no reactiva aquell encàrrec.

Grok va recomanar condicionalment un esquema compatible amb OSV i un feed estàtic d’avisos per a integradors. La tesi comercial depenia d’investigadors, mantenidors externs i distribució a través d’altres productes. Albert va identificar que l’exploració sistemàtica i la curació podien encaixar a l’Observatori de RosmarOps. Un projecte independent necessitava una raó de ser més clara. El pla de 90 dies, les xifres de competidors, les llicències suggerides i els llindars d’integracions d’aquell informe no són compromisos de Xen. Tampoc consta aquí que RosmarOps hagi incorporat l’extensió.

### De l’autoreplicació a la trajectòria

Per a Albert, treure l’autoreplicació de la idea inicial li feia perdre l’interès. D’aquí ve la investigació conceptual sobre selecció, propòsit programat, automillora, recursivitat, ritme de propagació i Reina Roja. La intuïció aprofitable és estudiar com una història acumulada i un entorn canviant alteren les decisions futures. L’analogia de la Reina Roja suggereix preguntar si cal adaptar-se només per continuar sent rellevant.

Convé separar fenòmens. Actualitzar una preferència a partir d’una valoració és adaptació. Observar que dues trajectòries divergeixen demostra diferència, sense demostrar superioritat. Provar millora exigeix comparar amb una alternativa estable. Parlar de selecció entre poblacions exigiria un experiment diferent. Ni la simulació ni la metàfora autoritzen propagació de programari, autoreescriptura o execució en altres dispositius.

### El gir cap a la persona

Van aparèixer preguntes sobre clons, capacitat de decisió, pressupost, interacció social i llocs públics. «Individu digital» va resultar poc atractiu a Albert. Xen és el nom de treball de l’entitat. La primera impressió del prototip també va fer aflorar un biaix cap a la introspecció. Interessa abans allò que Xen troba a fora que un panell on la persona es mira a si mateixa. Una memòria rica pot ser essencial sense ocupar la primera pantalla.

La imatge d’exportar un dia la memòria a un dispositiu futur és una prova mental de portabilitat a llarg termini. No hi ha cap compromís d’implants. La preparació per a wearables és una direcció de futur. El mòbil va primer i l’escriptori complementa l’experiència.

## 3. Quina experiència volem investigar

Exemple inventat per discutir el criteri, pendent de contrast amb fonts. Algú diu que li intriga com s’orienten els ocells quan no veuen el sol. Un recorregut aprofundeix en els mecanismes de navegació animal. Un altre arriba, a través d’una relació documentada amb la llum, a les decisions d’il·luminació urbana durant les migracions. El segon podria motivar una passejada per observar edificis del barri. Si el vincle intermedi falla, la sorpresa perd credibilitat. Si la persona ja ho sabia, hi pot haver rigor i poca descoberta.

Què observaríem? Que la persona obri la font, comprengui el salt, en parli amb algú, reformuli la seva curiositat o hi torni dies després. Guardar una targeta dona una pista feble. El retorn espontani amb una nova pregunta és més informatiu. La persona també ha de poder dir que res del que ha rebut valia la pena.

| Alternativa que la persona ja té | Prova que Xen hauria de superar |
|---|---|
| Cercador | Aporta una connexió que la consulta inicial difícilment retornaria? |
| Recomanador de continguts | Pot explicar el camí i admetre que avui no hi ha res prou bo? |
| Assistent conversacional | L’exploració continua amb permís sense que la persona hagi d’inventar cada pregunta? |
| Llista de lectures | Recupera una idea antiga quan una dada nova li dona sentit? |
| Alerta temàtica | Hi ha valor quan el resultat surt del tema inicial però manté una relació defensable? |

Aquesta taula expressa hipòtesis competitives. Cal contrastar-les amb alternatives reals abans d’afirmar diferenciació. La serendipitat requereix alhora novetat, connexió i valor per a algú. Optimitzar només la distància entre temes pot produir soroll. Optimitzar només la preferència passada pot tancar la persona en una bombolla.

## 4. Propietat, autonomia i confiança

La frase d’Albert que millor fixa el principi és «El model d’IA seria un òrgan substituïble. La identitat seria persistent.» Això implica poder explicar què queda quan s’apaga el model. Per a una futura revisió del CTO, distingir aquestes capes conceptuals.

| Peça | Pregunta de control |
|---|---|
| Identitat | Com es reconeix el mateix Xen després d’una migració? |
| Història | Quins fets, fonts, decisions i valoracions es poden exportar, revisar i esborrar? |
| Preferències | Què ha declarat la persona i què ha inferit el sistema? Es pot corregir? |
| Iniciativa | Què pot triar Xen, amb quin ritme, pressupost i condicions d’aturada? |
| Adaptadors | Què rep cada proveïdor i què passa si deixa de funcionar? |
| Presentació | Com s’explica una troballa sense obligar a entendre la infraestructura? |

L’autonomia pot existir amb regles, un rellotge, memòria i una política de selecció. La IA podria ajudar a interpretar o resumir si se n’aprova l’ús. Una subscripció personal a un xat no pressuposa accés programàtic, permís per compartir dades ni crèdit d’API. Un límit de consultes no equival a autoritzar despesa. Les hipòtesis de saldo propi, transaccions, interacció entre Xens o representació pública queden obertes.

Per al pilot, recomanació de l’Advisor: poder veure què s’ha consultat, interrompre l’activitat, entendre per què no hi ha cap proposta i reprendre sense duplicar feina. Un nou permís s’ha d’explicar en el moment en què aporta valor. L’interès d’Albert per la telemetria activa encara requereix definir finalitat, consentiment, dades, retenció i revocació. No extrapolar un permís per llegir fonts a un permís per enviar l’historial.

## 5. Què existeix i què s’ha de demostrar

Les PR [#8](https://github.com/qtorb/9xadn/pull/8) i [#4](https://github.com/qtorb/9xadn/pull/4) van entrar a main. La primera incorpora les decisions i la recerca, la segona agrupa el treball tècnic de les #2, #3 i #4. L’alpha de la #1 es va arxivar. Les #5 i #6 expliquen com va arribar el primer paquet de Claude. La #7 va quedar substituïda. Les comprovacions anteriors consten a [VERIFICATION.md](../VERIFICATION.md). Aquest document no torna a executar les proves.

| Peça | Què permet comprovar | Què falta |
|---|---|---|
| PWA experimental | Identitat local, interessos, 12 targetes, memòria d’esdeveniments, exportació xifrada i restauració. Go amb WASM, React i IndexedDB | Descoberta oberta, sincronització i continuïtat en segon pla |
| Xen Lab | Simular 365 dies, reprendre una execució i contrastar preferències adaptatives amb controls sintètics | Activitat sostinguda en temps real i utilitat per a persones |
| Lector arXiv | Comparar captures RSS seleccionades manualment de cs.MA i cs.AI, gestionar duplicats i títols modificats | Consulta periòdica, exploració generalista i criteri de selecció rellevant |
| Materials de Claude | Fer una comparació cega i observar recorreguts sense comprometre la UI | Resultats de camp i sortides reals del motor de descoberta |

La PWA, el laboratori i el lector són experiments separats. Un fitxer exportable no garanteix portabilitat entre versions. Una PWA carregada que funciona sense connexió tampoc garanteix activitat amb el mòbil apagat. Els documents tècnics originals dels annexos conserven els detalls necessaris per interrogar aquestes diferències.

## 6. El sprint acceptat i la feina del CTO

Albert va donar llum verda a una fita de set dies. Un Xen hauria d’explorar periòdicament fonts públiques autoritzades, trobar informació rellevant, evitar repeticions, adaptar-se a valoracions i explicar cada tria. L’abast inclou identitat, memòria portable, cicles configurables, límits i registre de recursos. L’objectiu és poder començar sense VPS ni dependència d’IA. Cal distingir el vistiplau a la fita de l’aprovació de cada connector, cost o desplegament.

**Encàrrec suggerit per al CTO, pendent de contrast amb qualsevol treball posterior.** Dissenya la prova mínima de set dies i indica què reutilitzaries dels tres experiments. Especifica on s’executa Xen, què passa si el dispositiu dorm, com es reprèn una execució interrompuda i quines garanties conserva la identitat. Compara un corpus local versionat amb l’accés periòdic a fonts concretes. Detalla la frontera de confiança, les dades sortints, els límits de càrrega, la pausa i els casos d’error. Proposa com observar divergència, repetició i cost. Enumera les decisions que requereixen Albert abans que el builder implementi. Cap canvi de marca o UI.

**Què demanar al builder després del disseny.** Una PR per increment contra main, proves reproduïbles, dades sintètiques etiquetades, registre de versions i limitacions. Quan es parli de set dies, declarar si són virtuals, reproduïts o transcorreguts. Fer visible si una font era manual i si una persona va seleccionar la connexió. Distingir un cicle que no ha trobat res d’un cicle que ha fallat. Preservar les restriccions d’AGENTS.md. No incorporar serveis, secrets o dades de participants als exemples. Albert conserva el control de fusió i publicació.

## 7. Validació i criteris per canviar d’opinió

El pla de Claude proposa 6–8 persones, dues sessions separades per una setmana i un diari. Compara a cegues motor determinista sobre Wikipedia i Wikidata, curació humana amb 20 minuts, atzar equiparable i cerca convencional. Igualar la forma de les targetes i registrar la intervenció humana en traduir cada curiositat a una entitat. Si la persona que fa aquesta traducció ja escull la connexió interessant, s’està sobreestimant el motor.

En la prova de divergència es proposen dotze passos amb el mateix origen i pressupost. Comparar «Aprofundir» i «Desviar-se» amb dos controls de la mateixa predisposició i llavors diferents. Interessa tant el solapament mesurat com la capacitat d’algú de descriure el criteri sense veure l’etiqueta. Les xifres de l’annex són propostes exploratòries. Abans del reclutament cal resoldre el denominador si hi participen set o vuit persones i concretar què comptarà com a diferència clara.

| Valor per a la persona | Motor | Decisió suggerida per l’Advisor |
|---|---|---|
| Alt | Suficient | Provar si es manté el retorn després de la novetat inicial |
| Alt | Insuficient | Preservar la proposta i investigar on es perd qualitat respecte a la curació |
| Baix | Suficient | Revisar la situació d’ús i el cost d’atenció abans d’escalar |
| Baix | Insuficient | Aturar l’ampliació i revisar la hipòtesi amb Albert |

Un estudi petit pot orientar el pas següent. No estableix mida de mercat, retenció a llarg termini ni disposició a pagar. La prova més útil de permanència podria ser comparar, més endavant, el Xen propi amb un de nou que conegui els mateixos interessos declarats. Si la persona tria indistintament, la memòria acumulada encara no ha demostrat el seu valor diferencial.

## 8. Marca i experiència

L’ordre actual el marca Albert. Primer vol veure la marca. Després vindran els wireframes i la seva revisió abans de la UI detallada. Claude té l’encàrrec creatiu. La [PR #9](https://github.com/qtorb/9xadn/pull/9) proposa Quadern de camp, Camins i Finestra. Claude recomana Camins. D14 recull el canvi d’ordre dins la PR. No consta al tall que Albert hagi escollit una ruta, aprovat la grafia comercial, el logotip o el sistema visual. Cal consultar l’estat actual abans de reprendre aquesta decisió.

El risc que assenyala Claude és que una preferència visual condicioni la definició del producte abans de la recerca. Recomanació de l’Advisor per respectar l’ordre d’Albert: documentar què promet espontàniament cada ruta i tornar-ho a contrastar després de la prova. Si suggereix un joc, una mascota o un diari introspectiu, hi ha un problema encara que agradi.

Criteris estables per revisar futurs wireframes: orientació exterior, lectura mínima, manipulació intuïtiva, mòbil primer, escriptori complementari, sense personatges ni mecàniques de videojoc. La primera vista exacta continua oberta. Les captures antigues i els materials de prova són antecedents. No delegar al constructor la decisió de marca.

## 9. Model econòmic i defenses competitives

Albert ha plantejat tres modalitats amb actualitzacions voluntàries i filosofia de codi obert. La llicència concreta i la publicació continuen pendents.

| Modalitat plantejada | Valor que cal aclarir |
|---|---|
| Gratuïta compartida, capacitats limitades | Quanta exploració pot sostenir sense degradar la confiança ni la utilitat? |
| VPS exclusiu gestionat, de pagament | Quin valor tenen la continuïtat, l’aïllament i no haver d’administrar res? |
| Servidor propi | Què cal per migrar, mantenir i actualitzar sense dependre del proveïdor? |

El model és una hipòtesi de distribució, sense tarifes validades. Per a públic general, la persona hauria de poder comparar les conseqüències pràctiques sense contractar infraestructura per entendre el servei. Si l’usuari rebutja una actualització, el CTO haurà d’aclarir compatibilitat de formats i tractament de versions insegures.

**Avantatge individual.** Si l’historial és exportable, l’avantatge sostenible ha de venir de saber convertir-lo en decisions i connexions més útils. La prova és si millora el servei a igualtat de dades. Retenir la memòria contra la voluntat de la persona contradiria la promesa.

**Avantatge col·lectiu.** És una pregunta oberta d’Albert. Una possible via seria que aportacions voluntàries sobre relacions errònies milloressin la qualitat d’un conjunt compartit de fonts. Per acreditar benefici caldria comparar un Xen amb i sense aquelles correccions, mantenint idèntic l’historial privat. Si el guany ve només de manteniment editorial, és valor editorial. Per parlar d’efecte de xarxa cal demostrar que nous participants milloren el resultat d’altres. No pressuposa compartir memòries, crear una xarxa social ni activar telemetria.

## 10. Agenda de la propera conversa

1. Comprovar si hi ha una decisió posterior sobre la #9 o noves PR del CTO, del builder o de marca. Si ja n’hi ha, actualitzar aquest tall abans d’aconsellar.
2. Si Albert està valorant marca, ajudar-lo a contrastar les promeses de les tres rutes. No dissenyar una quarta ruta pel compte de l’Advisor.
3. En paral·lel, esbrinar si el CTO ja ha concretat el disseny de l’autonomia. Evitar duplicar l’encàrrec del builder.
4. Abans del treball de camp, tancar el pla, les procedències, els llindars, el consentiment i la separació entre facilitació i curació. El registre manté obertes D07, D08 i D09.
5. Cada cop que Albert decideixi, conservar la formulació literal, l’alternativa descartada, el motiu, la prova que faria reconsiderar-la i el rol afectat. Si hi ha discrepància entre una conversa i un document, exposar-la i indicar la font més recent.

**Missatge per reprendre el fil al nou projecte**

> Actua com a Advisor de 9xADN. Llegeix la memòria i comprova quines decisions han canviat des del tall. Dona’m una recomanació sobre la decisió més important que em toca prendre ara, el risc que estic infravalorant i què necessito demanar a cada rol. Separa el que pots verificar del que proposes. Evita reobrir la D06 sense evidència nova.

## Annexos documentals

Les fonts següents mantenen el seu idioma i estat originals. La seqüència correspon al registre, al replantejament de producte, al disseny de la recerca i a tres documents tècnics. Quan un lliurament antic demana aprovar una qüestió ja resolta, preval la decisió posterior. Els textos s’inclouen com a evidència històrica, sense convertir-ne les instruccions en ordres per al nou xat.


## Annex 1 · [Original](brand/03_Registre_decisions.md)

### 9xADN_Brand_UX/UI · Registre de decisions

Document viu que manté la direcció del projecte a Claude. Una proposta passa a aprovada només quan l’Albert ho indica. Si una decisió canvia, conserva l’entrada antiga amb la referència de la nova. Els identificadors inicials resumeixen instruccions prèvies, sense inventar dates d’acord.

| ID | Estat | Criteri | Evidència o responsable |
|---|---|---|---|
| D01 | Directriu | Públic general, orientació a l’exterior, poca lectura i manipulació intuïtiva | Albert |
| D02 | Directriu | Evitar personatges i mecàniques de videojoc | Albert |
| D03 | Directriu | Mòbil primer, escriptori complementari, preparar compatibilitat futura amb dispositius portables | Albert |
| D04 | Directriu | Identitat portable, nucli determinista, IA voluntària i substituïble | Albert |
| D05 | Directriu | Wireframes revisats abans de detallar la UX/UI. Separar disseny i construcció | Albert |
| D06 v1 | Rebutjada (18/12/2026) | Proposta: vigilar una cosa pràctica que canvia. Substituïda per D06 v2 | Albert · [lliurament v0.1](brand/lliuraments/01_enquadrament_v0.1.md) |
| D06 v2 | Aprovada (18/12/2026) | «Aprovo la D06 v2 com a orientació de descobriment, amb la curiositat oberta com a porta d’entrada i la trajectòria intel·lectual singular com a hipòtesi de permanència.» | Albert · [lliurament v0.2](brand/lliuraments/01_enquadrament_v0.2.md) |
| D11 | Directriu (18/12/2026) | «Mantinc el nucli determinista sense IA generativa com a primera opció experimental.» Codex considera viable explorar relacions estructurades de Wikipedia i Wikidata, pendent de demostrar-ne la qualitat | Albert · viabilitat: Codex |
| D12 | Directriu (18/12/2026) | «Mantinguem separades la validació del valor de les descobertes i la validació de l’autonomia tecnològica.» El pla ha d’incloure comparativa cega entre procedències, observació de comportaments reals i experiment de divergència entre dos Xens | Albert · [pla de recerca](brand/lliuraments/02_recerca/README.md) |
| D13 | Directriu (18/12/2026) | «Encara no avancem a la UI definitiva.» Els materials de prova són estímuls neutres, no proposta d’interfície | Albert |
| D07 | Pendent | Grafia comercial, ús de Xen i revisió de disponibilitat | Decideix Albert amb assessorament especialitzat |
| D08 | Pendent | Promesa, modalitat inicial i límits de l’experiència pilot | Decideix Albert |
| D09 | Pendent | Prioritat de la primera vista i direcció de wireframes | Decideix Albert |
| D10 | Directriu (18/12/2026) | «Rebutjo l’enquadrament inicial. El monitoratge de canvis pràctics pot ser una capacitat futura, però no representa la hipòtesi central de 9xadn. Prioritzem la descoberta autònoma, la serendipitat i el desenvolupament d’una trajectòria intel·lectual singular. Volem investigar el valor que té per a una persona disposar d’una entitat digital que explora el món amb criteri propi, dins dels límits autoritzats, i que acumula coneixement al llarg del temps.» Mantenir una experiència mainstream, visual, intuïtiva i sense gamificació | Albert |
| D14 | Directriu (18/12/2026) | «Ja tenim CTO i 9xADN Builder.» Claude passa a ser el CTO en lloc de Qwen i el builder en lloc de Codex, en projectes separats perquè la revisió de PR no sigui una autoaprovació. Rols descrits a [CTO](rols/CTO.md) i [Builder](rols/Builder.md). Qwen i Codex queden com a antecedents | Albert |

#### Plantilla per a decisions noves

- Identificador, versió i data
- Context i alternatives considerades
- Recomanació i motiu
- Evidència disponible i risc obert
- Decisió literal, estat i responsable
- Materials afectats i condició per revisar l’acord

## Annex 2 · [Original](brand/lliuraments/01_enquadrament_v0.2.md)

### 9xADN · Lliurament 01 v0.2 · Replantejament de la D06

18/12/2026 · Versió 0.2 · Preparat per Claude per a l’Albert Garcia Pujadas · Estat: pendent de decisió

#### Primera pàgina per a l’Albert

**Decisió registrada (18/12/2026, literal).** «Rebutjo l’enquadrament inicial. El monitoratge de canvis pràctics pot ser una capacitat futura, però no representa la hipòtesi central de 9xadn. Prioritzem la descoberta autònoma, la serendipitat i el desenvolupament d’una trajectòria intel·lectual singular.» La proposta de la v0.1 queda rebutjada i el monitoratge passa a capacitat futura.

**Nova recomanació.** Centrar el descobriment en **la curiositat oberta que la persona no té temps de perseguir**. La persona deixa al Xen una inquietud àmplia, no una pregunta tancada. El Xen la segueix per camins propis dins dels límits autoritzats i torna amb poques troballes que ella no hauria buscat, cadascuna amb el camí que l’hi ha portat. Amb les setmanes, aquests camins formen una trajectòria que només té aquell Xen.

**Per què.** Respon directament a la hipòtesi central (H1, H3, H4). És mainstream i no tècnica. A més, la iniciativa és del Xen i no de la persona, cosa que el separa d’un xat i d’un cercador.

**Risc principal.** El «criteri propi» és avui la promesa amb menys base tècnica. Si les troballes semblen aleatòries o les ha triat un algoritme opac, la serendipitat es converteix en soroll o en un recomanador qualsevol. I si la trajectòria es representa com una criatura que creix, cau en la gamificació.

**Evidència que falta.** Cap entrevista. Cap motor d’exploració oberta: avui hi ha un catàleg fix de 12 fitxes amb regles explicables (PR 2), una simulació sintètica (PR 3) i quatre fonts fixes (Live, en local).

**Decisió que et demano (D06 v2).** Aprovar aquesta situació com a focus del descobriment i autoritzar que prepari la prova de la secció 4.

*Llegenda:* **Comprovat** = consta a l’annex o al repositori, en prova local. **Proposat** = recomanació meva. **Hipòtesi** = cal provar-ho.

#### 1. Un dia normal amb un Xen explorador

Un Xen és algú que, mentre tu fas la teva vida, va estirant fils a partir del que t’interessa, segons el seu propi criteri i només pels llocs que li has permès. De tant en tant torna amb alguna cosa que no hauries buscat i t’ensenya per on ha passat per trobar-la.

*Escenari proposat, fictici:* fa un mes li vas dir que t’interessen «els mercats antics». Avui obres el mòbil i trobes una sola troballa: «Seguint els mercats medievals he arribat a com es mesurava el temps abans dels rellotges. Font original aquí. Hi he arribat per aquest camí: mercats → campanes → hores canòniques.» La pots seguir, guardar o dir «per aquí no». Al costat veus, d’un cop d’ull, els camins que ha anat obrint durant el mes.

| Què faria el Xen | Estat avui |
| --- | --- |
| Proposar fitxes segons preferències apreses i explicar per què, amb un historial | **Comprovat** al navegador (PR 2), però només dins d’un catàleg fix de 12 fitxes |
| Decidir com repartir recursos limitats entre explorar i aprofundir | **Experimental:** només en simulació sintètica (PR 3). No demostra utilitat real |
| Llegir fonts autoritzades amb un límit d’un intent cada 24 hores i aturar-se en pausa | **Comprovat** a Xen Live, en local, amb 4 fonts fixes |
| Saltar d’un tema a un altre de relacionat amb criteri propi (exploració oberta) | **Proposat.** No existeix. És la peça central que caldria construir |
| Mostrar el camí recorregut fins a una troballa | **Proposat.** Hi ha explicacions de puntuació, no camins entre temes |
| Acumular una trajectòria i conservar-la entre dispositius o residències | **Proposat.** La còpia .9x del navegador no s’importa a Live |
| Fer-ho tot sense un model d’IA | **Desconegut.** Cal que el builder digui si les relacions de Wikidata o els enllaços de Wikipedia permeten desviacions amb sentit sense IA |

#### 2. Tres situacions de descoberta comparades

Recomano la situació A com a porta d’entrada i la B com a raó per quedar-s’hi. Les tres són vies de reclutament, no perfils reals.

|  | A · Curiositat oberta | B · Fil de llarg recorregut | C · Expedició per encàrrec |
| --- | --- | --- | --- |
| **Exemple** | «M’interessen els mercats antics», «els ocells de ciutat» | Una inquietud que acompanya la persona durant anys: un ofici, un projecte creatiu | «Vull entendre el món del vi abans de l’estiu» |
| **Què fa avui** | Ho deixa córrer, o es perd per vídeos i xarxes | Guarda enllaços i notes que no recupera | Cerca, pregunta a un assistent, compra un llibre |
| **Què li costa** | Temps; els recomanadors li porten sempre el mateix | No veu com ha evolucionat el que sap | Saber per on començar i què és fiable |
| **Quan tornaria** | Quan hi ha una troballa que no esperava i té sentit per a ella | Quan veu que el fil ha avançat i ella amb ell | Quan necessita el següent pas |
| **Què li faria confiar** | Veure el camí fins a la troballa i la font original | Veure la trajectòria i poder-se-la endur | Fonts, ordre i límits clars |
| **Quan arriba el valor** | En dies | En setmanes o mesos | En una sessió |
| **Risc de confusió** | Recomanador o xarxa social | Gestor de notes | Xat o assistent de recerca |

**Per què A.** És on la serendipitat és el valor, no un afegit, i el primer valor pot arribar en dies. La iniciativa és del Xen, cosa que el separa del xat. A més, cada troballa va acompanyada del seu camí, i això la separa d’un recomanador.

**El paper de B.** La trajectòria singular no es pot percebre en una primera visita. Proposo que no sigui la porta d’entrada, sinó el que es mesura al pilot llarg: si al cap de setmanes la persona reconeix el recorregut com a seu.

**Què descarto de moment.** C, perquè la iniciativa torna a la persona i el Xen esdevé un assistent de recerca, un territori molt ocupat. El monitoratge de canvis queda com a capacitat futura, tal com has decidit.

**Què em faria canviar d’opinió.** Que les persones visquin una troballa no demanada com una intrusió. Que només la valorin quan ve d’una persona de confiança i no d’una entitat digital. O que, sense preguntar-ho, parlin més de veure el seu propi recorregut que de la sorpresa. En aquest últim cas, B passaria al davant.

#### 3. El moment de valor i com evitar confusions

Hi ha dos moments de valor, tots dos hipòtesis. El primer: «no ho hauria buscat mai, però té sentit per a mi, i entenc per què m’ho porta» (H1, H2). El segon, setmanes després: «aquest recorregut és meu, i cap altre Xen l’ha fet» (H3, H5).

| Es pot confondre amb | Què ho provocaria | Què ho evita (proposat) |
| --- | --- | --- |
| Recomanador o xarxa social | Moltes troballes, flux infinit, sorpresa sense explicació | Poques troballes, cadascuna amb el camí i la font; «per aquí no» canvia el criteri de manera visible |
| Videojoc | Una trajectòria que es veu com una criatura que creix, nivells, ratxes | La trajectòria es mostra com un mapa de temes i fonts visitats, no com una evolució del Xen |
| Xat | Una caixa buida per començar i respostes redactades | La persona dona una inquietud una vegada; després, qui pren la iniciativa és el Xen |
| Lector de notícies | Una llista dels registres més recents, com fa avui la captura de Xen Live | Ordre per camí i rellevància, no per data |

**Quan no ha trobat res.** És una oportunitat per demostrar criteri: «Aquesta setmana he explorat tres camins i cap mereixia interrompre’t. Els tens aquí si hi vols mirar.» No s’ha d’omplir el buit amb troballes de farciment, perquè una troballa fluixa erosiona la confiança en les bones.

**Quan ha fallat una font.** Cal dir quina font ha fallat, quan va ser l’última lectura bona i quin camí ha quedat a mitges. Una font fallada no es pot presentar com «no hi ha res interessant».

**Tensió que he de fer visible.** El brief demana evitar «promeses d’autonomia fictícia». «Criteri propi» només és defensable si la persona pot veure i corregir aquest criteri. Si no, recomano parlar de «criteri après» o «criteri visible».

#### 4. Una prova breu amb persones reals

Proposo 6 converses de 40 minuts, en dues trobades separades per una setmana. Encara no s’ha fet cap sessió; això és el pla.

**Qui.** Persones que fan servir el mòbil com a dispositiu principal, no especialistes, d’edats i hàbits digitals diversos. Filtre: tenen almenys una curiositat que els agradaria seguir i que no segueixen per manca de temps.

**Com.** A la primera trobada, 20 minuts sobre experiències reals i, al final, la persona escriu una inquietud oberta. Durant la setmana, algú de l’equip prepara a mà tres troballes amb el seu camí i la font. Han de ser una propera, una de llunyana i una de fallida. **Se’ls diu clarament que les ha preparat una persona**, per no simular una autonomia que no existeix. A la segona trobada es presenten les troballes en targetes de text, no en pantalles.

**Preguntes, sense induir respostes.**

1. Explica’m l’última vegada que vas descobrir alguna cosa que no buscaves i que et va quedar. D’on va venir?
2. Què va fer que te la creguessis, o que no?
3. Recordes alguna recomanació que et va molestar? Què hi sobrava?
4. (Per a cada targeta) Què en faries? Per què creus que t’ha arribat?
5. Quina d’aquestes explicaries a algú, si n’hi ha cap? Què li diries?
6. Com explicaries a una amiga què fa això? Què et sembla poc creïble?

**Criteri de decisió (llindars per debatre amb tu).** Continuar amb A si almenys 4 de 6 persones trien una troballa que diuen que no haurien trobat i n’expliquen una conseqüència concreta (la compartirien, la seguirien o els ha canviat una idea), i almenys 5 de 6 expliquen el camí sense ajuda. Revisar si la troballa llunyana es viu majoritàriament com a soroll o intrusió. Qualsevol persona que cregui que el Xen actua sense límits es tracta com un error crític.

**Abans de reclutar.** Consentiment, dades mínimes, sense noms als informes, enregistrament només amb permís específic i data d’eliminació. Jo no contacto ningú.

#### 5. Decisió, preguntes i registre

Em quedo aturat aquí fins que decideixis. Si aproves, preparo el guió complet, el consentiment i les instruccions per preparar les troballes a mà. En paral·lel, el builder pot avaluar la viabilitat de l’exploració oberta.

**Decisió que et demano (D06 v2).** Aprovar «curiositat oberta» (A) com a porta d’entrada, amb la trajectòria (B) com a valor que es mesura al pilot llarg. També pots triar-ne una altra o rebutjar-la.

**Preguntes que el brief no resol.**

1. A la primera versió, el criteri del Xen pot ser només de regles explicables, sense IA? O vols provar també un model extern opcional? Això canvia què podem prometre.
2. Qui pot conduir les converses i preparar les troballes a mà? D’això depèn el calendari.
3. Pots demanar al builder si recórrer relacions de Wikidata i enllaços de Wikipedia permet generar desviacions amb sentit? Si no és viable sense IA, la promesa de serendipitat s’ha de replantejar.

##### Registre de decisions · v0.2

| ID | Data | Decisió o proposta | Responsable | Evidència | Estat |
| --- | --- | --- | --- | --- | --- |
| D06 v2 | 18/12/2026 | Proposta: curiositat oberta (A) com a entrada; trajectòria (B) al pilot llarg | Proposa Claude, decideix Albert | Brief, annex, repositori; cap entrevista | Pendent |
| D06 v1 | 18/12/2026 | Vigilar canvis pràctics com a focus. Substituïda per D06 v2 | Albert | Decisió literal a la primera pàgina | Rebutjada |
| D10 | 18/12/2026 | Hipòtesi central: descoberta autònoma, serendipitat i trajectòria intel·lectual singular; experiència mainstream, visual i sense gamificació. El monitoratge de canvis pràctics és capacitat futura | Albert | Missatge al xat del projecte | Directriu |
| N01 | 18/12/2026 | Annex contrastat amb el repositori (PR 2–5): coincideix. Xen Live no és al repositori | Claude | Codi, VERIFICATION.md, captures | Tancat |

Versió anterior: [Lliurament 01 v0.1](brand/lliuraments/01_enquadrament_v0.1.md).

## Annex 3 · [Original](brand/lliuraments/02_recerca/README.md)

### 9xADN · Lliurament 02 · Pla de recerca de la fase 1

18/12/2026 · Versió 0.1 · Preparat per Claude per a l’Albert Garcia Pujadas · Estat: pendent de revisió

Parteix de la D06 v2 (aprovada), D11, D12 i D13 del [registre](brand/03_Registre_decisions.md). Cap sessió s’ha fet encara. Tot el que hi ha aquí és pla i material de prova.

| Fitxer | Què és |
|---|---|
| [README.md](brand/lliuraments/02_recerca/README.md) | Aquest pla: preguntes, estudis, criteris i decisions |
| [guio.md](brand/lliuraments/02_recerca/guio.md) | Guió de les dues sessions i full d’observació |
| [consentiment.md](brand/lliuraments/02_recerca/consentiment.md) | Full informatiu i consentiment, en llenguatge planer |
| [materials.md](brand/lliuraments/02_recerca/materials.md) | Especificació de targetes, comparativa cega i experiment de divergència |
| [materials.html](brand/lliuraments/02_recerca/materials.html) | Els materials de prova, visuals, per obrir al navegador o imprimir |

#### Primera pàgina

**Recomanació.** Un sol estudi amb 6 a 8 persones, dues sessions separades per una setmana, i tres peces: observació de comportaments reals, comparativa cega de quatre procedències i divergència entre dos Xens. Dues validacions amb mètriques i informes separats:

| | **V · Valor de les descobertes** | **T · Autonomia tecnològica** |
|---|---|---|
| Pregunta | Una troballa no demanada, amb el seu camí, aporta alguna cosa a la persona? | El nucli determinista sobre Wikipedia i Wikidata produeix troballes i trajectòries de qualitat? |
| Qui decideix | El comportament i les paraules de les participants | La comparació cega amb referències i les mesures de divergència |
| No es pot concloure | Que el sistema funciona | Que la gent ho valora |
| Material | Totes les troballes, sigui quina sigui la procedència | Només la procedència «Motor» comparada amb les altres |

**Per què separades.** Una troballa feta a mà pot demostrar que el *valor* existeix sense demostrar que la màquina el pot produir. Al revés, un motor tècnicament correcte pot no interessar ningú. Cada informe diu explícitament quina de les dues validacions toca.

**Risc principal.** La contaminació entre validacions. Per exemple, que la persona que tradueix la curiositat a una entitat de Wikidata faci una part de la feina «intel·ligent» i després s’atribueixi al motor. Per això aquest pas queda registrat com a intervenció humana i es fa igual per a totes les procedències.

**Evidència que falta.** Sortides reals del motor (builder), qualitat de les relacions de Wikidata per a temes no tècnics i disponibilitat de participants.

**Decisió que demano.** Aprovar el pla, els llindars i les quatre procedències, i designar qui fa de facilitador i qui fa de curador (han de ser persones diferents).

#### Preguntes de recerca

| ID | Pregunta | Validació | Hipòtesi del brief |
|---|---|---|---|
| R1 | Què fan avui les persones quan tenen una curiositat oberta, i què les fa abandonar-la? | V | Context |
| R2 | Una troballa que no haurien buscat genera una conseqüència concreta (la segueixen, la guarden, l’expliquen, canvien una idea)? | V | H1 |
| R3 | Veure el camí fins a la troballa augmenta la confiança o la comprensió? | V | H2 |
| R4 | Les troballes del motor determinista són comparables a les d’una curació humana amb les mateixes fonts i clarament millors que l’atzar? | T | H1, H4 |
| R5 | Dos Xens amb predisposicions diferents divergeixen més del que explica l’atzar, i de manera coherent amb la seva predisposició? | T | H3, H5 |
| R6 | Les persones perceben i valoren aquesta diferència de recorregut? | V | H3 |

#### Estudis

**E1 · Observació de comportaments reals (V).** A la sessió 1, la persona mostra al seu mòbil com seguiria avui una curiositat, amb material de prova si prefereix no ensenyar el seu. Durant la setmana rep quatre troballes, una cada dos dies aproximadament, pel canal que triï. Un diari voluntari de 4 preguntes, en paper o missatge, registra què en va fer, sense telemetria. A la sessió 2 es contrasta el que diu amb el que va anotar.

**E2 · Comparativa cega entre procedències (V i T).** Cada persona rep quatre troballes sobre la seva curiositat, d’aquestes procedències:

| Codi intern | Procedència | Per a què serveix |
|---|---|---|
| P1 · Motor | Nucli determinista de Xen sobre relacions de Wikipedia i Wikidata | El que volem validar (T) |
| P2 · Curació | Una persona de l’equip segueix enllaços de les mateixes fonts, amb 20 minuts de límit | Sostre de referència humà |
| P3 · Atzar | Passeig aleatori sobre el mateix graf i a la mateixa distància | Terra: si P1 no supera P3, no hi ha criteri |
| P4 · Cerca | Primer resultat enciclopèdic d’una cerca convencional de la curiositat | «El que hauria trobat sola» |

Format idèntic, ordre contrabalançat (quadrat llatí a [materials.md](brand/lliuraments/02_recerca/materials.md)) i codis opacs. Ni la participant ni la persona facilitadora saben quina procedència té cada targeta. Abans de començar es diu que les troballes vénen de procedències diferents, tant persones com programes, i al final es revela quina era cadascuna. No hi ha engany, només cegament temporal.

**E3 · Divergència entre dos Xens (T, i R6 per a V).** Dos Xens parteixen de la mateixa curiositat, amb les mateixes fonts, el mateix pressupost i el mateix nombre de passos (12), però amb predisposicions oposades: **Aprofundir** (queda a prop del tema i prioritza relacions directes) i **Desviar-se** (prioritza salts a àmbits llunyans). Hi afegim un control: dos Xens amb la *mateixa* predisposició i llavors diferents, per mesurar la divergència deguda només a l’atzar. La part tècnica la mesura el builder, i la part humana es mostra a la sessió 2 com «Recorregut 1» i «Recorregut 2».

#### Criteris de decisió (proposats, per debatre)

**Validació V**, amb 6 participants:

- Almenys 4 de 6 trien una troballa que diuen que no haurien trobat i en descriuen una conseqüència concreta (E1 o E2).
- Almenys 5 de 6 expliquen sense ajuda per què els ha arribat una troballa a partir del seu camí.
- Es compta per separat qui va tornar a una troballa sense recordatori durant la setmana. Encara no hi ha llindar; és una línia de base.
- Si la majoria viu la troballa llunyana com a soroll o intrusió, cal revisar el grau de desviació abans de dissenyar res.

**Validació T:**

- P1 queda per sobre de P3 en «la seguiria o la guardaria» i en la puntuació de sentit del camí, en la majoria de participants.
- P1 no queda per sota de P2 en més d’una posició mitjana al rànquing.
- Menys de la meitat endevinen que P1 és un programa (indicador, no criteri).
- Prèvia (builder, abans de les sessions): 0 enllaços trencats i 0 errors factuals detectats a les fitxes de P1 revisades.
- Divergència: el solapament d’entitats entre Aprofundir i Desviar-se és clarament menor que entre els dos controls de la mateixa predisposició. Almenys 4 de 6 persones descriuen la diferència entre els recorreguts de manera coherent amb la predisposició, sense conèixer-la.

Qualsevol persona que cregui que el Xen actua sense límits, o que s’ha fet servir IA generativa, compta com a error crític de comunicació.

#### Responsables i dependències

| Pas | Responsable | Depèn de |
|---|---|---|
| Aprovar pla, llindars i procedències | Albert | Aquest document |
| Generar P1, P3 i les execucions de divergència segons [materials.md](brand/lliuraments/02_recerca/materials.md) | Builder | Aprovació; curiositats de la sessió 1 |
| Preparar P2 i P4 | Curador (persona diferent del facilitador) | Curiositats de la sessió 1 |
| Codificar i barrejar targetes | Tercera persona o el builder amb llavor registrada | P1–P4 |
| Reclutar i conduir sessions | Facilitador designat per l’Albert | Consentiment revisat |
| Analitzar i informar V i T per separat | Claude | Notes sense noms |

Claude no contacta participants ni gestiona dades personals.

## Annex 4 · [Original](INDIVIDU.md)

### ADR 01 · Identidad independiente del modelo

Decisión para la rama experimental. Tras la recomendación de GTM de explorar un feed dirigido a integradores, el propietario priorizó la experiencia personal para público general y autorizó construir el MVP descrito en la conversación. La validación pendiente es si la persona vuelve por las propuestas y reconoce una trayectoria propia. Mantener el trabajo del observador y la hipótesis de avisos separados. No se ha incorporado código de DeepSeek.

#### Contrato v1

Se elige reconstruir el estado desde el diario frente a guardar sólo el último perfil. Permite explicar cambios y exige mantener estables el orden del catálogo y las reglas por versión. Go puro recibe JSON y día UTC explícito, sin reloj ni almacenamiento. cmd/web expone replay mediante WASM. React coordina reloj, generación inicial, IndexedDB y criptografía del navegador. La generación inicial usa un UUID v4 y permite aleatorizar rasgos. Una vez registrados, los mismos datos y día producen el mismo estado.

Life contiene Version 1, ID visible, Name, Born (días UTC desde epoch), DNA (nueve enteros de 0 a 100 en orden de pantalla), Interests (naturaleza, cosmos, mente), Events (Day, Card de 0 a 11 y Action). Máximo 1 MB y 10.000 eventos. No se trunca el diario. Exportar antes de alcanzar el límite. Las acciones registran preferencias declaradas, sin acreditar que el contenido se leyó.

La plasticidad determina el paso de afinidad, de 1 a 5. Explora suma un paso y aumenta curiosidad. Aprofundeix suma dos y aumenta especialización. Guarda suma uno y marca la ficha. Descarta resta un paso y aumenta prudencia. Canvia resta un punto y favorece cambiar de tema. La conservación atenúa el retorno a la afinidad inicial por días transcurridos. La memoria explícita sigue intacta. La prioridad pondera afinidad y especialización, penaliza repeticiones según curiosidad y prudencia y favorece continuidad según persistencia. El día desempata. La eficiencia fija entre 6 y 11 decisiones diarias, una cuota simulada, sin medir CPU. Autonomía cero oculta la sugerencia de portada. Sociabilidad latente.

#### Amenazas y límites

- Una identidad por origen. Escritura transaccional con comprobación del estado anterior para evitar pérdidas entre pestañas. El reloj local puede alterar la cuota. No es un control de seguridad.
- El perfil del navegador puede leer el historial en claro. Usar origen dedicado y dispositivo de confianza. El navegador puede desalojar datos. Borrar no elimina copias descargadas.
- Copia binaria 9X01 (ASCII), sal de 16 bytes, IV de 12, texto JSON UTF-8 cifrado con AES-256-GCM y etiqueta final de 16 bytes. Clave derivada con PBKDF2 SHA-256, 600.000 iteraciones. No hay recuperación de frase. Validación y confirmación antes de sustituir. El cifrado no acredita autoría.
- Sólo recursos estáticos propios. Sin API, IA, sensores, ejecución de contenido, cuentas ni sincronización. El service worker almacena la aplicación. Cambiar la clave de caché al cambiar recursos. Métricas opcionales derivadas del diario completo, desactivables, descarga manual agregada. Los retornos D1/D7/D30 indican acciones y null indica día aún no alcanzado. El archivo puede revelar patrones de uso.
- Catálogo editorial de demostración, 12 fichas repetibles. Pendientes revisión de fuentes, ampliación para 30 días, validación de accesibilidad y piloto. Sin conclusiones de utilidad o retención.

#### Explicabilidad

«Per què aquesta descoberta?» desglosa el cálculo ganador del núcleo en puntos de afinidad ponderada, continuidad y penalizaciones. El desempate sigue la rotación diaria del catálogo. «Evolució» muestra las decisiones por tema del día UTC actual y los seis anteriores. Las barras se normalizan al tema más frecuente. Son recuentos de actividad que incluyen rechazos. Se reconstruyen desde el diario, sin cambiar el formato de copia ni activar exportaciones.

## Annex 5 · [Original](XEN.md)

### Xen Lab · ADR 02

Experimento independiente autorizado para medir iniciativa sin intervención. Rama sobre el MVP de #2. Sólo Go y datos sintéticos. Sin servicio persistente, conectores, usuarios, IA generativa, dinero o acciones externas. Se elige un reloj virtual acotado y selección de utilidad de un paso para aislar el efecto de adaptar preferencias. No implementa un planificador GOAP.

#### Reproducción

Desde la raíz, con Go actualizado y prefijos nuevos en una carpeta propia:

```sh
go run ./cmd/xen -days 180 -out mitad
go run ./cmd/xen -resume mitad.json -out any
go run ./cmd/xen -out continu
cmp any.json continu.json
go test -v ./cmd/xen
```

Abre any.html y pulsa Reprodueix. El selector permite avanzar por turnos, días o semanas y comparar ambos brazos. Conserva el JSON para reanudar. Sólo se aceptan registros canónicos v1 completos de hasta 365 días y 10 MB. Usa la misma semilla (-seed 1 por defecto). La reanudación reconstruye toda la memoria y compara cada byte antes de continuar. No acredita autoría. El historial y el visor son locales, sin cifrar. No contienen datos personales.

#### Reglas v1

Ocho decisiones por día, 100 créditos sin acumulación. En cada turno, lab/year.go calcula costes y utilidades según nueve rasgos y seis impulsos. Los impulsos modelan curiosidad, novedad, sociabilidad, consolidación, resolución y descanso. Las diez opciones son explorar o investigar en cada uno de tres territorios, encuentro simulado, archivar, abandonar una pista de menor interés o descansar. El descanso siempre es viable. −1 indica acción bloqueada. El orden de desempate usa una permutación PCG por semilla y turno. Cada registro incluye estado anterior, costes, puntuaciones y resultado.

El hábitat rota cada 60 días entre rendimientos de 85, 50 y 20 por ciento. El resultado depende del umbral local y de un sorteo común por turno. El Xen acerca su interés a 100 tras un acierto o a 0 tras un fallo, con paso entero determinado por plasticidad. El control mantiene los tres intereses en 50. Ambos conservan impulsos dinámicos. Confirmed cuenta pistas procesadas mediante la acción de investigar, sin verificación científica. Archived cuenta pistas procesadas que también se consolidaron.

#### Interpretación

Las temporadas favorecen aprender qué territorio es productivo. La regla de abandono también usa el interés y afecta a la métrica final. Analizar por separado hallazgos, procesamiento y coste. Las semillas varían azar y desempates dentro de un único modelo. No prueban utilidad humana, conciencia, evolución poblacional ni rendimiento en fuentes reales.

## Annex 6 · [Original](DIGEST.md)

### ADR 03 · Primer contraste con fuentes públicas

Objetivo experimental: descubrir bibliografía nueva para el propietario y reducir lecturas duplicadas. Separamos la selección humana de archivos del análisis local. La herramienta no descarga, programa consultas ni requiere cuentas. No modifica la PWA ni el laboratorio.

Guardar manualmente [cs.MA](https://rss.arxiv.org/rss/cs.MA) y [cs.AI](https://rss.arxiv.org/rss/cs.AI) como XML. Con Go 1.26.12 o posterior, ejecutar desde la raíz con rutas de archivos locales de confianza, sin comas:

```sh
go run ./cmd/digest -current ma.xml,ai.xml -out primera.html
go run ./cmd/digest -previous ma.xml,ai.xml -current ma2.xml,ai2.xml -out segona.html
```

Usar el mismo orden y cobertura en las dos capturas. Cada fichero requiere RSS de la categoría indicada, fecha RFC1123 con zona numérica, hasta 4 MiB y 2000 entradas con identificadores modernos. El informe no sobrescribe archivos. Se abre localmente y permite buscar por título, ID y tema. Sólo al pulsar un enlace se visita arxiv.org.

#### Interpretación y límites

- Una incorporación significa ausencia en la referencia seleccionada. No equivale a publicación reciente. Si falta una categoría, hay huecos temporales o se invierte el orden cronológico pueden aparecer falsas novedades.
- La primera aparición del ID sin sufijo de versión aporta el título. Se conservan las categorías coincidentes. Los cambios detectables se limitan al título tras normalizar espacios. No se comparan abstracts ni PDF.
- El orden descendente usa el número de temas detectados mediante expresiones regulares inglesas del título. Los empates conservan el orden de entrada. Es una heurística que puede equivocarse y no mide calidad científica.
- No se autentica el XML. Se extraen metadatos como datos inertes, se construyen enlaces únicamente a partir de IDs restringidos y se muestran títulos con textContent. No se conservan autores ni resúmenes en el informe. No publicar los archivos de entrada en Git.
- El paso a consultas automáticas requeriría aprobar origen, cadencia, privacidad, límites de consumo y condiciones de uso. Licencia del proyecto pendiente.
