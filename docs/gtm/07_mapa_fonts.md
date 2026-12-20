# 07 · Mapa de fonts de Signals

20/12/2026 · Advisor (Claude) · Estat: **proposta per revisar**. Complementa [06_signals.md](06_signals.md).

**Intenció (Albert, 20/12):** «no volem una biblioteca, volem desenvolupar un projecte/producte/marca/reputació... i NEGOCI». Una font només entra si pot canviar una decisió d'una d'aquestes cinc àrees, i cada senyal que en surti ha de ser un aprenentatge amb una implicació concreta (SIG0 a [06_signals.md](06_signals.md)): **producte**, **marca**, **GTM** (distribució i reputació), **negoci** (diners, competència, finançament) i **regulació**.

**Dues capes, una sola cadena.** Cada senyal porta `area` i `public`:
- **Públic** (a 9xadn.com/…/signals/): recerca sobre vida autònoma i el nostre laboratori. És el que construeix reputació.
- **Intern** (només per a Albert i els rols): competència, mercat, finançament, comunitats, regulació i les nostres xifres. Alimenta decisions CTOn, MARCAn, GTMn i les d'Albert.

Rendiments: **estimacions** fins que el recollidor les mesuri dues setmanes (06 §2b). «Senyals/dia» vol dir aprenentatges que canvien alguna cosa, no entrades llegides.

## Prioritat 1 · des del primer dia

| # | Font | Què alimenta | Senyals/dia (est.) | Accés | Capa |
|---|---|---|---|---|---|
| 1 | Xen Lab i diari del Xen al VPS (comptadors agregats) | Producte: el motor funciona amb dades reals? | 1 durant els dies reals | Repositori i còpia diària | Públic |
| 2 | arXiv cs.MA, cs.NE, nlin.AO i cs.AI (filtrada) | Producte (motor, memòria, evolució) i marca (proves de «vida autònoma») | 0–1 els dies feiners; 0 el cap de setmana | RSS oficial | Públic |
| 3 | Les nostres xifres: llista d'espera (altes, idioma), visites per persona (Umami), Search Console i Bing | Negoci i GTM: interessa? de quin canal? quines cerques ens troben? | Només quan una xifra canvia de veritat; recomptes si n < 20 | MailerLite, Umami, Search Console i Bing | Intern |
| 4 | Productes veïns d'agent personal: notes de versió de ChatGPT, Claude, Gemini i Perplexity (tasques programades, memòria, agents que actuen sols) | Producte i marca: què ja fan «un xat o un agent» i on ens diferenciem | 0–1 | Pàgines oficials de notes de versió | Intern |
| 5 | Mencions de 9xADN, Xen i Albert a Hacker News i Bluesky | Reputació i GTM | 0–1 | API d'Algolia de Hacker News, API de Bluesky | Intern |

## Prioritat 2 · a partir de la segona setmana

| # | Font | Què alimenta | Senyals/dia (est.) | Accés | Capa |
|---|---|---|---|---|---|
| 6 | Companys i mascotes digitals (Replika, Character.ai, Friend i semblants) | Marca i producte: on la «vida» digital es torna dependència emocional (límit del brief §13) | 0–1/setmana | Blogs i notes oficials | Intern |
| 7 | Eines de coneixement i serendipitat (Readwise Reader, Obsidian, mymind, Are.na) | GTM: on és el públic curiós; producte: què hi troben a faltar | 1/setmana | Registres de canvis i fòrums oficials | Intern |
| 8 | Llançaments a Product Hunt i BetaList en «personal AI agent» | Negoci: competència nova abans que creixi | 0–1 | Pàgines de categoria o API oficial | Intern |
| 9 | Finançament obert: NLnet / NGI Zero, EIC Pathfinder i Accelerator, ENISA (Espanya) | Negoci: diners per a un projecte de codi obert, privat i europeu | 1/setmana | Pàgines de convocatòries i RSS | Intern |
| 10 | Regulació: EU AI Act (obligacions i guies), EDPB i AEPD | Regulació: comptes, telemetria, IA opcional | 1/setmana | EUR-Lex i RSS d'EDPB i AEPD | Intern (públic si ens toca) |
| 11 | Wikimedia: notícies tècniques, canvis a l'API i límits | Producte: és la nostra única font de món (CTO2) | 0–1/setmana | Tech/News de Meta-Wiki, Phabricator | Intern |
| 12 | Comunitat de vida artificial: revista *Artificial Life*, conferència ALIFE, blogs de recerca (p. ex. Sakana AI) | Marca i reputació: ser la definició de «vida sintètica digital» (GTM6) | 1/setmana | RSS de la revista i dels blogs | Públic |

## Prioritat 3 · quan hi hagi temps o falti volum

| # | Font | Què alimenta | Accés |
|---|---|---|---|
| 13 | Cites noves als estudis clau (cerca de novetat, Avida, Generative Agents) | Producte: què s'ha fet després | Semantic Scholar API |
| 14 | arXiv q-bio.PE i cs.RO; *Evolutionary Computation*; *PLOS Computational Biology* | Producte, si el volum de la 2 no arriba a 3/setmana | RSS |
| 15 | Marques: «Xen» i «9xADN» a TMview/EUIPO | Marca: abans de la D07 | Consulta manual mensual |
| 16 | Subreddits de PKM i d'IA (r/PKMS, r/ObsidianMD) | GTM: llenguatge del públic | API oficial de Reddit, només recomptes i enllaços |

## Què no entra

- Webs sense API ni RSS que caldria rascar en contra de les seves condicions.
- Xarxes on només hi ha soroll (comptes de «AI news» genèrics).
- Res amb dades personals de terceres persones: de les mencions només es guarda l'enllaç.

## Cadència resultant (estimació)

| Dia feiner | Cap de setmana |
|---|---|
| 1 senyal públic (recerca o laboratori) i 2–4 interns | 0 públics (arXiv no anuncia); el laboratori, si hi ha dies reals; interns només si n'hi ha |

L'intern arriba a Albert com un resum diari curt (un correu o un fil) amb el senyal, l'àrea i la decisió que toca. Cada font té un comptador de senyals que han acabat en decisió o acció. Una font que en quatre setmanes no n'ha donat cap es proposa per treure.
