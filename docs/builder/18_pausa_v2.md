# 18 · Pausa i represa d'un Xen v2

21/12/2026 · Builder (Claude). Albert: «Sí: fes pausa i represa v2 en una PR a part, després de l'E14b i a main abans del 30/12.» Les anunciava la BUILDER177, i el §8 del doc 17 les deixava pendents.

El domini ja acceptava `pausa` i `represa` (doc 26 §1.3, esdeveniments de la v1). Aquesta PR hi afegeix les ordres i decideix com es comporta `tick`. Totes les proves fan servir dades sintètiques.

## Què hi ha

| Peça | On | Què fa |
|---|---|---|
| Casos d'ús | `app/cicle_v2.go` | `PausarV2`, `ReprendreV2` i `PausadaV2` |
| CLI | `cmd/xen-run/main.go`, `projectes.go` | Sobre un diari v2, `pause` i `resume` ja no donen `journal_v2`: escriuen l'esdeveniment. `tick` d'un Xen en pausa no llegeix res |

```bash
xen-run pause  --data /tmp/x --xen ID --day 20809
```

```bash
xen-run resume --data /tmp/x --xen ID --day 20811
```

## Decisions del Builder (les aprova Albert; fusionar no les aprova)

| # | Decisió | Per què |
|---|---|---|
| BUILDER192 | `pause` i `resume` són les mateixes ordres que a la v1, amb `--day N`. L'esdeveniment va fora de cicle. Si `--day` és anterior al darrer dia del diari, es desa amb aquell darrer dia, com `resposta` i `fet` | Una sola manera de pausar qualsevol Xen. El diari no pot anar enrere en dies |
| BUILDER193 | `tick` d'un Xen en pausa surt amb 0 i escriu «Xen en pausa: cap lectura, cap cicle». No crea la font ni fa cap petició. Primer comprova `--permet` | El temporitzador diari no ha de fallar cada dia per una pausa volguda. Una tanca mal configurada s'ha de veure igualment. `cycle` en pausa sí que dona `paused`, com a la v1 |
| BUILDER194 | En pausa, `resposta` i `fet` s'escriuen igualment | Són de la persona, no del cicle. La pausa atura les lectures |
| BUILDER195 | El calendari no s'atura. Els silencis dels detectors i la `Rel` de l'agenda compten dies naturals. Els dies del sorteig que cauen dins d'una pausa es perden: no es desplacen. `verify --sorteig` només comprova els cicles que s'han fet | Desplaçar el sorteig voldria dir refer-lo, i el sorteig es fa una sola vegada (BUILDER186). Quants dies es perden ho ha de valorar la validació |
