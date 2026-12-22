# 9xADN · Lliurament 12 · Privacitat durant el pilot

22/12/2026 · Versió 0.3 · Claude (marca, UX i UI) per a l'Albert · Estat: **MARCA37–MARCA39 aprovades per l'Albert el 22/12/2026**, amb dos canvis seus: el final del pilot i cap revisió d'advocat

Respon a la [CTO30.2](../../../tech/20_comptes_identitat_custodia.md#0-bis-què-ha-decidit-albert-el-22122026), aprovada per l'Albert el 22/12/2026 amb dues condicions: data de final i exportació en qualsevol moment.

- [Avís per al provador](avis_provador.md), el text sencer
- [Pantalla de l'avís](avis.html), en mòbil
- [Política de privacitat del pilot](politica_pilot.md), esborrany complet

## 1. MARCA37 · Com queda la MARCA11 durant el pilot

La MARCA11 es va aprovar dins de la telemetria, però la frase «no surt mai del dispositiu» promet més que això. La MARCA37 en separa les dues parts:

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

### La web pública deia el contrari

**Corregit el 22/12/2026** a 9xadn.com, a petició de l'Albert. La pàgina «Com funciona» deia, en els tres idiomes, que la memòria «viu al teu dispositiu», «mai en un núvol compartit», i que la còpia va xifrada «amb una contrasenya que només tu saps».

El text nou, també a `docs/gtm/02_web/`:

| Lloc | Català | Castellà | Anglès |
|---|---|---|---|
| «La memòria és teva» | Durant el pilot, el Xen viurà al servidor de 9xADN, i en podrem llegir el registre. Te'l podràs endur en un fitxer quan vulguis: encara ho hem de construir, i serà a punt abans de convidar ningú. | Durante el piloto, el Xen vivirá en el servidor de 9xADN y podremos leer su registro. Podrás llevártelo en un archivo cuando quieras: aún tenemos que construirlo y estará listo antes de invitar a nadie. | During the pilot, the Xen will live on 9xADN's server, and we will be able to read its log. You will be able to take it with you in a file whenever you want: we still have to build this, and it will be ready before we invite anyone. |
| Capa «Memòria i còpia» | Durant el pilot, al servidor de 9xADN | Durante el piloto, en el servidor de 9xADN | During the pilot, on 9xADN's server |

## 3. Què ha de passar abans del primer provador

**MARCA39 · L'avís no es mostra, i ningú no entra al pilot, fins que es compleixin totes.**

| Condició | Qui | Estat (22/12/2026) |
|---|---|---|
| Data de fi del pilot fixada i escrita a l'avís | Albert | Pendent. Es fixa després del veredicte del 13/1 |
| Exportació des de l'app, provada | CTO i Builder | Per construir |
| Responsable del tractament decidit | Albert | **Fet:** Albert Garcia Pujadas, com a persona |
| Avís previ, descàrrega i esborrat del servidor en 30 dies com a màxim | CTO i Builder | Decidit, per construir |
| Cada obertura d'un registre s'anota i s'avisa (MARCA40) | CTO i Builder | Per construir |
| Política de privacitat completa del pilot | Marca | [Esborrany 0.1](politica_pilot.md), amb camps pendents |
| Cap camp [PENDENT] a l'avís | Marca | Pendent |

**Sense revisió d'advocat.** Ho decideix l'Albert (22/12/2026), com ja va fer amb la llista d'espera (GTM10): «No hi haurà revisió d'advocat: traieu-la de les condicions de l'avís d'entrada.» L'avaluació d'impacte de la CTO30.5 no s'ha tret i continua pendent abans del primer provador.

### MARCA40 · Quan es pot obrir el registre d'un provador

Aprovada per l'Albert el 22/12/2026. Una persona només l'obre **quan el provador ho demana** o **per arreglar una avaria**. Cada obertura queda anotada (qui, quan i per què) i el provador en rep avís. Per aprendre de l'ús, telemetria agregada o permís; mai la lectura per iniciativa nostra.

## 4. El que encara no sabem

Cada punt pot canviar el text de l'avís:

- **Esborrat (CTO).** Cal confirmar que les còpies de seguretat del servidor també desapareixen en 30 dies com a màxim. La còpia diària al portàtil de l'Albert es guarda 60 dies ([doc 23](../../../tech/23_naixement_laboratori.md)), més del que prometem.
- **Compte (Albert).** No està decidit si el compte s'esborra alhora que el Xen. Proposo que sí, amb el mateix termini de 30 dies com a màxim.
- **Còpies (CTO).** Avui el portàtil de l'Albert rep una còpia diària del seu Xen (CTO4 v2), i la CTO30.2 n'estén l'excepció als provadors. Si la còpia també inclou els seus Xens, «viu al servidor» no és tota la veritat i l'avís ho ha de dir.
- **Model extern (CTO).** Si el Xen d'un provador fa servir Anthropic o Mistral (CTO52), una part del que llegeix surt cap a aquest proveïdor. L'avís ho hauria de dir.
- **Recuperació (CTO).** «En 7 dies» té dues excepcions a l'E18: si el provador l'ha desactivada, no n'hi ha; i si en 24 hores hi ha 3 sol·licituds o més entre tots els comptes, les noves esperen 14 dies.

## Tancament

- **Recomanació:** fixar la data de fi després del veredicte del 13/1 i construir l'exportació i l'esborrat abans de cap invitació.
- **Risc principal:** cap persona externa haurà comprovat que l'avís compleix el RGPD. El responsable és l'Albert.
- **Evidència que falta:** cap persona ha llegit l'avís. Abans d'obrir el pilot, proposo que cinc persones el llegeixin i responguin sense ajuda on viu el Xen, qui el pot llegir i com se l'emporten.
- **Decisió:** MARCA37–MARCA40 preses el 22/12/2026. Queden la data de fi i què es fa amb el compte.
