# GTM · 09 · Fets per al Show HN de la beta al navegador

23/12/2026, v3 · GTM (Claude) per a l'Albert · Ús intern. Substitueix la v2: aquella era per a una beta amb compte el 4/1.

**Són fets, no frases.** El text l'escriu l'Albert. Les normes d'HN diuen «Don't post generated text or AI-edited text» ([guidelines](https://news.ycombinator.com/newsguidelines.html)). No es copia res d'aquí.

**Regles:**
- Cap xifra que no surti d'un fitxer de resultats o d'una comprovació d'aquest document.
- No es diu que l'organisme sobreviu a un canvi de model si no es diu que són dies de laboratori. Del canvi de màquina, res.
- En públic: 9xADN i «organisme», mai «Xen» (MARCA45, MARCA46).
- **La beta amb compte no està oberta.** El 23/12, `app.9xadn.com/beta` no és oberta i la web diu «aiming for 28 December». Fins que obri no s'anuncia, i al Show HN només com a futur (§6).

**Data del Show HN: pendent que l'Albert la confirmi.** Ara es proposa avui, 23/12, o un altre dia. La PR 191 la manté el 4/1.

---

## 0. El que l'Albert ha de saber primer

1. **Aquesta beta sí que encaixa amb Show HN.**
   - Les normes diuen «Show HN is for something you've made that other people can play with» i «ideally without barriers such as signups or emails» ([Show HN](https://news.ycombinator.com/showhn.html), consultat el 23/12/2026).
   - La beta al navegador no demana compte, ni correu, ni instal·lar res.
   - No s'ha d'enllaçar la portada amb el formulari de la llista d'espera: «Off topic: … sign-up pages». L'enllaç és `https://9xadn.com/beta/`.
2. **La limitació més gran per a HN: GitHub permet 60 peticions per hora i per IP sense compte.**
   - Cada repo en gasta entre 6 i 13: 11 per a caddyserver/caddy a la meva prova, i 6–13 segons la verificació del Builder.
   - Això dona uns 5–10 repos per hora des d'una mateixa IP.
   - A la meva segona tanda de proves, des d'una IP compartida, el tercer repo ja va sortir així: «GitHub allows 60 requests an hour without an account, and they are used up. Try again after 10:28 AM.»
   - Des d'una oficina o una VPN compartida, la gent d'HN ho trobarà.
3. **No hi ha cap mesura a la beta al navegador.**
   - La CSP només deixa connectar amb el mateix origen i `api.github.com`, i no hi ha cap analítica.
   - No es poden comptar els retorns ni els sís d'aquesta beta.
   - Les tres xifres de l'Albert (altes, tornen el dia 7, sís) només sortiran de la beta amb compte ([GTM 12](12_xifres_beta.md)).
   - D'HN, només es podran comptar els punts i els comentaris del fil i les altes a la llista d'espera.
4. **L'idioma.** La beta és en anglès, castellà i català. Tria segons `?l=`, la preferència desada o l'idioma del navegador, i si no n'hi ha cap, en anglès. Comprovat: sense paràmetre, `lang="en"` i el text en anglès. A la beta al navegador, «Xen» no surt al text visible (verificació del CTO).
   L'app de la beta amb compte (`web/xen/`) només és en català i encara diu «Xen». La MARCA45 en treu el nom dels textos públics, de manera que s'ha d'arreglar abans d'obrir aquella beta. Aquí no compta.
5. **El codi no és públic.** `qtorb/9xadn` és privat, i la llicència està pendent. A la pàgina hi ha `llicencies.txt`, que és de dependències. La gent d'HN demanarà el codi (objecció 5).

---

## 1. L'enviament

| Què | Fet |
|---|---|
| Tipus | Show HN. Es pot provar sense registre |
| Enllaç | `https://9xadn.com/beta/?o=hn`. Sense `?l=`: l'idioma l'agafa del navegador i, si no, l'anglès |
| Títol | «Show HN: 9xADN – ⟦què fa, en paraules simples⟧». L'escriu l'Albert, sense adjectius |
| Primer comentari | L'Albert: qui és, què fa en dos minuts (§2), què surt del navegador (§3), què no fa (§4), el límit de GitHub (§0.2) i què ve després (§6) |
| Prohibit | «Please don't ask friends to upvote or comment.» Tampoc automatitzar l'enviament |
| Hora | Cap motiu fort per triar-ne una. Estar-hi 2–3 hores per respondre |

---

## 2. Què pot fer algú en dos minuts

Ho he provat el 23/12 cap a les 10:20 UTC amb Chromium sense pantalla, a 1200 px i a 360 px, contra la web publicada.

1. Obre `9xadn.com/beta/` i escriu un repositori públic de GitHub, `propietari/nom` o l'URL sencer.
2. El navegador es baixa el motor, un WebAssembly de 3,4 MB comprimit, i el fa anar a la pàgina.
3. **En uns 4 segons** surt el resultat. Exemple real, caddyserver/caddy:
   - «3 things to do»: tres PR obertes, no esborrany, sense moviment des de fa 7 dies o més, cadascuna amb l'enllaç a GitHub;
   - «It read 8 commits, 8 issues, 30 PRs and 18 CI runs, with 11 requests to GitHub»;
   - «What it looked at»: la llista del que ha mirat, amb enllaços.
4. Per a cada troballa hi ha «Yes» i «No». Un «Yes» obre `github.com/<repo>/issues/new` amb el títol i el text omplerts, o copia l'encàrrec al porta-retalls. L'issue el desa la persona, amb el seu compte de GitHub, si vol.
5. Si no hi ha res, ho diu: «Nothing to propose today.»
6. **Un cicle al dia.** Si es torna l'endemà al mateix navegador, continua des d'on era: «from now on it chooses its own path» (mode agenda, segons la verificació del Builder).
7. «Erase everything and start again» ho esborra tot amb dos tocs.

**Què detecta** (detectors fixos, CTO66):
- un CI de la branca principal en vermell des de fa almenys un dia;
- una PR oberta i no esborrany sense canvis en 7 dies o més;
- un issue que esmenta un fitxer que un commit ha canviat després de l'última actualització de l'issue;
- una alerta de dependència alta o crítica. Aquesta no surt mai a la beta: veure §4.

**Què ha fallat a la meva prova:**
- **El límit de GitHub** (§0.2). Al tercer repo de la segona tanda va sortir el missatge del límit, amb l'hora per tornar-ho a provar. No s'ha desat res i la pàgina no s'ha trencat.
- **Repo privat o inexistent:** «GitHub cannot find this repository. It may be private or have another name.» És correcte, i no diu si existeix.
- **Un error vermell a la consola:** un 401 de `/dependabot/alerts`. És esperat, perquè sense permís no es pot llegir, i la pàgina ho explica. Algú que obri les eines de desenvolupador el veurà.
- **No ho he provat** en Safari, Firefox ni un mòbil de veritat. El Builder tampoc: a la seva verificació hi diu `not_run`.

---

## 3. Què surt del navegador i què veu GitHub

Comprovat amb el registre de peticions de la pàgina i amb el codi de `web/beta/beta.js` a `main`.

| Cap a | Què | Fet |
|---|---|---|
| `9xadn.com` | La pàgina, els estils, els textos i el motor (8 peticions) | Static, a GitHub Pages. Cap petició porta el repo ni cap resultat |
| `api.github.com` | Només `GET`: el repo, commits, PR obertes, issues oberts, execucions del CI i alertes de Dependabot (11 peticions per a caddy) | La CSP diu `connect-src 'self' https://api.github.com`, i cap altre host és possible |
| Cap altre | Res | La meva prova ho confirma: només aquests dos hosts |

**Què veu GitHub:** la IP de la persona, el seu navegador (`User-Agent`) i quins repos consulta. El navegador també envia la capçalera `Origin` de la pàgina, com a qualsevol petició entre orígens. El `Referer` surt buit. No s'envia cap credencial.

**Què veu 9xADN:** les peticions a GitHub Pages, és a dir la pàgina i el motor. No veu quin repo s'escriu, ni el resultat, ni les respostes. El registre es desa a l'IndexedDB del navegador (`9xadn-beta`).

**Què veu un tercer:** res. No hi ha analítica, ni galetes de seguiment, ni scripts d'un altre domini.

**Text hostil:** els títols d'issues i PR entren sempre com a text i mai com a HTML. Els enllaços només poden anar a `https://github.com`. El CTO ho va provar el 23/12 amb títols hostils i text `javascript:`: no es va executar res.

---

## 4. Què no fa

- **No treballa sol cada dia.** Només fa el cicle quan obres la pàgina, un cop al dia com a màxim. La beta amb compte ho farà (§6).
- **Un sol repositori per organisme,** i només públic.
- **No llegeix alertes de dependències:** cal el permís del propietari.
- **No escriu res a GitHub.** No té cap credencial. Un «Yes» obre un formulari de GitHub, i el desa la persona.
- **No fa servir cap model d'IA.** Les explicacions són plantilles fixes.
- **No es pot baixar el registre** des de la beta al navegador. Viu en aquell navegador, i si el navegador l'esborra, es perd.
- **No compta res** (§0.3).

---

## 5. Les 5 objeccions més probables, amb els fets

### Objecció 1 · «Qui pot llegir les meves dades, i és segur?»

Aquí la resposta canvia molt respecte de la beta amb compte. Només repos públics, i tot passa al navegador.

| Pregunta | Fet | Com és la resposta |
|---|---|---|
| Què llegiu dels meus repos? | Només dades públiques, amb `GET` i sense credencials, directament del navegador a `api.github.com` | **Bona** |
| Veieu quin repo poso? | No. Cap petició a 9xADN porta el repo ni el resultat (§3) | **Bona** |
| On es desa? | A l'IndexedDB del navegador de la persona. No hi ha servidor de 9xADN al mig | **Bona** |
| Qui més ho veu? | GitHub veu la IP, el navegador i quins repos es consulten (§3). La pàgina ho diu: «GitHub sees those requests and your IP address» | **Bona**, i dita |
| Pot escriure o executar alguna cosa? | No té credencials. No executa res del que llegeix. El text entra sempre com a text, i els enllaços només van a github.com | **Bona** |
| Ho ha revisat algú de fora? | **No.** No hi ha cap auditoria externa, i la pàgina d'estat ho diu: «There hasn't been one yet». El CTO va fer una revisió amb títols hostils, i el Builder, tests i Chromium real | **Dolenta**. S'ha de dir tal com és |
| Puc veure el codi? | No: el repo és privat i la llicència està pendent. El JavaScript de la pàgina es pot llegir. El motor és WebAssembly compilat | **Dolenta** per a qui vulgui comprovar-ho |

**La beta amb compte és diferent, i s'ha de dir si surt.** Viurà al servidor de 9xADN, «que tècnicament el pot llegir» (CTO30.2), i tampoc no tindrà cap auditoria externa ([PR 191 §3.1](https://github.com/qtorb/9xadn/pull/191)).

### Objecció 2 · «Agents die when the model changes? Letta conserva la memòria quan es canvia el model.»

És previsible: la portada diu «Agents die when the model changes», i el senyal que hi surt a sota diu «Letta builds agents that keep their memory when the model is swapped». Fets per respondre:
- La tesi parla de qui decideix, no només de la memòria. A 9xADN, el criteri, l'agenda i la memòria són fora del model, i a la beta no hi ha model.
- Letta havia fet un format obert per moure agents (`.af`) i el va treure dels seus productes el 2026. Ho diu el mateix senyal, corregit el 22/12.
- La prova 1 (`validacio/prova-1-model.json`, [PR 159](https://github.com/qtorb/9xadn/pull/159)) es va fer amb tres dies de laboratori. En sis passades, amb Anthropic, Mistral, canvis a mig cicle, apagades i un proveïdor hostil, el registre és el mateix: `hash_final` `e71e3a4b…5ff282` a totes sis.
- **La frase de la portada, dita en absolut, no s'aguanta.** «Agents die» és massa general davant de Letta. Si l'Albert la fa servir a HN, li ho tiraran en cara. Ho pot dir d'una altra manera o reconèixer Letta d'entrada.
- **Una dada desfasada a la portada:** el senyal diu «The test … is on 24 December», i es va fer el 23/12.

### Objecció 3 · «És un linter de PR velles. Per què "organisme"?»

- Avui fa poc: quatre detectors fixos i un cicle al dia, sense model. És la beta.
- El que el diferencia és que **tria on mirar**. Des del segon dia ho fa en mode agenda, i deixa escrit cada pas en un registre que es pot reproduir. Diu «avui no hi ha res» quan no hi ha res.
- La hipòtesi que l'agenda pròpia troba més que una llista fixa és la validació de 14 dies (CTO62). **Encara no està demostrada.** No s'ha de dir que «troba més».
- «Vida artificial personal» és la categoria (MARCA16). A HN pot sonar a màrqueting. Els fets anteriors són el que la sostenen.

### Objecció 4 · «El límit de 60 peticions per hora. No funciona.»

- Cert: sense compte, GitHub dona 60 peticions per hora per IP, i cada repo en gasta 6–13 (§0.2).
- La pàgina diu l'hora en què es podrà tornar a provar, i no desa res.
- No hi ha cap solució dins la beta al navegador, perquè no demana cap token.

### Objecció 5 · «El codi és obert? Com sé que fa el que dieu?»

- No és obert: el repo és privat i la llicència està pendent.
- Es pot comprovar sense el codi:
  - les peticions de xarxa des de les eines de desenvolupador del navegador;
  - la CSP de la pàgina, que només permet `self` i `api.github.com`;
  - `beta.js`, que es pot llegir.
- La prova del model té commit i SHA-256 dels binaris al fitxer de resultats.
- El 13/1, si la validació continua, es podrà comprovar el sorteig contra l'empremta publicada (`validacio/sorteig.sha256`, CTO62 bis). Està pendent de confirmar.

**Altres que poden sortir (una línia cada una):**
- «Per què WebAssembly de 3,4 MB?» → és el mateix motor en Go que fa anar l'organisme de l'Albert al servidor.
- «Repos privats?» → no. La beta amb compte només admetrà repos públics (doc 33), i els privats amb GitHub App vindran després.
- «Quant costa?» → no hi ha preu decidit.

---

## 6. La beta amb compte (futur, no s'anuncia com a oberta)

| Què | Estat el 23/12 |
|---|---|
| Objectiu | 28/12, segons la web. 50 places, fins a 3 repos públics, i un organisme que treballa sol cada dia ([doc 33](../tech/33_encarrec_beta.md)) |
| On viu | Al servidor de 9xADN, que el pot llegir (CTO30.2) |
| Què falta | Llista de la [PR 191 §2](https://github.com/qtorb/9xadn/pull/191): l'alta pública (B3), triar repos (B4), esborrar (B6) i el desplegament amb l'assaig (B9). Encara no són a `main` |
| Auditoria externa | Cap. La pàgina d'estat diu «To be done while the beta is open» |
| App | Només en català, i encara diu «Xen» (`web/xen/`) |

Si el Show HN surt abans que obri, es pot dir com a pla en una línia. Sense data, o amb la de la web dita com a objectiu.
