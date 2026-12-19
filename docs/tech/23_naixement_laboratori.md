# 23 · D'on surt el Life del Xen del dia 6 · naixement de laboratori (CTO39)

19/12/2026 · CTO (Claude) · Estat: **proposta**. Albert ha de decidir la CTO39. Afecta la PR 54 (B5) **abans de fusionar-la**, perquè toca el format del diari, que es congela (CTO13).

## 1. Què hi ha avui

- `xen-run new --life FILE` necessita un **Life v1 en JSON pla** (`core.Parse`): `ID`, `Name`, `Born`, `DNA` (9 valors), `Interests` (3) i `Events`. Del Life, el diari només en copia l'`ID` i l'`ADN`.
- **La PWA no hi serveix:**
  - només exporta la còpia xifrada `individu.9x` (`9X01`), i cap ordre en Go la sap obrir;
  - l'ADN surt per defecte d'uns valors fixos (`80, 65, 75…`). Només és aleatori si es prem «ADN aleatori», i després els controls el deixen retocar. Això va contra la MARCA3 (l'ADN surt a l'atzar i no es tria);
  - adaptar-la vol dir tocar la UI, que és en pausa (D13) i no és del CTO.
- **No hi ha cap ordre que faci néixer un Xen sense un Life fet a fora**, i el diari no diu com va néixer.

## 2. CTO39 · Naixement de laboratori al VPS

| Opció | Pros | Contres |
|---|---|---|
| A · Fer el naixement a la PWA i afegir-hi una exportació en clar | És el naixement «de producte» | Toca la UI en pausa (D13) i la marca. Cal desxifrar o exportar en clar, i treure el retoc manual de l'ADN. No hi arriba per al dia 6 |
| B · **Ordre `xen-run neix` al VPS**: sorteja l'ADN, escriu el Life i crea el Xen en un sol pas, i el diari ho diu | Compleix la MARCA3 per construcció. No toca la UI. Petit (mig dia com a molt) | Canvia el format del diari: ha d'entrar a la PR 54, abans de congelar |
| C · Fer el Life a mà (JSON amb valors aleatoris d'algun lloc) | Res a programar | L'ADN no queda demostrablement sortejat ni registrat. El diari no diu res |

**Recomanació: B.** Concretament:

1. **`xen-run neix --data DIR --name NOM --rules v2`**:
   - sorteja els 9 valors de l'ADN i els 3 interessos amb `crypto/rand`, cadascun uniforme entre 0 i 100 (com el botó «ADN aleatori» de la PWA);
   - `ID` UUID v4 nou i `Born` = dia UTC del rellotge del sistema;
   - escriu `DIR/<XenID>/life.json` (0600) i crea el diari amb aquest Life, en una sola operació. Si falla a mitges, no deixa res;
   - escriu per la sortida l'`ID` i l'ADN sortejat.
2. **No es torna a sortejar (MARCA3):**
   - `neix` no té cap opció per donar o retocar l'ADN, ni cap llavor;
   - es nega a fer res si `DIR` ja té algun Xen (codi `exists`). Si se'n vol un altre, cal buidar la carpeta a mà, i això queda fora del programa i a la vista.
3. **El diari diu que és un naixement de laboratori.** Camp nou a la capçalera, `Trajectory.Birth`:
   - `"laboratori"`: nascut amb `xen-run neix`;
   - `"life"`: nascut amb `xen-run new` a partir d'un Life extern (el que hi havia fins ara).

   És obligatori, forma part de la capçalera (no es pot canviar després) i surt a `show`. Els vectors congelats de la CTO13 es regeneren amb el camp abans de fusionar la PR 54. Les regles i els seus hashos no canvien.
4. **Còpia fora del VPS:** `life.json` és dins de la carpeta del Xen. Per tant, la còpia diària de les 06:00 UTC (runbook §7) el porta al portàtil cada dia, a `C:\Users\<tu>\9xadn-copies`, durant 60 dies. A més, el primer dia, desa'n una còpia a part (per exemple, al gestor de contrasenyes com a nota segura), perquè no depengui de la rotació de 60 dies.

**Fora:** la PWA, la importació del Life a la PWA i el `.9x` v2 (B6).

## 3. Encàrrec per al Builder (afegit a l'encàrrec 10, a la PR 54)

1. `Trajectory.Birth` (`laboratori` | `life`), obligatori, validat a `Replay` i mostrat a `show`.
2. `xen-run neix` tal com diu la secció 2, amb proves:
   - surt un ADN dins del rang, i dues execucions en carpetes diferents donen ADN diferents;
   - es nega a fer-ho dues vegades a la mateixa carpeta;
   - si es talla a mitges, no queda res escrit;
   - el `life.json` escrit el llegeix `core.Parse` i té el mateix ADN que el diari;
   - no hi ha cap opció que deixi donar l'ADN.
3. `xen-run new` posa `Birth: "life"`.
4. Vectors CTO13 regenerats amb `Birth` i SHA-256 nous, en el mateix commit.
5. Runbook §10, pas 6: `neix` en lloc de `new` (ho faig jo a la PR 55 quan Albert ho aprovi).

Decisions a partir de BUILDER117.
