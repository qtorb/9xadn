# Avaluació d'impacte de la beta

23/12/2026 · Versió 0.1 · Preparada per Marca (Claude) · **Per signar.** La signa l'Albert, com a responsable del tractament, abans d'obrir la beta. El CTO n'ha de revisar la part tècnica.

És una avaluació interna, no una opinió legal. Substitueix la del [pilot](../12_privacitat_pilot/avaluacio_impacte.md).

## Conclusió proposada

**La beta es pot obrir el 4/1 si es compleixen les set condicions del punt 5.** Amb totes set, el risc que queda és mitjà. Si en falla una, no s'obre aquell dia. Avui, 23/12, no se'n compleix cap del tot.

**El que acceptes si signes:** obrir a 50 desconeguts sense cap auditoria externa. Fins avui l'auditoria era una condició (CTO54). El que redueix el risc és que només es llegeixen repositoris públics i que es guarden poques dades. No el treu.

## 1. Per què la fem

L'AEPD la demana en la majoria de casos que compleixen dos criteris o més de la [seva llista](https://www.aepd.es/documento/listas-dpia-es-35-4.pdf) (consultada el 23/12/2026).

| Criteri de l'AEPD | La beta el compleix? |
|---|---|
| 3. Observació sistemàtica de l'activitat | **Possiblement.** Mira cada dia els repositoris que tria la persona i anota què en respon |
| 10. Ús innovador de tecnologia | **Possiblement.** Un programa que decideix què mira i en guarda la trajectòria |
| 4. Dades sensibles, també si es dedueixen | **No es busquen.** Una tria de repositoris podria apuntar a una ideologia o una malaltia |
| 7. Gran escala | No. 50 places |
| 9. Persones vulnerables | No. Només majors d'edat, per declaració pròpia |
| 2. Decisions automatitzades sobre la persona | No |

## 2. Què canvia respecte del pilot

| | Pilot | Beta | Efecte en el risc |
|---|---|---|---|
| Qui hi entra | 10 persones triades | 50, obert | Puja |
| Auditoria externa | Abans d'entrar | Encara no | Puja |
| Què es llegeix | Projectes privats | Només repositoris públics | Baixa |
| Accés al GitHub de la persona | Sí | No | Baixa |
| Model extern | Cap | Cap | Igual |
| Mesura de l'ús a l'app | Amb permís | Cap | Baixa |

## 3. Què fem amb les dades

| | |
|---|---|
| **Responsable** | Albert Garcia Pujadas, com a persona |
| **Persones afectades** | Fins a 50 persones amb compte. També tercers, si surten en un títol, un nom de fitxer o el nom d'un repositori |
| **Dades** | Correu, contrasenya protegida, dades del segon codi, IP i esdeveniments de seguretat, repositoris triats, registre i anotacions d'obertura |
| **Què no es guarda** | Codi, text dels issues, comentaris i noms dels autors |
| **Finalitats i bases** | Prestar el servei (contracte) i seguretat (interès legítim) |
| **On** | Servidor d'OVHcloud a Estrasburg. Per confirmar: on es desen les còpies i qui envia els correus |
| **Quant de temps** | Últim dia, 28/2/2027. Esborrat del servidor el 14/3. Cap còpia després del 30/3. Seguretat, 90 dies i fins a 14 més dins d'una còpia xifrada |
| **Qui hi accedeix** | El programa, cada dia. Una persona, només si se li demana o per arreglar una avaria (MARCA40) |

**És necessari?** El cicle es fa cada dia, també quan la persona no hi és, i el motor necessita el registre obert. Que visqui al dispositiu seria millor, però no està construït.

**Són les dades mínimes?** Sí per al servei: ni codi, ni comentaris, ni accés al GitHub de la persona.

**Interès legítim en la seguretat.** Sense IP ni esdeveniments no podem veure qui prova d'entrar en un compte. Es guarden 90 dies i no es fan servir per a res més. L'interès de la persona no queda per sobre.

**Tercers.** Els títols i els noms ja són públics a GitHub i no els fem servir per identificar ningú. Avisar-los un per un seria desproporcionat; la política ho explica.

**Drets.** Còpia, esborrat i la resta, per correu, en 30 dies com a màxim, o des de l'app si el dia 4 ja hi és.

## 4. Riscos

El nivell és una estimació meva, no un càlcul. «Obrint» vol dir amb les set condicions complertes i sense auditoria.

| # | Què pot passar | Avui | Mesures | Obrint |
|---|---|---|---|---|
| R1 | Algú entra al servidor o a un compte per una falla que no hem vist | Alt | Serveis aïllats, sortida de xarxa tancada, segon codi obligatori, revisió del CTO a cada canvi sensible. **Sense auditoria externa** | **Mitjà** |
| R2 | Una persona veu el registre d'una altra | Alt | Un motor per organisme i cada compte lligat només al seu (P1) | Baix |
| R3 | Algú de 9xADN llegeix un registre sense motiu | Alt | Dos únics motius, anotació i correu cada vegada, encara que sigui a mà. No és una barrera contra qui administra | Mitjà |
| R4 | No podem esborrar algú a temps | Alt | Procediment provat abans d'obrir, còpies de 14 dies com a màxim | Baix |
| R5 | Una avaria fa perdre registre | Mitjà | Còpia setmanal d'OVHcloud, i l'avís ho diu | Mitjà |
| R6 | Algú perd el compte i no el pot recuperar | Mitjà | 10 codis de recuperació, i la política ho diu | Mitjà |
| R7 | Una alta oberta atrau robots o altes amb el correu d'un altre | Alt | Confirmar el correu abans de guardar plaça, límits per IP, 50 places | Baix |
| R8 | La tria de repositoris revela ideologia o salut | Baix | Avís clar i dades mínimes. No es busca ni es classifica | Baix |
| R9 | La persona no entén que el podem llegir | Mitjà | És la primera frase de l'avís. **Ningú de fora l'ha provat:** la prova amb 5 persones es fa després d'obrir | Mitjà |
| R10 | Un proveïdor porta dades fora de la UE | Mitjà | Revisar contractes i subencarregats d'OVHcloud i del proveïdor de correu | Baix |

**Cal consultar l'AEPD abans d'obrir?** Només és obligatori si queda un risc alt que no sabem reduir (article 36 del RGPD). Amb les set condicions no n'hi veig cap d'alt. Si no es compleixen la 1 o la 2, sí que en quedaria.

## 5. Les set condicions per obrir

El CTO hi posa la prova i la data. Cap casella es marca sense una prova.

- [ ] **1.** Amb dos comptes de prova al servidor real, cap dels dos veu res de l'altre
- [ ] **2.** Esborrar un compte sencer, provat al servidor real, amb data de caducitat de les còpies
- [ ] **3.** Fer arribar una còpia del registre a qui la demana, provat un cop
- [ ] **4.** Un lloc on anotar cada obertura i un correu d'avís a punt, encara que s'enviï a mà
- [ ] **5.** Procediment de bretxes escrit: com es tanca el servei, com es tanquen les sessions i l'avís a l'AEPD en 72 hores quan calgui
- [ ] **6.** Proveïdor de correu provat, i contractes d'encarregat d'OVHcloud i del correu desats
- [ ] **7.** L'avís i la política publicats sense cap marca, i iguals que el que hi ha en marxa

## 6. Quan s'ha de revisar

Quan hi hagi l'auditoria, si s'obren repositoris privats, si s'activa un model extern o una eina que mesuri l'ús, si es passa de 50 places, si s'allarga la beta o si hi ha un incident.

## Signatura

| | |
|---|---|
| Responsable | Albert Garcia Pujadas |
| Decisió | ☐ Es pot obrir si es compleixen les set condicions · ☐ No s'obre |
| Obrir sense auditoria externa (R1) | ☐ Ho accepto · ☐ No ho accepto |
| Riscos mitjans R3, R5, R6 i R9 | ☐ Els accepto · ☐ No |
| Data i signatura | |
| Comprovació de les set condicions, el dia d'obrir | Nom, data i signatura |

## Annex · Registre d'activitats de tractament

| | Compte i organisme | Seguretat |
|---|---|---|
| **Finalitat** | Prestar el servei, ajudar i arreglar avaries | Protegir els comptes |
| **Base** | Contracte | Interès legítim |
| **Persones** | Qui té compte; tercers en títols i noms | Qui té compte i qui prova d'entrar |
| **Dades** | Correu, contrasenya protegida, segon codi, repositoris, registre, anotacions | IP, data i tipus d'esdeveniment |
| **Qui les rep** | OVHcloud; proveïdor de correu (per confirmar) | OVHcloud |
| **Fora de l'EEE** | Per confirmar amb els subencarregats | Per confirmar |
| **Termini** | Cap còpia després del 30/3/2027 | 90 dies, i fins a 14 més dins d'una còpia xifrada |

## Fonts

[Doc 20](../../../tech/20_comptes_identitat_custodia.md), [doc 21](../../../tech/21_seguretat_per_disseny.md), [doc 26](../../../tech/26_diari_v2_projectes.md), [doc 31](../../../tech/31_encarrec_pilot.md) i la [resposta del CTO sobre el pilot](../12_privacitat_pilot/resposta_cto.md). L'estat surt d'aquests documents; no he provat el sistema.
