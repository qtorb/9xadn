# 29 · Encàrrec M1 i prova 2: migrar el Xen #1 (Dc 23 – Dv 25/12)

21/12/2026 · CTO (Claude) · Estat: **aprovat** (22/12/2026). Ho demana Albert (21/12/2026). Base: CTO51, CTO65 (doc 26 §1.7), l'E17 ([doc 15 del Builder](../builder/15_e17_9x_v2.md)) i la fita F5 del doc 25. Decisió nova: CTO70, **aprovada amb una condició** (§7). Substitueix la guia del §4 del doc 15 i el recorregut de la F5 del doc 25.

> **Dates noves (Albert, 23/12/2026).** La prova s'avança tres dies: el 26 passa a ser el **23**, el 27 passa a ser el **24** i el 28 passa a ser el **25**. No canvia cap criteri. **Reserva:** si l'assaig del portàtil falla o el token temporal no hi és, es fa el 26–28/12, amb els mateixos passos; llavors les fonts noves i la resta de l'E21 van després, no abans. [Calendari del 23/12](25_pla_v0.1_provadors.md#calendari-vigent-albert-23122026).

## 0. En poques paraules

- **El recorregut** és **VPS → portàtil → VPS**, perquè el Xen #1 viu al VPS des del 21/12. No cal cap màquina nova (CTO32-tel).
- **Es mou el Xen de veritat, com diu la CTO70 aprovada (canvi del 22/12).** Durant unes hores vam proposar fer-ho amb una còpia (CTO70 bis), perquè no hi havia `root` al VPS. Ara `albert` té `sudo` complet ([PR 129](https://github.com/qtorb/9xadn/pull/129)) i ja no cal.
- **Un dia de vida a cada lloc.** El cicle del 23 es fa al VPS, el del 24 al portàtil i el del 25 un altre cop al VPS.
- **Mai dos Xens alhora.** Abans de marxar, el Xen es posa en pausa, i la versió del VPS no llegeix res fins que torna. **Ningú no fa servir l'app del Xen mentre és fora** (§1).
- **Al portàtil, un cicle curt i res més.** Hi és menys d'una hora, i després s'hi esborra tot (condició d'Albert).
- **Què demostra.** Que la identitat, la memòria i el criteri viatgen sencers, i que el Xen en servei continua vivint en una altra màquina i un altre sistema, i torna.
- **Falta una peça de codi per a la prova:** que `xen-run` funcioni al Windows del portàtil. `importa --substitueix` no hi cal: amb `root`, la versió vella s'aparta a mà.
- **Què necessita d'Albert:** un token temporal de GitHub per al portàtil (§7).

He assajat el recorregut a Linux amb un Xen sintètic (21/12 i 22/12): els hashos coincideixen, el registre vell és prefix exacte del nou, un byte canviat dona `locked`, l'intercanvi de carpetes de la tornada deixa el mateix registre, i la marxa enrere torna al d'abans.

## 1. Paranys que l'encàrrec evita

| Parany | Què passaria | Com s'evita |
|---|---|---|
| **El temporitzador del VPS segueix viu** | El VPS faria el cicle del 24 a les 04:00 UTC i el portàtil el seu: dos registres diferents amb la mateixa identitat | Pausa **abans** d'exportar. `tick` en pausa surt amb codi 0 i no llegeix res |
| **Algú fa servir l'app mentre el Xen és fora** | Respondre una troballa escriu al registre del VPS encara que estigui en pausa (comprovat el 22/12), i «Reprèn» treu la pausa. Els camins se separen i aquella resposta es perdria | Del pas 2 al 10, `xen-api` i `xen-motor` aturats i desactivats, i `xen-local` tancat. Al pas 8, si el hash del VPS no és el de la sortida, **s'atura la prova** i no es mou res |
| **Cicle ja fet** | Si el portàtil prova de fer el cicle el mateix dia 23, respon «ja fet» i semblaria que ha funcionat | El cicle del portàtil és el del dia 24 UTC, i M0 exigeix un cicle nou amb lectures |
| **Lectura anònima** | Sense token, els repos privats fallen i el cicle surt buit | M0 refusa l'avís `sense_token` i qualsevol `font_fallida` |
| **Windows** | `xen-run` es compila per a Windows, però no s'hi ha provat mai. `syncDir` fa `fsync` d'una carpeta, i això a Windows probablement falla | Feina de CI a `windows-latest` (§2.2) |
| **Carpeta vella esborrada massa aviat** | Si la tornada falla, no hi hauria on tornar | La versió vella s'aparta a `/var/lib/xen-abans-prova2`, i no s'esborra fins que el cicle del 25 ha anat bé |

## 2. Què ha de fer el Builder (M1)

1. **`xen-run importa --substitueix`** (**després de la prova**, no l'endarrereix; servirà perquè altres persones moguin el seu Xen sense `root`). Sense l'opció, tot continua igual (`exists`). Amb l'opció, substitueix el Xen que ja hi ha només si:
   - la capçalera és idèntica i els `Events` que hi ha són un **prefix exacte** dels que arriben; si no, `diverged` i no escriu res;
   - el Xen que hi ha és **en pausa**; si no, `not_paused` i no escriu res;
   - té el bloqueig del Xen; si no, `busy`.

   La versió vella no s'esborra: va a `<data>/.arxiu/<XenID>-<12 hex del hash>/`. Si el registre que arriba és el mateix, no fa res i ho diu. Si el procés es talla en qualsevol punt, sempre queda sencera una de les dues versions, i tornar a executar l'ordre acaba la feina.
2. **Windows.** Una feina `windows-latest` al CI, amb `go test ./adapter/ninex ./adapter/journal/files ./cmd/xen-run`. Si `syncDir` hi falla, corregeix-ho només per a Windows i explica què es perd. Els vectors `v1.9x` i `v2.9x` han de donar els mateixos bytes que a Linux.
3. **`xen-run identitat --data DIR --xen ID [--conte FITXER]`**, només lectura. Una línia per camp:
   - `XenID`, SHA-256 de la capçalera, hash del registre, nombre de cicles, dia de l'últim cicle i `en pausa: sí|no`;
   - amb `--conte`, si el registre d'aquell altre fitxer (`.9x` o `trajectory.json`) és un prefix exacte del d'aquí;
   - cap mode ni nombre d'esdeveniments, per no trencar el cec (CTO62 bis).
4. **`xen-run pause` i `resume` sense `--day`** en un Xen v2: el dia del rellotge.
5. **Una prova d'extrem a extrem** al CI amb el recorregut del §4 sobre un Xen sintètic, inclosos M6, M7 i M9.
6. **Posar al dia** el §4 del doc 15, amb un enllaç a aquest document.
7. **Res fora de lloc.** Amb `--data` i `--out`, `xen-run` no escriu res enlloc més. Una prova ho comprova, perquè esborrar la carpeta de la prova ho esborri tot (M10).

El format del registre i el de la `.9x` **no es toquen** (CTO13): els vectors han de passar sense canviar-los.

**Data:** els punts 2 a 7 ja són a `main` des del 22/12 (PR 126), a temps per a l'assaig del 23. El punt 1, després.

## 3. Criteris de superació

Tots han de donar **sí**. «Hash» és el SHA-256 de `trajectory.json`, el que escriuen `exporta`, `importa` i `identitat`.

| # | Criteri | Com es comprova (sí/no) |
|---|---|---|
| **M0 · Vàlida** | El Xen ha viscut de veritat al portàtil | El cicle del 24 al portàtil és **un sol** cicle nou, amb entre 1 i 40 peticions, 0 `font_fallida` i sense l'avís `sense_token`. Si no, **invàlida, no superada** |
| **M1 · Anada byte a byte** | Al portàtil arriba el mateix Xen | Hash al VPS després de la pausa = hash de la importació al portàtil |
| **M2 · Tornada byte a byte** | Al VPS torna el mateix Xen | Hash al portàtil després de la pausa = hash de la importació al VPS |
| **M3 · Es reprodueix de zero** | Cada màquina ho pot refer sola | `xen-run verify` acaba amb codi 0 al portàtil i al VPS, a l'anada i a la tornada. Cada `.9x`, importada en una carpeta buida a **totes dues** màquines, dona el mateix hash |
| **M4 · Identitat i memòria** | És el mateix, i no ha perdut res | `identitat --conte` amb la `.9x` del 23 diu que el registre final la conté com a prefix exacte, i el SHA-256 de la capçalera és el mateix a tots els passos |
| **M5 · Un sol Xen viu** | No s'ha bifurcat | El registre del servei al VPS del 24/12 a les 04:00 UTC diu «Xen en pausa: cap lectura, cap cicle», i just abans de la tornada el hash del VPS és encara el de la sortida |
| **M6 · Cap secret viatja** | La `.9x` no porta res de la màquina | Al CI: amb un token, un nom de màquina, un usuari i un camí sentinella a l'entorn, cap no surt als blocs oberts de la `.9x`. Els blocs són només `trajectoria` i `obs/…` |
| **M7 · Fitxer malmès** | No s'importa res trencat | Un byte canviat o una frase equivocada donen `locked`, i la carpeta de dades queda igual |
| **M8 · Cap dia perdut** | La vida continua | `show` ensenya un cicle, i només un, els dies 23, 24 i 25 |
| **M9 · No es barreja** | Un camí diferent es detecta | `identitat --conte` diu «no» quan compara el Xen amb un registre bifurcat |
| **M10 · Portàtil net** | No hi queda res de la prova | Després de la tornada verificada, la carpeta `9xadn-prova2` no existeix, i una cerca de l'`XenID` i de `github_pat_` a les carpetes de l'usuari no troba cap registre obert ni cap token |
| **M11 · La validació no es toca** | El sorteig encara val | Després de la tornada, `verify --sorteig /var/lib/xen-sorteig/sorteig.json` acaba amb codi 0, i l'empremta és la de `validacio/sorteig.sha256` |

**La prova passa** el Dv 25/12, quan el cicle de les 04:00 UTC al VPS ha anat bé (M8) i tots els altres són «sí». El senyal es publica el Dl 28/12, com estava previst (GTM14).

## 4. El recorregut

Ho executa Claude des del portàtil d'Albert, per SSH, amb el `sudo` sense contrasenya. Tot el que toca el registre corre com a `xen` (`sudo -u xen`); `root` només aparta i posa carpetes. La frase de la còpia surt del gestor de contrasenyes i entra sempre per l'entrada estàndard.

**Dc 23/12, abans del pas 1:** assaig amb els vectors al portàtil, amb el binari de Windows. Posar al VPS el `xen-run` del mateix commit a `/usr/local/lib/xen-prova2/`, comprovant-ne el SHA-256. **El binari del servei no es canvia.**

**Dc 23/12, després de les 04:15 UTC (05:15 a Barcelona), amb l'assaig bo i el token temporal creat.** Res al portàtil: el Xen només es posa en pausa. Des del pas 2 i fins al pas 10, `app.9xadn.com` no ensenya el Xen, perquè `xen-api` i `xen-motor` estan aturats.

| Pas | On | Què | Passa si |
|---|---|---|---|
| 1 | VPS | `identitat`: el cicle del 23 està fet | Últim cicle, dia 23 |
| 2 | VPS | Aturar l'app: `systemctl disable --now xen-api.service xen-motor.service` (no només `stop`: totes dues arrenquen soles si el VPS es reinicia, i `xen-api` engega `xen-motor`). Després, `pause` | «Xen en pausa» |
| 3 | VPS | `systemctl start xen-export.service`; apuntar el hash d'`identitat` | Codi 0 |

**Dj 24/12, entre les 04:15 i les 23:00 UTC, tot seguit i en menys d'una hora**

| Pas | On | Què | Passa si |
|---|---|---|---|
| 4 | VPS | Mirar el registre del servei de les 04:00 UTC | M5 |
| 5 | Portàtil | Crear `9xadn-prova2` amb el binari, el token i les dades. Baixar-hi la `.9x`, importar-la i `verify` | M1 i M3 |
| 6 | Portàtil | `resume` i **un sol** `tick --permet … --mode agenda` | M0 |
| 7 | Portàtil | `verify`, `pause` i `exporta` | Codi 0; apuntar el hash |
| 8 | VPS | El hash del Xen del VPS és encara el del pas 3. Si no, aturar-se (§5) | M5 |
| 9 | VPS | `importa` a una carpeta nova, `/var/lib/xen-torna` (0700, `xen`), `verify` i `identitat --conte` | M2, M3, M4 i M9 |
| 10 | VPS | Amb `xen.timer` aturat: moure la carpeta `<XenID>` vella a `/var/lib/xen-abans-prova2` (0700, `xen`) i posar-hi la nova. `verify --sorteig`, `resume`, i tornar a engegar `xen.timer`, `xen-motor` i `xen-api` (`enable --now`) | M11 i «Xen represa» |
| 11 | Portàtil | **Només si el 10 ha passat:** esborrar `9xadn-prova2` sencera, sense paperera, i buscar que no en quedi res | M10 |
| 12 | GitHub | Albert revoca el token temporal | — |

**Dv 25/12, després de les 04:15 UTC**

| Pas | On | Què | Passa si |
|---|---|---|---|
| 13 | VPS | `show` i `identitat --conte` amb el registre de `/var/lib/xen-abans-prova2` | M8 i M4 |
| 14 | VPS | Esborrar `/var/lib/xen-abans-prova2`, `/var/lib/xen-torna`, la `.9x` de la tornada i `/usr/local/lib/xen-prova2` | — |
| 15 | Repo | Desar `validacio/prova-2-migracio.json` | — |

**«Cicle curt» i «s'esborra tot» (condició d'Albert a la CTO70).** Ho llegeixo així:
- **Curt:** un sol cicle, amb el sostre normal de 40 peticions. No es baixa el sostre: és a les regles del motor (`RulesHash`), i canviar-lo canviaria el criteri del Xen.
- **Tot:** el Xen, el token, el binari i les `.9x` de la prova. **Es queda la còpia de seguretat diària xifrada** de `9xadn-copies`, que ja hi era abans i és la de la CTO4 v2.

**L'informe** porta commit, SHA-256 dels binaris, els dos sistemes (sense nom, IP ni usuari), hora UTC de cada pas, hashos i sí o no de cada criteri. Res dels repos.

## 5. Si alguna cosa falla

- **En tots els casos,** quan el Xen torna a viure al VPS es tornen a engegar `xen-motor` i `xen-api` (`enable --now`).
- **Fins al pas 9:** `resume` al VPS i el Xen continua allà, igual que era. El 24 encara es pot fer el cicle del dia amb `systemctl start xen.service`, i no es perd cap dia.
- **Al pas 10 o el 25:** es torna la carpeta de `/var/lib/xen-abans-prova2` al seu lloc, i `resume`. El cicle del 24 fet al portàtil no s'hi afegeix mai a mà: dos camins no es barregen.
- **Si el hash del pas 8 no quadra,** algú ha escrit al Xen del VPS mentre era fora. Guanya el del VPS, i la prova es repeteix.
- **En tots els casos** es guarden els missatges i els hashos, i el portàtil s'esborra el mateix dia. Es pot repetir el 26–28/12. Si falla per una causa real, i no per una prova invàlida, ho diem i la validació no comença.

## 6. Avís: el sorteig té la data fixada

El sorteig de la validació ja està fet i publicat amb inici el **30/12** (`validacio/sorteig.sha256`), i es fa una sola vegada (BUILDER198). Si una de les dues proves no ha passat el 29/12, la validació no pot començar (CTO62) i cal un sorteig nou amb una altra empremta. L'empremta vella s'ha de conservar, amb el motiu del canvi. Amb les dates noves, la reserva és el 26–28/12, i després només queda el dimarts 29.

**El canvi a `--sorteig` ja està programat.** Segons la [PR 115](https://github.com/qtorb/9xadn/pull/115), un temporitzador d'un sol ús del VPS (`xen-canvi-sorteig.timer`) passa el servei a `--sorteig` el 29/12 a les 12:00 UTC. Tres conseqüències:
- Si una prova no ha passat el 29/12, el canvi es fa igualment. En aquest cas, `xen-run pause` atura els cicles abans del 30/12.
- **El canvi ha de conservar tots els `--permet`.** Es va programar quan el Xen tenia dues fonts, i el 25/12 n'hi entren dues més. Si el temporitzador reescriu la línia només amb les dues primeres, tots els cicles des del 30/12 donen `font_no_permesa`. Cal comprovar-lo quan s'afegeixin les fonts, i tornar a mirar la línia el 29/12 després de les 12:00 UTC.
- **El 13/1 cal tornar a posar un `--mode`** (amb `sudo`): fora dels 14 dies, `tick` amb només `--sorteig` dona `outside_draw`, i el Xen deixa de fer cicles fins que es canvia.

## 7. Decisió

Albert, 22/12/2026: «Aprovo CTO70 amb una condició: al portàtil només s'hi fa un cicle curt i després s'esborra tot.» Aprovada l'opció A amb aquesta condició, aplicada al §4 i a l'M10.

### CTO70 · Recorregut i token temporal (**aprovada amb una condició**, 22/12/2026)

La CTO51 diu que els tokens van com a credencials de `systemd`. Al portàtil no n'hi ha, i cal una excepció.

| Opció | Pros | Contres |
|---|---|---|
| **A · VPS → portàtil → VPS, amb un cicle real al portàtil** i un segon token de només lectura per als mateixos dos repos, amb caducitat de 7 dies | Prova el que diu la tesi: el Xen continua vivint en una altra màquina, i amb un altre sistema operatiu | Has de crear un token (3 minuts al navegador). Viu menys d'una hora al disc xifrat del portàtil |
| B · El mateix recorregut, sense cicle al portàtil | Cap token | Només demostra que un fitxer es copia bé. No es podria dir «continua» |
| C · Fer servir el token del VPS | Cap token nou | Cal `root` i treure un secret de la màquina on està xifrat |

**Recomanació: A.** Si el token es filtra, només permet llegir, i es revoca el 24/12, quan s'acaba la prova.

### CTO70 bis · Fer la prova amb una còpia (**retirada**, 22/12/2026)

La vaig proposar el 22/12 al matí perquè no hi havia `root` al VPS. Albert no la va arribar a aprovar. Aquell mateix dia hi va posar `sudo` complet, i la raó va desaparèixer. Val la CTO70 tal com la va aprovar.
