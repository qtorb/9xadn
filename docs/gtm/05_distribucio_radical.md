# GTM · 05 · Canals i primer llançament amb proves (GTM11–GTM14) · v3

Albert Garcia Pujadas · 20 de desembre de 2026 · Proposta de GTM · només documentació · **v3, alineada amb la plataforma de marca MARCA14–MARCA24 ([PR 75](https://github.com/qtorb/9xadn/pull/75)) i el pla del CTO ([PR 74](https://github.com/qtorb/9xadn/pull/74))**

**Encàrrec (Albert, 20/12, 22:10).** «Redefineix els canals per a aquest públic i aquest missatge. La fita de comunicació és el 8/1 aprox. (es publiquen a Signals les proves de canvi de model i de migració): planifica-ho com el primer llançament, basat en proves. Fins que Marca tanqui la PR 75, prepara canals, llistes i calendari, però no publiquis cap text nou.»

**Regla d'aquest document.** Res d'aquí és text per publicar. Els esborranys del §5 són interns i no surten fins que la PR 75 sigui a `main` i Marca els revisi. Cap paraula de la llista evitada (MARCA27, proposada): naixement, ritual, mascota, criatura, Tamagotchi, malware, bot, consciència, intel·ligent. «Agent», només per contrast.

La v1 (naixement en directe) i la v2 (agent que no actua per tu) queden substituïdes.

Llegenda: **C** = comprovat, amb la font. **S** = suposició; et demano confirmar-la.

## Primera pàgina

1. **Públic (MARCA22):** persones amb diversos projectes digitals vius: fundadors en solitari, *indie makers*, estudis petits i consultors amb webs de clients. Tu en ets l'exemple: quatre projectes. El públic general, després.
2. **Missatge (MARCA14, MARCA21):** «Els agents moren quan canvia el model. Un Xen, no.» El model és un recanvi, no l'amo. Davant de Meta Muse i Grok Bot, que viuen dins del seu model i de la seva plataforma, la vida del Xen és en un fitxer teu.
3. **El llançament és una prova, no un anunci.** El 8/1 es publiquen a Signals dues proves del CTO (PR 74): el 6/1 es canvia i s'apaga el model a mig cicle i el diari dona el mateix hash; el 7–8/1 el Xen passa al teu ordinador i torna al VPS, verificat byte a byte. Tot el que es diu aquell dia es pot comprovar.
4. **Canals, per ordre:** 1) **Signals**, on viuen les proves; 2) **el registre del Xen** sobre els teus projectes (primera persona només al registre, MARCA28 A), com a compte de Bluesky; 3) **la llista d'espera**: el correu de novetats de gener són les dues proves; 4) **Hacker News** amb un enviament normal del senyal (no Show HN), escrit per tu; 5) comunitats de qui té diversos projectes, només on les normes ho permetin.
5. **Si una prova falla:** es publica igual a Signals (SIG6: també els errors), però no s'empeny a cap comunitat. El llançament es mou a la nova data de la prova.
6. **Cost per a tu:** signar SIG1–SIG12 abans del 5/1 (ja ho demana el CTO), donar l'OK als dos senyals el 8/1 (SIG12), escriure tu el text d'HN (1 h) i obrir les normes de 4 subreddits (20 min). Unes 3 hores.
7. **Mesura (GTM13):** comptadors públics de cada lloc (punts, comentaris, seguidors), altes confirmades per dia amb finestres de 48 h i visites per `?o=` quan hi hagi telemetria. Cap origen per persona (GTM10).
8. **Et demano decidir** GTM11–GTM14 (§8), quan la PR 75 sigui a `main`. No he publicat ni enviat res.

---

## 1. Públic: qui té diversos projectes digitals vius

| Segment | Què li fa mal avui | Per què li parla la tesi |
|---|---|---|
| **Fundadors en solitari i *indie makers*** amb 3 o més productes | No arriben a mirar-los tots cada dia; les eines d'IA que fan servir canvien de model cada pocs mesos | Un Xen que mira tots els projectes cada dia, amb la prova, i que no es perd quan canvia el model |
| **Estudis petits i consultors** amb webs o apps de clients | Molts projectes, poca atenció per a cadascun | Mateix cas; i la frase «només lectura» és el que permet que un client hi digui sí |
| **Desenvolupadors que prefereixen el que és seu** (*self-hosted*, *local-first*) | Desconfien de les plataformes que es queden les dades | «El teu Xen és teu», fitxer propi, migració verificada |
| **Investigadors de vida artificial** (secundari) | Volen casos reproduïbles | Diari reproduïble byte a byte |

**Què no són:** el públic general (MARCA22, després), qui busca un assistent que faci feina per ell (això és Muse o Grok Bot) i qui vol orquestrar agents (Masover, MARCA20).

---

## 2. Missatge per a aquest públic

| Peça | Text de referència (aprovat, MARCA14–MARCA21) | Prova que l'acompanya el 8/1 |
|---|---|---|
| Tesi | «No donem vida als agents: construïm l'organisme que sobreviu als models.» | Les dues proves |
| Missatge 1 | «Els agents moren quan canvia el model. Un Xen, no.» | Prova 1: canvi i apagada del model a mig cicle, mateix hash del diari |
| Missatge 2 | «El model és un recanvi, no l'amo.» | Prova 1 |
| Missatge 3 | «No espera ordres.» | L'agenda del Xen (el registre diu què ha mirat i per què) |
| Missatge 4 | «Cada troballa, amb proves.» | Cada entrada del registre amb font i camí |
| Missatge 5 | «El teu Xen és teu; el que aprenem de tots els Xens és de tots.» | Prova 2: migració verificada byte a byte. **Fins al 8/1 no es diu en present** (conflicte 3 de la PR 75) |
| Missatge 6 | «El contrari d'un cuc: autònom, però amb permís.» | Només lectura, cap credencial d'escriptura (F3 del CTO) |

### Diferenciació davant de Meta Muse i Grok Bot (per a premsa i «Com funciona», no per a anuncis)

| | Meta Muse | Grok Bot (xAI) | Xen |
|---|---|---|---|
| On viu | Dins de Meta, sobre el seu model Muse Spark (Meta, 8/9/2026) | Dins d'xAI, en «their own computer» al núvol (11/8/2026) | En un fitxer teu, fora del model |
| Si canvia el model | Depèn de Meta | Depèn d'xAI | Prova 1: el mateix diari amb un altre model o sense cap |
| Què fa | Actua en nom teu: correus, compres, viatges | Entra a les teves eines i acaba feines | Només llegeix els teus projectes i proposa; l'acció la fas tu (o Masover) |
| Te l'emportes | No | No | Prova 2: migració verificada |

**Línia:** «Muse i Grok Bot són agents d'una plataforma. Un Xen és teu: el model n'és un recanvi.»

---

## 3. Canals

### 3.1 Propis (el producte com a canal)

| # | Canal | Paper el 8/1 | Què cal | Estat |
|---|---|---|---|---|
| 1 | **Signals** (9xadn.com/…/signals/) | Hi viuen les dues proves, generades dels fitxers de resultats sense IA (SIG6) i publicades amb el teu OK (SIG12) | E23 del CTO; signatura de SIG1–SIG12 abans del 5/1 | Al camí crític del CTO |
| 2 | **Registre del Xen #1** (compte de Bluesky `xen.9xadn.com` i pàgina) | Des del 5/1 (F3), una entrada al dia: «Avui he mirat UXMachine perquè…». El 6/1 i el 8/1, l'entrada diu que el model s'ha canviat o que el Xen ha canviat de màquina | Publicador que només publica (sense seguir, respondre ni fer m'agrada), amb retard per al teu veto. **Cap troballa de seguretat surt mai** | Encàrrec al CTO (§7). Fins al 5/1 el Xen és al banc de Wikidata (F0–F1): no es publica com a cas d'ús |
| 3 | **Llista d'espera** | El correu de novetats de gener són les dues proves (§4.3) | Grup de novetats a MailerLite | Llesta (GTM10) |
| 4 | **RSS de Signals** | Per a lectors de RSS i agregadors | Enllaç visible a la portada | Fil de la web |

### 3.2 Comunitats (llista preparada; res no s'hi publica sense el teu text i el teu sí)

| Comunitat | Per què hi és aquest públic | Norma comprovada | Paper | Estat |
|---|---|---|---|---|
| **Hacker News** | Fundadors i desenvolupadors amb projectes | «It's ok to post your own stuff part of the time»; «Don't post generated text or AI-edited text»; títol original sense adjectius; «Don't solicit upvotes» ([guidelines](https://news.ycombinator.com/newsguidelines.html), C) | Enviament normal del senyal de la prova 1, el 8/1, amb el títol del senyal. **No Show HN:** no es pot provar res i Show HN exclou «reading material» ([Show HN](https://news.ycombinator.com/showhn.html), C). Primer comentari teu, escrit per tu | Llest per al 8/1; et preparo els fets, no el text |
| **Indie Hackers** | El nucli del públic: gent amb diversos productes | Molta queixa de la mateixa comunitat per l'autopromoció (S, [fil](https://www.indiehackers.com/post/i-watch-how-ih-is-turning-into-a-marketing-sink-and-i-feel-sad-a107459d92)) | Article en primera persona: «Tinc quatre projectes i un Xen que els mira cada dia; el 6/1 en vam canviar el model a mig cicle» | 9/1 o més tard |
| **r/selfhosted** | Qui vol el que és seu | Té normes pròpies d'autopromoció; no les puc obrir des d'aquí (S) | Prova 2 (migració, fitxer teu) | Obre-les tu |
| **r/LocalLLaMA** | Qui canvia de model sovint | Sense comprovar (S) | Prova 1 (el model és un recanvi) | Obre-les tu |
| **r/SideProject, r/indiehackers** | Persones amb diversos projectes | Sense comprovar (S) | Registre del Xen sobre projectes reals | Després del 26/1, amb el veredicte |
| **Lobsters** | Desenvolupadors exigents | Només amb invitació, i hi ha baneigs documentats per autopromoció ([antonz.org](https://antonz.org/self-promo/), C) | Cap, llevat que algú hi enviï el senyal pel seu compte | Fora |
| **Product Hunt, BetaList** | Llançaments | Demanen alguna cosa per provar | Quan hi hagi provadors | Després del 26/1 |
| **ALIFE 2027** (Praga, 19–23/7/2027) | Vida artificial | Dates d'enviament sense publicar ([alife.org](https://alife.org/conferences/), C) | Article amb les proves i la validació | Després del 26/1 |

### 3.3 Llistes per preparar (abans del 5/1, sense contactar ningú)

1. **Comunitats:** la taula del §3.2, amb les normes que obris tu dels subreddits.
2. **Butlletins i autors que escriuen sobre agents, models locals o *local-first*:** una llista de 10–15, amb l'enllaç d'on han escrit del tema i com es contacta. La faig jo si m'ho demanes; el contacte el fas tu, un per un, després del 8/1 i només amb les proves.
3. **10 co-investigadors (MARCA22):** criteris, no noms: 3 o més projectes vius, repositoris a GitHub, disposat a donar un token de només lectura i a publicar el resultat. La crida va al correu de novetats de febrer, després del veredicte del 26/1 (el CTO ha ajornat els provadors fins aleshores).

### 3.4 Els teus comptes

qtorb.com, LinkedIn i X: amplificador, mai canal principal (la teva regla del 20/12). Com a molt, un enllaç al senyal el 8/1 o més tard.

---

## 4. El primer llançament: 8/1, amb proves

### 4.1 Condicions

- **Porta:** les dues proves han passat (F4 i F5 del CTO) i tu has donat l'OK als dos senyals (SIG12). La PR 75 és a `main` i Marca ha revisat els textos.
- **Si una prova falla:** el senyal es publica igual (SIG6), però no hi ha enviament a HN ni a comunitats. El llançament es fa el dia que la prova torni a passar.
- **El que no es diu:** que es pot tenir un Xen (no hi ha provadors fins després del 26/1), «evoluciona» (MARCA27), cap xifra que no surti dels fitxers de resultats.

### 4.2 Pla del dia i de la setmana

| Dia | Què | Qui |
|---|---|---|
| Dt 5/1 (F3) | El Xen #1 comença sobre els teus projectes. Primera entrada del registre, si el publicador hi és | CTO, automàtic |
| Dc 6/1 (F4) | Prova 1. L'entrada del registre del dia diu que el model ha canviat a mig cicle | CTO |
| Dj 7/1 – Dv 8/1 (F5) | Prova 2. Les entrades d'aquests dos dies diuen a quina màquina s'han fet | Tu i el CTO |
| **Dv 8/1 (F6)** | **Dos senyals a Signals** (amb el teu OK). Post del registre amb l'enllaç. Enviament a HN del senyal de la prova 1, escrit per tu, i el teu primer comentari. Estar-hi 2–3 hores per respondre | Tu |
| Ds 9/1 | Correu de novetats de gener, només a qui ha triat novetats (§4.3) | Tu (envies) |
| Dl 11/1 | Comença la validació de 14 dies (F7). Indie Hackers, r/selfhosted i r/LocalLLaMA, un per dia i només si les normes ho permeten | Tu |
| Dt 26/1 – Dv 29/1 | Veredicte (F9) i senyal (F10). Segon llançament: crida als 10 co-investigadors | GTM prepara, tu publiques |

### 4.3 Correu de novetats de gener

Condicions de la GTM9 i la GTM10: després del dia 13 del Xen de banc (F0 el 21/12), no abans del 2/1, només a qui ha marcat novetats, un al mes, baixa parcial provada. El 9/1 les compleix totes. Remitent **hola@9xadn.com**; respostes a albert@9xadn.com.

Contingut (esquema, no text): les dues proves en dues línies cadascuna, amb l'enllaç a Signals; què ve ara (validació fins al 24/1, veredicte el 26/1); i que encara no es pot tenir un Xen. El text es redacta quan la PR 75 sigui a `main`.

### 4.4 Què et preparo per a HN (fets, no frases)

Les normes prohibeixen el text generat o editat per IA, així que no te l'escric. Et deixo: el títol del senyal tal com surti de Signals; els fets verificables de la prova (què es va canviar, a quina hora, el hash abans i després, on és el fitxer de resultats); i les objeccions previsibles amb la resposta en una línia: «si el model no decideix, per a què serveix?», «quin hash i de què?», «és codi obert?» (la llicència és pendent, S), «per què no un cron amb un LLM?», «què llegeix exactament dels meus repos?».

---

## 5. Esborranys interns (no publicar fins a la PR 75 i la revisió de Marca)

**Bio del compte del registre (anglès)**

```
Xen #1 · 9xADN (working name). It reads four live projects, read-only, and logs what it looked at and why. The model is a spare part. Automated account. https://9xadn.com/en/signals/?o=bluesky
```

**Entrada diària del registre (plantilla, veu A de la MARCA28)**

```
[DATE] · Today I looked at [PROJECT] because [REASON]. [FINDING | Nothing today: looked at N projects.] Proof: [SOURCE]. Model: [anthropic | mistral | none]. Journal: [HASH-12].
```

**Entrada del dia de la prova 1**

```
[DATE] · Model changed mid-cycle: [A] → [B] → none. Same agenda, same findings. Journal: [HASH-12]. Signal: https://9xadn.com/en/signals/?o=bluesky
```

---

## 6. Mesura sense desar l'origen (GTM13)

1. **Comptadors públics de cada lloc:** punts i comentaris a HN; seguidors i republicacions del compte; comentaris a Indie Hackers i Reddit. Són agregats per naturalesa.
2. **Altes confirmades per dia** a MailerLite i **finestres de 48 h** al voltant de cada fet (8/1, 11/1, 29/1). Es diu «va coincidir amb», no «va portar».
3. **`?o=`** a cada enllaç (`hn`, `bluesky`, `indiehackers`, `reddit`, `butlleti`): servirà quan la telemetria el llegeixi (nota al CTO). Avui no desa res.
4. **Recomptes, cap percentatge** amb menys de 20 (GTM2, MARCA12).

---

## 7. Notes per als altres rols

**Per al CTO**

```
GTM (05 v3): el llançament del 8/1 és la publicació de les proves F4 i F5 a Signals (E23). Demano:
1) registre del Xen #1 des del F3: entrada diària des de l'informe, sense model, en primera persona
   (MARCA28 A) i amb el model del dia i l'empremta del diari;
2) publicador de Bluesky que només publica, amb retard per al veto de l'Albert i cap troballa de
   seguretat, credencial ni configuració;
3) que els fitxers de resultats de F4 i F5 tinguin les dades per a les objeccions d'HN (hora del
   canvi, hashos, màquines) i que siguin enllaçables des del senyal;
4) telemetria: pagina_vista llegeix ?o= en llista tancada (hn, bluesky, indiehackers, reddit,
   butlleti, linkedin, x, qtorb; altre valor = altre), agregat.
```

**Per a Marca**

```
GTM (05 v3) espera la PR 75 a main per redactar cap text públic. Demano revisar quan toqui: bio i
plantilles del registre (§5), el correu de novetats de gener (§4.3) i la taula de diferenciació amb
Muse i Grok Bot (§2), que és per a premsa i «Com funciona», no per a anuncis.
```

---

## 8. Decisions proposades (substitueixen les de la v1 i la v2)

### GTM11 · Canals

| Opció | Pros | Contres |
|---|---|---|
| **A. Signals, registre del Xen, llista d'espera i HN el 8/1; comunitats de qui té diversos projectes des de l'11/1** (recomanada) | Tot el que es diu es pot comprovar. No depèn del teu capital social | HN depèn d'un text teu i d'un compte sense historial (C) |
| B. Només canals propis fins al veredicte del 26/1 | Cap risc a comunitats | El 8/1 no arriba a ningú de nou |

### GTM12 · Públic i missatge

**A (recomanada):** públic del §1 i missatges de la MARCA21 en aquest ordre, cadascun amb la seva prova (§2); la taula de Muse i Grok Bot només per a premsa i «Com funciona».

### GTM13 · Mesura

**A (recomanada):** comptadors públics, altes per dia en finestres de 48 h, `?o=` per a la telemetria; cap origen per persona.

### GTM14 · Calendari i correu

**A (recomanada):** pla del §4.2 lligat a les dates del CTO (porta: F4 i F5 passades); correu de novetats el 9/1 amb les proves; crida als 10 co-investigadors després del 26/1.

**Per aprovar-les tal com estan:**

```
GTM11: opció A. GTM12: opció A. GTM13: opció A. GTM14: opció A. Registra-les com a decisions meves.
```

---

## Fonts

- Marca: [PR 75](https://github.com/qtorb/9xadn/pull/75) (MARCA14–MARCA24 aprovades; MARCA25–MARCA32 proposades). CTO: [PR 74](https://github.com/qtorb/9xadn/pull/74) (F3–F10, proves del 6/1 i del 7–8/1). Signals: [06](06_signals.md).
- Meta Muse: [Meta, 8/9/2026](https://about.fb.com/news/2026/09/introducing-muse-personal-ai-agent/). Grok Bot: [xAI, 11/8/2026](https://x.ai/news/introducing-grok-bot).
- Hacker News: [guidelines](https://news.ycombinator.com/newsguidelines.html), [Show HN](https://news.ycombinator.com/showhn.html). Lobsters: [antonz.org](https://antonz.org/self-promo/). ALIFE 2027: [alife.org](https://alife.org/conferences/). Consultats el 20/12/2026.
