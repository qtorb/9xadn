# 12 · v0.1 sobre els projectes · lliurament del Builder (encàrrecs E11–E23)

20/12/2026 · Builder (Claude). L'encàrrec és el [doc 25 v2](../tech/25_pla_v0.1_provadors.md) (PR 74) §2 i §4, amb el calendari agressiu.

**Respostes d'Albert al Builder (20/12/2026), amb les quals es comença** (AGENTS.md: cal un abast escrit):
- CTO50, CTO51, CTO52, CTO53, CTO54 i CTO64: «Sí, CTO50–54 i CTO64». **No consten com a aprovades** fins que siguin al [registre de decisions](../brand/03_Registre_decisions.md), que és on es registren (petició del CTO, 20/12/2026). Aquest document només anota la resposta.
- L'E11 es fa ara, amb les recomanacions del CTO per a la CTO32: «Fes-la ara».

Les decisions del Builder comencen a la BUILDER130. Són d'Albert, i fusionar una PR no les aprova.

## E12 · Fora naixements i rituals (CTO64)

**Què fa:**
- `xen-run neix` passa a ser `xen-run crea`, amb les mateixes opcions i les mateixes garanties (CTO39). `neix` funciona fins al F1, però no surt a l'ajuda.
- Cap sortida de les ordres parla de néixer, de rituals ni de mascotes. El camp `Birth` del diari, que està congelat, es manté tal com és, però ja no es mostra.
- Al runbook, el pas 6 fa servir `crea`.

**Decisions:**

| Decisió | Què | Per què |
|---|---|---|
| BUILDER130 | `neix` és un àlies ocult de `crea` fins al F1: no surt a l'ajuda i fa exactament el mateix | Doc 25 §4, E12 |
| BUILDER131 | `show` i `show --experiencia` ja no mostren `Birth`. El diari el continua portant, amb els valors `laboratori` i `life` | CTO64: el camp es manté perquè no es mostra enlloc |
| BUILDER132 | `crea` mostra `ADN a l'atzar: a b c … · dia N`. La carpeta temporal de creació passa de `.neix` a `.crea`, i el missatge d'`exists` també en parla | Són textos i noms que veu la persona. Com que encara no hi ha cap Xen real, canviar el nom de la carpeta no deixa cap `.neix` antic |
| BUILDER133 | Els noms interns (`app.Neixer`, `files.Journal.Neix`, `explore.BirthLab`) no canvien | No es mostren enlloc, i canviar-los no aporta res a la persona |

**Proves:** `TestCrea` crea un Xen amb `crea` i un altre amb `neix` i comprova que l'ID i l'ADN són diferents. També comprova que ni la sortida de `crea`, ni `show`, ni `show --experiencia`, ni l'ajuda contenen «naix», «néix», «neix», «nascut», «ritual», «mascota» ni «laboratori». La resta de proves de la CTO39 continuen passant amb `crea`.

## E13 · Port `Font` i adaptador `github` (CTO51)

**Què fa:**
- **Port `font`**, un paquet nou i pur com `explore`: sense xarxa, fitxers, rellotge ni atzar. Una lectura és un `Request` (camí i consulta, mai una URL). Un `Response` porta el cos JSON, l'`ETag`, si l'ha servit la memòria cau (`NotModified`) i si hi ha una pàgina més (`More`). `font.All` llegeix totes les pàgines d'una llista, fins a un màxim.
- **Gravació i reproducció:** `font.Recorder` serveix el que té gravat i, si té font, demana la resta i ho desa. El format és `Recording` v1, i la lectura és estricta.
- **`adapter/github`**, `font.Font` sobre l'API REST de GitHub, en només lectura:
  - Només `GET` i només a `https://api.github.com`. El transport rebutja qualsevol altre mètode, host, esquema, port o usuari abans de connectar-se, i no segueix cap redirecció.
  - Només les rutes de `List` (commits, check-runs, issues i comentaris, PR i fitxers d'una PR, execucions i jobs d'Actions, alertes de Dependabot, metadades), només per als repos d'`Options.Repos` i només els paràmetres de `Params`, amb valors curts i sense caràcters especials.
  - Límit de 8 MiB per resposta. `ETag` amb `If-None-Match`: un 304 serveix la còpia que ja tenia. Si GitHub demana esperar (429, o 403 amb `X-RateLimit-Remaining: 0`), no envia res fins a l'hora que indica.
  - El token es llegeix d'una credencial de `systemd` (`$CREDENTIALS_DIRECTORY/<nom>`) i no surt mai en cap error, registre, text del client ni gravació.

**Decisions:**

| Decisió | Què | Per què |
|---|---|---|
| BUILDER134 | El port és un paquet a part, `font`, pur com `explore`. La prova d'arquitectura hi aplica les mateixes regles, i els adaptadors poden importar `font` a més d'`explore` | Doc 25 §2: el port `Font` és diferent del `Graph`. El graf de projectes (E14) en farà la traducció |
| BUILDER135 | Hi ha una llista blanca de rutes, una de repos per client i una de paràmetres. No s'hi pot llegir el codi (`contents`), ni els secrets, els *webhooks* o les dades de l'usuari. Un repo de fora de la llista es rebutja encara que el token hi pugui arribar | La CTO51 limita el token als repos que es llisten. Aquesta és una segona tanca, al codi. El codi sencer no cal per als detectors i no ha d'anar mai al model (R4) |
| BUILDER136 | No es segueix cap redirecció, tampoc dins d'`api.github.com` | GitHub redirigeix un repo reanomenat a `/repositories/<id>`, que no és a la llista. És millor un error visible que obrir-hi una excepció |
| BUILDER137 | Les pàgines es demanen com `page=N`. De la capçalera `Link` només es mira si hi ha `rel="next"`, i la seva URL no es fa servir mai | Una URL que ve de la resposta no pot portar el client enlloc |
| BUILDER138 | La memòria cau d'`ETag` és dins del client, en memòria. Fer-la durar d'un dia a l'altre és cosa del `xen-motor` (E15), que és un servei que no s'atura | Així no es desa res a disc en aquest encàrrec |
| BUILDER139 | El token es llegeix de la primera línia de la credencial, sense espais. Es rebutja si té caràcters de control, espais o més de 255 caràcters. Els errors de transport es tornen un text genèric, sense URL ni capçaleres. Sense token, el client només llegeix repos públics, per al banc i les proves | La CTO51 i el R3. Un token enganxat amb un salt de línia s'ha de rebutjar de seguida, no quan falli una petició |
| BUILDER140 | Si GitHub demana esperar, el client no envia res fins a `Retry-After`, o fins a `X-RateLimit-Reset`, o, si no hi ha cap de les dues, durant un minut | És el que demana GitHub. Amb un cicle al dia i `ETag`, és difícil que passi (R8) |
| BUILDER141 | Una gravació també desa els errors de la font, pel seu text. Una interrupció no es desa. Una gravació d'una font real conté dades de la persona: es queda amb el Xen i no va mai a Git. A Git només hi van gravacions sintètiques, amb `Synthetic: true` | Reproduir ha de tornar el mateix que la font, també quan falla. Cap dada privada a Git (AGENTS.md) |
| BUILDER142 | Capçaleres: `User-Agent: 9xADN-Xen/0.1 (https://qtorb.com)`, `Accept: application/vnd.github+json` i `X-GitHub-Api-Version: 2022-11-28` | GitHub demana un `User-Agent`. Fixar la versió fa que la resposta no canviï sense avís |

**Pendent d'altres rols:** el CTO ha d'ampliar el model d'amenaces (doc 21 §2) amb les credencials de lectura (R3) i la injecció d'instruccions (R2). La prova amb issues trampa entra amb el model (E16), que és qui llegeix el text.
