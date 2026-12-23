# GTM · 13 · Obrir la beta amb compte el dl 28/12

23/12/2026 · Claude (fil de l'Advisor) per a l'Albert, el GTM i el CTO · Estat: **per revisar**. No s'ha publicat, enviat ni programat res.

L'Albert ha decidit avui preparar la web i el màrqueting per obrir el **dl 28/12**, amb Hacker News el **dl 4/1** (GTM19). Aquest document posa al dia les dates de les PR [161](https://github.com/qtorb/9xadn/pull/161), [163](https://github.com/qtorb/9xadn/pull/163) i [165](https://github.com/qtorb/9xadn/pull/165), que diuen que s'obre el 4/1. On no coincideixin, val aquest.

**La regla:** res no diu que l'alta és oberta fins que algú de fora hagi pogut entrar. Si el 28/12 no s'obre, no surt res del §2 i es canvia la data del §1.

## 1. Es pot publicar ja

La web de la fase `abans` ([PR 1 de 9xadn-web](https://github.com/qtorb/9xadn-web/pull/1)). Fusionar-la la publica.

| Si passa això | Què s'ha de canviar |
|---|---|
| El resultat de la prova 1 no surt a Signals el 26/12 | «26/12» a `textos_beta.py` (calendari, estat i `llms.txt`) |
| L'obertura es mou | `OBJECTIU` a `textos_beta.py`, i tornar a generar |

## 2. Només quan sigui oberta

**Abans de començar**, tot això ha de ser cert:

| Peça | Estat el 23/12 | Qui |
|---|---|---|
| La llista per obrir del [doc 33 §0](../tech/33_encarrec_beta.md), i cap troballa de seguretat alta oberta | En curs. `app.9xadn.com/beta` respon 404 | Builder i CTO |
| Avaluació d'impacte signada (CTO30.5) | Pendent | Albert |
| Portada de la beta (MARCA52, [PR 166](https://github.com/qtorb/9xadn/pull/166)) | Proposada | Albert |
| Política de la beta amb compte, sense marques ([PR 149](https://github.com/qtorb/9xadn/pull/149)) | Falten el proveïdor de correu, la còpia d'OVHcloud i confirmar les dates de final | Albert i CTO |
| Llista d'espera nova (§4) | Proposada (GTM20) | Albert |
| Resultat de la prova 1 a Signals ([PR 159](https://github.com/qtorb/9xadn/pull/159)) | Per publicar. Si no hi és, la portada surt sense aquest paràgraf | Albert |

**Una contradicció per resoldre abans.** La GTM18 diu que es compten tres xifres de tothom i que l'avís ho diu. La política de la PR 149 diu que l'app no mesura l'ús, i la BETA-AVUI deixa la telemetria fora. Recomano obrir sense comptar res més que les altes, que ja són a la base de comptes, i no afegir mesures fins que la política ho digui.

**El dl 28/12, per ordre:**

| # | Pas | Qui |
|---|---|---|
| 1 | Matí: desplegament amb les altes tancades. Tarda: assaig sencer amb un compte nou (doc 33 §3) | CTO |
| 2 | S'obren les altes | CTO |
| 3 | Es publica la web de la fase `oberta` (ordre a sota) i es comprova el botó en els tres idiomes | Claude, amb l'OK de l'Albert |
| 4 | Una persona de fora s'apunta des de la portada i arriba a triar un repositori | Albert |
| 5 | Correu a la llista d'espera (§3) | Albert |

**El dt 29/12, al matí:** les publicacions de l'Albert (§5). Recomano no fer-les el 28, perquè és el dia dels Sants Innocents i un anunci pot semblar una broma. També deixa una nit per veure si res falla amb els primers comptes.

```sh
FASE=oberta PROVA1=1 ML_GRUP_PLACES=… ML_ACTION_CA=… ML_ACTION_ES=… ML_ACTION_EN=… \
  python3 docs/gtm/02_web/generar.py docs/gtm/02_web/site
```

S'atura si falta la portada, la política o el grup nou. `PROVA1=1`, només si el resultat ja és a Signals. Quan s'omplin les 50 places, `PLENES=1`. Per mirar-la abans, `ESBORRANY=1`.

## 3. El correu «ja pots entrar»

**El text de la PR 163 serveix tal com és:** no hi surt cap data d'obertura. Canvien aquestes coses del document:

| On | Deia | Ara |
|---|---|---|
| Enviament | Dl 4/1, abans d'Hacker News | Dl 28/12, quan el pas 4 hagi anat bé |
| Repàs del §3, fila per fila | 3/1 | 28/12, just abans d'enviar |
| Esborrar la llista vella | Acabat el 3/2/2027 | Acabat el **27/1/2027** (30 dies) |
| `ENLLAÇ D'ENTRADA` | Per saber | `https://app.9xadn.com/beta?l=ca`, `?l=es`, `?l=en` |
| `ENLLAÇ A LA POLÍTICA` | Per saber | `/ca/privacitat/beta/`, `/es/privacidad/beta/`, `/en/privacy/beta/` a 9xadn.com |
| `ENLLAÇ A LA LLISTA NOVA` | Tres formularis nous | `/ca/estat/#llista`, `/es/estado/#llista`, `/en/status/#llista` (§4) |

Continua sent un sol correu, i **tanca la llista per a tothom qui hi és ara**. Si surt i l'entrada falla, no queda cap permís per tornar a escriure.

## 4. La llista d'espera després d'obrir (GTM20, proposada)

La política actual diu que la inscripció s'acaba amb l'avís de llançament. Amb 50 places, cal una llista per a qui no hi càpiga, i no hi pot passar ningú sense demanar-ho.

- **Proposta:** els mateixos tres formularis de la web, amb un **grup nou** de MailerLite, un text que només promet avisar quan hi hagi plaça i sense la casella de novetats. És més simple que els tres formularis nous de la PR 161, i encaixa amb el doc 33 (B3, punt 10).
- **Què ha de fer l'Albert:** aprovar el canvi de textos de la GTM10 i crear el grup a MailerLite.
- **S'ha de provar abans:** què fa MailerLite quan s'hi apunta una adreça que ja era a la llista vella. Si no torna a demanar confirmació, no queda constància del permís nou (GTM 04 §4).

## 5. Publicacions de l'Albert, dt 29/12 (LinkedIn i X)

Són esborranys: l'Albert els reescriu i els publica. Una sola publicació per xarxa, amb l'enllaç a la portada. **Cap serveix per a Hacker News**, que no admet textos generats.

**Català**
> He obert la beta de 9xADN. Tries fins a 3 repositoris públics de GitHub i el teu organisme els mira cada dia, sense que li ho demanis. Si troba una PR encallada o un CI que falla, t'ho diu amb l'enllaç. Si no hi ha res, també t'ho diu.
> Només llegeix i no fa servir cap model d'IA. Viu al nostre servidor i el podem llegir, i encara no ha passat cap auditoria externa.
> 50 places: https://9xadn.com/ca/

**Castellano**
> He abierto la beta de 9xADN. Eliges hasta 3 repositorios públicos de GitHub y tu organismo los mira cada día, sin que se lo pidas. Si encuentra una PR atascada o un CI que falla, te lo dice con el enlace. Si no hay nada, también te lo dice.
> Solo lee y no usa ningún modelo de IA. Vive en nuestro servidor y podemos leerlo, y todavía no ha pasado ninguna auditoría externa.
> 50 plazas: https://9xadn.com/es/

**English**
> I've opened the 9xADN beta. You pick up to 3 public GitHub repositories and your organism looks at them every day without being asked. If it finds a stuck PR or failing CI, it tells you, with the link. If there's nothing, it says so.
> It only reads, and it uses no AI model. It lives on our server and we can read it, and there hasn't been an external audit yet.
> 50 places: https://9xadn.com/en/

## 6. Calendari

| Dia | Què | Condició |
|---|---|---|
| Ds 26/12 | Resultat de la prova 1 a Signals | «Publica» de l'Albert |
| **Dl 28/12** | **S'obre la beta amb compte**, web nova i correu | §2 sencer |
| Dt 29/12 | LinkedIn i X | Beta oberta |
| Dl 4/1 | Show HN, escrit per l'Albert | Beta oberta (GTM14-HN) i amb places lliures: amb la beta plena no es pot provar res |
| Dt 5/1 – Dv 8/1 | Comunitats, una per dia | Les seves normes ho permeten |

**Compte amb les 50 places.** Si el correu i les xarxes les omplen abans del 4/1, qui vingui d'Hacker News només trobarà una llista d'espera, i les normes de Show HN demanen una cosa que es pugui provar. Llavors l'enllaç hauria de ser `9xadn.com/beta`, que no demana compte ni té límit de places.

## 7. Què passa amb les altres PR

- **161:** la substitueixen aquest document i `textos_beta.py`. Es pot tancar.
- **163:** el text del correu val. Les dates, les del §3.
- **165:** els fets per a Hacker News valen. La fila GTM17 que porta diu que s'obre el 4/1, i s'ha de corregir abans de fusionar-la.
