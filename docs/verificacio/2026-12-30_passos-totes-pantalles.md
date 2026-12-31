# Passos a totes les pantalles del panell

- Branca: `cursor/passos-totes-pantalles-1b67` (base `cursor/integracio-v0067`)
- Abast: disseny de passos a totes les pantalles de `cmd/xen-node/panell/nou` per a v0.06.7, més els arranjaments visuals i la revisió de seguretat de `2b2ebf1`. Sense fusió, sense etiqueta, sense text de la web pública.

| Prova | Estat | Notes |
|---|---|---|
| `go vet ./...` | passed | local, Linux |
| `go test -race ./cmd/xen-node` | passed | local, 81 s |
| `CGO_ENABLED=0` windows/amd64 build i `go test -c` | passed | local; el diàleg natiu de desinstal·lació no s’ha obert en aquest Linux |
| `CGO_ENABLED=0` darwin/amd64, darwin/arm64, linux/amd64, linux/arm64 | passed | local |
| Playwright `e2e_passos.py` 50 pantalles, 390/768/1280, una sola tira i cap etiqueta de pas tallada | passed | `tot bé 50`; la 36 és el diàleg natiu de Windows i no es captura aquí |
| Playwright `e2e_avis.py` | passed | `tot bé`; la finestra pròpia diu «Tanca» i el text no conté «pestanya» |
| Playwright `e2e_v0050.py` | passed | `Tot be` |
| Playwright `e2e_v0051.py` | passed | `Tot be` |
| Playwright `e2e_v0052.py` | passed | `Tot be`; el botó principal d’Inici connecta o copia la pregunta |
| Playwright `e2e_v0061.py` | passed | `Tot be` |
| Playwright `e2e_v0062.py` | passed | `Tot be` |
| Playwright `e2e_v0064.py` | passed | `tot ok` |
| Playwright `e2e_v0065.py` | passed | `tot ok` |
| Playwright `e2e_v0066.py` | passed | `tot ok` |
| Playwright `e2e_execucio.py` | passed | `Tot be` |
| Playwright `e2e_seguretat_panell.py` | passed | `tot bé`; 1280 i 390; conseqüències de la proposta i esborrany en crear un Workspace |
| Darrer pas: conseqüències, esborrany i dominis | passed | el diàleg diu què fan Aprova i Rebutja; crear un Workspace pregunta abans; Settings ja no mostra `audit.test`, l’exportació de l’organisme sí |
| Textos del paquet Linux | not_run | aquest repositori no conté la descripció del `.deb` ni el `Comment` del `.desktop` |
| Mateixa prova de seguretat contra el binari de `2b2ebf1` | failed | en obrir la proposta el focus era `aprova` i Enter la va aprovar; en esborrar una nota l’avís de proposta pendent va desaparèixer; canviar d’organisme no va obrir el diàleg de l’esborrany |
| Captures CA 390 i 1280 de les pantalles del panell | passed | 49 pantalles del navegador; la 36 no té captura de navegador |
| Diàlegs 19, 42 i 47 | passed | «Tanca» tanca el diàleg i es mostra també al navegador |
| Pantalla 09 al navegador | passed | sense botó «Tanca»; el text diu que es pot tancar la pestanya |
| `revisio-seguretat` | blocked | cal l’etiqueta `seguretat-revisada`; aquesta PR no la posa |

## Arranjaments visuals

1. 37, 48 i 49: una sola tira de passos; Continua/Salta o Ves a Inici / Comprova el Wi-Fi són al bloc superior.
2. 11: un títol, el contingut proposat, «Encara no ha canviat res.», «Ara et toca: aprova o rebutja.», les frases del que fan Aprova i Rebutja, els botons, la petició sencera, reconsiderar i com sortir. No hi ha el títol «Veure detall».
3. Els blocs del diàleg queden separats.
4. L’ajuda 42 mostra els passos numerats.
5. Al telèfon, el pas actual és turquesa clar.
6. Al telèfon, els passos comencen sota Menú; a la 33 ja no hi ha el buit.
7. Els títols enfocats no mostren contorn; el focus programàtic es manté.
8. A 01 i 02 d’escriptori, el bloc d’acció i la carta d’informació tenen la mateixa amplada i no es repeteix el logotip.
9. A 390, 31 i 34 obren el menú i el selector; 28, 29, 30, 40 i 41 mostren la secció oberta.
10. Els títols de formulari són negreta.

## Seguretat

- H1: en obrir la proposta, el focus és el títol. Enter, Espai i Enter mantingut no l’aproven. Un clic, o Tab fins a Aprova i Enter, sí. Cap diàleg obre el focus en un botó que canvia l’estat.
- L1: esborrar una nota mostra Desfés i deixa visible l’avís de proposta pendent amb «Revisa la petició».
- L2: «Desa la carpeta» amb el camp buit no desa, enfoca el camp i mostra l’error en català, anglès i castellà.
- L3: canviar d’organisme o de Workspace amb un esborrany pregunta; «Segueix editant» conserva el text. Descartar no el desa a l’altre organisme.
- L4: `e2e_v0052.py` comprova el botó principal d’Inici. `e2e_avis.py` torna a comprovar que el text de la finestra no diu «pestanya».

## Diferències que queden respecte dels dibuixos

- En aquest Linux les captures de la guia mostren 4 passos. Els dibuixos en mostren 5, amb Instal·la.
- La capçalera de la guia encara mostra «Salta»; els dibuixos de 37, 48 i 49 no el mostren.
- A 1280, «Tria què farà l’organisme» es parteix en dues línies.
- La 11 mostra el text proposat sota «Ara» i el camp de reconsiderar obert. El dibuix no mostra aquest text ni el camp obert; el text segueix l’ordre escrit.
- La 33 a 390 ja no té el buit, però la capçalera diu «Inici · Claude».
- A 390, 31 i 34 el selector és dins del menú obert i el botó diu «Amaga el menú». El dibuix mostra el selector flotant amb el botó «Menú».
- A 390, 28, 29, 30, 40 i 41 la captura de pàgina sencera també inclou les cartes d’Ajustos de sobre.
- La 49 mostra `elteudomini.com` ja escrit i encara no el resultat de la comprovació.
- La 32 de la captura és a Inici amb el nom buit; el dibuix és a Memòria amb «Masia».
- La 20 d’aquesta captura no tenia proposta pendent. La prova de seguretat comprova que, amb proposta pendent, l’avís i «Revisa la petició» es queden visibles juntament amb Desfés.
