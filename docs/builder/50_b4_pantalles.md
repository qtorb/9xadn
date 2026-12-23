# 50 · B4: rutes i pantalles per triar els repositoris

23/12/2026 · Fil «Abrir hoy el alta con cuenta» del projecte de l'Advisor, amb l'encàrrec del CTO · branca `claude/project-thread-pozfh4`.

Encàrrec: [doc 33, B4](../tech/33_encarrec_beta.md) i la part de servidor, [doc 49](49_b4_neix_servidor.md). Textos: lliurament 15 de Marca v0.4 ([PR 206](https://github.com/qtorb/9xadn/pull/206)) i avís v0.3 ([PR 216](https://github.com/qtorb/9xadn/pull/216)).

## Rutes noves de `xen-api`

| Ruta | Ordre del motor | Resposta |
|---|---|---|
| `GET /api/xen/naixement` | `naixement` | 200 amb l'estat tal com l'escriu el motor: `sense_repos`, `preparant`, `a_punt` (amb `no_disponibles`) o `error` (amb `repo` i `motiu`) |
| `POST /api/xen/neix` `{"repos":[…]}` | `neix` | 200: la sol·licitud queda feta. No vol dir que l'organisme ja hi sigui |

Errors: `bad_request` surt com a 400 `format`, igual que a les altres rutes; `ja_nascut` i `preparant`, 409; `massa_intents`, 429 amb `Retry-After` fins al dia UTC següent; `refused`, 403. Les comprovacions de sessió, origen, tipus i límit són les de totes les rutes.

`xen-api` no importa cap paquet del projecte (BUILDER233): neteja la llista amb una funció pròpia, `reposNets`, més estricta que la del motor perquè no accepta adreces senceres. `TestReposNets` passa la mateixa taula per totes dues, i el motor ho torna a comprovar tot.

## Pantalles

| Pantalla | On és |
|---|---|
| B7 i B8, triar d'1 a 3 | `beta#repos`, just després dels 10 codis o venint de l'app |
| Comprovant, i B9 llegint i feta | La mateixa pàgina |
| Sense cap repositori, comprovant, i «Ja no trobem…» | Avui |

- **En entrar sense cap repositori** es va directe a B7. Si es tria «Ho faré després», Avui diu que el compte hi és i hi torna a portar.
- **«Primera lectura feta» només surt quan la vista ho diu,** no quan l'organisme ha nascut.
- **Avui es torna a demanar cada 5 segons** des que es comproven els repositoris fins que hi ha la primera lectura, també si una petició falla. Abans s'aturava a mig camí.
- **El que la gent enganxa** ho neteja la pantalla abans d'enviar-ho: `github.com/a/b`, amb `www`, `/tree/main`, `?tab=…` o `#readme` (revisió de la PR 213, punt 3).

## Canvis a l'alta (B3)

- **Els 10 codis no marxen sols.** Baixar-los o copiar-los no canvia de pantalla; llavors surt «Continua» (revisió de la PR 204).
- **S26.** En sortir de la pàgina se'n treu tot, i «Enrere» torna a començar.
- **Avís v0.3,** amb les adreces de la política i de la beta al navegador. Les dates són les de la PR 216: l'Albert encara les ha de confirmar (MARCA47).
- **Esperes de 60 minuts o més, en hores,** també a l'app.

## Què convé saber

- **La versió de l'avís surt de `beta.js`** (`AVIS_VERSIO`), que l'envia a `POST /api/alta`. `xen-id` en comprova la forma i la desa amb el compte: no hi ha cap constant al servidor.
- **Les tres adreces de la política han de ser publicades abans d'obrir.** `TestBetaPolitica` mira que hi siguin escrites, no que responguin.
- **L'app només és en català.** Qui s'apunta en castellà o en anglès tria els repositoris en la seva llengua, i en arribar a Avui la troba en català.
- **Canviar de repositoris** encara no es pot fer des de l'app (C2, per a després d'obrir).
