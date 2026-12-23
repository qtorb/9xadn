# 35 · Avaluació d'impacte de la beta amb compte

23/12/2026 · Versió 0.4, per a l'alta curta (beta-rc2) · CTO (Claude), a partir de la que Marca va escriure per al pilot ([PR 149](https://github.com/qtorb/9xadn/pull/149)) · **Sense signar.** L'ha de signar l'Albert, com a responsable del tractament, abans d'obrir l'alta amb compte (CTO30.5). És una avaluació interna, no una opinió legal.

## 0. Què cobreix

| Beta | Cal? |
|---|---|
| **A · Al navegador** (23/12), sense compte ni servidor | **No la veig necessària.** El registre es queda al navegador i no ens arriba. GitHub rep la IP i el repo directament de la persona, i també allotja la pàgina. Si s'hi afegeix telemetria, un formulari o un servidor intermediari, s'ha de tornar a mirar |
| **B · L'app amb el compte d'Albert** | No. Són les seves dades |
| **C · Alta oberta amb compte** (quan l'assaig i la revisió de beta-rc2 acabin bé) | **Sí. És aquest document** |

**Conclusió proposada per a la C:** es pot obrir quan les caselles del §4 estiguin marcades. El risc que queda és mitjà o baix, i no caldria la consulta prèvia a l'AEPD (art. 36 del RGPD). **Queden obertes les de beta-rc2:** l'alta ha canviat el 23/12 (correu, contrasenya i un codi al correu, sense app de codis obligatòria) i la signatura del revisor sobre beta-rc1 no hi val.

## 1. Per què la fem

L'AEPD la demana en la majoria de casos que compleixen dos criteris o més de la seva [llista](https://www.aepd.es/documento/listas-dpia-es-35-4.pdf) (la va consultar Marca; jo no l'he pogut obrir). N'hi ha dos de possibles: observació sistemàtica (l'organisme mira cada dia els repos que la persona tria i ho anota) i tecnologia nova. No hi ha gran escala (50 places), ni decisions sobre persones, ni es busquen dades sensibles.

## 2. Què fem amb les dades

| | |
|---|---|
| **Responsable** | Albert Garcia Pujadas, com a persona · hola@9xadn.com |
| **Persones** | Qui obre un compte, amb 18 anys o més. També tercers, si surten en un títol o en un nom de fitxer d'un repo públic |
| **Dades** | Correu, contrasenya protegida, el codi que enviem al correu (protegit, i val 10 minuts), clau de l'app de codis si en fa servir, IP i esdeveniments de seguretat, repos triats, registre de l'organisme, respostes i anotacions d'obertura |
| **Què no es desa** | Codi, text dels issues, comentaris i noms dels autors (CTO65). Cap credencial de GitHub de ningú |
| **Per a què i amb quina base** | Fer funcionar el servei que la persona demana (contracte). Protegir els comptes (interès legítim). Res més: ni telemetria, ni publicitat, ni model d'IA extern |
| **On** | Servidor d'OVHcloud a Estrasburg. Els correus, també per OVHcloud. OVHcloud en fa una còpia sencera de manera automàtica (opció Standard), sense cap instantània manual. La freqüència no és clara: la guia diu cada setmana i el panell diu cada dia, però el 23/12 n'hi havia una de sola, del 21/12. Comptem amb la pitjor, la setmanal: és la que diu la política (es poden perdre fins a uns 7 dies). Segons la seva [guia](https://docs.ovhcloud.com/en/guides/bare-metal-cloud/virtual-private-servers/using-automated-backups-on-a-vps) i la [pàgina del producte](https://www.ovhcloud.com/en-ie/vps/vps-backup/), n'hi ha una de sola, es guarda una setmana i és al mateix centre de dades. Al panell n'hi surt una, del 21/12 |
| **Quant de temps** | Fins al 28/2/2027. Baixada fins al 14/3, dia en què s'esborra del servidor. Cap còpia després del 30/3. Seguretat, 90 dies i fins a 14 més dins d'una còpia xifrada |
| **Qui hi accedeix** | El programa, cada dia. Una persona, només a petició o per una avaria (MARCA40) |

**És necessari?** L'organisme treballa sol cada dia, també quan la persona no hi és, i per això el registre és al servidor i l'hem de poder llegir. Qui no ho vulgui té la beta A, on el registre no surt del seu navegador: és una alternativa real, i la política ho explica

**La IP i els esdeveniments de seguretat** són l'única manera de veure qui prova d'entrar a un compte. Es guarden 90 dies i no serveixen per a res més. L'interès de la persona no en surt perjudicat.

## 3. Riscos

El nivell és una estimació, no un càlcul. «Després» vol dir amb les mesures funcionant i comprovades.

| # | Què pot passar | Avui | Mesures | Després |
|---|---|---|---|---|
| R1 | Algú de 9xADN llegeix un registre sense motiu | Alt | Dos únics motius, amb anotació i avís. L'ordre que ho anota és prevista per al 29/12. Fins que hi sigui, **ningú no obre cap registre**. No és una barrera contra qui té `root` | Mitjà |
| R2 | Algú entra al servidor i s'endú comptes i registres | Alt | Serveis aïllats, sortida tancada, revisió de seguretat independent sense cap troballa alta oberta. **L'auditoria externa ve després d'obrir** (CTO54 bis). El contingut surt de repos públics; el més delicat és el correu, la IP i qui mira què | Mitjà, confirmat per la revisió |
| R3 | Algú entra al compte d'un altre | Alt | Cada entrada demana la contrasenya i un codi enviat al correu. Límit d'intents i avisos. L'app de codis és opcional; el dia d'obrir encara no hi haurà la pantalla per activar-la. **Qui controli el correu d'algú pot canviar-ne la contrasenya i entrar**, llevat que tingui l'app activada. Decisió de l'Albert del 23/12, perquè l'alta sigui fàcil: només hi ha dades de repos públics | Mitjà |
| R4 | Una persona veu dades d'una altra | Alt | Un motor i un usuari del sistema per plaça; la plaça surt de la sessió i no del navegador | Baix |
| R5 | Queden dades després d'esborrar | Alt | Esborrat únic, amb 7 dies per aturar-lo. Còpies xifrades de 10 dies i, com a molt, 7 més dins de la d'OVHcloud: 25 dies en total. Res al portàtil d'Albert. **Avui encara en queden restes al disc:** mira la nota de sota la taula | Baix |
| R6 | El registre revela interessos o feina | Mitjà | Només repos públics, dades mínimes, política clara | Baix |
| R7 | Surten dades de tercers | Mitjà | Ja són públiques; no es desen autors ni comentaris | Baix |
| R8 | L'alta oberta s'utilitza per molestar algú o saturar el correu | Alt | Correu verificat, límits per IP i adreça, topall de correus i interruptor | Baix |
| R9 | La persona no entén que podem llegir el registre | Mitjà | Ho diu la política de privacitat, enllaçada al primer pas, sobre el botó, amb qui és el responsable i per a què són les dades. El revisor el [confirma com a mitjà](https://github.com/qtorb/9xadn/issues/167#issuecomment-7998389826). **L'alta mateixa no ho diu:** decisió de l'Albert del 23/12, perquè sigui simple. Qui no obri l'enllaç no ho sabrà. Només hi ha dades de repos públics | Mitjà |
| R10 | Una avaria fa perdre fins a uns 7 dies de registre, o tot | Mitjà | La política ho diu; la persona es pot baixar l'organisme. **Avui cap còpia fora del servidor conté els comptes de la beta; si es perdés el disc, caldria tornar-se a donar d'alta.** Serà així fins que OVHcloud en faci una de posterior a l'obertura: l'única que hi ha és del 21/12. Una còpia xifrada nostra fora del servidor és pendent per a després d'obrir | Mitjà |
| R11 | S'hi apunta un menor | Mitjà | Declaració de majoria d'edat. No es comprova | Mitjà |

**R5, què queda avui al disc després d'esborrar.** L'assaig del 23/12 ho va trobar llegint el disc sencer. Per veure-ho cal ser administrador del servidor o tenir-ne el disc o la còpia; l'app no ho ensenya a ningú.

- **Restes del que s'ha esborrat,** el correu inclòs, a l'espai lliure, fins que s'hi escriu al damunt. Només es poden llegir amb permisos d'administrador i mirant el disc en brut. Cap esborrat no s'acaba abans del 30/12, i la neteja s'instal·la en dues parts:
  - **Abans del 29/12:** després de cada esborrat el servidor allibera els blocs, i no deixa cap còpia sense xifrar al disc. En poden quedar algunes restes. Si aquesta part no hi és a temps, el CTO atura la tasca que esborra fins que hi sigui.
  - **Abans del 15/1/2027:** l'eliminació completa, dins dels 30 dies promesos (els de qui ho demani avui s'acaben el 22/1). Si no hi arriba, corregim la política i avisem les persones afectades abans del 22/1.
- **L'identificador de l'organisme,** que és el nom de la seva carpeta, al diari intern del disc, fins que s'hi escriu al damunt. És un valor a l'atzar i, esborrats el compte i les còpies, no porta a ningú.
- **La referència interna del compte,** 90 dies al registre de seguretat i fins a 14 més dins d'una còpia xifrada, al costat de la IP i sense el correu. És a posta: serveix per investigar un atac. També és uns dies, fins a completar els 30 des que es demana, a la llista de comptes esborrats: així, si es restaura una còpia antiga, el compte no torna.

Amb les dues parts instal·lades, el risc és baix i no s'afegeix als que s'accepten a la signatura.

**Què la podria aturar:** si la revisió de seguretat deixa el R2 en alt, no es pot signar. Caldria corregir-ho o consultar l'AEPD abans d'obrir, i la consulta pot durar vuit setmanes o més.

## 4. Abans de signar

- [ ] Revisió de seguretat independent de **beta-rc2**, sense cap troballa alta o crítica oberta, i R2 i R3 confirmats com a mitjans. La de beta-rc1 es va [signar el 23/12](https://github.com/qtorb/9xadn/issues/167#issuecomment-7996408819) i val només per a aquell commit
- [ ] Assaig de beta-rc2 en una màquina virtual: actualització des de beta-rc1 amb comptes creats, alta sencera i entrada amb els dos sistemes
- [x] Amb beta-rc1, i no canvia: dos comptes de prova: cap veu res de l'altre. Assaig del 23/12 en una màquina virtual, [abans](https://github.com/qtorb/9xadn/blob/claude/project-thread-pozfh4/docs/verificacio/beta-rc1/maquina1_03_tanques-sh.log) i [després](https://github.com/qtorb/9xadn/blob/claude/project-thread-pozfh4/docs/verificacio/beta-rc1/maquina1_08_tanques-sh-despres-del-reinici.log) de reiniciar
- [x] Baixar-se l'organisme i esborrar-ho tot, comprovat a la mateixa màquina virtual ([registre](https://github.com/qtorb/9xadn/blob/claude/project-thread-pozfh4/docs/verificacio/beta-rc1/maquina1_09_esborra-sh.log)). El compte i la plaça s'esborren. La cerca al disc sencer hi troba restes: és la nota de l'R5
- [ ] Codi de l'alta rebut en una adreça real de fora (la prova de l'Albert al mòbil). Els altres correus surten per la mateixa cua i es proven a l'assaig
- [x] Política posada al dia amb l'alta curta i publicada el 23/12 en els tres idiomes (PR 233): ja no diu que calgui l'app de codis ni desar els 10 codis ni que la persona hagi llegit un avís. L'alta no en porta cap: enllaça la política
- [x] Acord d'encarregat d'OVHcloud desat (23/12). El fitxer és la versió 7.0 de la filial irlandesa, perquè l'enllaç que va donar el CTO era el d'aquella pàgina. L'acord forma part del contracte d'OVHcloud. El CTO substituirà el fitxer pel de la filial del contracte de l'Albert
- [x] La còpia automàtica del servidor és l'opció Standard, n'hi ha una de sola i cap instantània manual (panell d'OVHcloud, 23/12)
- [x] [Interruptor de les altes](https://github.com/qtorb/9xadn/blob/claude/project-thread-pozfh4/docs/verificacio/beta-rc1/maquina2_03_vps-sh-obertura.log) i [procediment de bretxes](../ops/04_bretxes.md) provats un cop, a l'assaig ([simulacre](https://github.com/qtorb/9xadn/blob/claude/project-thread-pozfh4/docs/verificacio/beta-rc1/maquina2_10_bretxa-sh.log): 21 segons)

## 5. Quan s'ha de tornar a mirar

Repos privats (GitHub App), model extern, telemetria, més de 50 places, allargar més enllà del 28/2, l'informe de l'auditoria externa o qualsevol incident.

## Signatura

| | |
|---|---|
| Responsable | Albert Garcia Pujadas |
| Decisió | ☐ Es pot obrir · ☐ Encara no |
| Accepto com a mitjans els riscos R1, R2, R3, R9, R10 i R11 | ☐ Sí · ☐ No |
| Data | |
