# Dades reals d'«Avui»

Lectura del motor real, 23/12/2026, de repositoris públics de l'Albert. És exactament el JSON que rep l'app a `GET /api/xen/avui` amb la PR del motor.

- `avui-3-projectes.json`: masover, rosmarops i rosmarops-web, amb una troballa.
- `avui-1-projecte-sense-res.json`: 9xadn-web, sense res per proposar.

| Camp | Què és |
|---|---|
| `trets` | Els nou trets, de 0 a 100. Fixos des del naixement: sempre els mateixos per a cada organisme |
| `estat` | `troballes`, `res`, `sense_cicle`, `pausa` |
| `per_fer`, `troballes[]` | El que es proposa: `titol`, `assumpte` (títol de la PR o l'issue), `perque`, `enllacos`, `accio`, `resposta`, `data` si és d'un altre dia |
| `arreglades[]` | Troballes que l'última lectura demostra que ja no hi són |
| `fitxes[].activitat[]` | Commits de cada un dels últims 7 dies. `sencer: false` vol dir que en pot tenir més |
| `fitxes[].commits` | Total en 7 dies. `mes: true` vol dir «o més» |
| `fitxes[].ci[]` | Cada workflow: `falla`, `des_de` i `historia[]`, fins a 10 execucions amb `data` i `falla`, de la més antiga a la més nova |
| `fitxes[].pr`, `pr_obertes[]` | Total, i fins a 10 amb `titol`, `dies` sense moure's i `esborrany` |
| `fitxes[].issues` | Issues oberts. Hi falta quan no es pot saber |
| `fitxes[].canvis[]`, `canvis_des` | Què ha canviat des de la lectura anterior. El primer dia és buit |
| `fitxes[].vigila[]` | El que encara no és una troballa i què ho faria |

**Compte:**
- La lectura agafa 30 commits. En un repositori molt actiu només cobreix un dia o dos: els altres dies tenen `n: 0` i `sencer: false`. No s'hi pot dibuixar «zero».
- El primer dia es llegeixen tots els projectes. Des del segon, un cada dia: `fitxes[].data` diu de quin dia és cada lectura.
- `titol`, `assumpte` i `nom` de les fitxes són text de fora: només amb `textContent`.
- No hi ha noms de persones, missatges de commit ni hores.
