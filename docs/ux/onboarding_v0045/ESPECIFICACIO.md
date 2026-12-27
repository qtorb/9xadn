# 9xADN v0.04.5 · onboarding, Inici i barra lateral

**Estat:** PROPOSAT. No s'ha de construir fins que s'aprovi.
**Base:** v0.04.4, `main` a `4fc033f`, carpeta `cmd/xen-node/panell/nou/`.
**Referència:** `prototip/` mana sobre qualsevol dibuix. `MICROCOPY.md` en té tots els textos (EN, CA, ES). `plantilles/` té els 9 fitxers `.9x-template.json`.

## 1. Què es construeix

| Fitxer del prototip | Què se'n fa |
|---|---|
| `onb.css` | S'afegeix a `estil.css`. |
| `textos_v0045.js` | Les seves claus substitueixen o amplien les de `textos.js`. |
| `plantilles.js` | Es copia. És la font única de les quatre opcions. |
| `app.js` | Guia de comportament. Fa servir plantilles de text; al producte, tot amb `textContent` i `createElement`. |
| `revisio.css`, franja de proves, simulació de 5 s i dades d'exemple | No van al producte. |

Es mantenen els límits de la v0.04.3: cap `innerHTML`, CSP estricta, cap biblioteca. A la interfície, només `9xADN` i `Grok Build`.

## 2. Canvis al motor (només dos)

**A. Estat de la posada en marxa.** El motor desa `posada_en_marxa`: `en_curs`, `feta` o `saltada`. Surt a `GET /api/organismes` i un POST el canvia. No va a `localStorage`: el port pot canviar i es perdria.

**B. IA que apunta a una altra còpia.** A `GET /api/mcp/clients`, un camp per dir que l'entrada `9xadn` existeix però porta a un altre executable. Avui això surt com `configurat: false`, igual que si mai s'hagués connectat.

La resta es fa amb l'API actual.

## 3. Regla d'activació

En obrir el panell, la primera condició que es compleix mana:

| Condició | Què surt |
|---|---|
| `posada_en_marxa` = `feta` o `saltada` | Inici |
| `en_curs` i cap IA connectada | Onboarding, pas 2 |
| `en_curs` i IA connectada que no ha llegit | Onboarding, pas 3 |
| Sense estat, però l'organisme ja s'ha fet servir | Es desa `feta` i surt Inici |
| Sense estat i sense fer servir | Onboarding, pas 1 |

**«Ja s'ha fet servir»** vol dir que es compleix almenys una d'aquestes: hi ha una nota en algun organisme, hi ha més d'un organisme, s'ha canviat el nom o les regles del que ve de sèrie, o una IA és `verificada` ara.

- `en_curs` es desa quan s'acaba el pas 1. `feta`, amb la primera lectura verificada. `saltada`, amb Skip setup o Continue without testing.
- S'ha de treure la condició `!S.execucio` d'`inici()`: ara fa desaparèixer l'onboarding quan s'importa una plantilla amb capacitats.
- Substitueix l'ús de `primera_vegada` i de `S.parlat` per decidir si surt.

**Tornar-hi:** la llista d'Inici reobre el pas que falta. Settings, Repeat the setup i el selector, New digital organism obren el pas 1 per a un organisme nou. Mai es toca el que ja hi ha.

**Segon organisme:** mateix pas 1. Si una IA ja llegeix, se salta el pas 2 i va a la prova, sense reiniciar res. Cancel torna on era.

## 4. Pas a pas

| Pantalla | Dades | Avança quan |
|---|---|---|
| 1a Tria | cap | Clic a una targeta |
| 1b Web | cap; accepta `https://`, `www.` i camins, i en desa el domini | Continue, o Start without a website |
| 1b Regla (Personal) | `POST /comenca` si `primera_vegada`; si no, crear + `/regles` | Continue |
| 1c Permís | vegeu «Ordre de creació» | Allow o Not now |
| 2 Connecta | `GET /api/mcp/clients`, `POST /api/mcp/connecta` | L'API confirma que ha desat |
| 2 Reinicia | `GET /api/mcp/clients` cada 2 s | `ultima_activitat` posterior al clic, o I have restarted it |
| 3 Comprova | `GET /api/mcp/clients` cada 2 s | `estat: "verificada"` |

**`connectat_el` no serveix com a senyal de lectura.** És l'hora del clic a Connect. El senyal és `estat: "verificada"`. Cal, doncs, que l'organisme tingui almenys una regla o una nota: totes les opcions en creen.

**Ordre de creació amb plantilla.** Es crea en prémer Allow o Not now, no abans:

1. Importa la plantilla en l'idioma del panell, amb el domini posat. Amb Not now o sense web, sense `execucio`. Atenció: `execucio` no es pot afegir després, només activar o desactivar.
2. Activa les capacitats, si ha dit Allow.
3. Esborra l'organisme que venia de sèrie, només si és intacte: cap nota, nom i regles originals.
4. Si 1 o 2 fallen, esborra l'importat, no toquis el de sèrie i ensenya `e.save`.

**Google Ads.** En connectar la primera IA: `acces_assistents` = `{"*": {"amaga_imports": true}, "<primera IA>": {}}`.

**Cap IA trobada.** Pantalla `e.none`, mateix sondeig cada 2 s. Avança sola si n'apareix una.

## 5. Inici

Ordre de prioritat, una sola targeta gran: pausa general; petició pendent; IA per reconnectar; pas pendent de la llista; tot en calma.

- La llista té tres passos i desapareix quan hi són tots. El tercer es pot amagar.
- Després: Your AIs (només les detectades) i Latest activity (3 últimes, See all).
- Les decisions ensenyen l'abans i el després, o les files del CSV, abans d'Approve.

## 6. Barra lateral

- Una línia per element, sense subtítols. Nom real de l'organisme al selector, fins a dues línies.
- Pause all AIs només surt si hi ha una IA connectada.
- Anonymous metrics sempre visible. Amb poca alçada, es desplaça la part de dalt, mai el peu.

## 7. Criteris d'acceptació

1. Carpeta de dades nova: surt el pas 1, sense barra lateral.
2. Dades de la v0.04.4 sense notes i amb l'executable en una altra carpeta: surt el pas 1.
3. Dades de la v0.04.4 amb notes i l'executable en una altra carpeta: surt Inici amb Reconnect, i no es perd res.
4. Tancar 9xADN al pas 2 o 3 i tornar-lo a obrir: hi torna.
5. Skip setup i tornar a obrir: Inici, amb el pas que falta.
6. Les tres plantilles amb Allow, amb Not now i sense web acaben amb un sol organisme i el nom correcte.
7. La confirmació verda surt com a màxim 2 s després de la lectura i mai sense lectura.
8. A 1280×593, 1366×641 i 1093×500 (interior del navegador): botó principal, sortida i Anonymous metrics visibles, en EN, CA i ES.
9. Teclat: el focus va al títol de cada pantalla; l'espera i la confirmació s'anuncien amb `aria-live`.
10. Windows real: del pas 1 a la lectura en menys de 2 minuts, cronometrat amb Claude Desktop i amb Grok Build.

## 8. Comprovat i per comprovar

**Comprovat** amb el binari v0.04.4 a Linux: els 9 fitxers s'importen, les capacitats s'activen, l'organisme de sèrie s'esborra i el límit d'imports funciona per IA (IA simulades). Prototip: tres idiomes i quatre mides, en Chromium.

**Per comprovar:** Windows, Claude Desktop i Grok Build reals, `http_audit` contra un web real, Safari i Firefox, lector de pantalla i persones.

**Defecte conegut:** en castellà i a 390 px, Configuració sobresurt una mica. Ve de la v0.04.3.
