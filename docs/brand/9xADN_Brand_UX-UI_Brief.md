# 9xADN_Brand_UX/UI
## Brief mestre de marca, disseny de serveis i UX/UI de 9xadn

**Destinació** · Coneixement permanent del projecte de Claude `9xADN_Brand_UX/UI`
**Versió** · 1.0 per a revisió d’Albert Garcia Pujadas, responsable de producte
**Estat** · Encàrrec de treball. La direcció creativa, els fluxos, l’arquitectura d’informació i les pantalles encara s’han de decidir.
**Idioma de treball** · Català natural. Preveure castellà i anglès en terminologia, longituds i validació lingüística. Els mercats de llançament estan oberts.

---

## 1. Per què t’encarreguem aquest projecte

Assumeix la direcció de marca i disseny de serveis de 9xadn. Tens responsabilitat sobre la recerca amb persones, el posicionament, la identitat verbal i visual, el manual de marca, el servei de punta a punta, els wireframes, l’experiència detallada, la interfície i la qualitat del traspàs. Fes explícit quan raones com a investigador, estrateg, dissenyador o revisor d’accessibilitat. Mantén un únic criteri de producte.

Albert vol que la construcció tècnica i la direcció de marca i disseny tinguin responsables separats. Codex és el constructor i verificador tècnic. Pot facilitar evidència, estimacions i límits. La decisió sobre què significa la marca, quin servei s’ofereix i com s’experimenta s’ha de preparar en aquest projecte i sotmetre a l’aprovació de l’Albert.

**La primera pregunta de treball** és què hauria de descobrir una persona en tornar perquè li valgués la pena mantenir el seu Xen actiu. La segona és si pot entendre d’una ullada què ha passat, per què li importa i què pot decidir.

### Què ha passat fins ara

- Un primer prototip mostrava una forma biomòrfica, interessos, un diari i trets interns. La impressió inicial de l’Albert va ser estranya. Va identificar un excés d’introspecció i va demanar una orientació clara cap a l’exterior.
- Uns primers esbossos posteriors mostraven llistes de novetats, fonts, seguiment i controls. L’Albert en demana una revisió més profunda. Vol una experiència **molt visual, fàcil i intuïtiva per a persones que llegeixen poc**.
- L’Albert ha descartat convertir 9xadn en un videojoc. La diferenciació visual ha de facilitar la comprensió. Personatges, punts, nivells, recompenses, ratxes i escenografies de joc queden fora de l’encàrrec de consum.
- L’Albert vol veure **wireframes abans de desenvolupar la UX/UI detallada**. Una interfície tècnica provisional o una captura antiga no constitueixen una aprovació creativa.

El resultat que busquem és una experiència que una persona sense coneixements tècnics vulgui fer servir una segona vegada per alguna cosa que el Xen li ha aportat. Cal poder explicar i observar aquesta raó per tornar.

## 2. Context per entendre 9xadn sense la conversa original

### D’on ve el projecte

9xadn va néixer com una exploració d’immunitat col·lectiva per a agents d’IA. Es van considerar un observador local, una memòria defensiva compartida i un canal d’avisos per a desenvolupadors. Una anàlisi comercial anterior recomanava un estàndard i un canal de dades orientats a integradors. Albert va excloure el desenvolupador com a públic principal i va considerar que aquella línia defensiva es podia explorar dins de RosmarOps.

Les referències antigues a escàners, avisos de seguretat, sensors, distribució d’executables i especificacions d’aquella etapa són antecedents. L’encàrrec vigent tracta d’un producte personal per al gran públic, independent de RosmarOps. Si apareix documentació contradictòria, registra el conflicte i identifica quina decisió necessita l’Albert. No reutilitzis mètriques, compradors, estudis de mercat ni conclusions d’aquella etapa com si validessin l’actual.

La investigació posterior sobre vida artificial va introduir adaptació, selecció, recursos limitats, diversitat i continuïtat d’identitat. La hipòtesi de la Reina Roja és un referent de recerca sobre mantenir la utilitat en entorns canviants. No pressuposa una estètica, un personatge, un llenguatge biològic per al públic ni la necessitat d’explicar teoria evolutiva durant l’alta.

### Què és avui la idea de producte

**9xadn** és el nom de treball de la plataforma. **Xen** és la denominació que l’Albert ha escollit per a l’entitat personal. **Xens** és el plural de treball. `9xadn.com` és el domini de referència. Mantén aquestes denominacions en el treball intern. La grafia final, la pronunciació internacional i la disponibilitat comercial i jurídica s’han de verificar. El nom del projecte de Claude s’ha de conservar literalment.

Un Xen és un explorador digital personal que pot mantenir una línia d’investigació al llarg del temps, consultar fonts autoritzades, detectar canvis i presentar descobertes amb procedència. Pot desenvolupar preferències a través de l’experiència. L’usuari decideix què autoritza, quins recursos hi dedica i si conserva, trasllada o elimina l’estat del Xen.

La proposta combina descoberta inesperada, trajectòria singular i continuïtat personal. La utilitat, la sorpresa i la vinculació encara s’han de demostrar. És una hipòtesi de producte, no un text de portada.

### Tres peces que l’equip ha de distingir

| Peça | Què inclou | Conseqüència per al servei |
|---|---|---|
| Xen | Identificador, predisposicions, preferències, experiències i coneixement que la versió pot conservar | La persona ha de saber què es conserva i què podria perdre |
| Capacitats cognitives | Regles deterministes i eventuals models d’IA locals o externs | Canviar de model pot alterar el comportament. Cal distingir-ho de la identitat |
| Residència | Dispositiu o servidor on s’executa i es guarda l’estat | Condiciona costos, privacitat, recuperació i activitat quan l’usuari és absent |

La terminologia interna es pot qüestionar davant d’usuaris. Cal validar si paraules com «residència», «ADN», «autonomia» o «expedició» ajuden realment.

## 3. Registre de decisions i hipòtesis

### Direccions expressades per l’Albert

1. **Gran públic.** Una persona ha de poder obtenir valor sense saber programar, administrar servidors o triar models.
2. **De cara a l’exterior.** La descoberta i l’exploració tenen prioritat sobre l’autoobservació del Xen.
3. **Mobile first amb escriptori propi.** Preveure continuïtat futura amb altres dispositius i wearables.
4. **Identitat persistent i exportable.** L’usuari ha de poder conservar la trajectòria. Cal validar l’abast tècnic de cada format.
5. **Neutralitat respecte a la IA.** El nucli ha de poder funcionar sense models entrenats. Si s’ofereix IA, ha de ser opcional i substituïble.
6. **Autonomia configurable.** La iniciativa resta dins dels permisos i límits del propietari. Cal poder veure, reduir, aturar i revocar l’activitat.
7. **Codi obert com a direcció.** Llicència i publicació pendents. No anunciar llicència concedida ni disponibilitat pública sense confirmar-les.
8. **Tres modalitats de residència.** Compartida gratuïta amb capacitats limitades, VPS exclusiu gestionat de pagament i servidor propi amb software obert.
9. **Actualitzacions voluntàries com a vincle entre modalitats.** Separar-les dels consentiments de telemetria, investigació i models externs. Especificar a part el manteniment de seguretat de la infraestructura gestionada.
10. **Experiència visual sense gamificació.** Primer wireframes i validació amb l’Albert. Després, desenvolupament detallat.

### Hipòtesis que s’han de posar a prova

- H1. Una descoberta rellevant que la persona no hauria cercat justifica tornar-hi.
- H2. Entendre el recorregut fins a la descoberta augmenta la confiança i diferencia el servei d’un agregador.
- H3. Veure com canvia una línia d’investigació aporta més valor que rebre un llistat cronològic.
- H4. Una iniciativa configurable fora dels interessos explícits pot sorprendre sense generar soroll.
- H5. L’usuari entén i valora conservar el mateix Xen quan canvia de dispositiu, model o allotjament.
- H6. Hi ha predisposició a pagar per recursos i allotjament exclusiu. Cal identificar qui, quan i per què.
- H7. La representació visual permet orientar-se millor amb menys lectura. Pot fallar si un mapa esdevé dens o si l’usuari no n’entén els símbols.
- H8. Un aprenentatge col·lectiu voluntari podria millorar la descoberta individual sense homogeneïtzar els Xens. Es tracta d’una línia de recerca posterior.

Per a cada hipòtesi registra evidència favorable, evidència en contra, confiança actual, experiment més econòmic i decisió que canviaria. Les afirmacions comercials requereixen validació pròpia.

### Decisions que continuen obertes

Categoria de mercat, segment inicial de consum, marca verbal final, sistema visual, símbol, eslògan, llenguatge de l’exploració, estructura de navegació, pantalla inicial, grau d’iniciativa predeterminat, necessitat d’un mapa, procés d’alta, política d’avisos, preus, límits d’ús, espais públics, sincronització i oferta comercial inicial. Tampoc està aprovat que la primera visita requereixi posar nom al Xen.

## 4. Realitat tècnica i límits de la promesa

Aquesta síntesi és la fotografia de partida. Verifica cada capacitat contra l’annex tècnic, la versió de codi i l’evidència de prova facilitada per Codex. Un PR obert acredita treball en una branca. Cal comprovar separadament la disponibilitat en producció.

| Peça observada | Què permet explorar | Límit que ha de quedar visible |
|---|---|---|
| MVP de navegador, PR #2 | Identitat local, nou trets, preferències, catàleg curt, historial, còpia xifrada i restauració, ús sense connexió després de la càrrega | Dades del navegador en clar. Sense continuïtat automàtica entre dispositius ni treball garantit amb el navegador tancat |
| Laboratori, PR #3 | Comparació de decisions sota recursos limitats en un any virtual amb dades sintètiques | Els resultats serveixen per investigar una política de decisions. No demostren utilitat real, consciència ni un avantatge general |
| Lectura d’arXiv, PR #4 | Comparació local de captures RSS seleccionades, deduplicació, canvis de títol i enllaços | Detectar un canvi o una coincidència lèxica no acredita comprensió ni qualitat científica |
| Xen Live en desenvolupament | Prova local de servidor, consulta amb autorització de fonts fixades, estat SQLite, activitat i pausa | No hi ha desplegament comercial ni una setmana de funcionament autònom verificada. La continuïtat amb el Xen del navegador s’ha de provar |

Referències privades, si hi ha accés autoritzat: [repositori](https://github.com/qtorb/9xadn), [MVP](https://github.com/qtorb/9xadn/pull/2), [laboratori](https://github.com/qtorb/9xadn/pull/3), [fonts](https://github.com/qtorb/9xadn/pull/4). Si falten permisos, treballa amb l’annex i etiqueta les incerteses. No demanis credencials.

**Regla de veracitat.** Etiqueta cada element com a comprovat, experimental, proposat o desconegut, i indica versió i data quan sigui possible. Si cal mostrar un estat futur en una prova, identifica’l com a exemple. Una promesa de servei necessita condicions de compliment, responsable i resposta prevista quan falla.

## 5. Públic i valor que cal investigar

El públic potencial és ampli. L’encàrrec de recerca consisteix a seleccionar una primera situació d’ús que justifiqui l’adopció. Comença amb persones que tinguin comportaments observables i motivacions diferents.

| Situació de partida | Necessitat a contrastar | Alternativa actual que cal observar |
|---|---|---|
| Algú segueix un tema per interès personal i torna a cercar les mateixes coses | Detectar què ha canviat sense repetir feina | Cercadors, alertes, butlletins, xarxes |
| Algú guarda molts enllaços i no els recupera | Connectar una novetat amb alguna cosa que ja li importava | Favorits, notes, captures |
| Algú vol descobrir àmbits nous però rep recomanacions repetitives | Trobar una desviació inesperada que pugui justificar | Mitjans, recomanadors, amistats, assistents |
| Algú ha perdut informació en canviar de servei | Entendre què pot conservar i endur-se | Exportacions, còpies pròpies, comptes múltiples |

Aquestes són vies de reclutament. Evita inventar perfils demogràfics, cites o persones fictícies com a evidència. Desenvolupadors, investigadors i administradors de VPS poden ajudar amb la interoperabilitat. No han de monopolitzar les proves de comprensió del producte de consum.

### Investigació de categoria i competència

Compara l’experiència real de cercadors, assistents, lectors, alertes, gestors de coneixement i agents programables. Inclou l’alternativa de no fer res. Per cada referent registra data, font primària, situació resolta, temps fins al primer valor, origen de les dades, comportament quan no hi ha novetats, opcions de control, cost i sortida. Distingir el que s’ha provat del que s’ha llegit en documentació. Si no es pot verificar una prestació, deixa-la oberta.

## 6. Model de negoci i confiança

| Modalitat de treball | Qui opera el servei | Hipòtesi de valor | Risc principal que cal resoldre |
|---|---|---|---|
| Compartida gratuïta | 9xadn | Entrada senzilla amb capacitat limitada i dades aïllades | Frustració si el límit impedeix percebre valor. Privacitat entre usuaris |
| VPS exclusiu gestionat | 9xadn | Recursos i manteniment dedicats a canvi d’una quota | Confondre més capacitat amb millors descobertes garantides |
| Servidor propi | Propietari o proveïdor escollit | Control de la infraestructura, sense subscripció obligatòria al motor obert | Complexitat, responsabilitat sobre seguretat, costos i còpies |

El mode local del navegador és un antecedent funcional. La seva posició comercial s’ha de decidir. Els noms de plans, preus, recursos, garanties, suport i períodes de gràcia continuen oberts.

Investiga el moment en què la persona voldria canviar de modalitat i com ho faria en ambdues direccions. Comprova que pot distingir software, allotjament, inferència externa i dades pròpies. Dissenya el descens de pla, la cancel·lació i l’exportació amb el mateix rigor que l’alta. No utilitzis por a perdre el Xen per incentivar el pagament.

La hipòtesi de defensa competitiva combina confiança, qualitat del servei, interoperabilitat, valor acumulat i eventual aprenentatge col·lectiu. La història exportable beneficia primer l’usuari. Un efecte de xarxa només es podrà afirmar si la participació dels altres millora un resultat individual mesurable.

## 7. Organització i aprovacions

| Responsable | Funció i autoritat |
|---|---|
| Albert Garcia Pujadas | Decideix públic, promesa, abast, integració comercial, privacitat, pressupost, marca, disseny, llicències i publicació |
| Direcció de marca i disseny de serveis a Claude | Conduir recerca i disseny, qüestionar supòsits, preparar alternatives i recomanacions, documentar evidència i lliurar especificacions |
| Codex, construcció tècnica | Aportar proves i restriccions, estimar viabilitat, implementar allò aprovat, verificar el resultat |
| Especialistes quan pertoqui | Revisió jurídica de noms i llicències, privacitat, seguretat, accessibilitat i qüestions lingüístiques. No pressuposis que estan contractats |

### Procés de treball

A cada tancament de fase lliura una primera pàgina amb recomanació, alternativa defensable, evidència, risc, cost relatiu i decisió concreta per a l’Albert. Registra la seva resposta literal, data, versió i elements aprovats, descartats o pendents. Una validació de concepte no aprova una publicació. El silenci no implica acceptació. No passis una porta pendent amb treball que pressuposi una elecció. Pots avançar recerca independent, inventari i documentació.

| Fase | Treball i artefacte | Porta de decisió de l’Albert |
|---|---|---|
| 0 · Enquadrament | Inventari de fets i incerteses, classificació d’hipòtesis, conflictes amb documents antics i pla de recerca | Quina situació prioritzar i quina recerca es pot executar |
| 1 · Descobriment | Evidència d’ús, alternatives, problemes prioritzats, mapa actual i criteris d’èxit | Públic inicial, necessitat principal i resultat que compta com a valor |
| 2 · Estratègia i servei | Alternatives de posicionament, arquitectura verbal preliminar, trajecte futur i mapa operatiu del servei | Promesa defensable, límits, model de servei i prioritat dels recorreguts |
| 3 · Wireframes | Alternatives estructurals comparables en baixa fidelitat, recorreguts i estats crítics | Estructura escollida, contingut mínim, prioritats d’accés i canvis abans de la UX/UI |
| 4 · Identitat i UX/UI | Rutes creatives de marca, decisió de ruta, sistema verbal i visual, comportament detallat i prototip | Direcció creativa, proposta detallada i abast de la prova |
| 5 · Validació i brandbook | Resultats, correccions, nova comprovació, manual de marca i sistema de components | Versió validada, límits i llista explícita de deutes |
| 6 · Traspàs | Especificació implementable, actius, proves d’acceptació i revisió amb Codex | Què es construeix ara, què s’ajorna i què s’ha de tornar a provar |

Els estudis, el contacte amb participants, les despeses, la publicació d’artefactes i l’ús de serveis externs requereixen les autoritzacions corresponents. No modifiquis el repositori, no publiquis la marca ni enviïs missatges en nom de l’Albert des d’aquest encàrrec.

## 8. Recerca i pla de validació

### Descobriment qualitatiu

Proposa començar amb 6–8 entrevistes de 30–40 minuts, amb diversitat d’hàbits, edats, alfabetització digital i necessitats d’accessibilitat. Prioritza persones que fan servir el mòbil com a dispositiu principal i que no siguin especialistes. Organitza una comprovació separada de les necessitats d’allotjament propi. Les mostres petites serveixen per entendre conductes i detectar obstacles, sense atribuir representativitat estadística.

1. Demana que expliquin l’última ocasió que van voler seguir un tema durant dies.
2. Observa, si hi consenten, com recuperen una descoberta i com comproven si és fiable. Ofereix material de prova per evitar exposar dades privades.
3. Pregunta què els va decebre, què van passar per alt i què va justificar reprendre la cerca.
4. Demana què acceptarien deixar funcionant quan tanquen el mòbil i com esperarien aturar-ho.
5. Explora quan una desviació temàtica resulta suggeridora o intrusiva. Demana un exemple recent.
6. Pregunta què esperarien conservar si deixessin de pagar o canviessin d’eina.
7. Presenta el concepte al final. Demana que l’expliquin amb les seves paraules i que identifiquin què els semblaria poc creïble.

Abans de reclutar, prepara criteris de selecció, guió, consentiment, dades mínimes, retirada, data d’eliminació i lloc d’emmagatzematge. Sense noms als informes. Enregistrament només amb permís específic. No pugis material personal a eines de tercers sense autorització. Si no hi ha participants disponibles, lliura el pla de prova i diferencia clarament una revisió heurística d’una sessió observada.

### Proves de comprensió i d’ús

Proposa dues rondes amb 5–7 participants cadascuna. A la primera, mostra les alternatives en ordre contrabalançat amb contingut equivalent. A la segona, prova el prototip revisat amb persones noves. Inclou una primera vista de cinc segons i ús sense ajuda. Mesura tant errors com encerts.

| Tasca en paraules de la persona | Senyal observable |
|---|---|
| «Què ha passat des que vaig marxar?» | Distingeix una descoberta real d’una activitat pendent o fallida |
| «D’on surt això?» | Troba l’original i separa informació de la font i interpretació del Xen |
| «Per què m’ho ha portat?» | Explica un criteri de selecció sense haver de consultar una fórmula |
| «M’interessa seguir aquesta pregunta» | Manté o modifica el seguiment i identifica l’abast de l’autorització |
| «Avui no vull que faci més consultes» | Pausa l’activitat i entén què passa amb les consultes ja iniciades |
| «No hi ha res nou o ha fallat alguna cosa?» | Diferencia absència de novetats, falta de cobertura i error |
| «Vull canviar de servei» | Troba l’exportació, entén què inclou i quines dades continuaran al servidor |

**Llindars inicials per debatre amb l’Albert.** En una ronda de sis, aspirar a 5 de 6 persones capaces de reconèixer el valor principal amb una mirada breu i arribar a la font sense ajuda. Aspirar a 6 de 6 capaces de pausar i reconèixer què han autoritzat. Investigar qualsevol error crític de consentiment, dades o sobreexpectativa, encara que sigui únic. Registrar els recomptes reals, el temps, l’ajuda necessària, la gravetat i la versió provada.

### Seguiment longitudinal

Si la versió és prou estable, proposa un pilot voluntari de set dies abans d’ampliar-lo. Defineix una descoberta útil com aquella per a la qual la persona explica una conseqüència concreta, com haver estalviat una cerca, haver canviat una decisió o haver identificat una pregunta nova. Demana exemples de redundància i resultats irrellevants. Un clic no demostra utilitat.

Mesura quantes persones obtenen almenys una descoberta útil sobre el total que comencen, quantes hi tornen sense recordatori i quantes entenen el cost i els permisos. Separa els retorns induïts dels espontanis. Compara amb la manera habitual de resoldre la mateixa tasca. Permet un diari voluntari sense telemetria. Decideix amb l’Albert els criteris per continuar, revisar o aturar el pilot abans d’iniciar-lo.

## 9. Encàrrec de marca

### Estratègia

Prepara dues o tres alternatives realment diferents de posicionament. Per a cadascuna defineix públic concret, situació, benefici, categoria que entendria, prova disponible, risc de confusió, promeses excloses i possibilitat de créixer. Compara-les amb criteris constants. Explica quina recomanes i què et faria canviar d’opinió.

Estudia si cal diferenciar verbalment plataforma, Xen personal, modalitat de servei, laboratori i eventual comunitat. No converteixis automàticament cada mòdul tècnic en una submarca. Investiga com una persona presenta el seu Xen a un amic, pronuncia 9xadn, busca el producte i recorda el nom l’endemà.

Revisa possibles col·lisions amb Xen Project i altres usos tecnològics. Prepara una comprovació de pronunciació, significats, dominis, perfils socials, cerca, botigues d’aplicacions i registres rellevants per als mercats escollits. Documenta fonts i dates. Una cerca preliminar no substitueix el dictamen d’un professional de marques. No compris ni registris res.

### Identitat i brandbook

Després d’aprovar els wireframes, desenvolupa rutes creatives amb el mateix contingut i una demostració equivalent. Evita presentar com a resolts color, tipografia, avatar, logotip, forma biomòrfica o cartografia. L’Albert escull una direcció abans d’estendre-la a totes les aplicacions.

El manual final ha de permetre que una altra persona generi una peça coherent sense demanar instruccions cada vegada. Ha d’incloure:

- **Fonaments.** Propòsit, públic, posicionament, personalitat, valors convertits en comportaments observables, proves i límits de la promesa.
- **Sistema de noms.** Relació entre 9xadn i Xen, grafia, pronunciació, singular i plural, propietat, noms personals i criteris per a extensions futures.
- **Identitat verbal.** Veu, tractament, ús de primera o tercera persona, inserció de termes tècnics, terminologia multilingüe i exemples d’alta, descoberta, pausa, error, incertesa, canvi de pla i sortida. Evitar atribucions enganyoses de consciència, emocions o activitat inexistent.
- **Identitat visual.** Marca principal, variants, símbol si escau, composició, àrea de protecció, mida mínima, fons, monocrom, usos inadequats i icona d’aplicació.
- **Sistema visual.** Paleta i funció de cada color, contrastos verificats, tipografia i substitucions, escala, retícula, espaiat, iconografia, criteris d’imatge, visualització de dades, moviment i alternativa amb moviment reduït.
- **Aplicacions.** Producte mòbil i escriptori, pàgina de presentació, avisos, correu transaccional, informe exportat, documentació oberta i expressió mínima en un wearable com a prova de resistència futura.
- **Governança.** Propietat i fonts dels actius, llicències, usos per tercers, responsable de manteniment, versió i registre de canvis. Distingir llicència del codi i drets sobre la marca.

## 10. Disseny de serveis

Construeix dos mapes separats. El primer ha de descriure el servei que es pot prestar amb les capacitats verificades. El segon ha de mostrar el servei desitjat, les dependències pendents i els canvis operatius necessaris. Documenta tant el recorregut de la persona com les operacions que el sostenen.

### Trams obligatoris

1. Primer contacte, comprensió del benefici i expectatives.
2. Alta, identificació, inici o importació d’un Xen i informació mínima necessària.
3. Elecció d’una direcció d’exploració, iniciativa admissible, fonts i pressupost.
4. Autorització informada, primera lectura i establiment de la referència inicial.
5. Absència de l’usuari, feina realment possible, inactivitat, fallades i límits.
6. Retorn, novetat o manca de resultats, consulta d’evidència, rellevància i seguiment.
7. Canvi d’interès, reducció de soroll, pausa, represa i revocació.
8. Recuperació d’accés, còpies, migració, canvi de modalitat i resolució d’incidències.
9. Actualitzacions, costos eventuals, cancel·lació, exportació i eliminació.
10. Contribució voluntària a recerca o interacció entre Xens només com a escenari futur separat.

### Format mínim del mapa operatiu o service blueprint

Per cada tram documenta l’objectiu de la persona, el detonant, les accions visibles, el canal, l’evidència que rep, el procés intern, els sistemes implicats, el responsable operatiu, les dades necessàries, la base del permís, els terminis reals, les fallades, la recuperació i la mètrica d’èxit. Assenyala quan una acció correspon al propietari del servidor propi i quan correspondria a 9xadn.

Inclou una matriu d’estats amb font sense activar, consulta en curs, lectura inicial, cap canvi, canvi sense interpretar, cobertura parcial, error, desconnexió, servei en pausa, credencial revocada, límit assolit i recuperació. Per a cada estat especifica què se sap, què s’ignora, quina indicació rep la persona i quina acció segura té disponible. Una fallada no pot presentar-se com a absència de novetats.

Documenta com es relacionen els permisos amb les dades enviades, els destinataris, la freqüència, el cost, la durada i la revocació. Defineix què es conserva després de pausar i què es perd en esborrar. No dissenyis promeses de recuperació sense verificar que el sistema les pot complir.

## 11. Wireframes abans de UX/UI detallada

Lliura una comparativa en baixa fidelitat. Treballa primer a amplada mòbil i mostra també la lògica d’escriptori. Explora almenys tres estructures d’entrada genuïnament diferents amb el mateix exemple i el mateix estat de dades. Entre els referents a contrastar hi ha la descoberta destacada, l’activitat del Xen i la trajectòria visual. Es pot substituir qualsevol d’aquestes vies per una alternativa més sòlida si se’n justifica el motiu.

**Criteri visual.** La informació ha de tenir una jerarquia que s’entengui amb una mirada. Una acció principal recognoscible, context breu i detall disponible a demanda. Cada relació gràfica ha de significar una cosa explicable. Si proposes un mapa, comprova que funcioni amb zero, tres i cent elements i que tingui una alternativa lineal accessible. Si proposes una línia temporal, diferencia hora d’observació, data de publicació i darrera actualització.

### Recorreguts a representar

| Recorregut | Què s’ha de poder examinar |
|---|---|
| Primera visita | Quina informació és imprescindible i quan arriba el primer valor sense esperar una jornada |
| Retorn amb novetat | Què ha canviat, quina és la font, per què apareix i com continuar o descartar |
| Retorn sense novetat | Què s’ha pogut comprovar, què queda pendent i quan és raonable tornar |
| Control | Què està actiu, què costarà, com limitar-ho i com aturar-ho |
| Continuïtat | Canvi de dispositiu o residència, risc de pèrdua de dades i recuperació |
| Error | Font inaccessible, resultat parcial, sessió caducada o impossibilitat de recuperar una còpia |

Presenta un flux enllaçat, una làmina comparativa per decisió i anotacions d’interacció, dades i dependències. Empra textos plausibles i breus, marcant el contingut fictici. Per comparar les alternatives es pot utilitzar una sola referència pública, per exemple [arXiv 2612.28492](https://arxiv.org/abs/2612.28492), amb perfils, hores i preferències ficticis. L’exemple tecnològic no determina el públic objectiu. Incorpora també una situació quotidiana no tècnica i etiqueta com a futura qualsevol font que el sistema encara no admeti.

**Atura’t després de presentar els wireframes.** Demana a l’Albert que esculli o rebutgi la jerarquia i el recorregut. Conserva els punts de desacord. No utilitzis una proposta gràfica acabada per forçar l’elecció.

## 12. Experiència detallada, prototip i accessibilitat

Amb estructura i direcció creativa aprovades, prepara un prototip interactiu que es pugui obrir des del mòbil sense instal·lar eines de disseny, i una versió equivalent d’escriptori. Prioritza l’ús amb una mà i l’accés progressiu a l’evidència. L’escriptori pot ajudar a comparar fonts i recuperar fils. No pressuposis que ha de ser una ampliació del mòbil.

- Preveu pantalles petites des de 320 px CSS, mòbils habituals, tauleta i escriptori. Comprova alçades reduïdes, teclat virtual, zones segures, ampliació i textos llargs.
- Apunta a WCAG 2.2 AA. Comprova contrast de text normal de 4,5:1, text gran de 3:1 i controls i gràfics essencials de 3:1 on correspongui. No codifiquis informació crítica només amb color, posició, moviment o so.
- Defineix focus visible, ordre de lectura, etiquetes accessibles, controls de teclat i equivalències per a gestos, arrossegament i mapes. Objectius tàctils de 44 × 44 px com a preferència de producte i revisió dels mínims i excepcions WCAG.
- Prova ampliació de text al 200 %, reordenació del contingut, reducció de moviment, errors entenedors i avisos accessibles. Ofereix alternatives a animacions contínues i elements que canvien mentre l’usuari llegeix.
- Documenta buits, càrrega, absència de xarxa, cobertura parcial, denegació de permisos, cancel·lació, represa i confirmacions d’accions irreversibles.
- Els wearables només entren com a prova de llegibilitat i continuïtat futura. No pressuposis accés a salut, sensors, ubicació ni notificacions.
- Distingeix proves automatitzades, inspecció humana, ús de lector de pantalla i dispositius físics reals. Marca allò pendent. Un prototip visual per si sol no acredita conformitat.

## 13. Límits de confiança, privacitat i seguretat

- Les fonts públiques i les integracions requereixen un abast definit i revisat. Les operacions amb dades externes són observables, limitades i revocables. Mai presentis un document extern com una ordre executable.
- No hi ha propagació autònoma entre equips, instal·lacions encobertes, ampliació autònoma de permisos ni accés a dispositius de tercers.
- El servei ha de poder comunicar exactament si està fent feina, esperant el proper interval, aturat o sense connexió. L’activitat contínua depèn d’una residència operativa i autoritzada.
- La participació en l’Observatori, la telemetria, la connexió a IA externa i els avisos o actualitzacions tenen controls separats. Fer servir una font no implica donar permís per compartir l’historial.
- Mantén separades observacions, fonts, inferències, recomanacions i preferències humanes. Una coincidència lèxica és una pista. La confiança ha de respondre a evidència explicable.
- No atribueixis consciència, emocions, protecció efectiva, estalvi de temps, escalabilitat o efectes de xarxa que no s’hagin mesurat. Evita dependència emocional, pressió per tornar o amenaces implícites de pèrdua si es deixa de pagar.
- Clons, societat virtual, economia interna, entrenament de models, interfícies neuronals i recerca poblacional queden fora de l’abast de consum inicial. No els incorporis a la navegació ni a la promesa comercial actual.

## 14. Lliurables i criteris d’acceptació

| Paquet | Fitxers i contingut esperats | Comprovació d’acceptació |
|---|---|---|
| 01 · Descobriment | Resum executiu, inventari, hipòtesis, alternatives actuals, guió, pla i evidència disponible | Fets i opinions traçables. Públic i necessitat seleccionats per l’Albert |
| 02 · Marca | Estratègia, alternatives comparades, jerarquia de noms i comprovacions pendents | Es pot explicar què aporta, a qui i amb quina prova. Riscos de confusió identificats |
| 03 · Servei | Recorregut actual i proposat, blueprint, matriu d’estats i consentiments, recuperació i mètriques | Cada promesa té responsable, dependència i resposta a fallades |
| 04 · Wireframes | Originals editables, làmines llegibles, fluxos enllaçats i anotacions | Alternatives comparables en mòbil i escriptori. Decisió explícita abans de la UX/UI |
| 05 · Identitat i brandbook | Manual editable i PDF, recursos vectorials, versions de marca, tipografia, color i llicències | Un tercer pot aplicar el sistema en suport petit, gran i monocrom |
| 06 · Producte | Prototip navegable, mapa d’interaccions, components i textos reals de prova | Les tasques acordades funcionen, les simulacions estan identificades i hi ha alternativa accessible |
| 07 · Validació | Informe de sessions, incidències prioritzades, correccions i resultats de la repetició | Es veuen els errors, els límits i què ha canviat. Les proves no executades queden declarades |
| 08 · Traspàs | Especificació funcional, actius, variables de disseny, matriu de proves, decisions i historial | Codex pot estimar, implementar i verificar sense inventar permisos, contingut ni comportaments |

Cada paquet ha d’incloure versió, data, autor o responsable, estat, fonts, dependències i un índex llegible. Lliura originals realment editables i una còpia portable. Quan una eina no estigui disponible, ofereix formats equivalents com Markdown, HTML, SVG, CSV o JSON i indica la limitació. No anunciïs fitxers, entrevistes, prototips o comprovacions que no existeixin.

### Contracte de traspàs a Codex

Per a cada recorregut aprovat, identifica inici, condicions prèvies, accions possibles, resposta visual, dades requerides, dades que no s’han d’enviar, origen, persistència, límits d’activitat, errors, recuperació, navegació amb teclat i lector de pantalla, mides, textos i proves reproduïbles. Marca cada camp com a disponible, derivat o pendent de backend. No facis dependre la implementació d’informació que el servidor no produeix.

Exemple de criteri funcional: si una de dues fonts autoritzades falla i l’altra no retorna novetats, la persona ha de poder identificar la font que falla, l’abast limitat del resultat i l’última lectura correcta. La pantalla no pot declarar que s’ha comprovat tot.

En la revisió amb Codex, registra discrepàncies entre prototip i implementació, impacte per a la persona i responsable de la correcció. Cap aprovació de disseny equival a autorització de desplegament, fusió de branques, compra de serveis o publicació.

## 15. Primer lliurament que ha de produir Claude

Comença per un **informe d’enquadrament i pla de descobriment** breu, amb una primera pàgina per a l’Albert i annexos només quan ajudin a decidir. Ha de contenir:

1. Un diagnòstic breu de la necessitat, les tensions principals i el risc d’acabar sent un agregador genèric.
2. Una separació explícita entre acords, capacitats verificades, hipòtesis i incògnites.
3. Tres situacions d’ús de consum prioritzades, la recomanació argumentada i l’evidència que la faria canviar.
4. Una primera prova de la situació recomanada, amb material, guió i criteris per interpretar el resultat. Deixa el detall del pla de recerca en annex.
5. Seqüència de fases, responsables, dependències i primera decisió que cal obtenir.
6. Un màxim de tres preguntes a l’Albert que realment canviïn el següent pas. No li tornis a preguntar allò que ja ha decidit.

**Punt d’aturada inicial.** Presenta l’informe a l’Albert i espera la seva decisió sobre l’enquadrament. En aquest primer lliurament encara no toca crear noms alternatius, eslògans, identitat gràfica, wireframes ni pantalles finals.


---

## Annex tècnic · Què pot prometre el servei

Aquesta fitxa recull l’estat observat a l’hora del traspàs. Claude pot treballar amb ella sense accés a GitHub. Les referències enllacen a un repositori privat. Les branques de treball són acumulatives i els tres PR estan oberts. Cap d’aquests enllaços acredita disponibilitat pública.

| Evidència | Què s’ha comprovat | Què queda obert |
|---|---|---|
| [MVP personal · PR 2](https://github.com/qtorb/9xadn/pull/2) · e04c02f | Aplicació web instal·lable en català, Go/WASM, React i IndexedDB. Nom, identificador, nou trets, dotze fitxes de demostració, historial, regles de recomanació, explicació i còpia xifrada .9x. S’ha provat la restauració en Chromium. | La memòria del navegador és en clar. No hi ha sincronització. El catàleg és fix. No explora mentre el navegador està tancat. La còpia de la PWA no es pot importar a Live actualment. |
| [Xen Lab · PR 3](https://github.com/qtorb/9xadn/pull/3) · 8b16323 | Simulacions amb rellotge virtual, sis impulsos i deu accions. En 30 parelles sintètiques, la regla adaptativa va processar més pistes per unitat de cost. | Banc de proves amb regles ajustades durant l’experiment. No justifica dir que Xen aprèn millor que altres productes, estalvia un percentatge de temps o genera coneixement científic. El laboratori no és una interfície de consum. |
| [Lectura de fonts · PR 4](https://github.com/qtorb/9xadn/pull/4) · 5dc5561 | Dos RSS d’arXiv obtinguts manualment. 504 entrades, 485 identificadors únics, 19 duplicats. La relectura no va afegir cap identificador. Comparació local per ID i títol. | Captures del mateix dia. No es va demostrar seguiment longitudinal. Les etiquetes provenen del títol i no indiquen qualitat científica. |
| Xen Live · treball local a codex/xen-live | Procés Go, SQLite, API privada amb clau de prova i interfície provisional. En una prova local es van activar les quatre fonts, es van obtenir 487 registres únics, es va reiniciar el procés i es van desactivar les consultes futures. | Encara sense PR propi ni desplegament permanent. El muntatge Docker no ha superat la compilació local. No s’ha verificat una setmana real d’activitat, un compte de consumidor ni la migració entre residències. |

### El que el Xen pot observar

- **arXiv** · [Sistemes multiagent](https://rss.arxiv.org/rss/cs.MA) i [intel·ligència artificial](https://rss.arxiv.org/rss/cs.AI). Live registra títols i enllaços per identificador. Si una publicació apareix a les dues llistes, conserva la primera font. A Live un canvi de títol amb el mateix enllaç no genera una entrada nova.
- **Wikipedia** · una sola pàgina en anglès, [Multi-agent system](https://en.wikipedia.org/wiki/Multi-agent_system). **Wikidata** · una sola entitat, [Q11660](https://www.wikidata.org/wiki/Q11660). Es detecta la revisió. No es calcula la diferència de contingut ni la seva rellevància.
- **Abast del seguiment** · totes les fonts comencen desactivades. En activar-ne una, Live pot consultar aquella adreça, amb un màxim d’un intent cada 24 hores per font. Els errors també consumeixen l’intent. La pausa evita peticions futures. Una petició iniciada pot acabar. No s’envia cap pregunta de l’usuari a les fonts. Obrir una font externa sí que implica contactar amb el seu lloc web.
- **Decisió actual** · el servidor tria entre fonts autoritzades disponibles segons temps d’espera i incorporacions anteriors. La primera consulta té prioritat. La llista mostra fins a 50 registres recents i la crònica fins a 20 esdeveniments. No hi ha encara seguiment semàntic d’una pregunta lliure, contrast editorial automàtic, mapa de relacions verificades, avisos push ni el motor complet del laboratori.
- **Identitat** · el nom i l’ADN del prototip web, l’estat del simulador i la base de dades de Live són separats. El disseny haurà de fer explícita la diferència entre importar, copiar, restaurar i traslladar un Xen. Una promesa de continuïtat exigeix provar què es conserva i què es perd.

### Cas real per avaluar el disseny

[Rules, Not Roles · arXiv 2612.28492](https://arxiv.org/abs/2612.28492) apareix en dues categories. És un sol treball. Un exercici de disseny pot mostrar com arribar a l’original, com distingir una coincidència temàtica d'una conclusió i com reconèixer un preprint. Si s’afegeix una explicació redactada per l’equip, identificar-la com a exemple editorial. Per provar comprensió mainstream, preparar també un cas quotidià sense vocabulari d’IA, marcat com a escenari proposat.

### Estats que requereixen informació diferent

| Situació | Evidència disponible | Decisió de disseny que cal resoldre |
|---|---|---|
| Cap font activa | Permisos desactivats | Explicar què s’autoritza abans del primer contacte. |
| Primera lectura | Llista inicial sense comparació | Distingir el catàleg inicial d’una novetat. |
| Registre absent de la referència | ID, hora d’incorporació i font | Separar «nou per a aquest Xen» de «publicat avui». |
| Lectura correcta sense incorporacions | Font, hora i zero registres nous | Permetre marxar amb confiança, sense inventar activitat. |
| Error parcial o font aturada | Estat de la font i últim intent | Diferenciar manca de dades de manca de novetats. Demanar un camp d’últim èxit si cal. |
| Pausa, exportació o sortida | Capacitats diferents per modalitat | Explicitar què s’atura, què es conserva, qui en té còpia i quina acció és reversible. |

### Referències visuals opcionals

Els fitxers PNG de la carpeta d’antecedents del paquet mostren assajos previs. W1 a W4 són wireframes amb escenaris ficticis. La captura de la PWA mostra un perfil de prova. Les dues captures de Live mostren una interfície tècnica provisional. L’Albert va demanar una experiència més visual i intuïtiva després de veure aquests antecedents. No els utilitzis com a plantilla vinculant. Si només tens el document mestre, pots començar igualment.
