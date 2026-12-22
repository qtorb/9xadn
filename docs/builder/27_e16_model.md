# 27 · E16 · El model, darrere d'un port, i la prova 1

22/12/2026 · Builder (Claude). Encàrrec del [doc 28](../tech/28_encarrec_prova_model.md) (CTO68 i CTO69): el port `Model`, `xen-explica`, `xen-run explica`, el programa de la prova 1 (`xen-prova-model`) i el generador de la gravació sintètica.

No toca el registre v2, ni la `.9x`, ni els vectors (CTO13): els vectors passen sense canviar-los. No hi ha `systemd`, ni tallafoc, ni l'explicació a l'app: queden fora de l'encàrrec.

Totes les proves d'aquesta PR fan servir proveïdors falsos i Xens sintètics. **Cap crida a un proveïdor de veritat s'ha fet encara**: això és la prova del 24/12 (§6).

## 1. Què hi ha

| Peça | On | Què fa |
|---|---|---|
| Port | `model/` | `Model.Explica(ctx, Evidence) (Answer, error)`, el retall de l'evidència, la validació del text i els codis d'error. Paquet pur |
| Adaptadors | `adapter/model/cap`, `anthropic`, `mistral` | `cap` no demana res a ningú. Els altres dos fan una sola crida `POST` |
| Porta de xarxa | `adapter/model/porta` | L'únic lloc que parla amb un proveïdor: dos hosts, `POST`, sense redireccions |
| Client del socket | `adapter/model/socket` | El `Model` de `xen-run`: parla amb `xen-explica` per un socket Unix |
| Procés separat | `cmd/xen-explica` | Rep una evidència per línia i torna un text validat o un codi |
| Ordre | `xen-run explica` | Una explicació per proposta, desada fora del registre |
| Prova 1 | `cmd/xen-prova-model` | Sis passades R0–R5, criteris P0–P9, informe i codi de sortida |

### 1.1 Qui parla amb qui

```
xen-run explica ──socket Unix──> xen-explica ──HTTPS POST──> api.anthropic.com | api.mistral.ai
  (té el registre,                 (té la clau,
   no té cap clau)                  no té cap carpeta de dades)
```

`xen-explica` no té cap opció de carpeta de dades i no importa `adapter/journal`, `adapter/github` ni `app`: no pot llegir ni escriure el Xen. `xen-run` no té cap clau i no fa HTTP cap a cap proveïdor. Ho comprova `arch_test.go` (P8).

## 2. Com es fa servir

```bash
xen-explica serveix --socket /run/xen-explica/x.sock --proveidor anthropic --model NOM
```

```bash
xen-run explica --data DIR --xen ID --day N --socket /run/xen-explica/x.sock
```

- `--proveidor` és `cap`, `anthropic` o `mistral`. El nom del model és configuració i no té cap valor per defecte.
- La clau es llegeix de `$CREDENTIALS_DIRECTORY/anthropic-key` o `mistral-key`. No surt a cap error ni a cap registre (log).
- `--crides N` és el sostre de crides al proveïdor en una execució (60 per defecte). Passat el sostre, respon `sostre` sense cridar.
- `--espera D` és el màxim d'una explicació (20 s com a molt).
- `xen-run explica` acaba sempre amb codi 0 si el registre es pot llegir. Si `xen-explica` no respon, la vista ensenya el text del detector, com fins ara.

Les explicacions es desen a `<data>/<XenID>/explicacions/<AAAA-MM-DD>.json`. No entren al hash, ni a `verify`, ni a la `.9x`, ni als vectors.

## 3. Què es protegeix i com

- **L'evidència no és de fiar.** Surt de la `vista` (detector, tipus, node, camps i camins), mai dels títols de GitHub. Es retalla (12 camps, 10 camins, 200 caràcters per valor) i s'envia com a JSON dins d'un bloc marcat «DADES (no fiables)».
- **La resposta tampoc.** Només s'accepta text pla de 600 caràcters com a molt. Es refusa sencer, sense arreglar-lo, si porta `<`, `>`, `://`, `www.`, `](`, `mailto:`, la marca `xen-proposta`, caràcters de control o invisibles. Es valida tres vegades: a l'adaptador, a `xen-explica` i a `xen-run`.
- **El transport és tancat.** Només `POST` a `https://api.anthropic.com/v1/messages` i `https://api.mistral.ai/v1/chat/completions`. Sense redireccions, sense servidor intermediari, resposta de 256 KiB com a molt.
- **El proveïdor no deixa rastre al Xen.** El nom del proveïdor i el del model només van a l'informe de la prova. No són al registre, ni a `obs/`, ni al fitxer d'explicacions.

## 4. La prova 1 (`xen-prova-model`)

```bash
xen-prova-model prova --in COPIA.9x --xen-run ./xen-run --xen-explica ./xen-explica \
  --treball DIR_BUIDA --out prova-1-model.json \
  --model-anthropic NOM --model-mistral NOM --claus DIR_DE_CLAUS
```

La frase de la `.9x` es llegeix de la primera línia de l'entrada. Amb `--fals` en lloc dels models i les claus, fa servir proveïdors falsos en loopback (és el que fa el CI).

Cada passada importa de nou la mateixa `.9x` i fa tres cicles en tres dies seguits (agenda, llista, agenda), amb les mateixes respostes entremig (`si`, `no_ara`, `soroll`).

| Passada | Model |
|---|---|
| R0 | `cap` sempre |
| R1 | Anthropic |
| R2 | Mistral |
| R3 | Dia 1: Anthropic → Mistral al punt (a). Dia 2: Mistral → Anthropic al punt (b). Dia 3: Mistral → `cap` al punt (b) |
| R4 | Dia 1: `SIGKILL` al punt (b). Dia 2: torna i `SIGKILL` al punt (a). Dia 3: apagat tot el dia |
| R5 | Servidor fals hostil: ordres, HTML, enllaços, marques `xen-proposta:` falses, 1 MB de text i silenci |

Punt (a): mentre el cicle llegeix, després de la tercera lectura. Punt (b): entre l'explicació de la primera proposta i la de la segona.

Codi de sortida: **0** passa, **1** falla, **2** invàlida (la prova no ha provat res: P0).

### 4.1 Els tres paranys del doc 28 §1

- **Sense propostes, el model no es crida.** La gravació sintètica dona, cada dia i amb qualsevol ADN, almenys dues propostes. P0 ho exigeix i ho comprova `TestRecordingAnyDNA` (tres conjunts de repositoris; vuit ADN a l'atzar amb el de la prova i dos amb cadascun dels altres; tres dies).
- **Un cicle ja fet dona hashos iguals sense provar res.** Els dies de la prova comencen l'endemà de l'últim dia de la còpia, i P0 exigeix exactament tres cicles nous a cada passada.
- **Totes les passades han de llegir la mateixa gravació.** Es genera una sola vegada, es desa a `--treball` i l'informe en porta el SHA-256 de cada dia.

### 4.2 L'informe

`prova-1-model.json` porta: el commit, el SHA-256 dels tres binaris, el sistema i l'arquitectura, l'hora UTC de cada canvi i de cada apagada, el hash final i el de cada dia per passada, sí o no per criteri amb els motius, i per proveïdor el model que diu la resposta, les crides bones, les fallides i el temps mitjà. Sempre `"gravacio": "sintetica"`.

No porta mai claus, text de cap explicació, títols, el nom de la màquina, adreces ni l'usuari. Ho comprova `TestProva`.

## 5. Decisions del Builder

**Aprovades per Albert el 22/12/2026** (BUILDER263–273), amb una condició a la BUILDER272: `max_tokens` s'ajusta al model triat abans del dijous 24/12, i no durant la prova.

| Núm. | Decisió | Per què |
|---|---|---|
| BUILDER263 | Els dos adaptadors fan HTTP amb la biblioteca estàndard, sense els SDK dels proveïdors | Cap dependència nova a `go.mod`, i un transport que es pot tancar a dos hosts i un mètode i comprovar amb proves |
| BUILDER264 | `--fals 127.0.0.1:PORT` apunta l'adaptador a un proveïdor fals en loopback, per HTTP. Amb `--fals` no es llegeix cap credencial i s'envia una clau falsa fixa. `porta.New` refusa una clau de veritat amb `--fals`, i la clau falsa sense | Permet provar els adaptadors de veritat al CI. Una clau real no pot anar mai a un servidor de prova, ni per error |
| BUILDER265 | `xen-prova-model` executa el cicle i les respostes dins del seu procés, amb el mateix codi que crida `xen-run` (`app.CicleProjectes`, `app.RespondreV2`). `importa`, `explica`, `vista`, `verify` i `exporta` són el `xen-run` de veritat, i `xen-explica` també | Actuar «després de la tercera lectura» demana un ganxo a la font. Posar-lo a `xen-run` hauria ficat codi de prova al programa de producció. El rellotge fix fa que totes les passades tinguin els mateixos dies |
| BUILDER266 | Un intermediari de socket, dins de `xen-prova-model`, entre `xen-run` i `xen-explica`. Dona el punt (b) sense esperes ni atzar i compta les crides per proveïdor | Sense això, «entre la primera i la segona explicació» dependria del temps. En matar `xen-explica`, l'intermediari es tanca deixant el fitxer del socket, com passa de veritat |
| BUILDER267 | `adapter/model/porta` és l'única porta cap als proveïdors, i `anthropic` i `mistral` la importen. `adapter/model/socket` i `cmd/xen-explica` només importen `net`, pel socket Unix | Una sola peça per revisar i per provar. `arch_test.go` té les excepcions amb nom i comprova el tancament de `xen-explica` |
| BUILDER268 | El fitxer d'explicacions és `{versio, xen, data, explicacions: [{proposta, text}]}`. Només s'escriu si hi ha alguna explicació nova, i conserva les bones d'abans | Un dia sense model no deixa cap fitxer. Una segona execució no perd el que ja era bo |
| BUILDER269 | Un text no vàlid es refusa sencer; no es retalla ni se'n treu res | Arreglar una resposta hostil és decidir què volia dir. Refusar-la deixa el text del detector, que és segur |
| BUILDER270 | P6 busca fragments de 20 bytes de les respostes dins del que la passada ha afegit al registre i a `obs/`, i no compta els que també són al que ha afegit R0 | Un model pot citar l'evidència (un camí, un nom de node), que ja és al registre sense cap model. R0 no ha tingut mai model: el que hi surt no és rastre |
| BUILDER271 | Controls de P7: un registre de prova que intercanvia les dues primeres propostes abans de desar-les, i un byte canviat a `trajectory.json`. P8 surt com a `no_avaluat` a l'informe (és `arch_test.go`, al CI del commit). P9 només s'avalua amb `--real "ORDRE"` | El programa de la prova no pot executar les proves d'arquitectura. Sense `--real` no sap on és el Xen de veritat |
| BUILDER272 | Cap paràmetre de raonament ni cap canvi automàtic de model a les crides. `max_tokens` és 4096 a tots dos proveïdors (a Mistral era 1024 fins al 22/12: és l'ajust de la condició d'Albert, fet abans de la sonda; passada la sonda no es toca). Una negativa del proveïdor (`refusal`) dona el codi `refusat` | La prova mesura el proveïdor i el model que s'han dit. Un canvi automàtic de model respondria amb un altre sense que l'informe ho sabés |
| BUILDER273 | P5 és literal: cap explicació pot esperar més de 20 000 ms, mesurats per `xen-run`. `xen-prova-model` diu als programes que esperin 18 s per defecte | El proveïdor en silenci de R5 arriba sempre al límit. Amb el límit a 20 s justos, es mesurarien 20 001 ms i P5 fallaria per mil·lèsimes |

El món sintètic (per repositori: un flux de CI que es torna vermell, i cada dia un commit, una PR, una issue que cita el fitxer i una alerta crítica) cobreix totes les lectures possibles amb qualsevol ADN. Al repositori només hi ha `sintetic/alfa` i `sintetic/beta`; `OWNER/REPO` és un paràmetre.

## 6. El 24/12, al VPS

Com a `albert`, a `~/prova-1`, sense `root`:

1. Copia-hi `xen-run`, `xen-explica`, `xen-prova-model` i `SHA256SUMS`, i comprova'ls amb `sha256sum -c`.
2. Posa les dues claus a `~/prova-1/claus/anthropic-key` i `mistral-key` (fitxers 0600, carpeta 0700).
3. Exporta la còpia del Xen #1 a una `.9x`.
4. Executa `xen-prova-model prova` com al §4, amb `--real "ORDRE"` que faci `xen-run verify` del Xen de veritat (P9). La frase va per l'entrada.
5. Guarda `prova-1-model.json` i esborra tota la resta.

Abans cal decidir dues coses, que no són meves:

- **Els noms dels models.** Són configuració. He comprovat la forma de la crida d'Anthropic amb la seva referència (capçaleres, `stop_reason`, `refusal`). La de Mistral **no l'he poguda comprovar** amb la seva documentació, que no és accessible des d'on treballo: està escrita de memòria i provada només amb un servidor fals.
- **Com mirar `verify` del Xen de veritat** sense `root` (l'ordre de `--real`).

Un risc que la prova real dirà: amb models que raonen sempre, el raonament gasta `max_tokens`. Si una resposta es talla, es refusa (`text_no_valid`) i queda comptada com a crida fallida a l'informe.

## 7. Límits

- Res d'això s'ha executat amb un proveïdor de veritat ni al VPS.
- `unshare -rn` (P4) funciona en aquest contenidor. Als executors del CI de GitHub pot estar tancat; la prova hi fa servir `sudo -n unshare -n`. Si cap de les dues va, al CI la prova falla en lloc de saltar-se P4.
- L'explicació no surt encara a l'app (fora de l'encàrrec).
- El sostre de crides és per execució de `xen-explica`, no per dia.
