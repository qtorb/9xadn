# GTM · 02 · SEO i GEO de 9xadn.com: base llesta i apostes radicals

19/12/2026 · GTM (Claude) per a l'Albert · Estat: **proposta**. Res d'aquest document és vigent fins que l'Albert ho digui. Una PR fusionada no aprova cap decisió.

Encàrrec de l'Albert (19/12/2026): «d'entrada s'ha d'optimitzar la web per SEO i GEO… urgentment» i «vull plantejaments radicals, no vull només el playbook habitual». Decisió ja presa en aquest fil: **les pàgines fixes s'indexen ja**; les troballes esperen la D07 (opció A de la targeta, 19/12/2026). Això modifica la GTM3 (PR 47) només per a les pàgines fixes.

## Primera pàgina

1. **Avui no hi ha web per optimitzar.** 9xadn.com és la pàgina d'aparcament d'OVH, només per HTTP. Cada dia així, Google i les IA no aprenen res de 9xADN.
2. **He fet la web mínima, llesta per pujar:** 9 pàgines (inici, com funciona, què és real avui) en ca/es/en, sense JS, ~7 KB cadascuna, amb hreflang, dades estructurades, sitemap, robots.txt obert a les IA (MARCA5), `llms.txt` i una versió Markdown de cada pàgina per als lectors d'IA. Provada en local amb nginx. És a [`02_web/`](02_web/README.md).
3. **Apostes radicals (§3):** que 9xADN sigui *font primària* i *eina*, no un web més. Les tres que recomano: publicar els camins dels Xens com a dades obertes amb DOI (R2), un informe públic d'errors que els Xens troben a Wikidata (R4) i ser la definició de «vida sintètica digital» en català i castellà (R6).
4. **Risc principal:** «vida sintètica» és un terme que a la xarxa vol dir sobretot biologia sintètica. Si no ho desambiguem a cada pàgina, Google i les IA ens barrejaran amb laboratoris de cèl·lules. Les pàgines ja ho fan («no és biologia sintètica»).
5. **Et demano:** GTM6 (on viu la web, avui), GTM7 (quines apostes radicals) i 30 minuts teus per a DNS, Search Console i Bing (§4).

## 1. Diagnòstic

| Què | Estat | Font |
|---|---|---|
| 9xadn.com | Aparcament d'OVH, només HTTP. Res indexable | Comprovat 19/12/2026 (doc 01, PR 47) |
| App (`public/index.html`) | PWA local en català. Sense `description`, sense `canonical`. No és una pàgina per indexar: segons MARCA5 viurà a `/app/` amb `noindex` | Repo |
| Lloc públic | Dissenyat als wireframes (lliurament 05) i aprovat per MARCA2–MARCA7. Sense codi | [Wireframes](../brand/lliuraments/05_wireframes/README.md) |
| Pàgines de troballa | Depenen del motor real (B4/B5), de la D07 i de la GTM5 | PR 46, PR 47 |
| Nom | D07 pendent. Decidit avui: les pàgines fixes porten «9xADN» i s'indexen ja | Aquest fil |

Conclusió: el coll d'ampolla no és l'optimització, és que no hi ha res publicat. El domini comença a comptar per a Google i per a les IA el dia que hi ha contingut propi servit per HTTPS.

## 2. La base: el que ja està fet a `02_web/`

Tot són fitxers estàtics. Els textos fan servir només el que el registre i el codi permeten dir avui (MARCA7, CTO9) i cada afirmació porta l'etiqueta **real**, **dissenyat** o **en estudi**.

| Peça | Per a què serveix | Detall |
|---|---|---|
| 9 pàgines HTML | SEO clàssic i GEO | Una h1, `title` i `description` per pàgina, `canonical`, `hreflang` recíproc ca/es/en + `x-default`, Open Graph. Sense JS, ~7 KB, mode fosc, objectius de 44 px |
| Primera frase citable | GEO | Cada pàgina comença amb una resposta que s'aguanta sola (què és 9xADN, en < 200 caràcters) |
| Desambiguació | SEO i GEO | «No és un xat, no és un agent, no és biologia sintètica», amb enllaç a *Artificial life* de la Wikipedia |
| Què és real avui (`/estat`) | GEO, confiança | Llista datada d'afirmacions amb estat. Les IA i els periodistes poden citar-la sense exagerar |
| JSON-LD | Entitat | `Organization` + `Person` (l'Albert, amb `sameAs` a qtorb.com, X i LinkedIn) + `WebSite` + `WebPage`/`TechArticle`. Vincula 9xADN amb l'autor, que ja té presència |
| Bessons Markdown (`index.md`) | GEO | Cada pàgina té una versió en Markdown a la mateixa adreça. Els lectors d'IA la llegeixen sense soroll. Amb `rel="canonical"` cap a l'HTML per no fer contingut duplicat |
| `llms.txt` | GEO, cost zero | Índex curt en anglès. Poca evidència que es llegeixi (wireframes, §GEO); no hi posem més esforç |
| `robots.txt` | MARCA5 | Tot obert, també als robots d'entrenament, menys `/app/` i `/i/`. Un sol grup `*` a propòsit: si afegeixes un grup per a un robot concret, aquell robot deixa de llegir els `Disallow` del grup `*` |
| `sitemap.xml` | Indexació | 10 URL amb les alternatives d'idioma dins del sitemap |
| `nginx.conf` | Per al CTO | HTTPS, `www` → arrel, HTTP → HTTPS, barra final, capçaleres de seguretat, `noindex` per capçalera a `/app/` i `/i/`. Provat en local: 200, 301, 404 i capçaleres correctes |

Robots d'IA que el `robots.txt` deixa passar (llista contrastada en dues fonts de desembre de 2026, [theseoagent](https://www.theseoagent.ai/blog/ai-crawlers) i [crawlmind](https://crawlmind.ai/learn/ai-crawlers-list)): OpenAI (GPTBot, OAI-SearchBot, ChatGPT-User), Anthropic (ClaudeBot, Claude-SearchBot, Claude-User), Perplexity (PerplexityBot, Perplexity-User), Google (Googlebot; Google-Extended és només un senyal), Apple (Applebot-Extended), Meta, Common Crawl (CCBot), DuckDuckGo (DuckAssistBot), Mistral i Amazon. Els que van «a petició de l'usuari» poden ignorar el `robots.txt` igualment.

Les pàgines no inclouen res del Xen de l'Albert ni dels 7 dies (GTM4 pendent).

## 3. Apostes radicals

El playbook habitual (blog, paraules clau, FAQ, enllaços) no encaixa: no tenim temps de l'Albert ni contingut de màrqueting, i Google castiga el contingut fet a escala sense valor. La tesi és una altra: **les IA citen fonts primàries, dades i eines. 9xADN pot ser les tres coses, perquè els Xens generen dades que no existeixen enlloc més.**

| # | Aposta | Per què és diferent | Cost | Risc | Depèn de |
|---|---|---|---|---|---|
| R1 | **Web per a màquines primer.** Cada pàgina en HTML i en Markdown, `/estat` datat, `llms.txt` | Les IA llegeixen el Markdown net; `/estat` és la font que poden citar sense inventar | Fet (§2) | Cap | — |
| R2 | **Dades obertes amb DOI.** Publicar cada mes els camins dels Xens de demostració (entitats, relacions, motius) com a conjunt de dades a Zenodo, amb DOI i JSON-LD `Dataset` | Google Dataset Search, articles i IA citen conjunts de dades amb DOI. Wikidata és CC0, així que els camins es poden publicar sense el problema de llicència dels extractes de Wikipedia | 1 h al mes (CTO automatitza l'exportació) | Pocs camins al principi: el conjunt és petit | Motor real (B4/B5), GTM5 |
| R3 | **Ser una eina, no una pàgina.** Un servidor MCP públic, només de lectura, que retorna troballes publicades amb el camí i la font. Llistat als directoris de connectors de les IA | La GEO clàssica espera que una IA et citi. Aquí la IA et *crida*. No és distribuir programari: és un servei | CTO: setmanes | Superfície d'atac nova (CTO32). No abans de tenir troballes | D07, GTM5, CTO |
| R4 | **Retornar a Wikidata.** Quan un Xen troba una relació trencada, incoherent o sense inversa, la llista va a una pàgina pública «El que els Xens han trobat a Wikidata», perquè la corregeixin persones | Valor real per a una comunitat enorme. Enllaços i mencions que no es poden comprar. Coherent amb «aliances» (GTM.md §1) | CTO: un detector senzill; GTM: presentar-ho a la comunitat | Soroll si el detector és dolent. Mai edicions automàtiques: un bot a Wikidata necessita aprovació | Motor real |
| R5 | **El diari en directe.** Un Xen de demostració amb pàgina pública «Dia N», amb l'historial verificable (el diari ja rebutja historials alterats) | Contingut fresc cada dia que no escriu ningú. Història seriada que es pot seguir i citar | Cap per a l'Albert un cop fet | Pàgines fluixes els dies sense res: agrupar-les per setmana i indexar només les setmanes | GTM4, GTM5, D07 |
| R6 | **Ser la definició.** Una pàgina «Què és la vida sintètica digital» en ca/es/en, que la separi de la biologia sintètica i de la vida artificial clàssica, amb fonts | En català i castellà la competència per aquest terme és petita (hipòtesi: cal comprovar-ho a Search Console quan hi hagi dades). Qui defineix el terme és qui citen les IA | 1 pàgina, Marca revisa | Semblar autobombo si no és rigorosa | Res: es pot fer ja |
| R7 | **Docs oberts.** Publicar `docs/` (no el codi) en un repositori públic amb llicència CC BY: decisions, rols, model d'amenaces | GitHub és una de les fonts que més llegeixen les IA. «Construït en obert» és prova, no promesa | 1 h (separar què és públic) | Exposar decisions internes i noms de rols. Albert decideix què surt | Albert |
| R8 | **Cap contingut de màrqueting indexable.** Ni blog ni pàgines de paraules clau: només dades, estat i definicions | Evita de rel la política de contingut a escala. Cada pàgina és font primària | Cap | Créixer més a poc a poc al principi | — |

Recomanació: **R1 (fet), R6 i R8 ara; R2 i R4 quan el motor real tingui camins; R3 i R5 després de la D07 i la GTM5; R7 només si vols construir en obert.**

## 4. El que cal fer, per qui

### Albert (30 minuts, quan triïs la GTM6)

1. Apuntar el DNS de 9xadn.com al panell d'OVH (el CTO et donarà els valors segons la GTM6).
2. [Google Search Console](https://search.google.com/search-console): afegir la propietat de **domini** `9xadn.com` (verificació per registre TXT a OVH) i enviar `https://9xadn.com/sitemap.xml`.
3. [Bing Webmaster Tools](https://www.bing.com/webmasters): importar des de Search Console. L'índex de Bing alimenta Copilot i altres cercadors.
4. Llegir els textos de les 9 pàgines (`02_web/site/*/index.md`, és el més ràpid) i dir si hi ha alguna frase que no vols en públic.

### Nota per al CTO (per passar-la tal com està)

```
Del GTM, 19/12/2026. L'Albert ha decidit indexar ja les pàgines fixes de 9xadn.com
(inici, com funciona, què és real avui, en ca/es/en). Les troballes esperen la D07.

Hi ha un paquet estàtic llest a docs/gtm/02_web/ (PR del GTM):
- site/: 10 HTML sense JS, bessons index.md, robots.txt, sitemap.xml, llms.txt, 404, icona.
- nginx.conf: proposta provada en local (HTTPS, www->arrel, barra final,
  capçaleres de seguretat en un snippet, noindex per capçalera a /app/ i /i/).

Et demano, segons la GTM6 que triï l'Albert:
1. On viu: VPS del Xen (obre 80/443: revisa-ho contra CTO32 i el runbook del dia 0),
   un allotjament estàtic separat, o un altre. El GTM recomana separat del VPS.
2. HTTPS amb certificat automàtic i redirecció de www i HTTP.
3. Revisar les capçaleres i la CSP del paquet.
4. Quan existeixi el lloc generat (MARCA2–MARCA7), que aquestes pàgines en siguin la base
   i que es mantinguin les URL (/ca/com-funciona/, /es/como-funciona/, /en/how-it-works/,
   /ca/estat/, /es/estado/, /en/status/).
5. Quan hi hagi publicació de pàgines: IndexNow (avís immediat a Bing i Yandex) i
   recompte agregat de visites de robots d'IA per pàgina als registres del servidor.
```

### Nota per a Marca (per passar-la tal com està)

```
Del GTM, 19/12/2026. Hi ha 9 pàgines públiques fixes llestes a docs/gtm/02_web/site
(ca/es/en), amb textos que segueixen MARCA7 i l'etiqueta real/dissenyat/en estudi
a cada afirmació. Són una base urgent, no la UI final (D13).
Et demano: revisar veu i paraules, i dir si l'estructura s'aguanta amb els wireframes.
També proposo una pàgina "Què és la vida sintètica digital" (R6): necessito que en
decideixis l'enfocament de marca.
```

## 5. Decisions que proposo

### GTM6 · On viu la web, avui

| Opció | A favor | En contra |
|---|---|---|
| **A. Allotjament estàtic separat del VPS** (per exemple, un repositori públic només amb `site/` a GitHub Pages, o el hosting estàtic d'OVH) (recomanada) | En línia en una hora. HTTPS gratuït. El VPS del Xen continua amb només SSH obert | GitHub Pages no permet capçaleres pròpies: el `canonical` dels Markdown i el `noindex` per capçalera es perden (impacte petit amb 9 pàgines). Un repositori públic més |
| B. nginx al VPS del Xen | Control total de capçaleres; és on viurà el lloc generat | Obre 80/443 a la màquina del Xen. Ho ha de revisar el CTO contra la CTO32 abans; més lent |
| C. Esperar el lloc generat pel CTO | Una sola peça | Setmanes sense res indexat |

**Recomanació: A ara i B quan el CTO tingui el lloc generat.** Les URL no canvien, així que el pas d'A a B no perd res.

### GTM7 · Quines apostes radicals

| Opció | A favor | En contra |
|---|---|---|
| **A. R6 i R8 ara; R2 i R4 quan el motor tingui camins; R3 i R5 després de la D07 i la GTM5** (recomanada) | Ordre per dependències. Res demana funcions abans d'hora | El gruix arriba d'aquí a setmanes |
| B. Totes alhora, ja | Màxima ambició | Demana feina del CTO en ple sprint de 7 dies |
| C. Només la base (§2) | Zero cost | És el playbook habitual que no vols |

Per aprovar-les tal com estan:

```
GTM6: opció A (allotjament estàtic separat ara; VPS quan hi hagi lloc generat).
GTM7: opció A (R6 i R8 ara; R2 i R4 amb el motor real; R3 i R5 després de D07 i GTM5).
```

## 6. Què em faria canviar

- Si Search Console mostra que «vida sintètica» porta sobretot cerques de biologia, la porta d'entrada ha de ser «Xen» i «vida artificial», no «vida sintètica».
- Si al cap de quatre setmanes cap robot d'IA de cerca ha visitat les pàgines (registres del servidor), R1 no basta i R3 (eina) passa al davant.
- Si la D07 canvia el nom: 9 redireccions 301 i el `sameAs` del JSON-LD cap al nom nou.
