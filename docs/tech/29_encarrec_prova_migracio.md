# 29 · Encàrrec M1 i prova 2: migrar el Xen #1 (Ds 26 – Dg 27/12)

21/12/2026 · CTO (Claude) · Estat: **aprovat** (22/12/2026). Ho demana Albert (21/12/2026). Base: CTO51, CTO65 (doc 26 §1.7), l'E17 ([doc 15 del Builder](../builder/15_e17_9x_v2.md)) i la fita F5 del doc 25. Decisió nova: CTO70, **aprovada amb una condició** (§7). Substitueix la guia del §4 del doc 15 i el recorregut de la F5 del doc 25.

## 0. En poques paraules

- **El recorregut** és **VPS → portàtil → VPS**, perquè el Xen #1 viu al VPS des del 21/12. No cal cap màquina nova (CTO32-tel).
- **Es fa amb una còpia (canvi del 22/12, CTO70 bis, proposada).** Albert no vol canviar la contrasenya del servidor ni tocar el panell d'OVHcloud, i sense `root` el Xen de veritat no pot tornar al seu lloc. La prova fa servir una còpia del Xen #1 a la carpeta de l'usuari `albert`. El de veritat no es mou, no es posa en pausa i no perd cap dia.
- **Al portàtil, un cicle curt i res més.** Hi és menys d'una hora, i després s'hi esborra tot (condició d'Albert).
- **Què demostra i què no.** Demostra que la identitat, la memòria i el criteri viatgen sencers i que el Xen continua en una altra màquina i un altre sistema. **No** demostra el trasllat del Xen en servei. El senyal ha de dir «una còpia del Xen #1».
- **Falta una peça de codi per a la prova:** que `xen-run` funcioni al Windows del portàtil. `importa --substitueix` ja no hi cal, i passa a després.
- **Què necessita d'Albert:** un token temporal de GitHub per al portàtil (§7).

El 21/12 vaig assajar el recorregut a Linux amb un Xen sintètic: els hashos coincideixen, el registre vell és prefix exacte del nou i un byte canviat dona `locked`.

## 1. Paranys que l'encàrrec evita

| Parany | Què passaria | Com s'evita |
|---|---|---|
| **Dues còpies vives** | La còpia i el Xen de veritat tenen la mateixa identitat i camins diferents | La còpia només existeix a les carpetes de prova, no torna mai a `/var/lib/xen` i s'esborra el mateix dia |
| **Cicle ja fet** | La `.9x` d'avui ja porta el cicle d'avui: el portàtil diria «ja fet» i semblaria que ha funcionat | Es fa servir la `.9x` **del dia abans**, i M0 exigeix un cicle nou amb lectures |
| **Lectura anònima** | Sense token, els repos privats fallen i el cicle surt buit | M0 refusa l'avís `sense_token` i qualsevol `font_fallida` |
| **Windows** | `xen-run` es compila per a Windows, però no s'hi ha provat mai. `syncDir` fa `fsync` d'una carpeta, i això a Windows probablement falla | Feina de CI a `windows-latest` (§2.2) |
| **Sense `root`** | No es pot instal·lar res ni escriure a `/var/lib/xen` amb un programa nou | Tot el que passa al VPS es fa com a `albert`, a `~/prova-2`, amb un binari propi |

## 2. Què ha de fer el Builder (M1)

1. **`xen-run importa --substitueix`** (**després de la prova**, no l'endarrereix; caldrà el dia que el Xen de veritat es mogui). Sense l'opció, tot continua igual (`exists`). Amb l'opció, substitueix el Xen que ja hi ha només si:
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

**Data:** els punts 2 a 7, a `main` el **Dj 24/12**, per poder assajar al portàtil abans del 27. El punt 1, després.

## 3. Criteris de superació

Tots han de donar **sí**. «Hash» és el SHA-256 de `trajectory.json`, el que escriuen `exporta`, `importa` i `identitat`.

| # | Criteri | Com es comprova (sí/no) |
|---|---|---|
| **M0 · Vàlida** | La còpia ha viscut de veritat al portàtil | El cicle del 27 al portàtil és **un sol** cicle nou, amb entre 1 i 40 peticions, 0 `font_fallida` i sense l'avís `sense_token`. Si no, **invàlida, no superada** |
| **M1 · Anada byte a byte** | Al portàtil arriba el mateix Xen | Hash de la còpia al VPS després de la pausa = hash de la importació al portàtil |
| **M2 · Tornada byte a byte** | Al VPS torna el mateix Xen | Hash al portàtil després de la pausa = hash de la importació al VPS |
| **M3 · Es reprodueix de zero** | Cada màquina ho pot refer sola | `xen-run verify` acaba amb codi 0 al portàtil i al VPS, a l'anada i a la tornada. Cada `.9x`, importada en una carpeta buida a **totes dues** màquines, dona el mateix hash |
| **M4 · Identitat i memòria** | És el mateix, i no ha perdut res | `identitat --conte` amb la `.9x` de sortida diu que el registre final la conté com a prefix exacte, i el SHA-256 de la capçalera és el mateix a tots els passos, i igual que el del Xen de veritat |
| **M5 · El Xen de veritat, intacte** | La prova no l'ha tocat | `sudo -u xen xen-run verify` dona la mateixa línia abans i després, i el cicle de l'endemà a les 04:00 UTC va bé |
| **M6 · Cap secret viatja** | La `.9x` no porta res de la màquina | Al CI: amb un token, un nom de màquina, un usuari i un camí sentinella a l'entorn, cap no surt als blocs oberts de la `.9x`. Els blocs són només `trajectoria` i `obs/…` |
| **M7 · Fitxer malmès** | No s'importa res trencat | Un byte canviat o una frase equivocada donen `locked`, i la carpeta de dades queda igual |
| **M8 · Continua viu en tornar** | També viu un altre cop al VPS | Després de la tornada, un cicle nou a `~/prova-2` amb una gravació sintètica (la de l'E16), i `verify` amb codi 0. L'informe diu que aquest cicle és sintètic |
| **M9 · No es barreja** | Un camí diferent es detecta | `identitat --conte` diu «no» quan compara la còpia amb un registre bifurcat |
| **M10 · Portàtil net** | No hi queda res de la prova | Després de la tornada verificada, la carpeta `9xadn-prova2` del portàtil i `~/prova-2` del VPS no existeixen, i una cerca de l'`XenID` i de `github_pat_` a les carpetes de l'usuari del portàtil no troba cap registre obert ni cap token |

**La prova passa** quan tots són «sí». El senyal es pot publicar el Dl 28/12, després de comprovar el cicle de les 04:00 UTC del Xen de veritat (M5).

## 4. El recorregut

Ho executa Claude des del portàtil d'Albert. No cal cap contrasenya de `sudo`: només les ordres de `xen-run` que ja són permeses. La frase de la còpia surt del gestor de contrasenyes i entra sempre per l'entrada estàndard.

**Dv 25/12 o abans:** assaig amb els vectors al portàtil, amb el binari de Windows.

**Dg 27/12, entre les 04:15 i les 23:00 UTC, tot seguit i en menys d'una hora**

| Pas | On | Què | Passa si |
|---|---|---|---|
| 1 | VPS | `verify` del Xen de veritat, i apuntar-ne la línia | Codi 0 |
| 2 | VPS | Crear `~/prova-2` (0700), copiar-hi el binari i la `.9x` del **26/12** de `9xadn-copies`, i importar-la | El cicle del 27 no hi és |
| 3 | VPS | A la còpia: `pause`, `exporta` i apuntar el hash | Codi 0 |
| 4 | Portàtil | Crear `9xadn-prova2` amb el binari, el token i les dades. Importar i `verify` | M1 i M3 |
| 5 | Portàtil | `resume` i **un sol** `tick --permet … --mode agenda` | M0 |
| 6 | Portàtil | `verify`, `pause` i `exporta` | Codi 0; apuntar el hash |
| 7 | VPS | Importar-la en una carpeta nova de `~/prova-2`, `verify` i `identitat --conte` | M2, M3, M4 i M9 |
| 8 | VPS | `resume` i `cycle` del dia 28 amb la gravació sintètica | M8 |
| 9 | VPS | Repetir el pas 1 | M5 |
| 10 | Portàtil | Esborrar `9xadn-prova2` sencera, sense paperera. Al VPS, esborrar `~/prova-2` | M10 |
| 11 | GitHub | Albert revoca el token temporal | — |
| 12 | Repo | Desar `validacio/prova-2-migracio.json` | — |

**«Cicle curt» i «s'esborra tot» (condició d'Albert a la CTO70).** Ho llegeixo així:
- **Curt:** un sol cicle, amb el sostre normal de 40 peticions. No es baixa el sostre: és a les regles del motor (`RulesHash`), i canviar-lo canviaria el criteri del Xen.
- **Tot:** la còpia, el token, el binari i les `.9x` de la prova. **Es queda la còpia de seguretat diària xifrada** de `9xadn-copies`, que ja hi era abans i és la de la CTO4 v2.

**L'informe** porta commit, SHA-256 dels binaris, els dos sistemes (sense nom, IP ni usuari), hora UTC de cada pas, hashos i sí o no de cada criteri. Res dels repos.

## 5. Si alguna cosa falla

El Xen de veritat no hi participa: no s'hi perd res en cap cas. Es guarden els missatges i els hashos, s'esborra el portàtil igualment el mateix dia, i es repeteix el 28 o el 29 amb la `.9x` del dia abans. Si falla per una causa real, no per una prova invàlida, ho diem i la validació no comença.

## 6. Avís: el sorteig té la data fixada

El sorteig de la validació ja està fet i publicat amb inici el **30/12** (`validacio/sorteig.sha256`), i es fa una sola vegada (BUILDER198). Si una de les dues proves no ha passat el 29/12, la validació no pot començar (CTO62) i cal un sorteig nou amb una altra empremta. L'empremta vella s'ha de conservar, amb el motiu del canvi. Hi ha **un sol dia de marge**, el dimarts 29, que és també el de l'E21b.

**El canvi a `--sorteig` ja està programat.** Segons la [PR 115](https://github.com/qtorb/9xadn/pull/115), un temporitzador d'un sol ús del VPS (`xen-canvi-sorteig.timer`) passa el servei a `--sorteig` el 29/12 a les 12:00 UTC. Per començar la validació no cal `root`. Dues conseqüències:
- Si una prova no ha passat el 29/12, el canvi es fa igualment. En aquest cas, `xen-run pause` (permès sense `root`) atura els cicles abans del 30/12.
- **A partir del 13/1 sí que cal `root`:** fora dels 14 dies, `tick` amb només `--sorteig` dona `outside_draw`, i el Xen deixa de fer cicles fins que es torni a posar un `--mode`.

## 7. Decisió

Albert, 22/12/2026: «Aprovo CTO70 amb una condició: al portàtil només s'hi fa un cicle curt i després s'esborra tot.» Aprovada l'opció A amb aquesta condició, aplicada al §4 i a l'M10.

### CTO70 · Recorregut i token temporal (**aprovada amb una condició**, 22/12/2026)

La CTO51 diu que els tokens van com a credencials de `systemd`. Al portàtil no n'hi ha, i cal una excepció.

| Opció | Pros | Contres |
|---|---|---|
| **A · VPS → portàtil → VPS, amb un cicle real al portàtil** i un segon token de només lectura per als mateixos dos repos, amb caducitat de 7 dies | Prova el que diu la tesi: el Xen continua vivint en una altra màquina, i amb un altre sistema operatiu | Has de crear un token (3 minuts al navegador). Viu menys d'una hora al disc xifrat del portàtil |
| B · El mateix recorregut, sense cicle al portàtil | Cap token | Només demostra que un fitxer es copia bé. No es podria dir «continua» |
| C · Fer servir el token del VPS | Cap token nou | Cal `root` i treure un secret de la màquina on està xifrat |

**Recomanació: A.** Si el token es filtra, només permet llegir, i es revoca el 27/12, quan s'acaba la prova.

### CTO70 bis · La prova 2 es fa amb una còpia (proposada, 22/12/2026)

Albert no vol fer cap canvi de contrasenya ni cap pas al panell d'OVHcloud, i avui no hi ha accés de `root` al VPS.

| Opció | Pros | Contres |
|---|---|---|
| **A · Una còpia del Xen #1, a la carpeta d'`albert`** | Es pot fer el 27/12 sense `root`. Cap risc per al Xen de veritat | No es pot dir que el Xen en servei s'ha mudat. El senyal ha de dir «una còpia» |
| B · Esperar a tenir `root` i moure el de veritat | És la prova completa | Sense data. Endarrereix el senyal del 28/12 i la validació |

**Recomanació: A**, i que compti com a prova superada per a la CTO62. La mudança del Xen de veritat es fa el dia que hi hagi `root`.
