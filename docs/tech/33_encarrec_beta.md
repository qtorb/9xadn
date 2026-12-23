# 33 · Encàrrec de la beta amb compte (objectiu, Dl 28/12)

23/12/2026 · CTO (Claude) · Estat: **encarregat**. Albert (23/12/2026, 08:15 UTC): «TAN AVIAT COM HI SIGUI, objectiu Dl 28/12: alta oberta amb compte i un organisme que treballa sol cada dia. Només repos públics i 50 places.» És el **punt C** del seu missatge. L'abast i la data són seus. El disseny és del CTO: val per construir i Albert el pot canviar.

**El punt A passa davant.** La beta al navegador (9xadn.com/beta), sense compte ni servidor, s'obre avui i té un encàrrec a part. Res d'aquest document la pot frenar: el Builder comença aquí quan A és oberta.

**Substitueix el calendari i l'abast del [doc 31](31_encarrec_pilot.md).** D'aquell document només valen les parts que aquí es citen. Si es contradiuen, mana aquest.

**L'aposta:** qualsevol persona s'apunta sola, hi posa fins a 3 repos **públics** de GitHub i cada dia veu a l'app què ha trobat el seu organisme. 50 places; després, llista d'espera.

## 0. La llista per obrir, i res més

| Imprescindible | Peces |
|---|---|
| 1. Un motor per compte | B1, B4, B9 |
| 2. Alta pública | B3, B4 |
| 3. Baixar-se l'organisme | B5 |
| 4. Esborrar-lo i recuperar la contrasenya | B6, B7 |
| 5. BUILDER212, 213 i 214 | B2 |
| 6. L'app desplegada amb el correu funcionant (punt B d'Albert) | Fora d'aquest encàrrec: fil de l'E21 |

A més, **B8** és l'ordre que anota i avisa quan s'obre un registre: Albert la mantenia de la P4 a les 08:12 i no surt a la llista de les 08:15. Si no hi arriba, la beta obre i **ningú obre cap registre de ningú** fins que hi sigui.

**Després d'obrir:** E22, E24, P2b (pàgina per obrir el fitxer), `auditd`, repos privats amb GitHub App, canviar de repos des de l'app, i esborrar les entrades del registre de seguretat als 90 dies (P3, punt 6). Aquesta última té límit: la primera entrada d'un compte de la beta fa 90 dies el **4/4**.

## 1. Les 50 places, creades d'entrada

**Sí: surt més simple i més segur.** L'instal·lador, que corre un sol cop com a root, crea les 50 places. Fer l'alta només vol dir ocupar-ne una de lliure, i cap procés exposat a internet no necessita root.

| | Places creades d'entrada | Crear-les a cada alta |
|---|---|---|
| Root durant l'alta | No | Sí, engegat per una petició de fora |
| Quan pot fallar | A la instal·lació, amb nosaltres davant | De nit, amb una persona esperant |
| Cost | 50 motors engegats encara que estiguin buits | Només els que calen |

**Com queda una plaça `bNN` (01–50)**

- Usuari propi `xen-bNN`, d'un interval d'UID reservat; carpeta pròpia 0700; `xen-motor@bNN` i `xen@bNN` amb temporitzador. `MemoryMax`, `CPUQuota`, `TasksMax` i límit de disc a la plantilla, amb una prova amb 40 respostes de la mida màxima (S10).
- El motor arrenca **també amb la plaça buida** i respon `sense_organisme`. Avui no arrenca si el Xen no existeix. El `XenID` el treu de la seva carpeta, no d'una opció.
- **La llista tancada és plaça → socket, i no canvia mai.** `xen-id` guarda quina plaça té cada compte i la diu amb la sessió; `xen-api` tradueix la plaça amb la llista fixa. Una alta no reinicia res. El navegador no veu ni tria mai la plaça.
- El compte d'Albert té la plaça especial del Xen #1, amb el motor de sempre.
- Mesura la memòria amb 50 motors engegats i posa la xifra a la PR. Si passen d'1,5 GB, activa'ls per socket.

**Quan una plaça es buida** (B6), només torna a quedar lliure quan la tasca de neteja ha comprovat que la carpeta és buida.

## 2. Les peces

Les pantalles de B5 a B8 són al [lliurament 13 de Marca](https://github.com/qtorb/9xadn/pull/158) (C1, D, E, O i R). «Compte» només ensenya files que funcionen.

### B1 · Places i motors

[Doc 31, P1](31_encarrec_pilot.md#p1--un-motor-per-xen-a), punts 4, 5 i 7, i la [PR 156](https://github.com/qtorb/9xadn/pull/156) amb dos canvis:

1. **La llista passa a ser plaça → socket.** Una llista per compte obligaria a escriure un fitxer de root i reiniciar `xen-api` a cada alta.
2. **`SO_PEERCRED` i `PrivateUsers=yes` no van junts.** El nucli dona l'UID tal com es veu des de l'espai d'usuaris del motor. Amb `PrivateUsers=yes`, l'usuari de `xen-api` hi surt com a `nobody` (65534), i el motor refusaria tothom. La plantilla dels motors va sense `PrivateUsers`. **No s'arregla acceptant el 65534:** seria acceptar qualsevol usuari. Cal la prova amb `systemd` de veritat, amb dos motors i un tercer usuari.

### B2 · Molts comptes a `xen-id` (BUILDER212, 213 i 214)

La taula de la [P5 del doc 31](31_encarrec_pilot.md#p5--decisions-pensades-per-a-un-sol-compte-e), només aquestes tres files, amb les seves proves. I `UnSolCompte` surt del servei.

**A més, les troballes de la [revisió independent](https://github.com/qtorb/9xadn/issues/167) del 23/12.** Les S1, S2 i S3 són altes i bloquegen l'obertura; les he comprovat al codi. Cada una es tanca amb la prova que diu la revisió. Fes-ne dues PR, perquè B2 creix.

| Troballa | Què cal |
|---|---|
| **S1** · Tot `xen-id` s'atura mentre es calcula una contrasenya **o s'envia un correu** | Bloqueig per compte, Argon2id fora del pany global i amb cua limitada, i correus en una cua amb un treballador a part. La cua ha de sobreviure a un reinici, i un enllaç d'un sol ús no hi pot quedar en clar: xifrat amb la `Caixa` |
| **S2** · La taula d'IP plena refusa tothom de nou (`xen-id` i `xen-api`) | Desallotjar l'entrada més vella i un segon comptador per /48. Fins llavors, `app.9xadn.com` sense registre `AAAA` |
| **S3** · El registre de seguretat creix amb peticions anònimes i es llegeix sencer amb el pany agafat | Consulta per compte amb índex i límit de 200; el fre, acotat a 24 hores; els intents contra adreces desconegudes, agregats per hora |
| **S4** · Qui sap una adreça en pot deixar fora el titular | **Entra abans d'obrir.** Els errors d'una IP no bloquegen les altres, amb un topall per compte més alt per als atacs repartits. Com a màxim un avís de bloqueig al dia |
| **S5** · El TOTP es pot provar sense límit amb una sessió i la contrasenya | A `reautentica`, un segon factor dolent va a `falladaSegon` |
| **S6** · El temps de resposta diu si hi ha compte | Ho resol la cua de S1. La prova d'enumeració mesura també restabliment i recuperació |
| **S8** · Qualsevol engega el fre global | Un avís al dia com a màxim. Llindar: 3 comptes diferents (no peticions), o el 10 % dels comptes si és més. Una recuperació ja començada no s'allarga |
| **Bretxes** · Falta una ordre d'emergència | `xen-id tanca-sessions`, que tanca totes les sessions de tots els comptes i ho anota. La demana el procediment de bretxes |
| **S9** · `TOTPNou` sobreviu a una recuperació aturada | Esborrar-lo en aturar i en caducar |

### B3 · Alta pública

**Pantalles i textos:** [lliurament 15 de Marca](https://github.com/qtorb/9xadn/pull/158), en català, castellà i anglès, a `app.9xadn.com/beta?l=ca|es|en`. Se'n segueix el camí (avís → correu i contrasenya → codi → TOTP → 10 codis → repos), amb els canvis d'aquí sota.

1. **El correu es confirma amb un codi de 6 xifres,** no amb un enllaç: 15 minuts, 5 intents i lligat al navegador que l'ha demanat. Fins que no és bo no hi ha compte ni plaça ocupada. La contrasenya es queda al navegador i només viatja amb el codi: així el servidor no calcula cap Argon2id ni desa res per a una adreça sense confirmar.
2. **La resposta és sempre la mateixa,** tingui compte o no. Si ja en té, el correu li ho diu. Mateix codi i temps semblant (BUILDER214).
3. **Es demana la declaració de tenir 18 anys o més.** Es desa la versió de l'avís acceptada i la data.
4. **El compte neix sencer o no neix.** Compte, TOTP confirmat, 10 codis i plaça, en una sola transacció, després de comprovar el primer codi TOTP. En confirmar el correu es reserva una plaça 30 minuts. Si la persona tanca abans d'acabar, torna a començar. Dues persones alhora per l'última plaça: una entra i l'altra veu «ple».
5. **Només la persona veu el TOTP i els codis.** Ni logs, ni correus, ni la consola del servidor.
6. **Límits:** 5 sol·licituds per hora i IP (l'IPv6, per /64), 3 correus al dia per adreça, i **60 correus d'alta per hora entre tots**, reenviaments inclosos. OVHcloud n'admet uns 200 per hora i la mateixa bústia porta els avisos de seguretat, que no compten ni s'aturen per aquest topall. Un correu que falla no deixa res a mitges.
7. **L'interruptor.** `xen-id altes obre|tanca|estat`, amb efecte a la petició següent i sense reiniciar res. **Per defecte, tancades**, també després d'instal·lar i si el fitxer falta o no es pot llegir. Tancades vol dir que tampoc no s'acaba cap alta a mitges; els comptes que ja hi són no ho noten. En arribar als 60 correus es tanquen soles fins a l'hora següent, amb un avís a Albert.
8. **Una plaça per bústia.** Per a aquest recompte, `nom+etiqueta@` és la mateixa adreça que `nom@`. Com a màxim dues reserves de plaça alhora per IP. Si el topall de correus tanca les altes, l'avís a Albert diu quantes IP i quants /48 hi ha darrere.
9. **Cap enllaç d'un correu fa res amb un `GET`** (val per a B7): alguns antivirus els obren sols.
10. **Ple:** es diu abans de demanar cap dada (B10), i la pantalla porta a la llista d'espera que ja hi ha a 9xadn.com. No se'n fa cap de nova. Una sol·licitud amb la beta plena no envia cap correu.

### B4 · Triar repos i néixer

0. **Es pot deixar per després:** sense cap repo, l'app torna a ensenyar aquesta pantalla. La primera lectura es fa de seguida, no l'endemà.
1. **D'1 a 3 repos,** `propietari/nom` o l'adreça de GitHub, validats amb una expressió tancada. No cal que siguin de la persona, perquè són públics.
2. **El motor no té xarxa i ha de continuar així.** Rep l'ordre `neix`, comprova que la plaça és buida i deixa una sol·licitud a la seva carpeta. Una unitat `.path` de `systemd` engega el procés de la plaça, que sí que pot sortir a GitHub.
3. **Aquell procés comprova cada repo** (existeix i `private` és fals), crea l'organisme i fa el primer cicle de seguida. Si un repo no hi és o és privat, no crea res i l'app diu quin és i per què. GitHub respon 404 en tots dos casos: el text no pot afirmar quin dels dos és.
4. **L'app ensenya l'estat:** sense repos, preparant, a punt, o l'error. Un repo que més endavant passa a privat o desapareix surt com a tal, i no com un dia sense res.
5. **El token:** un de nou, de només repos públics i sense cap permís més, en una credencial xifrada que només llegeix `xen@bNN`. **Mai el del Xen #1.** Una prova del desplegament ha de fallar si el token veu cap repo privat.
6. **Sense alertes de Dependabot.** GitHub respon 403 als repos d'altres, i avui això quedaria com a font fallida cada dia. A la beta no es demana aquesta ruta, sense tocar els vectors, `RulesHash` ni el Xen #1.
7. **Hora dels cicles:** repartits entre les 05:00 i les 07:00 UTC, lluny del Xen #1. GitHub compta [5.000 peticions per hora i persona](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api), no per token: 50 cicles de 40 en són 2.000 com a màxim, i el Xen #1 surt del mateix compte.
8. Mode `agenda`, sense sorteig i **sense model extern**.

### B5 · Baixar-se l'organisme

[Doc 31, P2](31_encarrec_pilot.md#p2--exportar-des-de-lapp-b), sencera. La pantalla no pot dir que el fitxer es pugui obrir sense nosaltres: la P2b ve després.

### B6 · Esborrar compte i organisme

[Doc 31, P3](31_encarrec_pilot.md#p3--esborrar-compte-i-xen-c), punts 1 a 5 i 7. Canvis: esborrar vol dir buidar la plaça, no treure l'usuari ni les unitats; i també s'esborren les sol·licituds d'alta d'aquella adreça. La tasca de root corre cada hora i no rep res de fora, només llegeix les marques de `xen-id`.

### B7 · Pantalles dels enllaços dels correus

[Doc 31, P3](31_encarrec_pilot.md#p3--esborrar-compte-i-xen-c), punt 8: restablir la contrasenya, aturar una recuperació o un esborrat, i acabar la recuperació de 7 dies.

- **Avís fix dins de l'app** si hi ha una recuperació en marxa, amb el botó per aturar-la (S7). Sense això, qui controli el correu d'una persona es pot quedar el compte sense que ella ho vegi.
- **Cap text visible diu «Xen»:** avui `web/xen/xen.js` encara ho fa. És «el teu organisme» (MARCA45).

### B8 · Anotar i avisar una obertura

[Doc 31, P4](31_encarrec_pilot.md#p4--obertures-dun-registre-d), punts 1 a 4, 6 i 7. Sense el punt 5 (`auditd`).

### B9 · Desplegament i assaig

1. Tot a `deploy/beta/`. `deploy/e21/` no es toca.
2. **El Xen #1 no canvia de binari.** Avui fa servir `/usr/local/bin/xen-run` i `/usr/local/bin/xen-motor`. Els de la beta van a `/usr/local/lib/xen-beta/`. L'instal·lador compara l'empremta dels del Xen #1 i de les seves unitats abans i després, i es desfà si han canviat.
3. **`xen-id` i `xen-api` sí que se substitueixen,** perquè són els mateixos per a tothom. Abans, còpia de la base de comptes. El compte d'Albert ha de continuar entrant amb la mateixa contrasenya i el mateix TOTP, i veure el Xen #1.
4. **Tallafoc:** l'interval d'UID de les places surt només pel 443. Un usuari fora de l'interval, res.
5. **Un sol guió,** que es pot repetir, que es desfà sol si falla i que acaba amb les altes **tancades**.
6. **Assaig sencer en una màquina virtual** amb Ubuntu 26.04, des de l'estat real d'avui: tres altes, repos bons i dolents, baixar, esborrar, reiniciar i tornar enrere.

## 3. Calendari

| Dia | A `main`, revisat i verd |
|---|---|
| Dc 23/12 | La beta al navegador (A). Després, B1 i B2 |
| Dj 24/12 | B1, B2, B5 |
| Dv 25/12 | B3, B4 |
| Ds 26/12 | B7, B6, B8 |
| Dg 27/12 | B9, assaig sencer a la màquina virtual. Etiqueta git `beta-rc1` i final de la revisió independent |
| **Dl 28/12** | Matí: desplegament al VPS amb les altes tancades. Tarda: assaig amb un compte nou. Si tot és bo, obrim |

Són objectius. **Si falta un punt imprescindible o hi ha una troballa alta oberta, no s'obre**, i Albert en rep el dia nou. La llista no es retalla.

**Revisió independent.** Un Claude que no hagi escrit el codi mira `xen-id`, `xen-api` i l'alta. Comença amb B1 i B2 el 24/12, a mesura que les branques són verdes, i es tanca sobre `beta-rc1`.

## 4. Com es treballa

- **Permís d'Albert (23/12), fins que C sigui oberta:** «pots posar l'etiqueta seguretat-revisada, fusionar i publicar sense esperar-me tot el d'A, B i C que hagis revisat tu i tingui les proves en verd». El CTO revisa, etiqueta i fusiona. El Builder no etiqueta ni fusiona res seu.
- **Dos carrils:** motors (B1 → B5 → B4) i comptes (B2 → B3 → B7 → B6). B8 i B9, al final.
- **PR petites contra `main`.** Si una depèn d'una altra que encara no hi és, surt de la seva branca. Es fusiona amb *merge commit*, no amb *squash*, perquè la següent conservi els commits revisats.
- Un commit nou treu l'etiqueta i obliga a tornar a revisar.
- Un fitxer de verificació per PR, a `docs/verificacio/`. Els `cmd/` nous entren a `security/camins-sensibles.txt` abans de res.
- Els vectors, `RulesHash`, `DetectorsHash` i els formats del registre i de la `9X02` no canvien.
- Els textos de les pantalles, en una sola taula per idioma. L'alta surt en català, castellà i anglès, perquè Marca ja els té. La resta de l'app, en català segur; els altres dos, si hi caben.

## 5. Final de la beta

L'últim dia continua sent el **28/2**, que Albert ha triat avui per al pilot: la CTO30.2, que ens deixa llegir els registres, demana una data de final. Baixada fins al 14/3, dia en què s'esborra tot del servidor sense espera; últimes còpies, 28/3; límit, 30/3. L'ordre de tancament no cal per obrir, però sí abans del 14/2, quan surt el primer avís.

## 6. Què va just

1. **El 28/12 només surt si res no falla.** Són nou peces en quatre dies, amb Nadal pel mig, després d'acabar A, i la revisió del 23/12 ha fet créixer B2 amb tres troballes altes. No hi ha cap dia per corregir una troballa greu.
2. **La peça amb més risc de fer tard és B6** (esborrar, amb còpies incloses). Després, B3.
3. **Sense correu no hi ha alta.** OVHcloud no ofereix TLS 1.3 (comprovat des del VPS el 23/12): `xen-id` hi envia amb TLS 1.2, només amb ECDHE i xifrat autenticat, i sempre comprova el certificat i el nom. L'àlies `notify@9xadn.com` surt pel compte `albert@9xadn.com`.
4. **«30 dies, còpies incloses»** depèn de la còpia d'OVHcloud, i encara no s'ha confirmat al panell quina opció té el VPS.
5. **L'avís, la política i l'avaluació d'impacte.** Les altes no s'obren fins que Albert signi l'avaluació (CTO30.5). El text i les comprovacions que ha de tenir fetes són al §4 del doc 35, a la [PR 145](https://github.com/qtorb/9xadn/pull/145).
