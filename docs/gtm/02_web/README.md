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
- La definició de «vida autònoma» (`defn` a `textos_web.py`) surt a la portada, a l'arrel, al `llms.txt` i com a `DefinedTerm`. Ha de dir sempre que no és biologia sintètica.
- El `llms.txt` i les descripcions no poden donar com a fet el que la pàgina d'estat posa «en construcció» o «previst». Si canvia l'estat, canvia'ls alhora.
- Els `index.md` es fan de l'HTML: cada element de llista o xifra surt en una línia.

```sh
python3 docs/gtm/02_web/generar.py docs/gtm/02_web/site
```

Amb les tres adreces dels formularis de MailerLite, afegeix la llista d'espera i les pàgines de privacitat ([GTM 03](../03_llista_espera.md)):

```sh
ML_ACTION_CA=… ML_ACTION_ES=… ML_ACTION_EN=… python3 docs/gtm/02_web/generar.py docs/gtm/02_web/site
```

## Observatori de vida autònoma

Pàgina `/ca/observatori/`, `/es/observatorio/`, `/en/observatory/`, i dades a `/dades/observatori.json` (CC BY 4.0). Segueix el model de l'observatori de RosmarOps: cada valor amb data i font, registre de canvis que no esborra res, dades obertes i ningú paga per sortir-hi. És una base d'evidències, no un blog.

- **Dades:** `observatori.py`. Cada fitxa té pregunta oberta, tipus (laboratori, estudi revisat, preprint, assaig), solidesa (sòlida, moderada, feble, pendent) amb el motiu, i la relació amb decisions de 9xADN (ha canviat, sosté, qüestiona, obre, posa a prova). `after=True` marca les lectures posteriors a la decisió.
- **Circuit:** fonts (arXiv cs.MA/cs.AI/cs.NE amb `cmd/digest`, revistes, Xen Lab i dies reals) → criba setmanal de l'Advisor contra les preguntes obertes → fitxa amb `state="proposta"` → Albert l'aprova (`state="aprovada"`) → si canvia una decisió, la decisió nova cita la fitxa. Un resultat del laboratori entra el mateix dia que surt, tant si és bo com si no.
- **Afegir una fitxa:** una entrada a `EV`, una línia a `LOG` amb la data, `UPDATED` a la data del dia, i tornar a generar.

## Imatges

`imatges.cjs` genera `og/ca.png`, `og/es.png`, `og/en.png` (1200×630, per compartir) i `icon-512.png` amb Playwright i la font Inter Tight. Després `generar.py` fa `icon.svg`; `favicon.ico`, `apple-touch-icon.png` i `icon-192.png` es fan amb Pillow:

```sh
node docs/gtm/02_web/imatges.cjs docs/gtm/02_web/site
python3 -c "from PIL import Image as I;i=I.open('docs/gtm/02_web/site/icon-512.png');i.save('docs/gtm/02_web/site/favicon.ico',sizes=[(16,16),(32,32),(48,48)]);i.resize((180,180)).save('docs/gtm/02_web/site/apple-touch-icon.png');i.resize((192,192)).save('docs/gtm/02_web/site/icon-192.png')"
```
