# Un cuc informàtic i 9xADN: què n'aprenem i què invertim

> **Document intern.** No es publica ni se cita fora del projecte.
> Versió **v1 · 21/12/2026** · Autor: Advisor (Claude) · Revisió periòdica: vegeu el [README](README.md).
> És autocontingut: es pot enganxar sencer a un altre model per contrastar-lo (vegeu el [prompt de triangulació](prompt-triangulacio.md)).

---

## 0. Per què existeix aquest document

Albert, 20/12/2026: «9xADN s'inspira en el malware, els cucs informàtics, que tenen vida pròpia i un propòsit molt clar».

Aquesta intuïció és bona i perillosa alhora. Bona, perquè el cuc és l'únic programa de la història que la gent percep com a **viu**: no espera ordres, té un propòsit, persisteix i sobreviu als hostes. Perillosa, perquè tot el que el fa viu és també el que el fa nociu. Aquest document fixa la línia: **prenem del cuc el que el fa viu i invertim el que el fa paràsit.**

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

---

## 2. La tesi en una línia

> **Un cuc és vida autònoma sense amo legítim que sobreviu a costa dels hostes. Un Xen és vida autònoma amb amo legítim que sobreviu als models sense costar res a ningú que no ho hagi acceptat.**

El cuc i el Xen comparteixen l'eix «no espera ordres». Es separen en tres eixos: **de qui és**, **qui paga** i **qui ho pot veure**.

---

## 3. Comparació per trets

| Tret | Cuc informàtic | Xen (9xADN) | Aprendre | Invertir |
|---|---|---|---|---|
| **Autonomia** | Actua sense que ningú li ho demani. Programa fix, sense criteri: fa sempre el mateix. | Decideix què mirar, quan i quan callar. Criteri propi que evoluciona. | Que «viu» vol dir no esperar ordres. | Autonomia de **criteri**, no d'acció. El cuc actua molt i decideix poc; el Xen decideix molt i actua poc. |
| **Propòsit** | Únic, clar, imposat pel creador, sovint ocult per a la víctima. | Clar i declarat, al servei de la persona que el té, amb agenda pròpia dins d'aquest propòsit. | Un propòsit estret i nítid dona identitat i força. | El propòsit és **públic i del propietari**, no secret. |
| **Persistència** | Sobreviu a reinicis i neteges, amagat dins de l'hoste. | Sobreviu en un fitxer de vida (`.9x`) que el propietari veu, copia i recupera. | Persistir és condició de vida: sense memòria contínua no hi ha individu. | Persistència **visible i portable**, no incrustada. El propietari ha de poder trobar-lo, endur-se'l i apagar-lo. |
| **Supervivència a l'hoste** | Salta d'hoste en hoste; mor si tots el netegen. | Salta de **model** en model i de màquina en màquina; la vida no és al model. | La idea més valuosa: l'organisme no és el substrat. | El cuc canvia d'hoste **contra** la voluntat dels hostes; el Xen canvia de model **per** voluntat del propietari. |
| **Rèplica** | Propagació no consentida, sovint exponencial. És la seva raó de ser. | Futur: rèplica només amb permís explícit, comptada i tancada. Mai propagació. | Replicar-se és el que converteix un programa en llinatge. | Rèplica com a **acte del propietari**, no del Xen sol; cada còpia sap de qui ve i on pot viure. |
| **Ús de recursos** | Paràsit: fa servir CPU, xarxa i atenció d'altri sense pagar. | Pressupost explícit (peticions per cicle, cicles per dia), en una màquina que paga el propietari. | La vida té metabolisme: els recursos són una pressió de selecció real. | **Metabolisme declarat i limitat.** Si s'acaba el pressupost, el Xen dorm; no en busca més. |
| **Ocultació vs verificabilitat** | Sobreviu perquè no el veuen. Opacitat = avantatge. | Sobreviu perquè el poden **verificar**: nucli determinista, `verify`, cada troballa amb prova. | La resistència importa. | La confiança és l'equivalent de l'ocultació: el Xen dura perquè no cal amagar-lo. |
| **Consentiment** | Cap. Entra sense permís. | Tot. Només lectura per defecte; cada esglaó d'acció és un permís. | — | Inversió total: és la frontera ètica i comercial. |
| **Contenció** | Sense interruptor, o amb un d'accidental. Morris (1988): un error en la taxa de rèplica va fer més mal que la intenció. | Apagable, desfeible, limitat al seu lloc. Credencials de només lectura. | Les intencions no contenen res: només el codi conté. | Contenció **al codi, no al prompt ni a la bona voluntat**. Tierra: es pot fer evolucionar la vida dins d'un recinte tancat. |
| **Mutació / evolució** | Canvia la forma per no ser detectat. | Evoluciona el criteri per ser millor (perfil d'experiència), amb `verify` i desfer. | Sense canvi no hi ha vida, només mecanisme. | El cuc muta per **amagar-se**; el Xen evoluciona per **explicar-se millor**. Tota mutació és visible i reversible. |
| **Identitat** | Cap: milers de còpies idèntiques. | Individu singular amb trajectòria pròpia. | — | El valor del Xen és que **no** és intercanviable amb un altre Xen. |
| **Relació amb el creador** | S'escapa al control del creador. | El propietari sempre té la clau, inclosa la recuperació en diferit. | — | La propietat no es perd mai, ni per accident ni per disseny. |

---

## 4. El que 9xADN ha d'aprendre del cuc

1. **Viu vol dir que no espera ordres.** Sense iniciativa no hi ha percepció de vida. Un Xen que només respon és un xatbot amb fitxer.
2. **Un propòsit estret guanya.** El cuc fa una cosa i la fa sempre. La v0.1 (supervisar projectes reals) segueix aquesta lògica: un hàbitat concret, una feina clara.
3. **L'organisme no és el substrat.** El cuc no és cap màquina concreta. El Xen no és cap model concret. Aquesta és la tesi central i el cuc n'és la prova històrica.
4. **Persistir és la meitat de viure.** Sense continuïtat de memòria no hi ha individu. D'aquí que perdre la memòria sigui inacceptable.
5. **La resistència es dissenya.** Un cuc resisteix neteges; un Xen ha de resistir canvis de model, de màquina i d'empresa proveïdora.
6. **Els recursos són pressió de selecció.** Un pressupost limitat obliga a triar què mirar, i triar és tenir criteri.

## 5. El que 9xADN ha d'invertir

1. **De paràsit a hoste convidat.** Només corre on el propietari l'ha posat i amb recursos que el propietari paga.
2. **D'ocult a demostrable.** Cada decisió deixa rastre verificable. Si una funció necessita opacitat per funcionar, no és de 9xADN.
3. **De propagació a rèplica amb permís.** La rèplica és un acte deliberat del propietari, comptat i reversible.
4. **De sense amo a amb amo.** La propietat és de la persona, no de la plataforma ni del model.
5. **De contenció accidental a contenció de fàbrica.** Límits al codi i a les credencials, no a les instruccions del model.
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
- **I8 · Seguretat per disseny (CTO).** Afegir al model d'amenaces el cas «el Xen mateix es comporta com un cuc» (per error, per un model compromès o per una font hostil), no només atacants externs.

---

## 7. Tensions obertes

1. **L'horitzó declarat s'acosta al cuc.** «Totalment autònom, que es replica i es millora» és exactament la llista de trets que fan perillós un cuc. Com més ens hi acostem, més pes ha de tenir la contenció. Pregunta: quin és el primer esglaó d'autonomia que exigeix una revisió externa de seguretat?
2. **Autonomia vs permís.** Si cada pas demana permís, el Xen sembla una eina; si no en demana cap, sembla un cuc. On és el punt que la gent percep com a vida i no com a amenaça?
3. **Verificabilitat vs atractiu.** El misteri fa que una cosa sembli viva; la verificabilitat el treu. Com es fa un Xen demostrable i alhora viu?
4. **Percepció pública.** Fins i tot sense dir «malware», «vida artificial que es replica» pot sonar a amenaça. Cal provar-ho amb persones abans del llançament.
5. **Regulació.** Una entitat autònoma que actua sobre comptes reals pot entrar en marcs reguladors d'IA. Cal revisar-ho abans de l'esglaó «actua sol».

---

## 8. Senyals d'alerta (es revisen a cada versió)

Si algun d'aquests apareix en una PR, un encàrrec o un text públic, s'atura i es discuteix:

- El Xen pot escriure o actuar fora del seu lloc sense un permís registrat.
- El Xen pot obtenir recursos, credencials o accés a xarxa més enllà del pressupost declarat.
- Una funció del Xen no deixa rastre verificable.
- Hi ha una manera de copiar el Xen que no passa pel propietari.
- Un text públic compara el Xen amb malware, virus o cucs com a cosa positiva.
- El model d'IA pot canviar els límits del Xen.

Estat a v1 (21/12/2026): **cap senyal actiu** segons el pla v0.1 (només lectura, pressupost fix, `verify`). Cal confirmar-ho a cada revisió.

---

## 9. Preguntes per a la triangulació

1. Hi ha algun tret del cuc que no hàgim considerat i que importi per a 9xADN?
2. Alguna de les inversions és ingènua o impossible de mantenir quan el Xen sigui més autònom?
3. On és més probable que 9xADN es converteixi en cuc sense voler-ho?
4. La metàfora del cuc ajuda o fa mal a l'estratègia, fins i tot com a eina interna?
5. Quin referent d'altres camps (biologia, ecologia, ètica, història de la IA) faria aquesta comparació més útil?

---

## 10. Registre de versions

| Versió | Data | Canvis | Triangulacions integrades |
|---|---|---|---|
| v1 | 21/12/2026 | Primera versió | Cap encara |
