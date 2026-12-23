# B4 · Triar repositoris i néixer: el servidor

23/12/2026 · branca `claude/b4-neix`. Encàrrec: doc 33, peça B4. Aquesta PR és la part del motor i del procés de la plaça. Les rutes de `xen-api` i les pantalles (B7 a B9 del lliurament 15) van en una altra PR.

## Com neix un organisme

1. El motor rep l'ordre **`neix`** amb 1, 2 o 3 repositoris. Comprova els noms, que la plaça és buida i que no n'hi ha cap de pendent, i deixa una sol·licitud a la carpeta de la plaça. **El motor continua sense xarxa.**
2. Una unitat de `systemd` (de la B9) veu la sol·licitud i engega **`xen-run neix-placa --data DIR`**, amb l'usuari de la plaça i sortida a GitHub.
3. Aquell procés demana cada repositori a GitHub. Ha d'existir i GitHub ha de dir `private: false`. Si algun no passa, no crea res i deixa escrit quin és i per què.
4. Si passen tots, crea l'organisme i fa el primer cicle de seguida.
5. En tots els casos treu la sol·licitud en acabar, perquè la unitat no torni a engegar-se per la mateixa.

L'app pregunta l'estat amb l'ordre **`naixement`**: `sense_repos`, `preparant`, `a_punt` o `error` (amb el repositori i el motiu).

## Els tres fitxers de la carpeta de la plaça

| Fitxer | Què és |
|---|---|
| `neix.json` | La sol·licitud. Hi és mentre es prepara, i prou |
| `neix-estat.json` | Com va acabar l'última, i quantes se n'han fet avui |
| `fonts-estat.json` | Els repositoris que l'últim cicle no ha trobat |

Només hi ha noms de repositoris públics i codis fixos. Cap és de la persona.

## El que GitHub no ensenya

GitHub respon igual per un repositori que no existeix i per un de privat. El codi `no_disponible` val per als dos, i també per a un de prohibit, un de reanomenat (GitHub redirigeix i no ho seguim) i un que respon amb un altre nom. **El text de l'app no pot dir quin dels casos és.**

Si el token arribés a veure un repositori privat, la resposta diria `private: true` i tampoc no naixeria: és la segona tanca.

## Cada dia

`xen-run tick --data DIR --beta` fa el cicle de l'únic organisme de la carpeta: mode agenda, sense sorteig, sense model extern i **sense la ruta de Dependabot**.

- La ruta de Dependabot es treu amb una opció del cicle (`app.SenseAlertes`) i, a més, el client de GitHub de la beta la refusa. Les regles, el `RulesHash` i els vectors no canvien, i el Xen #1 la continua demanant.
- Un repositori que passa a privat o desapareix queda anotat a `fonts-estat.json`, i l'ordre `naixement` el torna. Un cicle d'agenda només llegeix un repositori; els altres es demanen un cop després del cicle, fora del registre: 2 peticions més per plaça i dia com a molt.
- GitHub caigut no és «el repositori ha desaparegut».

## El token

La credencial es diu `github-beta`, i no `github-token` com la del Xen #1: una unitat a qui es donés la del Xen #1 per error no la faria servir. Sota `systemd`, sense la credencial el procés no llegeix.

## Per al fil de la B9

- Unitat `.path` amb `PathExists=` sobre `neix.json` de cada plaça, que engega `xen-run neix-placa --data DIR`.
- Temporitzador diari entre les 05:00 i les 07:00 UTC amb `xen-run tick --data DIR --beta`.
- Tots dos processos, amb l'usuari de la plaça, la credencial `github-beta` i sortida només a `api.github.com:443`.
- La prova que el token no veu cap repositori privat és del desplegament.
- `cmd/xen-run/` no és a `security/camins-sensibles.txt`. Ara rep el token de la beta: proposo afegir-l'hi.

## Per a la B6

En buidar una plaça cal esborrar també els tres fitxers i qualsevol `.neix-*` que hagi quedat a mig escriure.

## Decisions preses, pendents d'Albert

- **BUILDER406.** El motor i el procés de la plaça es parlen per tres fitxers a la carpeta de la plaça.
- **BUILDER407.** Com a molt 10 sol·licituds per plaça i dia. Cadascuna costa fins a 3 peticions a GitHub amb el token de tots.
- **BUILDER408.** Un sol codi, `no_disponible`, per a tot el que GitHub no ensenya.
- **BUILDER409.** S'accepta `propietari/nom` o `https://github.com/propietari/nom`, i es desa en minúscules.
- **BUILDER410.** Les ordres es diuen `xen-run neix-placa` i `xen-run tick --beta`. `neix` ja era un àlies antic de `crea`.
- **BUILDER411.** La credencial de la beta es diu `github-beta`.
- **BUILDER412.** La ruta de Dependabot es treu amb una opció del cicle i es tanca al client; les regles no es toquen.
- **BUILDER413.** Després de cada cicle es demana un cop cada repositori que el cicle no ha llegit, fora del registre.
- **BUILDER414.** Si el primer cicle falla, l'organisme ja ha nascut i es queda.
- **BUILDER415.** Un motor engegat per a un organisme concret (el del Xen #1) refusa l'ordre `neix`.

## Canvis de la revisió del CTO (23/12, a `a12aabf`)

1. **La sortida d'una plaça només diu recomptes.** `neix-placa` i `tick --beta` escriuen `cicle N: P peticions, F fallides, X propostes, A accions` i res més: ni el node d'una proposta ni el d'una acció, que porten el nom del repositori de la persona i anirien al registre del servidor. La prova que ho vigilava depenia de quin dels dos repositoris llegia el cicle (l'identificador de l'organisme és aleatori), i per això fallava només de vegades. Ara `TestNeixBetaNoDiuNoms` neix amb un sol repositori, comprova que el cicle ha fet propostes i que la sortida és exactament la dels recomptes; `TestPrintCicleBeta` ho prova sense cicle.
2. **Un 403 no és «no disponible».** A `adapter/github`, un 403 amb `Retry-After` és `ErrRateLimit` (límit secundari), amb l'espera que diu la capçalera. A `noDisponible` només hi queden el 404, el 451 i la redirecció; un 403 sense més compta com a `github`, i l'app diu «GitHub no respon», no que el repositori ha desaparegut. Conseqüència: un repositori que GitHub ha blocat amb 403 es veu com una fallada de GitHub i no com a «ja no el trobem».
3. **Adreces que la gent enganxa.** `naixement.Repo` accepta `github.com/a/b`, `https://www.github.com/a/b` i l'adreça d'una pàgina del repositori (`/tree/main`, `?tab=…`, `#readme`): en queda `a/b`. Només una adreça pot portar més que `propietari/nom`; `a/b/c` sol continua sense valdre, i `http://`, altres dominis i `gist.`/`api.` tampoc. El motor continua acceptant només la forma canònica: qui canonitza és la pantalla (PR de les pantalles) i `xen-api` ho torna a comprovar.
4. `cmd/xen-run/` entra a `security/camins-sensibles.txt`.

Mutacions d'aquests canvis: 9, 8 mortes i 1 equivalent (treure el `break` després de retallar el domini: el que en queda ja no pot començar per cap domini i ser un repositori vàlid).
