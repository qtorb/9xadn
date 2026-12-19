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

`generar.py` crea les pàgines de `ca/`, `es/` i `en/`, els `index.md` i el `sitemap.xml`. Els textos són al mateix fitxer. Els altres fitxers de `site/` (selector d'idioma, 404, robots, llms.txt, icona, CNAME, .nojekyll) es mantenen a mà.

```sh
python3 docs/gtm/02_web/generar.py docs/gtm/02_web/site
```

Amb les tres adreces dels formularis de MailerLite, afegeix la llista d'espera i les pàgines de privacitat ([GTM 03](../03_llista_espera.md)):

```sh
ML_ACTION_CA=… ML_ACTION_ES=… ML_ACTION_EN=… python3 docs/gtm/02_web/generar.py docs/gtm/02_web/site
```
