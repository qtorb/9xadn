# GTM · 10 · Els 10 co-investigadors: selecció, 5 preguntes i invitació

23/12/2026 · GTM (Claude) per a l'Albert · Estat: **GTM16 aprovada, opció A** (Albert, 23/12/2026); textos, paràgraf de privacitat i proposta per al 18/1, pendents · només documentació · **No s'ha enviat ni publicat res.** La invitació no surt fins al correu de novetats del Dj 14/1, després del veredicte del Dc 13/1.

## Primera pàgina

1. **Què demana la crida.** Candidatures, no accés. El text diu que encara no es pot tenir un Xen: el pilot depèn de les condicions de la MARCA39, que encara no es compleixen.
2. **Com triem.** Tres passos: cinc requisits de sí o no, places mínimes per perfil i, entre els que queden, atzar amb una regla escrita abans. Com a màxim 2 dels 10 són persones que ja coneixes.
3. **D'on surten.** El correu només arriba a qui va marcar novetats. Per no dependre d'aquesta llista ni dels teus contactes, proposo publicar la mateixa crida a 9xadn.com el 14/1 i enllaçar-la des de les comunitats que ho permetin.
4. **Si l'agenda no guanya**, la crida surt igual, però canvien dos paràgrafs: la pregunta passa a ser per què no, i es diu que el pilot espera fins que ho entenguem.
5. **Xoc de dates.** L'objectiu del CTO és el primer provador el Dl 18/1 ([PR 144](https://github.com/qtorb/9xadn/pull/144)), i una crida oberta el 14/1 no pot estar resolta en quatre dies. Proposo que el 18/1, si es fa, hi entri una de les 2 persones que ja coneixes, i que la resta es triï el 27/1.
6. **Privacitat.** La política publicada no cobreix les respostes a les preguntes. Cal afegir-hi un paràgraf abans del 14/1 (§5).

---

## 1. Com triem les 10 persones

### Pas 1 · Requisits (sí o no)

Tots cinc. Si en falta un, la persona no entra, encara que quedin places.

| # | Requisit | Es comprova amb | Per què |
|---|---|---|---|
| 1 | **3 o més projectes digitals vius.** Viu vol dir que algú el fa servir o que ha tingut un canvi els últims 60 dies | Pregunta 1 | MARCA22. Són 60 dies, i no 30, perquè entremig hi ha les festes |
| 2 | **2 o més repositoris de GitHub que pugui autoritzar**, amb activitat en CI, issues, PR o alertes de Dependabot | Pregunta 2 | El Xen només llegeix GitHub, i els quatre detectors aprovats (CTO66) només miren això. Sense aquesta activitat no pot trobar res |
| 3 | **Un cas real** d'una cosa que va descobrir tard | Pregunta 3 | Separa qui té el problema de qui només té curiositat |
| 4 | **Accepta les condicions:** el Xen viu al nostre servidor i en podem llegir el registre; la persona respon a cada proposta i ens deixa publicar els resultats del grup sense noms | Pregunta 5 | CTO30.2 i MARCA38 |
| 5 | **Major d'edat** | Ho diu la invitació | Esborrany de la política del pilot |

**Un canvi respecte del [doc 05 §3.3](05_distribucio_radical.md):** allà el requisit era «publicar el resultat». Aquí només és obligatori el resultat del grup; el nom de la persona i dels projectes és opcional. Si fos obligatori, quedarien fora els consultors amb projectes de clients.

### Pas 2 · Places mínimes

| Perfil | Mínim | Què ens ensenya |
|---|---|---|
| Fundadors en solitari i *indie makers*, amb productes propis | 3 | El cas més semblant al teu |
| Estudis i consultors, amb projectes de clients | 3 | Si «només lectura» és prou perquè un client hi digui que sí |
| Qui ho té tot al seu servidor o manté codi obert | 2 | Si accepten que el Xen visqui al nostre. És l'objecció més dura |
| Lliures | 2 | — |

I dos límits per al conjunt: **com a màxim 2 persones que ja coneixes** i **com a màxim 5 de la mateixa llengua** (de les tres de la web).

### Pas 3 · Atzar amb una regla escrita abans

Cada candidatura rep un número per ordre d'arribada. L'ordre de selecció surt d'una empremta que ja existeix: el SHA-256 del sorteig de la validació ([`validacio/sorteig.sha256`](../../validacio/sorteig.sha256)), combinat amb el número. Així ningú no pot triar l'ordre després de llegir les respostes, tu inclòs. Es baixa per la llista i s'accepta cada persona si encara es poden complir els mínims i els límits. Les 5 següents queden de reserva.

```bash
# Substitueix 1 2 3 pels números que compleixen els cinc requisits
S=$(cut -c1-64 validacio/sorteig.sha256)
for n in 1 2 3; do echo "$(printf '%s-%s' "$S" "$n" | sha256sum | cut -c1-12) $n"; done | sort
```

El repositori és privat. Perquè la regla es pugui comprovar des de fora, la pàgina de la crida ha de portar l'empremta i aquestes tres línies. En públic no en diem «sorteig» (MARCA27), sinó «l'atzar, amb una regla publicada».

### Si no n'hi ha prou

Si menys de 10 compleixen els requisits, comencem amb les que hi hagi i la crida continua oberta. No abaixem requisits ni omplim places amb coneguts.

### Calendari

| Dia | Què | Qui |
|---|---|---|
| Fins al Dt 12/1 | Paràgraf de privacitat i pàgina de la crida a punt, sense publicar | Web, amb el teu OK |
| Dc 13/1 | Veredicte. Tries la versió A o B de la invitació | Tu |
| **Dj 14/1** | Correu de novetats amb la crida i, el mateix dia, la pàgina | Tu |
| Dg 24/1 | Es tanca la crida | — |
| Dl 25 i Dt 26/1 | Selecció, amb la regla del pas 3 | Tu; jo preparo la taula, si les respostes no surten de la teva bústia (§5) |
| **Dc 27/1** | Resposta a tothom, també als que no hi entren | Tu |

**Si el 13/1 no hi ha veredicte** perquè la validació s'allarga, la crida no surt.

---

## 2. D'on surten les candidatures

| Via | A qui arriba | Límit |
|---|---|---|
| **1. Correu de novetats, 14/1** | Qui va marcar la casella de novetats | Qui només va demanar l'avís de llançament **no la pot rebre**: no ho va demanar |
| **2. Pàgina de la crida a 9xadn.com** (ca/es/en) | Qui arriba per Signals, per l'HN del 4/1 o per les comunitats | La web ja diu «Busquem 10 persones», però avui només recull el correu. Cal enllaçar-hi la crida |
| **3. Comunitats** (r/SideProject i r/indiehackers, previstes al doc 05 per a després del veredicte) | Desconeguts amb diversos projectes | Només si les normes ho permeten (pendents que les obris tu) i amb un text escrit per tu |
| **4. Reenviament** | Coneguts dels lectors, no teus | La persona reenvia la crida. Nosaltres no demanem ni desem cap correu de tercers |
| **5. Fil mensual d'HN «What are you working on?»** | Gent que hi explica els seus projectes; el [del 13/12](https://zeli.app/story/50880426.md) tenia més de 1.200 comentaris | Reserva, si falten candidatures. Hi expliques en què treballes, amb text teu; no hi responem a altres per captar-los |

**El que no fem: buscar persones a GitHub i escriure'ls.** Seria la via més directa, però les [normes de GitHub](https://docs.github.com/en/site-policy/acceptable-use-policies/github-acceptable-use-policies) prohibeixen fer servir la seva informació per enviar correus no sol·licitats als usuaris. A més, l'article 21 de la LSSI prohibeix els correus promocionals no demanats ([informe de l'AEPD](https://www.aepd.es/es/documento/2018-0164.pdf)), i una invitació així s'hi podria considerar.

---

## 3. Les 5 preguntes

```
1. Quins projectes digitals tens en marxa? Digues-ne entre tres i cinc: què fa cadascun, si és teu o d'un client, on corre i quan el vas tocar per última vegada. Si és d'un client, no en diguis el nom.

2. Quins tens a GitHub i de quins pots autoritzar la lectura? Digues què s'hi mou: proves automàtiques, issues, PR o alertes de dependències.

3. Quina és l'última cosa important d'un d'aquests projectes que vas descobrir tard? Què va passar, com te'n vas assabentar i quant de temps feia que passava?

4. Com saps avui si algun necessita atenció? Explica què mires, cada quant i amb quines eines, i quin projecte és el que mires menys.

5. Durant el pilot, el Xen viuria al nostre servidor i en podríem llegir el registre. Sabent això, què hi connectaries i què no? I què voldries que no publiquéssim mai?
```

| Pregunta | Què decideix |
|---|---|
| 1 | Requisit 1 i perfil (pas 2) |
| 2 | Requisit 2 |
| 3 | Requisit 3. Bona resposta: un fet amb data aproximada. Dolenta: «sempre se m'escapen coses» |
| 4 | No elimina ningú. És el punt de partida per saber si el Xen hi afegeix res |
| 5 | Requisit 4. «No hi connectaria res» vol dir que no entra, però la resposta ens serveix. Els límits que posi es respecten |

---

## 4. La invitació

És el bloc de la crida dins del correu del 14/1, **després** de les dues proves. El veredicte hi va inclòs, així que el correu no l'ha de repetir. Els buits entre claudàtors s'omplen el 13/1 amb el fitxer de resultats de la validació, que encara no existeix. Cap xifra s'escriu a mà ni es passa a percentatge.

### Text comú, amb el paràgraf del veredicte per triar

```
Busco 10 persones amb diversos projectes vius

[PARÀGRAF DEL VEREDICTE: A o B]

El detall és a Signals: [ENLLAÇ AL SENYAL DEL VEREDICTE]

Encara no es pot tenir un Xen. [FRASE DEL PILOT: A o B] Avui només busco amb qui fer-lo.

Hi encaixes si ets major d'edat, portes tres projectes digitals o més, teus o de clients, i en tens almenys dos a GitHub dels quals pots autoritzar la lectura.

Què et demanaria durant el pilot:
- Accés de només lectura als repositoris que tu triïs. El Xen no hi escriu res.
- Una resposta a cada proposta que et faci: sí, ara no, o és soroll.
- Permís per publicar els resultats del grup. El teu nom i els dels teus projectes, només si tu vols.

Què has de saber abans: durant el pilot, el teu Xen viurà al servidor de 9xADN i en podrem llegir el registre. Te'l podràs endur en un fitxer quan vulguis; ho estem construint i serà a punt abans que hi entri ningú.

Si t'interessa, respon aquest correu abans que s'acabi el 24 de gener amb aquestes cinc respostes. Amb dues o tres línies per pregunta n'hi ha prou:

[LES 5 PREGUNTES DEL §3]

No m'enviïs cap contrasenya, cap token ni cap dada de clients.

Si sou més de deu, no triaré els que conec. Reservo places per a perfils diferents i la resta ho decideix l'atzar, amb una regla que ja és publicada: [ENLLAÇ A LA PÀGINA DE LA CRIDA]. El 27 de gener et diré si hi ets o no.

Faré servir les respostes només per formar el grup: [ENLLAÇ A PRIVACITAT]

Si coneixes algú que hi encaixi més que tu, reenvia-li aquest correu.

Albert
```

### Versió A · L'agenda guanya

```
[PARÀGRAF DEL VEREDICTE]
Durant 14 dies, un Xen ha mirat els meus projectes de GitHub. Uns dies triava ell què mirar; els altres, seguia una llista fixa. He valorat les troballes sense saber de quins dies eren. Quan triava ell, em van ser útils [ÚTILS AGENDA] de [TOTAL AGENDA]; amb la llista fixa, [ÚTILS LLISTA] de [TOTAL LLISTA]. Segons el criteri que havíem escrit abans de començar, l'agenda pròpia guanya. Però és un sol cas, el meu, i el resultat és orientatiu. Ara vull saber si passa també amb projectes que no són meus.

[FRASE DEL PILOT]
El pilot començarà quan estiguin llestes les condicions que protegeixen qui hi entri, i encara no en tinc la data.
```

Si l'agenda guanya però falla alguna altra condició de la CTO62 (accions, soroll o dies oberts), s'hi afegeix: «No s'ha complert tot: [CONDICIÓ I RESULTAT].»

### Versió B · No demostrat

```
[PARÀGRAF DEL VEREDICTE]
Durant 14 dies, un Xen ha mirat els meus projectes de GitHub. Uns dies triava ell què mirar; els altres, seguia una llista fixa. He valorat les troballes sense saber de quins dies eren. Quan triava ell, em van ser útils [ÚTILS AGENDA] de [TOTAL AGENDA]; amb la llista fixa, [ÚTILS LLISTA] de [TOTAL LLISTA]. No queda demostrat que triar pel seu compte sigui millor. Ho publico igualment. Vull entendre per què, i amb els meus projectes sols no en tinc prou: necessito veure com són els d'altres persones i què se'ls escapa.

[FRASE DEL PILOT]
Abans de començar cap pilot he d'entendre què ha fallat, i no en tinc la data. Les teves respostes m'ajudaran a decidir què canviar.
```

### Què més canvia si surt la B

| | A · guanya | B · no demostrat |
|---|---|---|
| Què investiguem amb els 10 | Si es repeteix amb projectes d'altres | Què hauria de mirar un Xen, i on falla la nostra tria |
| Selecció | Igual | Igual. La pregunta 3 passa a ser la més valuosa: és la llista del que caldria detectar |
| Primer provador | Quan es compleixi la MARCA39 | No es posa data fins que hi hagi un canvi concret per provar |
| Resposta del 27/1 | «Ets dins del grup; t'aviso quan comenci» | «Ets dins del grup; primer et diré què hem canviat» |

**Avís.** La B pot sortir només per falta de dades: el 22/12 la [pàgina d'estat](https://9xadn.com/ca/estat/) deia que el Xen encara no havia trobat res per proposar. Si gairebé no hi ha troballes, canvia «No queda demostrat que…» per «Hi ha hagut massa poques troballes per saber si…».

**L'únic cas en què no enviaria la crida:** si durant la validació el Xen ha fet alguna cosa fora de la lectura autoritzada. Primer s'arregla i s'explica a Signals.

---

## 5. Privacitat: què cal revisar abans del 14/1

No hi haurà revisió d'advocat, per decisió teva (GTM10 i MARCA39). Per tant, cap persona externa haurà comprovat aquests punts.

| Què | Per què | Qui |
|---|---|---|
| **Afegir la selecció a la política** (text a sota) | La [política publicada](https://9xadn.com/ca/privacitat/) només parla del correu, l'idioma i la tria. Les respostes són dades noves amb una finalitat nova | Tu aproves; Web publica en ca/es/en |
| **Enviar només a qui va marcar novetats** | La resta només va consentir l'avís de llançament | Tu, a MailerLite |
| **No passar les respostes a MailerLite ni a cap IA** | No consten a la política com a destinació d'aquestes dades. Si vols que jo t'ajudi a llegir-les, abans s'ha d'afegir al text. Mentrestant, em pots passar només números, perfils i sí o no | Tu |
| **Respostes a la bústia, i enlloc més** | Arriben a albert@9xadn.com (OVH, ja declarat). La taula de selecció porta el número, no el nom | Tu |
| **Esborrar les respostes de qui no entra** | Proposo el 27/2, un mes després de la resposta. Les de reserva, també, si no han dit que volen esperar | Tu, amb recordatori |
| **Projectes de clients** | Hi pot haver confidencialitat. Per això les preguntes demanen no dir-ne el nom, i l'autorització del client és cosa de cada persona | Text ja fet |
| **Condicions del pilot** | Avaluació d'impacte, exportació, data de final i avís d'entrada. No bloquegen la crida; sí que hi entri algú (CTO30.5, MARCA39) | CTO, Marca i tu |

**Paràgraf per a la política, per aprovar:**

```
Si et presentes per ser una de les 10 persones del pilot. Faré servir el teu nom, el teu correu i les teves respostes només per formar el grup, amb el teu consentiment. Les rebo a la bústia, allotjada a OVH, i no les afegeixo a la llista de correu. Si no hi entres, les esborraré com a molt tard el 27 de febrer de 2027, tret que em demanis quedar en reserva. Si hi entres, les conservaré fins que s'acabi el pilot. Pots retirar la candidatura quan vulguis escrivint a hola@9xadn.com.
```

---

## 6. Decisió

### GTM16 · Com es formen els 10 co-investigadors

| Opció | Pros | Contres |
|---|---|---|
| **A. Crida oberta (correu i pàgina), cinc requisits, places per perfil i atzar amb regla publicada; màxim 2 coneguts** (recomanada) | No depèn dels teus contactes. Es pot explicar i comprovar, com la validació | La selecció no acaba fins al 27/1. Pot entrar algú que tu no hauries triat |
| B. Crida oberta i tries tu les 10 | Més control sobre el grup | Tendeix a qui ja coneixes, i no es pot comprovar |
| C. Només el correu de novetats | Cap pàgina nova | Tot depèn de quanta gent va marcar novetats |

**Decidit (Albert, 23/12/2026):** opció A, «Crida oberta i regla publicada», triada a la targeta de decisió del fil de GTM. Registrada al [registre](../brand/03_Registre_decisions.md).

**Encara per decidir:**

- El paràgraf de privacitat del §5, abans del 14/1.
- El primer provador del 18/1: proposo que, si es manté la data, sigui una de les 2 persones que ja coneixes.
- El text de la invitació (§4), després de la revisió de Marca.

### Notes per als altres rols

```
CTO · La validació necessita un fitxer de resultats amb quatre recomptes: útils i total de l'agenda, útils i total de la llista fixa. La invitació del 14/1 només els copia. I la crida oberta no es tanca fins al 24/1: el 18/1 només hi podria entrar una persona que l'Albert ja conegui.

Marca · Revisió del text del §4 abans del 13/1 (MARCA27, MARCA38). El castellà i l'anglès es fan quan el català estigui tancat.

Web · Pàgina de la crida en ca/es/en i paràgraf de privacitat, a punt el 12/1 i publicats el 14/1 amb l'OK de l'Albert.
```

## Fonts

- Repositori: [doc 05](05_distribucio_radical.md), [doc 04](04_privacitat_llista_espera.md), [pla v0.1](../tech/25_pla_v0.1_provadors.md) (CTO62), [detectors](../tech/26_diari_v2_projectes.md) (CTO66), [privacitat del pilot](../brand/lliuraments/12_privacitat_pilot/README.md) (MARCA37–MARCA40), [paraules](../brand/lliuraments/08_plataforma/03_paraules_i_veu.md) (MARCA27).
- Externes, consultades el 23/12/2026: normes d'ús de GitHub (§7), informe 2018-0164 de l'AEPD i fil d'HN de desembre. Les de GitHub i l'AEPD, en còpies del 19/11 i del 22/12.
