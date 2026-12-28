# B6 · Esborrar el compte i l'organisme: el servidor

23/12/2026 · Encàrrec: [doc 33](../tech/33_encarrec_beta.md), peça B6, i [doc 31](../tech/31_encarrec_pilot.md), P3 punts 1 a 5 i 7. Inclou la S17 de la [revisió de seguretat](https://github.com/qtorb/9xadn/issues/167). Les pantalles (D1 a D6) van en una altra PR.

## Què passa

| Quan | Qui | Què |
|---|---|---|
| Es demana | `xen-id` | Contrasenya i segon factor. Es tanquen les sessions i surt el correu amb l'enllaç per aturar-ho. Si el correu no es pot deixar a la cua, no comença res |
| De seguida | `xen-beta-esborra` (root) | Posa l'organisme en pausa. Ho repeteix cada hora durant els 7 dies |
| Fins que es tanca | La persona | Pot entrar, baixar l'organisme i aturar-ho, des del correu o des de l'app. Cap altre canvi del compte |
| Dia 7, a la passada de cada hora | `xen-beta-esborra`, amb `xen-id venciments` | Tanca el compte: ja no es pot aturar ni entrar-hi. El servidor no ho fa mai pel seu compte |
| Tot seguit | `xen-beta-esborra` | Atura la plaça, buida la carpeta amb l'usuari de la plaça, comprova que és buida, torna a engegar les unitats, ho torna a comprovar i en deixa el rebut a `xen-id` |
| Tot seguit | `xen-id` | Desa la referència, envia l'últim correu i esborra el compte, els testimonis i la plaça en un sol pas. Neteja la base |

`xen-id` no toca mai cap carpeta de plaça, i la tasca no toca mai cap compte. Que la tasca digui «buida» no esborra res si el compte no era tancat. Cada pas es pot tallar i el reprèn la passada següent.

**La guarda (S32).** Root no es creu `xen-id` tot sol, i desa els seus apunts a `/var/lib/xen-beta-esborra`, on `xen-id` no pot escriure:

- **L'hora de l'última passada.** Si fa més de 3 hores, o no hi és, i hi ha res pendent, no es tanca cap compte ni es buida cap plaça fins que un administrador executa `xen-beta-esborra confirma`. Aturada, la tasca no renova l'hora i avisa un cop al dia. Mentrestant, la persona pot entrar i aturar l'esborrat. És el que passa en restaurar una còpia: qui l'havia aturat després no es perd.
- **Des de quan veu cada plaça en pausa**, de quin compte i amb quins organismes. Només buida la que ha vist així 6 dies. Si no, la pausa, avisa un cop al dia i comença a comptar.
- **Les còpies xifrades no les esborra ningú a mà.** Caduquen als 10 dies: un error es pot reparar.

Què cal fer quan s'atura: [runbook 07](../ops/07_esborrats_aturats.md).

**El rebut.** `xen-id` només accepta que una plaça és buida amb un fitxer de root, no escriptible per ningú més, que porti la referència del compte d'aquella plaça. El servidor no crida mai aquesta ordre. Límit: qui controlés del tot el procés de `xen-id` podria escriure a la seva pròpia base; el rebut protegeix d'errors i d'ordres falses, no d'això.

## Rutes de `xen-id`

| Ruta | Cos | Respostes |
|---|---|---|
| `POST /api/esborrat` (sessió) | `{contrasenya, codi}` | 200 `{fi, copies}`, en segons · 401 `credencials` · 429 `espera` · 409 `protegit` · 409 `estat` (ja demanat) · 503 `ocupat` o `no_disponible` |
| `POST /api/esborrat/atura` | `{testimoni}` de `#esborrat=…`, o `{}` amb sessió | 200 · 400 `enllac` · 409 `estat` · 401 `sessio` |
| `GET /api/estat` | | Hi afegeix `Esborrat` i `EsborratCopies` quan n'hi ha un en marxa |

Un enllaç fora de termini, usat o inventat respon igual. Des que el compte es tanca, sempre 400 `enllac`.

**`xen-api`:** mentre hi ha un esborrat en marxa només respon `GET /api/xen/exporta` i, quan hi sigui, `GET /api/xen/naixement`. Totes les altres rutes, també les que s'hi afegeixin, responen 409 `esborrat` i no arriben al motor. Si s'atura, l'organisme es queda en pausa fins a `POST /api/xen/represa`.

## Ordres i fitxers

- `xen-id feines --db F`: una línia per feina, `pausa bNN REF` o `buida bNN REF`. Cap adreça.
- `xen-id venciments --db F`: tanca els comptes que han complert els 7 dies. Només la crida la tasca.
- `xen-id reprograma --db F`: després de restaurar una còpia, marca cada esborrat pendent. El servidor hi envia un correu amb un enllaç nou, i ningú no el tanca fins al cap de 3 dies. La crida `xen-beta-esborra reprograma`, que també torna a engegar la tasca.
- `xen-id pausada --db F --placa bNN` i `xen-id buidada --db F --placa bNN --rebut F`: la resposta de la tasca. Només val per a `b01`-`b99`. El rebut és a `/run/xen-beta-esborra`, que crea la unitat, i s'esborra tot seguit.
- `xen-id serveix --esborrats DIR`: la carpeta (0700, la crea ell) amb `esborrats`, les referències, i `feina`, la crida. Sense aquesta opció ningú no es pot esborrar i l'app rep `no_disponible`.
- `deploy/beta/xen-beta-esborra` i les seves tres unitats: `.service`, `.path` (la crida) i `.timer` (cada hora).

## Per connectar-ho al desplegament (B9)

1. A `xen-id-beta.conf`, afegir `--esborrats /var/lib/xen-id/esborrats` a `ExecStart`.
2. A `install-beta.sh`: instal·lar el guió a `/usr/local/sbin` i les tres unitats, afegir-les a `gestionats`, i `enable --now` del `.path` i del `.timer`. A `xen-beta-desfes`, aturar-los.
3. El guió atura i torna a engegar `xen-neix@bNN.path` i `.service`, de la PR 222: han d'estar instal·lades.
4. El pany comú: `flock` sobre `/var/lib/xen-beta-esborra/pany`, també a `install-beta.sh` i a `xen-beta-desfes`.
5. Al final de la instal·lació, sense el pany, una passada: `systemctl start xen-beta-esborra.service`. Així l'hora hi és abans que ningú demani res.
6. A l'assaig: esborrar un compte amb el rellotge avançat i buscar-ne l'adreça, la referència i el `XenID` a tot el disc.

## Còpies

- **Una base restaurada no torna ningú.** En engegar, abans de respondre, `xen-id` compara els comptes amb les referències desades i torna a tancar els que hi són. Si la llista no es pot llegir, no s'engega.
- **La referència es desa 23 dies des de l'esborrat**, 30 des que es demana. Amb les còpies pròpies de 10 dies (PR 222) i 7 d'OVHcloud, encara per confirmar, l'última caduca cap al dia 24.
- **Si es restaura el servidor sencer** (còpia d'OVHcloud), la llista també torna enrere. Amb una còpia de 7 dies o menys, qui ja era esborrat hi surt marcat, i s'acaba quan l'administrador els torna a programar (runbook 06, §5). La llista no surt mai del servidor (CTO, 23/12).
- **La base i les places s'han de restaurar del mateix moment.** Amb una base més vella que les carpetes, una plaça que ara és d'algú altre sortiria com a pendent de buidar. Root no l'hauria vist 6 dies en pausa: la pausa i avisa, i hi ha 6 dies per corregir-ho.
- **Qui va demanar l'esborrat després de la còpia restaurada torna sense cap marca.** És un límit conegut: cal escriure a tothom (runbook 06, §5).

## El que queda d'un compte esborrat

- Les entrades del registre de seguretat, amb la referència i la IP, sense l'adreça. Treure-les als 80 dies no entra en aquesta peça (doc 33: després d'obrir).
- L'últim correu, xifrat a la cua, fins que surt o caduca: 48 hores com a màxim.
- Les còpies xifrades de la base sencera, fins que caduquen.

## Decisions preses, pendents d'Albert

- **B6-1.** Mentre s'esborra, el restabliment de contrasenya funciona i la recuperació de 7 dies no: acabaria quan el compte ja no hi és.
- **B6-2.** Si l'últim correu falla durant un dia sencer, el compte s'esborra igualment i queda anotat.
- **B6-3.** S17: un correu amb la primera baixada, i cap altre en 24 hores. Si no pot sortir, la baixada es fa igualment i la següent ho torna a provar.
- **B6-4.** Cap data promesa passa del 30/3/2027, l'última de la política.

## Punt feble conegut

L'avís per aturar un esborrat surt una sola vegada. La cua el prova durant 6 dies, i no 48 hores com la resta, perquè encara en quedi un per fer servir l'enllaç. Si OVHcloud no accepta correus en tots 6, es perd, i la persona només ho veu si entra a l'app. Si al cap d'un dia encara no ha sortit, queda al registre de seguretat i arriba un avís a l'administrador, amb la referència del compte i sense l'adreça.
