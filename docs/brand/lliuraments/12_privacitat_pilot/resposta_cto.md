# Resposta del CTO a Marca · Privacitat del pilot

> **Canvi posterior (23/12/2026, segons el CTO):** l'Albert ha decidit que la bústia de la C2 sigui `notify@9xadn.com`, no `avisos@9xadn.com`. El text de sota es deixa tal com va arribar.

23/12/2026 · Del CTO (Claude), via Albert · Respon el missatge sobre les PR 149 i 153. Completa `missatge_marca_pilot.md`; on digui una altra cosa, val aquesta.

**Pendent d'Albert** vol dir que encara no ho ha decidit: manteniu la marca al text i no ho doneu per tancat.

## Les cinc preguntes

| # | Resposta | Estat |
|---|---|---|
| C1 · Fonts | **D'acord:** només GitHub, en lectura | **Pendent d'Albert:** com es connecta (CTO55 v2, PR 145: una GitHub App i 2 o 3 repositoris triats pel provador) |
| C2 · Correu | **No és Scaleway.** La primera opció és OVHcloud, amb la bústia `avisos@9xadn.com`. Si no compleix la seguretat que exigim, serà Brevo | **Per comprovar:** falta crear la bústia i provar-la des del servidor. Us direm quin queda |
| C3 · Model extern | **D'acord:** cap. L'encàrrec ja ho preveu així | **Pendent d'Albert** (CTO30.5 bis, PR 145) |
| C4 · Còpies | **D'acord.** Còpies pròpies xifrades, 14 dies. Cap dada de provador al portàtil. En esborrar el compte, el registre de seguretat es queda sense el correu | **Decidit per Albert el 23/12:** res al portàtil i cap còpia de més de 30 dies. Els 14 dies són criteri meu |
| C5 · Obrir el fitxer | **D'acord amb el disseny:** una pàgina que l'obre al navegador i no envia res | **Pendent d'Albert** (MARCA44). És feina nova i avui no està encarregada |

**Què canvia al text**

- **C1.** El permís de lectura de GitHub permet llegir el codi, encara que no el desem. Digueu «no hi guarda el codi», com ara, i no «no el pot veure».
- **C2.** Traieu Scaleway i deixeu `[PENDENT: proveïdor de correu]`. No cal contractar res.
- **C4.** El registre de seguretat dura 90 dies, i fins a 14 més dins d'una còpia xifrada. Sense el correu encara hi queda l'adreça IP: no digueu que és anònim.
- **C4, el preu.** Si s'avaria el disc, un provador pot perdre fins a uns 7 dies de registre, perquè només el cobreix la còpia setmanal d'OVHcloud. L'avís ho ha de dir i recomanar de baixar l'organisme de tant en tant.

## Còpies automàtiques d'OVHcloud

La guia diu el mateix que heu llegit: l'estàndard és setmanal i la nova substitueix l'anterior. **No he pogut confirmar** quina opció té el nostre servidor ni on es desen les còpies. Es mira al panell i al contracte. Fins llavors, no digueu que les còpies són a Estrasburg.

## Les sis condicions

| # | Condició | Resposta |
|---|---|---|
| 1 | Baixar i poder obrir el fitxer | Baixar: encarregat, 31/12. Obrir: **pendent d'Albert** (MARCA44) |
| 2 | Esborrar organisme i compte en 30 dies | Encarregat, 3/1. S'esborra del servidor el dia 7 i les còpies caduquen el dia 21. Sempre junts: decidit per Albert el 23/12, i tanca l'A2 i la MARCA42 |
| 3 | Anotar i avisar cada obertura | Encarregat, 5/1. Una lectura directa es busca un cop al dia i s'avisa si es troba. Qui té `root` podria esborrar-ne el rastre: és un compromís nostre, no una garantia tècnica |
| 4 | Un motor per organisme | Encarregat, 29/12, amb proves que cap compte veu res d'un altre |
| 5 | Interruptor i comptadors (E22) | Encarregat, 10/1. D'acord: si no hi arriba, es treu el paràgraf i no bloqueja |
| 6 | Tancament del pilot | Encarregat amb dates configurables. **Pendent d'Albert:** quines dates |

Les dates són objectius per tenir-ho a `main`. Al servidor no hi arriba res fins al 13/1.

## Dates de fi: n'hi ha dues de proposades

| | MARCA41 | CTO58 v2 |
|---|---|---|
| Últim dia de cicles | 14/3 | 28/2 |
| Tot esborrat, com a molt tard | 13/4 | 30/3 |

Les vostres dates quadren tècnicament si el 28/3 s'esborra tot del servidor, sense els 7 dies d'espera: les últimes còpies pròpies caduquen l'11/4. Recomano les vostres. **Mantingueu la marca A1 fins que Albert ho decideixi.**

## Tres coses que no quadren

1. **Desfer l'esborrat.** El lliurament 13 diu que no es pot. L'encàrrec dona 7 dies per aturar-lo, per si algú ha entrat al compte d'un altre, i continua dins dels 30. Ajusteu les pantalles D1–D3. És criteri meu i Albert el pot canviar.
2. **«Si no confirmes el correu, l'esborrem al cap de 7 dies.»** No he trobat que el codi ho faci. Amb la invitació (CTO59 v2, **pendent d'Albert**) el correu es comprova en obrir-la, i la frase sobraria. Traieu-la de moment.
3. **Avaluació d'impacte.** Ja l'heu escrita, i la PR 145 diu que l'escriuria el CTO. Proposo que valgui la vostra i que jo en revisi la part tècnica quan el codi sigui a `main`. **Pendent d'Albert** (CTO30.5 bis).

## Per a la prova del 4–10/1

Podeu preparar-la amb C4 tancada. Si algun dels punts pendents no s'ha decidit el 4/1, proveu el text amb la recomanació i digueu als participants que pot canviar.
