# 9xADN · GTM 01 · Mapa de canals i pla abans del llançament

19/12/2026 · Versió 0.1 · Preparat per Claude (rol GTM, [docs/rols/GTM.md](../rols/GTM.md)) per a l'Albert Garcia Pujadas · Estat: proposta, pendent de decisió

## Primera pàgina

1. **Recomanació:** començar ara amb dos canals que ja són teus, **qtorb.com** com a font enllaçable i **X + LinkedIn** per portar-hi gent, amb una sola peça a la setmana (≈ 2 h teves en total).
2. Per què: no hi ha res per provar ni per descarregar, i aquests dos canals no ho necessiten. Les comunitats (Hacker News, Reddit, Lobsters) sí que ho necessiten, o hi estàs de nouvingut.
3. Hacker News s'ha d'esperar: Show HN és per a «something you've made that other people can play with», i les normes ara prohibeixen el text generat o editat amb IA. Els meus textos no hi serveixen; allà escrius tu.
4. A 9xadn.com només hi ha la pàgina «Site en construction» d'OVH, sense HTTPS. Abans del llançament cal una pàgina pròpia on apuntar (nota per a Marca i el CTO, §5).
5. Els 7 dies reals del teu Xen (dies 6 a 13) són el primer contingut de debò: un resum quan acabin, no un directe (§4).
6. **Risc principal:** el teu públic d'ara (6.049 seguidors a X, tècnic i en castellà, que et coneix per IA, agents i seguretat) no és el públic general del Xen. Hi ha el risc de construir audiència per a RosmarOps i no per a 9xADN. Es mitiga mesurant qui demana provar-ho, no les impressions.
7. Segon risc: parlar en públic del nom 9xADN i de «Xen» abans de la D07 (grafia i disponibilitat jurídica). Proposo dir «nom de treball» (GTM3).
8. **Et demano decidir:** GTM1 (canals primer), GTM2 (mètrica de cada canal), GTM3 (nom en públic abans de la D07) i GTM4 (què es publica dels 7 dies).
9. Per aprovar-ho tal com està tens un bloc per enganxar al final (§6). Una PR fusionada no aprova cap decisió.
10. Res d'aquest document s'ha publicat ni enviat. Els textos de la §7 són per si els vols fer servir tu.

---

## 1. Inventari del que ja tenim

Llegenda: **C** = comprovat avui (19/12/2026), amb la font. **S** = suposició o dada que no he pogut veure; et demano confirmar-la.

### Comptes i públic de l'Albert

| Actiu | Què hi ha | Estat |
|---|---|---|
| qtorb.com | Blog personal en castellà (WordPress). 371 pàgines d'entrades a la portada. Temes recents: IA, agents (B2A), desinformació, geopolítica. Té feed RSS (`/feed/`). No té formulari de subscripció ni butlletí | C · [qtorb.com](https://www.qtorb.com/) |
| qtorb.com · «Quién es» | Més de 30 anys en digital i màrqueting, més de 20 ensenyant. Ogilvy Interactive, eresMas, Cálico Electrónico, OneMojito | C · [pàgina](https://www.qtorb.com/quien-es-albert-garcia-pujadas/) |
| X @qtorb | 6.049 seguidors, 16,4 k publicacions, des del 2007. Bio: cofundador de Foxize i DevsHealth, professor a BSM-UPF, uxmachine.app, RosmarOps. Escriu en castellà | C · [x.com/qtorb](https://x.com/qtorb) |
| X · fils de RosmarOps | Dos fils recents: 2/12 («Tengo un equipo que no duerme», 511 visualitzacions) i 20/11 (un amic l'instal·la a Linux, 559 visualitzacions), amb 2 a 5 «m'agrada» cadascun | C · xifres públiques vistes el 19/12 |
| LinkedIn albertgpujadas | El perfil existeix (enllaçat des de rosmarops.com). No l'he pogut obrir sense iniciar sessió: no sé quants seguidors ni quin abast té | S · cal la teva xifra |
| Hacker News | Cap enviament de rosmarops.com a l'índex d'Algolia i cap activitat de l'usuari «qtorb». O no s'hi ha publicat, o es va fer amb un altre usuari | C (cerca a hn.algolia.com) · S sobre l'usuari |
| Reddit | No he pogut obrir Reddit des d'aquí (bloquejat per a mi). No sé si hi tens compte ni historial | S |
| GitHub qtorb | `qtorb/rosmarops` públic amb 2 estrelles. `qtorb/9xadn` és privat | C · API de GitHub |
| Bluesky, Mastodon, butlletí propi | Cap rastre a qtorb.com ni a rosmarops.com | S · probablement no n'hi ha |

### Què ha après distribuint RosmarOps

Comprovat: les regles de la skill `rosmarops-distribucion` (com escriu l'Albert per a cada canal) i el que és públic a rosmarops.com i X. No he vist dades de GA4 ni de Search Console de rosmarops.com.

- **Format que s'aguanta:** una crònica setmanal (Weekly chronicle 1, 2 i 3, publicades el 2, el 10 i el 18 de desembre) i articles pràctics sobre agents. És un ritme setmanal que l'Albert ja manté. C · [sitemap](https://rosmarops.com/sitemap.xml)
- **Veu:** primera persona, sense to comercial, sense emojis i com a molt dos hashtags. A X, fils de 3 a 7 posts on el primer s'aguanta sol. A LinkedIn, 120 a 250 paraules i una pregunta real al final. C · skill
- **Abast:** els fils sobre RosmarOps a X fan uns 500 visualitzacions, una part petita dels 6.049 seguidors. Llegeixo que el públic de l'Albert no es mou en massa per un projecte nou. Amb dues dades no se'n pot treure cap tendència. C (dada) · interpretació meva
- **Hacker News i Reddit:** la skill hi té regles (Show HN només per a producte, Reddit només on les normes ho permetin), però no he trobat cap rastre de publicacions. Et demano si s'hi va publicar i què va passar. S
- **Lliçó de la casa:** «lo que no se leyó no cuenta como limpio». Amb volums baixos, no se'n treuen tendències. Ho aplico a la mesura (GTM2).

### Pàgines públiques

| Pàgina | Estat | Font |
|---|---|---|
| 9xadn.com | Pàgina d'aparcament d'OVH («Site en construction»), només HTTP | C |
| Lloc públic ca/es/en (P1 Inici, P2 Troballa, P3 Com funciona, `/estat`, índex de troballes) | Previst als wireframes. MARCA4, MARCA5 i MARCA6 aprovades. No construït; el CTO encara no n'ha fet el disseny | C · [05](../brand/lliuraments/05_wireframes/README.md) |
| P4 Perfil públic del Xen | Desactivat per defecte (MARCA4) | C |
| P5 Invitació `/i/{codi}` | Previst, sense indexar. Depèn dels comptes (CTO30) | C |
| Butlletí o llista de correu | No existeix. Depèn de CTO30 | C |
| Telemetria per origen | Proposta (lliurament 07, PR 38 oberta): cinc orígens, cap per xarxa | C · [PR 38](https://github.com/qtorb/9xadn/pull/38) |

---

## 2. Canals candidats

Cost = hores teves a la setmana, comptant que jo preparo l'esborrany. Normes llegides el 19/12/2026.

### Canals propis

| Canal | A qui arriba | Contingut sostenible | Cost | Risc | Com es mesura |
|---|---|---|---|---|---|
| **Pàgines de troballa** (P2) | Gent que busca un tema a Google o pregunta a una IA | Cada troballa publicada per la persona (opt-in) | 0 h un cop construït | No existeix fins al llançament. Si ningú publica, no hi ha abast | Search Console, Bing, robots d'IA per troballa (07) |
| **«Com funciona un Xen»** i **`/estat`** | Qui arriba d'un enllaç i vol saber si és seriós | Una pàgina viva que diu què és real i què es prova | 0,5 h quan canvia alguna cosa | Prometre més del que hi ha | Visites per origen; enllaços entrants |
| **Pàgina d'espera a 9xadn.com** | Tothom que vegi un post teu | Una pàgina estàtica: què és, en quin punt està i on seguir-ho (RSS de qtorb.com o X) | 0 h, però demana Marca i CTO | Sense comptes no es pot recollir cap correu | Visites per origen (§5) |
| **Butlletí** | Qui ja ha demanat saber-ne més | Un correu per fita, no setmanal | 1 h per enviament | Abans de CTO30 implica una eina externa i dades personals | Altes, baixes, clics |

### Canals de l'Albert

| Canal | A qui arriba | Contingut sostenible | Cost | Risc | Com es mesura |
|---|---|---|---|---|---|
| **qtorb.com** | Lectors fidels del blog i cercadors en castellà. Feed RSS | Un «quadern de construcció» del Xen: una entrada per fita, cada setmana o cada dues | 1–1,5 h (revisar el meu esborrany i retocar-lo) | Les entrades del Xen es perden entre les de geopolítica i economia | Visites a aquestes entrades (la teva analítica de qtorb.com) i clics cap a 9xadn.com quan existeixi |
| **X @qtorb** | 6.049 seguidors, tècnics, en castellà | Un fil per entrada de qtorb.com, amb l'enllaç a l'últim post | 0,25 h + respostes | Uns 500 visualitzacions per fil: poc abast. El públic és d'IA i seguretat, no general | Clics a l'enllaç (estadístiques de X) i respostes que pregunten «com ho provo» |
| **LinkedIn** | Xarxa professional (S: mida desconeguda) | Mateixa peça en 120–250 paraules, amb l'enllaç al final o al primer comentari | 0,25 h + respostes | Mateix desajust de públic. L'algoritme castiga els enllaços externs (S) | Clics i comentaris amb pregunta real |
| **Crònica setmanal de RosmarOps** | Lectors de rosmarops.com | Res. 9xADN és independent de RosmarOps (README del repo) | — | Barrejar els dos projectes | — |

### Comunitats

| Comunitat | A qui arriba | Què hi permeten les normes vigents | Quan | Cost | Com es mesura |
|---|---|---|---|---|---|
| **Hacker News** | Públic tècnic global, en anglès | Show HN: «something you've made that other people can play with»; prohibeix «landing pages», «sign-up pages» i «blog posts». Normes generals: «don't use HN primarily for promotion» i «Don't post generated text or AI-edited text». [Show HN](https://news.ycombinator.com/showhn.html) · [normes](https://news.ycombinator.com/newsguidelines.html) | Quan hi hagi un Xen que es pugui fer néixer sense registre. Abans, només un enviament normal d'un article teu si de debò interessa | 2–4 h el dia que es publica (respondre comentaris) | Visites amb origen `hn` i comentaris |
| **Lobsters** | Programadors, en anglès | Accés per invitació. L'autopromoció ha de ser menys d'un quart de la teva activitat de l'últim any, i els usuaris nous (70 dies) no en poden fer. [about](https://lobste.rs/about) | No abans d'un any de participació | Alt | — |
| **Reddit, norma general** | — | Política d'spam (actualitzada el 30/10/2026): «be thoughtful about the frequency of posting» quan enllaces un negoci propi; prohibeix fer servir eines d'IA generativa per facilitar spam. Cada comunitat pot ser més estricta. [Spam](https://support.reddithelp.com/hc/en-us/articles/360043504051-Spam) | — | — | — |
| **r/opensource** | Programari lliure | Segons [PPC Land](https://ppc.land/r-opensource-bans-ai-built-projects-for-its-98-000-weekly-visitors/) (25/10/2026), els moderadors hi vetaven projectes que «uses AI, is made by AI, or is intended for AI» i demanaven un any de manteniment. No he pogut llegir la norma original | Descartat: 9xADN està fet amb agents i no hi ha llicència | — | — |
| **r/artificial**, **r/alife**, **r/SideProject**, **r/wikidata**, **r/catalunya** | IA general, vida artificial, projectes propis, Wikidata, Catalunya | **No llegides:** Reddit em bloqueja l'accés des d'aquí. Normes a: [r/artificial (autopromoció)](https://www.reddit.com/r/artificial/wiki/guidelines/selfpromo), [r/alife](https://www.reddit.com/r/alife/about/rules), [r/SideProject](https://www.reddit.com/r/SideProject/about/rules), [r/wikidata](https://www.reddit.com/r/wikidata/about/rules), [r/catalunya](https://www.reddit.com/r/catalunya/about/rules). Abans de publicar-hi, cal que les obris tu | Després del llançament, i només on ja participis | 1–2 h per publicació | Visites amb origen `reddit` |

### Bucles del producte

Tots depenen del lloc públic i dels comptes. Abans del llançament no existeixen.

| Bucle | Com funciona | Què demana | Mesura |
|---|---|---|---|
| Troballa compartida | La persona publica una troballa (MARCA4) i la comparteix on vol. La P2 convida a «fer néixer un Xen que surti d'aquí» | Lloc públic (CTO), imatge OG del camí (Marca) | `cta_neix` des de `troballa` (07) |
| Invitació | P5: qui convida ensenya què ha trobat el seu Xen | CTO30 i límit d'invitacions per persona. Res de contactes importats ni d'enviaments automàtics | `invitacio_enviada` i visites amb origen `invitacio` |
| Cercadors i IA | Cada troballa és una pàgina citable en ca/es/en (MARCA5, MARCA6) | Lloc públic | Search Console, Bing, robots d'IA (07) |

### Aliances

| Aliat | Per què encaixa | Què hi guanya l'altra part | Norma o via | Quan |
|---|---|---|---|---|
| **Comunitat de Wikidata** | El Xen llegeix només Wikidata i Wikipedia (CTO1, CTO2) | Un cas d'ús nou de les seves dades, amb font a cada pas | El resum setmanal de Wikidata té apartats editables per a «Press, articles, blog posts» i «Tool of the week». C · [Status updates/Next](https://www.wikidata.org/wiki/Wikidata:Status_updates/Next) | Quan hi hagi una pàgina pública per enllaçar |
| **Artificial Life Newsletter (ISAL)** | «Vida sintètica» és la categoria de la marca (MARCA7) | Un experiment concret per als seus lectors | Bimensual, accepta propostes per un formulari i publica peces «Shared by» lectors. C · [RSS](https://alife-newsletter.github.io/Newsletter/RSS.xml) | Després dels 7 dies, amb resultats explicats sense exagerar |
| **Divulgadors i newsletters sobre IA i desinformació** | Els temes de qtorb.com són els suggeriments de l'O2 | Una història que no és «un altre xat» | Contacte personal de l'Albert | Després del llançament |
| **Alumnes i col·legues de BSM-UPF i Foxize** | Xarxa de l'Albert. Fase 1 de recerca (8 persones) | Provar-ho primer | Invitació personal, amb consentiment (02_recerca) | Ara mateix, però és recerca, no distribució |

---

## 3. Per on començar ara

**Recomano dos canals i una preparació:**

1. **qtorb.com com a font.** És teu, és indexable, té RSS i ja hi publiques. Una entrada per fita fa de pàgina enllaçable mentre 9xadn.com no existeix. Cost: 1–1,5 h a la setmana.
2. **X i LinkedIn com a portaveus.** La mateixa peça adaptada, amb l'enllaç a qtorb.com. Cost: 0,5 h més les respostes.
3. **Preparar 9xadn.com.** Una pàgina estàtica d'espera amb HTTPS i ca/es/en, perquè tot el que publiquis tingui un lloc on apuntar el dia del llançament. Cost per a tu: decidir-ho. La feina és de Marca i del CTO (§5).

**Per què aquests:** no demanen programari per distribuir ni comptes nous. Aprofiten un hàbit que ja tens (la crònica setmanal de RosmarOps). Les comunitats penalitzen qui hi arriba amb una cosa que no es pot provar. I a HN els meus textos no s'hi poden fer servir.

**Què deixo per després:** Hacker News (quan es pugui fer néixer un Xen sense registre), Reddit (quan hagis llegit les normes de cada comunitat i hi participis), aliances (quan hi hagi una pàgina pública) i el butlletí (quan hi hagi CTO30).

**Total:** unes 2 h a la setmana. Si no les tens, la versió mínima és un fil a X i un post a LinkedIn per fita, sense entrada al blog (≈ 0,75 h).

---

## 4. Els 7 dies reals del Xen d'Albert (dies 6 a 13)

Avui (19/12/2026) la prova encara no ha començat: el VPS és al runbook del dia 0 ([ops/01](../ops/01_vps_dia0.md)). Res d'això es publica sense el teu sí, peça a peça.

**Què es publicaria.** Un sol resum quan acabin els 7 dies, no un directe. A qtorb.com en castellà, amb un fil a X i un post a LinkedIn. Contingut:

- El punt de partida, només si tu el vols ensenyar.
- Què va fer cada dia, en una línia: troballa, res nou, font fallida o pausa (els quatre estats de la R2).
- Una o dues troballes amb el camí i la font de Wikipedia.
- Els dies sense res, explicats. La honestedat és el contingut: «el primer cicle pot tornar sense res» (05).
- Què vas aprendre tu i què canviaràs.

**On.** Primer qtorb.com, després X i LinkedIn enllaçant-hi. Res a HN ni a Reddit: no hi ha res per provar.

**Límits.**

- Un sol Xen i una sola persona. Es diu així, sense extrapolar.
- Cap xifra del Lab ni de les proves (T, R5) presentada com a prova de qualitat.
- Cap paraula de la llista de fora: «consciència», «intel·ligent», «bot». «Evoluciona» només si l'ajust (CTO12) s'ha activat de debò durant la prova, i amb el límit al costat (MARCA7).
- El diari complet no es publica. L'excepció de memòria al VPS (CTO4 v2) és només per a aquesta prova.
- Ni el codi ni l'enllaç al repo: la llicència està pendent.
- Si algun dia falla el VPS, es diu.

**Variant de baix cost.** Un post curt a X cada dia de la prova amb l'estat del dia, sense enllaç. Té més risc: compromet 7 dies seguits i ensenya el resultat abans que l'hagis mirat amb calma. No el recomano (GTM4).

---

## 5. Notes per als altres rols

Llestes per passar. Cada una és curta i adreçada a un sol rol.

**Per a Marca**

```
Nota del GTM (docs/gtm/01_canals.md, §5). Tres coses:

1. Telemetria (lliurament 07, PR 38). A `pagina_vista`, l'origen té cinc valors.
   Per saber quin canal funciona en caldrien més, d'una llista tancada:
   cerca, ia, invitacio, directe, altre, qtorb, x, linkedin, hn, reddit,
   butlleti, wikidata.
   Proposta: llegir-lo d'un paràmetre curt a l'URL (per exemple ?o=x) quan hi
   és, i si no, de la capçalera Referer. Un valor fora de la llista compta com
   a «altre». Res no es desa al dispositiu ni porta cap identificador. La
   pàgina ha de tenir rel=canonical sense el paràmetre, perquè no surtin URL
   duplicades a cercadors.

2. Peces visuals (quan hi hagi D07 o amb el nom de treball):
   - targeta per compartir 1200×630 (X, LinkedIn, OG) amb la frase
     «Un experiment de vida sintètica» i un camí d'exemple;
   - la mateixa en vertical 1080×1350 per a LinkedIn;
   - plantilla del «dia del Xen» (un dels quatre estats de la R2) per al resum
     dels 7 dies.
   Sense mascota ni criatura.

3. 9xadn.com encara és la pàgina d'aparcament d'OVH. Abans del llançament
   caldria una pàgina estàtica d'espera (ca/es/en) basada en la P1: què és,
   en quin punt està, què és real (/estat) i on seguir-ho. Sense formulari.
```

**Per al CTO**

```
Nota del GTM (docs/gtm/01_canals.md, §5). Tres necessitats de canal, no
encàrrecs:

1. 9xadn.com: avui és la pàgina d'aparcament d'OVH i només respon per HTTP.
   Abans de qualsevol publicació que hi apunti, cal HTTPS i una pàgina estàtica
   d'espera (contingut de Marca). Lleugera, sense JS ni eines de tercers.

2. Llista d'espera: no en vull cap abans de CTO30. Quan hi hagi comptes,
   proposa'm un «avisa'm» amb doble confirmació, només l'adreça, una sola
   finalitat (avisar del llançament), baixa en un clic i esborrat real.
   Sense eines externes de butlletí si es pot evitar.

3. Invitacions (P5): límit per persona i res d'importar contactes ni
   d'enviaments automàtics. L'origen `invitacio` ha d'arribar a la telemetria
   sense identificar qui convida.
```

---

## 6. Decisions proposades

### GTM1 · Quins canals primer

| Opció | Pros | Contres |
|---|---|---|
| **A. qtorb.com + X + LinkedIn ara, i preparar 9xadn.com** (recomanada) | Canals teus, sense comptes nous. Ritme que ja tens. ≈ 2 h a la setmana | Públic tècnic i en castellà, no el públic general del Xen |
| B. Només X i LinkedIn | ≈ 0,75 h a la setmana | No queda cap pàgina enllaçable ni indexable fins al llançament |
| C. No fer res fins al llançament | 0 h. Cap risc de prometre | El dia del llançament no hi ha ningú esperant |
| D. Comunitats ara (HN, Reddit) | Molt d'abast potencial | Les normes demanen una cosa que es pugui provar. Risc de bloqueig i de cremar la primera impressió |

**Recomanació: A.**

### GTM2 · Mètrica de cada canal

Abans del llançament no hi ha conversions. Proposo una mètrica principal per canal que compti intenció, no atenció.

| Canal | Mètrica principal | Secundària | D'on surt |
|---|---|---|---|
| qtorb.com | Visites a les entrades del Xen | Clics cap a 9xadn.com | La teva analítica de qtorb.com (S: no sé quina és) |
| X | Clics a l'enllaç per fil | Respostes que pregunten com provar-ho | Estadístiques del post |
| LinkedIn | Clics a l'enllaç | Comentaris o missatges que demanen provar-ho | Estadístiques del post |
| Tots, abans del llançament | **Persones que demanen provar-ho**, comptades a mà, sense desar noms | — | Tu, en un recompte setmanal |
| Després del llançament | `cta_neix` per origen (valors de la §5) | Naixements fets per origen | Telemetria, capa 1 |

| Opció | Pros | Contres |
|---|---|---|
| **A. Intenció (clics i demandes de provar-ho)** (recomanada) | Diu si el canal porta gent que vol el Xen | Números petits, poc soroll |
| B. Abast (impressions, seguidors) | Fàcil de llegir | No distingeix el públic de RosmarOps del de 9xADN |
| C. Cap mètrica fins al llançament | Zero feina | No sabrem quin canal prioritzar |

**Recomanació: A.** Amb menys de 20 casos, recomptes i no percentatges (com el lliurament 07).

### GTM3 · El nom en públic abans de la D07

La D07 (grafia comercial, ús de «Xen» i disponibilitat jurídica) està pendent.

| Opció | Pros | Contres |
|---|---|---|
| A. Fer servir 9xADN i Xen sense matisos | Construeix nom des del primer dia | Si la D07 canvia el nom, es perd el que s'ha construït i pot haver-hi conflicte de marca |
| **B. «9xADN (nom de treball)» i parlar d'«un experiment de vida sintètica»** (recomanada) | Honest. Si canvia, el canvi s'explica sol | Una mica menys memorable |
| C. No dir cap nom fins a la D07 | Cap risc jurídic | Ningú no pot buscar-lo ni recordar-lo |

**Recomanació: B.**

### GTM4 · Què es publica dels 7 dies reals

| Opció | Pros | Contres |
|---|---|---|
| **A. Un resum quan acabin, amb el teu sí abans** (recomanada) | Tu tries què s'ensenya. Una sola peça | Cap tensió de directe |
| B. Un post diari a X durant la prova | Seguiment en temps real | 7 dies seguits de feina i exposició sense revisió |
| C. No publicar res de la prova | Prova privada intacta | Es perd el primer contingut real |

**Recomanació: A.**

**Per aprovar-les tal com estan:**

```
GTM1: opció A (qtorb.com + X + LinkedIn ara, i preparar 9xadn.com).
GTM2: opció A (intenció per canal; recomptes amb n < 20).
GTM3: opció B («9xADN (nom de treball)»).
GTM4: opció A (un resum quan acabin els 7 dies, amb el meu sí abans).
Registra-les com a decisions meves.
```

---

## 7. Primers textos, llestos per enganxar

Tot el que diuen es pot comprovar avui al repo o al registre de decisions. No diuen que el Xen ja corri en real, perquè encara no ho fa. Cap enllaç a 9xadn.com fins que hi hagi la pàgina d'espera. L'enllaç de X i LinkedIn és el de l'entrada de qtorb.com un cop publicada (`[ENLLAÇ]`).

Per si vols contrastar-ho: el motor tria cada pas amb Wikidata i ensenya la font de Wikipedia (CTO1); no fa servir IA generativa (D11); fa un cicle al dia, amb un màxim de 60 peticions, 12 passos i una troballa (CTO9); l'ADN surt a l'atzar en néixer i no es torna a sortejar (MARCA3).

### qtorb.com · castellà · entrada

```
Título: Estoy construyendo un experimento de vida sintética

Llevo unas semanas con un proyecto nuevo. Se llama 9xADN, de momento como nombre de trabajo, y es un experimento de vida sintética.

La idea es sencilla de contar y difícil de hacer. Le dejas a una entidad digital una curiosidad abierta. Ella la sigue por su cuenta, dentro de unos límites, y vuelve con pocas cosas: lo que ha encontrado y el camino que ha hecho para llegar.

A esa entidad la llamo Xen. No es un chat ni un asistente. No le pides nada concreto ni le haces preguntas. Sale a explorar y vuelve.

Lo que hay hecho hoy:

- El Xen decide cada paso a partir de Wikidata y te enseña la fuente en Wikipedia. Así cualquier hallazgo se puede comprobar.
- No usa IA generativa para decidir. El motor es determinista: con los mismos datos, hace lo mismo, y se puede explicar por qué.
- Sale una vez al día, con un presupuesto fijo: como mucho 60 peticiones, 12 pasos y un hallazgo.
- Nace con un ADN al azar, de nueve rasgos, que no se elige ni se vuelve a sortear.

Lo que no hay todavía: nadie más que yo puede tener uno. Está en prueba privada, sin licencia y sin nada que descargar.

Lo construyo como RosmarOps, con agentes de IA en papeles separados: uno propone, otro revisa sin haber visto cómo se hizo y otro escribe el código. Yo decido.

Pronto mi propio Xen pasará siete días reales explorando. Cuando acaben, contaré aquí lo que hizo, también los días en que volvió sin nada.

Si te interesa probarlo cuando se pueda, dímelo en X o en LinkedIn.
```

### X · castellà · fil

```
1/5 Llevo unas semanas construyendo un experimento de vida sintética. Nombre de trabajo: 9xADN.

Le dejas una curiosidad abierta a una entidad digital, el Xen. La sigue por su cuenta y vuelve con poco: lo que ha encontrado y el camino.

2/5 No es un chat. No le preguntas nada. Sale una vez al día, con un presupuesto fijo (60 peticiones, 12 pasos, un hallazgo como mucho), y vuelve.

3/5 Decide cada paso con Wikidata y te enseña la fuente en Wikipedia. Sin IA generativa: el motor es determinista y se puede explicar por qué fue por ahí.

4/5 Nace con un ADN de nueve rasgos al azar que no se elige ni se vuelve a sortear. Está en prueba privada: nadie más puede tener uno todavía.

5/5 Pronto mi Xen pasará siete días reales explorando. Lo contaré todo, también los días en que vuelva sin nada.

[ENLLAÇ]
```

### LinkedIn · castellà · post

Variant A, amb l'enllaç al final:

```
Llevo unas semanas construyendo un experimento de vida sintética.

Nombre de trabajo: 9xADN. La idea: dejas a una entidad digital, el Xen, una curiosidad abierta. La sigue por su cuenta, dentro de unos límites, y vuelve con poco: lo que ha encontrado y el camino que ha hecho.

No es un chat ni un asistente. No le pides nada concreto.

Lo que hay hoy:
- Decide cada paso con Wikidata y enseña la fuente en Wikipedia.
- No usa IA generativa para decidir. El motor es determinista y explicable.
- Sale una vez al día, con un presupuesto fijo: 60 peticiones, 12 pasos y un hallazgo como mucho.
- Nace con un ADN de nueve rasgos al azar que no se elige.

Lo que no hay: nadie más que yo puede tener uno. Es una prueba privada, sin licencia y sin nada que descargar.

Pronto mi Xen pasará siete días reales explorando. Contaré lo que hizo, también los días en que volvió sin nada.

Una pregunta para quien trabaja con IA: ¿qué te haría confiar en algo que explora por ti sin que se lo pidas?

[ENLLAÇ]
```

Variant B: el mateix text sense la darrera línia, i al primer comentari:

```
Lo cuento con más detalle aquí: [ENLLAÇ]
```

### Hacker News

Cap text. Les normes diuen «Don't post generated text or AI-edited text», i no hi ha res per provar. Quan es pugui fer néixer un Xen sense registre, et preparo una llista del que convé explicar al primer comentari i de les objeccions previsibles, perquè ho escriguis tu.

---

## Fonts

Consultades el 19/12/2026: [qtorb.com](https://www.qtorb.com/), [x.com/qtorb](https://x.com/qtorb), [rosmarops.com/sitemap.xml](https://rosmarops.com/sitemap.xml), [Show HN](https://news.ycombinator.com/showhn.html), [normes de HN](https://news.ycombinator.com/newsguidelines.html), [Lobsters](https://lobste.rs/about), [política d'spam de Reddit](https://support.reddithelp.com/hc/en-us/articles/360043504051-Spam), [PPC Land sobre r/opensource](https://ppc.land/r-opensource-bans-ai-built-projects-for-its-98-000-weekly-visitors/), [Wikidata Status updates](https://www.wikidata.org/wiki/Wikidata:Status_updates/Next), [ALife Newsletter](https://alife-newsletter.github.io/Newsletter/RSS.xml). Cerca a hn.algolia.com de «rosmarops» i de l'usuari «qtorb». Al repo: [GTM.md](../rols/GTM.md), [registre](../brand/03_Registre_decisions.md), [05](../brand/lliuraments/05_wireframes/README.md), [06](../brand/lliuraments/06_decisions/README.md), lliurament 07 (PR 38) i [ops/01](../ops/01_vps_dia0.md).
