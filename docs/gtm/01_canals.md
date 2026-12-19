# 9xADN · GTM 01 · Mapa de canals i pla abans del llançament

19/12/2026 · Versió 0.4 · Preparat per Claude (rol GTM, [docs/rols/GTM.md](../rols/GTM.md)) per a l'Albert Garcia Pujadas · Estat: **GTM1–GTM6 aprovades per l'Albert el 19/12/2026**, amb un matís a la GTM4 (vegeu el [registre](../brand/03_Registre_decisions.md)). Una PR fusionada no aprova cap decisió

**Canvi respecte a la v0.1.** L'Albert, 19/12/2026: «qtorb.com, linkedin i X són insuficients. Necessito alternatives clares, de canals més "automàtics" i menys depenents del meu capital social». La v0.2 posa al centre canals que funcionen sols un cop muntats. Els comptes de l'Albert passen a ser un complement.

**Canvi a la v0.3.** L'Albert: «vull plantejaments radicals, no vull només el playbook habitual». S'afegeixen deu apostes poc convencionals (§2.6) i la GTM6.

**Canvi a la v0.4 (19/12/2026).** Decisions de l'Albert sobre les PR 47 i 49. Literal: «Ordre d'apostes: 1) Xen que viu un any a la vista (comença amb el meu el dia 6), 2) ser la definició de «vida sintètica digital», 3) «Persona o Xen?» després dels 7 dies reals. Camins com a dades obertes: en espera fins que Marca (MARCA4) i el CTO decideixin què és públic.» També: «la de la PR 47 es queda GTM6 i les de la PR 49 es renumeren a partir de GTM7». Equivalències amb el [02](02_seo_geo.md): R2 d'aquí = R5 del 02 (però amb el Xen de l'Albert, no un de demostració); «ser la definició» = R6 del 02; R8 d'aquí = R2 del 02. Aquest canvi reformula la GTM3, la GTM4 i la GTM6 (§6). La GTM3 ja l'havia modificat la PR 49 per a les pàgines fixes.

## Primera pàgina

1. **Recomanació:** fer que el producte sigui el canal. **Nou Xens públics de demostració**, del projecte i no de l'Albert, que surten cada dia i publiquen sols les seves troballes com a pàgines indexables en ca/es/en, amb un feed RSS i un compte bot a Bluesky.
2. Per què: és l'únic canal que creix sense el teu capital social ni el teu temps. Cada cicle pot crear una pàgina per a cercadors i IA i una porta d'entrada a «fes néixer un Xen» (P2). Els wireframes (05) ja hi apunten.
3. Al costat, **directoris de llançament amb data**: BetaList quan hi hagi una pàgina pròpia i Product Hunt quan es pugui provar. Donen un pic, no un flux.
4. Cost per a tu: decidir-ho i uns 15 minuts a la setmana de revisió. La feina és del CTO (generar el lloc i el bot) i de Marca (plantilles).
5. **Risc principal:** Google penalitza com a «scaled content abuse» les pàgines fetes a escala «without adding value», incloent-hi enganxar contingut d'altres webs. Una troballa que només copia Wikipedia hi cau. Es mitiga publicant indexable només el que aporta camí propi i deixant la resta amb `noindex` (§2.1).
6. Segon risc: avui no sabem quantes troballes valen la pena. Els 7 dies reals del teu Xen (dies 6 a 13) en són la prova.
7. Tercer risc: el nom. Si 9xADN canvia a la D07, les pàgines indexades es perden o s'han de redirigir. Proposo «nom de treball» i no indexar res fins a la D07 (GTM3).
8. **Et demano decidir:** GTM1 (canals), GTM2 (mètrica de cada canal), GTM3 (nom abans de la D07), GTM4 (què es publica dels 7 dies), GTM5 (Xens de demostració que publiquen sols) i GTM6 (quina aposta radical provem).
9. Res d'això es pot engegar abans que el CTO dissenyi el lloc públic, que ell mateix situa després de l'sprint. El bloc per aprovar és a la §6. Una PR fusionada no aprova cap decisió.
10. **Apostes radicals (§2.6):** recomano un test públic «persona o Xen?» sobre camins reals (R1) i un Xen que viu un any sencer a la vista (R2). Fan servir el mateix motor i converteixen la incertesa en la història. Decisió GTM6. No he publicat ni enviat res.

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

Ordenats per com depenen de tu: primer els que funcionen sols, al final els que necessiten la teva veu. Cost = hores teves a la setmana un cop muntat. Normes llegides el 19/12/2026.

### 2.1 Automàtics: el producte com a canal

| Canal | A qui arriba | Contingut sostenible | Cost per a tu | Risc | Com es mesura |
|---|---|---|---|---|---|
| **Xens públics de demostració** (nou, un per cada tret de l'ADN o per tema) | Qui busca un tema a Google o pregunta a una IA, i qui arriba d'un enllaç | Cada dia, cada Xen fa un cicle (CTO9) i, si troba alguna cosa, la publica sol com a P2 en ca/es/en. Com a màxim 9 troballes al dia en total; moltes jornades tornaran sense res | 0,25 h: una mostra setmanal per comprovar la qualitat | Contingut a escala sense valor (vegeu sota). Llicència dels extractes de Wikipedia. Depèn del lloc públic (CTO) | Pàgines indexades, impressions i clics per pàgina (Search Console, Bing), robots d'IA per troballa, `cta_neix` des de `troballa` |
| **Pàgines de tema** (`/ca/troballes`, índex per tema) | Cerques més amples («curiositats sobre X») | S'actualitzen soles amb cada troballa nova | 0 h | Pàgines primes al principi, amb poques troballes | Igual que l'anterior |
| **Feed RSS** per Xen i per tema | Lectors de feeds, agregadors, newsletters que en reprenen continguts | Un element per troballa, automàtic | 0 h | Poc públic directe | Subscriptors (registre del servidor) i visites amb origen `rss` |
| **Compte bot a Bluesky** | Usuaris de Bluesky que el segueixen | Un post per troballa: títol, camí en una línia i enllaç. Marcat com a bot | 0 h | Si publica massa o sense valor, és spam. Les normes prohibeixen «repeatedly post content in ways that disrupt». [Normes](https://bsky.social/about/support/community-guidelines) | Seguidors, clics (origen `bluesky`) |
| **Compte bot a Mastodon** | Fedivers, públic sensible a la privacitat i a l'open source | El mateix que Bluesky | 0 h | Cada servidor té normes pròpies sobre bots. No les he llegides: cal triar servidor i llegir-les abans | Seguidors, clics (origen `mastodon`) |

**Com evitar que Google ho tracti com a spam.** La política vigent (actualitzada el 23/11/2026) defineix «scaled content abuse» com «many pages are generated for the primary purpose of manipulating search rankings and not helping users», i hi inclou «stitching or combining content from different web pages without adding value». Font: [Google, spam policies](https://developers.google.com/search/docs/essentials/spam-policies). Proposo tres regles:

- El valor de la pàgina és el **camí**: per on ha passat el Xen, què ha descartat i per què. Això no existeix enlloc més. Es manté la regla de MARCA6: sense article en un idioma, no es publica en aquell idioma.
- Una troballa només és **indexable** si supera un llindar fix (per exemple, un nombre mínim de passos i una relació explicada). La resta es publica amb `noindex` o no es publica. El llindar el proposa el CTO amb dades dels 7 dies.
- Cap text generat per IA per farcir la pàgina (D11).

**Llicència.** El text de Wikipedia es reutilitza sota CC BY-SA: cal citar els autors amb un enllaç i compartir l'extracte amb la mateixa llicència. Font: [Reusing Wikipedia content](https://en.wikipedia.org/wiki/Wikipedia:Reusing_Wikipedia_content). Això afecta la plantilla de la P2 (Marca) i la generació (CTO).

**Què cal decidir abans (GTM5).** Que uns Xens del projecte publiquin sols. És compatible amb MARCA4 perquè no són Xens de participants: el propietari és el projecte i ho decideixes tu. Però viuen al servidor, i l'excepció de memòria al VPS (CTO4 v2) és només per a la prova del teu Xen. Cal que el CTO ho torni a mirar.

### 2.2 Automàtics: bucles dins del producte

Tots depenen del lloc públic i, alguns, dels comptes (CTO30). Abans del llançament no existeixen.

| Bucle | Com funciona | Què demana | Risc | Mesura |
|---|---|---|---|---|
| **Néixer des d'una troballa** | A la P2: «fes néixer un Xen que surti d'aquí». Cada pàgina indexada es converteix en una entrada al producte | Lloc públic (CTO), P2 (Marca) | Si la crida no s'entén, el trànsit no converteix | `cta_neix` des de `troballa` |
| **Compartir des del mòbil** | Botó de compartir natiu del mòbil a cada troballa publicada, amb la imatge OG del camí | Web Share API (CTO), imatge OG (Marca) | Cap; la persona tria on i a qui | Visites amb origen `compartit` |
| **Invitació** (P5) | Qui convida ensenya què ha trobat el seu Xen | CTO30. Límit per persona. Res de contactes importats ni d'enviaments automàtics | Que es converteixi en spam si hi ha premis. Proposo cap premi | `invitacio_enviada`, origen `invitacio` |
| **Resum setmanal a la persona** | Un correu opcional amb el que ha fet el seu Xen, amb enllaç per compartir una troballa si vol | CTO30, permís explícit | Notificacions que cansen | Obertures no; clics a compartir, sí |
| **Insercions** («el Xen del dia» per a blogs o aules) | Una peça per enganxar en una altra web que enllaça a la troballa | CTO (més endavant) | Pes i privacitat de la peça | Visites amb origen `insercio` |

### 2.3 Directoris i llançaments

Donen un pic de visites, no un flux. Només valen quan hi ha alguna cosa a veure.

| Directori | Què permeten avui | Quan | Cost | Risc | Mesura |
|---|---|---|---|---|---|
| **BetaList** | Productes nous de tecnologia: «a waitlist, a beta, or a product that's already live». Dues oportunitats: una abans del llançament i una en el llançament. Demana una pàgina pròpia, no una plantilla. [Criteris](https://betalist.com/criteria) | Quan 9xadn.com tingui pàgina pròpia i, si pot ser, llista d'espera (CTO30) | 1 h per enviar-ho | Pàgina massa feble: no l'acceptin | Origen `betalist` |
| **Product Hunt** | Prioritza productes que es poden provar. Un producte amb només un formulari de correu no surt a la portada. [Ajuda](https://help.producthunt.com/en/articles/484932-can-i-submit-an-unreleased-product) | El dia del llançament públic | 3–4 h aquell dia | Un sol tret | Origen `producthunt` |
| **Show HN** | «Something you've made that other people can play with»; prohibeix text generat o editat amb IA. [Show HN](https://news.ycombinator.com/showhn.html) · [normes](https://news.ycombinator.com/newsguidelines.html) | Quan es pugui fer néixer un Xen sense registre | 2–4 h aquell dia, escrit per tu | Un sol tret | Origen `hn` |
| **Directoris d'eines d'IA** (There's An AI For That i similars) | No els he revisat un per un | Després del llançament, si de cas | 0,5 h cadascun | El Xen no fa servir IA generativa (D11): el públic hi busca una altra cosa | Origen `altre` |
| **Toolhub de Wikimedia** | Cataloga eines «used in the Wikimedia movement». [Toolhub](https://meta.wikimedia.org/wiki/Toolhub/About) | No encaixa: el Xen llegeix Wikidata però no és una eina per als editors | — | — | — |

### 2.4 Terceres parts: newsletters, aliances i pagament

| Canal | A qui arriba | Com hi entrem | Cost | Risc | Mesura |
|---|---|---|---|---|---|
| **Resum setmanal de Wikidata** | Comunitat de Wikidata | Apartats oberts a tothom: «Press, articles, blog posts» i «Tool of the week». [Status updates](https://www.wikidata.org/wiki/Wikidata:Status_updates/Next) | 0,25 h per entrada | Ha de ser útil per a ells, no un anunci | Origen `wikidata` |
| **Artificial Life Newsletter (ISAL)** | Recerca en vida artificial | Bimensual, accepta propostes per formulari i publica peces enviades per lectors. [RSS](https://alife-newsletter.github.io/Newsletter/RSS.xml) | 0,5 h | Ens poden demanar rigor que encara no tenim | Origen `altre` |
| **Newsletters de pagament** (patrocini) | Públic de cada newsletter | Comprar un espai | Diners, no hores | Car per a un producte que encara no es pot provar | Origen per newsletter |
| **Anuncis** (Meta, Google) | Qui tu triïs per segmentació | Pressupost | Diners | Abans del llançament no hi ha res a vendre. La capa 1 de telemetria no fa servir píxels de tercers (07): mesurar-ne la conversió és difícil | Origen `anuncis` |

### 2.5 Complement: canals de l'Albert

Els de la v0.1, ara com a amplificador i no com a base: qtorb.com (castellà, RSS), X @qtorb (6.049 seguidors) i LinkedIn. Serveixen per dir «ja és aquí» en moments concrets: el resum dels 7 dies i el llançament. Cost: 0,5–1 h per moment. Hacker News, Reddit i Lobsters no canvien: no abans que es pugui provar (vegeu les normes a la v0.1 d'aquesta PR).

### 2.6 Apostes radicals

L'Albert, 19/12/2026: «vull plantejaments radicals, no vull només el playbook habitual». Aquestes apostes surten de les coses que el Xen té i un xat no: un camí verificable, un ADN, una vida que dura i dades obertes. Cap no demana propagació, contactes importats ni missatges automàtics a persones, i cap no distribueix programari. Les que trenquen alguna regla de 9xADN ho diuen.

| # | Aposta | Què és | A qui arriba | Cost | Risc | Com es mesura |
|---|---|---|---|---|---|---|
| R1 | **Test de Turing de la curiositat** | Una pàgina pública amb dos camins que surten del mateix punt: un l'ha fet un Xen i l'altre una persona. El visitant endevina quin és quin i veu el resultat acumulat. Cada setmana, una parella nova | Públic general, mitjans («la màquina que explora com nosaltres»), docents | Albert 0,25 h/setmana. CTO: una pàgina i un comptador agregat. Recerca: camins humans amb consentiment | D02: no pot tenir punts, rànquings ni ratxes; és un test, no un joc. Els camins humans són dades personals: només amb consentiment i sense nom | Respostes per setmana, compartits (`compartit`), percentatge d'encerts amb n ≥ 20. És la comparativa cega de la D12 feta en públic, i les dades serveixen a la recerca |
| R2 | **Una vida en públic** | El primer Xen de demostració viu un any sencer a la vista: «dia 47 de vida», cada cicle, cada dia sense res, cada ajust d'experiència (CTO12). Sense edició | Mitjans, comunitat de vida artificial, curiosos que tornen | 0 h un cop muntat. El mateix motor que els Xens de demostració | Dies avorrits; un error en públic. És un compromís de 365 dies: si s'atura, s'ha de dir | Retorns a la pàgina (visites recurrents agregades), enllaços entrants, mencions en mitjans |
| R3 | **Arbre genealògic públic** | Qui fa néixer un Xen pot triar que neixi com a descendent d'un Xen públic. L'arbre de tots els Xens que ho han triat és una pàgina viva | Usuaris que volen ensenyar d'on ve el seu Xen | CTO alt. Depèn de la «descendència», que és en estudi (P4) | Exposa dades dels participants: només amb opt-in i sense res que identifiqui ningú. Si es converteix en «convida per créixer l'arbre», trenca la regla de no forçar | Naixements com a descendent, visites a l'arbre |
| R4 | **El Xen dins dels assistents d'IA** | Un servei remot (MCP) i una app al directori de ChatGPT perquè qualsevol pugui demanar al seu assistent «què ha trobat avui el Xen?» o fer-ne néixer un | Milions d'usuaris d'assistents, sense passar pels teus comptes | CTO mitjà. El registre MCP és en «preview» ([registre](https://modelcontextprotocol.io/registry/about)). El directori de ChatGPT no accepta «trial or demo plugins» ([normes](https://developers.openai.com/plugins/plugin-guidelines)): només després del llançament | Posicionament: el Xen «no és un agent» (MARCA7) i aquí viuria dins d'un. Dependència de plataformes alienes | Crides al servei per dia, naixements amb origen `assistent` |
| R5 | **Vídeos curts automàtics del camí** | Cada troballa indexable genera un vídeo vertical de 15–30 s on es veu el camí pas a pas, i el compte del projecte el publica a YouTube Shorts, Reels i TikTok | El públic general i mòbil del Xen, que no és el teu | CTO: generació de vídeo en construir. Marca: animació i so. 0 h teves | La política de YouTube prohibeix «contingut repetitiu o basat en plantilles» que vulgui inflar la implicació ([política](https://support.google.com/youtube/answer/2801973)). Cal que cada vídeo sigui diferent de debò i que no s'insisteixi a publicar-ne. Normes de TikTok i Instagram sense revisar | Visualitzacions completes, clics al perfil, naixements amb origen `video` |
| R6 | **La troballa del dia, com el temps** | Una peça gratuïta i lleugera que mitjans, blogs o biblioteques poden posar a la seva web: la troballa d'avui d'un Xen públic, amb el camí i l'enllaç | Lectors dels mitjans que la incloguin | CTO mitjà. 1–2 h teves per cada mitjà que hi vulgui entrar | Que ningú la vulgui. Privacitat de la peça: res de seguiment dins de webs d'altres (07) | Llocs que la fan servir, visites amb origen `insercio` |
| R7 | **Xens institucionals** | Un museu o una biblioteca adopta un Xen que explora les seves col·leccions a Wikidata i en publica les troballes a la seva web | El públic del museu, sense el teu capital social | 4–8 h per institució; CTO per limitar l'exploració a una col·lecció | Molt lent: cada aliança és una negociació. Les institucions demanen rigor i continuïtat | Institucions actives, visites amb origen `institucio` |
| R8 | **Els camins, com a dades obertes** | Publicar cada mes els camins dels Xens públics com a conjunt de dades (Zenodo o Hugging Face), amb DOI | Recerca en vida artificial, ciència de xarxes i Wikidata, que ho citen | CTO baix un cop automatitzat. Decisió de llicència de les dades (diferent de la del codi) | La llicència està pendent. Wikidata és CC0, però els extractes de Wikipedia són CC BY-SA | Descàrregues, citacions |
| R9 | **El Xen en paper** | Una impressora de tiquets en un espai físic (biblioteca, cafè, escola d'adults) que imprimeix cada matí la troballa d'un Xen amb un codi QR | Gent que no busca res de tecnologia | Uns 100–200 € de maquinari (no verificat) i un lloc que l'aculli | Logística i manteniment. Molt local | Escanejos del QR (origen `paper`) |
| R10 | **Tornar alguna cosa a Wikidata** | Els Xens detecten relacions trencades o absents i el projecte les proposa a Wikidata | Comunitat de Wikidata | Alt | Editar Wikidata amb un bot demana aprovació de la comunitat, i fer-ho per promocionar-se seria mal vist. **No el recomano** ara | — |

**On aposto.** R1 i R2. Les dues fan servir el motor de la GTM5 i no demanen gaire més. Converteixen la incertesa del producte (pot tornar sense res, no sabem si és millor que una persona) en la història, que és el que fa que un mitjà o una persona ho expliqui sense que tu ho empenyis. R1, a més, és la recerca de la D12 feta en públic. R4 és la més gran si funciona, però no es pot fer abans del llançament i toca el posicionament: la deixaria preparada.

---

## 3. Per on començar

**Recomano un motor automàtic i dos llançaments amb data:**

1. **Xens públics de demostració** amb pàgines de troballa, feed RSS i bot a Bluesky. És l'únic canal que creix sol i que es multiplica amb el temps. Encaixa amb el que ja preveuen els wireframes (P1 diu «el Xen real de la prova "ara mateix"») i amb MARCA5 i MARCA6.
2. **BetaList** quan existeixi la pàgina pròpia de 9xadn.com.
3. **Product Hunt i Show HN** el dia que es pugui provar.

**Ordre:**

| Quan | Què | Qui |
|---|---|---|
| Ara | Decidir GTM1–GTM5 | Albert |
| Dies 6 a 13 | Prova real del teu Xen. Comptar quants cicles donen una troballa que val una pàgina | Albert, CTO |
| Després de l'sprint | Lloc públic estàtic (la proposta de Marca al 05 ja ho deixa per al CTO «després de l'sprint de 7 dies»), Xens de demostració, RSS i bot | CTO, Marca |
| Quan hi hagi 9xadn.com | BetaList (fase prèvia) | GTM prepara, Albert envia |
| Llançament | Product Hunt, Show HN, BetaList (llançament), qtorb.com, X i LinkedIn | GTM prepara, Albert publica |

**Per què no els teus comptes com a base:** ho dius tu i les dades hi donen la raó: els fils sobre RosmarOps fan uns 500 visualitzacions amb 6.049 seguidors.

**Per què no comunitats ara:** demanen una cosa per provar i, a HN, text escrit per tu.

---

## 4. Els 7 dies reals del Xen d'Albert (dies 6 a 13)

Avui (19/12/2026) la prova encara no ha començat: el VPS és al runbook del dia 0 ([ops/01](../ops/01_vps_dia0.md)). Res es publica sense el teu sí.

**Actualització v0.4.** L'Albert ha decidit que el seu Xen viu en públic des del dia 6 (GTM6). El «resum quan acabin» passa a ser el resum del dia 13, i la pàgina «Dia N» és la de la GTM4 reformulada. Els límits d'aquesta secció continuen valent.

**Dos usos:**

- **Prova del canal automàtic (el principal).** Comptar quants dels 7 cicles donen una troballa que mereix una pàgina. Si no n'hi ha cap, el motor automàtic no té combustible i cal repensar-lo abans de construir-lo. És la dada que decideix si la GTM5 val la pena.
- **Contingut.** Un sol resum quan acabin, a qtorb.com i amb un fil a X i un post a LinkedIn. Es pot reprendre com a primera pàgina pública quan existeixi el lloc.

**Què es publicaria al resum:** el punt de partida si el vols ensenyar; què va fer cada dia en una línia (troballa, res nou, font fallida o pausa); una o dues troballes amb el camí i la font; els dies sense res, explicats; què canviaràs.

**Límits.**

- Un sol Xen i una sola persona. Es diu així.
- Cap xifra del Lab ni de les proves (T, R5) presentada com a prova de qualitat.
- Fora «consciència», «intel·ligent» i «bot» per parlar del Xen (el compte de Bluesky sí que és un bot i es marca així). «Evoluciona» només si l'ajust (CTO12) s'ha activat de debò, amb el límit al costat (MARCA7).
- El diari complet no es publica. Ni el codi ni el repo: la llicència està pendent.
- Si algun dia falla el VPS, es diu.

---

## 5. Notes per als altres rols

**Per a Marca**

```
Nota del GTM (docs/gtm/01_canals.md v0.2, §5).

1. Telemetria (lliurament 07, PR 38). A `pagina_vista`, l'origen té cinc valors.
   Per saber quin canal funciona caldria una llista tancada més llarga:
   cerca, ia, invitacio, compartit, directe, altre, rss, bluesky, mastodon,
   betalist, producthunt, hn, qtorb, x, linkedin, wikidata, anuncis, insercio.
   Proposta: llegir-lo d'un paràmetre curt (?o=bluesky) i, si no n'hi ha, de la
   capçalera Referer. Fora de llista = «altre». Res desat al dispositiu ni cap
   identificador. Les pàgines amb rel=canonical sense el paràmetre.

2. Plantilla de la P2 per a Xens de demostració que publiquen sols:
   - el camí ha de ser el contingut principal (és el que no existeix enlloc
     més); l'extracte de Wikipedia, curt i atribuït (CC BY-SA: enllaç als
     autors i mateixa llicència per a l'extracte);
   - una variant `noindex` per a troballes que no passen el llindar;
   - una pàgina per Xen de demostració (P4) amb el seu ADN i les troballes.

3. Peces visuals: imatge OG del camí 1200×630 (ja prevista al 05), avatar i
   capçalera del compte bot de Bluesky marcat com a bot, i una pàgina pròpia
   per a 9xadn.com que BetaList pugui acceptar (no una plantilla).
```

**Per al CTO**

```
Nota del GTM (docs/gtm/01_canals.md v0.2, §5). Necessitats de canal, no
encàrrecs. Per quan dissenyis el lloc públic (després de l'sprint):

1. Xens públics de demostració (pendent de GTM5): fins a nou Xens del projecte,
   amb un cicle diari cadascun (CTO9), que publiquen sols. Viuen al servidor:
   l'excepció de memòria de la CTO4 v2 només cobreix la prova d'Albert. Cal
   decidir-ho de nou.
2. Generació estàtica de P2 en ca/es/en, sitemap per idioma, feed RSS per Xen i
   per tema, i un llindar fix per decidir què és indexable (la resta, noindex).
   Proposa el llindar amb dades dels 7 dies.
3. Bot de Bluesky (i potser Mastodon): un post per troballa indexable, al seu
   propi compte i marcat com a bot. Sense respostes, mencions ni missatges.
   Límit diari.
4. Botó de compartir natiu (Web Share API) a la P2, i el paràmetre d'origen de
   la nota de Marca.
5. 9xadn.com: avui és la pàgina d'aparcament d'OVH i només respon per HTTP.
6. Llista d'espera i invitacions, només després de CTO30: doble confirmació,
   una sola finalitat, baixa en un clic, límit d'invitacions i res d'importar
   contactes.
```

---

## 6. Decisions proposades

### GTM1 · Quins canals primer (revisada)

| Opció | Pros | Contres |
|---|---|---|
| **A. Motor automàtic (Xens de demostració + pàgines + RSS + bot) i llançaments amb data (BetaList, Product Hunt, Show HN)** (recomanada) | No depèn del teu capital social. Es multiplica amb el temps. Ja és el que preveuen els wireframes | No arrenca fins que el CTO construeixi el lloc. Risc de contingut a escala si la qualitat no hi és |
| B. Només directoris i llançaments | Poca feina de construcció | Un pic i prou. Sense flux després |
| C. Pagament (anuncis, newsletters) | Immediat i controlable | Costa diners i abans del llançament no hi ha res a vendre. Mesura difícil sense píxels |
| D. Els teus comptes com a base (v0.1) | Ja existeixen | Insuficient, segons tu i segons les dades |

**Recomanació: A**, amb els teus comptes només per a moments concrets.

### GTM2 · Mètrica de cada canal (revisada)

| Canal | Mètrica principal | Secundària | D'on surt |
|---|---|---|---|
| Pàgines de troballa | Clics des de cercadors per setmana | Pàgines indexades; visites de robots d'IA | Search Console, Bing, registre del servidor |
| RSS i bots | Clics cap a les troballes (origen `rss`, `bluesky`, `mastodon`) | Seguidors | Telemetria capa 1, comptes |
| Bucles del producte | `cta_neix` des de `troballa` i naixements fets | Compartits (`compartit`) | Telemetria capes 1 i 2 |
| Directoris | Naixements fets per origen el dia i la setmana del llançament | Visites per origen | Telemetria capa 1 |
| Comptes de l'Albert | Clics a l'enllaç per peça | Persones que demanen provar-ho | Estadístiques de cada xarxa |

| Opció | Pros | Contres |
|---|---|---|
| **A. Naixements i clics per origen** (recomanada) | Diu quin canal porta gent que fa néixer un Xen | Demana els valors d'origen nous (nota de Marca) |
| B. Abast (impressions, seguidors) | Fàcil de llegir | No diu si porta gent al producte |

**Recomanació: A.** Amb menys de 20 casos, recomptes i no percentatges (07).

### GTM3 · El nom en públic abans de la D07

Ara pesa més que a la v0.1: les pàgines indexades porten el nom a l'URL i al títol.

| Opció | Pros | Contres |
|---|---|---|
| A. 9xADN i Xen sense matisos | Construeix nom des del primer dia | Si la D07 el canvia, cal redirigir totes les pàgines i es perd posicionament |
| **B. «9xADN (nom de treball)» als textos i res d'indexar fins a la D07** (recomanada) | Les pàgines no es publiquen fins que el nom sigui ferm | El motor automàtic no pot arrencar abans de la D07 |
| C. No dir cap nom fins a la D07 | Cap risc jurídic | Ningú no el pot buscar |

**Recomanació: B.** La D07 passa a ser un requisit del motor automàtic.

### GTM4 · Què es publica dels 7 dies reals (reformulada a la v0.4)

L'Albert ha decidit que el seu Xen comença la vida en públic el dia 6 (R2). La GTM4 ja no és si es publica, sinó què es veu.

| Opció | Pros | Contres |
|---|---|---|
| **A. Pàgina «Dia N» a 9xadn.com des del dia 6: estat de cada dia (troballa, res nou, font fallida o pausa), troballes amb camí i font, i el punt de partida que triïs tu. Sense el diari complet. Sense indexar fins a la D07. Resum a qtorb.com, X i LinkedIn el dia 13** (recomanada) | Història de debò des del primer dia. El diari ja rebutja historials alterats | Els dies sense res es veuen. Demana al CTO generar la pàgina des del diari abans del dia 6. Si no arriba a temps, la pàgina comença tard amb els dies anteriors reconstruïts del diari |
| B. Igual que A, però sense punt de partida | Protegeix la teva curiositat | Costa entendre el camí sense saber d'on surt |
| C. Només el resum del dia 13 | Menys exposició | No és «viure a la vista» |

**Recomanació: A.** Límits de la §4 (un sol Xen, sense xifres del Lab, MARCA7) i l'excepció de la CTO4 v2: les dades són al VPS i la pàgina les ha de llegir d'una còpia, no del diari viu.

### GTM5 · Xens públics de demostració que publiquen sols

| Opció | Pros | Contres |
|---|---|---|
| **A. Sí, fins a nou Xens, amb llindar d'indexació, després dels 7 dies i de la D07** (recomanada) | Canal automàtic propi. Ensenya el producte de veritat | Demana CTO (servidor, generació, bot) i una revisió de la CTO4 v2 |
| B. Sí, però cada troballa la valides tu abans de publicar-la | Qualitat controlada | Torna a dependre del teu temps |
| C. No: només troballes que publiquin els participants (MARCA4) | Res nou a decidir | No hi ha flux fins que hi hagi usuaris |

**Recomanació: A**, amb la revisió setmanal d'una mostra (15 minuts).

### GTM6 · Ordre de les apostes radicals (reformulada a la v0.4 amb l'ordre de l'Albert)

| Ordre | Aposta | Quan | Depèn de |
|---|---|---|---|
| 1 | R2 · Una vida en públic, amb el Xen de l'Albert | Des del dia 6 | GTM4, pàgina generada pel CTO |
| 2 | Ser la definició de «vida sintètica digital» (R6 del [02](02_seo_geo.md)) | Ara | Marca revisa el text |
| 3 | R1 · «Persona o Xen?» | Després dels 7 dies reals | Camins humans amb consentiment; GTM5 per tenir camins de Xen |
| En espera | R8 · Camins com a dades obertes | Quan Marca (MARCA4) i el CTO decideixin què és públic | MARCA4, CTO |
| Preparada | R4 · El Xen dins dels assistents d'IA | Llançament | D07, CTO |
| Sense data | R3, R5, R6 (insercions), R7, R9 | — | — |
| Descartada ara | R10 · Tornar dades a Wikidata | — | — |

**Per aprovar-les tal com estan:**

```
GTM1: opció A (motor automàtic de Xens de demostració, pàgines, RSS i bot; llançaments a BetaList, Product Hunt i Show HN; els meus comptes només per a moments concrets).
GTM2: opció A (naixements i clics per origen; recomptes amb n < 20).
GTM3: opció B amb el canvi de la PR 49 («9xADN (nom de treball)» als textos; pàgines fixes indexades ja; troballes i pàgina «Dia N» sense indexar fins a la D07).
GTM4: opció A (el meu Xen en públic des del dia 6 a 9xadn.com amb el punt de partida que jo triï, sense diari complet, sense indexar fins a la D07, i resum el dia 13).
GTM5: opció A (fins a nou Xens de demostració que publiquen sols, amb llindar d'indexació, després dels 7 dies i de la D07).
GTM6: ordre 1) vida en públic amb el meu Xen des del dia 6, 2) definició de «vida sintètica digital», 3) «Persona o Xen?» després dels 7 dies; camins com a dades obertes en espera de MARCA4 i el CTO; Xen als assistents preparat per al llançament.
Registra-les com a decisions meves.
```

---

## 7. Primers textos

Els canals recomanats ara són automàtics: el text és una plantilla que omple el sistema. Tot el que diuen es comprova al repo i al registre: el motor tria cada pas amb Wikidata i ensenya la font de Wikipedia (CTO1); no fa servir IA generativa (D11); un cicle al dia, màxim 60 peticions i una troballa (CTO9); ADN de nou trets a l'atzar que no es torna a sortejar (MARCA3, MARCA8). Els textos per a qtorb.com, X i LinkedIn de la v0.1 són a l'historial d'aquesta PR.

### Bio del compte bot · català, castellà i anglès

```
CA: Compte automàtic. Nou Xens d'un experiment de vida sintètica surten cada dia a explorar Wikidata i Wikipedia. Quan troben alguna cosa, la publiquen aquí amb el camí. Nom de treball: 9xADN.
ES: Cuenta automática. Nueve Xens de un experimento de vida sintética salen cada día a explorar Wikidata y Wikipedia. Cuando encuentran algo, lo publican aquí con el camino. Nombre de trabajo: 9xADN.
EN: Automated account. Nine Xens from a synthetic life experiment explore Wikidata and Wikipedia every day. When they find something, they post it here with the path. Working name: 9xADN.
```

### Plantilla de post del bot

```
{nom_xen} ha trobat: {títol_troballa}
Camí: {node_1} → {node_2} → … → {troballa} ({n} passos)
{url_troballa}?o=bluesky
```

Regles: un post per troballa indexable, cap hashtag, cap menció, cap resposta, i res els dies sense troballa.

### BetaList · anglès · per quan hi hagi pàgina pròpia

Només si el que diu continua sent cert aquell dia.

```
Name: 9xADN (working name)
Tagline: A synthetic life experiment that explores for you.
Description: You leave a Xen an open curiosity. It follows it on its own, once a day, through Wikidata and Wikipedia, and comes back with little: what it found and the path it took. No generative AI decides the steps; the engine is deterministic and every step shows its source. Each Xen is born with nine random traits that are never re-rolled. In private testing; you can watch nine public Xens explore today.
```

---

## Fonts

Consultades el 19/12/2026: [qtorb.com](https://www.qtorb.com/), [x.com/qtorb](https://x.com/qtorb), [rosmarops.com/sitemap.xml](https://rosmarops.com/sitemap.xml), [Google, spam policies](https://developers.google.com/search/docs/essentials/spam-policies), [Reusing Wikipedia content](https://en.wikipedia.org/wiki/Wikipedia:Reusing_Wikipedia_content), [normes de Bluesky](https://bsky.social/about/support/community-guidelines), [BetaList, criteris](https://betalist.com/criteria), [Product Hunt, productes no llançats](https://help.producthunt.com/en/articles/484932-can-i-submit-an-unreleased-product), [Show HN](https://news.ycombinator.com/showhn.html), [normes de HN](https://news.ycombinator.com/newsguidelines.html), [Lobsters](https://lobste.rs/about), [política d'spam de Reddit](https://support.reddithelp.com/hc/en-us/articles/360043504051-Spam), [PPC Land sobre r/opensource](https://ppc.land/r-opensource-bans-ai-built-projects-for-its-98-000-weekly-visitors/), [Toolhub](https://meta.wikimedia.org/wiki/Toolhub/About), [registre MCP](https://modelcontextprotocol.io/registry/about), [directori de ChatGPT](https://developers.openai.com/plugins/plugin-guidelines), [política de contingut brossa de YouTube](https://support.google.com/youtube/answer/2801973), [Wikidata Status updates](https://www.wikidata.org/wiki/Wikidata:Status_updates/Next), [ALife Newsletter](https://alife-newsletter.github.io/Newsletter/RSS.xml). Cerca a hn.algolia.com de «rosmarops» i de l'usuari «qtorb». Al repo: [GTM.md](../rols/GTM.md), [registre](../brand/03_Registre_decisions.md), [05](../brand/lliuraments/05_wireframes/README.md), [06](../brand/lliuraments/06_decisions/README.md), lliurament 07 (PR 38) i [ops/01](../ops/01_vps_dia0.md).
