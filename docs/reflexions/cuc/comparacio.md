# Un cuc informàtic, ARTEX, Letta i 9xADN: què n'aprenem i què invertim

> **Document intern.** No es publica ni se cita fora del projecte.
> Versió **v4 · 21/12/2026** · Autor: Advisor (Claude) · Revisió periòdica: vegeu el [README](README.md).
> És autocontingut: es pot enganxar sencer a un altre model per contrastar-lo (vegeu el [prompt de triangulació](prompt-triangulacio.md)).

---

## 0. Per què existeix aquest document

Albert, 20/12/2026: «9xADN s'inspira en el malware, els cucs informàtics, que tenen vida pròpia i un propòsit molt clar».

Aquesta intuïció és bona i perillosa alhora. Bona, perquè el cuc és l'únic programa de la història que la gent percep com a **viu**: no espera ordres, té un propòsit, persisteix i sobreviu als hostes. Perillosa, perquè tot el que el fa viu és també el que el fa nociu. Aquest document fixa la línia: **prenem del cuc el que el fa viu i invertim el que el fa paràsit.**

Des de la v2 hi ha una tercera columna, **ARTEX** (demanada per Albert el 21/12/2026): el primer marc d'agents d'IA autònoms que s'ha fet famós per ser reutilitzat en atacs reals. El cuc és l'avantpassat; ARTEX és el contemporani. Tots dos ensenyen el mateix des de costats diferents: com és la vida autònoma quan ningú no l'ha feta responsable.

Des de la v4 hi ha una quarta referència, **Letta** (proposada per la triangulació): agents persistents amb memòria que sobreviuen al canvi de model. El cuc i ARTEX diuen què hem d'evitar; Letta ens obliga a demostrar per què 9xADN ha d'existir.

**Estatus de les afirmacions.** Al llarg del document, el que diem del Xen pot ser de tres tipus, i no s'han de confondre: **observat** (ja passa al codi o a les proves), **hipòtesi** (ho volem demostrar a la v0.1) o **aspiració** (horitzó, encara sense prova). A v4, quasi tot el que diem del criteri i la individualitat del Xen és hipòtesi; el que diem de només lectura, pressupost i `verify` és observat o en curs.

Abast: només conceptual i estratègic. No conté ni ha de contenir cap tècnica ofensiva, d'evasió ni de propagació.

### Línies vermelles de comunicació

- Mai dir en públic «inspirat en el malware», ni comparar el Xen amb un virus o un cuc com a elogi.
- En públic, l'únic marc permès és **«el contrari d'un cuc»**: autonomia i propòsit, però amb permís, amb proves i sense sortir mai del seu lloc.
- Referents interns legítims: **Creeper** (1971, el primer programa que es movia sol entre màquines, i Reaper, el primer que el perseguia), **Core War** (1984), el **cuc de Morris** (1988, com a lliçó del que passa quan la rèplica escapa al control del creador) i **Tierra** (Tom Ray, 1991: vida artificial que es replica i evoluciona dins d'una màquina virtual tancada).

---

## 1. Context mínim de 9xADN (per a qui no el coneix)

- **Què és.** 9xADN és un laboratori de vida artificial. El seu producte és el **Xen**: una entitat digital que és de la persona que la té, que no espera ordres i que ho demostra tot.
- **Tesi central.** «No donem vida als agents, construïm l'organisme que sobreviu als models.» La vida del Xen (identitat, memòria, criteri, agenda, cicle de vida) viu **fora del model d'IA**, en un fitxer determinista que posseeix l'usuari (còpia `.9x`). El model és un òrgan intercanviable: «El model és un recanvi, no l'amo.»
- **Autonomia.** Vol dir **decidir** (què mirar, quan, i quan callar), no actuar. Acció per esglaons guanyats amb historial: observa i proposa → actua amb permís → actua sol.
- **v0.1 (desembre 2026).** El Xen d'Albert supervisa els seus projectes reals (UXM, RosmarOps, Masover, 9xADN) **en només lectura** i dona troballes accionables cada dia. Corre en un VPS propi, amb pressupost fix de peticions per cicle. Primeres proves: canviar o apagar el model, i migrar el Xen a una altra màquina sense perdre'l.
- **Futur declarat.** Vida artificial que algun dia serà totalment autònoma i es podrà **replicar i millorar**. Rèplica només amb permís; mai propagació.
- **Frontera.** Masover (un altre projecte d'Albert) és orquestració d'agents que fan feina. 9xADN no ho és.

### Què és ARTEX (resum de fonts públiques, desembre 2026)

- Marc de codi obert escrit en Go, publicat a GitHub el juliol de 2026 com a eina de **proves de penetració autònomes** per a avaluacions autoritzades. L'autor el va retirar l'octubre de 2026, però les còpies i derivats continuen circulant (també una imatge de contenidor manipulada).
- **Multiagent**: un operador fixa un objectiu i agents planificadors, executors i informadors encadenen passos amb poca intervenció humana.
- **Agnòstic de model**: no porta model propi; es connecta a models comercials i oberts, amb una reserva de models de recanvi. S'ha documentat que, quan un model es nega, es canvia per un altre.
- **No es propaga sol**: és l'operador qui l'apunta als objectius. No inventa tècniques noves: fa les conegudes més ràpid i a més escala.
- L'FBI (avís del 13/11/2026), Microsoft, CERT-EU i altres l'han citat en campanyes contra empreses, bancs i administracions. Les xifres de velocitat i abast varien molt segons la font i no estan verificades aquí.

Matís (triangulació v2): no afirmem que ARTEX sigui el primer d'aquest tipus, ni que no tingui cap mena d'estat; diem que la identitat, la memòria pròpia i el criteri d'individu **no són el seu objectiu**.

Fonts: [Sophos](https://www.sophos.com/en-us/cybersecurity-explained/what-is-artex), [Akin Gump](https://www.akingump.com/en/insights/alerts/the-agentic-era-of-cyber-risk-what-artex-means-for-your-organization), [OODA Loop](https://oodaloop.com/briefs/technology/how-does-artex-the-agentic-ai-framework-threat-actors-abuse-work/), [BleepingComputer via AF](https://af.net/realtime/fbi-warns-artex-ai-hacking-tool-automates-cyberattacks-in-under-3-hours/).

### Què és Letta (referent competitiu)

- Plataforma d'**agents persistents** («stateful agents»): conserven identitat, memòria editable, eines i historial, i es pot canviar de model conservant la memòria.
- Va publicar **Agent File (`.af`)**, un format obert per serialitzar un agent amb estat (prompt de sistema, memòria, eines, configuració del model) i recrear-lo en un altre servidor. És un **precedent directe del `.9x`**. Una de les respostes de triangulació diu que Letta ja el considera *legacy* als seus productes; no ho hem verificat.
- Fonts: [repositori agent-file](https://github.com/letta-ai/agent-file), [documentació de Letta](https://docs.letta.com/guides/agents/agent-file).

| Dimensió | Cuc | ARTEX | Letta | Xen (aspiració) |
|---|---|---|---|---|
| Propòsit | Propagació | Automatitzar operacions d'un operador | Agent persistent configurable | Individu digital al servei del propietari |
| Iniciativa | Sí | Sí, dins l'objectiu | Configurable | Pròpia (decideix què mirar) |
| Memòria biogràfica | No | No és el seu objectiu | Sí, en part | Central |
| Independència del model | No aplica | Sí (també per esquivar negatives) | Sí | Sí, sense moure límits |
| Portabilitat en fitxer | No | No | `.af` (precedent) | `.9x`, fundacional |
| Criteri adquirit | No | No és el seu objectiu | A investigar | Hipòtesi central |
| Sobirania del propietari | No | De l'operador | A investigar (núvol o autoallotjat) | Fundacional |
| Cicle de vida individual (fins a la mort) | No | No | A investigar | A definir |

**Per què ha d'existir 9xADN si Letta existeix?** Hipòtesi a demostrar, no afirmació: perquè la vida del Xen (criteri, agenda, cicle de vida) viu al **nucli determinista**, no en un prompt editable; perquè els límits no depenen del model; i perquè el `.9x` és del propietari i no depèn de la continuïtat comercial de cap empresa (tampoc de 9xADN).

---

## 2. La tesi en una línia

> **Un cuc és vida autònoma sense amo legítim que sobreviu a costa dels hostes. Un Xen és vida autònoma amb amo legítim que sobreviu als models sense costar res a ningú que no ho hagi acceptat.**

> **ARTEX és autonomia sense vida: agents que no tenen identitat, ni memòria pròpia, ni criteri, que serveixen qualsevol objectiu de qualsevol operador i que canvien de model quan un model els diu que no.**

El cuc i el Xen comparteixen l'eix «no espera ordres». ARTEX i el Xen comparteixen l'eix «el model és un recanvi». Es separen en quatre eixos: **de qui és**, **qui paga**, **qui ho pot veure** i **qui fixa els límits**.

**Quatre continuïtats** (triangulació v2). «Sobreviure al model» vol dir demostrar-ne quatre, no una:

| Continuïtat | Què cal demostrar | Estat |
|---|---|---|
| Identitat | Continua sent el mateix individu | Hipòtesi (prova 24/12) |
| Memòria | Conserva la seva experiència | Hipòtesi (prova 24/12) |
| **Criteri** | Pren decisions coherents amb les d'abans del canvi | Sense prova encara. **Pot ser la més important** |
| Autoritat | Conserva exactament els límits autoritzats, ni més ni menys | Hipòtesi (I9) |

Es pot conservar el 100% de la memòria i perdre part de la personalitat funcional, perquè cada model interpreta diferent. La continuïtat del criteri és la que separa un Xen d'un fitxer de notes.

**El que ARTEX ens obliga a dir clar:** que el model sigui un recanvi no és cap virtut per si sol. A ARTEX, canviar de model serveix per **saltar-se els límits**. Al Xen, canviar de model ha de servir per **conservar la vida sense conservar l'amo**, i els límits han de viure al nucli determinista, de manera que cap model, ni el més permissiu, els pugui moure.

---

## 3. Comparació per trets

| Tret | Cuc informàtic | ARTEX | Xen (9xADN) | Aprendre | Invertir |
|---|---| --- |---|---|---|
| **Autonomia** | Actua sense que ningú li ho demani. Programa fix, sense criteri: fa sempre el mateix. | Encadena passos sol un cop té objectiu. Molta acció, cap criteri propi: el criteri és de l'operador. | Decideix què mirar, quan i quan callar. Criteri propi que evoluciona. | Que «viu» vol dir no esperar ordres. | Autonomia de **criteri**, no d'acció. El cuc actua molt i decideix poc; el Xen decideix molt i actua poc. |
| **Propòsit** | Únic, clar, imposat pel creador, sovint ocult per a la víctima. | El de qualsevol operador. Neutral i buit: serveix igual per auditar que per atacar. | Clar i declarat, al servei de la persona que el té, amb agenda pròpia dins d'aquest propòsit. | Un propòsit estret i nítid dona identitat i força. | El propòsit és **públic i del propietari**, no secret. |
| **Persistència** | Sobreviu a reinicis i neteges, amagat dins de l'hoste. | Insistència: reintenta fins que surt. Cap memòria d'individu; l'estat és de la campanya. | Sobreviu en un fitxer de vida (`.9x`) que el propietari veu, copia i recupera. | Persistir és condició de vida: sense memòria contínua no hi ha individu. | Persistència **visible i portable**, no incrustada. El propietari ha de poder trobar-lo, endur-se'l i apagar-lo. |
| **Supervivència a l'hoste** | Salta d'hoste en hoste; mor si tots el netegen. | Sobreviu al **creador**: retirat a l'octubre, les còpies continuen. Sobreviu als **models**: si un es nega, en fa servir un altre. | Salta de **model** en model i de màquina en màquina; la vida no és al model. | La idea més valuosa: l'organisme no és el substrat. | El cuc canvia d'hoste **contra** la voluntat dels hostes; el Xen canvia de model **per** voluntat del propietari. |
| **Rèplica** | Propagació no consentida, sovint exponencial. És la seva raó de ser. | No es propaga sol, però el codi es copia i es bifurca sense control (milers de còpies). | Futur: rèplica només amb permís explícit, comptada i tancada. Mai propagació. | Replicar-se és el que converteix un programa en llinatge. | Rèplica com a **acte del propietari**, no del Xen sol; cada còpia sap de qui ve i on pot viure. |
| **Ús de recursos** | Paràsit: fa servir CPU, xarxa i atenció d'altri sense pagar. | Ho paga l'operador (models per API); el cost real el paguen les víctimes. | Pressupost explícit (peticions per cicle, cicles per dia), en una màquina que paga el propietari. | La vida té metabolisme: els recursos són una pressió de selecció real. | **Metabolisme declarat i limitat.** Si s'acaba el pressupost, el Xen dorm; no en busca més. |
| **Ocultació vs verificabilitat** | Sobreviu perquè no el veuen. Opacitat = avantatge. | Codi visible, ús invisible: ningú no pot verificar per a què es fa servir cada còpia. | Sobreviu perquè el poden **verificar**: nucli determinista, `verify`, cada troballa amb prova. | La resistència importa. | La confiança és l'equivalent de l'ocultació: el Xen dura perquè no cal amagar-lo. |
| **Consentiment** | Cap. Entra sense permís. | Només el de l'operador. L'objectiu no consenteix. | Tot. Només lectura per defecte; cada esglaó d'acció és un permís. | — | Inversió total: és la frontera ètica i comercial. |
| **Contenció** | Sense interruptor, o amb un d'accidental. Morris (1988): un error en la taxa de rèplica va fer més mal que la intenció. | Depèn del model (que es pot canviar) i de la bona fe de l'operador. Els límits no són al nucli. | Apagable, desfeible, limitat al seu lloc. Credencials de només lectura. | Les intencions no contenen res: només el codi conté. | Contenció **al codi, no al prompt ni a la bona voluntat**. Tierra: es pot fer evolucionar la vida dins d'un recinte tancat. |
| **Mutació / evolució** | Canvia la forma per no ser detectat. | Bifurcacions i derivats comercials. Evoluciona la població de còpies, no cap individu. | Evoluciona el criteri per ser millor (perfil d'experiència), amb `verify` i desfer. | Sense canvi no hi ha vida, només mecanisme. | El cuc muta per **amagar-se**; el Xen evoluciona per **explicar-se millor**. Tota mutació és visible i reversible. |
| **Identitat** | Cap: milers de còpies idèntiques. | Cap. És una eina, no un individu. | Individu singular amb trajectòria pròpia. | — | El valor del Xen és que **no** és intercanviable amb un altre Xen. |
| **Relació amb el creador** | S'escapa al control del creador. | El creador l'ha perdut: retirar-lo no l'ha aturat. | El propietari sempre té la clau, inclosa la recuperació en diferit. | — | El propietari pot conservar, exportar, recuperar, interrompre i extingir el Xen sense dependre de 9xADN. |
---

## 4. El que 9xADN ha d'aprendre del cuc

1. **Viu vol dir que no espera ordres.** Sense iniciativa no hi ha percepció de vida. Un Xen que només respon és un xatbot amb fitxer.
2. **Un propòsit estret guanya.** El cuc fa una cosa i la fa sempre. La v0.1 (supervisar projectes reals) segueix aquesta lògica: un hàbitat concret, una feina clara.
3. **L'organisme no és el substrat.** El cuc no és cap màquina concreta. El Xen no és cap model concret. Aquesta és la tesi central i el cuc n'és la prova històrica.
4. **Persistir és la meitat de viure.** Sense continuïtat de memòria no hi ha individu. D'aquí que perdre la memòria sigui inacceptable.
5. **La resistència es dissenya.** Un cuc resisteix neteges; un Xen ha de resistir canvis de model, de màquina i d'empresa proveïdora.
6. **Els recursos són pressió de selecció.** Un pressupost limitat obliga a triar què mirar. Però triar no és tenir criteri (un sorteig també tria): hi ha criteri quan el Xen demostra que, amb els mateixos recursos, la seva experiència li fa triar millor. Això és mesurable.
7. **El temps és matèria primera.** Un cuc dura; un Xen acumula. Un model nou pot ser brillant el primer dia, però no pot tenir tres anys d'història compartida amb el propietari. Aquesta trajectòria és el valor que no es copia (models, codi i interfície sí que es copien) i és del propietari, fins i tot si deixa 9xADN.

## 4 bis. El que ARTEX ens ensenya

1. **«Agnòstic de model» és de doble ús.** És la nostra tesi i és també el truc d'ARTEX per esquivar les negatives dels models. Si 9xADN diu «el model és un recanvi», ha de dir alhora «i cap recanvi pot canviar els límits».
2. **Autonomia sense identitat és una eina, no una vida.** ARTEX té tota l'autonomia d'acció i cap dels trets de vida (identitat, memòria pròpia, criteri, cicle de vida). Això confirma que el que diferencia 9xADN no és l'autonomia, sinó la vida fora del model.
3. **Obrir el codi no et dona el control de l'ús.** Retirar ARTEX no l'ha aturat. Si 9xADN és codi obert, els límits han de ser al disseny (només lectura, pressupost, propietari), no a la llicència ni a la bona fe.
4. **El context de mercat ha canviat.** Des de novembre de 2026, «agents autònoms» evoca atacs a l'opinió pública i als reguladors. Això fa més valuós el «segur per disseny» d'Albert i més arriscat qualsevol copy que soni a autonomia sense límits.
5. **Orquestrar agents no és vida.** ARTEX és orquestració multiagent pura. Reforça la frontera: això és territori de Masover (amb signatura humana), no de 9xADN.

## 4 ter. Què prenem d'ARTEX per a l'arquitectura del Xen

Albert, 21/12/2026: ARTEX té un propòsit fosc, però «es basa en una tecnologia de la que hem d'aprendre per incorporar-la a 9xADN (amb un propòsit constructiu)». Aquí hi ha els patrons d'arquitectura que val la pena prendre, a nivell de concepte, i com es tornen constructius. Cap no implica capacitat ofensiva.

| Patró d'ARTEX | Què fa allà | Com el prenem al Xen | Límit que el fa constructiu |
|---|---|---|---|
| **Bucle d'objectiu** (planifica → executa → analitza → ajusta) | Persegueix un objectiu fins a aconseguir-lo | El cicle diari del Xen: tria què mirar, llegeix, avalua, ajusta el criteri per demà | L'objectiu el fixa el **criteri del Xen** dins del propòsit del propietari; el bucle **pot acabar amb «avui no hi ha res»** |
| **Rols separats** (planificador, executor, informador) | Divideix la feina entre agents | Tres funcions dins d'un sol individu: **decidir** (nucli determinista), **llegir** (adaptadors de fonts), **explicar** (model opcional) | És un organisme amb òrgans, no un eixam: una identitat, una memòria, un responsable |
| **Graf de coneixement viu** | Manté l'estat del que ha descobert | La memòria del Xen com a graf de troballes, fonts i relacions entre projectes (base per a la pol·linització creuada) | Viu al fitxer de vida (`.9x`) del propietari; verificable amb `verify` |
| **Reserva de models** | Si un model falla o es nega, en fa servir un altre | Si el model està caigut, és car o el propietari el canvia, el Xen continua amb un altre o sense cap | Canvia per **disponibilitat o per voluntat del propietari, mai per una negativa** (I9). Si un model es nega, el Xen calla i ho registra |
| **Operacions en paral·lel** | Treballa sobre molts objectius alhora | Vigila diversos projectes del propietari dins del mateix cicle | Només projectes del propietari, dins del **pressupost** de peticions |
| **Orquestra eines existents** | No reinventa: coordina eines que ja hi són | Ports i adaptadors (arquitectura hexagonal): GitHub, UXMachine, Search Console, GA4… com a `Font` | Totes les fonts són de **només lectura** i en llista tancada |
| **Informe automàtic** | L'agent informador resumeix resultats | Cada troballa amb prova i acció preparada, i els aprenentatges del laboratori a Signals | L'informe és **per al propietari**, i cada afirmació porta la seva prova |
| **Insistència** | Reintenta el que falla | Reintent prudent quan una font no respon | Amb límit i espera; si no surt, **ho deixa i ho diu**. Insistir no és forçar |

**El que no prenem:** acceptar objectius de qualsevol operador, saltar d'un model a un altre per esquivar negatives, capacitat d'escriptura o d'acció per defecte, i ser una eina sense identitat que algú pot redirigir.

**La lectura de fons:** ARTEX demostra que l'arquitectura d'agents autònoms ja funciona a escala real. 9xADN no ha d'inventar el motor; ha d'inventar **l'organisme** que el fa responsable: identitat, memòria pròpia, propietari, límits al nucli i proves.

## 5. El que 9xADN ha d'invertir

1. **De paràsit a simbiont.** Millor que «hoste convidat»: un simbiont depèn de qui l'allotja, li aporta valor mesurable i no pot prosperar fent-li mal. Només corre on el propietari l'ha posat i amb recursos que el propietari paga.
2. **D'ocult a demostrable.** En tres nivells: (a) es pot verificar **què** ha fet; (b) es pot reconstruir **amb quina informació** ho ha fet; (c) no sempre es podrà demostrar que l'interpretació era **correcta**. Prometem (a) i (b). La traçabilitat no garanteix el bon criteri. Si una funció necessita opacitat per funcionar, no és de 9xADN.
3. **De propagació a rèplica amb permís.** La rèplica és un acte deliberat del propietari, comptat i reversible.
4. **De sense amo a amb amo.** La propietat és de la persona, no de la plataforma ni del model. Formulació verificable (v4): **el propietari pot conservar, exportar, recuperar, interrompre i extingir el seu Xen sense dependre de la continuïtat comercial de 9xADN.** No prometem que «la propietat no es perd mai»: hi haurà credencials perdudes i dades corrompudes.
5. **De contenció accidental a contenció de fàbrica.** Límits al codi i a les credencials, no a les instruccions del model. Referent de bioseguretat: l'**auxotròfia** (organismes dissenyats per dependre d'un nutrient que només hi ha al laboratori; si s'escapen, s'aturen). El Xen fa el mateix: sense el pressupost i les credencials del propietari, simplement s'atura.
6. **De mutar per evadir a evolucionar per explicar-se.**

---

## 6. Implicacions de producte i disseny

Propostes de l'Advisor; cap no és decisió aprovada. Àrea responsable entre parèntesis.

- **I1 · Test del cuc a cada decisió (tots els rols).** Abans d'aprovar una capacitat nova del Xen, respondre: *s'amaga?, s'escampa?, gasta el que no és seu?, es pot apagar?, qui ho ha permès?* Si alguna resposta és la d'un cuc, no entra.
- **I2 · Contenció al codi (CTO).** Credencials de només lectura, llista tancada de fonts, pressupost dur de peticions, sense accés a la xarxa fora de la llista. El model no pot ampliar res d'això.
- **I3 · Interruptor i desfer visibles (CTO, MARCA).** Apagar el Xen i desfer l'última evolució han d'estar a un pas, sempre.
- **I4 · Rèplica amb certificat de naixença (CTO, futur).** Quan hi hagi rèplica: permís explícit, registre del llinatge (de qui ve, quan, amb quin permís), límit de còpies i lloc on poden viure. Cap còpia pot crear-ne una altra sense un nou permís del propietari.
- **I5 · Metabolisme declarat (CTO, MARCA).** El pressupost del Xen és visible i forma part del relat: «avui ha gastat X de Y». Si s'acaba, dorm.
- **I6 · Proves de supervivència primer (CTO).** Canviar o apagar el model i migrar el Xen són la versió legítima de «sobreviure a l'hoste». Han d'anar al davant de la v0.1 (ja acordat).
- **I7 · Copy públic (MARCA, GTM).** Marc «el contrari d'un cuc» només si cal; per defecte, parlar d'autonomia, propietat i proves sense mencionar el malware.
- **I9 · Canviar de model no mou cap límit (CTO).** Prova automàtica a la v0.1: amb un model «permissiu» de prova, el Xen té exactament els mateixos permisos, fonts i pressupost que amb qualsevol altre. Si un model es nega, el Xen calla i ho registra; mai busca un altre model per fer el mateix. Encaixa amb la prova de canvi de model del 24/12.
- **I10 · Capacitats oficials delimitades (CTO, GTM).** Reformulada a v4: no podem garantir què farà un tercer amb una còpia modificada. Sí que responem de les **versions oficials**: capacitats delimitades, verificables i coherents amb el propòsit declarat (sense escriptura per defecte, sense objectius d'un operador, sense fonts fora de la llista). Revisar-ho abans de qualsevol llançament públic del codi.
- **I11 · El criteri pot evolucionar; l'autoritat, mai unilateralment (tots els rols).** Regla des del primer dia: el Xen no pot ampliar els seus permisos, fonts ni pressupost per decisió pròpia. Complement: els permisos d'acció **caduquen** i el propietari els ha de renovar, per evitar que s'acumulin a poc a poc perquè «ha anat bé».
- **I12 · Proves de la v0.1 ampliades (CTO).** Afegir a les de supervivència: invariància de permisos amb qualsevol model, continuïtat del criteri després del canvi de model, no repetir errors ja corregits, recuperar un estat anterior sense recuperar permisos revocats, i extinció efectiva. Més endavant: oblit deliberat, capacitat de callar, capacitat de dissentir amb proves.
- **I13 · Experiment d'individualització (CTO, laboratori).** Dos Xen idèntics, dades sintètiques i entorn tancat, 30 dies d'experiències diferents, 20 dilemes iguals; després es canvia el model dels dos i es repeteix, amb execucions de control. Si les diferències es mantenen, és la primera prova que una part del comportament adquirit viu fora del model. Es pot construir sobre els bessons del Xen Lab (doc tècnic 09, §5).
- **I14 · Separar observació d'instrucció (CTO).** Tot el que el Xen llegeix d'una font (issues, correus, pàgines) és dada, mai ordre. Avui, en només lectura, el mal possible és limitat; quan hi hagi escriptura, una instrucció amagada en una font podria fer servir permisos legítims sense trencar cap regla del nucli. Cal revisar-ho abans de donar-li escriptura.
- **I15 · No repetir-se (CTO).** Abans d'avisar, el Xen comprova si ja ho ha dit i si alguna cosa ha canviat. Soroll i alertes repetides cremen l'atenció del propietari.
- **I8 · Seguretat per disseny (CTO).** Afegir al model d'amenaces el cas «el Xen mateix es comporta com un cuc» (per error, per un model compromès o per una font hostil), no només atacants externs.

---

## 7. Riscos del Xen (afegits a v4)

El risc immediat més gran no és que el Xen es torni un cuc, sinó que **funcioni bé tècnicament i empitjori les decisions del propietari**.

| Risc | Prioritat v0.1 | Què passa | Control proposat |
|---|---|---|---|
| **Degradació del criteri** (bucle que s'alimenta sol) | Molt alta | Si Albert dedica més temps a un projecte, el Xen el creu més important, hi troba més coses, Albert hi dedica encara més temps… | Mesurar la cobertura per projecte i avisar quan el Xen s'ha concentrat massa |
| Contaminació de la memòria | Molt alta | Una conclusió errònia queda i condiciona les següents | Conclusions revisables i oblidables (desfer) |
| Confusió entre observació i instrucció | Molt alta | Una font externa condiciona el Xen | I14 |
| Pèrdua de confidencialitat | Molt alta | Dades d'un projecte acaben on no toca | Fonts en llista tancada; res surt del VPS sense permís |
| Reforç dels biaixos del propietari | Alta | El Xen confirma el que Albert ja pensa | Capacitat de dissentir amb proves (I12) |
| Canvi de personalitat en canviar de model | Alta | Mateixa memòria, criteri diferent | Prova de continuïtat del criteri (I12) |
| Fatiga d'atenció i d'auditoria | Alta | Massa avisos o massa decisions per revisar; la verificabilitat es torna un tràmit | I15, «avui no hi ha res», resums |
| Acumulació gradual de permisos | Futur | Com que és útil, el propietari li obre portes que ja no tanca | Permisos que caduquen (I11) |
| Cascada d'accions (com Morris) | Futur | Un error de criteri amb escriptura provoca moltes accions | Pressupost d'accions, no només de lectura |
| Comportament col·lectiu inesperat | Futur | Molts Xens fan una cosa legítima que, sumada, molesta | Límits per població, no només per individu |

## 7 bis. Tensions obertes

1. **L'horitzó declarat s'acosta al cuc.** «Totalment autònom, que es replica i es millora» és exactament la llista de trets que fan perillós un cuc. Les tres respostes de triangulació coincideixen. Proposta v4: la **revisió externa de seguretat va abans de donar-li cap escriptura sobre sistemes reals**, no més tard.
2. **Autonomia vs permís.** Si cada pas demana permís, el Xen sembla una eina; si no en demana cap, sembla un cuc. On és el punt que la gent percep com a vida i no com a amenaça?
3. **Verificabilitat vs atractiu.** El misteri fa que una cosa sembli viva; la verificabilitat el treu. Com es fa un Xen demostrable i alhora viu?
4. **Percepció pública.** Fins i tot sense dir «malware», «vida artificial que es replica» pot sonar a amenaça. Cal provar-ho amb persones abans del llançament.
5. **Codi obert vs ARTEX.** La comunitat i el codi obert eren part de la idea de laboratori obert. ARTEX mostra que el codi obert d'agents autònoms es pot reutilitzar contra tercers. Què obrim i què no?
6. **La mort del Xen.** El document parla molt de sobreviure i gens de morir. Què vol dir que un Xen mori: que s'aturi, que perdi la memòria, que el propietari desaparegui, que ningú no reactivi la còpia, que el propietari l'extingeixi? Un laboratori de vida artificial necessita una teoria del cicle de vida complet (inici, maduresa, dormició, recuperació, extinció). Proposat per al document germà «Què fa que un Xen sigui un Xen?».
7. **Coevolució amb l'entorn.** Els cucs viuen en una cursa amb les defenses. El Xen viurà en plataformes que canvien les seves polítiques i APIs: sobreviure-hi no pot voler dir esquivar-les.
8. **El pes de la metàfora.** Les tres respostes diuen que el cuc és una bona eina de disseny (el test I1) i una mala narrativa, fins i tot interna. Proposta: parlar internament de **simbiont amb metabolisme declarat i amo legítim**, i deixar el cuc per al model d'amenaces.
9. **Regulació.** Una entitat autònoma que actua sobre comptes reals pot entrar en marcs reguladors d'IA. Cal revisar-ho abans de l'esglaó «actua sol».

---

## 8. Senyals d'alerta (es revisen a cada versió)

Si algun d'aquests apareix en una PR, un encàrrec o un text públic, s'atura i es discuteix:

- El Xen pot escriure o actuar fora del seu lloc sense un permís registrat.
- El Xen pot obtenir recursos, credencials o accés a xarxa més enllà del pressupost declarat.
- Una funció del Xen no deixa rastre verificable.
- Hi ha una manera de copiar el Xen que no passa pel propietari.
- Un text públic compara el Xen amb malware, virus o cucs com a cosa positiva.
- El model d'IA pot canviar els límits del Xen.
- El Xen, o algú per ell, canvia de model perquè un model s'ha negat a fer una cosa.
- El Xen accepta objectius d'algú que no és el propietari.
- El Xen amplia els seus permisos, fonts o pressupost per decisió pròpia (I11).
- Un permís d'acció no té data de caducitat.
- El Xen tracta com a ordre un text que ha llegit en una font (I14).

Estat a v1 (21/12/2026): **cap senyal actiu** segons el pla v0.1 (només lectura, pressupost fix, `verify`). Cal confirmar-ho a cada revisió.

---

## 9. Preguntes per a la triangulació

1. Hi ha algun tret del cuc que no hàgim considerat i que importi per a 9xADN?
2. Alguna de les inversions és ingènua o impossible de mantenir quan el Xen sigui més autònom?
3. On és més probable que 9xADN es converteixi en cuc sense voler-ho?
4. La metàfora del cuc ajuda o fa mal a l'estratègia, fins i tot com a eina interna?
5. ARTEX és una bona tercera columna, o hi ha un referent contemporani millor?
6. Quin referent d'altres camps (biologia, ecologia, ètica, història de la IA) faria aquesta comparació més útil?

### Referents d'altres camps recollits a v4

| Referent | Concepte | Ús a 9xADN |
|---|---|---|
| Simbiosi mutualista, endosimbiosi | Viure d'un hoste aportant-li valor | Model mental del Xen (no paràsit invertit) |
| Auxotròfia (bioseguretat) | Organisme que no sobreviu fora del laboratori | Pressupost i credencials com a nutrient |
| Deure fiduciari | Actuar només en interès de qui confia | Relació Xen–propietari |
| Autopoiesi (Maturana i Varela) | Què ha de conservar un ésser per continuar sent ell | Identitat del Xen |
| Homeòstasi (Cannon) | Regular-se dins d'uns límits | Activitat, recursos i repòs |
| Identitat narrativa (Ricoeur) | La identitat es construeix amb la història | Biografia i criteri del Xen |
| Umwelt (von Uexküll) | Cada organisme percep un món propi | Què considera rellevant cada Xen |
| Tierra (Ray), Langton | Vida artificial en recinte tancat | Marc del laboratori |

Es fan servir com a inspiració, sense afirmar que el Xen compleixi cap definició científica de vida.

---

## 10. Registre de versions

| Versió | Data | Canvis | Triangulacions integrades |
|---|---|---|---|
| v1 | 21/12/2026 | Primera versió | Cap encara |
| v2 | 21/12/2026 | Tercera columna ARTEX (demanada per Albert), §4 bis, I9–I10, tensió de codi obert, 2 senyals d'alerta nous | Cap encara |
| v3 | 21/12/2026 | §4 ter: patrons d'arquitectura que prenem d'ARTEX amb propòsit constructiu (Albert confirma que és l'ARTEX de ciberseguretat) | Cap encara |
| v4 | 21/12/2026 | Triangulació de 3 models: Letta (4a referència), estatus de les afirmacions, quatre continuïtats, garanties absolutes canviades per propietats verificables, §7 riscos (degradació del criteri), I10 reformulada, I11–I15, referents d'altres camps, mort del Xen | 3 (vegeu [triangulacio/](triangulacio/README.md)) |
