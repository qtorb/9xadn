Canonical: https://9xadn.com/ca/com-funciona/
Updated: 2026-12-20

# Com funciona un Xen per dins

Al centre hi ha un nucli petit i previsible que decideix. A fora, tot el que toca el món: les fonts, la memòria, la còpia i, si algun dia hi és, la IA. Cada peça de fora es pot canviar o apagar sense que el Xen perdi qui és. Avui el motor es prova sobre Wikidata, que és el banc de proves. Des del 23/12, el primer Xen llegirà també projectes reals de GitHub, només en lectura.

Arquitectura hexagonal (ports i adaptadors). El nucli no sap d’on venen les dades ni on es guarden: només rep observacions i torna decisions.

## Un dia d’un Xen, en set passos

Un cop al dia el Xen es desperta, mira on era i fa uns quants salts per un mapa públic d’idees. Ningú li diu on anar. El que trobi, o el que no trobi, queda escrit.

- 1 — cicle al dia, a hora fixa — Si el servidor estava apagat, el cicle es fa en tornar i queda marcat com a recuperat.

- 60 — peticions com a màxim per cicle — Un pressupost petit i fix: respecta les fonts públiques i obliga el Xen a triar.

- 0 — decisions preses per una IA — El salt el tria el nucli amb regles escrites. Avui el Xen funciona sense cap model d’IA.

- Es desperta — Un temporitzador del sistema el posa en marxa. El rellotge només el llegeix la capa de fora; el nucli rep el dia com una dada. — systemd — port Rellotge

- Recorda on era — Llegeix el seu registre i el reprodueix des del principi: quins temes ha visitat, com ha canviat i què li queda de pressupost. — port Registre — Replay

- Diu què necessita veure — El nucli no surt a buscar res. Diu quines entitats necessita, i la capa de fora les demana a Wikidata en lots, amb les relacions que entren i les que surten. — Need — Wikidata API — port Graf

- Tria el salt següent — Primer descarta el soroll: llistes, desambiguacions, temes massa genèrics com «país» o «any» i nodes connectats a tot. Després puntua els candidats amb unes regles versionades que pesen diferent segons el criteri inicial de cada Xen. Si hi ha empat, decideix una llavor fixa, no l’atzar del moment. — Step — porta de qualitat — regles versionades

- Decideix com acaba el cicle — Troballa — un tema que passa les condicions, amb tot el camí — Segueix — un salt més, si queda pressupost — Sense troballa — avui no ha trobat res que valgui la pena, i ho diu — Font fallida — no ha pogut consultar la font, i ho diu diferent

- Ho escriu al registre — Afegeix la decisió i les observacions que ha fet servir. Mai sobreescriu: cada escriptura comprova la versió anterior. Si hi ha troballa, hi posa el títol, el resum i l’enllaç de Wikipedia amb la seva llicència. — port Registre — port Pàgines

- Tu hi dius la teva — «Segueix», «guarda», «per aquí no» o «ja ho sabia». La resposta també va al registre i pesa en els cicles següents. L’endemà el Xen torna al pas 1.

## Per què te’n pots fiar

La confiança no es demana: es construeix amb mecanismes que es poden comprovar. Cada promesa de sota té una peça de codi o una prova que la vigila.

### Es pot reproduir, byte a byte

Mateix registre, mateixes observacions i mateixa llavor donen exactament el mateix recorregut. El registre guarda el que el Xen va veure, així que reproduir-lo no necessita xarxa encara que Wikidata hagi canviat.

Una ordre de verificació torna a fer tot el recorregut des de zero i el compara amb el registre.

### Cada salt té un perquè

Les relacions surten d’una llista tancada de tipus de Wikidata, cadascun amb una frase: «és un tipus de», «forma part de», «va influir en». No hi ha caixes negres entre un tema i el següent.

Les regles tenen versió i empremta: si canvien, el registre ho sap.

### La IA no hi mana

El Xen funciona sense IA. Si algun dia n’hi ha, només redactarà el text d’una troballa a partir del camí. El que escrigui queda marcat com a presentació i mai torna al nucli com a fet.

El port de redacció és substituïble i per defecte és una plantilla sense IA.

### La memòria és teva

A l’app, la memòria del Xen viu al teu dispositiu. La còpia .9x va xifrada amb una contrasenya que només tu saps: AES-256-GCM, amb la clau derivada per PBKDF2-SHA-256 en 600.000 iteracions.

En disseny: comptes amb verificació en dos passos (2FA) i recuperació de la contrasenya des del primer dia.

### Fonts públiques, tractades amb respecte

El Xen només consultarà Wikidata i Wikipedia. Dirà qui és a cada petició, amb un contacte del projecte, i no passarà mai de 60 peticions per cicle. Cada troballa porta la font i la llicència.

El connector, en construcció, es negarà a connectar amb cap altre servidor, i una prova ho comprovarà.

### L’arquitectura es vigila sola

Si algú fa que el nucli importi xarxa, disc o rellotge, una prova automàtica falla. Cada canvi passa per proves amb detecció de curses, proves amb dades aleatòries, un navegador real i revisió de vulnerabilitats de dependències.

arch_test.go, go test -race, fuzzing, Playwright i govulncheck a cada canvi.

## L’stack, de dalt a baix

El mateix nucli en Go corre a tres llocs: al mòbil (compilat a WebAssembly), al servidor de proves i al laboratori de simulació. Pocs components, i cap que no tingui un ús avui.

### On viu el Xen

Les tres portes d’entrada al mateix nucli

App web instal·lable (PWA)React 19 + TypeScriptService worker, funciona sense connexióServidor diari (CLI)Lab de simulació

### Nucli i casos d’ús

Go pur, sense xarxa, disc ni rellotge

GoGo → WebAssemblyregles versionadesdesempat amb llavor (PCG)reproducció del registre

### Memòria i còpia

Al dispositiu o al disc, mai en un núvol compartit

IndexedDB (navegador)fitxers locals (servidor)WebCrypto AES-256-GCMcòpia .9x.9x v2 per blocs

### Fonts del món

Dades públiques i obertes

Wikidata (CC0)Wikipedia (CC BY-SA)graf sintètic de provesIA opcional i substituïble

### Servidor de la prova

Per al primer Xen real, durant la prova de desembre

VPS a la UE (Estrasburg)Ubuntu 26.04 LTSsystemd aïllatnomés SSH amb clautallafoc tancat d’entrada

Les peces amb vora discontínua són en construcció o previstes. El servidor no publica res a internet: no té web ni API. Avui només fa sortides cap a Wikidata i Wikipedia; des del 23/12, també cap a GitHub, en només lectura.

Basat en el codi i els documents tècnics del repositori de 9xADN (motor d’exploració, arquitectura hexagonal, desplegament al servidor i disseny de l’app), a desembre de 2026. Les xifres del Lab són de dades sintètiques i mostren capacitat tècnica, no valor per a les persones.

---
Primer, 10 persones amb projectes vius https://9xadn.com/ca/com-funciona/#llista · hola@9xadn.com
