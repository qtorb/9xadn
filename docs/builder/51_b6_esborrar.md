# B6 · Esborrar el compte i l'organisme: el servidor

23/12/2026 · Encàrrec: [doc 33](../tech/33_encarrec_beta.md), peça B6, i [doc 31](../tech/31_encarrec_pilot.md), P3 punts 1 a 5 i 7. Inclou la S17 de la [revisió de seguretat](https://github.com/qtorb/9xadn/issues/167). Les pantalles (D1 a D6) i el que `xen-api` ha de refusar van en una altra PR.

## Què passa

| Quan | Qui | Què |
|---|---|---|
| Es demana | `xen-id` | Contrasenya i segon factor. Es tanquen les sessions i surt el correu amb l'enllaç per aturar-ho. Si el correu no es pot deixar a la cua, no comença res |
| De seguida | `xen-beta-esborra` (root) | Posa l'organisme en pausa. Ho repeteix cada hora durant els 7 dies |
| Fins al dia 7 | La persona | Pot entrar, baixar l'organisme i aturar-ho, des del correu o des de l'app. Cap altre canvi del compte |
| Dia 7 | `xen-id` | Tanca el compte: ja no es pot aturar ni entrar-hi |
| Tot seguit | `xen-beta-esborra` | Atura la plaça, buida la carpeta amb l'usuari de la plaça, comprova que és buida, n'esborra les còpies xifrades i ho diu a `xen-id` |
| Tot seguit | `xen-id` | Desa la referència, envia l'últim correu i esborra el compte, els testimonis i la plaça en un sol pas. Neteja la base |

`xen-id` no toca mai cap carpeta de plaça, i la tasca no toca mai cap compte. Que la tasca digui «buida» no esborra res si els 7 dies no han passat. Cada pas es pot tallar i el reprèn la passada següent.

## Rutes de `xen-id`

| Ruta | Cos | Respostes |
|---|---|---|
| `POST /api/esborrat` (sessió) | `{contrasenya, codi}` | 200 `{fi, copies}`, en segons · 401 `credencials` · 429 `espera` · 409 `protegit` · 409 `estat` (ja demanat) · 503 `ocupat` o `no_disponible` |
| `POST /api/esborrat/atura` | `{testimoni}` de `#esborrat=…`, o `{}` amb sessió | 200 · 400 `enllac` · 409 `estat` · 401 `sessio` |
| `GET /api/estat` | | Hi afegeix `Esborrat` i `EsborratCopies` quan n'hi ha un en marxa |

Un enllaç fora de termini, usat o inventat respon igual.

## Ordres i fitxers

- `xen-id feines --db F`: una línia per feina, `pausa bNN` o `buida bNN`. Cap adreça ni referència.
- `xen-id pausada|buidada --db F --placa bNN`: la resposta de la tasca. Només val per a `b01`-`b99`.
- `xen-id serveix --esborrats DIR`: la carpeta (0700, la crea ell) amb `esborrats`, les referències, i `feina`, la crida. Sense aquesta opció ningú no es pot esborrar i l'app rep `no_disponible`.
- `deploy/beta/xen-beta-esborra` i les seves tres unitats: `.service`, `.path` (la crida) i `.timer` (cada hora).

## Per connectar-ho al desplegament (B9)

1. A `xen-id-beta.conf`, afegir `--esborrats /var/lib/xen-id/esborrats` a `ExecStart`.
2. A `install-beta.sh`: instal·lar el guió a `/usr/local/sbin` i les tres unitats, afegir-les a `gestionats`, i `enable --now` del `.path` i del `.timer`. A `xen-beta-desfes`, aturar-los.
3. Si les places tenen una unitat per néixer, `buida` l'ha d'aturar i tornar-la a engegar.
4. A l'assaig: esborrar un compte amb el rellotge avançat i buscar-ne l'adreça, la referència i el `XenID` a tot el disc.

## Còpies

- **Una base restaurada no torna ningú.** En engegar, abans de respondre, `xen-id` compara els comptes amb les referències desades i torna a tancar els que hi són. Si la llista no es pot llegir, no s'engega.
- **La referència es desa 23 dies des de l'esborrat**, 30 des que es demana. L'última còpia possible caduca el dia 29.
- **Si es restaura el servidor sencer** (còpia d'OVHcloud), la llista també torna enrere. Abans d'engegar `xen-id`, cal posar-hi l'última que es tingui. Si el disc s'ha perdut del tot, no n'hi ha cap: és un límit conegut.
- **La base i les places s'han de restaurar del mateix moment.** Amb una base més vella que les carpetes, una plaça que ara és d'algú altre sortiria com a pendent de buidar.

## El que queda d'un compte esborrat

- Les entrades del registre de seguretat, amb la referència i la IP, sense l'adreça. Treure-les als 80 dies no entra en aquesta peça (doc 33: després d'obrir).
- Un correu que encara esperi a la cua, xifrat, fins a 48 hores.
- Les còpies xifrades de la base sencera, fins que caduquen.

## Decisions preses, pendents d'Albert

- **B6-1.** Mentre s'esborra, el restabliment de contrasenya funciona i la recuperació de 7 dies no: acabaria quan el compte ja no hi és.
- **B6-2.** Si l'últim correu falla durant un dia sencer, el compte s'esborra igualment i queda anotat.
- **B6-3.** S17: un correu amb la primera baixada, i cap altre en 24 hores. Si no pot sortir, la baixada es fa igualment i la següent ho torna a provar.
- **B6-4.** Cap data promesa passa del 30/3/2027, l'última de la política.

## Punt feble conegut

L'avís per aturar un esborrat surt una sola vegada. Si OVHcloud no accepta correus durant 48 hores, es perd, i la persona només ho veu si entra a l'app.
