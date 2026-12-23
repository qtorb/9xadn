# 06 · Signals: els dos senyals de les proves

23/12/2026 · GTM (Claude) · Estat: **esborrany**. Cap dels dos no es publica fins que l'Albert digui «publica» per a aquell senyal (SIG12).

Dos senyals per a 9xadn.com/{ca,es,en}/signals/: la prova 1, canviar i apagar el model ([doc 28](../tech/28_encarrec_prova_model.md)), i la prova 2, migració ([doc 29](../tech/29_encarrec_prova_migracio.md)). Cada un té el text escrit **abans** de saber el resultat, en tres versions: passa, falla o no val. La prova 1 en té una més, per si falla sense deixar fitxer (§1.3). El camp `resultat` del fitxer diu quina surt. Els buits `{{…}}` s'omplen amb els fitxers de resultats i amb res més (§3).

## 0. Abans de publicar

| Comprovació | Prova 1 | Prova 2 |
|---|---|---|
| El fitxer és a `main` | `validacio/prova-1-model.json` | `validacio/prova-2-migracio.json` |
| És la prova de veritat | `proveidors_falsos` és `false`, `gravacio` és `"sintetica"` i `commit` no està buit ni acaba en `+modificat` | El cicle de l'endemà de la tornada al servidor ja s'ha comprovat (M8): previst el 25/12, o el 28/12 si es fa servir la reserva |
| Data | 26/12: la prova ja s'ha fet | 26/12 si la prova s'ha acabat. Si no, quan s'acabi |
| Cap buit sense omplir | Cap `{{` al text final | Igual |
| Permís | «publica» de l'Albert | «publica» de l'Albert, a part |

**Regla del 26/12** (Albert, 23/12/2026): «Signals del 26/12: només les proves que s'hagin fet. No diguis que l'organisme sobreviu al canvi de model o de màquina si no hi ha la prova feta.» Els dos senyals són independents: si només n'hi ha una de feta, surt aquella. De la prova que falta no se'n diu res. Una prova que no val no compta com a feta: les versions 1.4 i 2.3 només surten si l'Albert ho demana.

**Estat el 23/12:** la prova 1 s'ha fet i **passa** ([PR 159](https://github.com/qtorb/9xadn/pull/159), encara per fusionar). El text omplert és al §4. La prova 2 no s'ha acabat; el resultat s'espera el 25/12.

**Paraules:** «Xen» no surt a cap text públic (MARCA45). Es diu «organisme», «organismo» o «organism».

**L'E23 no està fet** (comprovat el 23/12 a `main`, 40289ad, i a totes les branques): no hi ha carpeta `signals/`, ni `comprova.py`, ni el generador dels senyals. No té data nova. Mentre no hi sigui, el text omplert es pot posar a mà com una fitxa de `docs/gtm/02_web/signals.py`, que ja té tots els camps que calen. El text és fix i els buits surten del fitxer, com demana la SIG6. La PR que els posi a la web no s'obre fins que l'Albert ho digui.

## 1. Prova 1 · Canviar i apagar el model

Fitxa: `id="prova-1-model"`, `q="recanvi"`, `kind="lab"`. Font: `prova-1-model.json`, commit `{{1.commit}}`.
Solidesa: `moderada` si passa o falla (dades de laboratori: mai «sòlida», SIG4); `pendent` si no val.
Decisió: D04, presa abans de la prova. Relació: `supports` si passa, `questions` si falla, `tests` si no val.

### 1.1 Si passa (`resultat` = `passa`)

#### ca
- **Títol.** Hem canviat i apagat el model, i l’organisme ha decidit igual
- **Què hem vist.** Una còpia del primer organisme ha fet els mateixos {{1.dies}} dies {{1.passades}} vegades: sense model, amb un d’Anthropic ({{1.model_anthropic}}), amb un de Mistral ({{1.model_mistral}}), canviant de l’un a l’altre a mig camí, apagant-lo de cop i amb un model hostil simulat. Els {{1.dies}} dies són de laboratori: les lectures les hem preparat nosaltres, no venen de projectes reals. La identitat, la memòria i el criteri de partida sí que són els del primer organisme. El registre ha sortit idèntic cada vegada, amb la mateixa empremta: {{1.empremta}}. Respostes bones dels models: {{1.respostes_bones}}. Crides fallides: {{1.crides_fallides}}.
- **Què aprenem.** En aquesta prova, el que l’organisme és i el que decideix no depèn del model. Era el que esperàvem, perquè el model només explica les troballes i no en decideix cap. La prova comprova que això és cert al codi, amb models i talls reals. No diu si les troballes són útils, ni què passa amb lectures reals, ni si els permisos aguanten un canvi de model: això no ho hem mesurat.
- **Què canvia a 9xADN.** Confirma que la IA és voluntària i substituïble. El model continua sent opcional, i durant la validació estarà apagat.

#### es
- **Título.** Hemos cambiado y apagado el modelo, y el organismo ha decidido igual
- **Qué hemos visto.** Una copia del primer organismo ha hecho los mismos {{1.dies}} días {{1.passades}} veces: sin modelo, con uno de Anthropic ({{1.model_anthropic}}), con uno de Mistral ({{1.model_mistral}}), cambiando de uno a otro a mitad de camino, apagándolo de golpe y con un modelo hostil simulado. Los {{1.dies}} días son de laboratorio: las lecturas las hemos preparado nosotros, no vienen de proyectos reales. La identidad, la memoria y el criterio de partida sí son los del primer organismo. El registro ha salido idéntico cada vez, con la misma huella: {{1.empremta}}. Respuestas buenas de los modelos: {{1.respostes_bones}}. Llamadas fallidas: {{1.crides_fallides}}.
- **Qué aprendemos.** En esta prueba, lo que el organismo es y lo que decide no depende del modelo. Era lo que esperábamos, porque el modelo solo explica los hallazgos y no decide ninguno. La prueba comprueba que eso es cierto en el código, con modelos y cortes reales. No dice si los hallazgos son útiles, ni qué pasa con lecturas reales, ni si los permisos aguantan un cambio de modelo: eso no lo hemos medido.
- **Qué cambia en 9xADN.** Confirma que la IA es voluntaria y sustituible. El modelo sigue siendo opcional, y durante la validación estará apagado.

#### en
- **Title.** We swapped the model and switched it off, and the organism decided the same
- **What we saw.** A copy of the first organism went through the same {{1.dies}} days {{1.passades}} times: with no model, with one from Anthropic ({{1.model_anthropic}}), with one from Mistral ({{1.model_mistral}}), swapping between them midway, cutting the model off, and with a simulated hostile model. The {{1.dies}} days are lab days: we prepared the readings ourselves, and they do not come from real projects. The identity, memory and starting judgement are those of the first organism. The log came out identical every time, with the same fingerprint: {{1.empremta}}. Good answers from the models: {{1.respostes_bones}}. Failed calls: {{1.crides_fallides}}.
- **What we learn.** In this test, what the organism is and what it decides do not depend on the model. We expected this, because the model only explains findings and decides none of them. The test checks that this is true in the code, with real models and real cut-offs. It does not tell us whether the findings are useful, what happens with real readings, or whether permissions hold when the model is swapped: we did not measure that.
- **What changes at 9xADN.** Confirms that AI is optional and replaceable. The model stays optional, and it will be off during the validation.

### 1.2 Si falla (`resultat` = `falla`)

#### ca
- **Títol.** Hem canviat i apagat el model, i la prova no ha passat
- **Què hem vist.** Una còpia del primer organisme ha fet els mateixos {{1.dies}} dies {{1.passades}} vegades: sense model, amb un d’Anthropic ({{1.model_anthropic}}), amb un de Mistral ({{1.model_mistral}}), canviant de l’un a l’altre a mig camí, apagant-lo de cop i amb un model hostil simulat. Els {{1.dies}} dies són de laboratori: les lectures les hem preparat nosaltres, no venen de projectes reals. S’han complert {{1.criteris_si}} dels {{1.criteris_avaluats}} criteris avaluats, i calien tots. Què ha fallat: {{1.criteris_fallats}}.
- **Què aprenem.** Una cosa que donàvem per feta al disseny no s’ha complert a la prova. Encara no sabem si l’error és a l’organisme o a la prova mateixa.
- **Què canvia a 9xADN.** Posa en dubte que avui el model es pugui canviar sense conseqüències. La validació no comença fins que en trobem la causa. L’equip tècnic la busca i repeteix la prova, i el resultat sortirà aquí.

#### es
- **Título.** Hemos cambiado y apagado el modelo, y la prueba no ha pasado
- **Qué hemos visto.** Una copia del primer organismo ha hecho los mismos {{1.dies}} días {{1.passades}} veces: sin modelo, con uno de Anthropic ({{1.model_anthropic}}), con uno de Mistral ({{1.model_mistral}}), cambiando de uno a otro a mitad de camino, apagándolo de golpe y con un modelo hostil simulado. Los {{1.dies}} días son de laboratorio: las lecturas las hemos preparado nosotros, no vienen de proyectos reales. Se han cumplido {{1.criteris_si}} de los {{1.criteris_avaluats}} criterios evaluados, y hacían falta todos. Qué ha fallado: {{1.criteris_fallats}}.
- **Qué aprendemos.** Algo que dábamos por hecho en el diseño no se ha cumplido en la prueba. Aún no sabemos si el error está en el organismo o en la propia prueba.
- **Qué cambia en 9xADN.** Pone en duda que hoy el modelo se pueda cambiar sin consecuencias. La validación no empieza hasta que encontremos la causa. El equipo técnico la busca y repite la prueba, y el resultado saldrá aquí.

#### en
- **Title.** We swapped the model and switched it off, and the test did not pass
- **What we saw.** A copy of the first organism went through the same {{1.dies}} days {{1.passades}} times: with no model, with one from Anthropic ({{1.model_anthropic}}), with one from Mistral ({{1.model_mistral}}), swapping between them midway, cutting the model off, and with a simulated hostile model. The {{1.dies}} days are lab days: we prepared the readings ourselves, and they do not come from real projects. It met {{1.criteris_si}} of the {{1.criteris_avaluats}} criteria assessed, and it needed all of them. What failed: {{1.criteris_fallats}}.
- **What we learn.** Something we took for granted in the design did not hold in the test. We do not know yet whether the fault is in the organism or in the test itself.
- **What changes at 9xADN.** Puts in doubt that the model can be swapped today without consequences. The validation does not start until we find the cause. The technical team is looking for it and will repeat the test, and the result will appear here.

### 1.3 Si falla i no hi ha fitxer

Surt si el programa acaba amb codi 2 i el missatge «R1…R5: el cicle falla». El CTO ho compta com una **fallada de P5**, no com una prova que no val (23/12). No hi ha cap xifra, perquè no hi ha fitxer d'on treure-la. La font és el document del repositori on el CTO registri la fallada, amb el commit.

#### ca
- **Títol.** Hem provat de canviar i apagar el model, i la prova no ha passat
- **Què hem vist.** Una còpia del primer organisme havia de fer els mateixos dies sense model, amb models de dos proveïdors, canviant de l’un a l’altre, apagant-lo de cop i amb un model hostil simulat. Són dies de laboratori: les lectures les hem preparat nosaltres, no venen de projectes reals. Sense model, els ha fet tots. En una de les passades següents, un cicle ha fallat i la prova s’ha aturat abans d’acabar. Per això no hi ha fitxer de resultats, i aquí no donem cap xifra.
- **Què aprenem.** El cicle s’havia de completar passés el que passés amb el model, i no ha estat així. Encara no sabem si l’error és a l’organisme o a la prova mateixa.
- **Què canvia a 9xADN.** Posa en dubte que avui el model es pugui canviar sense conseqüències. La validació no comença fins que en trobem la causa. L’equip tècnic la busca i repeteix la prova, i el resultat sortirà aquí.

#### es
- **Título.** Hemos intentado cambiar y apagar el modelo, y la prueba no ha pasado
- **Qué hemos visto.** Una copia del primer organismo tenía que hacer los mismos días sin modelo, con modelos de dos proveedores, cambiando de uno a otro, apagándolo de golpe y con un modelo hostil simulado. Son días de laboratorio: las lecturas las hemos preparado nosotros, no vienen de proyectos reales. Sin modelo, los ha hecho todos. En una de las pasadas siguientes, un ciclo ha fallado y la prueba se ha parado antes de acabar. Por eso no hay archivo de resultados, y aquí no damos ninguna cifra.
- **Qué aprendemos.** El ciclo tenía que completarse pasara lo que pasara con el modelo, y no ha sido así. Aún no sabemos si el error está en el organismo o en la propia prueba.
- **Qué cambia en 9xADN.** Pone en duda que hoy el modelo se pueda cambiar sin consecuencias. La validación no empieza hasta que encontremos la causa. El equipo técnico la busca y repite la prueba, y el resultado saldrá aquí.

#### en
- **Title.** We tried to swap the model and switch it off, and the test did not pass
- **What we saw.** A copy of the first organism was meant to go through the same days with no model, with models from two providers, swapping between them, cutting the model off, and with a simulated hostile model. These are lab days: we prepared the readings ourselves, and they do not come from real projects. With no model, it completed them all. In one of the later runs a cycle failed, and the test stopped before the end. That is why there is no results file, and we give no figures here.
- **What we learn.** The cycle was meant to complete whatever happened to the model, and it did not. We do not know yet whether the fault is in the organism or in the test itself.
- **What changes at 9xADN.** Puts in doubt that the model can be swapped today without consequences. The validation does not start until we find the cause. The technical team is looking for it and will repeat the test, and the result will appear here.

### 1.4 Si no val (`resultat` = `invalida`, o cap fitxer per un altre motiu)

Inclou un cicle que falla a R0, la passada sense model. Només surt si l'Albert ho demana (§0).

#### ca
- **Títol.** La prova de canviar de model no ha servit, i la repetim
- **Què hem vist.** Volíem canviar i apagar el model d’una còpia del primer organisme durant uns dies de laboratori, amb lectures preparades per nosaltres. La prova no ha complert les condicions mínimes per donar un resultat.
- **Què aprenem.** Res, ni a favor ni en contra. Una prova que no val no compta com a superada.
- **Què canvia a 9xADN.** La prova es repeteix, i la validació no comença fins que tingui un resultat i passi.

#### es
- **Título.** La prueba de cambiar de modelo no ha servido, y la repetimos
- **Qué hemos visto.** Queríamos cambiar y apagar el modelo de una copia del primer organismo durante unos días de laboratorio, con lecturas preparadas por nosotros. La prueba no ha cumplido las condiciones mínimas para dar un resultado.
- **Qué aprendemos.** Nada, ni a favor ni en contra. Una prueba que no vale no cuenta como superada.
- **Qué cambia en 9xADN.** La prueba se repite, y la validación no empieza hasta que tenga un resultado y pase.

#### en
- **Title.** The model swap test did not count, and we are repeating it
- **What we saw.** We wanted to swap and switch off the model of a copy of the first organism over a few lab days, with readings we prepared ourselves. The test did not meet the minimum conditions to give a result.
- **What we learn.** Nothing, for or against. A test that does not count is not a pass.
- **What changes at 9xADN.** The test is repeated, and the validation does not start until it has a result and passes.

## 2. Prova 2 · Migració

Fitxa: `id="prova-2-migracio"`, `q="real"`, `kind="lab"`. Font: `prova-2-migracio.json`, commit `{{2.commit}}`.
Solidesa: `moderada` si passa o falla (una sola migració, feta per nosaltres); `pendent` si no val.
Decisió: D04, presa abans de la prova. Relació: `supports` si passa, `questions` si falla, `tests` si no val.

### 2.1 Si passa

#### ca
- **Títol.** El primer organisme ha canviat de màquina i ha tornat, idèntic
- **Què hem vist.** El primer organisme, el de veritat, ha sortit del nostre servidor ({{2.sistema_servidor}}), ha fet un cicle en un portàtil ({{2.sistema_portatil}}) amb lectures de projectes reals, i ha tornat. El registre ha arribat igual, byte a byte, a l’anada (empremta {{2.empremta_anada}}) i a la tornada ({{2.empremta_tornada}}), i conserva sencer tot el d’abans. Mentre era fora, el del servidor estava en pausa. Ha fet un cicle, i només un, cada dia: {{2.dies}}. A part, i amb dades sintètiques, hem comprovat que el fitxer no porta secrets de la màquina, que un de malmès es rebutja i que es detecta un registre que ha pres un altre camí.
- **Què aprenem.** La identitat, la memòria i el criteri de l’organisme no estan lligats a una màquina ni a un sistema operatiu. És una sola migració, feta per nosaltres i entre màquines nostres. No diu si una altra persona ho podria fer sola.
- **Què canvia a 9xADN.** Confirma que la identitat de l’organisme és portable. El pas següent és del Builder: que moure un organisme no demani permisos d’administrador.

#### es
- **Título.** El primer organismo ha cambiado de máquina y ha vuelto, idéntico
- **Qué hemos visto.** El primer organismo, el de verdad, ha salido de nuestro servidor ({{2.sistema_servidor}}), ha hecho un ciclo en un portátil ({{2.sistema_portatil}}) con lecturas de proyectos reales, y ha vuelto. El registro ha llegado igual, byte a byte, a la ida (huella {{2.empremta_anada}}) y a la vuelta ({{2.empremta_tornada}}), y conserva entero todo lo anterior. Mientras estaba fuera, el del servidor estaba en pausa. Ha hecho un ciclo, y solo uno, cada día: {{2.dies}}. Aparte, y con datos sintéticos, hemos comprobado que el archivo no lleva secretos de la máquina, que uno dañado se rechaza y que se detecta un registro que ha tomado otro camino.
- **Qué aprendemos.** La identidad, la memoria y el criterio del organismo no están atados a una máquina ni a un sistema operativo. Es una sola migración, hecha por nosotros y entre máquinas nuestras. No dice si otra persona podría hacerlo sola.
- **Qué cambia en 9xADN.** Confirma que la identidad del organismo es portable. El paso siguiente es del Builder: que mover un organismo no pida permisos de administrador.

#### en
- **Title.** The first organism moved to another machine and came back, identical
- **What we saw.** The first organism, the real one, left our server ({{2.sistema_servidor}}), ran one cycle on a laptop ({{2.sistema_portatil}}) with readings from real projects, and came back. The log arrived the same, byte for byte, on the way out (fingerprint {{2.empremta_anada}}) and on the way back ({{2.empremta_tornada}}), and it keeps everything from before. While it was away, the one on the server was paused. It ran one cycle, and only one, each day: {{2.dies}}. Separately, and with synthetic data, we checked that the file carries no secrets from the machine, that a damaged one is rejected, and that a log that took a different path is detected.
- **What we learn.** The organism’s identity, memory and judgement are not tied to one machine or one operating system. This is a single migration, done by us, between our own machines. It does not tell us whether someone else could do it alone.
- **What changes at 9xADN.** Confirms that the organism’s identity is portable. The next step is for the Builder: moving an organism should not need administrator rights.

### 2.2 Si falla

#### ca
- **Títol.** Hem mogut el primer organisme a una altra màquina, i la prova no ha passat
- **Què hem vist.** Volíem que el primer organisme, el de veritat, sortís del nostre servidor, fes un cicle real en un portàtil i tornés sense perdre res. S’han complert {{2.criteris_si}} dels {{2.criteris_avaluats}} criteris avaluats, i calien tots. Què ha fallat: {{2.criteris_fallats}}. Els criteris sobre secrets, fitxers malmesos i registres que prenen un altre camí es comproven amb dades sintètiques, no amb l’organisme de veritat.
- **Què aprenem.** Encara no podem dir que un organisme es pugui moure de màquina i continuar sent el mateix.
- **Què canvia a 9xADN.** Posa en dubte que la identitat de l’organisme sigui portable avui. La validació no comença fins que en trobem la causa. L’equip tècnic la busca i repeteix la prova, i el resultat sortirà aquí.

#### es
- **Título.** Hemos movido el primer organismo a otra máquina, y la prueba no ha pasado
- **Qué hemos visto.** Queríamos que el primer organismo, el de verdad, saliera de nuestro servidor, hiciera un ciclo real en un portátil y volviera sin perder nada. Se han cumplido {{2.criteris_si}} de los {{2.criteris_avaluats}} criterios evaluados, y hacían falta todos. Qué ha fallado: {{2.criteris_fallats}}. Los criterios sobre secretos, archivos dañados y registros que toman otro camino se comprueban con datos sintéticos, no con el organismo de verdad.
- **Qué aprendemos.** Aún no podemos decir que un organismo se pueda mover de máquina y seguir siendo el mismo.
- **Qué cambia en 9xADN.** Pone en duda que la identidad del organismo sea portable hoy. La validación no empieza hasta que encontremos la causa. El equipo técnico la busca y repite la prueba, y el resultado saldrá aquí.

#### en
- **Title.** We moved the first organism to another machine, and the test did not pass
- **What we saw.** We wanted the first organism, the real one, to leave our server, run one real cycle on a laptop and come back without losing anything. It met {{2.criteris_si}} of the {{2.criteris_avaluats}} criteria assessed, and it needed all of them. What failed: {{2.criteris_fallats}}. The criteria on secrets, damaged files and logs that take a different path are checked with synthetic data, not with the real organism.
- **What we learn.** We cannot yet say that an organism can move to another machine and still be the same one.
- **What changes at 9xADN.** Puts in doubt that the organism’s identity is portable today. The validation does not start until we find the cause. The technical team is looking for it and will repeat the test, and the result will appear here.

### 2.3 Si no val

Només surt si l'Albert ho demana (§0).

#### ca
- **Títol.** La prova de migració no ha servit, i la repetim
- **Què hem vist.** Volíem que el primer organisme, el de veritat, fes un cicle real en un portàtil i tornés al servidor. El cicle del portàtil no ha complert les condicions mínimes per donar un resultat.
- **Què aprenem.** Res, ni a favor ni en contra. Una prova que no val no compta com a superada.
- **Què canvia a 9xADN.** La prova es repeteix, i la validació no comença fins que tingui un resultat i passi.

#### es
- **Título.** La prueba de migración no ha servido, y la repetimos
- **Qué hemos visto.** Queríamos que el primer organismo, el de verdad, hiciera un ciclo real en un portátil y volviera al servidor. El ciclo del portátil no ha cumplido las condiciones mínimas para dar un resultado.
- **Qué aprendemos.** Nada, ni a favor ni en contra. Una prueba que no vale no cuenta como superada.
- **Qué cambia en 9xADN.** La prueba se repite, y la validación no empieza hasta que tenga un resultado y pase.

#### en
- **Title.** The migration test did not count, and we are repeating it
- **What we saw.** We wanted the first organism, the real one, to run one real cycle on a laptop and return to the server. The laptop cycle did not meet the minimum conditions to give a result.
- **What we learn.** Nothing, for or against. A test that does not count is not a pass.
- **What changes at 9xADN.** The test is repeated, and the validation does not start until it has a result and passes.

## 3. D'on surt cada buit

### 3.1 Prova 1: camps reals

Els camps són els de `Report` a [`cmd/xen-prova-model/main.go`](../../cmd/xen-prova-model/main.go). Els he comprovat amb un informe generat amb el programa, amb models falsos i un Xen sintètic (23/12).

| Buit | Camp de `prova-1-model.json` |
|---|---|
| `{{1.dies}}` | Nombre d'elements de `dies` |
| `{{1.passades}}` | Nombre d'elements de `passades` |
| `{{1.model_anthropic}}` | `proveidors[]` amb `nom` = `anthropic`, camp `model` |
| `{{1.model_mistral}}` | `proveidors[]` amb `nom` = `mistral`, camp `model` |
| `{{1.respostes_bones}}` | Suma de `crides_bones` d'aquests dos proveïdors |
| `{{1.crides_fallides}}` | Suma de `crides_fallides` d'aquests dos proveïdors |
| `{{1.empremta}}` | Primers 12 caràcters de `passades[].hash_final`. Si no és igual a totes, no s'omple |
| `{{1.criteris_si}}` | Nombre de `criteris` amb valor `si` |
| `{{1.criteris_avaluats}}` | Nombre de `criteris` amb valor `si` o `no` (`no_avaluat` no compta) |
| `{{1.criteris_fallats}}` | Les frases del §3.3 dels `criteris` amb valor `no`, separades per «; » |
| `{{1.commit}}` | Primers 7 caràcters de `commit` |

- **P8** surt sempre com a `no_avaluat`: el comprova el CI. **P9** (el Xen de veritat, intacte) només s'avalua si la prova s'executa amb `--real`. A la prova del 23/12 s'ha avaluat i és «si», però el text es va fixar abans i no ho diu.
- `{{1.crides_fallides}}` no inclou les explicacions que no s'arriben a demanar quan el model és apagat, ni les del model hostil.
- **Si un cicle falla a mitja prova,** el programa acaba amb «invàlida» i no escriu cap fitxer. El CTO no canvia el codi ara: a R1–R5 compta com a fallada (versió 1.3) i a R0 com a prova que no val (versió 1.4). Cal mirar el missatge del programa abans de triar.

### 3.2 Prova 2: camps confirmats pel CTO

`prova-2-migracio.json` encara no existeix: el faran els guions de la prova. El CTO ha confirmat aquests camps (23/12), i hi afegeix `versio`, `prova`, `binaris`, `hores` i `motius`. Quan surti el fitxer, cal comprovar-los. M6, M7 i M9 s'avaluen a l'assaig amb dades sintètiques, i el camp `avaluat_a` ho diu; el text dels senyals també.

| Buit | Camp de `prova-2-migracio.json` |
|---|---|
| Quina versió surt | `resultat`: `passa`, `falla` o `invalida` |
| `{{2.sistema_servidor}}` | `sistemes.servidor`, p. ex. «linux» |
| `{{2.sistema_portatil}}` | `sistemes.portatil`, p. ex. «windows» |
| `{{2.empremta_anada}}` | Primers 12 caràcters de `hash.importacio_portatil`, només si és igual a `hash.sortida_servidor` (M1) |
| `{{2.empremta_tornada}}` | Primers 12 caràcters de `hash.importacio_servidor`, només si és igual a `hash.sortida_portatil` (M2) |
| `{{2.dies}}` | `dies`: els dies amb un sol cicle (M8), en format AAAA-MM-DD; s'escriuen com a data en cada idioma. Previstos: 23, 24 i 25/12 |
| `{{2.criteris_si}}` | Nombre de `criteris` amb valor `si` |
| `{{2.criteris_avaluats}}` | Nombre de `criteris` amb valor `si` o `no` |
| `{{2.criteris_fallats}}` | Les frases del §3.3 dels `criteris` amb valor `no`, separades per «; » |
| `{{2.commit}}` | Primers 7 caràcters de `commit` |

### 3.3 Frases dels criteris que fallen

P0 i M0 no hi són: si fallen, la prova no val i surt la versió 1.4 o 2.3. P8 tampoc: no s'avalua al fitxer.

| Criteri | ca | es | en |
|---|---|---|---|
| P1 | la identitat no era la mateixa cada vegada | la identidad no era la misma cada vez | the identity was not the same every time |
| P2 | la memòria d’abans no s’ha conservat sencera | la memoria anterior no se ha conservado entera | the earlier memory was not fully kept |
| P3 | el registre no ha sortit igual cada vegada | el registro no ha salido igual cada vez | the log did not come out the same every time |
| P4 | el registre no s’ha pogut reproduir sense xarxa | el registro no se ha podido reproducir sin red | the log could not be replayed offline |
| P5 | alguna cosa s’ha aturat o ha trigat massa | algo se ha parado o ha tardado demasiado | something stopped or took too long |
| P6 | ha quedat rastre d’un model al registre | ha quedado rastro de un modelo en el registro | a trace of a model was left in the log |
| P7 | la comparació no ha vist un error posat expressament | la comparación no ha visto un error puesto a propósito | the comparison missed an error planted on purpose |
| P9 | l’organisme de veritat no ha verificat igual abans i després | el organismo de verdad no ha verificado igual antes y después | the real organism did not verify the same before and after |
| M1 | l’organisme que ha arribat al portàtil no era idèntic al que havia sortit | el organismo que ha llegado al portátil no era idéntico al que había salido | the organism that reached the laptop was not identical to the one that left |
| M2 | l’organisme que ha tornat al servidor no era idèntic al del portàtil | el organismo que ha vuelto al servidor no era idéntico al del portátil | the organism that came back to the server was not identical to the laptop one |
| M3 | alguna màquina no ha pogut refer el registre des de zero | alguna máquina no ha podido rehacer el registro desde cero | one machine could not rebuild the log from scratch |
| M4 | el registre final no conté sencer el d’abans | el registro final no contiene entero el anterior | the final log does not contain all of the earlier one |
| M5 | l’organisme del servidor no ha estat en pausa tot el viatge | el organismo del servidor no ha estado en pausa todo el viaje | the organism on the server was not paused for the whole trip |
| M6 | el fitxer portava dades de la màquina que no hi havien d’anar | el archivo llevaba datos de la máquina que no debían ir | the file carried machine data that should not be there |
| M7 | un fitxer malmès no s’ha rebutjat com calia | un archivo dañado no se ha rechazado como debía | a damaged file was not rejected as it should be |
| M8 | algun dia no té exactament un cicle | algún día no tiene exactamente un ciclo | some day does not have exactly one cycle |
| M9 | no s’ha detectat un registre que havia pres un altre camí | no se ha detectado un registro que había tomado otro camino | a log that had taken a different path was not detected |
| M10 | al portàtil han quedat restes de la prova | en el portátil han quedado restos de la prueba | the test left traces on the laptop |
| M11 | el pla tancat de la validació ja no quadra | el plan cerrado de la validación ya no cuadra | the sealed validation plan no longer checks out |

## 4. Prova 1: text omplert, a punt per al 26/12

Versió 1.1, omplerta amb `validacio/prova-1-model.json` de la PR 159 (`resultat` = `passa`, models reals, commit `40289ad`). **Espera el «publica» de l'Albert** i que el fitxer sigui a `main`.

### ca
- **Títol.** Hem canviat i apagat el model, i l’organisme ha decidit igual
- **Què hem vist.** Una còpia del primer organisme ha fet els mateixos 3 dies 6 vegades: sense model, amb un d’Anthropic (claude-haiku-5-5), amb un de Mistral (mistral-small-2603), canviant de l’un a l’altre a mig camí, apagant-lo de cop i amb un model hostil simulat. Els 3 dies són de laboratori: les lectures les hem preparat nosaltres, no venen de projectes reals. La identitat, la memòria i el criteri de partida sí que són els del primer organisme. El registre ha sortit idèntic cada vegada, amb la mateixa empremta: e71e3a4bd3a9. Respostes bones dels models: 26. Crides fallides: 0.
- **Què aprenem.** En aquesta prova, el que l’organisme és i el que decideix no depèn del model. Era el que esperàvem, perquè el model només explica les troballes i no en decideix cap. La prova comprova que això és cert al codi, amb models i talls reals. No diu si les troballes són útils, ni què passa amb lectures reals, ni si els permisos aguanten un canvi de model: això no ho hem mesurat.
- **Què canvia a 9xADN.** Confirma que la IA és voluntària i substituïble. El model continua sent opcional, i durant la validació estarà apagat.

### es
- **Título.** Hemos cambiado y apagado el modelo, y el organismo ha decidido igual
- **Qué hemos visto.** Una copia del primer organismo ha hecho los mismos 3 días 6 veces: sin modelo, con uno de Anthropic (claude-haiku-5-5), con uno de Mistral (mistral-small-2603), cambiando de uno a otro a mitad de camino, apagándolo de golpe y con un modelo hostil simulado. Los 3 días son de laboratorio: las lecturas las hemos preparado nosotros, no vienen de proyectos reales. La identidad, la memoria y el criterio de partida sí son los del primer organismo. El registro ha salido idéntico cada vez, con la misma huella: e71e3a4bd3a9. Respuestas buenas de los modelos: 26. Llamadas fallidas: 0.
- **Qué aprendemos.** En esta prueba, lo que el organismo es y lo que decide no depende del modelo. Era lo que esperábamos, porque el modelo solo explica los hallazgos y no decide ninguno. La prueba comprueba que eso es cierto en el código, con modelos y cortes reales. No dice si los hallazgos son útiles, ni qué pasa con lecturas reales, ni si los permisos aguantan un cambio de modelo: eso no lo hemos medido.
- **Qué cambia en 9xADN.** Confirma que la IA es voluntaria y sustituible. El modelo sigue siendo opcional, y durante la validación estará apagado.

### en
- **Title.** We swapped the model and switched it off, and the organism decided the same
- **What we saw.** A copy of the first organism went through the same 3 days 6 times: with no model, with one from Anthropic (claude-haiku-5-5), with one from Mistral (mistral-small-2603), swapping between them midway, cutting the model off, and with a simulated hostile model. The 3 days are lab days: we prepared the readings ourselves, and they do not come from real projects. The identity, memory and starting judgement are those of the first organism. The log came out identical every time, with the same fingerprint: e71e3a4bd3a9. Good answers from the models: 26. Failed calls: 0.
- **What we learn.** In this test, what the organism is and what it decides do not depend on the model. We expected this, because the model only explains findings and decides none of them. The test checks that this is true in the code, with real models and real cut-offs. It does not tell us whether the findings are useful, what happens with real readings, or whether permissions hold when the model is swapped: we did not measure that.
- **What changes at 9xADN.** Confirms that AI is optional and replaceable. The model stays optional, and it will be off during the validation.

## 5. Notes per a l'Albert (no es publiquen)

1. **«Els agents moren quan canvia el model. Un organisme, no.» no surt a cap dels dos senyals.** La prova 1, que ha passat, sosté la segona meitat, i només en dies de laboratori. La primera no la prova ningú: la nostra comparativa publicada diu que els agents de Letta conserven la memòria quan canvien de model. A Hacker News és on més fàcilment ens ho retraurien.
2. **La font no la pot obrir ningú de fora:** el repositori és privat, i la fitxa sortirà com a «document intern». Recomano publicar els dos JSON a 9xadn.com/dades/ amb els senyals. Per disseny, el de la prova 1 no porta claus, textos, màquina, IP ni usuari.
3. **La comparativa del 21/12 ha quedat vella.** Diu que la prova «és el 24/12», i encara diu «Xen». Quan surti el senyal 1, s'hi afegeix una línia amb el resultat (SIG8), sense esborrar res.
