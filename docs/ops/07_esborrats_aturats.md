# 07 · Els esborrats s'han aturat

23/12/2026 · Peça B6 ([com funciona](../builder/51_b6_esborrar.md)) · Per a qui administra el servidor, com a root.

`xen-beta-esborra` és l'única tasca que tanca comptes i buida places. S'atura sola quan no es pot refiar del que veu, i avisa un cop al dia. Mentre és aturada no s'esborra res i ningú perd l'accés: qui havia demanat l'esborrat pot entrar i aturar-lo.

## 1. «Fa més de 3 hores de l'última passada»

Passa, amb algun esborrat pendent, en tres casos:

- **S'ha restaurat una còpia.** **No confirmis.** Segueix el §5 del [runbook 06](06_copies_beta.md): algú podria haver aturat el seu esborrat després de la còpia. L'ordre que torna a programar els pendents, amb un correu nou i 3 dies de marge, ha de ser a `main` el 29/12/2026. Fins llavors no n'ha vençut cap.
- **El servidor ha estat parat més de 3 hores**, o la tasca ha estat aturada (`xen-beta-desfes`), sense restaurar res. Es pot confirmar.
- **No hi ha cap hora desada**, perquè no s'ha fet la passada del final de la instal·lació. Comprova que és això i confirma.

Amb la beta desfeta (`xen-beta-desfes`), la tasca es fa a mà un cop al dia i sempre passen més de 3 hores. Cada dia cal `confirma` i després la passada. Les places es queden aturades.

Mira què hi ha pendent. Surten la plaça i la referència del compte, mai l'adreça:

```
runuser -u xenid -- /usr/local/bin/xen-id feines --db /var/lib/xen-id/comptes.db
```

Només si no s'ha restaurat res, confirma i fes una passada:

```
/usr/local/sbin/xen-beta-esborra confirma
systemctl start xen-beta-esborra.service
journalctl -u xen-beta-esborra.service -n 20
```

**La confirmació no té marxa enrere:** els comptes amb els 7 dies complerts es tanquen i les places es buiden en aquella passada. L'organisme encara es pot treure de les còpies xifrades durant 10 dies.

El termini de 30 dies de la política continua corrent mentre és aturada. No ho deixis més de 4 dies, com diu el [runbook 05](05_beta.md).

## 2. «Root no l'ha vist 6 dies en pausa»

`xen-id` demana buidar una plaça i els apunts de root no hi quadren. La tasca la posa en pausa, avisa un cop al dia i **la buida al cap de 6 dies si ningú fa res.**

- **Si s'ha restaurat la base de comptes i no les places,** la plaça pot ser ara d'una altra persona. Atura la tasca de seguida i torna la base i les places del mateix moment.
- **Si no s'ha restaurat res,** `xen-id` podria estar compromès. Atura la tasca i segueix el [runbook 04](04_bretxes.md).

```
systemctl stop xen-beta-esborra.path xen-beta-esborra.timer xen-beta-esborra.service
```

- **Si saps que és bo** (per exemple, es van perdre els apunts), no cal fer res: s'acaba sol.
