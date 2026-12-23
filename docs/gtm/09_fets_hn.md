# GTM · 09 · Fets per a Hacker News (dl 4/1/2027)

23/12/2026 · GTM (Claude) per a l'Albert · Ús intern. **Són fets, no frases.** El text de l'enviament i dels comentaris l'escriu l'Albert: les normes d'HN diuen «Don't post generated text or AI-edited text» ([guidelines](https://news.ycombinator.com/newsguidelines.html)). Res d'aquí es copia tal com està.

**Regles (GTM14 v2 i missatge de l'Albert del 23/12).** Un sol tret el 4/1. Abans, la **D07 resolta** (avui és pendent al registre). Cap xifra que no surti de `validacio/prova-1-model.json` o `validacio/prova-2-migracio.json`. No es diu que es pot tenir un Xen fins que hi hagi pilot. Els buits `⟦…⟧` s'omplen amb el camp del fitxer que s'indica, i si el camp no hi és, la frase cau.

---

## 1. L'enviament

| Què | Fet | D'on surt |
|---|---|---|
| Tipus | Enviament normal d'un enllaç. **No Show HN**: no hi ha res per provar i Show HN deixa fora la «reading material» ([Show HN](https://news.ycombinator.com/showhn.html)) | Normes d'HN |
| Enllaç | El senyal de la prova 1 a Signals, en anglès, amb `?o=hn` | ⟦URL del senyal⟧, quan el fil de Signals el publiqui |
| Títol | El títol original del senyal, sense adjectius ni majúscules d'èmfasi, sense el nom del lloc. Si és enganyós, se'n tria un de descriptiu, no un de més atractiu | ⟦títol del senyal en anglès⟧ |
| Primer comentari | Escrit per l'Albert: qui és, per què ho fa, què prova i què no, on hi ha les dades | §2 i §3 |
| Prohibit | Demanar vots o comentaris a ningú («Don't solicit upvotes, comments, or submissions») | Normes d'HN |
| Hora | Sense motiu fort per a cap hora. Estar-hi 2–3 hores per respondre | — |

---

## 2. Fets de la prova 1: canviar i apagar el model (el 23/12 o el 24/12, senyal el 26/12, o el 28/12 si la prova 2 va a la reserva)

**El que és cert per disseny** (es pot dir sense xifres):

- Cap model de llenguatge decideix res al Xen. Decideixen un motor determinista (on mirar: l'agenda) i uns detectors fixos (què és una troballa). [D11, CTO50, CTO66]
- El model només redacta l'explicació d'una troballa ja decidida. Corre en un procés a part (`xen-explica`), sense accés al registre del Xen. El seu text es desa fora del registre i no entra al hash. [CTO52, doc 28 §2]
- Proveïdors provats: Anthropic i Mistral, i el mode sense model. [CTO52]
- **Els tres dies de la prova són de laboratori:** identitat, memòria i criteri reals del Xen #1, sobre lectures sintètiques gravades. Cal dir-ho al primer paràgraf. [CTO69]
- **Avís honest del CTO:** com que el model no decideix res, la prova hauria de passar per construcció. El que demostra és que això és cert amb el codi real, proveïdors reals i fallades reals. [doc 28 §0]

**Què es va fer** (sis passades dels mateixos tres dies, cadascuna des de la mateixa còpia):

| Passada | Model | Fet que s'omple |
|---|---|---|
| R0 · control | Cap | `passades[nom=R0].hash_final` = ⟦…⟧ |
| R1 | Anthropic | `hash_final` = ⟦…⟧; model que diu la resposta: `proveidors[].model` = ⟦…⟧ |
| R2 | Mistral | `hash_final` = ⟦…⟧; `proveidors[].model` = ⟦…⟧ |
| R3 · canvi a mig cicle | Anthropic → Mistral → cap | `hash_final` = ⟦…⟧; hores UTC de cada canvi: `canvis[].hora` = ⟦…⟧ |
| R4 · apagada | `SIGKILL` del procés del model | `hash_final` = ⟦…⟧; hores: `apagades[].hora` = ⟦…⟧ |
| R5 · model hostil | Servidor que retorna ordres, HTML, enllaços, marques falses, 1 MB i silenci | `hash_final` = ⟦…⟧; comportaments servits: `hostil` = ⟦…⟧ |

**Resultat:** `resultat` = ⟦passa | falla | invalida⟧. Criteris P0–P9: `criteris` = ⟦sí/no de cadascun⟧. Si alguna cosa no és «sí», `motius` = ⟦…⟧ i es diu tal com és.

**Fets que es poden enllaçar:** commit `commit` = ⟦…⟧; SHA-256 dels binaris `binaris` = ⟦…⟧; sistema `sistema`/`arquitectura` = ⟦…⟧; `gravacio` = «sintetica» (sempre); controls negatius `controls_negatius` = ⟦…⟧ (demostren que la comparació sap dir «no»).

**Què no es diu:** cap nom de màquina, IP, usuari ni clau (no són al fitxer). Cap text de les explicacions. Cap xifra de crides o temps si no surt de `proveidors[]`.

---

## 3. Fets de la prova 2: migració (23–25/12, senyal el 26/12; si va a la reserva del 26–28/12, tots dos senyals el 28/12)

**El que és cert per disseny:**

- Es mou el **Xen de veritat** (no una còpia): VPS → portàtil amb Windows → VPS. Un cicle de vida a cada lloc, en dies seguits; les dates surten de les hores UTC del fitxer. [CTO70, V01-cal, doc 29 §0]
- Mai dos Xens alhora: abans de marxar es posa en pausa, i la versió del VPS no llegeix res mentre és fora. [doc 29 §1]
- El fitxer que viatja (`.9x`) és xifrat i no porta cap secret de la màquina. [doc 29 M6]
- Al portàtil s'hi fa un sol cicle i després s'hi esborra tot (condició de l'Albert). [CTO70]

**Fets que s'omplen de `validacio/prova-2-migracio.json`** (el format el fixa el CTO; els camps exactes, a confirmar amb ell):

| Fet | Buit |
|---|---|
| Hash del registre al VPS en sortir (M1) | ⟦…⟧ |
| Hash a l'arribada al portàtil (M1) | ⟦…⟧, ha de ser igual |
| Hash al portàtil en tornar (M2) i a l'arribada al VPS | ⟦…⟧, han de ser iguals |
| Els dos sistemes (sense nom, IP ni usuari) | ⟦…⟧ |
| Hores UTC de cada pas | ⟦…⟧ |
| Un cicle, i només un, el 26, el 27 i el 28 (M8) | ⟦…⟧ |
| Sí o no de M0–M11 | ⟦…⟧ |

---

## 4. Les 5 objeccions més probables, amb els fets per respondre-les

| # | Objecció previsible | Fets per a la resposta (l'Albert la redacta) |
|---|---|---|
| 1 | **«Si el model no decideix res, és clar que el hash no canvia. Què proveu?»** | És cert, i el senyal ho diu (doc 28 §0). El que es prova és que la separació és real al codi en producció: el model en un procés aïllat, sense accés al registre (P8, prova d'arquitectura); apagat de cop a mig cicle (R4) i hostil (R5) sense que el cicle falli (P5); cap rastre del model a la memòria (P6). La tesi és justament aquesta: el que el Xen és viu fora del model. ⟦criteris P5, P6, P8 del fitxer⟧ |
| 2 | **«Tres dies sintètics no són dades reals.»** | Correcte: són de laboratori i es diu (CTO69). Es va triar així perquè hi hagués troballes segures i perquè no s'enviés res dels repos als proveïdors. La identitat, la memòria i el criteri sí que són els del Xen #1 real. La prova 2 sí que es fa amb el Xen real i un cicle real a cada màquina. La validació de 14 dies sobre projectes reals (30/12–12/1) és la següent, amb veredicte el 13/1 |
| 3 | **«Què llegeix dels meus repos? Pot escriure?»** | Només lectura: un token *fine-grained* de només lectura, limitat als repos que tria la persona, caducitat 90 dies; mai credencials d'escriptura (CTO51). L'adaptador de GitHub només fa `GET` sobre una llista blanca de rutes, i una prova falla si intenta qualsevol altre mètode (E13). El registre no desa cossos, comentaris, codi ni text del model (CTO65). Les accions, si n'hi ha, les fa la persona |
| 4 | **«Hash de què? Què vol dir byte a byte?»** | És el SHA-256 de `trajectory.json`, el registre sencer del Xen (identitat, esdeveniments, agenda, propostes). Reproduir els mateixos dies des de zero, sense xarxa, dona el mateix fitxer (P4, M3). Les explicacions del model són un fitxer a part i no hi entren. ⟦hashos del §2 i del §3⟧ |
| 5 | **«És codi obert? Ho puc comprovar jo?»** | Avui no: la llicència és pendent i el repositori és privat. El que es pot comprovar avui són els fitxers de resultats publicats (commit, SHA-256 dels binaris, hashos) i, el 13/1, el sorteig de la validació contra l'empremta publicada abans de començar (`validacio/sorteig.sha256`, CTO62 bis). Si l'Albert vol, pot dir quan es decidirà la llicència, però no una data que no estigui decidida |

**Altres que poden sortir (una línia):** «per què no un cron amb un LLM?» → perquè el criteri, la memòria i l'agenda no han de viure dins d'un model que canvia (MARCA14). «Què és un Xen?» → la definició aprovada (MARCA16): vida artificial personal; «No espera ordres». «Com el faig servir?» → encara no es pot: no hi ha pilot fins després del veredicte (13/1).

---

## 5. Abans del 4/1, comprovar

- [ ] D07 resolta (nom comercial) i el títol del senyal amb el nom definitiu.
- [ ] Les dues proves superades. Si alguna ha fallat, no hi ha enviament (GTM14 v2).
- [ ] Els dos fitxers de resultats a `validacio/` i enllaçables des del senyal.
- [ ] Cada ⟦…⟧ d'aquest document omplert o la frase treta.
- [ ] Cap paraula de la llista evitada (MARCA27) a cap text.
