# 9xADN · Lliurament 12 · Privacitat durant el pilot

22/12/2026 · Versió 0.1 · Claude (marca, UX i UI) per a l'Albert · Estat: **MARCA37–MARCA39 proposades**

Respon a la [CTO30.2](../../../tech/20_comptes_identitat_custodia.md#0-bis-què-ha-decidit-albert-el-22122026), aprovada per l'Albert el 22/12/2026 amb dues condicions: data de final i exportació en qualsevol moment.

- [Avís per al provador](avis_provador.md), el text sencer
- [Pantalla de l'avís](avis.html), en mòbil

## 1. MARCA37 · Com queda la MARCA11 durant el pilot

La MARCA11 es va aprovar dins de la telemetria, però la frase «no surt mai del dispositiu» promet més que això. Proposo separar-ne les dues parts:

| Part de la MARCA11 | Durant el pilot |
|---|---|
| **Límit de la telemetria.** Res de la llista no s'envia com a mesura d'ús, i no hi ha eines de tercers dins la pàgina | **Continua igual**, també per als provadors |
| **Promesa de lloc.** «No surt mai del dispositiu» | **Suspesa per als provadors.** El registre viu al servidor de 9xADN. No es diu enlloc |

La suspensió s'acaba amb el pilot, i allargar-la vol una decisió nova de l'Albert. Però la promesa de lloc **no torna sola** aquell dia: només es pot tornar a dir quan el Xen visqui de debò al dispositiu.

El servei de comptes també desa el correu i, durant 90 dies, la IP i els esdeveniments de seguretat (CTO30.5). No és telemetria, però ha de constar a la política completa.

## 2. MARCA38 · La promesa que sí que podem fer

> **Durant el pilot, el teu Xen viu al nostre servidor i el podem llegir. Te'l pots endur quan vulguis.**

La segona frase no es publica en present fins que l'exportació funcioni. Fins aleshores: «Te'l podràs endur quan vulguis».

| No es diu | Es diu |
|---|---|
| «El registre no surt mai del dispositiu» | «Durant el pilot, el registre viu al servidor de 9xADN» |
| «Ningú pot llegir la memòria del teu Xen», «ni tan sols nosaltres» | «Nosaltres el podem llegir» |
| «La clau està partida entre dos servidors» | Res: no es construeix |

«El teu Xen és teu» (MARCA21) es manté, perquè parla de propietat. No s'ha de fer servir com a resposta a «qui el pot llegir?».

### La web pública ja diu el contrari

Comprovat el 22/12/2026 a 9xadn.com: la pàgina «Com funciona» diu, en els tres idiomes, que la memòria «viu al teu dispositiu», «mai en un núvol compartit», i que la còpia va xifrada «amb una contrasenya que només tu saps». Qui s'apunti avui a la llista ho pot llegir i arribar al pilot amb aquesta idea.

Recomano canviar-ho ara, sense esperar els provadors. Els textos són a `docs/gtm/02_web/textos_web.py`, que porta GTM. Aquesta PR no toca la web.

| Lloc | Català | Castellà | Anglès |
|---|---|---|---|
| «La memòria és teva» | Durant el pilot, el Xen viurà al servidor de 9xADN, i en podrem llegir el registre. Te'l podràs endur en un fitxer quan vulguis: encara ho hem de construir, i serà a punt abans de convidar ningú. | Durante el piloto, el Xen vivirá en el servidor de 9xADN y podremos leer su registro. Podrás llevártelo en un archivo cuando quieras: aún tenemos que construirlo y estará listo antes de invitar a nadie. | During the pilot, the Xen will live on 9xADN's server, and we will be able to read its log. You will be able to take it with you in a file whenever you want: we still have to build this, and it will be ready before we invite anyone. |
| Capa «Memòria i còpia» | Durant el pilot, al servidor de 9xADN | Durante el piloto, en el servidor de 9xADN | During the pilot, on 9xADN's server |

## 3. Què ha de passar abans del primer provador

**MARCA39 · L'avís no es mostra, i ningú no entra al pilot, fins que es compleixin totes.**

| Condició | Qui | Estat (22/12/2026) |
|---|---|---|
| **L'advocat ha revisat l'avís i la política completa** | Albert | **Pendent.** No consta cap revisió ni cap advocat assignat |
| Data de fi del pilot fixada i escrita a l'avís | Albert | Pendent. Es fixa després del veredicte del 13/1 |
| Exportació des de l'app, provada | CTO i Builder | Per construir |
| Responsable del tractament decidit | Albert | Pendent (CTO30.5) |
| Cap camp [PENDENT] a l'avís | Marca | Pendent |

La revisió queda registrada amb el nom, la data i la versió del text revisat. Si després canvia una frase de l'avís, l'advocat l'ha de tornar a veure.

### Preguntes per a l'advocat

1. El botó «Ho he llegit, continua» és suficient, o cal un consentiment a part?
2. Quan i per què podem obrir el registre d'un provador, i com s'ha de dir?
3. El registre pot revelar interessos sensibles. Què hi afegeix l'avaluació d'impacte?
4. Què fem amb el registre quan s'acaba el pilot, i en quin termini?
5. Què ha de dir l'avís i què pot anar només a la política completa: OVHcloud, correu, terminis i drets?

## 4. El que encara no sabem

Cada punt pot canviar el text de l'avís:

- **Fi del pilot (Albert).** No està decidit què passa amb el Xen i amb la còpia del servidor. Proposo avisar abans, deixar-lo baixar i esborrar-lo del servidor en 30 dies com a màxim, el mateix termini que l'esborrat del compte (CTO30.5).
- **Còpies (CTO).** Avui el portàtil de l'Albert rep una còpia diària del seu Xen (CTO4 v2), i la CTO30.2 n'estén l'excepció als provadors. Si la còpia també inclou els seus Xens, «viu al servidor» no és tota la veritat i l'avís ho ha de dir.
- **Model extern (CTO).** Si el Xen d'un provador fa servir Anthropic o Mistral (CTO52), una part del que llegeix surt cap a aquest proveïdor. L'avís ho hauria de dir.
- **Recuperació (CTO).** «En 7 dies» té dues excepcions a l'E18: si el provador l'ha desactivada, no n'hi ha; i si en 24 hores hi ha 3 sol·licituds o més entre tots els comptes, les noves esperen 14 dies.

## Tancament

- **Recomanació:** aprovar MARCA37–MARCA39 i corregir la web ara.
- **Risc principal:** que algú entri al pilot pensant que no el podem llegir, perquè ho ha llegit a la web.
- **Evidència que falta:** cap persona ha llegit l'avís. Abans d'obrir el pilot, proposo que cinc persones el llegeixin i responguin sense ajuda on viu el Xen, qui el pot llegir i com se l'emporten.
- **Decisió:** «Aprovo MARCA37–MARCA39.» Aprovar-les no substitueix la revisió de l'advocat.
