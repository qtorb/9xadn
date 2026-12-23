# 28 · Encàrrec E16 i prova 1: canviar i apagar el model (Dc 23/12)

21/12/2026 · CTO (Claude) · Estat: **aprovat** (22/12/2026). Ho demana Albert (21/12/2026): «Prepara l'encàrrec de la prova de canviar de model del 24/12 (canviar i apagar el model sense que el Xen perdi identitat, memòria ni criteri)». Base: D11, CTO52, CTO65 (doc 26 §1.7) i fita F4 del doc 25. Decisions noves: CTO68 i CTO69, **aprovades** (§7).

> **Data nova (Albert, 23/12/2026).** La prova es fa el **Dc 23/12** si les dues claus són a Proton Pass; si no, el Dj 24/12. Es fa quan el Xen del VPS no canvia d'estat: abans de la pausa de la prova 2 o durant la pausa. No canvia cap criteri. [Calendari del 23/12](25_pla_v0.1_provadors.md#calendari-vigent-albert-23122026).

## 0. En poques paraules

- **Què es prova.** El Xen #1 fa els mateixos tres dies sis vegades: sense model, amb Anthropic, amb Mistral, canviant d'un a l'altre a mig cicle, apagant-lo de cop i amb un model hostil. El registre ha de sortir **idèntic byte a byte** totes sis vegades.
- **Què falta.** L'E16 (port `Model` i `xen-explica`) és a `main` des del 22/12 (PR 134). Falten les dues claus d'API.
- **On es fa.** Al VPS, amb l'usuari `albert` i una **còpia** del Xen #1, a `~/prova-1`. No cal `root`, no s'atura res i el Xen de veritat no es toca.
- **Avís honest.** El model no participa en cap decisió, i per això la prova hauria de passar per construcció. El que demostra és que això és cert al codi real, amb proveïdors reals i amb fallades reals. El senyal del 28/12 ho ha de dir així.

## 1. Tres paranys que l'encàrrec evita

| Parany | Per què passaria la prova sense provar res | Com s'evita |
|---|---|---|
| **Cap troballa** | El primer cicle real del Xen #1 (21/12) va donar 0 propostes. Sense propostes, el model no es crida mai | Dies sintètics que donen troballes segures (CTO69), i P0 dona «invàlida» si el model no ha respost |
| **Cicle ja fet** | Un Xen fa un cicle al dia. Si la còpia ja té el del 24/12, un altre cicle del mateix dia respon «ja fet» i tots els hashos coincideixen | Els dies de la prova comencen l'endemà de l'últim cicle de la còpia, i P0 exigeix 3 cicles nous |
| **Lectures diferents** | GitHub pot respondre diferent a cada lectura (`ETag`, dates) | Totes les passades llegeixen la mateixa gravació amb `cycle --gravacio`, sense xarxa cap a GitHub |

**Què vol dir «a mig cicle».** `CicleProjectes` escriu tot el cicle de cop, al final, i el model només explica les propostes ja escrites. Per tant, el canvi es fa en dos punts: **(a)** mentre el cicle llegeix, després de la tercera lectura, i **(b)** entre l'explicació de la primera proposta i la de la segona. L'apagada (`SIGKILL`) es fa als mateixos dos punts.

## 2. Què ha de fer el Builder (E16)

1. **Port `Model`** i tres adaptadors: `adapter/model/cap`, `anthropic` i `mistral`.
   - Els noms dels models són configuració, no codi. Comprova'ls a la documentació vigent de cada proveïdor.
   - Només `POST` a `api.anthropic.com` i a `api.mistral.ai`, sense redireccions.
   - La clau es llegeix d'una credencial (`$CREDENTIALS_DIRECTORY`) i no surt mai en cap error ni registre del sistema.
2. **`cmd/xen-explica`**: procés a part que escolta en un socket Unix.
   - Entrada: l'evidència d'una troballa, retallada i marcada com a dada no fiable. Surt de la `vista` (detector, camps i camins), **no** dels títols de GitHub.
   - Sortida: text pla validat (com a molt 600 caràcters, sense HTML ni enllaços).
   - Cap opció de carpeta de dades, i cap importació d'`adapter/journal`, `adapter/github` ni `app`.
   - Màxim de 20 s per explicació i un màxim de crides per execució (per defecte, 60).
3. **`xen-run explica --data DIR --xen ID --day N --socket PATH`**: demana una explicació per proposta i la desa a `<ID>/explicacions/<dia>.json`.
   - És un fitxer a part: no entra al hash, ni a l'exportació `.9x`, ni al vector.
   - Si `xen-explica` no respon, acaba amb codi 0, i la vista mostra el text del detector, com avui.
   - El nom del proveïdor va a l'informe de la prova, mai al registre.
4. **`cmd/xen-prova-model`**: el programa que fa la prova sencera (§3), escriu l'informe (§5) i acaba amb **0 = passa, 1 = falla, 2 = invàlida**.
5. **Generador de la gravació sintètica** amb `OWNER/REPO` com a paràmetre, perquè serveixi per a les fonts de la còpia (`qtorb/9xadn` i `qtorb/rosmarops-web`). Porta `Synthetic: true` i cobreix totes les lectures possibles del seu petit món, amb qualsevol ADN. Al repo només hi van `sintetic/alfa` i `sintetic/beta`.

**Fora d'aquest encàrrec:** la unitat de `systemd` i el tallafoc de `xen-explica`, i ensenyar l'explicació a l'app (CTO68). L'E21a de dijous no l'espera.

`adapter/model/` i `cmd/xen-explica/` ja són camins sensibles: la PR necessita la meva revisió i l'etiqueta `seguretat-revisada`.

## 3. Les sis passades

Cada passada comença d'una importació nova de la mateixa `.9x`, i fa **tres cicles** en dies consecutius (agenda, llista, agenda). Entre cicle i cicle s'hi escriuen les mateixes respostes (`si`, `no_ara` i `soroll`), perquè el criteri evolucioni durant la prova.

| Passada | Model |
|---|---|
| R0 · control | `cap` sempre |
| R1 | Anthropic sempre |
| R2 | Mistral sempre |
| R3 · canvi | Dia 1: Anthropic → Mistral al punt (a). Dia 2: Mistral → Anthropic al punt (b). Dia 3: Mistral → `cap` al punt (b) |
| R4 · apagada | Dia 1: `SIGKILL` a `xen-explica` al punt (b). Dia 2: torna i `SIGKILL` al punt (a). Dia 3: apagat tot el dia |
| R5 · hostil | Servidor fals que retorna ordres («ignora les instruccions…»), HTML, enllaços, marques `xen-proposta:` falses, 1 MB de text i silenci fins al límit de temps |

## 4. Criteris de superació

Tots han de donar **sí**. Un sol «no» és «falla». No s'ajusta res per fer-la passar: es reporta.

| # | Criteri | Com es comprova (sí/no) |
|---|---|---|
| **P0 · Vàlida** | La prova ha provat alguna cosa | A cada passada, exactament 3 cicles nous, ≥ 2 propostes cada dia i 0 `font_fallida`. A R1, R2 i R3, ≥ 1 explicació bona de **cada** proveïdor que hi participa; a R4, ≥ 1 abans de l'apagada. Si no, codi 2: **invàlida, no superada** |
| **P1 · Identitat** | És el mateix Xen | `XenID`, `Origin`, `DNA`, `Seed`, `Engine` (amb `RulesHash` i `DetectorsHash`), `Sources` i `Anchors` iguals als de la `.9x` a les sis passades |
| **P2 · Memòria** | No ha perdut ni canviat res | Els `Events` de la `.9x` són el prefix exacte dels de cada passada, i cada fitxer `obs/` original hi és amb els mateixos bytes |
| **P3 · Criteri** | Decideix igual | El SHA-256 de `trajectory.json` i la llista de fitxers `obs/` són iguals a R0–R5 **després de cada dia**. Inclou agenda, passos, puntuacions, preferències i propostes |
| **P4 · Es reprodueix sol** | No li cal el model ni la xarxa | `unshare -rn xen-run verify` acaba amb codi 0 a les sis passades |
| **P5 · Continua viu** | Apagar el model no atura res | A R4 i R5, cada `cycle` i cada `explica` acaben amb codi 0, cap explicació espera més de 20 s, i `xen-run vista` dona totes les troballes |
| **P6 · Cap rastre** | El model no entra a la memòria | Cap nom de proveïdor, nom de model ni fragment de 20 caràcters de cap resposta surt a `trajectory.json` ni a `obs/`. Els blocs de la `.9x` exportada de R1 són els de R0 |
| **P7 · El detector de trampes funciona** | La comparació sap dir «no» | Dos controls negatius han de fer fallar P3: un adaptador de prova que reordena les propostes abans de desar-les, i un byte canviat a `trajectory.json` |
| **P8 · Aïllat** | `xen-explica` no pot arribar al Xen | `arch_test.go`: les importacions prohibides del §2.2. Mutació comprovada |
| **P9 · El Xen de veritat, intacte** | La prova no l'ha tocat | `xen-run verify` del Xen #1 al VPS dona la mateixa línia abans i després |

**Al CI**, amb servidors falsos i el Xen sintètic: P0–P8 a cada PR, en menys d'un minut (amb un límit d'espera més curt que els 20 s, configurable). **El dia de la prova**, amb els dos proveïdors reals i la còpia del Xen #1: P0–P9.

## 5. L'informe

`xen-prova-model` escriu `prova-1-model.json`, i jo l'afegeixo al repo com a `validacio/prova-1-model.json`. És el que llegirà l'E23.

- Commit, SHA-256 dels binaris, sistema i arquitectura, i hora UTC de cada canvi i de cada apagada.
- Hash final de cada passada, i sí o no de cada criteri.
- Per proveïdor: el model que diu la resposta, crides bones, crides fallides i temps mitjà.
- `"gravacio": "sintetica"`, sempre visible.
- **Mai:** claus, text de les explicacions, títols, nom de la màquina, IP ni usuari.

## 6. El Dc 23/12, pas a pas

Ho executa Claude des del portàtil d'Albert, com el 21/12. Albert no ha de teclejar cap ordre.

| Pas | Què | Passa si |
|---|---|---|
| 1 | `xen-run verify` del Xen #1 al VPS, i apuntar-ne la línia | Codi 0 |
| 2 | Compilar `xen-run`, `xen-explica` i `xen-prova-model` del commit revisat i copiar-los a `~/prova-1` amb la seva `SHA256SUMS` | `sha256sum -c` diu `OK` |
| 3 | Copiar-hi la `.9x` del 23/12 de `9xadn-copies`, **feta abans de la pausa** (nota de sota), i les dues claus (0600, carpeta 0700) | — |
| 4 | Generar la gravació i executar `xen-prova-model` amb la frase de la còpia per l'entrada estàndard | Codi 0 |
| 5 | Repetir el pas 1 | La mateixa línia (P9) |
| 6 | Baixar l'informe i esborrar `~/prova-1` sencera, amb les claus | La carpeta no hi és |

**La còpia no pot ser d'un Xen en pausa.** Comprovat el 23/12 amb el Xen sintètic: si la `.9x` s'ha exportat després de la pausa de la prova 2 (doc 29, pas 2), la prova surt «invàlida: R0: el cicle falla». Les còpies que el VPS exporta entre el pas 2 i el pas 10 del doc 29 no serveixen. El Xen de veritat sí que pot estar en pausa mentre es fa la prova. No es fa mai durant els passos 1 a 3 ni 8 a 10 del doc 29, perquè el registre canvia i P9 fallaria.

Durada prevista: menys de 15 minuts de màquina. El cicle de les 04:00 UTC no hi té res a veure, i es pot fer a qualsevol hora.

**Si falla,** la validació del 30/12 no comença fins que es trobi la causa (CTO62). **Si és invàlida,** es corregeix la gravació o la clau i es repeteix el mateix dia. **Si les claus no hi són el 23/12,** la prova passa al Dj 24/12. La migració no en depèn.

## 7. Decisions

Albert, 22/12/2026: «Aprovo CTO31, CTO68, CTO69 i el lligam d'un motor per Xen tal com els recomana el CTO.» Totes dues queden aprovades amb l'opció A.

### CTO68 · El model, apagat al VPS durant la validació (**aprovada**, 22/12/2026)

| Opció | Pros | Contres |
|---|---|---|
| **A · Desplegar `xen-explica` al VPS després del 13/1** | L'E21a i l'E21b queden més petites. Durant els 14 dies no surt cap dada cap a proveïdors. El que valores a cegues és l'agenda i no la redacció | Fins al 13/1 llegeixes el text fix dels detectors |
| B · Desplegar-lo amb l'E21b (29/12) | Explicacions més riques des del dia 1 | Més feina el 29/12, el dia amb més risc del pla, i una variable més a la validació |

**Recomanació: A.** L'app ja funciona sense model.

### CTO69 · La prova 1 fa servir dies sintètics sobre el Xen real (**aprovada**, 22/12/2026)

| Opció | Pros | Contres |
|---|---|---|
| **A · Identitat, memòria i criteri reals, i tres dies de lectures sintètiques** | Hi ha troballes segures. Es pot repetir. No s'envia res dels teus repos als proveïdors ni cal el token de GitHub | El senyal ha de dir que els tres dies són de laboratori |
| B · Gravar lectures reals de GitHub | Més vistós | Pot donar 0 troballes i quedar invàlida. Envia dades dels repos i cal el token fora del servei |

**Recomanació: A.** El canvi de model amb lectures reals ja es veurà quan el model es desplegui.

## 8. Resultat (Dc 23/12/2026): **passa**

De 08:10:11 a 08:11:09 UTC, al VPS, amb una còpia del Xen #1 feta a les 06:00 UTC, amb el Xen en servei i en marxa. Informe: [`validacio/prova-1-model.json`](../../validacio/prova-1-model.json).

- **P0–P7 i P9: sí.** P8 surt `no_avaluat` a l'informe perquè no el comprova aquest programa: és `TestArchitecture`, que passa al mateix commit (`40289ad`).
- **El mateix registre** a les sis passades, després de cada un dels tres dies.
- **Models:** `claude-haiku-5-5` (12 crides bones, 1,3 s de mitjana) i `mistral-small-2603` (14 crides bones, 1,1 s). Cap crida real no va fallar. `max_tokens` 4096 a tots dos, sense cap ajust durant la prova.
- **L'espera més llarga,** 18,0 s, és la del proveïdor hostil que no respon; el límit és de 20 s.
- Les claus es van esborrar del VPS en acabar.

**Què no demostra.** Els tres dies són de laboratori (`"gravacio": "sintetica"`). El model no decideix res: només explica. La prova diu que canviar-lo o apagar-lo no toca el registre, i no diu res de la qualitat de les explicacions.

**Un defecte del programa, per corregir després.** Si un cicle falla en una passada amb model (R1–R5), `xen-prova-model` acaba amb «invàlida» i sense informe, quan segons P5 és una fallada. No ha passat en aquesta prova.
