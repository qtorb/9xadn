# 57 · Proposta: un objectiu per projecte

23/12/2026. **Proposta per al CTO, sense construir.** Continua la [56](56_com_va.md). Llegir tots els projectes cada dia canvia el punt 8 de la B4 (doc 33), que és mode agenda: ho decideix l'Albert.

**Recomanació:** desar l'objectiu en un fitxer de la plaça, començar per dos objectius que ja es poden mesurar, i afegir una lectura curta de tots els projectes a l'agenda de cada dia, dins de les 40 peticions d'ara.

## On es desa

L'objectiu és una preferència de la persona, no una observació. El resultat no es desa: es calcula del registre cada cop.

| Opció | A favor | En contra |
|---|---|---|
| **A · Fitxer `objectius.json` a la carpeta de la plaça (recomanada)** | Mateix patró que `neix-estat.json`: escriptura sencera, camps tancats, mida màxima. El registre i `verify` no canvien. S'esborra amb la plaça | No entra sol a la descàrrega `.9x`: cal afegir-hi un bloc i provar que la importació l'accepta |
| B · Esdeveniment nou al registre | Entra a la descàrrega i queda datat | Els binaris d'ara refusen un tipus que no coneixen. Toca el format que comparteix el Xen #1 |
| C · Base de comptes de `xen-id` | Ja hi ha la persona | Barreja el compte amb l'organisme, i `xen-id` no ha de saber res dels projectes |

Forma: `{repo, tipus, dies, des_de}`, com a màxim un per repositori i només repositoris de l'organisme. `tipus` és una llista tancada i `dies` té límits: cap text lliure. Canviar-lo torna a començar el compte des d'aquell dia.

## Què es pot mesurar

Per setmana: `complert`, `no_complert` o `no_ho_se`. Sense prova sencera, `no_ho_se`.

| Objectiu | Amb l'agenda d'ara, un projecte al dia | Llegint-los tots cada dia |
|---|---|---|
| Algun canvi cada setmana | Sí | Sí |
| Cap PR aturada més de 7 dies | Gairebé: una que es tanqui entre dues lectures, fins a 3 dies, no es veu | Sí, amb menys de 30 PR obertes |
| Cap comprovació fallant més de 2 dies | No: entre lectures hi caben 3 dies | Només si la pàgina d'execucions arriba fins a la lectura anterior |

**El límit del CI no és només l'agenda.** Es llegeixen les últimes 30 execucions. En dos dels tres repositoris de la prova, totes 30 eren del mateix dia. Un workflow que corre poc hi pot quedar amagat, i això també afecta el detector d'avui. Una pàgina de 100 costa les mateixes peticions, però canvia la taula de regles (`PerPage` i el seu resum), i per tant vol una versió nova. Per això deixaria l'objectiu del CI per al final.

## Què costa llegir-los tots cada dia

Mesurat amb tres repositoris reals. Hi sumo les 3 comprovacions d'abans del cicle.

| Opció | Peticions per plaça i dia | 50 places | Què canvia |
|---|---|---|---|
| Ara: agenda d'un projecte | 11 a 17 · màxim 43 | màxim 2.150 | Res |
| Llista cada dia | 33 | 1.650 | L'organisme deixa de triar què mira, i el «Sí» i el «Soroll» deixen de canviar l'ordre |
| **Agenda i lectura curta dels altres (recomanada)** | 19 a 25 (estimat) · màxim 43 | màxim 2.150 | Hi afegeix 4 peticions per projecte: repositori, execucions, commits i PR |

La lectura curta manté l'agenda, el criteri i el pressupost. A més, un problema surt l'endemà i no fins a tres dies més tard. El topall per hora no puja: segueix sent de 3.800 peticions de les 5.000 si naixements i cicles coincideixen.

N'he fet una prova ràpida, que no és en aquesta branca: quatre cicles amb les gravacions de `cmd/xen-run`. `verify` els accepta sense tocar el format ni les regles. Falta provar-ho amb GitHub real, amb el pressupost esgotat i amb un repositori que falla.

**Compte:** només s'ha d'activar a les places. El Xen #1 fa servir el mateix `app.CicleProjectes`, i la seva agenda no pot canviar.

## Què ha de decidir el CTO

1. Fitxer de la plaça (A), i si l'objectiu entra a la descàrrega des del primer dia. Recomano que sí.
2. Si porta a l'Albert la lectura curta diària. Val la pena encara que no hi hagi objectius.
3. Si la pàgina de 100 execucions entra en una revisió de regles.
