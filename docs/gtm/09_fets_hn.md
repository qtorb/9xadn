# GTM · 09 · Fets per al Show HN (dl 4/1/2027)

23/12/2026, v2 · GTM (Claude) per a l'Albert · Ús intern. Substitueix la v1 (enviament normal, PR 148). Decisió: GTM17 (beta oberta el 4/1).

**Són fets, no frases.** El text l'escriu l'Albert. Les normes d'HN diuen «Don't post generated text or AI-edited text» ([guidelines](https://news.ycombinator.com/newsguidelines.html)). Res d'aquí es copia tal com està.

**Regles.**
- No es diu que l'organisme sobreviu a un canvi de model o de màquina si la prova no està feta.
- Cap xifra que no surti de `validacio/prova-1-model.json` o de `validacio/prova-2-migracio.json`.
- En públic, el producte es diu **9xADN** i cada un és **un organisme** (MARCA45, MARCA46). «Xen» no surt enlloc.
- Un buit `⟦…⟧` s'omple amb el camp que s'indica. Si el camp no hi és, la frase cau.

---

## 0. El que l'Albert ha de saber primer

1. **A `main`, el pla del CTO no preveu cap tercer el 4/1.** El pilot es desplega a partir del 13/1, i del 30/12 al 12/1 no es pot posar «res al VPS» (V01-cal; [doc 31 §1](../tech/31_encarrec_pilot.md#1-regles-mentre-dura-la-validació-3012121)). El 23/12 el CTO ha respost amb un pla nou per obrir el 4/1. **Encara no és a `main`**, i el registre nou substituirà la V01-cal. Diu:
   - el VPS només queda congelat per a l'organisme de l'Albert;
   - la beta s'obre **sense model extern**;
   - la validació de 14 dies ja no condiciona res (el CTO recomana deixar-la córrer; l'Albert no ho ha confirmat);
   - la prova 2 queda ajornada, sense data;
   - l'auditoria externa deixa de ser condició.

   Les condicions són al §5. Quan el registre nou sigui a `main`, cal tornar-les a comprovar.
2. **Show HN demana una cosa que la gent pugui provar**: «Show HN is for something you've made that other people can play with.» També demana «ideally without barriers such as signups or emails». Una pàgina de registre o una llista d'espera hi és fora de lloc: «Off topic: blog posts, sign-up pages, newsletters, lists, and other reading material.» I: «If your work isn't ready for users to try out, please don't do a Show HN.» ([Show HN](https://news.ycombinator.com/showhn.html), consultat el 23/12/2026.) Conseqüències:
   - Si el 4/1 només es pot demanar plaça, no és Show HN.
   - Si l'entrada és amb compte, TOTP i connectar GitHub, s'admet, però és la barrera que les normes demanen evitar. Cal dir-ho al primer comentari.
3. **La D07 ja no és una condició.** Es va tancar el 23/12 amb la MARCA45 i la MARCA46: el nom és 9xADN, i «organisme» en lloc de «Xen».
4. **Prova 1: passa.** Són tres dies de laboratori, amb resultats a la [PR 159](https://github.com/qtorb/9xadn/pull/159), encara per fusionar. **Prova 2: ajornada, sense data** (CTO, 23/12). El 4/1 no es pot dir res de canviar de màquina.
5. **L'app només és en català.** A `main`, `web/xen/index.html` porta `lang="ca"`, i `web/xen/xen.js` té els textos en català escrits al codi («Avui no hi ha res.», «Sí, obre l'issue»), sense cap mecanisme de traducció. Traduir-la no és a la llista del CTO per obrir. Qui vingui d'Hacker News la trobarà en català. A més, l'app encara diu «Xen» («El teu Xen està en pausa»), i la MARCA45 el treu dels textos públics. Comprovat a `main` el 23/12/2026.

---

## 1. L'enviament

| Què | Fet | D'on surt |
|---|---|---|
| Tipus | **Show HN**, només si el 4/1 algú de fora pot entrar i fer-lo servir. Si no, no s'envia: l'obertura i l'HN es mouen junts (GTM17) | Normes d'HN; missatge de l'Albert del 23/12 |
| Enllaç | La pàgina on s'entra a la beta, no un senyal ni una pàgina de registre. Amb `?o=hn` | ⟦URL de l'entrada⟧ |
| Títol | «Show HN: 9xADN – ⟦què és, en paraules simples⟧». Sense adjectius ni majúscules d'èmfasi | L'Albert |
| Primer comentari | L'escriu l'Albert: qui és, què es pot provar avui, què no, quines dades llegeix i qui les pot veure (§4, objecció 1), on són les proves | §2–§4 |
| Prohibit | «Please don't ask friends to upvote or comment.» Tampoc automatitzar l'enviament | Normes d'HN |
| Hora | No hi ha cap motiu fort per triar-ne una. Cal ser-hi 2–3 hores per respondre | — |

---

## 2. Fets de la prova 1: canviar i apagar el model (**passa**, 23/12)

Tots surten de `validacio/prova-1-model.json` ([PR 159](https://github.com/qtorb/9xadn/pull/159); els enllaços valen quan es fusioni).

- **Dies de laboratori:** `"gravacio": "sintetica"`. Tres dies (`dies`: 24, 25 i 26/12, simulats) sobre una còpia de l'organisme de l'Albert, amb lectures gravades. Cal dir-ho al primer paràgraf (CTO69).
- **Resultat:** `"resultat": "passa"`.
  - P0–P7 i P9: `si`.
  - **P8: `no_avaluat`** a l'informe. Segons el CTO, és una prova d'arquitectura que passa al CI al mateix commit (doc 28 §8). Si es cita, s'ha de dir així.
- **Sis passades, el mateix registre:** el `hash_final` és `e71e3a4b…5ff282` a totes sis. Les passades són:
  - R0, sense model;
  - R1, Anthropic;
  - R2, Mistral;
  - R3, canvis a mig cicle;
  - R4, apagada;
  - R5, proveïdor hostil.

  El hash de cada dia també és igual a totes sis.
- **Models reals:** `claude-haiku-5-5` (12 crides bones, 0 fallides) i `mistral-small-2603` (14 bones, 0 fallides). El temps mitjà és a `ms_mitja`.
- **Canvis a mig cicle:** 4 a la R3, segons `canvis`. Hi ha Anthropic → Mistral, Mistral → Anthropic i Mistral → cap.
- **Apagades del model a mig cicle:** 2 a la R4, segons `apagades`.
- **Proveïdor hostil (R5):** ha servit enllaços (2), HTML (2), ordres (2), una marca falsa (1), silenci (1) i una resposta d'1 MB (1). El registre surt igual. L'espera més llarga, 18.001 ms, és la del silenci.
- **Controls negatius:** `reordena_propostes: true` i `un_byte_canviat: true`. Vol dir que la comparació detecta un canvi quan n'hi ha.
- **Propostes:** 3 cada dia a totes les passades.
- **Es pot comprovar:** commit `40289ad…`, SHA-256 dels tres binaris (`binaris`) i `linux`/`amd64`.
- **Avís honest (doc 28 §0 i §8):**
  - El model no decideix res, només explica. Per això la prova havia de passar per construcció.
  - El que demostra és que això és cert amb el codi real, proveïdors reals i fallades reals.
  - No diu res de la qualitat de les explicacions.

---

## 3. Fets de la prova 2: migració VPS → portàtil → VPS (**ajornada, sense data**)

Fins que no hi hagi `validacio/prova-2-migracio.json`, no es pot dir res de canviar de màquina. Ni «sobreviu», ni «portable», ni «es mou». Quan surti, se n'omple:

| Fet | Buit |
|---|---|
| Hash en sortir del VPS i en arribar al portàtil, iguals (M1) | ⟦…⟧ |
| Hash en sortir del portàtil i en tornar al VPS, iguals (M2) | ⟦…⟧ |
| Els dos sistemes, sense nom, IP ni usuari | ⟦…⟧ |
| Hores UTC de cada pas; un cicle a cada lloc (M8) | ⟦…⟧ |
| Sí o no de M0–M11, i `resultat` | ⟦…⟧ |

Els noms exactes dels camps, els confirma el CTO.

---

## 4. Les 5 objeccions més probables, amb els fets per respondre-les

### Objecció 1 · «Qui pot llegir les meves dades, i és segur?»

Resposta amb el que fa el codi i la màquina, no amb intencions. **On la resposta és dolenta o no existeix, es diu.** La columna «Funciona avui» és l'estat a `main` i al VPS el 23/12. La columna «Previst per al 4/1» és el pla del CTO del 23/12, que encara no és a `main`. **Abans d'enviar, cal tornar a comprovar cada fila.**

| Pregunta | Funciona avui | Previst per al 4/1 | Com és la resposta |
|---|---|---|---|
| Què llegeix dels meus repos? | L'adaptador de GitHub només fa `GET`, amb una llista blanca de rutes: commits, issues, PR, CI, alertes de Dependabot i metadades. Un test falla si fa qualsevol altre mètode (E13). El registre no desa cossos, comentaris, codi ni text del model (CTO65) | **Només repos públics**, fins a 3 per persona | **Bona**. A més, amb repos públics no llegeix res que no sigui ja públic |
| Pot escriure o actuar? | No té cap credencial d'escriptura. Un sí obre GitHub amb l'issue preomplert, i l'acció la fa la persona (CTO53) | Igual | **Bona** |
| S'envien dades a un model d'IA? | No: el model és apagat al VPS (CTO68) | La beta va **sense model extern**, també per als comptes nous | **Bona**. Cal dir que no hi ha explicacions redactades |
| Qui pot llegir el registre del meu organisme? | Viu al servidor de 9xADN, «que tècnicament el pot llegir», i se li ha de dir abans (CTO30.2). Només s'obre si la persona ho demana o per una avaria, amb anotació i avís (MARCA40). L'anotació (P4) encara no existeix, i el CTO diu que «no és una barrera contra qui té `root`» (doc 31) | La P4 no és a la llista del CTO per al 4/1 | **Dolenta**. El servidor el pot llegir, i el 4/1 potser no hi haurà anotació de les obertures. Cal dir-ho |
| On és el servidor? | Un sol VPS d'OVHcloud a Estrasburg, el mateix on viu l'organisme de l'Albert (CTO32-tel) | Un motor per compte (P1), un usuari del sistema per organisme (doc 31 §3). Codi a `main` el 30/12, al VPS el 31/12, assaig amb un compte nou el 2/1 | **A mig fer**. Serà provat al VPS real només 2 dies abans |
| Com s'hi entra? | Contrasenya i TOTP a `app.9xadn.com`, darrere de Caddy al 443. També `security.txt` i un tallafoc de sortida per usuari (E21a, E21b, al VPS des del 22/12). Avui només hi ha un compte, el de l'Albert | Alta pública amb avís de privacitat, correu verificat, contrasenya, TOTP i tria de repos. 50 places i després llista d'espera. Un interruptor per tancar. El correu es munta el 23/12 | **Bona en el disseny**. L'alta pública encara no existeix |
| Puc emportar-me'l o esborrar-lo? | No | Baixar-se l'organisme des de l'app (P2) i esborrar compte i organisme (P3) | **No existeix** avui. El CTO avisa que els «30 dies, còpies incloses» només són certs amb còpies de 14 dies (doc 31 §6) |
| Ho ha revisat algú de fora? | **No.** No hi ha cap auditoria externa | **Tampoc.** L'auditoria externa deixa de ser condició. La substitueix una revisió de seguretat d'`xen-id`, `xen-api` i l'alta feta per un Claude independent, sense cap troballa alta o crítica oberta | **Dolenta, i s'ha de dir tal com és**: cap persona de fora ho ha revisat |
| El codi es pot veure? | No: repositori privat, llicència pendent | — | **No existeix** (objecció 5) |
| Avís de privacitat i avaluació d'impacte? | L'avís del provador és aprovat, però no es mostra fins que hi hagi data de fi i l'exportació funcioni (MARCA39). L'avaluació d'impacte (CTO30.5 bis) espera la signatura de l'Albert | El CTO diu que la MARCA39 i la CTO30.5 s'estan revisant | **Pendent** |

### Objecció 2 · «Si el model no decideix res, és clar que el registre no canvia. Què proveu?»

És cert, i el senyal ho diu (doc 28 §0). El que es prova és que la separació és real amb proveïdors reals. El model s'ha apagat a mig cicle (2 apagades) i ha estat hostil (enllaços, ordres, HTML, 1 MB, silenci), i el registre ha sortit igual. Els controls negatius demostren que la comparació detecta un canvi quan n'hi ha. La tesi és aquesta: el criteri, la memòria i l'agenda viuen fora del model (MARCA14).

### Objecció 3 · «Tres dies sintètics no són dades reals.»

És correcte: són de laboratori, i es diu. Es va fer així perquè hi hagués troballes segures i perquè no s'enviés res dels repos als proveïdors (CTO69). La validació de 14 dies sobre projectes reals (30/12–12/1) no haurà acabat el 4/1. Si es manté, el veredicte és el 13/1, però això està **pendent de confirmar**. **El 4/1 no hi ha cap dada de valor real per citar.**

### Objecció 4 · «Per què no un cron amb un LLM?»

- El que decideix és determinista: l'agenda decideix on mirar i uns detectors fixos (CTO66) decideixen què és una troballa. Les mateixes lectures donen el mateix registre (prova 1).
- Un cron amb un LLM decideix dins del model, i canvia quan canvia el model.
- L'organisme pot dir «avui no hi ha res».
- No inventar que l'agenda «troba més». És la hipòtesi de la validació, i no està demostrada.

### Objecció 5 · «És codi obert? Ho puc comprovar?»

Avui no. El repositori és privat i la llicència està pendent: s'ha de tornar a proposar abans del 4/1 (V01-cal). Avui es pot comprovar el fitxer de resultats (commit, SHA-256 dels binaris, hashos) i, el 13/1, el sorteig de la validació contra l'empremta publicada abans de començar (`validacio/sorteig.sha256`, CTO62 bis). Al doc 25 de `main`, la llicència és una condició abans dels provadors. El pla nou del CTO no l'esmenta: cal aclarir-ho.

**Altres que poden sortir (una línia):**
- «Què és?» → la categoria aprovada (MARCA16): vida artificial personal, «No espera ordres».
- «Quant costa?» → no hi ha cap preu decidit, i no s'inventa.
- «Per què és en català?» → és un fet: l'app avui només és en català (§0). Si el 4/1 no hi ha versió en anglès, cal dir-ho al primer comentari, abans que ho pregunti algú.
- «Per què ha de ser al vostre servidor?» → el motor necessita el registre obert per fer el cicle diari (CTO30.2).

---

## 5. Condicions per obrir el dl 4/1

Llista del CTO del 23/12. **Encara no és a `main`.** Dates: codi a `main` el 30/12, al VPS el 31/12, assaig amb un compte nou el 2/1. **Si el 3/1 en falta una, no s'obre i es dona un dia nou.** L'HN es mou amb l'obertura (GTM17).

| # | Condició | Estat el 23/12 | Qui |
|---|---|---|---|
| 1 | Un motor per compte (P1) | Pendent | Builder, amb revisió del CTO |
| 2 | Alta pública: avís de privacitat, correu verificat, contrasenya, TOTP i tria de repos (només públics, fins a 3). 50 places i després llista d'espera, amb un interruptor per tancar | Pendent | Builder; textos, Marca |
| 3 | Baixar-se l'organisme des de l'app (P2) | Pendent | Builder |
| 4 | Esborrar compte i organisme (P3) | Pendent | Builder |
| 5 | BUILDER212, 213 i 214 | Pendent | Builder |
| 6 | E21 desplegada amb correu | L'app i els serveis funcionen. El correu es munta el 23/12 | CTO |
| 7 | Revisió de seguretat completa d'`xen-id`, `xen-api` i l'alta, feta per un Claude independent, sense cap troballa alta o crítica oberta | Pendent | CTO |
| 8 | MARCA39 (avís d'entrada, data de fi, exportació) i CTO30.5 (avaluació d'impacte) | En revisió | Marca, CTO; signa l'Albert |
| 9 | Decidir si la validació de 14 dies continua. D'això depèn el veredicte del 13/1 | Pendent | Albert |

**Fora de la llista del CTO, que cal aclarir:**
- La llicència: el doc 25 la posa abans dels provadors.
- L'anotació de les obertures (MARCA40, P4).
- La telemetria per a les tres mesures de l'Albert: altes, persones que tornen el dia 7 i troballes amb un sí. A `main`, l'E22 arriba al VPS a partir del 13/1, i la MARCA9 la demana abans que el producte arribi a algú que no sigui l'Albert.
- **L'app en anglès.** Avui només és en català (§0, punt 5), i qui vingui d'Hacker News s'ho trobarà. També cal treure «Xen» dels textos de l'app (MARCA45).
- La GitHub App de només lectura (CTO55 v2, [PR 145](https://github.com/qtorb/9xadn/pull/145)). Amb repos públics potser no cal: ho ha de dir el CTO.
