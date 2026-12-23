# 9xADN · Lliurament 12 · Privacitat durant el pilot

> **Substituït el 23/12/2026.** L'Albert canvia el pilot per una beta oberta. Val el [lliurament 14](../14_privacitat_beta/README.md). Les dates d'aquí ja no serveixen.

23/12/2026 · Versió 0.5 · Claude (marca, UX i UI) per a l'Albert · Estat: **MARCA37–MARCA40 aprovades (22/12/2026) · MARCA42 tancada per l'Albert (V01-pilot) · MARCA41 proposada**

Respon a la [CTO30.2](../../../tech/20_comptes_identitat_custodia.md#0-bis-què-ha-decidit-albert-el-22122026), aprovada per l'Albert el 22/12/2026 amb dues condicions: data de final i exportació en qualsevol moment.

- [Avís per al provador](avis_provador.md), el text sencer
- [Pantalla de l'avís](avis.html), en mòbil
- [Política de privacitat del pilot](politica_pilot.md), text complet amb els punts oberts marcats
- En castellà: [avís](avis_es.html) i [política](politica_piloto_es.md). En anglès: [avís](avis_en.html) i [política](pilot_policy_en.md)
- [Avaluació d'impacte](avaluacio_impacte.md), sense signar, i [registre d'activitats](registre_activitats.md)
- Correus de final: ara són els de la beta, al [lliurament 14](../14_privacitat_beta/correus_final.md)
- [Resposta del CTO](resposta_cto.md) als punts C1–C5 (23/12/2026)

## 1. MARCA37 · Com queda la MARCA11 durant el pilot

La MARCA11 es va aprovar dins de la telemetria, però la frase «no surt mai del dispositiu» promet més que això. La MARCA37 en separa les dues parts:

| Part de la MARCA11 | Durant el pilot |
|---|---|
| **Límit de la telemetria.** Res de la llista no s'envia com a mesura d'ús, i no hi ha eines de tercers dins la pàgina | **Continua igual**, també per als provadors |
| **Promesa de lloc.** «No surt mai del dispositiu» | **Suspesa per als provadors.** El registre viu al servidor de 9xADN. No es diu enlloc |

La suspensió s'acaba amb el pilot, i allargar-la vol una decisió nova de l'Albert. Però la promesa de lloc **no torna sola** aquell dia: només es pot tornar a dir quan el Xen visqui de debò al dispositiu.

El servei de comptes també desa el correu i, durant 90 dies, la IP i els esdeveniments de seguretat (CTO30.5). No és telemetria, però ha de constar a la política completa.

## 2. MARCA38 · La promesa que sí que podem fer

> **Durant el pilot, el teu organisme viu al nostre servidor i el podem llegir. Te'l pots endur quan vulguis.**

*Des del 23/12/2026 diu «organisme» en lloc de «Xen» (MARCA45). El contingut aprovat no canvia.*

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

| Condició | Qui | Estat (23/12/2026) |
|---|---|---|
| Data de fi del pilot fixada i escrita a l'avís | Albert | Proposada: 14/3/2027 (MARCA41) |
| Baixar l'organisme des de l'app i poder-lo obrir, provat | CTO i Builder | Baixar: encarregat, 31/12. Obrir: espera la MARCA44 |
| Responsable del tractament decidit | Albert | **Fet:** Albert Garcia Pujadas, com a persona |
| Avís previ, descàrrega i esborrat del servidor en 30 dies com a màxim | CTO i Builder | Encarregat, 3/1 |
| Cada obertura d'un registre s'anota i s'avisa (MARCA40) | CTO i Builder | Encarregat, 5/1 |
| Política de privacitat completa del pilot | Marca | [Text complet](politica_pilot.md). Es publica quan es tanquin els punts oberts |
| Cap marca oberta a l'avís ni a la política | Albert i CTO | [Llista](politica_pilot.md#punts-oberts) |

**Sense revisió d'advocat.** Ho decideix l'Albert (22/12/2026), com ja va fer amb la llista d'espera (GTM10): «No hi haurà revisió d'advocat: traieu-la de les condicions de l'avís d'entrada.» L'avaluació d'impacte de la CTO30.5 no s'ha tret i continua pendent abans del primer provador.

### MARCA40 · Quan es pot obrir el registre d'un provador

Aprovada per l'Albert el 22/12/2026. Una persona només l'obre **quan el provador ho demana** o **per arreglar una avaria**. Cada obertura queda anotada (qui, quan i per què) i el provador en rep avís. Per aprendre de l'ús, telemetria agregada o permís; mai la lectura per iniciativa nostra.

### MARCA41 · Data de fi i calendari de tancament (proposada)

Vuit setmanes, comptades des del primer provador:

| Data | Què passa |
|---|---|
| Dl 18/1/2027 | Primer provador, si el veredicte és bo i l'auditoria està feta |
| Dl 1/3 | Avís per correu i a l'app: queden dues setmanes |
| **Dg 14/3** | **Últim dia del pilot.** L'organisme fa l'últim cicle |
| Dg 28/3 | Últim dia per baixar l'organisme. Després s'esborra del servidor |
| Dt 13/4 | Com a molt tard, cap còpia enlloc: 30 dies després del final |

**Per què vuit setmanes.** Qui entri fins al 12/2 tindrà 30 dies d'ús, i podrem veure si la gent torna al cap d'un mes. A més, queda dins dels 90 dies que dura el permís de lectura de GitHub (CTO51), i ningú l'haurà de renovar.

| Alternativa | A favor | En contra |
|---|---|---|
| 6 setmanes (28/2), la [CTO58 v2](https://github.com/qtorb/9xadn/pull/145) | Tot esborrat el 30/3, dues setmanes abans | Qui entri l'1/2 només tindrà 28 dies d'ús. El CTO recomana ara el 14/3 |
| 4 setmanes (14/2) | Menys temps amb les dades al servidor | Ningú arriba a 30 dies d'ús |
| 12 setmanes (11/4) | Més dades sobre qui torna | Fregem la caducitat dels permisos i allarguem l'excepció de privacitat |

**Si el primer provador entra més tard,** totes les dates es mouen els mateixos dies abans d'enviar cap invitació. Un cop algú ha llegit l'avís, la data no s'allarga sense preguntar-l'hi.

### MARCA42 · El compte s'esborra amb l'organisme (tancada)

**Decidit per l'Albert el 23/12/2026** (V01-pilot): «Compte i Xen s'esborren junts, en una sola acció.»

En acabar el pilot s'esborren alhora l'organisme, el compte i les anotacions d'obertura. Un compte sense organisme no serveix de res i guardaria un correu sense motiu. Qui vulgui continuar es pot quedar a la llista d'espera, que és a part.

## 4. Termes que han de coincidir a tot arreu

Per a l'avís, la política, les pantalles i la prova amb 5 persones:

| Es diu | No es diu |
|---|---|
| el teu organisme, un organisme de 9xADN (MARCA45) | Xen; «9x» sol com a nom |
| registre | diari, historial |
| obrir el registre (ho fa una persona) | accedir, consultar, revisar |
| baixar l'organisme, en un fitxer | exportar (només en documents tècnics), migrar |
| esborrar l'organisme i el compte | donar de baixa, eliminar, acomiadar-se |
| el nostre servidor | el núvol |
| el final del pilot | la fi de l'organisme, la seva mort |
| perquè ens ho vas demanar · per arreglar una avaria | per motius tècnics, per millorar el servei |

## Tancament

- **Recomanació:** aprovar la MARCA41 ara, perquè les dates surtin a les pantalles i a la prova de l'avís.
- **Risc principal:** prometre dates que el sistema encara no sap complir. Baixar, esborrar, anotar i avisar són encarregats, però encara no hi són.
- **Evidència que falta:** cap persona ha llegit l'avís. La prova amb 5 persones és entre el 4/1 i el 10/1.
- **Decisió:** la data de fi, 14/3 o 28/2.
