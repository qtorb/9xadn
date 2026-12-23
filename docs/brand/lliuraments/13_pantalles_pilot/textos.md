# Textos de les pantalles del pilot

23/12/2026 · Versió 0.4 · Marca (Claude), per al CTO · Estat: **proposat**. En català. El castellà i l'anglès són a [textos_es_en.md](textos_es_en.md).

**Nom (MARCA45, 23/12/2026):** cap text diu «Xen». Es diu «el teu organisme». En castellà, «tu organismo»; en anglès, «your organism».

Els identificadors (P1, E1…) són els de [pantalles.html](pantalles.html). **[PENDENT]** vol dir que la frase no es pot ensenyar encara. Les dates i les hores són d'exemple i es mostren en l'hora local de la persona.

## Entrada del provador

**P1 · L'avís.** El text i la pantalla són al [lliurament 12](../12_privacitat_pilot/avis_provador.md). Aquí no se'n copia cap frase perquè només n'hi hagi una versió. Botons: «Ho he llegit, continua» (P3) i «Ara no» (P2).

| Pantalla | Element | Text |
|---|---|---|
| P2 | Títol | D'acord, ho deixem aquí |
| P2 | Text | No hem creat cap compte. La invitació val fins al [PENDENT: termini, CTO]. |
| P2 | Text | Si hi vols tornar, obre l'enllaç del correu. |
| P2 | Nota | Si no vols rebre res més, escriu a hola@9xadn.com i esborrarem la teva adreça. |
| P2 | Botó | Torna a l'avís |
| P3 | Pas i títol | Pas 1 de 3 · Crea el teu compte |
| P3 | Camp | Correu. Ajuda: «És el de la invitació.» No es pot editar |
| P3 | Camp | Contrasenya. Ajuda: «12 caràcters o més. Una frase llarga va bé.» |
| P3 | Casella | Tinc 18 anys o més. |
| P3 | Enllaç | Política de privacitat del pilot |
| P3 | Botó | Continua |
| P3 | Error, curta | En calen 12 caràcters o més. |
| P3 | Error, massa comuna | Aquesta contrasenya és massa coneguda. Prova'n una altra. |
| P3 | Error, casella | El pilot és només per a majors d'edat. |
| P4 | Pas i títol | Pas 2 de 3 · Afegeix el segon codi |
| P4 | Text | Escaneja el QR amb una app d'autenticació i escriu el codi de 6 xifres. |
| P4 | Botons | Obre l'app · Copia la clau |
| P4 | Camp i botó | Codi de l'app d'autenticació · Comprova el codi |
| P4 | Error | El codi no coincideix. Espera el següent i torna-ho a provar. |
| P5 | Pas i títol | Pas 3 de 3 · Guarda els 10 codis |
| P5 | Text | Si perds el mòbil, cada codi et deixa entrar una vegada. Només els ensenyem ara. |
| P5 | Botons | Copia'ls · Baixa'ls |
| P5 | Casella i botó | Els he desat fora d'aquest mòbil. · Acaba |
| P6 | Títol | Aquesta invitació ha caducat |
| P6 | Text i botó | Escriu a hola@9xadn.com i te n'enviarem una altra. · Escriu-nos |

## Compte i baixar l'organisme

| Pantalla | Element | Text |
|---|---|---|
| Capçalera | Enllaç | Compte (substitueix «Surt») |
| C1 | Títol | El teu compte |
| C1 | Fila | Baixa el teu organisme · En un fitxer, quan vulguis |
| C1 | Fila | Qui ha obert el teu registre · 1 vegada / N vegades / Cap obertura anotada |
| C1 | Fila | Xifres d'ús · Apagades / Enceses |
| C1 | Fila | On viu el teu organisme · L'avís que vas llegir en entrar |
| C1 | Fila | Política de privacitat · La del pilot |
| C1 | Botó i enllaç | Surt · Esborra l'organisme i el compte |
| E1 | Títol | Baixa el teu organisme |
| E1 | Text | En un fitxer que és teu. Aquí l'organisme continua igual, també si està en pausa. |
| E1 | Nota | Baixa'l de tant en tant: si s'avaria el disc del servidor, es poden perdre fins a uns 7 dies de registre. |
| E1 | Hi va | Què ha mirat, què ha trobat i què li has respost · El seu criteri inicial |
| E1 | No hi va | El teu compte i els accessos a les fonts |
| E1 | Camp | Frase per protegir el fitxer. Ajuda: «12 caràcters o més. Que no sigui la contrasenya del compte.» |
| E1 | Camp | Repeteix la frase |
| E1 | Avís | Guarda bé la frase. Sense la frase, el fitxer no s'obre. No te la podrem recuperar. |
| E1 | Botó | Baixa el fitxer |
| E2 | Títol | Comprova que tens el fitxer |
| E2 | Fitxer | 9xadn-AAAA-MM-DD.9x · Mira a la carpeta de baixades |
| E2 | Per obrir-lo | Et caldrà la frase. [PENDENT: on s'obre, MARCA44] |
| E2 | El que hi ha al servidor | Continua al seu lloc, i encara el podem llegir. |
| E2 | Botons | Ja el tinc · Torna'l a baixar |
| E3 | Mentre es prepara | Preparant el fitxer… |
| E3 | Frase curta | En calen 12 caràcters o més. |
| E3 | Frases diferents | Les dues frases no coincideixen. |
| E3 | Ocupat | L'organisme està fent el cicle. Torna-ho a provar d'aquí a un moment. |
| E3 | Falla | El fitxer no s'ha pogut crear. Al servidor no ha canviat res. Torna-ho a provar. |
| E3 | Massa vegades | Has demanat el fitxer 6 vegades en una hora, que és el màxim. Torna-ho a provar d'aquí a 20 minuts. (Si en queda un: «d'aquí a 1 minut».) |
| E3 | Sorteig en marxa (només l'organisme núm. 1) | El podràs baixar quan s'acabi el sorteig. |
| E3 | Encara sense organisme | Encara no hi ha res per baixar. Tria un repositori i començarà. |
| E3 | Massa gran | El registre és massa gran per baixar-lo des de l'app. Escriu a hola@9xadn.com i t'ajudarem. |

## Obrir el fitxer (hipòtesi: MARCA44, sense aprovar)

Pàgina pública, sense compte. Quan s'aprovi, E2 «Per obrir-lo» diu: «Et caldrà la frase. L'obres a 9xadn.com/obre.» (adreça proposada).

| Pantalla | Element | Text |
|---|---|---|
| F1 | Títol i text | Obre el teu fitxer · Llegeix el registre del teu organisme sense compte i sense nosaltres. |
| F1 | Fitxer | Tria el fitxer / Tria un altre fitxer |
| F1 | Camp | Frase del fitxer. Ajuda: «La que vas triar en baixar-lo.» |
| F1 | Nota i botó | El fitxer i la frase no surten d'aquest navegador. · Obre'l |
| F2 | Títol | El registre del teu organisme |
| F2 | Resum | Del 18/01 al 20/01/2027 · 3 cicles |
| F2 | Files | Res nou · Ha mirat 2 projectes / 1 troballa · Hi vas respondre: Sí / Font fallida · No va poder llegir 1 projecte |
| F2 | Botons | Desa'l en text · Tanca'l |
| F3 | Mentre s'obre | Obrint el fitxer… |
| F3 | No s'obre | El fitxer no s'ha pogut obrir. Revisa la frase. Si és la bona, el fitxer pot estar malmès: torna'l a baixar si encara pots. |
| F3 | No és nostre | Aquest fitxer no és de 9xADN. Busca'n un que acabi en .9x. |
| F3 | Abans de desar en text | El text no va xifrat. El podrà llegir qui tingui el fitxer. |

## Final del pilot (dates de la MARCA41, sense aprovar)

| Pantalla | Element | Text |
|---|---|---|
| X1 | Targeta a Avui | El pilot s'acaba el 14 de març [PENDENT]. Tens fins al 28 de març [PENDENT] per baixar el teu organisme. Després l'esborrarem. |
| X1 | Botons | Baixa'l · Entesos |
| X2 | Títol i text | El pilot s'ha acabat · Gràcies per provar-ho. El teu organisme està aturat. |
| X2 | Fins al 28 de març [PENDENT] | El pots baixar en un fitxer. |
| X2 | Després | L'esborrem del servidor, amb el compte. |
| X2 | El 13 d'abril [PENDENT], com a molt tard | Cap còpia enlloc. Fins llavors, tècnicament encara el podem llegir. |
| X2 | Botons | Baixa el teu organisme · Esborra-ho tot ara |

## Xifres d'ús (MARCA10)

| Pantalla | Element | Text |
|---|---|---|
| T1 | Títol | Ens deixes comptar com es fa servir? |
| T1 | Text | Comptem passos i retorns. Mai què mira el teu organisme ni què troba. |
| T1 | Comptem | Si obres l'app, com a molt un cop al dia · Si respons una troballa, i si dius sí o no · Si baixes el teu organisme |
| T1 | No comptem | Els teus projectes ni el text de cap troballa · El teu correu ni cap identificador |
| T1 | Nota i botons | Ho pots canviar sempre, a Compte. · Sí, compteu-ho · No |
| T2 | Títol i interruptor | Xifres d'ús · Compteu com faig servir l'app |
| T2 | Nota | Si ho apagues, s'esborra el que encara no hem enviat. |
| T2 | Cua | Què enviarem avui · És el missatge literal. «Cohort» és la setmana en què vas començar. |
| T2 | Apagat | Ara no enviem res. |

## Esborrar l'organisme i el compte

S'esborren sempre junts, amb 7 dies per aturar-ho ([encàrrec del pilot](../../../tech/31_encarrec_pilot.md), P3).

| Pantalla | Element | Text |
|---|---|---|
| D1 | Títol | Esborra l'organisme i el compte |
| D1 | Text | S'esborra tot alhora. Tens 7 dies per aturar-ho. |
| D1 | Avui | L'organisme s'atura i es tanquen totes les sessions. |
| D1 | D'aquí a 7 dies | Esborrem del servidor l'organisme, el registre, el compte i els accessos a les fonts. Ja no es pot desfer. |
| D1 | En 30 dies com a màxim [PENDENT: còpia d'OVHcloud] | Cap còpia enlloc. |
| D1 | Què queda | Els fitxers que t'has baixat són teus. Les anotacions de seguretat duren 90 dies, i fins a 14 més dins d'una còpia xifrada. Hi queda l'adreça IP, no el teu correu. |
| D1 | Botons | Baixa el teu organisme abans · Continua |
| D2 | Títol | Confirma que ho vols esborrar |
| D2 | Camps | Contrasenya · Codi de l'app d'autenticació |
| D2 | Enllaç | Fes servir un codi de recuperació |
| D2 | Avís | Tens 7 dies per aturar-ho. Després no es pot desfer. |
| D2 | Botons | Esborra l'organisme i el compte · Cancel·la |
| D3 | Títol i text | L'organisme està aturat · L'esborrarem el 27 de gener, amb el compte. |
| D3 | Fins al 27/01 | Si entres al compte, pots baixar l'organisme o aturar l'esborrat. |
| D3 | El 27/01 | Ho esborrem del servidor i t'ho confirmem per correu. Després esborrem la teva adreça. |
| D3 | Com a molt tard, el 19/02 [PENDENT] | Cap còpia enlloc. Fins llavors, tècnicament encara ho podem llegir. |
| D3 | Nota i botó | Quan estigui esborrat, retira també l'accés des de cada font que hi havies connectat. · Tanca |
| D4 | Contrasenya o codi | No s'ha esborrat res. Revisa la contrasenya i el codi. |
| D4 | Ocupat | No s'ha esborrat res. L'organisme està fent el cicle. Torna-ho a provar d'aquí a un moment. |
| D4 | Sense connexió | No sabem si ha arribat. Torna a entrar: si ha arribat, veuràs la data d'esborrat. També t'ho direm per correu. |
| D5 | Títol i text | S'esborrarà el 27 de gener · El teu organisme està aturat. Després del dia 27 no el podrem recuperar. |
| D5 | Botons | Baixa el teu organisme · Atura l'esborrat |
| D5 | Si l'atures | Esborrat aturat · El compte torna a funcionar. L'organisme continua en pausa fins que el tornis a posar en marxa. |
| D6 | Títol i text | Han demanat esborrar el teu compte · Si no has estat tu, atura-ho aquí. No cal que entris. |
| D6 | Botó | Atura l'esborrat |
| D6 | Un cop aturat | Esborrat aturat. Ara canvia la contrasenya. Qui ho ha demanat tenia la teva contrasenya i un codi. Hem tancat totes les sessions. |
| D6 | Botó | Posa una contrasenya nova |
| D6 | Si ja han passat els 7 dies | Ja no es pot aturar. L'organisme i el compte estan esborrats. |

## Enllaços dels correus del compte

El servidor ja envia aquests enllaços, però l'app no té cap pantalla que els reculli.

| Pantalla | Element | Text |
|---|---|---|
| Entrada | Enllaç nou | Has oblidat la contrasenya? (porta a R1) |
| R1 | Títol i camp | Posa una contrasenya nova · Correu |
| R1 | Botó | Envia'm l'enllaç |
| R1 | Un cop enviat | Mira el correu · Si aquesta adreça té un compte, hi arribarà un enllaç. Val 30 minuts. |
| R1 | Peu | També has perdut el mòbil i els codis? · Recupera el compte en 7 dies |
| R2 | Títol i camp | Tria la contrasenya nova · Contrasenya nova. Ajuda: «12 caràcters o més. Una frase llarga va bé.» |
| R2 | Enllaç i botó | Fes servir un codi de recuperació · Desa-la |
| R2 | Error | No s'ha canviat. Revisa el codi. |
| R2 | Un cop desada | Contrasenya canviada · Hem tancat totes les sessions. Torna a entrar. |
| R3 | Títol i text | Algú vol recuperar el teu compte · Si no has estat tu, atura-ho aquí. No cal que entris. |
| R3 | Botó | Atura la recuperació |
| R3 | Un cop aturada | Recuperació aturada. La teva contrasenya i els teus codis són els mateixos. |
| R3 | Nota | Si algú pot llegir el teu correu, canvia'n també la contrasenya. |
| R4 | Títol i text | Recupera el teu compte · Tens 30 minuts per acabar. |
| R4 | Secció i botó | Afegeix el segon codi · Continua (porta a P5, amb deu codis nous) |
| R5 | Títol i text | Aquest enllaç ja no val · Ha caducat o ja s'ha fet servir. |
| R5 | Botons | Demana'n un altre · Entra |

## Avís que algú ha obert el registre (MARCA40)

| Pantalla | Element | Text |
|---|---|---|
| O1 | Targeta a Avui | Hem obert el teu registre · Dc 20/01, 10:42. Per arreglar una avaria. |
| O1 | Botons | Mira-ho · Entesos |
| O2 | Títol | Hem obert el teu registre |
| O2 | Qui | Nom i cognoms, de 9xADN |
| O2 | Quan | Dc 20/01/2027, 10:42 |
| O2 | Per què (1) | Per arreglar una avaria. + una frase concreta: «El cicle del 20/01 es va aturar a mig fer.» |
| O2 | Per què (2) | Perquè ens ho vas demanar. + una frase concreta: «Ens vas escriure el 19/01.» |
| O2 | Nota | Tens dubtes? Escriu a hola@9xadn.com. |
| O2 | Botó i enllaç | Entesos · Totes les vegades |
| O3, O4 | Títol | Qui ha obert el teu registre |
| O3, O4 | Text | Cada vegada que l'ha obert una persona de 9xADN. El programa el llegeix cada dia per fer el cicle, i això no hi surt. |
| O4 | Buit | Encara no hi ha cap obertura anotada. |
| O3, O4 | Nota | Vols que el mirem? Escriu a hola@9xadn.com des del correu del teu compte. |
| O5 | Títol | Han llegit el teu registre sense anotar-ho |
| O5 | Qui | Un accés directe al servidor. Encara no sabem de qui. |
| O5 | Quan | Dt 19/01/2027, 22:15 |
| O5 | Per què | No hi ha cap motiu anotat. |
| O5 | Què fem | Ho estem mirant. T'escriurem quan ho sapiguem. |

Si l'obre un agent d'IA, «Qui» diu: «Un agent d'IA, a petició de Nom i cognoms, de 9xADN».

La frase concreta l'escriu qui obre el registre, abans d'obrir-lo. No diu mai què hi ha al registre: ni títols, ni noms de projectes, ni respostes.

## Correus

Remitent: notify@9xadn.com, decisió de l'Albert segons el CTO (23/12/2026) [PENDENT: s'està creant i s'ha de provar]. Les respostes van a hola@9xadn.com. Cap correu porta un enllaç per entrar ni res del contingut del registre. Els de final del pilot són al lliurament 12, a `correus_final.md` (PR 149).

**Obertura del registre.** Assumpte: «Hem obert el teu registre»

> Una persona de 9xADN ha obert el registre del teu organisme.
>
> Qui: Nom i cognoms
> Quan: 20/01/2027, 10:42
> Per què: per arreglar una avaria. El cicle del 20/01 es va aturar a mig fer.
>
> Ho trobaràs a l'app, a Compte. Si tens dubtes, respon aquest correu.

**Còpia demanada.** Assumpte: «S'ha demanat una còpia del teu organisme». Un al dia com a màxim: surt amb la primera baixada del dia.

> El 20/01/2027 a les 10:42 s'ha demanat des del teu compte un fitxer amb el teu organisme. Si avui se'n demanen més, no t'enviarem cap altre correu.
>
> Si has estat tu, no cal que facis res. Si no, canvia la contrasenya ara: es tancaran totes les sessions.

**Esborrat demanat.** Assumpte: «El teu compte s'esborrarà el 27 de gener»

> El teu organisme està aturat. El 27/01/2027 l'esborrarem del servidor, amb el compte.
>
> Fins llavors pots entrar per baixar-lo o per aturar l'esborrat.
>
> Si no ho has demanat tu, atura-ho ara: No he estat jo (enllaç a D6)

**Esborrat aturat.** Assumpte: «Hem aturat l'esborrat»

> El teu compte i el teu organisme no s'esborraran. L'organisme està en pausa fins que el tornis a posar en marxa.
>
> Si no havies demanat esborrar-lo, canvia la contrasenya ara.

**Esborrat fet.** Assumpte: «Hem esborrat el teu organisme». Surt el dia 7, abans d'esborrar l'adreça. Aquell dia encara hi ha còpies xifrades, i el text ho diu.

> Hem esborrat del servidor el teu organisme, el seu registre i el compte. Les còpies xifrades caduquen com a molt tard el 19/02/2027 [PENDENT].
>
> Després d'aquest correu esborrem també la teva adreça. Els fitxers que et vas baixar són teus.

**Lectura sense anotar.** Assumpte: «Han llegit el teu registre sense anotar-ho»

> El 19/01/2027 a les 22:15 hi ha hagut un accés directe al registre del teu organisme, sense cap motiu anotat.
>
> Encara no sabem de qui. Ho estem mirant i t'escriurem quan ho sapiguem. Si tens dubtes, respon aquest correu.

### Correus del compte que ja s'envien

Substitueixen els provisionals d'`adapter/correu/smtp` (BUILDER210). Els enllaços i els terminis són els d'avui.

| Plantilla | Assumpte | Text |
|---|---|---|
| `avis_contrasenya` | La teva contrasenya ha canviat | Hem tancat totes les sessions. Si no has estat tu, posa'n una de nova des de l'entrada de l'app. |
| `avis_2fa` | Han canviat els teus codis d'entrada | Hi ha hagut un canvi a l'app d'autenticació, als codis de recuperació o a la recuperació en 7 dies. Si no has estat tu, canvia la contrasenya ara. |
| `avis_codi` | S'ha fet servir un codi de recuperació | Algú ha entrat al teu compte amb un dels teus deu codis. Si no has estat tu, canvia la contrasenya i genera codis nous. |
| `avis_bloqueig` | Compte bloquejat 15 minuts | Hi ha hagut 10 contrasenyes errònies en una hora. D'aquí a 15 minuts podràs tornar a entrar. |
| `avis_segon_factor` | Compte bloquejat 15 minuts | Algú ha encertat la contrasenya i ha fallat 10 codis en una hora. Si no has estat tu, canvia la contrasenya ara. |
| `restabliment` | Posa una contrasenya nova | Obre aquest enllaç abans de 30 minuts: [enllaç a R2]. Et demanarem també un codi. Si no ho has demanat tu, no cal que facis res. |
| `recuperacio_avis` | Algú vol recuperar el teu compte | Ho ha demanat sense la contrasenya ni cap codi. Si ningú no ho atura, ho podrà fer a partir del [data]. Si no has estat tu, atura-ho ara: [enllaç a R3]. |
| `recuperacio_final` | Ja pots recuperar el teu compte | Obre aquest enllaç abans de 7 dies: [enllaç a R4]. Si no ho has demanat tu, atura-ho: [enllaç a R3]. |
| `recuperacio_aturada` | Recuperació aturada | La teva contrasenya i els teus codis són els mateixos. |
| `recuperacio_limit` | Massa peticions de recuperació | N'hi ha hagut 3 en 30 dies. Durant 30 dies no se'n podrà demanar cap més. |
| `recuperacio_alliberada` | Has recuperat el teu compte | Tens contrasenya i codis nous, i hem tancat totes les sessions. Si no has estat tu, respon aquest correu de seguida. |
