# 14 · E14 · Falta un disseny: graf de projectes i contracte `Trajectory` v2 (proposta del Builder per al CTO)

20/12/2026 · Builder (Claude) · Estat: **proposta per decidir**. Només docs. Aquí no hi ha cap decisió BUILDER: la que es triï ha de ser del CTO (contracte) i d'Albert (aprovació).

## Per què no començo l'E14 directament

El doc 25 diu que el motor `explore` «serveix» per a un graf de projectes (CTO50 A). El codi, però, està lligat a Wikidata en més punts dels que el pla preveu, i el contracte `Trajectory` v2 (CTO13) encara no està escrit. AGENTS.md demana un disseny aprovat abans de construir, i la v2 és un format congelat. Si la decideixo jo i després canvia, s'han de refer el diari, la `.9x` (E17) i les proves.

**On el motor depèn de Wikidata:**

| Peça | Què suposa |
|---|---|
| Identificadors | Els nodes són `Q…` i les relacions són `P…` (`explore/observation.go`) |
| Porta dels candidats | Cal una etiqueta en `ca`, `es` o `en`. `Wikis > WikisCap` el veta com a *hub*, i també es vetaven les classes «meta» (`engine.go:162`) |
| Troballa | Ha de tenir una descripció i un article de Wikipedia en una llengua acceptada (`engine.go:285`, `replay.go:417`) |
| Puntuació | `Hub` surt dels sitelinks (`engine.go:206`). `Rel` i `Str` surten de l'estructura de Wikidata |
| Regles | Les taules v1, v2 i v2-control porten llistes de propietats, *hubs* i classes de Wikidata, i tenen el hash congelat |

## Opcions

| Opció | Què és | Pros | Contres | Dies |
|---|---|---|---|---|
| A · Fer passar els projectes per Wikidata | Els nodes de GitHub reben `Q` sintètiques (per ordre d'aparició, amb una taula de correspondències). Les relacions reben `P` reservades. El títol va a l'etiqueta `en`. Es fa una taula de regles nova | El motor gairebé no es toca | Les dades menteixen: Q falses i una etiqueta en «anglès» que no ho és. La porta de troballa (descripció i article) no té sentit. *Hub* i Wikis no volen dir res. Més endavant costa de desfer | 2 |
| **B · `Trajectory` v2 amb nodes genèrics, i el mateix algorisme amb una taula de regles `projectes-v1`** | Els nodes tenen un identificador propi, p. ex. `gh:qtorb/9xadn/issue/12`. Les relacions tenen nom (`issue_de`, `pr_de`, `execucio_de`, `alerta_de`, `cita_fitxer`…). El títol és text no fiable, que no decideix res. La taula `projectes-v1` desactiva els factors de Wikidata (porta de llengua, *hub*, Wikis, article). Els detectors (paquet nou `detect`, pur) llegeixen les observacions del cicle i escriuen esdeveniments `proposta`. Els validadors i la reproducció trien el camí segons `Version`, i el v1 no canvia gens | El model és honest. El banc de Wikidata continua igual, amb els seus vectors CTO13. L'agenda continua sent el motor | Toca el motor (validadors, porta i troballa, segons la taula). Més feina i més risc per al v1, que es controla amb els vectors congelats | 3–4 |
| C · Sense motor: detectors sobre una llista i una agenda que només prioritza amb pressupost | Simple | Contradiu la CTO50 A: no hi ha cap agenda pròpia per comparar a cegues amb la llista fixa | 1,5 |

**Recomanació del Builder: B.** És l'única que manté la hipòtesi principal (agenda pròpia contra llista fixa) sense posar dades falses al diari.

## Què hauria de fixar el contracte v2 (sigui quina sigui l'opció)

1. **Capçalera.** `Version: 2`. També el tipus de graf (`projectes`), la llista de fonts i repos que el Xen pot llegir, i la taula de regles i de detectors, amb els seus hashos.
2. **Esdeveniments nous:**
   - `mode`: és el primer del cicle, `agenda` o `llista`. El sorteig dels dies (CTO62) es desa a part, abans del dia 1.
   - `proposta`: el detector i la seva versió, el node, els hashos de l'evidència, la plantilla (`issue` o `encarrec`) i els camps que s'hi omplen de manera determinista.
   - `resposta`: `si`, `no_ara` o `soroll`, amb `Ref` a la proposta. Distingeix «no, ara no» de «soroll», com demana la CTO62.
3. **«Avui no hi ha res»:** un `sense_troballa` amb el motiu `cap_detector`.
4. **Observacions:** cada resposta d'una font queda retallada als camps que fan servir els detectors, i es guarda pel seu hash, com ara. El cos sencer de la resposta no s'hi guarda. El text del model no hi entra mai (CTO52).
5. **Límit de troballes:** com a molt 3 propostes per cicle (R1).
6. **Detectors de la primera onada**, amb un vector cadascun:
   - el CI de la branca principal en vermell des de fa més de N hores;
   - una alerta de Dependabot alta o crítica oberta;
   - una PR oberta sense activitat des de fa més de N dies;
   - un issue que cita un fitxer que ha canviat.

   Els valors de N els fixa el CTO, i han de ser conservadors (R1).

## Què demano

- **Al CTO:** que triï l'opció i escrigui el contracte v2 (o que validi aquest esquema), amb els llindars dels detectors.
- **A Albert:** que l'aprovi. Mentrestant, faig l'**E17** (`.9x` v2), que porta qualsevol diari dins i no depèn d'aquest contracte.
