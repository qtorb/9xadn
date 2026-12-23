# Verificació · B6, res del que s'esborra als blocs lliures (S34)

23/12/2026 · Tres canvis:

- **La tasca retalla el volum de les places i després el disc**, amb un `sync` abans de cadascun: el volum és un fitxer del disc. Ho fa a la passada que buida una plaça, a les de les 3 hores següents (`xen-id` n'esborra el compte fins a un minut després del rebut) i un cop al dia, hi hagi esborrats o no. Si el retall diari falla, avisa.
- **Les còpies en clar es fan a `/run`**, en una carpeta 0700 que s'esborra encara que la còpia falli.
- **El fitxer temporal de `VACUUM` va a la memòria.**

| Estat | Prova | Evidència |
|---|---|---|
| passed | `go test ./cmd/xen-id ./cmd/xen-run ./adapter/comptes/... ./identitat/...` | Quan retalla i quan no, si falla, i on van les còpies |
| passed | `shellcheck -s sh` 0.10.0 als guions canviats | Cap error; a l'instal·lador, els avisos informatius |
| passed | `retalla`, la funció del guió, amb un `xens.img` dins d'un altre ext4, en un disc que descarta trossos de 4 KiB | 40 fitxers del volum i 40 del disc abans; 0 i 0 després |
| passed | `esborra.sh` sencer a la màquina virtual (`beta-rc1` més aquest canvi): esborrar, pausar, aturar, tallar a mig fer i reprendre | Tot bé menys la cerca al disc en brut, a la fila de sota |
| passed | El retall des de dins de la unitat, amb les seves restriccions | `Result=success`, cap error de `fstrim` al registre, i `retall` amb l'hora del dia |
| passed | `/run/xen-beta-copia` a la màquina virtual | 0700 mentre dura la còpia; en matar el servei desapareix; la còpia següent acaba bé |
| failed | Cap rastre al disc en brut | En queden: mira l'apartat següent |
| not_run | El disc d'OVHcloud | Admet trim (68,3 GiB a la instal·lació de `beta-rc1`), però no s'hi ha buscat res |

**Queda al disc:** la base que l'instal·lador guarda per poder desfer (`/var/lib/xen-beta/*/comptes.db`), només mentre s'instal·la. Els seus blocs es retallen com a molt un dia després.

## Què queda al disc en brut, a la màquina virtual

Cerca al disc sencer com a root, abans i després d'un `fstrim /` a mà. Amb aquest canvi, el `fstrim` a mà ja no treu res més.

| | `beta-rc1`, després | Amb aquest canvi, abans i després |
|---|---|---|
| Adreça | 7 | 3 |
| Identificador de l'organisme | 6 | 7 |
| Referència | 121 | 85 |

Amb la màquina apagada s'ha mirat on són els 10 rastres d'adreça i d'identificador: **cap és en un fitxer viu**. 3 d'adreça i 4 d'identificador són en blocs lliures de la partició arrel; 3 d'identificador, al registre d'ext4 del volum de les places (inode 8). Les 85 referències no s'han classificat: `comptes.db` la conserva 90 dies, per disseny. Un sol assaig de cada: la diferència entre 6 i 7 no vol dir res.

Aquest canvi, doncs, **redueix les restes i no les porta a zero**. El zero és la segona part de la S34, abans del 15/1/2027.

## Per què cal el `sync`

Provat amb un ext4 de veritat en un dispositiu loop, com `xens.img`: esborrar 40 fitxers i fer `fstrim` tot seguit no en treu **cap**, perquè ext4 no retalla un bloc fins que l'esborrat és al seu registre. Amb un `sync` abans, els treu **tots 40**.

## `fstrim.timer` no cobreix el volum de les places

El servei fa `fstrim --listed-in /etc/fstab:/proc/self/mountinfo`, i fa servir només el primer fitxer que no és buit (util-linux 2.39.3, provat). El volum es munta amb una unitat de systemd i no és a `/etc/fstab`: si el servidor hi té res, com és normal, el volum no es retalla mai sol. La tasca és l'única que ho fa. El disc de la base sí que hi és, un cop per setmana, si és a `/etc/fstab`.

Amb `beta-rc1`, doncs, el contingut d'un organisme esborrat pot quedar als blocs lliures del volum. Una plaça no es buida fins 7 dies després de demanar-ho: aquest canvi hi ha de ser abans del primer buidatge.

## Què pot quedar encara

| Què | On | Fins quan |
|---|---|---|
| L'identificador de l'organisme, com a nom de carpeta (vist a la prova) | El registre d'ext4 del volum | Fins que el registre hi torna a escriure a sobre. Sense termini |
| La referència del compte, sense adreça | El registre de seguretat, a la base | 90 dies, per disseny |
| La referència i quan es va esborrar | `/var/lib/xen-id/esborrats` | El termini de la llista, per disseny |
| El que Caddy, `journald` o l'instal·lador tenien a la memòria: una adreça, per exemple | L'intercanvi, si el servidor en té | Fins que s'hi torna a escriure. Mira l'apartat següent |
| Una adreça, una referència o un tros d'organisme, en trossos lliures més petits que la granularitat del disc (`lsblk -D`) | Qualsevol disc | Fins que es reutilitzen. **Sense mirar al servidor.** A l'assaig de `beta-rc1`, sense aquest canvi, en van quedar 10; s'infereix que és perquè aquell disc només descarta trossos de 64 KiB |
| Tot el que hi havia | Les còpies xifrades | 10 dies |

### L'intercanvi

- L'instal·lador no en crea cap, i el runbook 01 §5.6 diu que no en cal.
- Els serveis de la beta que veuen comptes o organismes (`xen-id`, `xen-api`, `xen-correu`, motors, cicles, naixements, la còpia i aquesta tasca) porten `MemorySwapMax=0`: no hi escriuen encara que n'hi hagi.
- Cal comprovar un cop al servidor que `swapon --show` no diu res. Si no diu res, aquesta fila de la taula no s'aplica.

`fstrim` demana al disc que descarti els blocs. Què en fa el proveïdor a sota no es pot comprovar des del servidor.
