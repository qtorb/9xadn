# 9xADN · Lliurament 05 · Wireframes del recorregut i del naixement

> **Terminologia (CTO67, 21/12/2026):** el que aquí es diu «diari» (el que escriu el Xen) ara es diu **registre** (es: registro, en: log). El text no es reescriu perquè recolza decisions ja aprovades (CTO67.5). L’adjectiu «diari» (cada dia) no canvia.

19/12/2026 · Versió 0.1 · Preparat per Claude (marca, servei i UX) per a l’Albert Garcia Pujadas · Estat: exploratori, pendent de decisió

Fet a petició de l’Albert: «necessito que pensis amb els wireframes del journey dels visitants + el seu onboarding», amb la web «amb SEO, GEO, Mobile first… per disseny». Segueix l’ordre acordat marca → wireframes → UI. **No és UI final (D13).** No decideix nom comercial (D07) ni promesa (D08).

**Per veure’l:** obre [wireframes.html](wireframes.html) (també com a artifact: https://claude.ai/artifact/57sEQkqg5MUabhvPtKWxh1).

## Primera pàgina

**Recomanació.** El visitant ha de veure un Xen viu abans de fer-ne néixer un. Cada troballa publicada és una pàgina citable i una porta d’entrada. El naixement acaba amb el **primer cicle en directe**: la persona veu el seu Xen decidir pas a pas i tornar amb una troballa, o amb res, el dia zero.

**Per què.** Un projecte sense pressupost de mitjans creix pel que el Xen troba. Si la pàgina de troballa és bona per a cercadors i IA, cada cicle genera abast. I veure el Xen decidir sol és el que el separa d’un xat o d’un agent (posicionament de l’Albert, 19/12).

**Risc principal.** El primer cicle pot tornar sense res. És honest, però pot decebre. Mitigació: mostrar els camins descartats i el motiu.

**Evidència que falta.** Cap persona ha vist aquestes pantalles. Cap motor real ha fet un cicle en públic. No sabem quantes troballes mereixen ser publicades.

## Recorregut

| Moment | Pregunta del visitant | Pantalles |
|---|---|---|
| Arriba | «Què és això?» | Cerca, IA, invitació, troballa compartida |
| Entén | «És una IA més?» | P1 Inici, P2 Troballa pública, P3 Com funciona |
| Neix | «Què li he de dir?» | O1–O5 |
| Primer cicle | «De debò fa alguna cosa sol?» | O6–O8 |
| Torna | «Què ha fet avui?» | R1–R5 |
| Publica | «Ho vull ensenyar» | R6 → P2 (i torna a començar) |

## Mapa del lloc

| Lloc públic (HTML estàtic, indexable) | App (PWA, `noindex`) |
|---|---|
| `/ca/` Inici | `/app/neix` Naixement |
| `/ca/troballa/{slug}` Troballa publicada | `/app` Avui (primera vista) |
| `/ca/troballes` Índex per tema | `/app/camins` Recorregut |
| `/ca/com-funciona` | `/app/adn` ADN i experiència |
| `/ca/estat` Què és real i què es prova | `/app/poders` Poders |
| `/ca/xen/{id}` Perfil públic, només amb opt-in | `/i/{codi}` Invitació, sense indexar |

Castellà i anglès: `/es/…`, `/en/…`, slugs traduïts, `hreflang` recíproc, `x-default` cap a `/en/`.

## Pantalles

| ID | Pantalla | Què resol |
|---|---|---|
| P1 | Inici | h1 + resposta en < 160 caràcters; el Xen real de la prova «ara mateix», no una animació |
| P2 | Troballa pública | Resposta, camí en llista ordenada, font, data, entitats de Wikidata; crida «fes néixer un Xen que surti d’aquí» |
| P3 | Com viu un Xen | Cinc passos i preguntes en HTML, citables per IA |
| P4 | Xen públic | ADN, experiència i troballes publicades; desactivat per defecte; llavor de la descendència (en estudi) |
| P5 | Invitació | Ensenya què ha trobat el Xen de qui convida; variant futura: néixer com a descendent |
| O1 | Abans de néixer | Tres coses, sense compte |
| O2 | Punt de partida | Inquietud àmplia; suggeriments dels temes de qtorb.com (IA, desinformació, agents) |
| O3 | Per on comença | Text → entitat de Wikidata, sense IA; la persona tria l’inici, el camí és del Xen |
| O4 | Naixement | ADN de nou trets, no es torna a sortejar |
| O5 | Fins on pot anar | Fonts, pressupost (CTO9), sense IA, pausa; «on viu» marcat com a pendent de D08 |
| O6 | Primer cicle en directe | Pas a pas, amb el motiu dels descartats; es pot aturar |
| O7 / O7b | Primera troballa / sense troballa | Camí, motiu en números, Guarda · Segueix · Per aquí no; la variant honesta anuncia l’evolució (CTO12) |
| O8 | Demà torna a sortir | Permís de notificacions aquí, mai a l’entrada; primera còpia xifrada |
| R1 | Avui | Primera vista: resultat del dia i camí; setmana en una línia, sense ratxes |
| R2 | Quatre estats | Troballa, res nou, font fallida (ambre), pausa |
| R3 | Camins | Recorregut com a mapa de temes, no com a criatura |
| R4 | ADN i experiència | ADN fix; obertura i tenacitat amb el motiu i «desfés» (CTO12) |
| R5 | Poders | Packs sense nivells ni desbloquejos; els activa la persona (CTO14) |
| R6 | Publicar una troballa | Opt-in per troballa; què es veu i què no; despublicar = 410 |

## Web per disseny

**SEO.** Lloc públic en HTML estàtic, llegible sense JS; el motor WASM i React només a `/app`. Una h1 per pàgina. ca/es/en en subcarpetes. Noms del camí a partir de les etiquetes de Wikidata de cada idioma; si una troballa no té article en un idioma, aquella versió no es publica. Sitemap per idioma; troballa despublicada → 410.

**GEO.** Primer la resposta, citable sola. Cada entitat del camí amb `sameAs` a Wikidata. JSON-LD `Article` + `ItemList` + `citation` (exemple a la pàgina). Google diu que les seves funcions d’IA no demanen cap marcatge especial ([font](https://developers.google.com/search/docs/appearance/ai-features)); els resultats enriquits de FAQ ja no es mostren ([font](https://ppc.land/google-kills-faq-rich-results-what-seos-saw-coming-since-2019/)), però el text el llegeixen les IA. `llms.txt` com a índex curt i prou: Google diu que cap sistema seu el fa servir ([font](https://www.seroundtable.com/google-llms-txt-39607.html)) i Ahrefs troba que el 97 % no rep cap petició ([font](https://ahrefs.com/blog/llmstxt-study/)). Pàgina `/estat` amb afirmacions verificables.

**Rendiment i mòbil.** Base 360 px, accions a la zona del polze, objectius de 44 px, text de 17 px. Per pàgina pública: ≤ 60 KB transferits, 0 KB de JS obligatori, LCP ≤ 2,0 s, CLS ≤ 0,05, INP ≤ 150 ms (més estricte que els llindars «bons» de Google: 2,5 s, 0,1 i 200 ms). Inter Tight autoallotjada, sense Google Fonts a producció. Imatge OG del camí generada en construir. Turquesa mai per a text (3,13:1). Moviment desactivat amb `prefers-reduced-motion`. Mode fosc.

**Privacitat.** Sense galetes de seguiment a les pàgines públiques; comptadors agregats al servidor i esdeveniments del diari.

## Què mesurar

Arriba a una troballa → comença el naixement → tria punt de partida → veu el primer cicle sencer → respon la primera troballa → torna el segon dia → **torna sense notificació amb una pregunta nova** (senyal fort de permanència, lliurament 01 v0.2 §3).

## Decisions que demano

| ID | Proposta | Alternativa |
|---|---|---|
| MARCA2 (respon D09) | La primera vista de l’app és el que el Xen ha fet avui (troballa, res, font fallida o pausa); ADN i recorregut a segon nivell. El naixement acaba amb el primer cicle en directe | Començar per perfil i ADN: torna al biaix d’introspecció |
| MARCA3 | L’ADN no es tria ni es torna a sortejar | Tornar a sortejar abans del primer cicle: creador de personatges (D02) |
| MARCA4 | Publicar és opt-in, troballa a troballa; perfil públic del Xen desactivat i sense indexar per defecte | Publicar per defecte: trenca la confiança |
| MARCA5 | Pàgines públiques obertes a cercadors i IA; `/app` i `/i` no. Recomanat: permetre també robots d’entrenament | Bloquejar GPTBot, Google-Extended i CCBot |
| MARCA6 | Lloc públic en ca, es i en des del primer dia; app en català primer | Només català al principi |
| MARCA7 (tanca part de MARCA1) | «ADN», «evoluciona» i «vida sintètica» surten de la llista de paraules evitades, sempre amb el límit al costat | Mantenir-les evitades: xoca amb el posicionament |

Per aprovar-les tal com estan:

```
MARCA2, MARCA3, MARCA4, MARCA6 i MARCA7 aprovades tal com estan al lliurament 05.
MARCA5: aprovada amb robots d'entrenament permesos.
Registra-les com a decisions meves.
```

Per al CTO, quan les aprovis (després de l’sprint de 7 dies):

```
Llegeix docs/brand/lliuraments/05_wireframes/README.md (MARCA2–MARCA7).
Proposa'm, només en docs i amb decisions CTOn, com es genera el lloc públic:
1. Generació estàtica de les pàgines de troballa a partir del diari, amb Go
   (plantilles), sense JS obligatori, en ca/es/en amb etiquetes de Wikidata.
2. Port nou "Publish" (hexagonal): la persona publica o despublica una troballa;
   una troballa despublicada respon 410.
3. Dades estructurades (Article + ItemList + sameAs Wikidata), sitemap per idioma,
   hreflang i imatge OG del camí generada en construir.
4. On viu (VPS actual o un altre), separació de /app (noindex) i pressupost:
   ≤ 60 KB per pàgina pública, LCP ≤ 2,0 s, CLS ≤ 0,05, INP ≤ 200 ms.
5. Primer cicle en directe dins del naixement: com es mostra el progrés pas a pas
   sense trencar el determinisme ni el pressupost de CTO9.
No toquis core/ ni explore. No és per a l'sprint de 7 dies.
```

## Què em faria canviar

Si a les sessions de la fase 1 la gent no entén el camí sense ajuda, la pàgina de troballa ha de començar per la troballa sola i amagar el camí. Si ningú publica res, la porta principal torna a ser la invitació.
