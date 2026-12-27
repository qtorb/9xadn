# «Com va»: dades per dibuixar la pantalla

23/12/2026. Els camps ja estan programats a la branca `claude/project-thread-p5u8s8` de qtorb/9xadn, pendents de revisió. Surten a `GET /api/xen/avui`, dins de `com_va`. L'explicació de cada camp és a `docs/builder/56_com_va.md`. Exemple real del primer dia: `com-va-dia1.json`, en aquesta carpeta.

| Per ensenyar | Camp |
|---|---|
| En marxa des de, dies, dies amb lectura | `des_de`, `dies`, `dies_llegits` |
| Projectes llegits, dels triats | `projectes_llegits`, i `projectes` a l'arrel |
| Canvis llegits, cadascun un cop | `canvis {total, commits, pr, execucions, issues}` |
| Troballes i respostes | `troballes {total, si, ara_no, soroll, sense_resposta}` |
| Resoltes, de les que es poden comprovar | `troballes {resoltes, comprovables}` |
| Dies fins a avisar (només CI, mínim 1) | `avis {dies[], ja_hi_eren, no_se_sap}` |
| Dia a dia, fins a 90 | `per_dia[] {data, llegit, canvis, troballes, resoltes}`: el nou de cada dia, no l'acumulat |
| Què mira primer, segons les respostes | `criteri[] {grup, pes}`, de -1000 a 1000; absent si no n'hi ha |

## Estats que ha de saber ensenyar

- Primer dia, amb gairebé tot a zero. És el més important: ha de tenir sentit sense cap corba.
- Menys de 20 respostes: «3 sí, 1 soroll», mai «75 %».
- Dies sense cicle o en pausa.
- Lectura incompleta: «no ho sé», diferent de zero.

## Objectiu per projecte

Encara no existeix. Proposta tècnica per al CTO: `docs/builder/57_proposta_objectiu_projecte.md`. No el dibuixis com si hi fos.

## Límits de disseny aprovats

- Sense barres de progrés, nivells, medalles ni ratxes (D02, MARCA27, MARCA29). L'organisme no és un personatge.
- «Evolució» no es fa servir en públic (MARCA8), i «evoluciona» en present espera la CTO12, que els organismes sobre projectes no fan servir. Nom proposat: «Com va».
- Rèplica: només «dins del teu entorn, amb permís», i com a hipòtesi (MARCA24). No s'ha de dibuixar com si existís.
- Una xifra no pot dir que l'organisme ha arreglat res: només que la troballa ja no hi és.

L'exemple és el primer cicle real sobre qtorb/masover, qtorb/rosmarops i qtorb/rosmarops-web: `avui-3-projectes.json`, en aquesta carpeta.
