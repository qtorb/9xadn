# GTM · 03 · Llista d'espera a 9xadn.com amb MailerLite (GTM9)

19/12/2026 · GTM (Claude) per a l'Albert · Estat: **GTM9 aprovada amb dos canvis per l'Albert (19/12/2026)**: pla gratuït fins al primer butlletí i pla B si falla la prova real (vegeu el §8 i el [registre](../brand/03_Registre_decisions.md)). Els textos legals estan **pendents de revisió de l'advocat**.

> **Estat a 20/12/2026 (substitueix el que aquest document diu en contra).**
> - **Feta** a MailerLite, pla gratuït: `9xadn.com` autenticat (SPF, DKIM, DMARC), grup «Llista d'espera», 3 formularis (ca/es/en) i doble opt-in. Detall a `/gtm/llista-espera-mailerlite.md` (Advisor). Es posa a la web i es publica el 20/12.
> - **GTM10 ([PR 63](https://github.com/qtorb/9xadn/pull/63)):** sense revisió d'advocat; l'Albert accepta la versió final de privacitat. **El camp `origen` no es desa a la fitxa de ningú** i el formulari no l'envia: queden sense efecte el camp `origen` del §1.4, el §1.5.4, la comprovació d'origen del §1.7, la llista d'origen del §2 i del §3 i la mètrica per origen del §6. La mesura per canal és agregada: [05 §4](05_distribucio_radical.md#4-mesura-sense-desar-lorigen-gtm13) (GTM13).
> - **Bústia oficial:** albert@9xadn.com (hola@ n'és un àlies). Remitent dels correus: **hola@9xadn.com**. No és una redirecció al correu personal, com deia el §1.1.
> - Novetats només a qui marca la casella opcional (GTM10). Primer correu de novetats: [05 §5](05_distribucio_radical.md#5-calendari-de-dues-setmanes-i-primer-correu-de-novetats-gtm14).

## Primera pàgina

1. **Què has de fer tu:** fer l'adreça hola@9xadn.com i obrir el compte gratuït de MailerLite. Després, verificar el domini (els registres DNS per a OVH ja estan escrits), crear tres formularis i tres correus de benvinguda, i passar-me les tres adreces de formulari (§1.5). Jo regenero la web amb el formulari i et passo el que cal copiar a `9xadn-web`.
2. **Temps:** uns **80 minuts** en una sessió, més l'espera del DNS (de minuts a 24 hores). Després, 10 minuts de prova real (§1.7).
3. **Aprovat (GTM9):** pla **gratuït** fins al primer butlletí (després del dia 13), amb el correu de confirmació estàndard de MailerLite i la benvinguda en la teva veu. Formulari **propi, sense galetes ni JS de tercers**. Com a molt **un correu al mes**.
4. **Si la prova real falla:** pla B, enllaç a la pàgina d'alta de MailerLite (§2). Es perd l'origen del canal, però la web continua sense galetes.
5. **Pendent:** l'advocat ha de revisar els textos legals (§5) abans d'obrir el formulari, i tu has de passar a Comfort abans del primer butlletí (§1.2).

## 1. Configuració de MailerLite, pas a pas

Fonts consultades el 19/12/2026: [preus](https://www.mailerlite.com/pricing), [autenticació de domini](https://www.mailerlite.com/help/how-to-verify-and-authenticate-your-domain), [doble opt-in](https://www.mailerlite.com/help/how-to-use-double-opt-in-when-collecting-subscribers), [formulari incrustat](https://www.mailerlite.com/help/how-to-create-an-embedded-form), [exportació](https://www.mailerlite.com/help/how-to-export-subscribers), [DPA](https://www.mailerlite.com/legal/data-processing-agreement). Els noms dels menús poden variar una mica: si no hi són exactament, el que compta és el resultat de cada pas.

### 1.1 Correu de 9xadn.com (abans de res, 10 min)

Cal una adreça del domini per enviar i per rebre respostes. Proposo **hola@9xadn.com**, com a redirecció al teu correu personal (el domini d'OVH inclou redireccions de correu).

1. OVH → *Web Cloud* → *Dominis* → `9xadn.com` → *Correus* (o *Emails*) → *Crear una redirecció*: de `hola@9xadn.com` cap al teu correu. Repeteix-ho per a `dmarc@9xadn.com` (rebrà els informes DMARC).
2. Comprova que la zona DNS té registres `MX` d'OVH (els crea la redirecció). No els toquis després.

### 1.2 Compte i pla (10 min)

1. Crea el compte a [mailerlite.com](https://www.mailerlite.com/) amb el teu correu. Nom de l'organització: `9xADN`. Adreça física: la que vulguis que surti al peu dels correus (és obligatòria als correus comercials).
2. Pla: **gratuït** (GTM9). Límits avui: 250 persones, 2.500 correus al mes, 3 formularis, 3 automatitzacions i el logo de MailerLite als correus.
3. **Abans del primer butlletí (després del dia 13), o si arribes a 200 persones**, passa al pla Comfort (12 $/mes). Llavors edita també el correu de confirmació amb els textos del §4.
4. *Account settings* → *Subscribe settings*: deixa el doble opt-in **activat** (ja ve activat per defecte als formularis).

### 1.3 Domini i remitent (15 min + espera)

1. *Account settings* → *Domains* → *Add domain* → `9xadn.com`. Tria **configuració manual**.
2. MailerLite et mostrarà tres registres. Els valors exactes surten al teu tauler; els de sota són el patró que hi trobaràs ([dmarc-examiner](https://dmarc-examiner.com/tools/services/mailerlite)). **Si no coincideixen, mana el tauler.**
3. A OVH → *Zona DNS* de `9xadn.com`, afegeix:

```
; SPF: un sol registre SPF per domini. Si ja n'hi ha un (p. ex. "v=spf1 include:mx.ovh.com ~all"),
; NO en creïs un segon: afegeix-hi "include:_spf.mlsend.com" abans de "~all".
9xadn.com.                     TXT    "v=spf1 include:mx.ovh.com include:_spf.mlsend.com ~all"

; DKIM (valor exacte: el del tauler de MailerLite)
litesrv._domainkey.9xadn.com.  CNAME  litesrv._domainkey.mlsend.com.

; Verificació del domini (valor exacte: el del tauler de MailerLite)
9xadn.com.                     TXT    "mailerlite-domain-verification=VALOR_DEL_TAULER"

; DMARC: comença en mode observació. Al cap d'un mes sense errors, passa a p=quarantine.
_dmarc.9xadn.com.              TXT    "v=DMARC1; p=none; rua=mailto:dmarc@9xadn.com; adkim=r; aspf=r"
```

4. Torna a MailerLite i prem *Check/Verify*. Pot trigar fins a 24 hores.
5. Remitent de tots els correus: **Albert Garcia Pujadas · 9xADN `<hola@9xadn.com>`**. Respondre a: el mateix.

Els registres de GitHub Pages (A, AAAA i `www`) no hi xoquen: conviuen a la mateixa zona.

### 1.4 Camps, grup i idioma (10 min)

1. *Subscribers* → *Groups* → crea **«Llista d'espera»**.
2. *Subscribers* → *Fields* → crea dos camps de text: **`idioma`** i **`origen`**. Només aquests. Cap nom, cap telèfon.
3. MailerLite no té un idioma per subscriptor que canviï els textos sols. Ho resolem amb **tres formularis (un per idioma)**: cada formulari envia el seu correu de confirmació en el seu idioma i desa `idioma` = `ca`, `es` o `en`.

### 1.5 Els tres formularis (20 min)

Per a cada idioma (`ca`, `es`, `en`), *Forms* → *Embedded forms* → *Create*:

1. Nom: `Llista d'espera · ca` (i `· es`, `· en`). Grup: **Llista d'espera**.
2. Camps visibles: **només el correu**.
3. *Settings* → *Hidden segmentation field*: camp `idioma`, valor `ca` (o `es`, `en`).
4. Afegeix també el camp `origen` al formulari i amaga'l (cal que el formulari el conegui perquè MailerLite el desi). Si el constructor no permet amagar-lo, deixa'l: el nostre formulari no fa servir el disseny de MailerLite, només l'adreça d'enviament.
5. *Settings*: sense casella de privacitat (el text va al costat del nostre formulari), sense reCAPTCHA de moment (carrega Google a la nostra web; el doble opt-in ja filtra les altes falses).
6. *Double opt-in*: activat. Al pla gratuït el correu de confirmació **no es pot editar**: sortirà el de MailerLite. Si et deixa triar-ne l'idioma, posa el del formulari. Pàgina després de confirmar: si es pot, **redirecció a la nostra web**: `https://9xadn.com/ca/?confirmat=1` (i `/es/`, `/en/`).
7. *Overview* → *Embed form* → pestanya **HTML**. Copia només l'**adreça de l'atribut `action`** del `<form>` i, si hi ha camps `<input type="hidden">` que no siguin `fields[...]`, copia'n el nom i el valor. **Passa-m'ho** (no és secret: és públic a qualsevol web que el fa servir).

### 1.6 Benvinguda (15 min)

*Automations* → tres automatitzacions, una per idioma:

- Disparador: *When subscriber completes a form* → `Llista d'espera · ca` (es dispara després de confirmar).
- Pas únic: correu de benvinguda del §4, en el seu idioma, des de `hola@9xadn.com`.

El pla gratuït en permet tres; el Comfort, més.

### 1.7 Prova final (10 min, quan la web tingui el formulari)

1. Obre `https://9xadn.com/ca/?o=linkedin#llista` en una finestra privada i apunta-t'hi amb un correu teu.
2. Ha de sortir «Fet. Ara mira el correu…», sense canviar de pàgina.
3. Arriba la confirmació estàndard de MailerLite, sense anar a correu brossa. Apunta en quin idioma arriba (al pla gratuït potser no és el del formulari). Confirma.
4. Arriba la benvinguda. A MailerLite, el subscriptor té `idioma` = `ca` i `origen` = `linkedin`.
5. Repeteix amb `/es/` i `/en/`. Després esborra els tres subscriptors de prova.

Si el pas 2 o el 4 falla, digues-m'ho amb el que veus. Si no es pot arreglar, passem al **pla B** (§2).

## 2. El formulari a la nostra web

### Embed de MailerLite o pàgina pròpia de MailerLite?

Cap de les dues tal com venen. Recomano una **tercera via: el nostre propi formulari HTML**, que envia les dades a l'adreça del formulari de MailerLite.

| Opció | Galetes o tercers a la nostra web | Origen del canal | Veredicte |
|---|---|---|---|
| Embed de MailerLite (script) | **Sí**: carrega JavaScript de dominis de MailerLite i, segons [ConsentStack](https://www.consentstack.io/vendors/mailerlite), desa `ml_subscriber_id` (1 any) a la nostra web en enviar. Demanaria bàner de galetes | Només amb JS propi afegit | No |
| Pàgina d'alta de MailerLite (enllaç) | No, a la nostra web | **No**: MailerLite no omple camps des de l'URL | **Pla B aprovat** si falla la prova real |
| **Formulari propi** (recomanat) | **No.** Cap script de MailerLite; l'enviament surt del navegador amb `credentials: 'omit'` i sense referent | Sí: un script nostre d'1 KB llegeix `?o=` de l'URL, d'una llista tancada | **Sí** |

Detalls del formulari propi (ja és al generador, `docs/gtm/02_web/generar.py`):

- Funciona sense JavaScript (envia igualment; la resposta seria la pàgina de MailerLite). Amb JavaScript, es queda a la pàgina i diu «Fet».
- `origen` només accepta: `web`, `linkedin`, `x`, `hn`, `reddit`, `bluesky`, `mastodon`, `qtorb`, `betalist`, `producthunt`, `butlleti`. Qualsevol altre valor es desa com `altre`. Sense valor: `web`. Res es guarda al navegador.
- Provat amb una simulació de MailerLite a 360 px: envia `fields[email]`, `fields[idioma]` i `fields[origen]=linkedin` amb `?o=LinkedIn`, i `altre` amb `?o=tiktok`. **No provat contra MailerLite real** (cal el compte: pas 1.7).
- Afegeix les pàgines de privacitat (`/ca/privacitat/`, `/es/privacidad/`, `/en/privacy/`), amb `noindex` i fora del sitemap.
- Per publicar-lo: `ML_ACTION_CA=… ML_ACTION_ES=… ML_ACTION_EN=… python3 docs/gtm/02_web/generar.py docs/gtm/02_web/site`. Sense les tres adreces, la web surt igual que ara, sense formulari.

### Pla B (si la prova 1.7 falla)

1. A cada formulari de MailerLite, copia l'adreça **Share URL** (la versió independent del formulari, allotjada a MailerLite).
2. Passa-me-les. La web substituirà el formulari per un botó «Apunta't a la llista d'espera» que porta a aquella pàgina. No hi haurà cap script ni galeta de MailerLite a la nostra web; la pàgina de MailerLite sí que en pot tenir, i el text de privacitat ho dirà.
3. L'`idioma` es continua desant (camp ocult fix de cada formulari). L'`origen` es perd: totes les altes compten com a `web`.

### On va

| Pàgina | Què hi ha |
|---|---|
| Inici (`/ca/`, `/es/`, `/en/`) | El formulari sencer, abans de «Per què el 9», amb l'àncora `#llista` |
| Com funciona | Una frase al final amb enllaç a `#llista` |
| Què és real avui | Res: és la pàgina de fets |

Els enllaços que publiquis a cada canal han de portar l'origen: `https://9xadn.com/ca/?o=linkedin`, `…/es/?o=x`, `…/en/?o=hn`, etc. Fes servir sempre aquests valors i en minúscula.

### Textos del formulari (proposta, Marca els revisa)

| | Català | Castellà | Anglès |
|---|---|---|---|
| Títol | Llista d'espera | Lista de espera | Waiting list |
| Frase | Deixa'm el teu correu i t'escriuré quan puguis fer néixer el teu Xen. Abans, com a molt, un correu al mes amb el que ha fet el meu. | Déjame tu correo y te escribiré cuando puedas hacer nacer tu Xen. Antes, como mucho, un correo al mes con lo que ha hecho el mío. | Leave me your email and I'll write when you can bring your own Xen to life. Until then, at most one email a month about what mine has been doing. |
| Botó | Apunta-m'hi | Apúntame | Add me |
| Èxit | Fet. Ara mira el correu i confirma l'alta amb l'enllaç que t'he enviat. | Hecho. Ahora mira tu correo y confirma el alta con el enlace que te he enviado. | Done. Now check your inbox and confirm with the link I've just sent you. |

### Nota per a Marca (per passar-la tal com està)

```
Del GTM, 19/12/2026. L'Albert ha decidit una llista d'espera a 9xadn.com des del primer dia,
amb MailerLite. Proposta a docs/gtm/03_llista_espera.md (GTM9):
- Formulari propi (sense scripts ni galetes de tercers) a l'inici de ca/es/en, abans de
  «Per què el 9», amb àncora #llista; a «Com funciona», una frase amb enllaç.
- Textos del formulari, de confirmació i de benvinguda: taules del §2 i §4, en la veu
  de l'Albert. Et demano revisar veu i paraules (MARCA7), i si el formulari va bé
  en aquest punt de la pàgina o en un altre.
- El camp "origen" és una llista tancada (web, linkedin, x, hn, reddit, bluesky, mastodon,
  qtorb, betalist, producthunt, butlleti; la resta "altre"), alineada amb la GTM2.
  Si la telemetria (MARCA9–MARCA13) fa servir uns altres noms, digue-m'ho i els igualo.
```

## 3. Camps

Només tres, i cap més:

| Camp | Com s'omple | Valors |
|---|---|---|
| `email` | La persona | — |
| `idioma` | Ocult, fix per formulari | `ca`, `es`, `en` |
| `origen` | Ocult, de `?o=` a l'URL | Llista tancada del §2, o `altre`, o `web` |

MailerLite també desa la data d'alta, la de confirmació i, segons el pla, la IP de confirmació. Són la prova del consentiment: no les esborris.

## 4. Correus

En la teva veu: primera persona, sense to comercial, sense emojis. MailerLite afegeix sol l'enllaç de baixa i l'adreça al peu.

### Confirmació (doble opt-in)

Al pla gratuït surt la confirmació estàndard de MailerLite (GTM9). Aquests textos són per quan passis a Comfort, abans del primer butlletí.

**Català**
```
Assumpte: Confirma que vols saber del Xen

Hola,

Has deixat aquest correu a 9xadn.com. Si has estat tu, confirma-ho aquí:

[Sí, avisa'm]

Si no has estat tu, no cal que facis res: no t'escriuré més.

Albert
```

**Castellano**
```
Asunto: Confirma que quieres saber del Xen

Hola:

Has dejado este correo en 9xadn.com. Si has sido tú, confírmalo aquí:

[Sí, avísame]

Si no has sido tú, no hace falta que hagas nada: no te volveré a escribir.

Albert
```

**English**
```
Subject: Confirm you want to hear about the Xen

Hi,

This address was left on 9xadn.com. If it was you, please confirm:

[Yes, keep me posted]

If it wasn't you, there's nothing to do: I won't write again.

Albert
```

### Benvinguda

**Català**
```
Assumpte: Ets a la llista del Xen

Gràcies per confirmar.

9xADN és un experiment de vida sintètica. Un Xen neix amb un ADN de nou trets que no tria, surt sol a explorar Wikidata un cop al dia i torna amb una troballa o amb res, sempre amb el camí que ha fet.

Ara mateix és una prova privada: el primer Xen real és el meu. Quan acabin els seus primers set dies, t'explicaré què ha fet, també el que no ha sortit bé. Després, com a molt, un correu al mes. I quan puguis fer néixer el teu, seràs dels primers a saber-ho.

Si vols veure què és real avui i què és encara disseny: https://9xadn.com/ca/estat/

Pots respondre aquest correu. El llegeixo jo.

Albert
```

**Castellano**
```
Asunto: Estás en la lista del Xen

Gracias por confirmar.

9xADN es un experimento de vida sintética. Un Xen nace con un ADN de nueve rasgos que no elige, sale solo a explorar Wikidata una vez al día y vuelve con un hallazgo o con nada, siempre con el camino que ha hecho.

Ahora mismo es una prueba privada: el primer Xen real es el mío. Cuando terminen sus primeros siete días, te contaré qué ha hecho, también lo que no ha salido bien. Después, como mucho, un correo al mes. Y cuando puedas hacer nacer el tuyo, serás de los primeros en saberlo.

Si quieres ver qué es real hoy y qué es todavía diseño: https://9xadn.com/es/estado/

Puedes responder a este correo. Lo leo yo.

Albert
```

**English**
```
Subject: You're on the Xen list

Thanks for confirming.

9xADN is an experiment in synthetic life. A Xen is born with nine-trait DNA it does not choose, goes out alone to explore Wikidata once a day, and comes back with a finding or with nothing, always with the path it took.

Right now it's a private test: the first real Xen is mine. When its first seven days are over, I'll tell you what it did, including what didn't work. After that, at most one email a month. And when you can bring your own to life, you'll be among the first to know.

If you want to see what is real today and what is still design: https://9xadn.com/en/status/

You can reply to this email. I read every reply.

Albert
```

### Quan tornem a escriure

| Quan | Què | Depèn de |
|---|---|---|
| Després del dia 13 (fi dels 7 dies reals) | Resum dels set dies: què ha trobat el Xen, què no, què canvia | GTM4: el teu sí a què s'ensenya |
| Després, cada mes com a màxim | Què ha fet el Xen que viu un any a la vista (GTM8, aposta 1) | Que hi hagi alguna cosa nova. Si no n'hi ha, no s'envia |
| Quan es pugui fer néixer un Xen | L'avis que motiva la llista | Llançament |

**Màxim: un correu al mes**, més l'avís de llançament. Cap correu els mesos sense res a dir. Es prepara en els tres idiomes o no s'envia.

## 5. Privacitat (pendent de revisió de l'advocat)

### Al costat del formulari (ja al generador)

> Només guardo el teu correu, l'idioma i per on has arribat, per avisar-te. Ho gestiona MailerLite per encàrrec meu, amb servidors a la UE. Te'n pots donar de baixa a cada correu. Privacitat.

### Pàgina de privacitat

Esborrany en ca/es/en a `generar.py` (`PRIV`): responsable, què es guarda, per a què, base (consentiment), encarregat (MailerLite), termini, drets i AEPD. Diu també que el lloc no fa servir galetes ni seguiment. **L'advocat l'ha de revisar abans d'obrir el formulari.**

### Per a l'advocat

- **Responsable:** l'Albert com a persona física (no hi ha societat). Confirmar si cal una altra figura.
- **Encarregat:** MailerLite. El DPA forma part de les condicions d'ús i s'accepta en crear el compte, sense signar res ([DPA](https://www.mailerlite.com/legal/data-processing-agreement), [GDPR](https://www.mailerlite.com/gdpr-compliance)). Guarda'n una còpia en PDF del dia que obres el compte.
- **On són les dades:** el DPA situa les dades a Google Cloud (Alemanya i Països Baixos) i cita com a subencarregats Google Cloud EMEA (Irlanda) i Vercom (Polònia). Però l'apartat 13.1 diu que les dades es poden tractar «anywhere in the world» on operin MailerLite o els seus subencarregats, amb clàusules tipus (13.2). L'entitat contractant i el país (MailerLite, Inc., EUA, segons el DPA; MailerLite Limited, Irlanda, per a clients de l'EEE segons una font secundària) s'han de confirmar a les condicions vigents.
- **Galetes:** el formulari propi no en posa cap. Confirmar que no cal bàner.
- **Prova del consentiment:** doble opt-in, amb data i IP de confirmació desades a MailerLite.

## 6. Mètrica

Alineada amb la GTM2: **altes confirmades per setmana i per origen, en recomptes; cap percentatge mentre un grup tingui menys de 20.**

Cada dilluns, 5 minuts:

1. MailerLite → *Subscribers* → filtre: grup «Llista d'espera», estat *Active*, data de confirmació dins la setmana anterior.
2. *Set columns*: `email` no cal; afegeix `origen` i `idioma`. Exporta en CSV.
3. Compta per `origen` i `idioma` i apunta-ho en una línia:

```
Setmana 2026-W52 · altes confirmades: 7 · linkedin 3, x 2, web 2 · ca 4, es 2, en 1 · pendents de confirmar: 2 · baixes: 0
```

4. Les «pendents de confirmar» (estat *Unconfirmed*) diuen si la confirmació falla o va a correu brossa. Si en una setmana n'hi ha més que altes, revisa el pas 1.7.

Si ho prefereixes, passa'm el CSV sense la columna `email` i t'ho resumeixo jo.

## 7. Sortida cap a Listmonk

1. MailerLite → *Subscribers* → *Set columns*: `email`, `idioma`, `origen`, data d'alta, data i IP de confirmació (si surten), grups.
2. Exporta **dues vegades**: estat *Active* i estat *Unsubscribed* (més *Bounced* i *Spam complaints*). Les baixes s'han de portar perquè no rebin res mai més. Només un administrador del compte pot exportar.
3. Converteix el CSV al format d'importació de Listmonk (`email`, `name`, `attributes` en JSON):

```
email,name,attributes
nom@exemple.cat,,"{""idioma"":""ca"",""origen"":""linkedin"",""confirmat"":""2026-12-21T10:04:00Z"",""ip_confirmacio"":""…""}"
```

4. A Listmonk: importa els actius a la llista «Llista d'espera» amb l'estat *confirmed* (no tornis a demanar el doble opt-in: ja el tens, i la prova va als atributs). Importa les baixes com a *blocklisted*.
5. Abans d'enviar res des de Listmonk: canvia el DKIM i el SPF a OVH pel nou servidor d'enviament i treu `include:_spf.mlsend.com`.
6. Guarda els dos CSV originals xifrats fora del núvol (són la prova del consentiment).

Quan arribi el moment, et faig l'script de conversió.

## 8. Decisió GTM9 · Com es fa la llista d'espera

**Aprovada amb dos canvis (19/12/2026).** Literal: «GTM9: aprovat amb dos canvis. 1) Pla gratuït de MailerLite fins al primer butlletí (després del dia 13); confirmació estàndard i benvinguda amb la meva veu. 2) Formulari propi sense galetes ni JS de tercers, però si la prova real amb el meu compte falla, enllaç a la pàgina d'alta de MailerLite com a pla B. Màxim un correu al mes: aprovat.»

| Part | Decidit | Proposat abans |
|---|---|---|
| Pla | **Gratuït fins al primer butlletí** (després del dia 13); després, Comfort | Comfort des del primer dia |
| Confirmació | **Estàndard de MailerLite**; la nostra quan es passi a Comfort | La nostra des del primer dia |
| Benvinguda | **En la veu de l'Albert**, ca/es/en (§4) | Igual |
| Formulari | **Propi, sense galetes ni JS de tercers**; **pla B**: enllaç a la pàgina d'alta de MailerLite si falla la prova real | Igual, sense pla B aprovat |
| Camps | Correu, més `idioma` i `origen` ocults | Igual |
| Ritme | **Com a molt un correu al mes**, el primer després del dia 13 | Igual |
| Remitent | hola@9xadn.com, redirigit al correu de l'Albert | Igual (no s'hi ha dit res en contra) |

## 9. Què em faria canviar

- Si al pla B l'origen ens fa molta falta: un camp visible «Com ens has conegut?», que no recomano (més fricció i dades menys fiables).
- Si al primer mes més d'un terç de les altes queden sense confirmar: revisar el correu de confirmació i el lliurament (SPF, DKIM, DMARC).
- Si la llista passa de 1.000 persones abans del llançament: valorar Listmonk autoallotjat (§7) pel cost.
