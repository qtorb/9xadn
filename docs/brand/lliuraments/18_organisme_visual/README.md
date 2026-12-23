# L'organisme, dibuixat amb el seu registre

Esbós per a Marca, 23/12/2026. **Proposta, sense aprovar.** Obre `index.html` (`?v=res` sense troballa, `?t=nit` en fosc). El dibuix és `web/xen/organisme.js` i `organisme.css`, sense connectar encara a l'app.

| Es veu | És |
|---|---|
| El cos | Els nou trets de l'organisme, un lòbul cadascun. Sempre el mateix, i diferent del dels altres |
| Un sector | Un projecte |
| Un filament | Un commit dels últims 7 dies; com més recent, més llarg |
| Una perla | Un workflow del CI que passa |
| L'antena ambre | Una troballa que espera resposta. Apunta a la pregunta |

El moviment és un de sol: el dibuix creix en obrir la pantalla. Amb «reduir moviment» surt quiet.

Límit: el motor llegeix fins a 30 commits per projecte. En un projecte molt actiu, els dies anteriors no es dibuixen perquè no se saben; la descripció del dibuix diu «o més».

## Regles que fan plana l'app d'ara

- **MARCA32**, «el Xen es representa amb el seu registre, mai amb una figura». S'ha aplicat com «cap imatge». Aquí la figura és el registre: cal que l'Albert accepti aquesta lectura.
- El turquesa reservat per a icones i troballes deixa l'app blanca, mentre que 9xadn.com és turquesa de vora a vora.
- L'app no carrega Inter Tight: la política de seguretat no permet fonts. Cal `font-src 'self'` al Caddyfile i servir el fitxer, i això és del CTO.
- Títols de 24 px i columna de 520 px també a l'ordinador.
