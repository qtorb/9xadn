# Avaluació d'impacte del pilot

> **Substituït el 23/12/2026.** L'Albert canvia el pilot per una beta oberta el 4/1. Val el [lliurament 14](../14_privacitat_beta/README.md). Les dates d'aquí ja no serveixen.

23/12/2026 · Versió 0.2 · Preparada per Marca (Claude), amb la resposta del CTO · **Sense signar.** L'ha de completar i signar l'Albert, com a responsable del tractament, abans que entri el primer provador (CTO30.5).

És una avaluació interna, no una opinió legal. El CTO proposa que valgui aquesta i revisar-ne la part tècnica quan el codi sigui a `main`; ho ha d'aprovar l'Albert (CTO30.5 bis). Parteix de la MARCA41, proposada, i de les recomanacions de la [política](politica_pilot.md#punts-oberts). Si alguna canvia, cal revisar-la.

## Conclusió proposada

**Es pot obrir el pilot només quan totes les mesures encarregades funcionin i s'hagin comprovat.** Llavors el risc que queda és mitjà o baix, i no veig motiu per fer la consulta prèvia a l'AEPD (article 36 del RGPD). Avui encara no es compleix: **no es pot convidar ningú.**

## 1. Per què la fem

L'AEPD la demana en la majoria de casos que compleixen dos criteris o més de la [seva llista](https://www.aepd.es/documento/listas-dpia-es-35-4.pdf) (consultada el 23/12/2026).

| Criteri de l'AEPD | El pilot el compleix? |
|---|---|
| 3. Observació sistemàtica de l'activitat | **Possiblement.** L'organisme mira cada dia els projectes de la persona i ho anota |
| 10. Ús innovador de tecnologia | **Possiblement.** Un programa que decideix què mira i en guarda la trajectòria |
| 4. Dades sensibles, també si es dedueixen | **No es busquen**, però el registre en podria revelar pels noms dels projectes |
| 7. Gran escala | No. És un pilot petit, per invitació |
| 9. Persones vulnerables | No. Només majors d'edat |
| 2. Decisions automatitzades sobre la persona | No. L'organisme decideix què mira, no res sobre la persona |

Amb dos «possiblement», la fem. A més, 9xADN pot llegir el registre, i això ja la justifica.

## 2. Què fem amb les dades

| | |
|---|---|
| **Responsable** | Albert Garcia Pujadas, com a persona |
| **Persones afectades** | Els provadors. També tercers, si surten en un títol o en un nom de fitxer dels projectes |
| **Dades** | Correu, contrasenya protegida, dades del segon codi, IP i esdeveniments de seguretat, registre de l'organisme, permís de lectura de GitHub i anotacions d'obertura |
| **Què no es guarda** | Codi, text dels issues, comentaris i noms dels autors. El permís de GitHub sí que deixaria llegir el codi |
| **Finalitats i bases** | Prestar el servei (contracte), seguretat (interès legítim) i xifres d'ús de l'app (consentiment) |
| **On** | Servidor d'OVHcloud a Estrasburg. Per confirmar: on es desen les còpies d'OVHcloud i qui envia els correus (OVHcloud o, si no, Brevo) |
| **Quant de temps** | Fins al final del pilot, 14/3/2027. Tot esborrat el 13/4 com a molt tard. Seguretat, 90 dies i fins a 14 més dins d'una còpia xifrada; amb la IP, no és anònim. Xifres d'ús, 13 mesos |
| **Qui hi accedeix** | El programa, cada dia. Una persona, només si el provador ho demana o per arreglar una avaria (MARCA40) |

## 3. És necessari i proporcionat?

- **Per què al servidor:** l'organisme fa un cicle cada dia, també quan la persona no hi és. El motor necessita el registre obert per fer-lo.
- **Alternativa descartada per ara:** que visqui al dispositiu. És millor per a la privacitat, però encara no està construït. Per això l'excepció té data de final (CTO30.2).
- **Dades mínimes:** es guarden títols, números, estats i dates, no continguts. Només es connecta GitHub, en lectura.
- **Informació:** la persona llegeix l'[avís](avis_provador.md) abans de crear el compte.
- **Drets:** baixar i esborrar des de l'app, sense demanar-ho. La resta, per correu, en un mes com a màxim.

**Interès legítim en la seguretat.** Sense IP ni esdeveniments no podem detectar qui prova d'entrar en un compte. Es guarden 90 dies, no es fan servir per a res més i la persona hi compta en un servei amb compte. El seu interès no queda per sobre.

## 4. Riscos

El nivell és una estimació meva, no un càlcul. «Després» vol dir amb totes les mesures funcionant.

| # | Què pot passar | Avui | Mesures | Després |
|---|---|---|---|---|
| R1 | Algú de 9xADN llegeix un registre sense motiu | Alt | Dos únics motius, anotació i avís cada vegada (MARCA40). Les lectures directes es busquen un cop al dia. **Encarregat, 5/1.** No és una barrera: qui té `root` podria esborrar el rastre | Mitjà |
| R2 | Algú entra al servidor i s'endú els registres | Alt | Serveis aïllats, sortida de xarxa tancada, auditoria externa abans del primer provador. **Auditoria pendent** | Mitjà |
| R3 | Algú entra al compte d'un provador | Mitjà | Segon codi obligatori, límit d'intents, recuperació amb 7 dies d'espera i avisos. Construït (E18) | Baix |
| R4 | Un provador veu dades d'un altre | Alt | Un motor i un usuari del sistema per organisme, i cada compte lligat només al seu. **Encarregat, 29/12** | Baix |
| R5 | Queden còpies més enllà del 13/4 | Alt | Còpies pròpies de 14 dies i cap dada de provador al portàtil (V01-pilot). **Encarregat, 3/1.** Falta confirmar la còpia d'OVHcloud | Baix |
| R6 | El registre revela salut, idees o secrets de feina | Mitjà | Avís clar abans d'entrar, dades mínimes, el provador tria els projectes | Mitjà |
| R7 | Surten dades de tercers | Mitjà | No es guarden autors, comentaris ni textos dels issues | Baix |
| R8 | El permís de GitHub es filtra i algú llegeix els projectes, codi inclòs | Alt | Només lectura, 2 o 3 repositoris triats, fora del fitxer que es baixa i retirat en esborrar. **Per aprovar** (CTO55 v2) | Baix |
| R9 | La persona no entén que el podem llegir | Mitjà | L'avís ho diu a la primera frase. Prova amb 5 persones, del 4/1 al 10/1. **Pendent** | Baix |
| R10 | Un proveïdor porta dades fora de la UE | Mitjà | Revisar els contractes i subencarregats d'OVHcloud i del proveïdor de correu. **Pendent** | Baix |
| R11 | Una avaria del disc fa perdre registre | Mitjà | Còpia setmanal d'OVHcloud, fitxer baixable i avís que ho diu. **Es poden perdre fins a uns 7 dies** | Mitjà |
| R12 | Algú que ha entrat al compte d'un altre ho esborra tot | Mitjà | Contrasenya i segon codi per esborrar, correu d'avís i 7 dies per aturar-ho. **Encarregat, 3/1** | Baix |

**El que no s'elimina:** durant el pilot, qui administra el servidor té la possibilitat tècnica de llegir un registre saltant-se l'anotació. Per això l'avís diu «el podem llegir» i l'app dirà «cap obertura anotada», no «ningú l'ha obert».

## 5. Què s'ha de complir abans de signar

- [ ] Baixar i obrir el fitxer sense ajuda de 9xADN
- [ ] Esborrar l'organisme i el compte, comprovat també a les còpies
- [ ] Anotar cada obertura i avisar-ne la persona
- [ ] Un provador no pot veure res d'un altre, comprovat amb dos comptes
- [ ] Auditoria externa feta i troballes altes i crítiques corregides (CTO32.5)
- [ ] Procediment de bretxes provat un cop, amb avís a l'AEPD en 72 hores quan calgui (E24)
- [ ] Contractes d'encarregat d'OVHcloud i del proveïdor de correu desats
- [ ] Prova de l'avís feta i correccions aplicades
- [ ] [Registre d'activitats de tractament](registre_activitats.md) revisat (ja és escrit)
- [ ] Punts oberts de la [política](politica_pilot.md#punts-oberts) decidits

## 6. Quan s'ha de revisar

Si es connecta una font que no sigui GitHub, si s'activa un model extern, si s'allarga el pilot, si hi ha un incident o si el pilot creix més enllà de la invitació personal.

## Signatura

| | |
|---|---|
| Responsable | Albert Garcia Pujadas |
| Decisió | ☐ Es pot obrir el pilot · ☐ Encara no |
| Riscos R1, R2, R6 i R11 acceptats com a mitjans | ☐ Sí · ☐ No |
| Data i signatura | |

## Fonts

[Doc 20 §0 bis i §5](../../../tech/20_comptes_identitat_custodia.md), [doc 21](../../../tech/21_seguretat_per_disseny.md), [doc 24](../../../tech/24_telemetria.md), [doc 26](../../../tech/26_diari_v2_projectes.md), [doc 31](../../../tech/31_encarrec_pilot.md), la [resposta del CTO](resposta_cto.md) i la llista de l'AEPD. L'estat de cada mesura surt d'aquests documents; no he provat el sistema.
