# Verificació · Assaig de `beta-rc1` (B9)

23/12/2026, de 13:16 a 14:29 UTC · Claude (fil del desplegament). Commit `bf5b780`, arbre `3351c727`. El paquet és el que rebrà Albert: `beta.tar.gz` 46f1029b…, `beta-vps.sh` e26d6391…, iguals que al issue 167.

Dues màquines virtuals (QEMU sense acceleració, Ubuntu 26.04, 4 processadors) sense internet, amb GitHub i correu falsos i dades sintètiques. No s'ha tocat el servidor de debò. Els registres sencers són a `docs/verificacio/beta-rc1/`.

Guions que no són els de `bf5b780`: `tanques.sh` i `pantalles.js` (PR 232, `dabc4df`) i `esborra.sh` (el de la PR 232 amb una altra manera de cercar al disc).

| Prova | Estat |
|---|---|
| Instal·lacions que han de fallar: token del Xen #1, token que veu repos privats, binari alterat, `xen-api` que no s'engega. Tot queda com abans | passed |
| Instal·lar amb `beta-vps.sh`, i refusar cinc tokens dolents sense perdre el bo | passed |
| Obrir 45 minuts, tancar-se sol, obrir, comprovar i tancar. Sense política, no obre | passed |
| Tres comptes i els seus organismes; límit de naixements | passed |
| Tanques entre places, tallafoc, còpies, disc i memòria, abans i després de reiniciar | passed |
| Avisos: 6 d'un servei que cau vuit cops, 12 en total amb vint més | passed |
| S22: tornar enrere, reinstal·lar i actualitzacions que fallen amb gent a dins. Mateixos comptes i mateix organisme | passed |
| Reinici amb 4 places ocupades: cap cicle no salta, els 50 horaris són actius | passed |
| Reinici durant els 45 minuts de «prova»: les altes tornen tancades | passed |
| Desfer | passed |
| Esborrar un compte: demanar, pausar, aturar amb l'enllaç, tallar a mig fer i reprendre, fitxer que no es pot esborrar, places lliures, còpies de més de 10 dies | passed |
| Cap rastre al journal, a `/var/log` ni als fitxers vius (llevat de la referència, que `comptes.db` conserva 90 dies) | passed |
| Cap rastre al disc en brut després de `fstrim /` | failed |
| Pantalles d'esborrar en un Chromium que emula un mòbil, amb `xen-id`, `xen-api` i un motor de debò | passed |
| Simulacre de bretxa amb una sessió oberta: 21 segons | passed |
| Doble clic a Windows, GitHub de debò, correu de debò (SPF, DKIM, DMARC), telèfon real, `fstrim` al disc d'OVHcloud | not_run |

## El que ha fallat

Després del `fstrim` hi queden 7 rastres de l'adreça i 6 de l'identificador de l'organisme. Cap és en un fitxer viu, i per llegir-los cal ser root i anar al disc en brut: 10 són en blocs lliures de la partició arrel, i 3 al diari intern d'ext4 de `xens.img` (noms de carpetes esborrades). El disc virtual només descarta trossos sencers de 64 KiB, i segurament per això els blocs lliures no s'han netejat; no s'ha provat. És la S34, prevista abans del 29/12.

La referència surt 121 cops i no s'han classificat un per un. Que en quedi a `comptes.db` és per disseny: esperar-hi 0 era un error de la prova.

## Límits

- `recorregut.sh` va córrer sense escriure el codi de sortida. Al registre no hi ha cap fallada.
- De la primera instal·lació de la màquina 1 només se'n conserven les darreres línies. La sencera és a la màquina 2.
- Els dies de l'assaig d'esborrar surten d'avançar el rellotge.
