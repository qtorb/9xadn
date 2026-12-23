# B3 · Les pantalles de l'alta

23/12/2026 · branca `claude/b3-pantalles`. Encàrrec: doc 33, peça B3, i el repartiment del CTO del 23/12 («fes les pantalles de la B3 en fitxers propis i no toquis els textos de `xen.js`»). Pantalles i textos: lliurament 15 de Marca. Avís: lliurament 14.

## Què hi ha

Una pàgina a part, `web/xen/beta.html`, amb `beta.js`, `beta.css` i `qr.mjs`. No toca `index.html`, `xen.js` ni `xen.css`.

| Pantalla | Què fa |
|---|---|
| B1 | L'avís. No es demana res abans de llegir-lo |
| B2 | Correu, contrasenya i 18 anys |
| B3 | El codi del correu. Si la contrasenya és massa coneguda, es canvia aquí mateix |
| B4 (mòbil) | Enllaç `otpauth://` i «Copia la clau» |
| B5 (ordinador) | QR, fet al navegador, i «Copia la clau» |
| B6 | Els 10 codis: baixar-los o copiar-los. Després, l'app |
| B10 | No queden places |
| B12 | Les altes són aturades |

El pas 4 (triar repositoris, B7 a B9 de Marca) és la peça B4 del doc 33 i no és aquí.

**Res no es desa al navegador.** La contrasenya, la clau de l'app d'autenticació i els 10 codis viuen en variables de la pàgina. La contrasenya viatja una sola vegada, amb el codi del correu.

**El QR** el fa `qr.mjs`, sense cap dependència: l'adreça `otpauth://` porta la clau i no ha de sortir de la pàgina. Coincideix mòdul per mòdul amb la biblioteca `qrcode` de Python en 198 casos; 22 queden com a vectors a `qr_check.mjs`, que corre al CI.

El dibuix també és a `qr.mjs` (`qrSVG`), perquè es pugui cridar des de `xen.js` amb `import('./qr.mjs')`: el CTO el vol també a la pantalla R4.

**Al servidor**, un sol canvi: quan refusa una contrasenya, `xen-id` hi afegeix `tipus` (`curta`, `llarga`, `comuna` o `invalida`), perquè l'app pugui dir-ho en el seu idioma. `motiu` es queda com era.

## Cal abans d'obrir, i no és meu

1. **L'avís no està aprovat.** El lliurament 14 (PR 149) diu «Versió 0.2 · Sense publicar. Les dates marcades són una hipòtesi». La pantalla B1 l'ensenya tal com és, amb el 28/2, el 14/2 i el 30/3.
2. **La política de privacitat no té adreça.** B1 i B2 hi enllacen. Mentre l'adreça sigui buida, l'enllaç no surt.
3. **La beta al navegador.** B10 i B12 hi porten només si té adreça; ara no en té i el botó no surt. L'avís sí que hi enllaça (`9xadn.com/beta`), perquè és part del seu text.
4. **Qui serveix `/beta`.** Al servidor ho fa Caddy: és de la B9. Cal servir `beta.html` a `/beta`, i `qr.mjs` i `beta.js` com a `text/javascript`.

## Decisions preses, pendents d'Albert

- **BUILDER391.** La versió de l'avís que s'anota amb cada compte és «0.2», la del lliurament 14.
- **BUILDER392.** Les adreces de fora de l'app són en un sol lloc, a dalt de `beta.js`. «Ara no» porta a `9xadn.com/ca/`, `/es/` o `/en/`; la llista d'espera, a les adreces que dona Marca. Política i beta al navegador, buides.
- **BUILDER393.** A l'ordinador (B5) també hi ha «Copia la clau», que Marca només posa a B4: qui té l'app d'autenticació al mateix ordinador no pot escanejar res.
- **BUILDER394.** Mòbil o ordinador es decideix pel que el navegador diu que és, no per si la pantalla és tàctil.
- **BUILDER395.** La clau no es veu a la pantalla. Només surt escrita si «Copia la clau» no pot copiar.
- **BUILDER396.** El fitxer dels codis es diu `9xadn-codis.txt`.
- **BUILDER397.** Després dels codis es va a l'app, que avui encara no demana els repositoris: ho farà la B4.
- **BUILDER398.** El camp per canviar la contrasenya a B3 porta l'etiqueta «Contrasenya» en els tres idiomes. Marca hi posa «Tria una altra contrasenya», però només en català.
- **BUILDER399.** El servidor mira la contrasenya abans que el codi. Amb una contrasenya massa coneguda i un codi equivocat, la pantalla diu «El codi encara val», i després, que el codi no coincideix.

## Textos que falten (per a Marca)

- **S21.** La revisió independent demana a la pantalla del codi: «Si no arriba en uns minuts, torna-ho a provar demà». El lliurament 15 té «No arriba? Mira el correu brossa.» i «Com a màxim enviem 3 correus al dia a cada adreça.», que hi són totes dues, però no aquesta.
- «Tria una altra contrasenya» en castellà i anglès.
- Una espera llarga: amb el límit de 3 comptes per xarxa i dia (PR 201), «Torna-ho a provar d'aquí a N minuts» pot dir 1.440 minuts.
- Cap text diu què passa en tocar «Envia'n un altre» quan tot va bé: avui el camp es buida i prou.
