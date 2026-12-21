# Reflexió interna: cuc informàtic, ARTEX, Letta i 9xADN

**Intern. No es publica.** Reflexió permanent de l'Advisor que compara un cuc informàtic, ARTEX i Letta amb 9xADN: què n'aprenem, què invertim i quines decisions de producte en surten.

| Fitxer | Per a què |
|---|---|
| [comparacio.md](comparacio.md) | La comparació, autocontinguda (es pot enganxar sencera a un altre model) |
| [prompt-triangulacio.md](prompt-triangulacio.md) | Prompt llest per demanar a un altre model que la critiqui |
| [triangulacio/](triangulacio/README.md) | On es desen les respostes dels altres models i com s'integren |
| [../xen/que-fa-un-xen.md](../xen/que-fa-un-xen.md) | Document germà: què fa que un Xen sigui un Xen (identitat, criteri, mort, proves) |

## Com es manté

A cada revisió, l'Advisor:

1. Llegeix què ha canviat des de l'última versió (PR fusionades a `main`, decisions noves, memòria del projecte).
2. Llegeix les respostes noves de `triangulacio/` i les classifica (integrada, rebutjada, oberta).
3. Revisa els senyals d'alerta (§8) contra l'estat real.
4. Publica una versió nova de `comparacio.md` (vN+1) amb el registre actualitzat, en una PR només de documentació.

Cadència (Albert, 21/12/2026): **setmanal, dilluns a les 8h, i a cada fita de la v0.1** (revisions de fita el 25/12 i el 29/12; les següents s'afegeixen quan es fixin les fites). Cada revisió s'executa com a tasca programada en un fil nou del projecte.
