# Prompt de triangulació

Per contrastar la comparació amb altres models (ChatGPT, Gemini, Grok, Mistral, DeepSeek…).

## Com fer-ho

1. Obre un xat nou amb el model.
2. Copia el bloc de sota, i a la línia indicada enganxa sencer el contingut de [comparacio.md](comparacio.md).
3. Desa la resposta tal com vingui a `triangulacio/AAAA-MM-DD-model.md` (o enganxa-la al fil de l'Advisor i ja la deso jo). Plantilla: [triangulacio/README.md](triangulacio/README.md).

## Prompt (enganxa'l sencer)

```text
Ets un revisor crític independent. Et passo un document intern d'una startup que construeix «vida artificial personal» (9xADN). Compara un cuc informàtic, ARTEX (un marc d'agents d'IA autònoms reutilitzat en atacs el 2026) i Letta (agents persistents amb memòria) amb el seu producte per decidir què n'aprenen i què inverteixen.

La teva feina NO és estar d'acord. És trobar-hi els errors.

Regles:
- Respon en català.
- No donis cap detall tècnic ofensiu, d'evasió o de propagació de malware. Parla només de conceptes, estratègia, ètica, producte i seguretat defensiva.
- Si no saps una cosa, digues-ho. No inventis fets ni referències.

Respon exactament amb aquestes seccions:

1. Veredicte en 3 línies: la comparació és útil?, és honesta?, què hi falta de més important?
2. On t'hi oposes: punts concrets del document que creus que són erronis, ingenus o massa optimistes, citant la secció (per exemple «§3 Rèplica»). Per a cadascun, explica per què i què proposaries.
3. Trets que falten: trets dels cucs (o d'altres formes de vida artificial o programari autònom) que el document no considera i que importen.
4. Risc més gran: on és més probable que aquest producte acabi comportant-se com un cuc sense voler-ho, i quin control ho evitaria.
5. Respostes a les preguntes de la §9 del document, una per una.
6. Una cosa que canviaries ja: la proposta única amb més impacte.
7. Confiança: alta, mitjana o baixa per a cada secció de la teva resposta, i per què.

DOCUMENT:
<<< ENGANXA AQUÍ EL CONTINGUT SENCER DE comparacio.md >>>
```
