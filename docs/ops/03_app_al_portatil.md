# 03 · L'app del Xen al portàtil, sense root al servidor

22/12/2026 · Advisor (Claude), a petició d'Albert («Vull començar a usar el servei ASAP»). Proposta: la revisa el CTO.

`xen-local` obre l'app (`web/xen`) al navegador del portàtil i parla amb el Xen de veritat, el del VPS, per SSH amb la clau d'Albert. No cal cap contrasenya, ni `root`, ni cap port nou al VPS.

```
navegador ──127.0.0.1:8129──▶ xen-local ──ssh──▶ sudo -n -u xen xen-run vista | resposta | fet | resume
```

És un pont fins que l'E21 estigui desplegada. No la substitueix: no serveix per al mòbil ni per als provadors.

## Què fa servir

- La regla de `sudoers` que ja hi ha (`albert ALL=(xen) NOPASSWD: /usr/local/bin/xen-run`, runbook 01 §13).
- El `xen-run` ja instal·lat al VPS.

## Obrir-la

```
xen-local --xen ID --sorteig /var/lib/xen-sorteig/sorteig.json --cec-des-de 2026-12-29 --obre
```

A partir del 29/12 (UTC) la vista porta sempre `--sorteig`, i queda a cegues fins que acaba la validació (CTO62 bis, BUILDER222). Per tancar l'app, es tanca la finestra.

## Seguretat

- Només escolta en loopback, i refusa qualsevol `Host` o `Origin` que no sigui el seu. Un altre web obert al mateix navegador no hi pot entrar.
- Llista tancada d'ordres: `vista`, `resposta`, `fet` i `resume`. Cap valor lliure arriba al servidor.
- **Sense entrada amb contrasenya:** qui faci servir la sessió de Windows d'Albert mentre l'app és oberta veu el Xen i pot respondre. És el mateix que ja pot fer amb la clau SSH carregada.
- `arch_test.go`: `cmd/xen-local` s'afegeix a la llista de paquets que poden importar `net`, i no pot importar cap altre paquet del projecte que `web`.
