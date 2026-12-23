# 34 · Encàrrec BN: beta al navegador (avui, Dc 23/12/2026)

Encàrrec d'Albert del 23/12, 08:15 UTC, punt A: «AVUI, objectiu 20:00: beta pública al navegador, a 9xadn.com/beta. Sense compte ni servidor.» Passa davant de tot. El punt C (alta amb compte, doc 33) espera que aquesta PR sigui oberta.

**Què és.** Una persona escriu un repo públic de GitHub. El seu organisme es crea al navegador, fa un cicle `llista` allà mateix i diu què ha mirat, què ha trobat i què proposa. No hi ha cap servidor nostre pel mig.

**Hores (Madrid).** PR oberta en esborrany, amb un cicle que funciona de punta a punta: 13:00. PR a punt per revisar, CI verd: 16:00. Revisió del CTO, etiqueta i fusió: 17:30. Publicada i provada: 18:30. Marge fins a les 20:00.

## 1. Peces

| Peça | On | Què fa |
|---|---|---|
| Programa | `cmd/xen-beta` (`//go:build js && wasm`) | Uneix `adapter/github`, `app`, `projectes`, `detect` i `vista`. Exporta poques funcions a JS i torna JSON |
| Transport | dins de `cmd/xen-beta` | §2 |
| Registre | adaptador de `app.JournalV2` sobre IndexedDB | §3 |
| Pàgina | `web/beta/` (`index.html`, `beta.css`, `beta.js`) | Parteix de `web/xen` i d'`estil.css` de 9xadn.com |
| Construcció | `web/beta/build.sh` | Deixa a `dist/beta/` tot el que es publica, i res més |

`dist/beta/` no es desa al repo. El CTO el construeix des del commit fusionat i el puja a `qtorb/9xadn-web`, carpeta `beta/` (GitHub Pages). La compilació ha de ser reproduïble: `-trimpath -buildvcs=false -ldflags "-s -w"`.

## 2. Xarxa

El codi del client (`adapter/github`) no canvia de regles: només GET, només `https://api.github.com`, només les rutes de la llista i només el repo escrit. El transport del navegador, passat per `Options.Transport`:

1. **Envia només `Accept`.** Treu `User-Agent`, `X-GitHub-Api-Version` i `If-None-Match`. Així cada petició és «simple» per a CORS: no hi ha petició prèvia `OPTIONS`, ni risc que un navegador la refusi.
2. **Posa `js.fetch:credentials: omit` i `js.fetch:redirect: manual`.** Al navegador, `CheckRedirect` no s'aplica: `fetch` seguiria la redirecció tot sol. Amb `manual`, un repo que ha canviat de nom torna amb estat 0 i es pot dir a la persona.
3. **No demana mai `/dependabot/alerts`.** Sense permís, GitHub respon 403. Un embolcall de `font.Font` torna un error nou, `font.ErrNoPermission`, sense sortir a la xarxa. `failureCode` el tradueix a `sense_permis`. El registre diu la veritat (no s'ha llegit) i la pantalla ho explica com un límit, no com un error. El punt C farà servir el mateix codi.
4. **Un cicle a mitges no es desa.** `CicleProjectes` anota cada lectura fallida i gasta el dia. Si alguna lectura falla per límit de peticions, per xarxa o per temps, `AppendV2` ho refusa i el dia queda lliure per tornar-ho a provar. Sí que es desen `sense_permis` i les respostes pròpies del repo (per exemple, 409 si és buit).
5. **Primer es comprova el repo.** Una sola petició a `/repos/{o}/{r}` abans de crear res. 404: «No el trobem. O no existeix o és privat; aquí només podem mirar repos públics.» Límit: digues a quina hora local es pot tornar a provar, amb `X-RateLimit-Reset`.

La persona pot escriure `owner/repo` o enganxar l'adreça de github.com. Es valida abans de cap petició.

## 3. Registre al navegador

- IndexedDB, un sol organisme i un sol repo. Capçalera, esdeveniments i nodes en una sola transacció.
- `AppendV2` compara la versió esperada dins de la mateixa transacció: dues pestanyes no es trepitgen.
- En obrir: `projectes.Validate` i `VerificarV2`. Si no passa, no s'inventa res: ho diu i ofereix esborrar-ho.
- **Quan torna.** Si és un altre dia UTC, fa el cicle d'avui en obrir la pàgina. Si és el mateix dia, ensenya el que ja va fer i diu que el proper cicle és demà. Els dies anteriors queden a sota, plegats: una proposta ja feta no es repeteix cada dia i no s'ha de perdre de vista.
- **«Esborra-ho tot»**, amb confirmació a la mateixa pàgina (no `confirm()`): esborra la base sencera i torna a l'inici. Canviar de repo és esborrar i començar.
- Si IndexedDB no està disponible (finestra privada en alguns navegadors), el cicle es fa igualment i la pàgina diu que no el podrà recordar.

## 4. Què es veu

Text cert, sempre visible a dalt:

- ca: «Beta. Funciona al teu navegador: el teu registre no ens arriba. Encara no treballa sol cada dia.»
- es: «Beta. Funciona en tu navegador: tu registro no nos llega. Todavía no trabaja solo cada día.»
- en: «Beta. It runs in your browser: your log never reaches us. It does not work on its own every day yet.»

Després del cicle, en aquest ordre:

1. **Què proposa**: fins a tres propostes, amb títol, per què, enllaços a la prova i un botó per copiar el text preparat.
2. **Què ha mirat**: sempre, i sobretot si no hi ha res a proposar. Recomptes, i a sota la llista d'issues, PR, execucions i commits llegits, amb número, títol i enllaç (30 com a màxim, la resta plegada).
3. **Què no pot mirar**: «Les alertes de dependències només les pot veure qui té permís al repo. Sense compte, l'organisme no les mira.» A part, i només si n'hi ha, les lectures que han fallat.

Límits de la primera versió: **sense enllaç a `issues/new`** i sense la línia `xen-proposta`. Qualsevol pot escriure el repo d'un altre, i un botó que obre issues ja escrits seria una eina de brossa contra tercers. Tampoc hi ha respostes sí / ara no / soroll.

Privacitat, a la pàgina: «El teu navegador demana les dades directament a GitHub, que veu la teva adreça IP i el repo que mires. GitHub també allotja aquesta pàgina. El registre es queda en aquest navegador, si el navegador no l'esborra, i no ens arriba. El pots esborrar quan vulguis amb el botó.»

Idiomes: ca i en obligatoris, es si hi cap. Els textos de `vista` són només en català: per a la beta, els textos surten del detector i dels camps, a la peça nova, i `vista` no canvia per a l'app. **La paraula «Xen» no surt enlloc visible** (pàgina, títol, text copiat, errors): «organisme», «organismo», «organism».

Mòbil primer, 360 px d'ample sense desplaçament lateral. Mentre baixa el programa i mentre llegeix, diu què fa.

## 5. Seguretat

Tot el que ve de GitHub és text no fiable: títols, noms de workflow, camins de fitxer, branca i nom del repo.

1. Cap `innerHTML`, `insertAdjacentHTML`, `document.write` ni `eval`: `textContent` i `createElement`. Una prova ho comprova al codi font.
2. Els títols van dins de `<bdi>`, tallats a 200 caràcters i sense caràcters de control ni de direcció (U+202A–202E, U+2066–2069).
3. Els enllaços els construeix el programa amb `https://github.com/` + repo validat + número o SHA. Mai una URL que vingui de la resposta. `rel="noopener noreferrer"`.
4. CSP a la pàgina, en `<meta>` abans de cap altre recurs, perquè GitHub Pages no deixa posar capçaleres:

   `default-src 'none'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self'; font-src 'self'; img-src 'self'; connect-src 'self' https://api.github.com; base-uri 'none'; form-action 'none'; require-trusted-types-for 'script'; trusted-types 'none'`

   Cap script ni estil en línia. Cap recurs de tercers.
5. `<meta name="referrer" content="no-referrer">`. El repo escrit no va mai a l'adreça de la pàgina.
6. Cap telemetria ni cap altra crida.
7. `cmd/xen-beta/` i `web/beta/` entren a la llista de camins sensibles.

## 6. Llicències

El programa publicat porta codi de tercers. `llicencies.txt` al costat, amb l'avís de Go (BSD-3) i el de cada mòdul que hi entri, i un enllaç petit al peu. No es toca la capçalera de `wasm_exec.js`. Del codi nostre, només «© 2026 Albert Garcia Pujadas»: ni «codi obert» ni AGPL. El repo continua privat.

## 7. Proves

Al CI, amb Chromium i GitHub simulat (interceptant `api.github.com`):

| | Prova |
|---|---|
| N1 | Cicle sencer amb propostes: surten les propostes, el que ha mirat i el que no pot mirar |
| N2 | Cicle sense res a dir: ensenya el que ha mirat |
| N3 | Títols, workflow, camí i branca hostils (`<img onerror>`, `</script>`, `javascript:`, U+202E): res s'executa, cap element nou, cap petició fora |
| N4 | Totes les peticions del cicle: només GET a `api.github.com`, cap `OPTIONS`, cap `/dependabot/`, cap capçalera pròpia. N'hi ha 13 com a màxim |
| N5 | 404, límit de peticions, xarxa caiguda a mig cicle i repo que ha canviat de nom: missatge clar, i el dia no queda gastat |
| N6 | Recarregar el mateix dia no fa cap petició. L'endemà fa el cicle 2 i `VerificarV2` passa |
| N7 | Dues pestanyes alhora: un sol cicle desat |
| N8 | «Esborra-ho tot»: no queda cap base ni cap clau |
| N9 | Cap violació de CSP a la consola. La paraula «Xen» no surt al text visible en cap idioma |
| N10 | Pes de la primera càrrega (comprimida), escrit a la verificació. Si passa de 5 MB, avisa abans de seguir |

A part, un pas que no bloqueja: la mateixa pàgina contra el GitHub de veritat, amb un repo públic, des d'un runner. Des del contenidor no es pot fer, perquè el proxy no deixa passar `api.github.com` sense compte. Firefox i WebKit, si el temps ho permet, amb N1 i N3.

## 8. Si no hi cap tot

S'ajorna en aquest ordre: castellà, dies anteriors plegats, llista detallada del que ha mirat (els recomptes es queden). No s'ajorna res dels §2, §5 i §6, ni l'esborrat.

Les decisions del Builder van a `docs/builder/` i la verificació a `docs/verificacio/2026-12-23_beta-navegador.md`.

## 9. Sonda del CTO (23/12, 08:20 UTC)

`cmd/probe`, a la branca `claude/beta-sonda` (per mirar, no per fusionar): `adapter/github` + `app.CicleProjectes` + `VerificarV2` + `vista.Build` a Chromium 159, amb la CSP del §5 i GitHub simulat. Resultat: cicle sencer en 76 ms, una proposta, verificació correcta i cap `OPTIONS`. El WASM pesa 13,2 MB, 3,4 MB amb gzip.

- El transport del §2 (només `Accept`, `redirect: manual`, `credentials: omit`) funciona amb `http.DefaultTransport.RoundTrip`.
- La CSP avisa un cop, «This document requires 'TrustedScript' assignment»: era l'eina de prova, que avaluava una cadena. El programa no en necessita cap.
- No s'ha provat contra el GitHub de veritat, ni amb IndexedDB, ni a Safari o Firefox.
