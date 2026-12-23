# 31 · Encàrrec del pilot: d'un Xen a uns quants (P1–P5, E22 i E24)

> **Substituït el 23/12/2026 pel [doc 33](33_encarrec_beta.md).** Albert: «no fem pilot amb provadors. Obrim una BETA OBERTA el Dl 4/1». El calendari i l'abast d'aquí ja no valen. Les seccions P1 a P5 es conserven perquè el doc 33 en cita els detalls, i la P2b, l'E22 i l'E24 queden per després d'obrir.

23/12/2026 · CTO (Claude) · Estat: **encarregat**. Albert (23/12/2026): «PILOT: es construeix ara, en paral·lel, i no després del 15/1. Tot a main abans del 12/1 i desplegat a partir del 13/1.» L'ordre a)–f) i l'abast són seus. Els criteris del §3 són del CTO: valen per construir i Albert els pot canviar.

Base: [doc 20 §0 bis](20_comptes_identitat_custodia.md#0-bis-què-ha-decidit-albert-el-22122026) (CTO30.2, CTO30.5, CTO31), [doc 24](24_telemetria.md) (CTO40–CTO49), [doc 21](21_seguretat_per_disseny.md) (CTO32), [lliurament 12 de Marca](../brand/lliuraments/12_privacitat_pilot/README.md) (MARCA37–MARCA40) i les dependències que el Builder ha posat a la [PR 143](https://github.com/qtorb/9xadn/pull/143). Faig servir els seus noms (P1–P5).

## 0. En poques paraules

| Ordre d'Albert | Peça | Què | A `main` |
|---|---|---|---|
| a | **P1** | Un `xen-motor` per Xen i la llista tancada compte → socket | Dt 29/12 |
| b | **P2** | Exportar el Xen des de l'app, també en pausa | Dj 31/12 |
| b | **P2b** | Pàgina per obrir el fitxer baixat (afegida el 23/12) | Dv 8/1 |
| c | **P3** | Esborrar compte i Xen en 30 dies com a màxim, còpies incloses; registre de seguretat, 90 dies | Dg 3/1 |
| d | **P4** | Anotar i avisar cada obertura d'un registre (MARCA40) | Dt 5/1 |
| e | **P5** | Revisar BUILDER208, 212, 213, 214 i 217 per a més d'un compte | Dj 7/1 |
| f | **E22** i **E24** | Telemetria i preparació de l'auditoria | Dg 10/1 |
| *Espera Albert* | **P6** | Alta per invitació (CTO59 v2) i connectar GitHub (CTO55 v2) | Dg 10/1, si s'aprova abans del 28/12 |
| | **Assaig** | Instal·lació sencera en una màquina virtual | Dl 11/1 |

Les dates són objectius meus. L'únic límit d'Albert és el 12/1. Si no hi cap tot, cau pel final de la llista, mai la revisió.

**Decisions d'Albert del 23/12, 07:31 UTC, ja aplicades aquí:** compte i Xen s'esborren junts, en una sola acció; les dades dels provadors no van mai al seu portàtil, i les còpies del servidor no passen de 30 dies; un fitxer de verificació per PR; el registre d'obertures és un procediment i una anotació, no una barrera contra qui té `root`.

**L'ordre `fonts` (E25, doc 30, [PR 146](https://github.com/qtorb/9xadn/pull/146)) i les correccions de les proves i de l'E21 van abans que tot això.**

## 1. Regles mentre dura la validació (30/12–12/1)

1. **Res al VPS.** Ni binaris, ni unitats, ni configuració, ni fonts, regles o detectors.
2. **Etiqueta git `validacio-v01`** al commit que quedi desplegat abans del 30/12. Si cal una correcció urgent al VPS, surt d'aquest commit i no de `main`, i la decideix Albert.
3. **`deploy/e21/` no es toca.** El pilot va a `deploy/pilot/` i la telemetria a `deploy/telemetria/`. Així, tornar a executar l'instal·lador de l'E21 no hi pot posar res del pilot.
4. **Els vectors, `RulesHash` i `DetectorsHash` passen sense cap canvi**, i el format del registre v2 i de la `9X02` no es toca (CTO13). Si una peça ho necessita, atura-la i digues-ho.
5. **El Xen #1 continua a `/var/lib/xen`**, amb `xen.service`. No es converteix a la plantilla nova fins després del 13/1, i llavors el registre ha de quedar igual byte a byte.
6. **PR petites, cap de sensible sense la revisió del CTO i l'etiqueta `seguretat-revisada`.** Els camins nous de root (`deploy/pilot/`) ja hi entren. Si neix un `cmd/` nou que obri, esborri o rebi dades (`xen-obre`, `xen-porta`…), s'afegeix a `security/camins-sensibles.txt` en una PR prèvia: la llista es llegeix de la base.

7. **Un fitxer de verificació per PR,** a `docs/verificacio/` ([com es fa](../verificacio/README.md)). No s'afegeix res més a `VERIFICATION.md`.

## 2. Les peces

### P1 · Un motor per Xen (a)

**Què ha de fer**

1. **Plantilles de `systemd`:** `xen-motor@.service` i `xen@.service` amb `xen@.timer`, una instància per Xen. Cada Xen té usuari propi (`xen-<n>`), carpeta pròpia 0700, `XEN_ID`, fonts permeses i credencial pròpies.
2. **Tallafoc:** la regla de sortida és per usuari, i avui només coneix `xen`. Els usuaris nous van en un interval d'UID reservat i la regla cobreix l'interval sencer: només el 443, i la resta, `drop`. Un usuari fora de l'interval no pot fer cicles.
3. **Llista tancada a `xen-api`:** un fitxer de root, només llegible per `xenapi`, que substitueix `--compte` i `--motor`. Es valida en arrencar: referències i sockets sense repetir, i camins només dins de la carpeta dels motors. Un fitxer buit o incorrecte no arrenca. Es rellegeix reiniciant `xen-api`.
4. **Un compte que no és a la llista rep 403** i no s'obre cap socket. El navegador no tria mai el Xen: surt de la sessió.
5. **`SO_PEERCRED` a `xen-motor`:** només accepta l'usuari de `xen-api`. A la BUILDER230 quedava obert. Amb diversos motors al mateix grup, sense això un motor podria parlar amb el socket d'un altre.
6. **Cicles esglaonats:** un Xen cada vegada, amb una hora de separació si llegeix sense token. Sense token, GitHub dona [60 peticions per hora i IP](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api), i un cicle en pot gastar 40: dos Xens a la mateixa hora ja no hi caben.
7. **Sense model extern.** El Xen d'un provador no té `xen-explica` (mode `cap`) fins que Albert decideixi el contrari.
8. **Més d'un compte a `xen-id`.** Avui `UnSolCompte` ho impedeix. Es treu del servei, però l'alta continua sent només al servidor: cap pàgina d'alta fins a la P6.
9. **Afegir un Xen** és una sola ordre de root, que es pot repetir i que no engega res si algun pas falla.

**Fet vol dir**

- Amb tres Xens sintètics, cada compte veu només el seu, i hi ha una prova per ruta, `exporta` inclosa.
- Un motor no pot llegir la carpeta d'un altre ni parlar amb el seu socket (prova amb `systemd` de veritat a la màquina virtual).
- Aturar o espatllar un Xen no afecta els altres.

### P2 · Exportar des de l'app (b)

1. **Ordre `exporta` a `xen-motor`:** torna els blocs de `Journal.Export` (`trajectoria`, `obs/…` i `life` si n'hi ha). Només lectura, amb el bloqueig agafat, i per tant una foto coherent. Si el cicle està en marxa, `busy`.
2. **Ruta `GET /api/xen/exporta` a `xen-api`,** que passa els bytes sense llegir-los.
3. **El navegador xifra** amb `adapter/ninex/web/ninex.mjs`, amb una frase que no surt mai de la pàgina. El fitxer ha de ser una `9X02` que `xen-run importa` obri.
4. **Funciona en pausa i també durant l'espera de l'esborrat (P3).** No escriu cap esdeveniment al registre.
5. **Es refusa mentre el sorteig és cec** (`sorteig_actiu`). El registre porta el mode de cada cicle: exportar-lo durant els 14 dies trencaria la CTO62 bis. Només afecta el Xen que té sorteig.
6. **Mida.** Avui `xen-api` talla la resposta del motor a 1 MiB, el motor talla la connexió als 10 s i Caddy als 30 s, i només la trajectòria ja pot fer 4 MiB. Cal un límit propi per a aquesta ruta (proposo 32 MiB). Si es passa, l'error és clar; mai un fitxer tallat. Mesura un Xen sintètic de 90 dies i posa la xifra a la PR.
7. **Com a màxim 6 exportacions per hora i compte.** Cada una queda al registre de seguretat del compte.

**Fet vol dir**

- Exportar en un navegador de mòbil emulat, importar en una carpeta buida i `verify` correcte, amb el mateix SHA-256 del registre. Un cop amb el Xen actiu i un altre en pausa.
- La frase no surt a cap petició ni a cap log.
- Amb la frase equivocada, `importa` no escriu res.

### P2b · Obrir el fitxer baixat

Albert, 23/12: «endavant pàg molt sencillo i excel·lent UX/UI». És la proposta MARCA44. El CTO la tracta com a **condició per al primer provador**, que és el que li havia recomanat; Albert no ho ha dit amb aquestes paraules i ho pot canviar.

1. **Una pàgina i prou.** Tria el fitxer, posa la frase i llegeix. Sense compte, sense menú i sense cap opció més. El disseny i els textos són de Marca: pantalles F1–F3 i §5 del [lliurament 13](../brand/lliuraments/13_pantalles_pilot/README.md). El Builder no n'inventa cap; si falta un estat, el demana.
2. **No envia res.** Pàgina estàtica, sense telemetria ni recursos de fora, amb una CSP que porti `connect-src 'none'` i `form-action 'none'`. Carregada un cop, funciona amb la xarxa tallada.
3. **Desxifra amb el mateix codi que xifra,** `adapter/ninex/web/ninex.mjs`, i els vectors compartits. Cap segona implementació.
4. **Tot el que ve del fitxer és text,** mai HTML ni enllaços actius: els títols vénen de tercers.
5. **Límits abans de desxifrar:** mida del fitxer i iteracions de PBKDF2. Un fitxer fet expressament no pot penjar el navegador.
6. **Un registre d'un altre format no es mostra a mitges:** la pàgina diu que no el pot obrir. «Desa'l en text» avisa abans que el resultat no va xifrat.
7. **La frase no es desa enlloc** i s'esborra del camp en obrir o tancar.
8. **Continua en línia quan s'acabi el pilot,** perquè serveix sobretot llavors.

**Fet vol dir**

- Un fitxer exportat per P2 s'obre al mòbil i a l'escriptori, i hi surten els mateixos cicles i respostes que dona `xen-run`.
- Una prova que falla si la pàgina fa cap petició després de carregar-se.
- Un títol amb `<script>` i un amb un enllaç es veuen com a text.
- Frase equivocada, fitxer tallat, fitxer que no és nostre i fitxer massa gran: cada cas, el seu missatge.
- Els criteris d'accessibilitat del lliurament 13. Marca en veu captures abans de fusionar.
- PR sensible: revisió del CTO i etiqueta `seguretat-revisada`. Entra a l'abast de l'auditoria.

### P3 · Esborrar compte i Xen (c)

**El compte i el Xen s'esborren junts, en una sola acció** (Albert, 23/12: «no vull dos camins d'esborrat»). No hi ha cap ordre, ruta ni botó que n'esborri només un. Es demana des de l'app, amb contrasenya i segon factor.

| Dia | Què passa |
|---|---|
| **0** | El Xen s'atura: cap cicle més. Es tanquen les sessions i surt un correu amb l'enllaç «No he estat jo». Entrant-hi, el compte només deixa baixar el Xen o aturar l'esborrat |
| **7** | S'esborra del servidor: carpeta del Xen, usuari, instàncies, credencial, entrada de la llista, compte, obertures (P4) i correus pendents. Surt el correu de confirmació **abans** d'esborrar l'adreça |
| **21** | Han caducat les últimes còpies que el contenien: la d'OVHcloud (7 dies) i les xifrades del servidor (14) |
| **30** | Límit promès. Marge de 9 dies per a la còpia del proveïdor |

1. **Qui esborra.** `xen-id` no pot tocar la carpeta del Xen, i ha de continuar així. `xen-id` marca, i una tasca de root que corre cada hora fa la feina, amb la referència exacta, sense comodins, i comprovant el camí abans. Si es talla a mig fer, la passada següent acaba.
2. **El Xen #1 i el compte d'Albert no es poden esborrar per aquest camí.**
3. **No oblidis:** la carpeta `.arxiu/` d'`importa --substitueix`, els fitxers temporals d'exportar i de copiar, el WAL de SQLite i l'espai lliure de la base (`secure_delete` i `VACUUM`).
4. **Còpies.**
   - **El portàtil d'Albert només rep el Xen #1** (Albert, 23/12). La còpia de 60 dies es queda com és, perquè els Xens dels provadors viuen en una altra carpeta. Una prova ha de fallar si l'ordre de l'usuari `copia` pot enviar res d'un provador.
   - **La còpia dels comptes també hi va avui, i hi portaria els correus dels provadors.** `xen-copia-envia comptes` ha d'enviar només el compte d'Albert, i les entrades de seguretat que són seves.
   - **Al servidor,** una còpia diària dels comptes i de cada Xen, xifrada amb `age` i guardada **14 dies**. Serveix per a errors i esborrats per accident, no per a una avaria del disc.
   - La còpia d'OVHcloud és [una de setmanal, i la següent substitueix l'anterior](https://docs.ovhcloud.com/en/guides/bare-metal-cloud/virtual-private-servers/using-automated-backups-on-a-vps) (opció estàndard). Cal confirmar al panell que és la que hi ha. **Conseqüència:** si el disc es perd, un provador pot perdre fins a una setmana de registre. El provador pot exportar quan vulgui.
5. **Restaurar una còpia no pot ressuscitar ningú.** Les referències esborrades es guarden 30 dies, fora de la base de comptes, i el procediment de restaurar les torna a aplicar abans d'obrir el servei.
6. **Registre de seguretat: 90 dies.** Les entrades estan encadenades, i esborrar les velles trencaria `VerificaRegistre`. Cal desar un punt d'ancoratge (número i hash de l'última esborrada) i verificar des d'allà. Les entrades d'un compte esborrat hi queden fins als 90 dies, sense l'adreça de correu.
7. **Clau del servidor.** La còpia dels comptes no porta la clau de `xen-id`, i és correcte (doc 21 §4.4). Però sense la clau, en un VPS nou els secrets TOTP no es poden obrir i cap provador podria entrar. Cal una còpia de la clau a part: xifrada amb `age` cap a la clau pública d'Albert, feta una sola vegada i cada cop que canviï, i desada lluny de les còpies de la base. No conté dades de cap provador, i per això pot anar al portàtil d'Albert. L'ordre no l'ha d'ensenyar mai en clar.
8. **Pantalles dels enllaços dels correus.** L'app no té cap pantalla per a `#restabliment=`, `#atura=` i `#confirma=` (doc 25 del Builder, punts oberts). Sense elles, cap provador pot recuperar la contrasenya ni aturar una recuperació que no ha demanat, i l'avís promet totes dues coses. Hi entren aquestes tres i la d'aturar un esborrat. El testimoni surt de la barra d'adreces abans de fer cap petició. El disseny és de Marca.
9. **Final del pilot.** Una ordre d'administració posa la data a tots els comptes del pilot, envia els avisos (proposo 14 i 3 dies abans) i després segueix aquest mateix camí. Les dates són configurables, i surten d'un sol lloc. **Albert ha triat el Dg 28/2 com a últim dia** (23/12). El calendari que en surt, proposat pel CTO: avisos el 14/2 i el 25/2; últim cicle, 28/2; baixada fins al 14/3; el 14/3 s'esborra tot del servidor, **sense els 7 dies d'espera**, perquè la baixada ja en fa la funció; les últimes còpies caduquen el 28/3, i el límit és el 30/3. Si l'entrada dels provadors es mou, totes es mouen igual.

**Fet vol dir**

- Amb rellotge fals, els dies 0, 7, 21 i 30.
- Després del dia 7, una cerca de l'adreça, la referència, el `XenID` i un text sentinella a tot el disc de la màquina virtual (fitxers i base) no troba res fora del que diuen els punts 5 i 6.
- Els altres Xens i comptes queden igual byte a byte.
- Cap fitxer que surti cap al portàtil conté l'adreça, la referència ni el `XenID` d'un provador, tampoc xifrats.
- En una màquina virtual neta, amb la còpia dels comptes i la de la clau, un compte sintètic hi entra amb el seu TOTP. Amb la còpia dels comptes sola, no.
- El restabliment i la recuperació de 7 dies, sencers des de l'enllaç del correu, en un navegador de mòbil emulat.
- Una còpia restaurada del dia 5 no torna a tenir el compte el dia 10.

### P4 · Obertures d'un registre (d)

1. **Una sola ordre, `xen-obre`,** amb el Xen, qui l'obre, el motiu (`peticio` o `avaria`, cap altre) i una nota curta. Si l'obre un agent, hi ha de constar l'agent i la persona que ho ha demanat.
2. **Primer anota, després ensenya.** Si no pot anotar o deixar l'avís a la cua, no obre res.
3. **L'avís** va per correu i també surt a l'app, amb qui, quan i per què. Si el correu falla, es reintenta i l'app ja ho mostra.
4. **Què és una obertura:** `show`, `vista`, `exporta`, `explica`, llegir els fitxers i desxifrar una còpia. **Què no ho és:** el cicle, `verify` si només diu bé o malament, i les còpies xifrades.
5. **Detectar els camins directes.** Qui té `root` pot llegir el fitxer sense passar per l'ordre. Una regla d'auditoria del sistema (`auditd`) apunta qualsevol lectura de les carpetes dels provadors que no faci l'usuari del Xen. Un cop al dia es compara amb les obertures anotades. El que no quadri surt com a obertura sense motiu: avisa Albert i el provador.
6. **On viu.** Registre encadenat, separat del registre del Xen. Es guarda mentre existeix el compte i s'esborra amb ell.
7. **`xen-local` i `xen-ordres` només serveixen el Xen #1.** Han de refusar qualsevol altre.

**El límit, dit clar** (confirmat per Albert el 23/12): això no impedeix que qui té `root` obri un registre i esborri el rastre. És un procediment i una anotació, amb una detecció que ajuda, i no una barrera, i ni l'avís ni la política no poden prometre més.

**Fet vol dir:** una prova de cada camí del punt 4, una lectura directa amb `sudo cat` que l'endemà surt com a obertura sense motiu, i un correu que falla i es torna a enviar.

### P5 · Decisions pensades per a un sol compte (e)

| Decisió | Què fem amb més d'un compte |
|---|---|
| **BUILDER208** · la contrasenya arriba al servidor per TLS | **Es manté durant el pilot.** Derivar-la al client només té sentit si 9xadn no pot llegir el Xen, i al pilot el pot llegir (CTO30.2). A canvi: `LimitCORE=0` i una prova que cap error ni cap log porta el cos de la petició |
| **BUILDER212** · buscar un testimoni recorrent tots els comptes | **Canvia.** Índex per hash a l'adaptador SQLite, actualitzat a la mateixa transacció que `Desa`. Cada petició de l'app fa aquesta cerca |
| **BUILDER213** · un sol fil | **Canvia.** `Entra` calcula l'Argon2id amb el *mutex* global agafat, i `Sessio` espera el mateix *mutex*: mentre algú prova contrasenyes, l'app de tothom s'atura. Cal un bloqueig per compte. Condició: 20 intents simultanis sobre un compte han de comptar com a 20 |
| **BUILDER214** · l'espera revela que el compte existeix | **Canvia.** Una adreça sense compte ha de respondre igual: mateix codi, mateixes esperes i bloqueig, i un temps semblant. Els comptadors d'adreces desconegudes van en memòria, amb límit i sense desar l'adreça en clar |
| **BUILDER217** · sense caducitat | Es resol a P3, punt 6 |

Hi afegeixo dues que Albert no llista i que també depenien d'un sol compte: la **BUILDER205** (alta, a P1 i P6) i la **BUILDER215**. El fre global, amb 3 recuperacions en 24 hores entre tots, es manté; la política ja diu que l'espera pot ser de 14 dies.

**Fet vol dir:** proves amb 200 comptes; una prova d'enumeració que compara una adreça amb compte i una sense a entrada, restabliment i recuperació; i el temps de `GET /api/estat` mentre hi ha quatre entrades en curs, abans i després.

### P6 · Convidar i connectar GitHub (no començar encara)

Són dues peces que la llista d'Albert no porta i sense les quals no hi ha primer provador. Estan proposades al doc 32 ([PR 145](https://github.com/qtorb/9xadn/pull/145)) i **esperen la seva aprovació**. L'encàrrec sencer surt quan digui que sí.

- **CTO59 v2 · invitació.** Avui `xen-id alta` ensenya el TOTP i els 10 codis a qui administra. Cal un codi d'un sol ús i una pantalla d'alta on només els vegi el provador. L'ordre d'invitar ha de refusar si l'avís té algun camp pendent (MARCA39).
- **CTO55 v2 · GitHub App** de només lectura. P1 li deixa el lloc fet: fonts i credencial per Xen. No facis cap pantalla ni cap fitxer per rebre tokens de provadors.

### E22 · Telemetria i E24 · Auditoria (f)

**E22.** Abast del [doc 24](24_telemetria.md): T1, T1b i T2, amb l'aïllament del §12.2. Queda fora la T1c.

- **Primer dia: comprovar Umami** sense Docker, amb usuari propi, sense hores exactes ni sessió. Si no aguanta, el pla B és el col·lector propi (CTO43, opció B). Digues-m'ho abans d'escriure el guió.
- `xen-run comptadors` no diu res del mode dels cicles, i la seva unitat no s'instal·la fins després del 13/1.
- La T2 porta l'interruptor apagat per defecte i espera les pantalles de Marca. Si no arriben, la T2 surt del 12/1 i s'ha de tancar abans del primer provador.
- La prova bessona del doc 24 (amb telemetria i sense, el registre és idèntic) és obligatòria.

**E24.** Tres documents, sense codi:

- autoavaluació amb OWASP ASVS nivell 2, amb la prova o el fitxer que ho demostra a cada punt;
- model d'amenaces de la màquina tal com quedarà: diversos Xens, comptes, fonts, telemetria i root;
- procediment de bretxes (doc 21 §5.5), amb un simulacre escrit.

L'esborrany es pot començar des del primer dia, perquè no toca cap fitxer dels altres. Es tanca l'últim. **Un esborrany útil el Dl 4/1** ajuda que l'auditor pugui començar abans.

### Assaig final (Dl 11/1)

Tot instal·lat en una màquina virtual amb Ubuntu 26.04, des de l'estat `validacio-v01`: dos provadors sintètics, un cicle, exportar, obrir, esborrar, reiniciar i tornar enrere. Porta un runbook per al 13/1 amb els passos, la comprovació de cada un i la marxa enrere. **Fins al 13/1 res d'això no s'haurà provat al VPS real, i la PR ho ha de dir.**

## 3. Criteris que he fixat jo

| Tema | Triat | Alternativa descartada | Per què |
|---|---|---|---|
| Aïllament | Un usuari del sistema per Xen | Un sol usuari `xen` per a tots | Un sol usuari és menys feina, però una falla en un Xen els obre tots |
| Xifratge de l'exportació | Al navegador | Al servidor | Al servidor és més senzill, però hi passaria la frase |
| Espera abans d'esborrar | 7 dies | Immediat | L'immediat és més net, però qui robi un compte podria destruir un Xen sense remei |
| Còpies dels provadors al servidor | Diàries, xifrades, 14 dies | 30 dies | Amb 7 dies d'espera abans d'esborrar, 30 dies de còpia passarien del límit promès |
| Retenció de les obertures | Mentre hi ha compte | 90 dies | Als 90 dies, el provador ja no podria veure qui va obrir el seu registre |
| Model extern | Apagat | Encès | Encès dona textos millors, però envia dades del provador a un tercer |

## 4. Què pot anar alhora

```
Carril A (motor i API)  P1 motors i llista ─► P2 ─► P4 ─► P2b
Carril B (comptes)      P1 comptes ─► P3 compte ─► P3 Xen (necessita P1) ─► P5 ─► P6 (si s'aprova)
Carril C (telemetria)   comprovar Umami ─► T1 ─► T1b ─► T2 (amb Marca)
Carril D (documents)    esborrany E24 ─────────────────────► tancament
```

L'ordre d'Albert mana quan dues peces competeixen: jo reviso primer P1, després P2, i així fins al final. La PR 143 proposava P5 abans de P3; es manté P3 primer, perquè és una condició per convidar i P5 no la bloqueja.

## 5. Què no depèn del Builder

| Què | Qui | Què bloqueja |
|---|---|---|
| Pantalles i textos: enllaços dels correus (restablir, aturar, confirmar), exportar, esborrar, obertures, interruptor; correus nous | Marca, abans del 30/12 | La part visible de P1–P4 i la T2. El servidor es pot fer sense |
| CTO55 v2 i CTO59 v2 ([PR 145](https://github.com/qtorb/9xadn/pull/145)) | Albert, millor abans del 28/12 | P6, i per tant el primer provador |
| Proveïdor de correu | CTO, amb l'E21 | Invitacions i avisos reals |
| ~~Data de fi del pilot~~ | **Decidida per Albert el 23/12: Dg 28/2** | — |
| Avaluació d'impacte (CTO30.5 bis, doc 32) | Albert decideix i signa | El primer provador |
| Auditoria externa | Albert contracta | El primer provador |

## 6. Què no veig viable, o només amb condicions

1. **El Dl 18/1 depèn de l'auditoria, no del codi.** Del 13/1 al 18/1 hi ha cinc dies per desplegar, auditar, corregir i tornar a comprovar. Només hi cap si l'auditor comença la setmana del 4/1, sobre el codi i un entorn local, perquè el VPS està congelat i no hi ha cap altra màquina.
2. **Deu PR sensibles, o més, entre Nadal i Reis** demanen que Albert posi etiquetes i fusioni gairebé cada dia. Del 24 al 27/12 Albert no hi és: el Builder hi avança amb les branques obertes i les primeres fusions són el 28 i el 29. Més buits com aquest treuen l'E22 del 12/1. Si s'aprova la P6, són dues o tres PR més.
3. **«30 dies, còpies incloses»** només és cert quan les còpies del servidor siguin de 14 dies i es confirmi la d'OVHcloud. El registre de seguretat pot sobreviure fins a 14 dies més dins d'una còpia xifrada, i la política ho ha de dir.
4. **Cap obertura sense rastre** no es pot garantir davant de qui té `root` (P4).
