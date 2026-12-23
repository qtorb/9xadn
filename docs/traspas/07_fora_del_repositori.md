# 07 · Què només és fora del repositori

23/12/2026.

## Portat aquí, a [`fora/`](fora/)

Són còpies de treball, **sense revisar ni fusionar**. Els tres pegats són de `git format-patch`: s'apliquen amb `git am`.

| Fitxer | Què és | S'aplica sobre |
|---|---|---|
| [s34-part2-comptes.patch](fora/s34-part2-comptes.patch) | Comptes i cua en un volum que es canvia després d'un esborrat. Falta provar-lo a la màquina virtual, amb reinici i tornada enrere. **Abans del 15/1** | `main` a `cf05cdb`, comprovat |
| [proposta-s34-part2.md](fora/proposta-s34-part2.md) | El disseny, i què queda sense cobrir | — |
| [0001-ci-amagat.patch](fora/0001-ci-amagat.patch) | Troba proves que fallen i que la llista curta de GitHub amaga | `main` a `cf05cdb`, comprovat |
| [avui-punts-de-marca.patch](fora/avui-punts-de-marca.patch) | Retocs d'Avui demanats per Marca | PR 240 a `d4dde59`, comprovat |
| [avui-real/](fora/avui-real/) | Resposta real del motor sobre repositoris públics de l'Albert, i les dades de «Com va» | — |

Quan un pegat entri per una PR, s'esborra d'aquí.

## Llegit i deixat fora

| Què | Per què |
|---|---|
| Pegat de la S35 | És la PR 241 |
| Pegats `b6/0001` i `b6/0002` | El primer va entrar a la PR 234; el segon el va descartar el CTO. **No el reprenguis** |
| Pegat `s14` | Ja és a `main`, comprovat |
| Programes `.exe` de l'organisme a casa | Es fan des de la PR 211. Sense signar i sense llicència: no repartir-los. Val el 3; l'1 i el 2 no |
| Captures de l'alta, d'Avui i de la portada | Surten del codi. Les bones són a `docs/brand/lliuraments` |
| Assajos de rc1 i rc2 | Són a les branques `pozfh4` i `baovz8` ([03](03_codi.md#branques-amb-coses-que-no-són-a-main)) |

## Encara només a fora

| Què | On | Què cal |
|---|---|---|
| Carpeta del projecte del CTO: paquets, `2-CORREU`, scripts | claude.ai, 9xADN_CTO | **Pendent del CTO:** portar-ne el que no es pugui tornar a fer |
| Memòria de cada projecte | claude.ai | La d'aquest està resumida a 01, 02 i 05. La del CTO, Marca, GTM i Builder, no l'he vista |
| Converses amb l'Albert | claude.ai | Les decisions són al registre. La resta no es copia |
| `/etc/xen-run/e21.env` i `beta-privats` | Servidor | **Pendent del CTO:** apuntar-ne els valors no secrets fora d'aquí, al lloc que digui l'Albert |
| Llista d'espera i formularis | MailerLite | Dades de persones: no van mai al repositori |
| Clau `age`, claus SSH, frases | L'Albert | No van al repositori. Cal que n'hi hagi una segona còpia |

**Pàgines privades de l'Albert** (només les obre el seu compte): [app per tocar](https://claude.ai/artifact/9ztzAcKsCkquXZ6tCsvqL1) · [disseny de Marca](https://claude.ai/artifact/DYXMP8QvjYBTdDhhuLK3sq) · [abast de l'organisme](https://claude.ai/artifact/CCxQv4bbAuSfthrhnvMkf2) · [revisió de GTM](https://claude.ai/artifact/KGDQhE6Ly51fopwmx2jz5c) · [captures de l'alta](https://claude.ai/artifact/3LkmNYawDZ7kVLyZa4mv2i)
