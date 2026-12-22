# 9xADN · Full de decisions MARCA2–MARCA8

> **Terminologia (CTO67, 21/12/2026):** el que aquí es diu «diari» (el que escriu el Xen) ara es diu **registre** (es: registro, en: log). El text no es reescriu perquè recolza decisions ja aprovades (CTO67.5). L’adjectiu «diari» (cada dia) no canvia.

19/12/2026 · Claude (marca, UX i UI) per a l’Albert · Estat: **aprovades per l’Albert el 19/12/2026** («ok. bona feina. aprovat»), tal com consten en aquest full i al [registre](../../03_Registre_decisions.md).

Detall i pantalles de MARCA2–MARCA7: [lliurament 05](https://claude.ai/artifact/57sEQkqg5MUabhvPtKWxh1) i PR 32. Aquest full només resumeix i afegeix dos canvis: amplio MARCA7 amb «autònom» i proposo MARCA8 (com s'explica el «9x»).

Visual: https://claude.ai/artifact/5iZY2RTCwSebdbXv5cSute (pantalles per decisió i selector que genera el text).

Llegenda: **real** = al codi i provat; **dissenyat** = aprovat sense codi; **hipòtesi** = en estudi.

## Les decisions, amb la meva recomanació

| # | Què decideixes | Recomano | Per què, en una línia | Què és real avui |
|---|---|---|---|---|
| MARCA2 · respon D09 | Primera vista de l’app: el que el Xen ha fet avui (troballa, res, font fallida o pausa). ADN i recorregut a un toc. El naixement acaba amb el primer cicle en directe | **Aprovar** | És el que cap xat fa: tornes i ell ja ha fet alguna cosa sol. Començar per l’ADN torna al mirall de la persona | Cicle i diari: real amb dades de prova. Cicle diari al VPS amb Wikidata: dissenyat (dies 5–12 de l’sprint) |
| MARCA3 | L’ADN surt a l’atzar en néixer i no es torna a sortejar | **Aprovar** | Una vida, no un creador de personatges (D02). És el primer argument d’«individu» | ADN de nou trets: real |
| MARCA4 | Publicar és opt-in, troballa a troballa; el perfil públic del Xen, desactivat i sense indexar per defecte | **Aprovar** | Sense confiança no hi ha memòria pròpia. Perdem portes d’entrada, però cap que la persona no vulgui obrir | Publicar: no existeix encara (encàrrec al CTO quan s’aprovi) |
| MARCA5 | Pàgines públiques obertes a cercadors i cercadors d’IA; `/app` i `/i` tancats | **Aprovar, amb robots d’entrenament permesos** | Les troballes estan fetes per ser citades (GEO). Es pot tancar demà amb una línia al `robots.txt` | Res publicat encara |
| MARCA6 | Lloc públic en ca, es i en des del primer dia; app en català primer | **Aprovar** | Les etiquetes surten de Wikidata en cada idioma: el cost és baix i l’abast, molt més gran. Si una troballa no té article en un idioma, aquella versió no es publica | Dissenyat |
| MARCA7 · vida sintètica al centre | **«Vida sintètica» és el concepte central de la marca** i va a la primera frase («Un experiment de vida sintètica»). «ADN», «autònom», «evoluciona» i «descendència» en són les proves i surten de la llista de paraules evitades, sempre amb el límit al costat. Continuen fora: «consciència», «intel·ligent», «bot». «Agent» només com a contrast | **Aprovar** | L'Albert, 19/12/2026: «el concepte de "vida sintètica" és essencial». És la categoria que cap xat ni agent pot dir de si mateix. «Experiment» la fa creïble mentre no hi hagi dies reals | Vegeu la taula de sota |
| MARCA8 | Com es llegeix el 9 de 9xADN. Origen (Albert, 19/12/2026): «Vaig escollir 9, perquè en anglès són millor que 1, 2, 3, 4, 5, 6, 7 i 8». Lectures aportades per l'Albert: evolució, multiplicador, «nou» (la seva preferida) i la reducció digital (qualsevol múltiple de 9 torna a 9) | **Tres capes: «nou» com a signe, el 9 que torna com a història, els nou trets com a prova. Evolució i multiplicador, no en públic** | El doble sentit de «nou» només és exacte en català i francès; el lloc és ca/es/en. La reducció del 9 funciona en tots els idiomes i diu que la identitat persisteix encara que el model canviï (real: identitat i diari no depenen de cap model). Multiplicador: el Xen no t'amplifica. Evolució: suggereix un salt que encara no podem demostrar | Nou trets: real |

### MARCA7: vida sintètica i les paraules que la sostenen

Concepte central: **vida sintètica** («Un experiment de vida sintètica»), sempre amb «experiment» fins que hi hagi dies reals. Les paraules següents expliquen de quina vida parlem:

| Paraula | Es pot dir així | Límit que va al costat | Estat |
|---|---|---|---|
| ADN | «Neix amb un ADN de nou trets» | L’ADN no canvia mai | Real |
| Autònom / pel seu compte | «Surt sol un cop al dia» | «Dins dels límits que poses. El pots aturar» | Dissenyat (primer dia real: dia 5 de l’sprint) |
| Evoluciona | Avui: «canvia amb el que viu, i diu per què». Quan la CTO12 sigui al codi (B3b): «evoluciona» en present | L’experiència es pot desfer; l’ADN no es toca | Dissenyat (CTO12 aprovada, sense codi) |
| Descendència / herència | Només com a «en estudi» | Dins del teu dispositiu i amb permís | Hipòtesi |

Motiu del matís a «evoluciona»: l’argument en contra més fort és «sense població ni selecció no hi ha evolució». Fins que la CTO12 funcioni, dir-ho en present seria prometre més del que fa.

### MARCA8: el 9 que sempre torna

Multiplica per 9 qualsevol nombre enter més gran que zero i suma'n les xifres fins que en quedi una: surt 9 (2026 × 9 = 18234 → 18 → 9). Una identitat que persisteix malgrat les transformacions. Funciona en tots els idiomes, però s'ha d'explicar.

Per què funciona: 10 = 9 + 1, de manera que cada xifra val ella mateixa més un múltiple de 9, i sumar xifres conserva el residu mòdul 9. Altres propietats: sumar 9 no canvia l'arrel digital (element neutre); la prova del nou serveix per verificar multiplicacions; 9 = 3 × 3, i nou trets caben en una graella de 3 per 3. A la història pública només hi van les dues primeres; la prova del nou i la graella són idees per al sistema visual.

### MARCA8: on funciona el doble sentit de «nou»

| Idioma | 9 · nou | Frase proposada |
|---|---|---|
| Català | nou · nou (exacte) | «Nou trets. Un ADN nou.» |
| Castellà | nueve · nuevo (s'hi acosta) | «Nueve rasgos. Un ADN nuevo.» |
| Anglès | nine · new (no funciona) | «Nine traits. A brand-new DNA.» |

També és exacte en francès (neuf · neuf). El joc de paraules és un premi on existeix, no una condició: cada frase s'aguanta sense.

### MARCA8: en anglès

- **Casting out nines** (prova del nou): arrel coneguda per a la història del 9 que torna. Es fa servir.
- **Nine traits**: la lectura comprovable, funciona sense el joc «nou». Es fa servir.
- **A cat has nine lives**: persistència d'identitat, només com a referència de to; evoca mascota, res de gats a la marca (D02).
- **Risc: 9x = «nine times»**: un anglòfon hi llegeix un multiplicador, com «10x». La primera frase ha de dir vida sintètica, no rendiment.

## Origen i la pregunta de l'any

Antecedents aportats per l'Albert el 19/12/2026: l'especificació AADN v0.1 i la lectura de l'anterior Advisor. No són decisions.

- **AADN v0.1:** defensa col·lectiva d'agents d'IA amb aportacions voluntàries. Aspirava a «una població extensa i diversa», però excloïa expressament la propagació entre dispositius. Sense autoreplicació, el projecte va perdre l'interès.
- **Investigació:** autoreplicació, selecció, automillora, Reina Roja. Pregunta: pot una entitat digital fer una trajectòria singular per la seva història i el seu entorn?
- **Xen:** la idea de llinatge torna com a herència dins del dispositiu i amb permís.

Pregunta que proposo fer servir com a vara de mesura de la marca (no és la promesa, que és la D08): «Si dues persones comencessin amb dos Xen idèntics, què faria que, un any després, cadascuna considerés el seu insubstituïble?». MARCA2 hi respon amb la vista de cada dia, MARCA3 amb un ADN que no es repeteix, MARCA7 amb les paraules que ho diuen, i la prova és la bessona de la CTO12 més la preferència pel Xen propi davant d'un de nou.

## Antecedent: l'anterior Advisor (docs/CONTEXT_ADVISOR.md)

Tall del 18/12/2026, anterior a la ruta A i al gir cap a vida sintètica. Són propostes seves, no decisions de l'Albert.

| Decisió | Què hi deia | Què en faig |
|---|---|---|
| MARCA2 | «Interessa abans allò que Xen troba a fora que un panell on la persona es mira a si mateixa. Una memòria rica pot ser essencial sense ocupar la primera pantalla.» | Ho aprofito: és la base de MARCA2, que tanca la primera vista que ell deixava oberta |
| MARCA2 | «Distingir un cicle que no ha trobat res d'un cicle que ha fallat.» | Ho aprofito als quatre estats del dia |
| MARCA4 | «Un nou permís s'ha d'explicar en el moment en què aporta valor. […] No extrapolar un permís per llegir fonts a un permís per enviar l'historial.» | Ho aprofito: publicar troballa a troballa, perfil apagat |
| MARCA7 | «Actualitzar una preferència a partir d'una valoració és adaptació. […] Parlar de selecció entre poblacions exigiria un experiment diferent.» | Ho aprofito per al matís d'«evoluciona». Discrepo en el to: ell protegia el «descobriment»; el posicionament actual és vida sintètica |
| Transversal | «Si suggereix un joc, una mascota o un diari introspectiu, hi ha un problema encara que agradi.» | Alerta: la metàfora de packs d'expansió «de videojoc» hi topa, i també amb la D02. Proposo «poders que s'hi afegeixen», mai «videojoc», «desbloquejar» ni «nivell» |
| MARCA3, 5, 6, 8 | No ho tracta | MARCA8: l'origen i les lectures els dona l'Albert |

## Risc principal, evidència que falta, decisió que demano

- **Risc principal.** El primer cicle en directe (MARCA2) torna sense res. Mitigació ja dibuixada (O7b): ensenyar els camins descartats i el motiu.
- **Evidència que falta.** Cap persona ha vist les pantalles. Cap cicle real en públic. No sabem si la gent entén «vida sintètica» sense explicació.
- **Decisió que demano.** Enganxa el text de sota al fil, tal com està o amb els canvis.

## Text per enganxar

```
MARCA2, MARCA3, MARCA4 i MARCA6 aprovades tal com estan al lliurament 05 (PR 32).
MARCA5 aprovada amb robots d'entrenament permesos.
MARCA7 aprovada: «vida sintètica» és el concepte central de la marca i va a la primera frase («Un experiment de vida sintètica»). «ADN», «autònom», «evoluciona» i «descendència» en són les proves i surten de la llista de paraules evitades, cadascuna amb el seu límit al costat (06_decisions). «Evoluciona» en present només quan la CTO12 sigui al codi. Continuen fora «consciència», «intel·ligent» i «bot».
MARCA8 aprovada: el 9 es llegeix com a «nou» (un ADN nou); la història universal és que qualsevol múltiple de 9 torna a 9, com una identitat que persisteix encara que el model canviï; i la prova són els nou trets. Frase per idioma: «Nou trets. Un ADN nou.» / «Nueve rasgos. Un ADN nuevo.» / «Nine traits. A brand-new DNA.» El nou passa a ser constant de marca; evolució i multiplicador no es fan servir en públic.
Registra-les com a decisions meves.
```

