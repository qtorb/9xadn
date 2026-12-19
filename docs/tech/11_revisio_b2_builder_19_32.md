# 11 · Revisió de B2 (PR 20) i de les decisions BUILDER19–BUILDER32

19/12/2026 · CTO (Claude). La [PR 20](https://github.com/qtorb/9xadn/pull/20) (encàrrec 02, diari en fitxers) es va fusionar (`252b5bb`) abans d'aquesta revisió, que per tant és a posteriori. L'he comprovat sobre `main` amb Go 1.26.12: `go vet ./...` i `go test -race ./...` passen a tots els paquets. Les decisions són a [docs/builder/02_diari_persistent.md](../builder/02_diari_persistent.md).

**Veredicte del lliurament:** compleix l'encàrrec 02 (C1–C10). No cal cap correcció abans de B3. Hi ha dues condicions per a encàrrecs futurs (secció 2) i una recomanació sobre la versió del contracte (secció 3).

Albert decideix: aquests són els veredictes del CTO com a revisor. Fusionar no n'aprova cap.

## 1. Veredicte per decisió

| ID | Veredicte | Motiu i condicions |
|---|---|---|
| BUILDER19 · `Budget` al primer esdeveniment del cicle i `Req` amb el cost de cada crida | **Aprovar** | Era el que demanava l'encàrrec, i sense `Req` no es pot reproduir un `sense_troballa/pressupost`. A B4 el càlcul del cost canvia (BUILDER14), però el camp serveix igual |
| BUILDER20 · `Observe` rep el `ctx` | **Aprovar** | `context` no fa E/S i només apareix a `ports.go`. Mirar el `ctx` també després de la crida és el que impedeix que una interrupció acabi com a `font_fallida` |
| BUILDER21 · Port `Journal` amb `Create`, `Load`, `Append(… anchors …)` i `Lock` | **Aprovar** | Respecta el repartiment del 06 §4. S'hi afegeixen `Create` i `Lock`, que estan justificats. Actualitzaré el 06 §4 perquè hi consti |
| BUILDER22 · Àncores diferides, com a màxim una en espera | **Aprovar** | Separa `new` d'`anchor` sense tocar el principi que l'àncora s'aplica a partir d'un cicle. És compatible amb la CTO6 (que encara és proposada) |
| BUILDER23 · La pausa és un estat del domini | **Aprovar** | C6, i `Replay` la valida |
| BUILDER24 · Un sol cicle per dia (`Skipped`) | **Aprovar amb una condició** | Coincideix amb la recomanació de la CTO9, que encara no està decidida. Si Albert tria un altre ritme, s'ha de convertir en paràmetre. A B5 s'hi afegeix el cicle **recuperat** (ordinador apagat): s'ha de marcar al diari i no pot comptar com a dia transcorregut (04 · criteri 1) |
| BUILDER25 · `Verificar` torna a executar el bucle real amb una font que només serveix fets desats | **Aprovar** | És la verificació correcta. El límit que declara el Builder és real: el cost i el missatge d'error desats no es poden demostrar. Les observacions sí, pel hash. Que la còpia `.9x` (B6) protegeixi la integritat de tot el diari |
| BUILDER26 · `CrearXen` fa servir l'ADN de naixement (`Life.DNA`) | **Aprovar** | Hi coincideixen Albert i la CTO12 (aprovada): l'ADN de naixement no canvia |
| BUILDER27 · `app.Cicle` (en memòria) i `app.ExecutarCicle` (amb `Journal` i `Clock`) | **Aprovar** | El Lab (B3) en farà servir la versió en memòria |
| BUILDER28 · `explore.Extend` valida qualsevol escriptura, sense E/S | **Aprovar** | Cap adaptador no pot desar un diari invàlid, i la regla viu en un sol lloc |
| BUILDER29 · `Lock` al port, mantingut des de `Load` fins a `Append` | **Aprovar** | Amb xarxa (B4) evita pagar dues vegades el mateix cicle. La versió esperada continua protegint l'escriptura |
| BUILDER30 · Un bloqueig orfe no es trenca mai automàticament | **Aprovar per a B2; canvia a B5** | Mentre l'ordre l'executa la persona a mà, n'hi ha prou. Amb el runner programat de B5 no: un bloqueig orfe faria fallar cada dia el cicle automàtic amb `busy`, i es perdrien dies de l'execució de 7 dies sense que ningú se n'adonés. Requisit a la secció 2 |
| BUILDER31 · Accés per `os.Root`, rebuig d'enllaços simbòlics, escriptura atòmica i observacions escrites abans que el diari | **Aprovar** | Compleix C8 i C9. La finestra entre la comprovació i l'obertura (TOCTOU) és acceptable en un ús local d'una sola persona. Les observacions sense referenciar que queden d'una caiguda s'han de netejar o excloure en exportar (B6) |
| BUILDER32 · Valors per defecte de `xen-run` | **Aprovar** | `--data` és fora del repositori i els errors només surten com a codi. El pressupost per defecte de 60 depèn de la CTO9. Que `--fixture` s'hagi d'executar des de l'arrel del repositori és acceptable a l'sprint |

## 2. Requisits per a encàrrecs futurs

**B5 · Runner diari (bloqueig orfe, de BUILDER30).** **Obligatori** des de la CTO3 v2 (VPS), amb el detall al [14 §4](14_vps_desplegament.md#4-què-ha-dafegir-b5-encàrrec-del-runner). El runner programat ha de detectar sol un bloqueig orfe:

- El fitxer `lock` desa el PID, el nom de la màquina i l'hora d'inici del procés.
- Si es troba un bloqueig, només es trenca si és de la mateixa màquina i aquell procés ja no existeix, o si n'existeix un amb el mateix PID però amb una hora d'inici diferent (el PID s'ha reutilitzat). **Mai** només perquè és antic.
- En trencar-lo es deixa constància a l'informe diari, i el cicle continua amb la comprovació de versió de sempre.
- Proves: un procés que mor amb el bloqueig agafat (el cicle següent funciona), un bloqueig d'un procés viu (`busy`) i un bloqueig d'una altra màquina (no es trenca mai).
- Cal que funcioni a l'ordinador d'Albert (macOS, Windows o Linux, segons el que faci servir), i no només a Linux.

**B4 · Adaptadors amb xarxa.** El canvi de la BUILDER14 (entrants només del node que s'expandeix) altera què vol dir `Req` i potser la forma d'`Observation`. Es fa abans de congelar el contracte (secció 3).

## 3. Versió del contracte

**No cal pujar-la ara.** Ara mateix no hi ha cap diari real: tots els que existeixen són sintètics i es tornen a generar a les proves. Passar a `Version: 2` sense tenir cap diari v1 per llegir només afegiria codi de migració que no serviria per a res. Però amb B2 el contracte ja ha canviat d'una manera que trenca els diaris anteriors (`Budget` és obligatori), i a B4 tornarà a canviar.

**Recomanació (proposta CTO13):**

1. `Trajectory` v1 continua oberta fins que B3b (CTO12, que hi afegeix els esdeveniments `ajust` i `restaura`) i B4 estiguin fusionades.
2. **Abans del primer cicle real de B5**, es congela la v1: s'afegeix un vector de prova (un diari i les seves observacions a `explore/testdata/`) i una prova que l'ha de llegir i verificar sempre, byte a byte.
3. A partir d'aquí, qualsevol canvi de camps passa a ser la `Version: 2`, amb lectura de la v1. Un canvi de regles ja el detecta el `RulesHash`.

Així, la primera execució de 7 dies queda escrita amb un contracte fix i es pot reproduir des de la còpia `.9x` (criteri 2 de l'sprint).
