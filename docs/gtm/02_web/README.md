# 02_web · Lloc públic mínim de 9xadn.com

Proposta del GTM (19/12/2026), explicada a [02_seo_geo.md](../02_seo_geo.md). No és UI final (D13) ni configuració aprovada pel CTO.

- `site/`: el que es puja a l'arrel del domini, amb `CNAME` i `.nojekyll` per a GitHub Pages (GTM7). 10 HTML sense JS (selector d'idioma a `/` i 9 pàgines en ca/es/en), un `index.md` al costat de cada pàgina, `robots.txt`, `sitemap.xml`, `llms.txt`, `404.html` i `icon.svg` (còpia de `public/`).
- `nginx.conf`: proposta de servidor, provada en local amb nginx 1.24 (200, 301, 404, `noindex` a `/app/`, `canonical` als Markdown).

Per veure-ho en local:

```sh
python3 -m http.server 8080 --bind 127.0.0.1 --directory docs/gtm/02_web/site
```

i obrir http://127.0.0.1:8080/ca/.

Per canviar un text, edita l'HTML i el seu `index.md` alhora.

## Generar-lo

`generar.py` crea les pàgines de `ca/`, `es/` i `en/`, els `index.md`, el `sitemap.xml`, l'arrel, el `404.html` i el `llms.txt`. Els textos de les pàgines són a `textos_web.py`. `robots.txt`, `CNAME` i `.nojekyll` es mantenen a mà.

Regles SEO/GEO (revisió del 20/12/2026):

- L'arrel `/` és el selector d'idioma i l'`x-default` de la portada. Amb JS va a l'idioma del navegador; té canonical propi, no apunta a `/ca/`.
- La categoria és «vida artificial» i el lema, «de camí a la vida artificial amb autonomia» (GTM15). La definició (`defn` a `textos_web.py`) surt a la portada, a l'arrel, al `llms.txt` i com a `DefinedTerm`. Ha de dir sempre que no és biologia sintètica ni un xat d'IA, i que encara no és del tot autònom.
- El `llms.txt` i les descripcions no poden donar com a fet el que la pàgina d'estat posa «en construcció» o «previst». Si canvia l'estat, canvia'ls alhora.
- Quan canvies una pàgina, posa la data del dia a `PAGE_DATE` (`generar.py`). La privacitat manté la seva.
- Els `index.md` es fan de l'HTML: cada element de llista o xifra surt en una línia.

```sh
python3 docs/gtm/02_web/generar.py docs/gtm/02_web/site
```

Amb les tres adreces dels formularis de MailerLite, afegeix la llista d'espera i les pàgines de privacitat ([GTM 03](../03_llista_espera.md)):

```sh
ML_ACTION_CA=… ML_ACTION_ES=… ML_ACTION_EN=… python3 docs/gtm/02_web/generar.py docs/gtm/02_web/site
```

## Fases de la beta amb compte

Els textos que depenen de si l'alta és oberta són a `textos_beta.py`. `FASE=abans` (per defecte) es pot publicar mentre no ho sigui; `FASE=proves` no anuncia la beta ni hi enllaça (GTM23); `FASE=oberta`, només el dia que obri. La fase `abans` no diu cap data; l'`oberta` demana `OBERTURA=AAAA-MM-DD`. Condicions i ordres: [13_obertura_28-12.md](../13_obertura_28-12.md).

La política de la beta amb compte és publicada des del 23/12/2026, abans d'obrir l'alta i amb l'«ok» de l'Albert ([9xadn-web, PR 5](https://github.com/qtorb/9xadn-web/pull/5)). El generador la inclou sempre; `POLITICA=0` la treu. El text és al [lliurament 14](../../brand/lliuraments/14_privacitat_beta/README.md).

`generar.py` canvia «Xen» per «organisme» en tots els textos públics (MARCA45) i falla si en queda cap.

Publicar vol dir copiar `site/` a `qtorb/9xadn-web`, **sense tocar-hi `beta/`**, que no surt d'aquest generador. Un canvi a `main` d'aquell repo surt a 9xadn.com tot sol.

## Signals

Pàgina `/ca/signals/`, `/es/signals/`, `/en/signals/` (el nom és el mateix en els tres idiomes), i dades a `/dades/signals.json` (CC BY 4.0). Llista amb data, el més nou primer; cada senyal té tres línies: què hem vist, què en traiem i què canvia a 9xADN. No és un blog. La cadena automàtica i les regles SIG1–SIG12 són a [06_signals.md](../06_signals.md).

- **Dades:** `signals.py` (de moment a mà; quan les regles estiguin signades i la cadena feta, `signals/senyals/*.json`).
- **Afegir un senyal:** una entrada a `EV`, una línia a `LOG` amb la data, `UPDATED` a la data del dia, i tornar a generar.

## Imatges

`imatges.cjs` genera `og/ca.png`, `og/es.png`, `og/en.png` (1200×630, per compartir) i `icon-512.png` amb Playwright i la font Inter Tight. Després `generar.py` fa `icon.svg`; `favicon.ico`, `apple-touch-icon.png` i `icon-192.png` es fan amb Pillow:

```sh
node docs/gtm/02_web/imatges.cjs docs/gtm/02_web/site
python3 -c "from PIL import Image as I;i=I.open('docs/gtm/02_web/site/icon-512.png');i.save('docs/gtm/02_web/site/favicon.ico',sizes=[(16,16),(32,32),(48,48)]);i.resize((180,180)).save('docs/gtm/02_web/site/apple-touch-icon.png');i.resize((192,192)).save('docs/gtm/02_web/site/icon-192.png')"
```
