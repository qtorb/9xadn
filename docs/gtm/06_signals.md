# 06 · Signals: la cadena automàtica i les regles

20/12/2026 · Advisor (Claude) · Estat: **regles SIG0–SIG12 aprovades** per Albert el 20/12/2026 (literal: «Aprovo SIG0–SIG12 de Signals tal com són a docs/gtm/06_signals.md.»). A partir d'ara les màquines les apliquen sense demanar-li res, excepte el que les regles diuen que és seu. La cadena la construeix el Builder com a **E23** del pla v0.1 (`docs/tech/25_pla_v0.1_provadors.md`, 12–15/1, prioritat baixa). Les tasques programades de redacció i de salut no es creen fins que la cadena sigui a `main` (§7).

Basat en com funciona l'observatori de RosmarOps (resposta del seu advisor, 20/12/2026), adaptat a senyals sobre vida autònoma i amb un format propi. Nom: **Signals**, el mateix en català, castellà i anglès (Albert, 20/12). La pàgina pública és `/ca/signals/` (`docs/gtm/02_web/signals.py`).

**Format públic.** Una llista amb data, el més nou primer. Cada senyal té tres línies, totes obligatòries: **què hem vist** (l'estudi o el resultat del laboratori, amb l'enllaç), **què aprenem** (una frase planera) i **què canvia a 9xADN** (confirma, ho posa en dubte o hem canviat una decisió, amb el número, o l'acció que proposem i quin rol la fa). El generador refusa un senyal sense aquesta línia. Sense indicadors gràfics ni metàfores; el tipus de font i la solidesa van en text a la línia de la font.

## 1. La cadena

| Peça | Què fa | Qui | Quan (hora de Barcelona) |
|---|---|---|---|
| **Fonts** | Llista tancada a `signals/fonts.json`. Afegir-ne una és una PR | Albert signa | Quan calgui |
| **Recollidor** | Llegeix les fonts, treu les entrades noves per identificador (com `cmd/digest`), passa el **filtre de rellevància** i escriu `signals/brut/AAAA-MM-DD.json`. Sense IA | GitHub Actions | Cada dia, 06:30 |
| **Laboratori** | Quan es fusiona una PR que canvia un `results.json` del Xen Lab, o arriba l'informe diari del VPS, genera el senyal del resultat directament de les xifres. Sense IA | GitHub Actions | En fusionar / cada dia, 07:30 |
| **Redacció** | Llegeix el brut del dia i escriu com a molt 1 senyal extern proposat, només si compleix la SIG0 amb els camps del senyal i l'`impacte` | Claude, tasca programada, amb el prompt a `signals/prompt.md` | Cada dia feiner, 08:00; si falla, 14:00 |
| **Validació** | `signals/comprova.py` i l'esquema JSON validen cada senyal. El que no compleix queda **retingut** i avisa per correu | GitHub Actions | A cada PR del robot |
| **Salut** | Fonts caigudes, dies sense brut, i una mostra del 10 % dels senyals revisada contra la font. Si l'error passa del 5 %, la redacció s'atura sola | Claude, tasca programada | Dilluns, 08:30 |
| **Publicació** | `generar.py` fa les pàgines i les dades. Pujar a 9xadn.com espera l'OK d'Albert (fase 1) | Albert aprova | Quan Albert vulgui |

Els senyals es guarden com a JSON al repositori `qtorb/9xadn`, a `signals/`, sense base de dades:

- `signals/fonts.json`: les fonts signades.
- `signals/brut/`: el que ha trobat el recollidor cada dia.
- `signals/senyals/*.json`: un fitxer per senyal, que mai s'esborra i es corregeix amb `correccio`.
- `signals/regles.md`: aquestes regles, signades.
- `signals/prompt.md`: el prompt de la redacció. Canviar-lo és una PR.

## 2. Fonts inicials (per signar a SIG1)

El mapa complet, amb àrea (producte, marca, GTM, negoci, regulació), capa (pública o interna), rendiment estimat i accés, és a [07_mapa_fonts.md](07_mapa_fonts.md). SIG1 signa la **prioritat 1** d'aquell mapa; les altres entren per PR. Aquesta taula és el nucli públic:

| Font | Què aporta | Com es llegeix |
|---|---|---|
| arXiv cs.MA (sistemes multiagent) | Agents que conviuen, memòria, autonomia | RSS oficial, un cop al dia |
| arXiv cs.NE (computació evolutiva i neuronal) | Evolució, obertura, cerca de novetat | RSS oficial, un cop al dia |
| arXiv nlin.AO (adaptació i autoorganització) | Vida artificial, autoreplicació | RSS oficial, un cop al dia |
| arXiv cs.AI | Només el que passa el filtre de rellevància | RSS oficial, un cop al dia |
| Revista *Artificial Life* (MIT Press) | Estudis revisats de vida artificial | RSS de la revista, un cop al dia |
| Xen Lab (`lab/graph`, `results.json` a `main`) | Els nostres resultats amb dades sintètiques | El repositori, en fusionar |
| Diari del Xen al VPS (comptadors agregats, CTO45) | Els nostres resultats amb dades reals | La còpia diària, sense dades personals |

## 2b. Cadència i volum

**Ambició: un senyal al dia** (Albert, 20/12), si les fonts en donen prou. Un dia sense res bo no en té. A la portada, el bloc **«Signal of the day»** (igual en tots els idiomes) mostra l'últim senyal amb la seva data.

Què sabem del volum:
- **arXiv no anuncia res dissabte ni diumenge.** Comprovat el 20/12/2026: els quatre RSS eren buits. Les novetats arriben de dilluns a divendres al matí (hora de Barcelona). Per això la redacció corre els dies feiners.
- Les quatre categories juntes publiquen de l'ordre de centenars d'entrades per dia feiner, gairebé totes a cs.AI. És una estimació, no una mesura: el filtre del §3 n'hauria de deixar unes poques per dia, i d'aquestes com a molt una val un senyal.
- **Durant els 7 dies reals**, el diari del Xen dona un resultat cada dia; això sol ja omple la cadència d'aquella setmana.
- **Comprovació:** les dues primeres setmanes, el recollidor compta quantes entrades passen el filtre cada dia i quantes acaben en senyal. Si surten menys de 3 senyals per setmana, l'Advisor proposa fonts noves (per la SIG1). Candidates: arXiv q-bio.PE (poblacions i evolució) i cs.RO (robots autònoms), la revista *Evolutionary Computation*, els *proceedings* de la conferència ALIFE i *PLOS Computational Biology*.

## 3. El filtre de rellevància, des del primer dia

Una entrada només passa si el títol o el resum toca **una de les preguntes obertes** del projecte, amb una llista de termes per pregunta a `fonts.json` (per exemple, per «Explorar sense objectiu»: *open-ended*, *novelty search*, *curiosity-driven*, *quality-diversity*). També hi ha una llista de termes que l'exclouen (per exemple, *benchmark leaderboard*, *financial trading*). Màxim 40 entrades al brut per dia. Si un dia en passen més, es guarden les 40 que toquen més preguntes i el fitxer ho diu.

## 4. El senyal i el camp d'impacte

El senyal té els camps de la pàgina actual (pregunta, tipus, solidesa amb el motiu, què diu, font, data) més un camp obligatori des del primer dia:

| `impacte` | Vol dir | Qui ho pot posar |
|---|---|---|
| `cap` | Informa una pregunta oberta, no toca cap decisió | La redacció |
| `sosté`, `obre`, `qüestiona` | Relació amb una decisió existent, amb el número (p. ex. `CTO19`) | La redacció, com a proposta |
| `ha canviat` | La decisió ha canviat per aquesta evidència | Només Albert, quan signa la decisió nova |

Si un senyal proposat diu `qüestiona`, l'Advisor ho porta a Albert com a proposta concreta (com la BV-400 de RosmarOps): què canviaria, a quin rol va l'encàrrec i amb quina decisió nova.

## 5. Regles per signar

**El principi (Albert, 20/12):** «el més important és que siguin aprenentatges per fer evolucionar/millorar el nostre producte/negoci». Per això la primera regla és la que decideix si una cosa és un senyal.

| Regla | Què diu |
|---|---|
| **SIG0** | **Un senyal és un aprenentatge.** Només existeix si acaba en una implicació concreta per a 9xADN: una decisió que confirma, posa en dubte o canvia (amb el número), o una acció proposada amb el rol que la fa (CTO, Marca, GTM o Advisor) i el que s'espera. El que no té implicació es descarta: no es publica ni va al resum intern. «Interessant» no és una implicació |
| **SIG1** | Només es llegeixen les fonts de `fonts.json`. Afegir-ne o treure'n una és una PR que signa Albert |
| **SIG2** | Tota la xarxa la fa el recollidor, a GitHub Actions. La redacció no navega ni obre cap web: només llegeix el brut i el repositori |
| **SIG3** | Cada senyal cita la font primària (identificador d'arXiv, DOI o fitxer del laboratori amb el commit) i la data. Sense font verificable, no hi ha senyal |
| **SIG4** | La solidesa segueix l'escala de quatre nivells i diu el motiu. Un preprint o un assaig mai és «sòlida». Un resultat del laboratori amb dades sintètiques mai és «sòlida» |
| **SIG5** | Com a molt 1 senyal nou de fonts externes per dia. Un dia sense res bo no té senyal: no se n'omple cap per complir. Els resultats del laboratori no tenen límit |
| **SIG6** | Tots els resultats del laboratori es publiquen, surtin bé o malament, el dia que existeixen, generats de les xifres sense IA |
| **SIG7** | Cada senyal té `area`, `public` (només recerca i laboratori són públics per defecte) i `impacte`. «Ha canviat» només el posa Albert. Si la decisió és anterior a la lectura, el senyal ho diu |
| **SIG8** | No s'esborra cap senyal. Una correcció és un camp nou amb la data i el motiu, i queda al registre de canvis |
| **SIG9** | Els senyals no diuen que un Xen sigui viu ni conscient, ni prometen el que no s'ha mesurat. Fan servir la veu de Marca |
| **SIG10** | Un senyal que no passa `comprova.py` queda retingut i Albert rep un correu. Res retingut es publica |
| **SIG11** | La salut dels dilluns revisa una mostra del 10 %. Si l'error passa del 5 %, la redacció s'atura fins que Albert la reprengui |
| **SIG12** | Fase 1: publicar a 9xadn.com espera l'OK d'Albert. Passar a publicar sol és una decisió a part, com a mínim després de 4 setmanes sense retinguts |

Les visites a Signals es mesuren en persones, no en clics, amb la telemetria aprovada (MARCA9–MARCA13); els robots es compten a part.

## 6. Què no inclou

- Cap descobriment automàtic de fonts noves. A RosmarOps, sense filtre, van entrar immobiliàries; aquí, les fonts noves passen per SIG1.
- Cap petició del Xen ni del VPS a aquestes fonts. El Xen continua amb CTO2 (només Wikidata i Wikipedia).
- Cap senyal sobre persones privades ni dades personals.

## 7. Encàrrec al CTO, quan Albert signi

```
Encàrrec: Signals, cadena automàtica (docs/gtm/06_signals.md, regles SIG0–SIG12 signades per Albert el 20/12/2026).
Proposa en un doc a docs/tech/ el disseny i l'encàrrec per al Builder de:
1) signals/fonts.json amb les fonts del §2 i els termes del filtre del §3;
2) el recollidor en Go a cmd/observa, reaprofitant el parser de cmd/digest: llegeix els RSS de fonts.json, compara per identificador amb el brut anterior, aplica el filtre (màx. 40/dia) i escriu signals/brut/AAAA-MM-DD.json; sense IA; un User-Agent amb contacte https://qtorb.com i una petició per font i dia;
3) el generador de senyals del laboratori a partir de results.json (sense IA);
4) l'esquema JSON del senyal amb el camp impacte i signals/comprova.py;
5) els fluxos de GitHub Actions (06:30 i en fusionar), que obren una PR del robot, mai un push a main;
6) que docs/gtm/02_web/generar.py llegeixi signals/senyals/ en lloc de signals.py.
Fora: la tasca programada de redacció i la de salut (les crea l'Advisor quan això sigui a main), la publicació a 9xadn.com, i qualsevol xarxa del Xen.
Numera les decisions com a CTOn. Revisió de seguretat (CTO32.5) perquè toca CI i xarxa.
```
