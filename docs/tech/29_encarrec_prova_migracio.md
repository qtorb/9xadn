# 29 · Encàrrec M1 i prova 2: migrar el Xen #1 (Ds 26 – Dg 27/12)

21/12/2026 · CTO (Claude) · Estat: **aprovat** (22/12/2026). Ho demana Albert (21/12/2026). Base: CTO51, CTO65 (doc 26 §1.7), l'E17 ([doc 15 del Builder](../builder/15_e17_9x_v2.md)) i la fita F5 del doc 25. Decisió nova: CTO70, **aprovada amb una condició** (§7). Substitueix la guia del §4 del doc 15 i el recorregut de la F5 del doc 25.

## 0. En poques paraules

- **El recorregut canvia.** El pla deia ordinador → VPS → ordinador, però el Xen #1 viu al VPS des del 21/12. Ara és **VPS → portàtil → VPS**, com ja diu el doc de GTM. No cal cap màquina nova (CTO32-tel).
- **Un dia de vida a cada lloc.** El cicle del 26 es fa al VPS, el del 27 al portàtil i el del 28 un altre cop al VPS. No se'n perd ni se'n repeteix cap.
- **Mai dos Xens alhora.** Abans de marxar, el Xen es posa en pausa. La còpia que queda al VPS continua en pausa i no llegeix res. Tot queda escrit al registre (`pausa` i `represa`).
- **Al portàtil, un cicle curt i res més.** El Xen hi és menys d'una hora, i després s'hi esborra tot (condició d'Albert).
- **Falten dues peces petites de codi:** tornar a una màquina on ja hi ha una versió anterior del Xen (`importa --substitueix`) i que `xen-run` funcioni al Windows del portàtil.
- **Què necessita d'Albert:** un token temporal de GitHub per al portàtil (§7).

He assajat el recorregut avui a Linux, amb el codi de `main` (dc3c523) i un Xen sintètic: el hash coincideix a l'anada, el registre vell és prefix exacte del nou, un byte canviat dona `locked`, i la tornada falla amb `exists`. Aquest últim punt és el que arregla l'M1.

## 1. Paranys que l'encàrrec evita

| Parany | Què passaria | Com s'evita |
|---|---|---|
| **El temporitzador del VPS segueix viu** | El VPS faria el cicle del 27 a les 04:00 UTC mentre el portàtil fa el seu: dos registres diferents amb la mateixa identitat | Pausa **abans** d'exportar. `tick` en pausa surt amb codi 0 i no llegeix res |
| **Cicle ja fet** | Si el portàtil prova de fer el cicle el mateix dia 26, respon «ja fet» i semblaria que ha funcionat | El cicle del portàtil és el del dia 27 UTC, i M0 exigeix un cicle nou amb lectures |
| **Lectura anònima** | Sense token, els repos privats fallen i el cicle surt buit | M0 refusa l'avís `sense_token` i qualsevol `font_fallida` |
| **Windows** | `xen-run` es compila per a Windows, però no s'hi ha provat mai. `syncDir` fa `fsync` d'una carpeta, i això a Windows probablement falla | Feina de CI a `windows-latest` (§2.2) |
| **La contrasenya de `sudo`** | Avui no es coneix, i moure la versió vella al VPS demanaria `root` | `importa --substitueix` corre com a `xen`, amb la regla de `sudoers` que ja hi ha |

## 2. Què ha de fer el Builder (M1)

1. **`xen-run importa --substitueix`.** Sense l'opció, tot continua igual (`exists`). Amb l'opció, substitueix el Xen que ja hi ha només si:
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
5. **Una prova d'extrem a extrem** al CI amb el recorregut del §4 sobre un Xen sintètic, inclosos M5, M6 i M7.
6. **Posar al dia** el §4 del doc 15, amb un enllaç a aquest document.
7. **Res fora de lloc.** Amb `--data` i `--out`, `xen-run` no escriu res enlloc més. Una prova ho comprova, perquè esborrar la carpeta de la prova ho esborri tot (M10).

El format del registre i el de la `.9x` **no es toquen** (CTO13): els vectors han de passar sense canviar-los.

**Data:** a `main` el **Dc 23/12**, perquè el binari nou s'instal·li al VPS amb l'E21a del dijous, l'única ocasió prevista amb `root` abans del 26.

## 3. Criteris de superació

Tots han de donar **sí**. «Hash» és el SHA-256 de `trajectory.json`, el que escriuen `exporta`, `importa` i `identitat`.

| # | Criteri | Com es comprova (sí/no) |
|---|---|---|
| **M0 · Vàlida** | El Xen ha viscut de veritat al portàtil | El cicle del 27 al portàtil és **un sol** cicle nou, amb entre 1 i 40 peticions, 0 `font_fallida` i sense l'avís `sense_token`. Si no, **invàlida, no superada** |
| **M1 · Anada byte a byte** | Al portàtil arriba el mateix Xen | Hash al VPS després de la pausa = hash de la importació al portàtil |
| **M2 · Tornada byte a byte** | Al VPS torna el mateix Xen | Hash al portàtil després de la pausa = hash de la importació al VPS |
| **M3 · Es reprodueix de zero** | Cada màquina ho pot refer sola | `xen-run verify` acaba amb codi 0 al portàtil i al VPS, a l'anada i a la tornada. Cada `.9x`, importada en una carpeta buida a **totes dues** màquines, dona el mateix hash |
| **M4 · Identitat i memòria** | És el mateix, i no ha perdut res | `identitat --conte` amb la versió del 26 (la `.9x`, o la d'`.arxiu/`) diu que el registre del 28 la conté com a prefix exacte, i el SHA-256 de la capçalera és el mateix a tots els passos |
| **M5 · Un sol Xen viu** | No s'ha bifurcat | El registre del servei al VPS del 27/12 a les 04:00 UTC diu «Xen en pausa: cap lectura, cap cicle». Al CI, un registre bifurcat dona `diverged` i un de no pausat, `not_paused`, sense escriure res |
| **M6 · Cap secret viatja** | La `.9x` no porta res de la màquina | Al CI: amb un token, un nom de màquina, un usuari i un camí sentinella a l'entorn, cap no surt als blocs oberts de la `.9x`. Els blocs són només `trajectoria` i `obs/…` |
| **M7 · Fitxer malmès** | No s'importa res trencat | Un byte canviat o una frase equivocada donen `locked`, i la carpeta de dades queda igual |
| **M8 · Cap dia perdut** | La vida continua | `show` ensenya un cicle, i només un, els dies 26, 27 i 28 |
| **M9 · La validació no es toca** | El sorteig encara val | Després de la tornada, `verify --sorteig /var/lib/xen-sorteig/sorteig.json` acaba amb codi 0, i l'empremta és la de `validacio/sorteig.sha256` |
| **M10 · Portàtil net** | No hi queda res de la prova | Després de la tornada verificada, la carpeta `9xadn-prova2` no existeix, i una cerca de l'`XenID` i de `github_pat_` a les carpetes de l'usuari no troba cap registre obert ni cap token |

**La prova passa** el Dl 28/12, quan el cicle de les 04:00 UTC al VPS ha anat bé (M8). El senyal es pot publicar aquell matí.

## 4. El recorregut

Ho executa Claude des del portàtil d'Albert. `sudo -u xen xen-run …` ja no demana contrasenya. La frase de la còpia surt del gestor de contrasenyes i entra sempre per l'entrada estàndard.

**Dj 24/12, amb l'E21a:** instal·lar al VPS el `xen-run` nou, comprovant-ne el SHA-256. Compilar el mateix commit per a Windows, i fer al portàtil l'assaig amb els vectors.

**Ds 26/12, qualsevol hora després de les 04:15 UTC (05:15 a Barcelona).** Res al portàtil: el Xen només es posa en pausa.

| Pas | On | Què | Passa si |
|---|---|---|---|
| 1 | VPS | `identitat`: el cicle del 26 està fet | Últim cicle, dia 26 |
| 2 | VPS | `pause` | «Xen en pausa» |
| 3 | VPS | `systemctl start xen-export.service`; apuntar el hash d'`identitat` | Codi 0 |

**Dg 27/12, entre les 04:15 i les 23:00 UTC, tot seguit i en menys d'una hora**

| Pas | On | Què | Passa si |
|---|---|---|---|
| 4 | VPS | Mirar el registre del servei de les 04:00 UTC | M5 |
| 5 | Portàtil | Crear una carpeta temporal única, `9xadn-prova2`, amb el binari, el token i les dades. Baixar-hi la `.9x`, importar-la i `verify` | M1 i M3 |
| 6 | Portàtil | `resume` i **un sol** `tick --permet … --mode agenda` | M0 |
| 7 | Portàtil | `verify`, `pause` i `exporta` | Codi 0; apuntar el hash |
| 8 | VPS | Copiar la `.9x` a `/tmp` i `importa --substitueix` com a `xen` | M2 |
| 9 | VPS | `verify`, `identitat --conte` i `verify --sorteig` | M3, M4 i M9 |
| 10 | VPS | `resume` i esborrar la `.9x` de `/tmp` | «Xen represa» |
| 11 | Portàtil | **Només si el 8 i el 9 han passat:** esborrar la carpeta `9xadn-prova2` sencera, sense passar per la paperera, i buscar que no en quedi res | M10 |
| 12 | GitHub | Albert revoca el token temporal | — |

**Dl 28/12, després de les 04:15 UTC**

| Pas | On | Què | Passa si |
|---|---|---|---|
| 13 | VPS | `show` i `identitat --conte` amb el `trajectory.json` de `.arxiu/` | M8 i M4 |
| 14 | Repo | Desar `validacio/prova-2-migracio.json` | — |

**«Cicle curt» i «s'esborra tot» (condició d'Albert a la CTO70).** Ho llegeixo així:
- **Curt:** un sol cicle, amb el sostre normal de 40 peticions, en una sola sessió de menys d'una hora. No es baixa el sostre: és a les regles del motor (`RulesHash`), i canviar-lo canviaria el criteri del Xen, que és el que la prova vol conservar.
- **Tot:** el Xen, el token, el binari i les `.9x` de la prova. **Es queda la còpia de seguretat diària xifrada** de `9xadn-copies`, que ja hi era abans i és la de la CTO4 v2.

**L'informe** porta commit, SHA-256 dels binaris, els dos sistemes (sense nom, IP ni usuari), hora UTC de cada pas, hashos i sí o no de cada criteri. Res dels repos.

## 5. Si alguna cosa falla

- **Fins al pas 5:** `resume` al VPS i el Xen continua allà. No s'ha perdut res.
- **Del 6 al 8:** la `.9x` xifrada del portàtil es copia al VPS per buscar-ne la causa, i el portàtil s'esborra igual, el mateix dia. El Xen del VPS fa `resume` i continua. El cicle del 27 al portàtil no s'hi afegeix mai a mà: dos camins no es barregen. La prova **falla**, i ho diem.
- **Després del 8:** la versió anterior és a `.arxiu/`, i la còpia diària xifrada del 26, a `9xadn-copies`.
- **Si l'M1 no és a `main` el 23/12, o no s'instal·la el 24,** es prova dilluns 28 i dimarts 29. L'alternativa és moure la carpeta vella amb `root`, si ja es coneix la contrasenya de `sudo`. M2–M4 es comproven igual, comparant els dos `trajectory.json`.

## 6. Avís: el sorteig té la data fixada

El sorteig de la validació ja està fet i publicat amb inici el **30/12** (`validacio/sorteig.sha256`), i es fa una sola vegada (BUILDER198). Si una de les dues proves no ha passat el 29/12, la validació no pot començar (CTO62) i cal un sorteig nou amb una altra empremta. L'empremta vella s'ha de conservar, amb el motiu del canvi. Hi ha **un sol dia de marge**, el dimarts 29, que és també el de l'E21b.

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
