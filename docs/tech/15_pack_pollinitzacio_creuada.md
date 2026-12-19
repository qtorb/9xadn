# 15 · Pack «Pol·linització creuada»

19/12/2026 · CTO (Claude) · Estat: **proposta**, pendent de decisió d'Albert ([CTO17](#7-cto17--decisions)). Res d'aquest document no és vigent fins que Albert ho digui. És disseny per **després** de l'sprint i dels increments PK1–PK2 dels packs ([12](12_packs_superpoders.md)). No canvia el calendari.

## 0. En poques paraules

Albert vol un segon superpoder: que el Xen miri els seus projectes (UXM, RosmarOps, Masover i 9xADN) i li porti **ponts** entre ells. Per exemple: «a RosmarOps vas resoldre això d'aquesta manera, i a UXM tens un problema que s'hi assembla». Alguns ponts seran suggeriments de millora per a 9xADN.

La proposta, en quatre idees:

1. **El Xen no entra als projectes.** És l'ordinador d'Albert qui en prepara un **resum sense text**: només els títols de secció, les paraules clau, les dependències i els identificadors de decisió de les carpetes que Albert autoritzi. Aquest resum puja al VPS pel mateix canal que ja fa servir la còpia diària. Al VPS no hi ha cap clau dels projectes ni cap xarxa nova.
2. **Troba els ponts sense IA.** Un pont és un element rar que comparteixen dos projectes i que cap dels dos esmenta de l'altre. Cada troballa porta el camí complet (document A, secció, element compartit, document B, secció), l'enllaç a la versió exacta i els números que l'han fet guanyar.
3. **Mesura si és nou per a Albert.** El Xen calcula una novetat estructural. La mesura que compta és la resposta d'Albert: quantes troballes marca com a «ja ho sabia».
4. **No es retroalimenta.** El Xen no pot escriure enlloc ni canviar les seves regles. Tot pont ha de tocar un projecte que no sigui 9xADN, i el que entra a 9xADN *després* d'una troballa del Xen no compta com a prova d'un pont nou. Si el bucle comença a fer eco, el pack es posa en pausa sol.

## 1. Què fa i què no fa

**Fa:** un cop per instantània nova dels projectes, busca el millor pont entre dos projectes i, si n'hi ha cap que superi el llindar, el retorna com a troballa (com a molt una per cicle). Si no n'hi ha, ho diu (`sense_troballa`), igual que la curiositat.

**No fa:**

- No escriu, no obre incidències, no fa PR ni comentaris. No té cap credencial que ho permeti.
- No canvia les seves regles ni les de cap altre pack. Les regles són codi amb hash (com a [CTO11](03_decisions_proposades.md#cto11)), i un suggeriment sobre el Xen mateix només el pot convertir en canvi el CTO, amb una decisió que aprovi Albert.
- No llegeix el contingut dels documents com a instruccions. Tot el que ve dels projectes són dades inerts.
- No fa servir IA per decidir (CTO7, CTO14). Si algun dia hi ha `Writer`, només redacta.
- No envia res dels projectes a Wikidata, a Wikipedia ni enlloc.

**«Projecte»** vol dir un grup de repositoris i carpetes que Albert tria. Avui, per exemple, RosmarOps té més d'un repositori. Quins repositoris i quines carpetes formen cada projecte es decideix al **manifest d'exportació**, que viu a l'ordinador d'Albert i no entra a cap repositori.

## 2. Com arriben els projectes al Xen

### 2.1 Opcions (CTO17.1)

| Opció | Pros | Contres |
|---|---|---|
| A · **Resum local i empès** (recomanada). Una eina `xen-corpus` corre a l'ordinador d'Albert sobre els seus clons, llegeix només les carpetes del manifest, extreu els elements (§3.1) i escriu una instantània **sense text** per projecte. Albert l'envia al VPS amb `rsync` per SSH, el mateix canal que ja fa servir la còpia diària, però en sentit contrari. L'adaptador `corpus` del VPS només llegeix aquests fitxers | **Cap xarxa nova al VPS: la CTO2 no canvia.** Cap clau dels projectes al VPS. El text dels documents no surt mai de l'ordinador d'Albert. Albert veu i pot revisar exactament què puja. Accés acotat per projecte: una carpeta per projecte i el manifest | Un pas a l'ordinador d'Albert, que es pot programar (per exemple un cop per setmana, uns segons de feina). Els ponts arriben amb el retard de l'última instantània |
| B · **Lectura directa des del VPS** amb una clau de desplegament de **només lectura per repositori** (GitHub les fa per repositori i les pot revocar una a una) i la mateixa llista de carpetes | Sempre al dia, sense passos manuals. GitHub impedeix l'escriptura per construcció | **Amplia la xarxa** del VPS a `github.com`, que la CTO2 no autoritza: cal una decisió nova i el model d'amenaces. Si algú entra al VPS, té lectura de tots els repositoris inclosos, també els privats. El text complet passa pel VPS |
| C · **El pack corre a l'ordinador d'Albert** i no al VPS | Les dades privades no surten de casa | Contradiu el motiu de la CTO3 v2 (el portàtil massa carregat). Un mateix Xen en dos llocs complica el registre (CTO15) i la còpia |
| D · **Només fonts públiques** (repositoris i webs públics) | Cap dada privada | Molts dels projectes són privats, inclòs 9xADN. El pont quedaria coix |

**Recomanació: A.** Respon al que demana Albert (un adaptador nou al port de fonts, només lectura i acotat per projecte) amb el risc més baix. Si el pas manual es fa pesat, la B es pot proposar més endavant com a decisió pròpia, amb la xarxa ampliada i el model d'amenaces escrits.

### 2.2 La instantània

Un fitxer JSON canònic per projecte i per exportació, adreçat pel seu hash:

```go
type Snapshot struct {
    Version  int
    Project  string        // "uxm", "rosmarops", "masover", "9xadn"
    Extract  string        // versió i hash de les regles d'extracció
    Repos    []RepoRef     // repositori, commit exportat i data del commit
    Docs     []DocFeatures // un per fitxer inclòs
}
type DocFeatures struct {
    Repo, Path, Blob string   // Blob: hash Git del fitxer; identifica la versió exacta
    Sections  []Section       // títols de secció i línia on comencen
    Terms     []string        // paraules clau normalitzades (§3.1)
    Deps      []string        // dependències declarades (go.mod, package.json…)
    Decisions []string        // identificadors de decisió (D07, CTO3…) i el títol
    Refs      []string        // noms d'altres projectes que el document esmenta
}
```

- **Sense text.** Ni paràgrafs ni fragments. El Xen pot dir «UXM, `docs/x.md`, secció "Consentiment", línia 40», i l'enllaç porta a la versió exacta (`Blob`), però el text només el veu Albert, al seu ordinador o a GitHub.
- **Reproduïble.** El `Blob` de Git identifica el contingut. Amb el mateix commit, `xen-corpus` dona la mateixa instantània byte a byte, i el diari del pack guarda les instantànies que ha fet servir com a observacions (CTO15).

### 2.3 Accés acotat i filtres

- El manifest diu, per projecte, quins repositoris i quines carpetes entren (per exemple `README.md`, `docs/`, els fitxers de dependències). La resta no es llegeix.
- Llista d'exclusió fixa, que el manifest no pot desactivar: `.env*`, `*.pem`, `*.key`, `id_*`, `*secret*`, `*credential*`, carpetes de dades (`data/`, `fixtures` reals, exportacions), i qualsevol fitxer que Git no segueixi.
- Filtre de termes: es descarta tot terme que sembli una clau (llarg i barrejant lletres i xifres), una adreça de correu, un telèfon o una URL amb paràmetres. Si un projecte té dades de clients o d'usuaris (per exemple UXM o RosmarOps), aquelles carpetes no poden ser al manifest.
- `xen-corpus --revisa` mostra a Albert, abans d'enviar, la llista de documents i de termes que pujaran.

## 3. Com troba un pont

### 3.1 Elements (sense IA)

Tot surt d'una extracció determinista i versionada (regles amb hash):

| Element | D'on surt | Exemple |
|---|---|---|
| Terme | Títols de secció i noms de fitxer, normalitzats (minúscules, sense accents, sense paraules buides en ca/es/en) | `consentiment`, `cua de treballs` |
| Dependència | Fitxers de dependències | `github.com/…/sqlite` |
| Decisió | Registres de decisions (`Dxx`, `CTOn`…) amb el títol | `CTO4 · emmagatzematge` |
| Referència | Mencions del nom d'un altre projecte | `rosmarops` dins d'un document de 9xADN |

Els termes surten **només dels títols** a la v1, no del cos del text: és el que permet no pujar el text i és prou explicable. Si a la prova queda massa pobre, la versió següent pot afegir el cos, però sempre extret a l'ordinador d'Albert.

### 3.2 Puntuació

Mateix estil que la curiositat ([02 §3.3](02_motor_exploracio.md#33-puntuació)): enters, desglossament i desempat amb llavor registrada (CTO15, §5.2).

```
pont(A, B, x) = ( w_rar · raresa(x)            // l'element apareix en pocs projectes i pocs documents
                + w_esp · especificitat(x)      // terme llarg o dependència concreta > terme genèric
                + w_dis · distància(A, B)       // A i B no s'esmenten mai l'un a l'altre
                + w_nov · novetat(x, mostrats)  // no s'ha mostrat abans un pont amb x
                + w_pref · preferència(feedback)
                − w_eco · eco(x) ) / 100        // §5
```

- `raresa`: 100 si l'element és en exactament 2 projectes i en pocs documents; baixa com més se n'hi trobi.
- `distància`: 100 si cap document d'A esmenta B ni al revés (camp `Refs`); 0 si ja hi ha una referència creuada. Un pont que ja està escrit no és un pont nou.
- Porta de qualitat: es descarten els termes de la llista d'exclusió (genèrics com `readme`, `install`, `todo`, `test`), els elements d'un sol projecte i els parells de documents del **mateix** projecte.
- Condició de troballa: el total supera `LlindarPont`, i com a mínim un dels dos extrems **no és 9xADN** (§5).
- Pesos derivats de l'ADN com a la curiositat (Curiositat → `w_nov`, Especialització → `w_esp`, Prudència → `w_eco`), amb fórmules a les regles del pack. L'experiència pròpia (CTO12) és de la curiositat i aquí no s'aplica a la v1.

### 3.3 La troballa: camí i fonts

Exemple inventat:

```
[pol·linització] troballa 7 · pont UXM ↔ RosmarOps per «cua de treballs»
  UXM        uxm/docs/arquitectura.md · secció «Cua de treballs» (l. 40) · blob 3f2a…
  RosmarOps  rosmarops/docs/workers.md · secció «Cua de treballs i reintents» (l. 12) · blob 9c1e…
  per què    raresa 90 (2 de 4 projectes, 2 documents) · distància 100 (cap dels dos esmenta l'altre)
             novetat 100 · eco 0 · total 71 ≥ llindar 55
```

Si un dels extrems és 9xADN, la frase canvia (d'una taula fixa, sense IA): «A RosmarOps hi ha una secció sobre X; a 9xADN en tens una sobre Y que hi comparteix Z. Potser hi ha alguna cosa a aprofitar.» És un suggeriment per llegir, no una tasca.

## 4. Mètrica: és nou per a Albert?

Dues mesures separades, com mana la D12:

| Mesura | Què és | Tipus |
|---|---|---|
| **Novetat estructural** | Al moment de la troballa: cap dels dos projectes esmenta l'altre, l'element no s'ha mostrat mai i no és eco. Surt al desglossament | Capacitat (T) |
| **Novetat per a Albert** | De les troballes que Albert respon, la part que **no** marca com a `ja_ho_sabia`. Les respostes són les mateixes que ja existeixen (`segueix`, `guarda`, `per_aqui_no`, `ja_ho_sabia`), sense cap tipus nou. Les troballes sense resposta es compten a part i no hi entren | Valor (V) |

L'informe del pack mostra cada setmana: troballes, respostes, novetat per a Albert, i quantes de les que el Xen considerava noves Albert ja sabia. Si després de 10 troballes respostes més de la meitat són `ja_ho_sabia`, ho porto a Albert abans de tocar res: vol dir que la distància o la raresa no mesuren el que ell no sap.

## 5. Que el bucle amb 9xADN no es retroalimenti

El risc: el Xen llegeix 9xADN, que és el projecte on viu el mateix Xen. Si Albert copia una idea d'una troballa a 9xADN, la setmana següent el Xen la torna a veure i la pot prendre com un pont nou. Amb el temps, els ponts serien ecos del mateix Xen. I un suggeriment sobre les regles del Xen seria, a la pràctica, el Xen canviant-se a si mateix a través d'Albert.

Defenses, totes deterministes i comprovables:

1. **Cap escriptura.** Sense credencials al VPS (opció A), sense port d'escriptura i amb una prova d'arquitectura: l'adaptador `corpus` només obre fitxers en lectura.
2. **Un extrem fora de 9xADN.** No hi ha ponts 9xADN ↔ 9xADN. Tot pont ha de tenir l'evidència principal en un altre projecte.
3. **Quarantena de l'eco.** El pack recorda els elements de cada troballa que ha mostrat (és al seu diari). Un element que apareix a 9xADN **per primer cop en una instantània posterior** a una troballa que el mostrava queda marcat com a eco: no compta com a prova a 9xADN. Només compta si ja era en un altre projecte abans de la troballa. Tot surt de l'ordre de les instantànies, sense rellotge.
4. **Fora del que el Xen fa servir per decidir.** De 9xADN no s'exporten mai les regles i el codi dels packs (`explore/`, `packs/`, `app/`, `adapter/`), ni aquest document, ni els informes del Xen. Un pont que toca documents sobre el Xen (per exemple `docs/tech/`) surt marcat com a «sobre mi mateix» i va a Albert com qualsevol troballa. Mai entra sol a les regles.
5. **Fre.** Si en un cicle més del 30 % dels candidats que superen la porta són eco, el pack escriu `sense_troballa` amb motiu `eco` i l'amfitrió el posa en pausa (`pausa`, motiu `eco`, al registre de la CTO15). Albert el pot reprendre.

## 6. Privacitat: les dades al VPS

Amb l'opció A, el que viu al VPS són els títols de secció, les paraules clau, les dependències, els identificadors de decisió, els noms de fitxer i els hashes. No hi ha text, ni claus, ni dades de clients. Tot i així, els títols i els noms ja diuen de què van els projectes.

| Risc | Què passa | Mesura | Risc que queda |
|---|---|---|---|
| Algú entra al VPS | Llegeix els resums dels quatre projectes | Carpeta del servei amb permisos 0700 (doc 14), cap clau dels projectes al VPS, només SSH amb clau | Veuria de què tracten els projectes, no el contingut |
| El proveïdor del VPS i les seves còpies | Els resums són a les seves instantànies | VPS a la UE (doc 14). Els resums són mínims | Igual que la resta del diari (excepció de la CTO4 v2) |
| Secrets o dades personals en un títol | Pujarien al VPS | Llista d'exclusió, filtre de termes, `--revisa` abans d'enviar | Un secret escrit com a títol normal; per això la revisió d'Albert |
| Còpia diària i `.9x` | Els resums viatgen a l'ordinador d'Albert i dins la còpia | El `.9x` va xifrat (CTO16); la còpia va per SSH | Cap de nou |
| Dades de tercers dels projectes | Es podrien colar en un document | El manifest no pot incloure carpetes de dades; només documentació i dependències | Depèn que el manifest sigui correcte |

**Excepció de memòria local.** La CTO4 v2 permet guardar el diari al VPS «només per a aquesta prova». Aquest pack hi afegiria dades d'altres projectes d'Albert. Cal que Albert digui explícitament que l'excepció també les cobreix (és a CTO17.3).

## 7. CTO17 · Decisions

| Part | Pregunta | Recomanació |
|---|---|---|
| **CTO17.1** | Com arriben els projectes al Xen? | Opció A: resum sense text, fet a l'ordinador d'Albert i empès al VPS. Port nou `Corpus` al catàleg tancat (CTO14 §8), adaptador `corpus` de només lectura. **Cap xarxa nova al VPS; la CTO2 no canvia** |
| **CTO17.2** | Com troba els ponts? | Elements rars compartits entre dos projectes que no s'esmenten entre ells, amb puntuació entera i camí complet; termes només dels títols a la v1; sense IA ni Wikidata |
| **CTO17.3** | Privacitat i bucle | Les cinc defenses de la §5 i les mesures de la §6. Ampliar l'excepció de la CTO4 v2 als resums dels projectes, només per a aquest pack i aquesta prova |

**Alternatives a CTO17.2** que he descartat:

| Opció | Per què no |
|---|---|
| Enllaçar els termes amb entitats de Wikidata | Enviaria paraules dels projectes privats a Wikidata |
| IA o similitud semàntica (*embeddings*) | La IA triaria el pont (contra CTO7 i D11) i el text hauria de sortir de l'ordinador d'Albert |
| Termes de tot el text, no només dels títols | Molt més soroll i obligaria a pujar molt més contingut. Pot venir després, extret a casa |

**Condició per revisar.** Si la novetat per a Albert queda per sota del 50 % després de 10 troballes respostes, o si el fre d'eco salta dues setmanes seguides, torna a Albert abans de canviar cap regla.

## 8. Proves

Totes sobre un fixture sintètic etiquetat (`testdata/corpus/quatre-projectes-v1/`) amb quatre projectes inventats:

| Prova | Criteri |
|---|---|
| **P1 · Ponts plantats** | El fixture té 5 ponts plantats i 20 elements de soroll. Amb `Seed` 1–30, els 5 ponts surten abans que cap element de soroll en ≥ 25 de 30 |
| **P2 · Ja escrit no és nou** | Un pont entre dos projectes que ja s'esmenten té distància 0 i no supera el llindar |
| **P3 · Secrets** | Un fitxer `.env`, un títol amb una clau falsa i un correu plantats no arriben a la instantània |
| **P4 · Eco** | Un element que entra a 9xADN després d'una troballa que el mostrava no torna a sortir com a pont; si l'eco supera el 30 %, el pack es posa en pausa |
| **P5 · Sense escriptura** | Prova d'arquitectura: l'adaptador `corpus` no importa res que pugui escriure fora de la carpeta temporal de proves ni obrir xarxa |
| **P6 · Determinisme** | Mateix commit ⇒ mateixa instantània byte a byte. Mateixes instantànies ⇒ mateix diari. `verify` ho comprova |
| **P7 · Conformitat** | Passa la bateria `pack/packtest` de la CTO14 (cada esdeveniment s'explica, pressupost 0 peticions HTTP) |

Són proves de capacitat (T). La mesura de valor (V) és la novetat per a Albert amb els seus projectes reals.

## 9. Encaix al calendari

No entra a l'sprint. Depèn de l'endoll dels packs (PK1 i PK2).

| Increment | Què | Proves | Depèn de |
|---|---|---|---|
| PP1 · Eina d'exportació | `cmd/xen-corpus`: manifest, filtres, extracció, `--revisa`, instantània canònica. Corre a l'ordinador d'Albert | P3, P6 (exportació) | CTO17.1, CTO17.3 |
| PP2 · Pack i adaptador | `packs/pollinitzacio`, port `Corpus`, `adapter/corpus` (només lectura), puntuació, eco, fre | P1, P2, P4, P5, P6, P7 | PK2, PP1, CTO17.2 |
| PP3 · Al VPS | Carpeta d'entrada al VPS, ordre `rsync` d'Albert, activació del pack al registre | Primera troballa real i informe setmanal | PP2 |

## 10. Fora d'aquesta proposta

Lectura directa de GitHub (opció B), IA de qualsevol mena, termes del cos del text, crear incidències o PR a partir de troballes, packs que llegeixin les troballes d'aquest (lectura entre packs, CTO14 §4.6), altres persones o projectes que no siguin d'Albert, i com es presenten les troballes a la persona (marca i UX).
