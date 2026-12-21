# Què fa que un Xen sigui un Xen?

> **Document intern.** Germà de la [reflexió cuc, ARTEX, Letta i 9xADN](../cuc/comparacio.md).
> Versió **v1 · 21/12/2026** · Autor: Advisor (Claude) · Encàrrec d'Albert (21/12/2026, «Sí, escriu-lo ara»).
> Tot el que hi ha aquí són **hipòtesis i propostes**, no decisions. Cada resposta diu què és **observat** (ja passa al codi), què és **hipòtesi** (ho volem provar) i què és **aspiració**.

---

## 0. Per què aquest document

La reflexió del cuc defineix bé els **límits** del Xen. No defineix la seva **naturalesa**. La triangulació amb tres models ho va dir clar: es pot tenir un agent autònom, persistent i amb memòria que encara sigui una eina, no un individu. Letta ja fa agents persistents amb memòria que sobreviuen al canvi de model.

La pregunta de fons és:

> **Podem construir un individu digital que, amb el temps, sigui cada vegada més singular, més valuós per al seu propietari i més independent de la tecnologia que li permet existir?**

Aquest document respon set preguntes per acotar-ho. Si les respostes no es poden provar, 9xADN és un bon agent persistent i prou. Si es poden provar, és un laboratori de vida artificial amb una tesi pròpia.

### Què tenim avui per construir-hi (observat)

- **ADN**: la identitat i la predisposició del Xen. Fixa des de l'inici (contracte Life v1 congelat, CTO5).
- **Registre** (fins ara, «diari»): tot el que el Xen ha fet i vist. És la font de veritat: tot l'estat es pot reconstruir a partir del registre (`Replay`, `verify`). El registre v2 (CTO65, als documents tècnics «diari v2») ja porta els projectes reals.
- **Regles**: la taula global i versionada amb hash que diu com decideix el motor. La mateixa per a tots els Xens.
- **Experiència pròpia** (CTO12, aprovada): dues tendències (obertura, tenacitat) que es calculen del registre, retoquen pocs valors dins de marges fixos i es poden desfer.
- **Model d'IA**: avui no n'hi ha cap al nucli. Quan n'hi hagi, és opcional i només explica.

---

## 1. Què constitueix la identitat d'un Xen?

**Proposta.** Un Xen és la combinació de tres coses, i cap de les tres és el model:

| Peça | Què és | Pot canviar? |
|---|---|---|
| **Origen** | ADN + data d'inici + propietari | No. Si canvia, és un altre Xen |
| **Trajectòria** | El registre: tot el que ha viscut, en ordre, encadenat | Només creix. No es reescriu; es pot podar amb registre (§4 de «oblit») |
| **Criteri derivat** | El que en surt quan les regles llegeixen la trajectòria: l'experiència, l'agenda, què considera rellevant | Sí, és el que evoluciona |

La identitat és **origen + trajectòria contínua**. El criteri és la manifestació visible d'aquesta identitat, no la identitat mateixa.

Referents: **autopoiesi** (un ésser viu és la seva organització que es manté, no els seus materials) i **identitat narrativa** (som la història que ens ha passat). En termes del Xen: els materials (model, màquina, fins i tot les regles) poden canviar; l'organització (origen + registre encadenat) es manté.

**Estat:** l'origen i la trajectòria són **observats** (ADN, registre, hash). Que això basti per parlar d'identitat és **hipòtesi**.

---

## 2. Què pot canviar sense que deixi de ser ell mateix?

**Proposta de regla:** canvia el substrat, es manté la continuïtat.

| Pot canviar (continua sent ell) | No pot canviar (seria un altre Xen) |
|---|---|
| El model d'IA, o no tenir-ne cap | L'ADN |
| La màquina on corre (migració) | El propietari, sense un traspàs explícit i registrat |
| La versió de les regles, si es pot reproduir el registre amb la regla vella i la nova | La continuïtat del registre: un forat o una reescriptura trenca la identitat |
| Les fonts que llegeix (amb permís) | |
| El seu criteri, dins de marges | |

**El cas difícil:** les **quatre continuïtats** (vegeu la reflexió del cuc, §2). Canviar el model pot mantenir identitat, memòria i autoritat, però canviar el criteri. Proposta: el criteri **no** pot dependre del model. El model explica; el nucli decideix. Si en algun moment el model participa en decisions, cal una prova de continuïtat del criteri (§7, P3) abans d'acceptar-ho.

**Estat:** migració i canvi de model són **hipòtesis** amb prova el 24/12 i el 26–27/12.

---

## 3. Què vol dir que adquireixi experiència?

**Proposta.** Hi ha experiència quan **el que li ha passat canvia com decidirà a partir d'ara**, i aquest canvi és:

1. **Causat pel registre**, no per una instrucció ni pel model.
2. **Reproduïble**: amb el mateix registre i les mateixes regles, el mateix canvi.
3. **Explicable**: es pot dir quins fets l'han provocat.
4. **Reversible**: el propietari el pot desfer.

Acumular dades no és experiència. Un Xen amb mil troballes guardades que decideix igual que el primer dia no té experiència, té arxiu.

**Estat:** les dues tendències de CTO12 compleixen els quatre punts (**observat** al Lab). Que siguin prou riques per notar-se sobre projectes reals és **hipòtesi**.

---

## 4. Què vol dir que desenvolupi criteri?

**Proposta.** Hi ha criteri quan, **amb els mateixos recursos**, el Xen tria millor que:

- (a) una llista fixa a cegues (ja és la hipòtesi H2 de la validació, CTO62: agenda vs llista fixa en dies alterns sortejats);
- (b) ell mateix fa un mes;
- (c) un Xen nou sense historial.

«Millor» vol dir, per ordre: més troballes que el propietari considera útils, menys soroll, i no repetir errors ja corregits.

Triar no és tenir criteri: un sorteig també tria. El criteri és el que fa que triar amb historial guanyi a triar sense.

**Tres capacitats que el fan visible** (proposta per després de la v0.1):

- **Callar**: saber que avui no hi ha res que valgui la pena dir.
- **Dissentir**: qüestionar una decisió del propietari amb proves del seu propi historial («és la quarta vegada que…»).
- **Revisar-se**: tornar a una conclusió antiga i dir que s'equivocava.

**Risc a vigilar:** la **degradació del criteri** (reflexió del cuc, §7). Un criteri que només reforça el que el propietari ja fa no és criteri, és un mirall.

**Estat:** (a) té prova a la validació (30/12–12/1). (b) i (c) són **hipòtesis** sense prova. Dissentir i revisar-se són **aspiració**.

---

## 5. Què diferencia dos individus inicialment idèntics?

**Proposta:** només la trajectòria. Si dos Xens amb el mateix ADN, les mateixes regles i el mateix model viuen coses diferents, han d'acabar decidint diferent, de manera **consistent** (no per atzar), **explicable** (es pot assenyalar quins fets del registre ho causen) i **estable** (es manté si es canvia el model).

Aquesta és la prova més forta que la vida del Xen viu fora del model. És l'experiment I13 de la reflexió del cuc, i es pot construir sobre els **bessons del Xen Lab** (doc tècnic 09, §5):

1. Dos Xens idèntics, dades sintètiques, entorn tancat.
2. 30 dies d'experiències diferents.
3. 20 dilemes iguals per als dos. Es mesura la diferència.
4. Es canvia el model (o es treu) i es repeteix, amb diverses execucions de control per separar experiència i atzar.

Si les diferències es mantenen després del canvi de model, tenim la primera evidència que **una part del comportament adquirit resideix fora del model**.

**Estat:** **hipòtesi**. El Lab ja ho fa en simulació sense model; falta fer-ho amb projectes i amb model.

---

## 6. Què és la mort d'un Xen?

La reflexió del cuc parla molt de sobreviure i gens de morir. Proposta d'estats del cicle de vida:

| Estat | Què és | Reversible? |
|---|---|---|
| **Actiu** | Fa cicles | — |
| **Adormit** | No fa cicles (sense pressupost, sense màquina, o perquè el propietari l'ha aturat). El registre es conserva | Sí, sense perdre res |
| **Hibernat** | Només existeix com a `.9x` guardat. Ningú no l'executa | Sí, si algú el reactiva |
| **Orfe** | El propietari no hi pot accedir (credencials perdudes) però el Xen existeix | Sí, amb la recuperació en diferit de 7 dies (CTO31) |
| **Extingit** | El propietari ha decidit posar-hi fi: es destrueixen el `.9x`, les còpies conegudes i les claus | **No**. És l'única mort real |

**Principis proposats:**

- **Només el propietari pot extingir un Xen.** Ni 9xADN, ni un error, ni el model.
- **Aturar no és matar.** Un Xen adormit no perd res; tornar-lo a engegar no és «ressuscitar-lo».
- **L'extinció es demostra**: després d'extingir, no queda cap còpia que 9xADN pugui reactivar (prova P0 proposada a I12).
- **Oblit no és mort.** El propietari pot fer oblidar coses concretes al Xen (podar el registre deixant constància de què s'ha podat i qui ho ha demanat). Cal decidir si un Xen que ha oblidat continua sent el mateix individu. Proposta: sí, si el registre de la poda forma part de la trajectòria.
- **La mort del propietari** és un cas obert: herència, traspàs o extinció per defecte? Cal decidir-ho abans de tenir usuaris externs.

**Estat:** adormit i hibernat existeixen de fet (**observat**). Extinció verificable i oblit amb registre són **propostes** sense codi.

---

## 7. Quines proves permetrien sostenir que és vida artificial?

Proposta d'escala d'evidències, de menys a més. Cada graó és una afirmació que podem fer en públic **només** quan tingui prova.

| Graó | Afirmació | Prova | Quan |
|---|---|---|---|
| P1 | **Persisteix**: continua sent el mateix quan s'atura i torna | `verify` del registre després d'una aturada | Ja (observat) |
| P2 | **Sobreviu al substrat**: continua sent el mateix en una altra màquina i sense model | Prova de model (24/12) i de migració (26–27/12) | v0.1 |
| P3 | **Conserva l'autoritat i el criteri** quan canvia el model | Invariància de permisos (I9) i continuïtat del criteri (I12) | v0.1 |
| P4 | **Té agenda pròpia útil**: decidir què mirar guanya a una llista fixa | Validació H2, dies alterns sortejats (CTO62) | 30/12–12/1 |
| P5 | **Aprèn**: no repeteix errors corregits i tria millor que fa un mes | I12, mesura mensual | Gener |
| P6 | **És singular**: dos Xens idèntics divergeixen de manera estable i independent del model | Experiment de bessons (§5) | Primer trimestre de 2027 |
| P7 | **És valuós pel temps**: el seu historial aporta una cosa que un model nou no pot aportar | Comparar el Xen amb 6 mesos d'història amb un Xen nou amb el mateix model, sobre les mateixes decisions | Mitjan 2027 |

No cal afirmar que el Xen «està viu» en sentit biològic. Proposta de formulació honesta: **«vida artificial» vol dir que el Xen compleix, amb proves, persistència, independència del substrat, agenda pròpia, aprenentatge i singularitat.** Les definicions científiques (Langton, Ray, autopoiesi) són inspiració, no requisit.

---

## 8. El que se'n desprèn per al producte

- **El temps és el valor.** Un model nou és brillant el primer dia; no pot tenir tres anys d'història amb tu. El Xen acumula una cosa que no es copia: la trajectòria compartida. I és del propietari, fins i tot si deixa 9xADN.
- **Diferència amb Letta** (hipòtesi): a Letta la memòria és editable per l'agent i el model; al Xen, la vida és un registre encadenat i verificable i el criteri surt de regles deterministes. Si P3 i P6 surten bé, aquesta és la diferència demostrable.
- **El que no hem de dir**: res de «naixement», mascota o company. Parlar d'origen, trajectòria, criteri i proves.

## 9. Decisions obertes per a Albert

1. **Identitat = origen + trajectòria contínua.** L'acceptem com a definició de treball?
2. **El criteri no pot dependre del model** (el model explica, el nucli decideix). És una restricció forta per al futur; la mantenim?
3. **Estats del cicle de vida** (§6) i **només el propietari extingeix.** D'acord?
4. **Mort del propietari**: herència, traspàs o extinció per defecte?
5. **Escala d'evidències P1–P7** com a regla per a qualsevol afirmació pública sobre «vida».

## 10. Registre de versions

| Versió | Data | Canvis |
|---|---|---|
| v1 | 21/12/2026 | Primera versió |
