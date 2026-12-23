# Textos de l'onboarding de la beta al navegador

23/12/2026 · Versió 0.3 (revisió de la PR 212) · Marca (Claude) · Estat: **proposat**. Mana el català. El castellà i l'anglès són traducció de Claude, **sense revisar** per cap altra persona.

Els textos van a `web/beta/textos.js`. `{…}` és una dada que hi posa la pàgina.

## 1. Títol del resultat sense troballes

Es mira de dalt a baix i val la primera condició que es compleix.

| Quan | Català | Castellà | Anglès |
|---|---|---|---|
| Ha fallat la lectura de PR, CI, issues o commits | Només n'ha pogut revisar una part. | Solo ha podido revisar una parte. | It could only check part of it. |
| Cicle 2 o posterior | Ho ha revisat: res de nou. | Lo ha revisado: nada nuevo. | Checked: nothing new. |
| Cicle 1 | Ho ha revisat: res per proposar-te. | Lo ha revisado: nada que proponerte. | Checked: nothing to propose. |

## 2. Què ha comprovat

Una línia per tema i sempre en aquest ordre. Dins de cada tema val la primera condició que es compleix. **✓** comprovat i bé · **!** cal saber-ho · **–** no hi ha res o no es mira.

### PR

`P` són les PR obertes que no són esborranys. «Aturada» vol dir 7 dies o més sense actualitzar-se.

| Quan | | Català | Castellà | Anglès |
|---|---|---|---|---|
| Ha fallat la lectura | ! | GitHub no ha deixat llegir-les. | GitHub no ha dejado leerlas. | GitHub did not allow reading them. |
| 1 aturada | ! | La #{n} continua aturada des del {data}. Ja te'n va parlar. | La #{n} sigue parada desde el {fecha}. Ya te habló de ella. | #{n} has still not moved since {date}. It already told you. |
| 2 o més aturades | ! | {n} continuen aturades. Ja te'n va parlar. | {n} siguen paradas. Ya te habló de ellas. | {n} have still not moved. It already told you. |
| Ha llegit 30 PR (una pàgina plena) | ✓ | Ha llegit les 30 més noves: cap fa 7 dies que no es mou. | Ha leído las 30 más nuevas: ninguna lleva 7 días sin moverse. | It read the 30 newest: none has gone 7 days without moving. |
| P = 0, amb esborranys | – | Només hi ha esborranys, i no els compta. | Solo hay borradores, y no los cuenta. | There are only drafts, and it does not count them. |
| P = 0 | – | No n'hi ha cap d'oberta. | No hay ninguna abierta. | None are open. |
| P = 1 | ✓ | L'única oberta s'ha mogut fa menys de 7 dies. | La única abierta se ha movido hace menos de 7 días. | The only open one moved less than 7 days ago. |
| P = 2 o més | ✓ | Cap de les {P} obertes fa 7 dies que no es mou. | Ninguna de las {P} abiertas lleva 7 días sin moverse. | None of the {P} open ones has gone 7 days without moving. |

Amb algun esborrany, les tres frases amb ✓ acaben amb: Els esborranys no els compta. / Los borradores no los cuenta. / It does not count drafts.

### CI

Compta l'última execució acabada de cada workflow a la branca principal, com fa el detector.

| Quan | | Català | Castellà | Anglès |
|---|---|---|---|---|
| Ha fallat la lectura | ! | GitHub no ha deixat llegir-lo. | GitHub no ha dejado leerlo. | GitHub did not allow reading it. |
| No n'ha vist cap d'acabada | – | No ha vist cap execució acabada a la branca principal. | No ha visto ninguna ejecución terminada en la rama principal. | It saw no finished run on the main branch. |
| Falla, la primera fallada seguida és d'avui i encara és el mateix dia | ! | L'última execució d'un workflow ha fallat avui. Si demà continua igual, t'ho dirà quan tornis. | La última ejecución de un workflow ha fallado hoy. Si mañana sigue igual, te lo dirá cuando vuelvas. | The last run of one workflow failed today. If it is still failing tomorrow, it will tell you when you come back. |
| El mateix, vist un altre dia | ! | L'última execució que va veure d'un workflow va fallar el {data}. | La última ejecución que vio de un workflow falló el {fecha}. | The last run it saw of one workflow failed on {date}. |
| Falla des d'abans | ! | Continua fallant. Ja te'n va parlar. | Sigue fallando. Ya te habló de ello. | It is still failing. It already told you. |
| 1 workflow, sense fallada | ✓ | L'última execució no ha fallat. | La última ejecución no ha fallado. | The last run did not fail. |
| 2 o més, sense fallada | ✓ | Cap dels {n} workflows que ha vist ha fallat l'última vegada. | Ninguno de los {n} workflows que ha visto ha fallado la última vez. | None of the {n} workflows it saw failed last time. |

### Issues

El motor només llegeix els oberts que s'han mogut en 7 dies, i només mira els fitxers dels 5 últims commits.

| Quan | | Català | Castellà | Anglès |
|---|---|---|---|---|
| Ha fallat la lectura d'issues o de commits | ! | GitHub no ha deixat llegir tot el que calia. | GitHub no ha dejado leer todo lo necesario. | GitHub did not allow reading everything needed. |
| No n'ha llegit cap | – | No n'ha vist cap d'obert que s'hagi mogut en 7 dies. | No ha visto ninguna abierta que se haya movido en 7 días. | It saw no open one that moved in the last 7 days. |
| Cicle 2 o posterior | – | N'ha llegit {n} d'aquesta setmana. Res de nou per dir-te. | Ha leído {n} de esta semana. Nada nuevo que decirte. | It read {n} from this week. Nothing new to tell you. |
| Cicle 1, n'ha llegit 1 | ✓ | N'ha llegit 1. No ha vist que citi cap fitxer canviat dies després de l'última actualització. | Ha leído 1. No ha visto que cite ningún archivo cambiado días después de su última actualización. | It read 1. It did not see it mention a file changed days after its last update. |
| Cicle 1, n'ha llegit 2 o més | ✓ | N'ha llegit {n}. No ha vist que cap citi un fitxer canviat dies després de l'última actualització. | Ha leído {n}. No ha visto que ninguna cite un archivo cambiado días después de su última actualización. | It read {n}. It saw none that mentions a file changed days after its last update. |

### Dependències

Sempre: **–** No les mira: cal permís del propietari. / No las mira: hace falta permiso del propietario. / It does not look at them: that needs the owner's permission.

Substitueix l'avís llarg que ara surt just sota el títol.

## 3. Pas següent

| On | Català | Castellà | Anglès |
|---|---|---|---|
| Botó principal | Mira un altre projecte | Mira otro proyecto | Look at another project |
| Segon botó | Mira un exemple real | Mira un ejemplo real | See a real example |
| Nota | Aquest registre es queda al teu navegador. Demà en podràs fer una altra lectura. | Este registro se queda en tu navegador. Mañana podrás hacer otra lectura. | This record stays in your browser. Tomorrow you can run another reading. |
| Enllaç a la llista d'espera | Avisa'm quan ho faci sol cada dia | Avísame cuando lo haga solo cada día | Tell me when it does this on its own every day |

Si el navegador no deixa desar, la nota és la que ja hi ha (`noDesat`) i no aquesta.

## 4. Límit i errors

| Quan | Català | Castellà | Anglès |
|---|---|---|---|
| Límit, amb hora | GitHub no deixa llegir res més fins a les {hora}. | GitHub no deja leer nada más hasta las {hora}. | GitHub will not allow more reading until {time}. |
| Límit, sense hora | GitHub no deixa llegir res més durant una estona. Torna-ho a provar d'aquí a una hora. | GitHub no deja leer nada más durante un rato. Vuelve a probarlo dentro de una hora. | GitHub will not allow more reading for a while. Try again in an hour. |
| Límit, a sota | Són 60 peticions per hora per connexió. El teu projecte es queda escrit aquí. | Son 60 peticiones por hora por conexión. Tu proyecto se queda escrito aquí. | The limit is 60 requests an hour per connection. Your project stays written here. |
| Només l'usuari | Falta el nom del projecte: {usuari}/projecte | Falta el nombre del proyecto: {usuario}/proyecto | The project name is missing: {user}/project |
| Només l'usuari, a sota | No te'n recordes? · Obre els projectes de {usuari} a GitHub | ¿No lo recuerdas? · Abre los proyectos de {usuario} en GitHub | Can't remember it? · Open {user}'s projects on GitHub |
| 404 | GitHub no troba aquest projecte. | GitHub no encuentra este proyecto. | GitHub cannot find this project. |
| 404, a sota | Pot ser privat o tenir un altre nom. La beta al navegador només mira projectes públics. | Puede ser privado o tener otro nombre. La beta en el navegador solo mira proyectos públicos. | It may be private or have another name. The browser beta only looks at public projects. |
| Els ja mirats | Els que ja has mirat · Obrir-los no gasta cap petició. | Los que ya has mirado · Abrirlos no gasta ninguna petición. | Ones you have already looked at · Opening them uses no requests. |

Límit, usuari, 404 i xarxa porten sempre el botó de l'exemple.

## 5. Exemple i més d'un projecte

| On | Català | Castellà | Anglès |
|---|---|---|---|
| Franja de l'exemple | **Exemple real** · {repo}, mirat el {data}. Avui pot haver canviat. | **Ejemplo real** · {repo}, mirado el {fecha}. Hoy puede haber cambiado. | **Real example** · {repo}, looked at on {date}. It may have changed since. |
| Botó de l'exemple | Mira un projecte teu · Torna | Mira un proyecto tuyo · Volver | Look at a project of yours · Back |
| Esborrar | Esborra només aquest projecte · Esborra-ho tot | Borra solo este proyecto · Bórralo todo | Erase only this project · Erase everything |

«Esborra només aquest projecte» surt quan n'hi ha dos o més. Tots dos demanen el segon toc, com ara.

## 6. Després: entrar amb l'usuari i passar a l'alta

Afegit a la v0.2, amb la resposta del CTO. Les seccions 1 a 5 no canvien. **No s'ha d'ensenyar res d'això fins que estigui construït.**

| Pantalla | Català | Castellà | Anglès |
|---|---|---|---|
| N1, N2 · camp | El teu usuari de GitHub, o un projecte | Tu usuario de GitHub, o un proyecto | Your GitHub username, or a project |
| N1, N2 · dins del camp | usuari o propietari/projecte | usuario o propietario/proyecto | username or owner/project |
| N1 | Projectes públics de {usuari} · Per quin comencem? | Proyectos públicos de {usuario} · ¿Por cuál empezamos? | {user}'s public projects · Which one first? |
| N1 · fila | Últim canvi: {data} | Último cambio: {fecha} | Last change: {date} |
| N1 · més de 100 | Ensenya'n més | Enseña más | Show more |
| N1 | Escriu un altre usuari o projecte | Escribe otro usuario o proyecto | Type another username or project |
| N1 · no hi és | GitHub no troba aquest usuari. Escriu-lo exactament com surt al seu perfil. | GitHub no encuentra este usuario. Escríbelo exactamente como sale en su perfil. | GitHub cannot find this user. Type it exactly as it appears on their profile. |
| N1 · cap projecte | Aquest usuari no té cap projecte públic. | Este usuario no tiene ningún proyecto público. | This user has no public projects. |
| N3 | Vols que hi miri cada dia? | ¿Quieres que lo mire cada día? | Want it to look every day? |
| N3 | Amb un compte, l'organisme viu al nostre servidor i el podem llegir. | Con una cuenta, el organismo vive en nuestro servidor y podemos leerlo. | With an account, the organism lives on our server and we can read it. |
| N3 · botó | Crea un compte amb aquests projectes | Crea una cuenta con estos proyectos | Create an account with these projects |
| N3 · sota el botó | Si crees el compte, ens arriben els noms d'aquests projectes. El registre es queda en aquest navegador. | Si creas la cuenta, nos llegan los nombres de estos proyectos. El registro se queda en este navegador. | If you create the account, the names of these projects reach us. The record stays in this browser. |
| N4 | Hem escrit els que vas mirar al navegador. Treu els que no vulguis. | Hemos escrito los que miraste en el navegador. Quita los que no quieras. | We have filled in the ones you looked at in your browser. Remove any you do not want. |
| N4 | {n} de 3. Aquí comença un registre nou. | {n} de 3. Aquí empieza un registro nuevo. | {n} of 3. A new record starts here. |

Amb un sol projecte mirat, el botó i la nota de N3 van en singular: «Crea un compte amb aquest projecte» · «ens arriba el nom d'aquest projecte» / «Crea una cuenta con este proyecto» · «nos llega el nombre de este proyecto» / «Create an account with this project» · «the name of this project reaches us».

«No hi és» i «cap projecte» porten el botó de l'exemple. Si surt el límit, val el text de la secció 4.
