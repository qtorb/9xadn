# docs/ops · Operació de màquines

Guies per executar a mà a les màquines de 9xADN. Apliquen el que decideixen els documents de [docs/tech](../tech/README.md); si en algun punt no hi coincideixen, mana docs/tech i la guia s'actualitza.

| Document | Què és | Estat |
|---|---|---|
| [01 · VPS del Xen: runbook del dia 0](01_vps_dia0.md) | Primera entrada, usuari propi, SSH només amb clau, tallafoc, fail2ban, actualitzacions, hora, usuari `xen` i carpeta configurable (CTO4), còpia diària al portàtil Windows i el que Albert fa fora del servidor. Instal·lació del Xen pendent de B5 | Per executar quan arribi el VPS |
| [02 · VPS del Xen: desplegament de l'E21](02_e21.md) | E21a (Dj 24/12): motor com a servei a part, avisos per correu, tallafoc de sortida per usuari, registres a 90 dies. E21b (Dt 29/12): `xen-id`, `xen-api`, Caddy al 443, còpia dels comptes amb `age`, avís del certificat i `security.txt`. Decisions al doc 26 del Builder | Per executar: E21a el 24/12, E21b el 29/12 |
| [03 · L'app del Xen al portàtil](03_app_al_portatil.md) | `xen-local`: l'app al navegador del portàtil, amb el Xen del VPS per una sola connexió SSH i una clau que només fa quatre ordres (CTO71). Pont fins a l'E21 | Posat al dia el 22/12: el revisa el CTO abans d'instal·lar-ho |
| [04 · Si hi ha una bretxa de seguretat](04_bretxes.md) | Què fa Albert a la primera hora, el primer dia i abans de 72 hores | Esborrany: falta el simulacre abans d'obrir la beta amb compte |
| [05 · Beta amb compte: desplegament i tornada enrere](05_beta.md) | B9 (doc 33): 50 places amb usuari propi, `xen-correu`, còpies, l'interruptor de les altes i com es torna enrere sense que cap plaça canviï de mans | Assajat en una màquina virtual. Desplegar-lo necessita l'OK d'Albert |
| [06 · Còpies i instantànies de la beta](06_copies_beta.md) | Cap còpia amb dades de la gent dura més de 30 dies: qui la fa, on s'anota i quan s'esborra | Vigent des de la primera alta |
| [07 · Els esborrats s'han aturat](07_esborrats_aturats.md) | La tasca que buida places no continua sola després d'una restauració o d'una parada llarga: què mirar i com confirmar-ho | Vigent quan la B6 sigui al servidor |
