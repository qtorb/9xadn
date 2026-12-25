# 03 · Codi

23/12/2026. Comprovat al clon de `main` a `cf05cdb`; branques i PR, a les 19:30, si no es diu res més.

## Els repositoris

| Repositori | Què és | Fusionar a `main` vol dir |
|---|---|---|
| [`qtorb/9xadn`](https://github.com/qtorb/9xadn), privat | Motor, servidor, app, documents, i les fonts de la web | Res no es publica ni s'instal·la sol |
| [`qtorb/9xadn-web`](https://github.com/qtorb/9xadn-web), públic | El que serveix GitHub Pages | **Es publica a 9xadn.com a l'instant** |

## Mapa de `9xadn`

| Carpeta | Què hi ha |
|---|---|
| `cmd/xen-run` | L'organisme: néixer, fer el cicle, verificar, exportar |
| `cmd/xen-motor` | El motor de cada plaça, per socket local |
| `cmd/xen-id` | Comptes, sessions, correus, places i esborrats |
| `cmd/xen-api` | El que parla amb l'app |
| `cmd/xen-navegador` | El motor en WASM per a la beta al navegador |
| `cmd/xen-local` | L'app de l'Albert al portàtil, amb el Xen #1 |
| `cmd/xen`, `cmd/web`, `cmd/digest`, `lab/` | Etapes anteriors i laboratori |
| `core`, `explore`, `detect`, `projectes`, `vista`, `identitat` | Nucli: registre, agenda, detectors i el que es veu |
| `adapter/` | GitHub, SQLite, correu, registre, format `.9x` |
| `web/xen` | L'app amb compte. HTML, CSS i JS sense cap entorn |
| `web/beta` | La beta al navegador |
| `deploy/` | `e21` (servidor base), `beta` (places) i `assaig` (màquina virtual) |
| `docs/` | [tech](../tech/README.md) (disseny), [builder](../builder/README.md) (com es va fer), [ops](../ops/README.md) (runbooks), `brand`, `gtm`, [verificacio](../verificacio/README.md) |

Calen Go (`go.mod` diu la versió mínima), Node 24 i, per a les proves amb navegador, Python amb Playwright 1.62.0.

## Provar

```bash
go vet ./... && GOOS=js GOARCH=wasm go vet ./cmd/web ./cmd/xen-navegador/...
```

```bash
go test $(go list ./... | grep -v -e '/lab/graph$' -e '/cmd/xen-run$')
```

`cmd/xen-run` va a part. `lab/graph` pot trigar més de 20 minuts: només si toques el laboratori. Les proves amb navegador:

```bash
npm ci --ignore-scripts && npm run build
XEN_E2E=1 go test . ./cmd/xen-id ./cmd/xen-api -run 'AlNavegador'
```

La llista que mana és [`.github/workflows/check.yml`](../../.github/workflows/check.yml). `node web/beta/prova.mjs`, de la beta al navegador, **no és al CI**: s'ha de passar a mà.

- `revisio-seguretat` surt en vermell quan una PR toca un camí de [`security/camins-sensibles.txt`](../../security/camins-sensibles.txt). No és un error: demana revisió i l'etiqueta `seguretat-revisada`. Un commit nou la treu.
- `TestEsborratCursa` falla de tant en tant a `main` amb `-race` (3 de 8 vegades ↪). Ho arregla la PR 241.

## Publicar

**La web** ([detall](../gtm/02_web/README.md)): `python3 docs/gtm/02_web/generar.py docs/gtm/02_web/site`, copiar `site/` a `9xadn-web` **sense tocar `beta/`**, PR i fusió. Cal l'OK de l'Albert.

**La beta al navegador:** `sh web/beta/build.sh`, i copiar `dist-beta/site/beta/` a `beta/` de `9xadn-web`.

**La beta amb compte:** no es publica, s'instal·la. El paquet de doble clic es fa amb la branca `claude/paquet-beta-obre` i un clon net de `9xadn` amb l'etiqueta `beta-rc2`:

```bash
sh deploy/beta-obre/fes-paquet.sh CLON DESTI.zip
```

Dona tres empremtes. El revisor el torna a muntar pel seu compte i han de coincidir. L'etiqueta s'ha de posar al clon; a GitHub no n'hi ha cap.

## Branques amb coses que no són a `main`

**Sense PR. Si s'esborren, es perden:**

| Branca | Què hi ha | Què fer-ne |
|---|---|---|
| `claude/paquet-beta-obre` (`69f5364`) | **L'instal·lador de doble clic de l'Albert** i la guia. Només és aquí | El CTO n'obre una PR després d'obrir ↪ |
| `claude/doc35-signatura` (`e8729e4`) | **Avaluació d'impacte v0.4**, la que l'Albert signa, i `ops/06` amb canvis | Igual ↪ |
| `claude/project-thread-baovz8` | Assaig de rc2 i guions nous de `deploy/assaig` | Portar-la a `main` després de rc2 |
| `claude/project-thread-pozfh4` | Registres de l'assaig de rc1, a `docs/verificacio/beta-rc1` | Igual |
| `claude/project-thread-rbee08` | Dos retocs petits de la beta al navegador | Mirar-ho |

**Amb PR oberta:**

| PR | Què és | Què fer-ne |
|---|---|---|
| [240](https://github.com/qtorb/9xadn/pull/240) | Avui en Gràfic i Fitxes | Fusionada. Amb les PR 245 i 247, `main` és `22d33de` |
| [244](https://github.com/qtorb/9xadn/pull/244) | Retocs d'Avui i esbossos de «Com va» | Versió següent |
| [241](https://github.com/qtorb/9xadn/pull/241) | S35, límit de codis per compte, i ordre que reprograma esborrats | La primera després d'obrir, abans del 29/12 |
| [246](https://github.com/qtorb/9xadn/pull/246) | B8, part del servidor | Abans del 30/12 |
| [242](https://github.com/qtorb/9xadn/pull/242) | Dades de «Com va» i proposta d'objectius | Després d'obrir |
| [211](https://github.com/qtorb/9xadn/pull/211) | Organisme a casa, per a Windows. Sense signar | Revisió del CTO després d'obrir |
| [238](https://github.com/qtorb/9xadn/pull/238), [221](https://github.com/qtorb/9xadn/pull/221), [206](https://github.com/qtorb/9xadn/pull/206) | Documents de Marca | Fusionar després de rc2 |
| [163](https://github.com/qtorb/9xadn/pull/163) | Correu «ja pots entrar» | Quan l'Albert obri la comunicació |
| [187](https://github.com/qtorb/9xadn/pull/187), [178](https://github.com/qtorb/9xadn/pull/178) | «Colònia»: descobreix, es replica i escriu a GitHub. D'un altre xat | **No fusionar.** Xoca amb la MARCA24 |
| [169](https://github.com/qtorb/9xadn/pull/169) | Plantilles del pilot vell | Substituïda per `deploy/beta`: proposo tancar-la |
| [151](https://github.com/qtorb/9xadn/pull/151) | Selecció de co-investigadors | Substituïda: tancar-la |

Hi ha més de 200 branques. Les altres que van per davant són, pel que he vist, feina aturada o versions que ja van entrar per un altre camí (`b4-pantalles`, `b6-esborrat`, `beta-navegador-builder`). Abans d'esborrar-ne cap, mira-la.

## Regles del repositori

- Una PR, una cosa, amb un fitxer nou a [`docs/verificacio/`](../verificacio/README.md).
- Una PR fusionada no aprova cap decisió. Les decisions van al registre, amb les paraules de l'Albert.
- Qui escriu el codi no el revisa.
- Durant una versió, `main` es congela: només hi entra el que és de la versió.
- L'app no desa res al dispositiu, i una prova ho vigila. El text de fora entra sempre amb `textContent`.

## Documents que enganyen

| Document | Per què |
|---|---|
| [AGENTS.md](../../AGENTS.md), [README.md](../../README.md), `docs/SPECIFICATION.md`, `docs/ARCHITECTURE.md`, `docs/BRIEF_*` | Parlen d'un «sistema immunitari per a agents», una etapa abandonada. **Un model que obre el repositori els llegeix primer** |
| [docs/rols/](../rols/README.md) | Els rols no es parlaven, la UI estava en pausa i el CTO dissenyava un explorador de Wikipedia. Val el [04](04_rols.md) |
| [ops/06](../ops/06_copies_beta.md) a `main` | La còpia automàtica d'OVHcloud hi surt «per confirmar». És setmanal i una de sola: la versió bona és a `claude/doc35-signatura` |
| [gtm/13](../gtm/13_obertura_28-12.md) i dates 28/12 o 4/1 | Substituïdes |

Proposta: després de rc2, una PR que posi AGENTS.md i README.md al dia.
