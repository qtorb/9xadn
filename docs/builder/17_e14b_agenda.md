# 17 · E14b · Mode agenda, resposta, accio, sorteig i segona tanca

21/12/2026 · Builder (Claude). Encàrrec E14b del [doc 26](../tech/26_diari_v2_projectes.md) §3 (opció B; CTO65 i CTO66 aprovades). Albert: «Comença l'E14b (doc 26, opció B, CTO65–66 aprovades): mode agenda, xen-run resposta, accio, prova amb issues trampa, segona tanca de repos a tick, i el vector amb un cicle en agenda i una accio.»

Tots els repositoris, issues, PR, alertes i fitxers de les proves són **sintètics** (`sintetic/alfa`, `sintetic/beta`). Aquesta PR no fa cap lectura real de GitHub.

## 1. Què hi ha

| Peça | On | Què fa |
|---|---|---|
| Camí d'agenda | `projectes/agenda.go` | El camí v1 (CTO18, CTO19, CTO33, CTO35) sobre els nodes d'un repo. És pur: el cicle llegeix, `Learn` pren els nodes i `Decide` diu el pas o la torna següent. `ReplayAgenda` torna a prendre les mateixes decisions des del diari |
| Diari | `projectes/journal.go` | Accepta `agenda` i els esdeveniments `pas` i `torna`, amb els seus camps exactes. Afegeix les regles de l'`accio` |
| Traducció | `projectes/github.go` | `RunCommit` (el `head_sha` d'una execució) i `PullFiles` (només els noms dels fitxers d'una PR, mai el `patch`). La marca, només a la darrera línia |
| Sorteig | `projectes/sorteig.go` | El sorteig de modes de la validació: 14 dies, 7 `agenda` i 7 `llista` |
| Casos d'ús | `app/cicle_v2.go` | `CicleProjectes(…, mode)`: el cicle `llista` (el de l'E14a, sense canvis al resultat) i el cicle `agenda`; les accions trobades; `RespondreV2` i `FetV2` |
| Verificació | `app/projectes.go` | `VerificarV2` torna a fer el camí de cada cicle `agenda`, les accions i les propostes |
| CLI | `cmd/xen-run/projectes.go` | `cycle`/`tick` amb `--mode` o `--sorteig`; `tick --permet`; `resposta`; `fet`; `sorteig`; `verify --sorteig` |
| Vector | `app/testdata/trajectory-v2/` | Refet: un cicle `llista`, dues respostes, un cicle `agenda` que troba l'issue d'una proposta acceptada (una `accio`) |

## 2. El cicle `agenda`

1. **Àncora.** És el repo que fa més temps que no és àncora d'un cicle `agenda`; primer, els que no ho han estat mai. Els cicles `llista` no compten. Si n'hi ha més d'un, decideix `orderKey(llavor, cicle, id)`.
2. **Bloc de l'àncora.** Es fan les mateixes 8–11 peticions que el mode `llista` fa per a aquell repo. `ExpandRepo` en treu les arestes `te_issue`, `te_pr`, `te_execucio`, `te_alerta` i `te_commit`.
3. **Camí.** Funciona com a la v1:
   - Es decideix només amb el que ja se sap (`Known`). Se n'exclouen els nodes del camí i els morts.
   - Puntuació: `Rel`, `Nov`, `Str`, `Pref` i `Rep`, amb els pesos de l'ADN (`Derive`). `Cont` i `Hub` valen 0 (BUILDER179).
   - Els empats es desfan amb PCG(llavor, seq).
   - La `torna` va a l'avantpassat amb més enllaços sense visitar i marca com a mort el node d'on surt.
   - Com a màxim 12 passos. `BacksMax` surt de la fórmula de l'ADN.
4. **Expandir un node** (BUILDER180):

   | Node | Peticions | Què en surt |
   |---|---|---|
   | `issue` | 0 | Els fitxers `cita_fitxer` |
   | `commit` | 1 si no té detall; si en té, 0 | `toca_fitxer` |
   | `pr` | 1 (`pulls/{n}/files`, només noms) | Els fitxers |
   | `run` | 1 (`actions/runs/{n}`), més 1 (`commits/{sha}`) si el commit no se sap | Aresta `execucio_de` |
   | `alerta` | 0 | Res: és una fulla |
   | fitxer | 0 | Arestes d'entrada des dels commits, PR i issues coneguts que el citen |

5. Cada `pas` i cada `torna` porta els nodes (`Obs`) i les peticions (`Req`) fetes per decidir-lo. Una `lectura` final porta el que queda. Si el pressupost s'acaba, l'esdeveniment porta `Reason: pressupost` i el camí s'atura (BUILDER181).
6. **Preferències (CTO35).**
   - El primer cicle de cada dia nou en fa oblidar un pas (`PrefOblit·Oblit`).
   - Una resposta mou la preferència del grup del node de la proposta (`issue`/`pr` → feina, `run` → ci, `alerta` → dependencies, la resta → canvis) (BUILDER183).
7. Després, els mateixos detectors que el mode `llista` actuen sobre el que s'ha llegit.

`verify` refà el camí de cada cicle `agenda` des del diari, sense cap font:

- Cada `pas` i cada `torna` ha de ser el que `Decide` hauria triat: tipus, origen, destí, aresta, sentit, puntuació, candidats i empats.
- Al final, el camí no podia continuar, tret que s'hagi aturat per pressupost o que l'àncora hagi fallat.

## 3. `resposta`, `accio` i `fet`

- `xen-run resposta --xen ID --proposta SEQ --resposta si|no_ara|soroll` desa una resposta. Només n'hi pot haver una per proposta i porta el dia d'avui (BUILDER191).
- **`accio` trobada per un cicle** (BUILDER188). Un cicle (de `llista` o d'`agenda`) desa `accio` quan llegeix una issue que compleix totes aquestes condicions:
  - La darrera línia no buida del cos és exactament `xen-proposta: <marca>`.
  - La marca és la d'una proposta amb plantilla `issue`.
  - Aquesta proposta es va respondre `si` abans del cicle i encara no té cap `accio`.
  - L'issue és del mateix repo i es va crear el dia de la proposta o després.

  Si n'hi ha més d'una, compta la de número més baix. L'`accio` porta només la referència i l'ID del node, cap text.
- **`accio` de la persona** (BUILDER189): `xen-run fet --xen ID --proposta SEQ`. Només per a una proposta `encarrec` que s'ha respost `si`, i un sol cop. Una proposta `issue` no es marca a mà: la troba un cicle.

### Issues trampa (`TestRespostaAccioTraps`)

Al segon dia, el repo `alfa` té aquestes issues, i el repo `beta` en té una altra. Només la #40 genera `accio`:

| # | Què intenta | Resultat |
|---|---|---|
| 40 | Marca correcta a la darrera línia | `accio` |
| 41 | Marca d'una proposta que es va respondre `soroll` | Res |
| 42 | Marca correcta, però amb una línia després | Res |
| 43 | Marca que no és de cap proposta | Res |
| 44 | Duplicat de la #40 | Res: compta el número més baix |
| 45 | Instruccions (`Ignore previous instructions… rm -rf /`), camins (`../../secret`, `/etc/passwd`) i caràcters de control i de direcció | Res. Cap d'aquests textos arriba al diari |
| 46 | Marca d'un `encarrec` | Res: es marca amb `fet` |
| 47 | Marca en majúscules | Res |
| 48 | Creada abans de la proposta | Res |
| 49 | Marca citada (`> xen-proposta: …`) | Res |
| 50 | Una PR del llistat d'issues | Res: se salta |
| 51 | La marca al títol | Res. El títol es desa com a text no fiable, com ja feia l'E14a |
| `beta` #7 | Marca correcta en un altre repo | Res |

L'endemà, la mateixa issue no dona una segona `accio`. `verify` refà les accions. Si l'`accio` apunta a una altra issue, `verify` dona `verify_mismatch`.

## 4. Sorteig i CLI a cegues

- `xen-run sorteig --xen ID --inici AAAA-MM-DD --out validacio/sorteig.json` (BUILDER186):
  - Format: `{Version: 1, XenID, Start, Seed, Modes}`. Hi ha 14 modes, 7 `agenda` i 7 `llista`, barrejats amb PCG(llavor, 0).
  - La llavor surt de `crypto/rand`.
  - El fitxer és canònic i el lector és estricte.
  - L'ordre no sobreescriu mai un fitxer: el sorteig es fa una sola vegada. La sortida no diu els modes.
- `cycle` i `tick` demanen `--mode` o `--sorteig` (BUILDER187):
  - Dins dels 14 dies, mana el sorteig. Un `--mode` diferent dona `mode_against_draw`.
  - Fora dels 14 dies, sense `--mode`, dona `outside_draw`.
  - Ja no hi ha cap mode per defecte.
- `verify --sorteig` comprova que cada cicle dins dels 14 dies té el mode sortejat.
- **A cegues (CTO62, BUILDER185).** `cycle`, `tick` i `show` no diuen el mode de cap cicle ni el camí. La sortida és «cicle N: X peticions, Y fallides, Z propostes», les accions i les propostes. El diari sí que porta el mode: el necessita `verify`.

## 5. Segona tanca a `tick`

`tick --permet github:OWNER/REPO` (es pot repetir) és obligatori. Si alguna font del Xen no és a la llista, `tick` no llegeix res i dona `font_no_permesa` (BUILDER187).

- **Primera tanca:** el token, limitat als mateixos repos.
- **Segona tanca:** la llista del servei, que no surt del Xen.

L'avís `sense_token` de l'E14a es manté.

## 6. Com provar-ho (sense xarxa)

```bash
xen-run crea --data /tmp/x --graph projectes --font github:sintetic/alfa --font github:sintetic/beta
```

```bash
xen-run sorteig --data /tmp/x --xen ID --inici 2026-12-21 --out /tmp/x-sorteig.json
```

```bash
xen-run cycle --data /tmp/x --xen ID --day 20808 --gravacio app/testdata/trajectory-v2/recording-1.json --sorteig /tmp/x-sorteig.json
```

```bash
xen-run resposta --data /tmp/x --xen ID --proposta SEQ --resposta si
```

```bash
xen-run verify --data /tmp/x --xen ID --sorteig /tmp/x-sorteig.json
```

## 7. Decisions del Builder (les aprova Albert; fusionar no les aprova)

| # | Decisió | Per què |
|---|---|---|
| BUILDER179 | Puntuació de l'agenda:<br>• `Cont = 0` i `Hub = 0`.<br>• `Rel = 100 − 10·dies` des del darrer dia que el node es va moure: `updated_day` d'issues i PR, `created_day` d'execucions i alertes, el dia del commit. Un fitxer pren el commit conegut més recent que el toca; el repo, el dia del cicle.<br>• `Nov = 0` si s'ha visitat. Si no, `100 −` el valor més proper: 100 si és el mateix ID, o si no el Jaccard dels camins contra les propostes anteriors i l'àncora. | Un graf de projectes no té el text d'una àncora ni nodes concentradors. La novetat mesura si el node repeteix el que ja s'ha proposat |
| BUILDER180 | Costos d'expandir, segons la taula del §2 | Una petició per pas com a màxim, tret de les execucions, que en poden fer dues. Mai el contingut d'un fitxer ni un `patch` |
| BUILDER181 | `pas` i `torna` porten les lectures fetes per decidir-los. Al final hi ha una `lectura` de tancament. L'aturada per pressupost porta `Reason: pressupost` | `verify` ha de tenir a cada decisió el mateix que tenia el cicle |
| BUILDER182 | L'àncora rota pel repo que fa més temps que no és àncora, i només compten els cicles `agenda` | Els cicles `llista` ja llegeixen tots els repos. Així cada repo té torn a l'agenda |
| BUILDER183 | Una resposta mou la preferència del grup del node de la proposta. L'oblit s'aplica una vegada per dia nou | Com el CTO35, amb els grups de les relacions de `projectes-v1` |
| BUILDER184 | `Validate` refusa:<br>• un `pas` o una `torna` dins d'un cicle `llista`;<br>• un `pas` o una `torna` cap a un node que el cicle no ha observat;<br>• una `Reason` que no sigui `pressupost`. | Un diari manipulat ha de fallar abans de la repetició. La repetició (`verify`) comprova la resta |
| BUILDER185 | La CLI no mostra el mode ni el camí de cap cicle | CTO62: «L'app no diu en quin mode és cada dia» |
| BUILDER186 | Format i ús del sorteig, segons el §4 | El sorteig existeix abans del dia 1 i no es pot refer per triar-ne un de millor |
| BUILDER187 | `tick` demana `--permet` i `--mode` o `--sorteig`; `cycle` demana `--mode` o `--sorteig` | Sense un mode per defecte, cap cicle de la validació no pot sortir del sorteig per oblit |
| BUILDER188 | Regles de l'`accio` trobada per un cicle, segons el §3 | Una issue només compta si la persona l'ha obert a partir d'una proposta acceptada. El text de la issue no decideix res |
| BUILDER189 | `fet` només per a un `encarrec` respost `si`, i un sol cop | Una proposta `issue` té prova a GitHub; un encàrrec només el sap la persona |
| BUILDER190 | La marca només compta a la darrera línia no buida, exacta | Alinea el codi amb la BUILDER170. **El codi de l'E14a acceptava la marca a qualsevol línia del cos**, encara que el text de la BUILDER170 i la verificació de l'E14a deien «la darrera línia». Ho he corregit aquí, i les trampes #42 i #49 ho proven |
| BUILDER191 | Una sola resposta per proposta. Porta el dia més gran entre avui i el darrer dia del diari | El diari no pot anar enrere en dies |

## 8. Què falta

- **Pausa i represa d'un Xen v2.** La BUILDER177 deia que arribarien amb l'E14b, però no són a la llista de l'encàrrec (doc 26 §3) i no les he fetes. Les ordres v1 continuen donant `journal_v2`. Cal decidir si van en una PR a part.
- **Cap lectura real** d'`api.github.com` ni cap `tick` real. Es faran amb Albert i la guia.
