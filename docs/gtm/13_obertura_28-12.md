# GTM · 13 · Obrir la beta

> **ATURAT el 23/12 a les 11:19 (GTM23).** L'Albert: «olvida Linkedin y X. No hay comunicación pública hasta que no testee bien la beta». Fins que ell digui que ja l'ha provada bé:
>
> - No es publica res a LinkedIn, X, Hacker News ni comunitats, i no s'envia el correu a la llista d'espera.
> - El resultat de la prova del model no surt a Signals el 26/12.
> - **Totes les dates d'aquest document queden anul·lades.** Els textos es guarden com a esborranys i s'han de tornar a comprovar abans de fer-los servir.
>
> **La web sí que continua anunciant la beta al navegador com a oberta.** Ho ha decidit l'Albert el mateix dia. Es genera amb `FASE=abans`. La [PR 4 de 9xadn-web](https://github.com/qtorb/9xadn-web/pull/4) en va treure la promesa del 26/12 i és publicada des del 23/12 a les 12:04. `FASE=proves`, que no l'anuncia, queda guardada per si cal.
>
> Si algun dia es fa servir `FASE=proves`, s'ha d'afegir `<meta name="robots" content="noindex">` al `<head>` de `beta/index.html` de 9xadn-web, que no surt del generador, i treure-ho quan obri. `robots.txt` no ha de bloquejar `/beta/`: si ho fes, els cercadors no veurien l'ordre.

23/12/2026, segona versió · Claude (fil de l'Advisor) per a l'Albert, el GTM i el CTO · Estat: **per revisar**. No s'ha enviat ni programat res.

L'Albert ha avançat l'obertura: «la apertura es para hoy, no el 28!» i, preguntat si també l'alta amb compte, «todo hoy, a saco!» (GTM21). El nom del fitxer porta la data antiga perquè ja hi ha enllaços que hi apunten.

Hi ha dues obertures, i cada una té els seus textos:

| | Estat el 23/12, 11:00 (Barcelona) | Textos |
|---|---|---|
| **A · Beta al navegador**, sense compte | **Oberta.** `9xadn.com/beta` respon 200 | §1: poden sortir avui |
| **B · Alta amb compte** | **Tancada.** `app.9xadn.com/beta` respon 404 | §3: només quan una persona de fora hi hagi pogut entrar |

**La regla no canvia:** res no diu que l'alta és oberta fins que ho sigui. Tampoc no se'n promet cap dia.

## 1. Anunci de la beta al navegador (aturat)

| # | Pas | Qui |
|---|---|---|
| 1 | Provar `9xadn.com/beta` en un telèfon real. No s'ha fet | Albert |
| 2 | Web: «Beta oberta des del 23 de desembre», sense la data del 28 | **Fet** el 23/12 a les 11:07 ([PR 3](https://github.com/qtorb/9xadn-web/pull/3)) |
| 3 | LinkedIn i X, amb els textos d'aquí sota | Albert |

**No enviaria avui el correu a la llista d'espera.** La política només en permet un, i tanca la llista. Val més guardar-lo per a l'alta amb compte.

Els textos són esborranys: l'Albert els reescriu i els publica. Cap serveix per a Hacker News, que no admet textos generats.

### LinkedIn

**Castellano**
> Hoy abro la beta de 9xADN.
>
> Le das un repositorio público de GitHub y tu organismo lo mira en tu navegador. Si encuentra una PR parada, un CI que falla o un issue que habla de un archivo que ha cambiado después, te lo dice con el enlace para comprobarlo. Si no hay nada, también te lo dice.
>
> Solo lee, y decide con reglas, sin ningún modelo de IA. No hace falta cuenta, y el registro se queda en tu navegador.
>
> Dos límites: GitHub solo deja hacer unas 60 consultas por hora sin cuenta, así que en una hora da para pocos repositorios. Y todavía no trabaja solo cada día. Eso llegará con la beta con cuenta, que estamos terminando.
>
> Pruébala y dime en qué falla: https://9xadn.com/es/

**Català**
> Avui obro la beta de 9xADN.
>
> Li dones un repositori públic de GitHub i el teu organisme el mira al teu navegador. Si troba una PR encallada, un CI que falla o un issue que parla d'un fitxer que ha canviat després, t'ho diu amb l'enllaç per comprovar-ho. Si no hi ha res, també t'ho diu.
>
> Només llegeix, i decideix amb regles, sense cap model d'IA. No cal compte, i el registre es queda al teu navegador.
>
> Dos límits: GitHub només deixa fer unes 60 consultes per hora sense compte, i per això en una hora dona per a pocs repositoris. I encara no treballa sol cada dia. Això arribarà amb la beta amb compte, que estem acabant.
>
> Prova-la i digue'm en què falla: https://9xadn.com/ca/

**English**
> Today I'm opening the 9xADN beta.
>
> Give it a public GitHub repository and your organism looks at it in your browser. If it finds a stuck PR, failing CI or an issue that mentions a file that has changed since, it tells you, with the link to check it. If there's nothing, it says so.
>
> It only reads, and it decides with rules, not an AI model. No account needed, and the log stays in your browser.
>
> Two limits: without an account, GitHub only allows about 60 requests an hour, so an hour covers just a few repositories. And it doesn't work on its own every day yet. That comes with the beta with an account, which we're finishing.
>
> Try it and tell me where it breaks: https://9xadn.com/en/

### X

**Castellano**
> Hoy abro la beta de 9xADN. Le das un repo público de GitHub, lo mira en tu navegador y te avisa si hay una PR parada o un CI que falla, con el enlace. Solo lee, sin modelo de IA y sin cuenta. Todavía no trabaja solo cada día. Dime en qué falla: https://9xadn.com/es/

**Català**
> Avui obro la beta de 9xADN. Li dones un repo públic de GitHub, el mira al teu navegador i t'avisa d'una PR encallada o un CI que falla, amb l'enllaç. Només llegeix, sense model d'IA i sense compte. Encara no treballa sol cada dia. Digue'm en què falla: https://9xadn.com/ca/

**English**
> Today I'm opening the 9xADN beta. Give it a public GitHub repo: it checks it in your browser and flags a stuck PR or failing CI, with the link. Read-only, no AI model, no account. It doesn't work on its own every day yet. Tell me where it breaks: https://9xadn.com/en/

## 2. Què falta per obrir l'alta amb compte

Llegit a `main` (`dcd5966`), les PR obertes i la [revisió de seguretat](https://github.com/qtorb/9xadn/issues/167) el 23/12 cap a les 11:00. La llista és la del [doc 33](../tech/33_encarrec_beta.md).

| Peça | Estat |
|---|---|
| B2 · Molts comptes i les troballes altes de la revisió | Fusionada, amb la PR 189. La segona passada no va trobar cap alta nova |
| B5 · Baixar-se l'organisme | Fusionada (PR 188 i 190) |
| B1 · Un motor per compte | A mitges. El motor hi és; les plantilles del servidor són a la [PR 169](https://github.com/qtorb/9xadn/pull/169), oberta |
| B3 · La pantalla d'alta, amb codi per correu | No és a `main` ni en cap PR oberta. Només hi ha el disseny ([PR 158](https://github.com/qtorb/9xadn/pull/158)) |
| B4 · Triar repositoris i posar en marxa l'organisme | No és a `main` ni en cap PR oberta |
| B6 · Esborrar compte i organisme | No és a `main` ni en cap PR oberta |
| B7 · Pantalles de contrasenya i recuperació | El servidor ja té les rutes. No he comprovat les pantalles |
| B9 · Desplegament i assaig amb un compte nou | No és a `main` |
| Correu real, revisió final de seguretat | Per fer |
| Avaluació d'impacte ([doc 35 §4](../tech/35_avaluacio_impacte_beta.md#4-abans-de-signar)) i política ([PR 149](https://github.com/qtorb/9xadn/pull/149)) | Falten la signatura i les dades de l'Albert |

B8, l'avís quan s'obre un registre, no impedeix obrir.

## 3. El dia que l'alta funcioni (aturat)

Els textos ja estan fets. Diuen que l'organisme es pot baixar i esborrar: si s'obrís sense B6, s'haurien de canviar abans.

| # | Pas | Qui |
|---|---|---|
| 1 | Assaig sencer amb un compte nou, i s'obren les altes | CTO |
| 2 | Es publica la web de la fase `oberta` i es comprova el botó en els tres idiomes | Claude, amb l'OK de l'Albert |
| 3 | Una persona de fora s'apunta des de la portada i arriba a triar un repositori | Albert |
| 4 | Correu «ja pots entrar» a la llista (§3.2) | Albert |
| 5 | LinkedIn i X (§3.1) | Albert |

Abans cal: la portada ([PR 166](https://github.com/qtorb/9xadn/pull/166)) i la política (PR 149) a `main`, i el grup nou de MailerLite (§3.3). Per obrir el 24/12 a la tarda, tot això ha de ser a punt el 24/12 al migdia.

```sh
FASE=oberta OBERTURA=AAAA-MM-DD PROVA1=1 ML_GRUP_PLACES=… ML_ACTION_CA=… ML_ACTION_ES=… ML_ACTION_EN=… \
  python3 docs/gtm/02_web/generar.py docs/gtm/02_web/site
```

S'atura si falta la data, la portada, la política o el grup nou. `PROVA1=1`, només si el resultat ja és a Signals. Amb les 50 places ocupades, `PLENES=1`. Per mirar-la abans, `ESBORRANY=1`.

**Una contradicció per resoldre abans.** La GTM18 diu que es compten tres xifres de tothom i que l'avís ho diu. La política de la PR 149 diu que l'app no mesura l'ús. Recomano obrir comptant només les altes, que ja són a la base de comptes.

### 3.1 LinkedIn i X

**Prohibit abans d'obrir:** «els mira cada dia» només és cert amb el compte.

Per a X, només el primer paràgraf i l'enllaç.

**Castellano**
> Ya puedes crear tu organismo con cuenta en 9xADN. Eliges hasta 3 repositorios públicos de GitHub y los mira cada día, sin que se lo pidas. Si encuentra una PR parada o un CI que falla, te lo dice con el enlace.
>
> Solo lee y no usa ningún modelo de IA. Vive en nuestro servidor y podemos leerlo, y todavía no ha pasado ninguna auditoría externa.
>
> 50 plazas: https://9xadn.com/es/

**Català**
> Ja pots crear el teu organisme amb compte a 9xADN. Tries fins a 3 repositoris públics de GitHub i els mira cada dia, sense que li ho demanis. Si troba una PR encallada o un CI que falla, t'ho diu amb l'enllaç.
>
> Només llegeix i no fa servir cap model d'IA. Viu al nostre servidor i el podem llegir, i encara no ha passat cap auditoria externa.
>
> 50 places: https://9xadn.com/ca/

**English**
> You can now create your own organism with an account on 9xADN. Pick up to 3 public GitHub repositories and it looks at them every day without being asked. If it finds a stuck PR or failing CI, it tells you, with the link.
>
> It only reads, and it uses no AI model. It lives on our server and we can read it, and there hasn't been an external audit yet.
>
> 50 places: https://9xadn.com/en/

### 3.2 El correu «ja pots entrar»

**El text de la [PR 163](https://github.com/qtorb/9xadn/pull/163) serveix tal com és:** diu «Avui obro la beta», sense data. S'envia després del pas 3, i el repàs fila per fila es fa just abans.

| On | Ara |
|---|---|
| Esborrar la llista vella | 30 dies després d'enviar-lo |
| `ENLLAÇ D'ENTRADA` | `https://app.9xadn.com/beta?l=ca`, `?l=es`, `?l=en` |
| `ENLLAÇ A LA POLÍTICA` | `/ca/privacitat/beta/`, `/es/privacidad/beta/`, `/en/privacy/beta/` a 9xadn.com |
| `ENLLAÇ A LA LLISTA NOVA` | `/ca/estat/#llista`, `/es/estado/#llista`, `/en/status/#llista` |

És un sol correu, i **tanca la llista per a tothom qui hi és ara**. Si surt i l'entrada falla, no queda cap permís per tornar a escriure.

### 3.3 La llista d'espera després d'obrir (GTM20, proposada)

- **Proposta:** els mateixos tres formularis, amb un **grup nou** de MailerLite, un text que només promet avisar quan hi hagi plaça i sense la casella de novetats.
- **Què ha de fer l'Albert:** aprovar el canvi de textos de la GTM10 i crear el grup.
- **S'ha de provar abans:** què fa MailerLite quan s'hi apunta una adreça que ja era a la llista vella. Si no torna a demanar confirmació, no queda constància del permís nou (GTM 04 §4).

## 4. Calendari (anul·lat)

Era el pla abans de la GTM23. No s'ha de seguir cap data.

| Dia | Què | Condició |
|---|---|---|
| **Dc 23/12** | **Beta al navegador:** web, LinkedIn i X | OK de l'Albert als textos |
| **Dj 24/12, tarda** | Objectiu intern: s'obre l'alta amb compte. Web i correu | §3 sencer. Si falla una peça, es mou |
| Dt 29/12 | LinkedIn i X de l'alta amb compte | Alta oberta |
| Ds 26/12 | Resultat de la prova del model a Signals | «Publica» de l'Albert |
| Dl 4/1 | Show HN, escrit per l'Albert (GTM14-HN) | Alguna cosa oberta per provar. `9xadn.com/beta` ja serveix: no demana compte ni té límit de places. Sí que hi ha el límit de GitHub: 60 consultes per hora i IP, i cada repositori en gasta de 6 a 13 (mesurat pel GTM); s'ha de dir al text |

L'Albert ha triat obrir l'alta el 24/12 a la tarda, amb la llista sencera. **La web i les xarxes no diuen aquesta data.** Recomano deixar les xarxes per al dt 29/12: el 24 i el 25 les llegirà poca gent, i el 28 és el dia dels Sants Innocents. El correu sí que pot sortir el mateix dia que s'obri.

## 5. Què passa amb les altres PR

- **161:** la substitueixen aquest document i `textos_beta.py`. Es pot tancar.
- **163:** el text del correu val. Les dates, no.
- **165:** els fets per a Hacker News valen. La fila GTM17 que porta diu que s'obre el 4/1, i s'ha de corregir abans de fusionar-la.
