# Onboarding, Inici i barra lateral v0.04.5

**Estat: proposta, pendent d'aprovació.** Aquesta carpeta és per compartir i comentar el disseny. No canvia cap codi del producte.

| Què | On |
|---|---|
| Disseny: pantalles, textos en anglès i regla d'activació | [DISSENY.md](DISSENY.md) |
| Especificació per al constructor | [ESPECIFICACIO.md](ESPECIFICACIO.md) |
| Tots els textos, en anglès, català i castellà | [MICROCOPY.md](MICROCOPY.md) |
| Prototip | `prototip/index.html` |
| Plantilles SEO, GEO i Google Ads | [plantilles/](plantilles/) |
| Captures | [captures/](captures/) |

**Per obrir el prototip:** baixa la carpeta `prototip/` sencera i obre `index.html` al navegador. No cal instal·lar res; només la lletra es baixa de Google Fonts. El reinici i la lectura de la IA són simulats, i les dades són inventades.

| Tria | Connecta | Comprova | Inici |
|---|---|---|---|
| ![Pas 1](captures/01-tria_en_1280.png) | ![Pas 2](captures/04-ia_en_1280.png) | ![Pas 3](captures/07-verd-seo_en_1280.png) | ![Inici](captures/08-home-seo_en_1280.png) |

## Verificació

| Comprovació | Estat | Com |
|---|---|---|
| Les 9 plantilles s'importen i s'activen | passed | binari v0.04.4 a Linux, amb IA simulades |
| Prototip en EN, CA i ES a 1280×593, 1366×641, 1093×500 i 390×780 | failed | Chromium; tot bé menys Configuració en castellà a 390 px, que sobresurt (ja passava a la v0.04.3) |
| Windows amb Claude Desktop i Grok Build reals | not_run | |
| `http_audit` contra un web real | not_run | |
| Menys de 2 minuts, cronometrat amb persones | not_run | |
