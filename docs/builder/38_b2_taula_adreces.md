# 38 · B2 (quarta part) · La taula d'adreces plena ja no deixa ningú fora

23/12/2026 · Builder · Encàrrec: [doc 33](../tech/33_encarrec_beta.md), B2: la troballa alta **S2** de l'[issue 167](https://github.com/qtorb/9xadn/issues/167). Surt de la branca de la [PR 176](https://github.com/qtorb/9xadn/pull/176) i en depèn; també porta `main` amb la PR 156.

## 1. Què fa, a `xen-id` i a `xen-api`

- **Una taula plena ja no refusa els clients nous.** Abans, amb 10.000 adreces vives, tota adreça nova rebia un 429. Ara es fa lloc: primer s'esborren les que ja han acabat el seu minut i, si encara és plena, la més vella.
- **Un segon comptador per /48.** Una adreça IPv6 es compta amb el seu /64 i també amb el seu /48, que té quatre vegades el límit d'una adreça. Qui té un /48 té 65.536 /64: sense això, cadascun començava de zero.
- **Un /48 que ha passat el límit no afegeix cap /64 a la taula,** i per tant no la pot omplir.
- La taula dels /48 té el mateix topall i la mateixa manera de fer lloc.

| | Per adreça IPv4 o /64, per minut | Per /48, per minut |
|---|---|---|
| `xen-id`, entrada i enllaços | 30 | 120 |
| `xen-id`, qualsevol petició | 300 | 1.200 |
| `xen-api`, qualsevol petició | 120 | 480 |

## 2. Què no fa

- **No decideix si es publica el registre `AAAA`** d'`app.9xadn.com`. La revisió deia de no publicar-lo fins que això fos a `main`; és una decisió del desplegament.
- Omplir la taula encara és possible amb 10.000 adreces IPv4 o 10.000 /48 diferents. Llavors ningú queda fora, però els comptadors dels clients més vells es reinicien abans d'hora.
- No s'ha desplegat res.

## 3. Decisions del Builder

Pendents d'Albert. El CTO les pot revisar; no les aprova.

| Núm. | Decisió | Per què |
|---|---|---|
| BUILDER327 | Un /48 té 4 vegades el límit d'una adreça | Un proveïdor sol donar un /56 o un /48 a cada client: ha de deixar treballar unes quantes persones de la mateixa xarxa, i tallar qui en fa servir milers |
| BUILDER328 | Amb la taula plena s'oblida l'entrada més vella | És el que demana la revisió. El cost és que, sota un atac amb 10.000 adreces, un client pot recuperar el seu límit abans del minut |
| BUILDER329 | L'IPv4 no té segon comptador | La revisió només el demana per a IPv6; una adreça IPv4 ja és una sola clau |
| BUILDER330 | El mateix codi a `xen-id` i a `xen-api`, copiat | Són dos programes sense paquet compartit de xarxa, i el domini no pot importar `net` (`arch_test.go`) |
