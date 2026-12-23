# 31 · P1 i B1 (primera part) · La llista tancada plaça → motor i qui pot parlar amb un motor

23/12/2026 · Builder (Claude). Encàrrec P1 del [doc 31 del CTO](../tech/31_encarrec_pilot.md) (PR 150), punts 3, 4 i 5. És la primera de tres PR de la P1:

| PR | Punts del doc 31 | Què |
|---|---|---|
| **Aquesta** | 3, 4, 5 | La llista a `xen-api` i la comprovació del client a `xen-motor` |
| Segona | 8 | Més d'un compte a `xen-id` |
| Tercera | 1, 2, 6, 7, 9 | Plantilles de `systemd`, tallafoc per interval d'UID, cicles esglaonats i l'ordre d'afegir un Xen, a `deploy/pilot/` |

Res d'això s'ha desplegat ni provat al VPS. `deploy/e21/` no es toca: les seves unitats continuen funcionant amb els binaris nous, sense canviar cap opció.

## 1. `xen-api`: la llista

```text
xen-api serveix … (--motor SOCKET --compte REF | --llista FITXER --motors CARPETA)
```

- **Dues formes, i només una alhora** (BUILDER291). La d'un sol Xen (`--motor` i `--compte`) és la que fa servir `deploy/e21/xen-api.service`. La nova és `--llista` amb `--motors`.
- **El fitxer** té una línia per Xen: la referència del compte (16 xifres hexadecimals) i el socket del seu motor. Les línies buides i les que comencen per `#` se salten.
- **Es valida en arrencar**, i si alguna cosa falla `xen-api` no arrenca (codi 2):
  - cap compte i cap socket repetits;
  - cada socket, un camí absolut i net dins de `--motors` (`/run/xen-motors-altres/…` no és dins de `/run/xen-motors`);
  - el fitxer no el pot escriure ningú més que el seu propietari;
  - com a màxim 256 Xens i 64 KiB (BUILDER293);
  - una llista buida no arrenca.
- **Es rellegeix reiniciant `xen-api`.** No hi ha cap senyal ni cap ruta que la canviï.
- **L'error diu la línia, mai el compte.** Cap referència surt al log.

**El Xen surt de la sessió.** `xen-id` diu de quin compte és la galeta, i `xen-api` busca aquell compte a la llista. Un compte viu que no hi és rep un 403 (`compte`) i no s'obre cap socket. Res de la petició tria el Xen: una consulta `?xen=` o `?compte=` dona 400, i una capçalera s'ignora.

## 2. `xen-motor`: qui hi ha a l'altre extrem

```text
xen-motor serveix … [--client UID]
```

- Amb `--client`, el motor pregunta al nucli quin usuari ha obert la connexió (`SO_PEERCRED`) i només respon a aquell. A qualsevol altre li respon `forbidden`, sense interpretar què ha enviat, i apunta una línia al log amb l'UID i res més.
- **Per què cal:** amb un motor per Xen, tots els sockets són del mateix grup perquè `xen-api` hi pugui entrar. Sense això, el motor d'un Xen podria donar ordres al d'un altre (BUILDER230 ho deixava obert).
- `--client` ha de ser un UID d'1 en amunt: `root` no és mai el client.
- **És opcional** (BUILDER292), perquè `deploy/e21/xen-motor.service` no la porta i no es pot tocar. Sense `--client`, el motor ho diu en arrencar. La plantilla del pilot la portarà sempre, i una prova ho comprovarà (tercera PR).
- Només a Linux. En un altre sistema, `--client` no arrenca.

## 3. Trobat pel camí

- **Tancar una connexió sense llegir-la feia perdre la resposta.** En un socket Unix, si el servidor tanca amb bytes pendents de llegir, el client rep un error de connexió en lloc de la resposta. El motor ara llegeix i llença l'ordre refusada (com a màxim 4 KiB) abans de respondre `forbidden`.
- **`--client -1` no pot voler dir «sense comprovació».** La primera versió ho acceptava per un valor intern; la prova es va quedar penjada i ho va fer veure. Ara qualsevol valor per sota d'1 és un error d'ús.

## 3 bis. Canvis després de la revisió del CTO (23/12, B1 del doc 33)

La revisió de la PR 156 i l'[encàrrec de la beta amb compte](../tech/33_encarrec_beta.md) (B1) demanen dos canvis. Estan fets en aquesta mateixa PR.

1. **La llista és plaça → socket, no compte → socket.** Cada línia porta una plaça (`b07`) i el socket del seu motor. Les places es creen un sol cop, a la instal·lació, i la llista no canvia més. `xen-id` diu amb la sessió quina plaça té el compte (camp `Placa` de `GET /api/estat`), i `xen-api` la tradueix amb la llista. Una alta no escriu cap fitxer de `root` ni reinicia res.
   - Un compte sense plaça, o amb una plaça que no és a la llista, rep 403 i no s'obre cap socket.
   - El que diu `xen-id` es comprova abans de fer-ho servir: una plaça amb una forma que no toca dona 502.
   - Amb la forma d'un sol Xen (`--motor` i `--compte`), la clau continua sent el compte, com a l'E21.
   - **`xen-id` encara no envia `Placa`.** Fins que ho faci (B2 i B3), amb la llista cap compte veu res. No s'ha desplegat res.
2. **`--client 65534` es refusa.** És l'UID amb què el nucli ensenya qualsevol usuari que no té nom a l'espai d'usuaris de qui pregunta. Sota `PrivateUsers=yes` voldria dir acceptar tothom. La plantilla dels motors va sense `PrivateUsers` (PR 169).

## 4. Decisions del Builder (les aprova Albert)

| # | Decisió | Per què |
|---|---|---|
| BUILDER291 | `xen-api` accepta la forma d'un sol Xen o la llista, mai totes dues | El doc 31 diu que la llista substitueix `--compte` i `--motor`, però `deploy/e21/` no es pot tocar fins al 13/1. Quan el Xen #1 passi a la plantilla nova, la forma vella es pot treure |
| BUILDER292 | `--client` és opcional a `xen-motor` | El mateix motiu. Sense l'opció, el motor avisa en arrencar |
| BUILDER293 | Límits de la llista: 256 Xens i 64 KiB | Un límit ha d'existir; el pilot en tindrà uns quants |
| BUILDER294 | Una llista incorrecta acaba amb codi 2, com qualsevol altra opció incorrecta | `systemd` ho veu com una fallada d'arrencada, i `xen-api` no serveix mai una part de la llista |
| BUILDER306 | Una plaça és una lletra minúscula i fins a set lletres minúscules o xifres més | Cobreix `b01`–`b50` i la plaça del Xen #1; una referència de compte (16 xifres) o un camí no hi caben |
| BUILDER307 | Si `xen-id` respon amb una plaça mal formada, `xen-api` respon 502 i no 403 | És una fallada del servei de comptes, no del compte |
| BUILDER295 | Un client refusat rep `forbidden` i queda al log només amb l'UID | El motor no té cap més dada del client, i el número ja diu quin servei s'ha equivocat |

## 5. «Fet vol dir» del doc 31, per a aquesta part

| Criteri | Prova | Estat |
|---|---|---|
| Amb tres Xens sintètics, cada compte veu només el seu, amb una prova per ruta | `TestThreeXens`: les quatre rutes per als tres comptes; l'ordre arriba al seu motor i a cap altre | passed |
| `exporta` inclosa | La ruta encara no existeix (és la P2). `TestThreeXens` falla si una ruta nova no hi té petició | not_run |
| Un compte fora de la llista rep 403 i no s'obre cap socket | `TestThreeXens`, `TestCompte` | passed |
| Un motor no pot parlar amb el socket d'un altre | `TestClientOfAnotherUser`: un procés d'un altre usuari del sistema, amb el socket obert a tothom | passed |
| El mateix, amb `systemd` de veritat a la màquina virtual | Tercera PR i assaig de l'11/1 | not_run |
| Aturar o espatllar un Xen no afecta els altres | `TestOneXenDown` (a `xen-api`) | passed |

El detall és a [`docs/verificacio/2026-12-23_p1-llista-motors.md`](../verificacio/2026-12-23_p1-llista-motors.md).
