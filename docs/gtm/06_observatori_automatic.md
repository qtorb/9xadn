# 06 · Observatori de vida autònoma: la cadena automàtica i les regles

20/12/2026 · Advisor (Claude) · Estat: **proposta**. Albert signa les regles OBS1–OBS12 una sola vegada; després les màquines les apliquen sense demanar-li res, excepte el que les regles diuen que és seu. No hi ha cap tasca programada creada fins a la signatura.

Basat en com funciona l'observatori de RosmarOps (resposta del seu advisor, 20/12/2026) i adaptat a evidències sobre vida autònoma. La pàgina pública és a la PR 67 (`docs/gtm/02_web/observatori.py`).

## 1. La cadena

| Peça | Què fa | Qui | Quan (hora de Barcelona) |
|---|---|---|---|
| **Fonts** | Llista tancada a `observatori/fonts.json`. Afegir-ne una és una PR | Albert signa | Quan calgui |
| **Recollidor** | Llegeix les fonts, treu les entrades noves per identificador (com `cmd/digest`), passa el **filtre de rellevància** i escriu `observatori/brut/AAAA-MM-DD.json`. Sense IA | GitHub Actions | Cada dia, 06:30 |
| **Laboratori** | Quan es fusiona una PR que canvia un `results.json` del Xen Lab, o arriba l'informe diari del VPS, genera la fitxa del resultat directament de les xifres. Sense IA | GitHub Actions | En fusionar / cada dia, 07:30 |
| **Redacció** | Llegeix el brut de la setmana i escriu com a molt 3 fitxes proposades amb els camps de la fitxa i l'`impacte` | Claude, tasca programada, amb el prompt a `observatori/prompt.md` | Dilluns, 08:00; si falla, 14:00 |
| **Validació** | `observatori/comprova.py` i l'esquema JSON validen cada fitxa. El que no compleix queda **retingut** i avisa per correu | GitHub Actions | A cada PR del robot |
| **Salut** | Fonts caigudes, dies sense brut, i una mostra del 10 % de les fitxes revisada contra la font. Si l'error passa del 5 %, la redacció s'atura sola | Claude, tasca programada | Dilluns, 08:30 |
| **Publicació** | `generar.py` fa les pàgines i les dades. Pujar a 9xadn.com espera l'OK d'Albert (fase 1) | Albert aprova | Quan Albert vulgui |

Les fitxes es guarden com a JSON al repositori `qtorb/9xadn`, a `observatori/`, sense base de dades:

- `observatori/fonts.json`: les fonts signades.
- `observatori/brut/`: el que ha trobat el recollidor cada dia.
- `observatori/fitxes/*.json`: una fitxa per evidència, que mai s'esborra i es corregeix amb `correccio`.
- `observatori/regles.md`: aquestes regles, signades.
- `observatori/prompt.md`: el prompt de la redacció. Canviar-lo és una PR.

## 2. Fonts inicials (per signar a OBS1)

| Font | Què aporta | Com es llegeix |
|---|---|---|
| arXiv cs.MA (sistemes multiagent) | Agents que conviuen, memòria, autonomia | RSS oficial, un cop al dia |
| arXiv cs.NE (computació evolutiva i neuronal) | Evolució, obertura, cerca de novetat | RSS oficial, un cop al dia |
| arXiv nlin.AO (adaptació i autoorganització) | Vida artificial, autoreplicació | RSS oficial, un cop al dia |
| arXiv cs.AI | Només el que passa el filtre de rellevància | RSS oficial, un cop al dia |
| Revista *Artificial Life* (MIT Press) | Estudis revisats de vida artificial | RSS de la revista, un cop al dia |
| Xen Lab (`lab/graph`, `results.json` a `main`) | Els nostres resultats amb dades sintètiques | El repositori, en fusionar |
| Diari del Xen al VPS (comptadors agregats, CTO45) | Els nostres resultats amb dades reals | La còpia diària, sense dades personals |

## 3. El filtre de rellevància, des del primer dia

Una entrada només passa si el títol o el resum toca **una de les preguntes obertes** de l'observatori, amb una llista de termes per pregunta a `fonts.json` (per exemple, per «Explorar sense objectiu»: *open-ended*, *novelty search*, *curiosity-driven*, *quality-diversity*). També hi ha una llista de termes que l'exclouen (per exemple, *benchmark leaderboard*, *financial trading*). Màxim 40 entrades al brut per dia. Si un dia en passen més, es guarden les 40 que toquen més preguntes i el fitxer ho diu.

## 4. La fitxa i el camp d'impacte

La fitxa és la de la pàgina actual (pregunta, tipus, solidesa amb el motiu, què diu, font, data) més un camp obligatori des del primer dia:

| `impacte` | Vol dir | Qui ho pot posar |
|---|---|---|
| `cap` | Informa una pregunta oberta, no toca cap decisió | La redacció |
| `sosté`, `obre`, `qüestiona` | Relació amb una decisió existent, amb el número (p. ex. `CTO19`) | La redacció, com a proposta |
| `ha canviat` | La decisió ha canviat per aquesta evidència | Només Albert, quan signa la decisió nova |

Si una fitxa proposada diu `qüestiona`, l'Advisor ho porta a Albert com a proposta concreta (com la BV-400 de RosmarOps): què canviaria, a quin rol va l'encàrrec i amb quina decisió nova.

## 5. Regles per signar

| Regla | Què diu |
|---|---|
| **OBS1** | Només es llegeixen les fonts de `fonts.json`. Afegir-ne o treure'n una és una PR que signa Albert |
| **OBS2** | Tota la xarxa la fa el recollidor, a GitHub Actions. La redacció no navega ni obre cap web: només llegeix el brut i el repositori |
| **OBS3** | Cada fitxa cita la font primària (identificador d'arXiv, DOI o fitxer del laboratori amb el commit) i la data. Sense font verificable, no hi ha fitxa |
| **OBS4** | La solidesa segueix l'escala de quatre nivells i diu el motiu. Un preprint o un assaig mai és «sòlida». Un resultat del laboratori amb dades sintètiques mai és «sòlida» |
| **OBS5** | Com a molt 3 fitxes noves de fonts externes per setmana. Els resultats del laboratori no tenen límit |
| **OBS6** | Tots els resultats del laboratori es publiquen, surtin bé o malament, el dia que existeixen, generats de les xifres sense IA |
| **OBS7** | Cada fitxa té `impacte`. «Ha canviat» només el posa Albert. Si la decisió és anterior a la lectura, la fitxa ho diu |
| **OBS8** | No s'esborra cap fitxa. Una correcció és un camp nou amb la data i el motiu, i queda al registre de canvis |
| **OBS9** | Les fitxes no diuen que un Xen sigui viu ni conscient, ni prometen el que no s'ha mesurat. Fan servir la veu de Marca |
| **OBS10** | Una fitxa que no passa `comprova.py` queda retinguda i Albert rep un correu. Res retingut es publica |
| **OBS11** | La salut dels dilluns revisa una mostra del 10 %. Si l'error passa del 5 %, la redacció s'atura fins que Albert la reprengui |
| **OBS12** | Fase 1: publicar a 9xadn.com espera l'OK d'Albert. Passar a publicar sol és una decisió a part, com a mínim després de 4 setmanes sense retinguts |

Les visites a l'observatori es mesuren en persones, no en clics, amb la telemetria aprovada (MARCA9–MARCA13); els robots es compten a part.

## 6. Què no inclou

- Cap descobriment automàtic de fonts noves. A RosmarOps, sense filtre, van entrar immobiliàries; aquí, les fonts noves passen per OBS1.
- Cap petició del Xen ni del VPS a aquestes fonts. El Xen continua amb CTO2 (només Wikidata i Wikipedia).
- Cap fitxa sobre persones privades ni dades personals.

## 7. Encàrrec al CTO, quan Albert signi

```
Encàrrec: Observatori de vida autònoma, cadena automàtica (docs/gtm/06_observatori_automatic.md, regles OBS1–OBS12 signades per Albert).
Proposa en un doc a docs/tech/ el disseny i l'encàrrec per al Builder de:
1) observatori/fonts.json amb les fonts del §2 i els termes del filtre del §3;
2) el recollidor en Go a cmd/observa, reaprofitant el parser de cmd/digest: llegeix els RSS de fonts.json, compara per identificador amb el brut anterior, aplica el filtre (màx. 40/dia) i escriu observatori/brut/AAAA-MM-DD.json; sense IA; un User-Agent amb contacte https://qtorb.com i una petició per font i dia;
3) el generador de fitxes del laboratori a partir de results.json (sense IA);
4) l'esquema JSON de la fitxa amb el camp impacte i observatori/comprova.py;
5) els fluxos de GitHub Actions (06:30 i en fusionar), que obren una PR del robot, mai un push a main;
6) que docs/gtm/02_web/generar.py llegeixi observatori/fitxes/ en lloc d'observatori.py.
Fora: la tasca programada de redacció i la de salut (les crea l'Advisor quan això sigui a main), la publicació a 9xadn.com, i qualsevol xarxa del Xen.
Numera les decisions com a CTOn. Revisió de seguretat (CTO32.5) perquè toca CI i xarxa.
```
