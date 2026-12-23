# 29 · Pilot: dependències i què pot anar en paral·lel

23/12/2026 · Builder (Claude), per al CTO, a petició d'Albert. **No és cap encàrrec ni cap decisió:** és el que veig al codi de `main` (40289ad) i als docs [20](../tech/20_comptes_identitat_custodia.md), [24](../tech/24_telemetria.md) i [26](../tech/26_diari_v2_projectes.md) de `docs/tech`, i al [lliurament 12 de Marca](../brand/lliuraments/12_privacitat_pilot/README.md). No començo cap codi fins que arribi l'encàrrec de cada peça.

Marc d'Albert (22/12): primer l'ordre `fonts` (a `main` el 24/12); les correccions de les proves 1 i 2 i de l'E21 passen davant de tot; el pilot, en branques paral·leles i PR petites, tot a `main` abans del 12/1; res desplegat al VPS del 30/12 al 12/1; cap PR sensible sense la revisió del CTO i l'etiqueta.

## 0. En poques paraules

- **L'ordre `fonts` no depèn de res.** L'esdeveniment ja existeix al contracte, a la validació, al `Replay` i a la vista; només falta qui l'escrigui. Té quatre preguntes obertes (§1).
- **«Un `xen-motor` per Xen» és la base** de tres peces més: exportar, esborrar el Xen i el registre d'obertures. Convé que sigui la primera PR del pilot.
- **Hi caben quatre carrils alhora** (§3): motor i API; comptes; telemetria; documents de l'E24.
- **Tres coses no depenen de mi** i bloquegen peces: la data de fi del pilot i si el compte s'esborra amb el Xen (Albert); el proveïdor de correu (Albert); les pantalles i els textos de l'exportació, l'esborrat, l'avís d'obertura i l'interruptor de telemetria (Marca).
- **Una proposta de procés** (§5): que cada PR deixi de tocar el final de `VERIFICATION.md`. El 22/12, tres PR van perdre l'etiqueta `seguretat-revisada` per un conflicte que només era allà.

## 1. L'ordre `fonts` de `xen-run` (24/12)

**Què hi ha ja a `main`:** `projectes.KindSources` (`fonts`), amb el camp `Sources`; la validació estricta l'accepta; `Replay` i l'agenda el llegeixen (`projectes/agenda.go`); la vista el salta. Cap ordre l'escriu, i cap prova el cobreix fora de la validació.

**Què falta:** una funció a `app/` que afegeixi l'esdeveniment, i l'ordre a `cmd/xen-run`. No toca cap camí sensible.

**Com ho provaria sense tocar els vectors:** amb un Xen sintètic creat dins la prova, no amb `testdata/trajectory-v2`. Les proves dels vectors, de `RulesHash` i de `DetectorsHash` han de passar sense cap canvi, i ho diria a la PR.

**Preguntes per a l'encàrrec:**

| # | Pregunta | Per què importa |
|---|---|---|
| 1 | Com sap l'ordre que és dins dels 14 dies? Amb el fitxer del sorteig (`--sorteig`), amb una data dins del programa, o amb totes dues? | Durant la validació el fitxer només el llegeix l'usuari `xen`. Si l'ordre depèn d'una opció, n'hi ha prou amb no passar-la per saltar-se el refús |
| 2 | La capçalera no canvia (doc 26 §1.1), i les àncores són «una per repo». Un repo afegit amb `fonts` queda sense àncora a la capçalera. Ja és correcte? | L'agenda tria «el repo on fa més dies que no s'ha començat un cicle»: cal dir què val un repo nou |
| 3 | En treure un repo, què passa amb les seves propostes obertes i amb els nodes ja llegits? | Proposo: no s'esborra res; simplement no s'hi torna a llegir, i `resposta` i `fet` continuen valent |
| 4 | L'ordre demana el Xen en pausa? Comprova que el token arriba al repo nou? | Proposo: no demana pausa (pren el bloqueig, com `resposta`) i no fa cap petició: si el token no hi arriba, el cicle següent dona `font_fallida` |

## 2. Les peces del pilot

### P1 · Un `xen-motor` per Xen

- **Avui:** `xen-api` té un sol `--compte` i un sol `--motor` (BUILDER259). `xen-motor` serveix un Xen.
- **Què és:** una unitat de `systemd` per Xen (plantilla `xen-motor@.service`), cadascuna amb el seu socket, i a `xen-api` una llista tancada «compte → socket». Un compte que no hi és rep un 403.
- **Depèn de:** res.
- **El que arrossega, i cal decidir a l'encàrrec:** el cicle diari també passa a ser per Xen (`xen.service` i el seu temporitzador), i el token de GitHub de cada provador és una credencial a part (CTO51). `xen-explica`, un per a tots o un per Xen. Com s'afegeix un provador a la llista (un fitxer que es rellegeix, o reiniciar `xen-api`).
- **Toca:** `cmd/xen-api/`, `cmd/xen-motor/`, `deploy/`. Sensible.

### P2 · Exportar des de l'app

- **Condició d'Albert a la CTO30.2** i promesa de la MARCA38: en qualsevol moment, també en pausa, sense demanar-ho a ningú.
- **Avui:** només exporta `xen-run`, al servidor. `xen-motor` té quatre ordres (`vista`, `resposta`, `fet`, `represa`) i `xen-api` no té la ruta.
- **Proposta del doc 20:** el navegador xifra la `.9x` amb una frase que el servidor no rep (el navegador ja sap crear un `9X02`, BUILDER160). Vol dir una ordre nova al motor que torni els blocs en clar (`trajectoria` i `obs/…`) i una ruta a `xen-api`.
- **Depèn de:** P1 només per a l'encaminament. Es pot fer sobre el motor únic d'avui, però toca els mateixos fitxers: millor **després** de P1.
- **Per decidir:** el límit de mida de la resposta del motor (avui pensat per a una vista); si baixar-se el Xen queda anotat al registre de seguretat; pantalla i textos (Marca).
- **Toca:** `cmd/xen-motor/`, `cmd/xen-api/`, `web/xen/`. Sensible.

### P3 · Esborrar el compte i el Xen

- **Avui:** `identitat/` no té cap cas d'ús d'esborrar. La retenció de 90 dies del registre de seguretat tampoc no està feta (BUILDER217).
- **Dues meitats:**
  - **Compte** (`identitat/`, `xen-id`): bloqueig immediat i esborrat en 30 dies com a màxim. Només depèn de P5 pels fitxers.
  - **Xen** (carpeta, credencial, unitat i entrada de la llista): depèn de **P1**, que és qui sap quin Xen és de quin compte.
- **Bloquejat per decisions que no són meves:** si el compte s'esborra alhora que el Xen (Albert; Marca proposa que sí), i la data de fi del pilot.
- **Avui no quadra amb la política:** la còpia diària al portàtil d'Albert es guarda 60 dies, i la política promet 30 també a les còpies. Cal excloure'n els provadors o escurçar-la, i confirmar la rotació d'OVHcloud. És una decisió d'operació, no de codi.
- **Toca:** `identitat/`, `cmd/xen-id/`, `deploy/`. Sensible.

### P4 · Registre d'obertures (MARCA40)

- **Què promet:** cada vegada que una persona obre el registre d'un provador, queda anotat qui, quan i per què, i el provador en rep avís. La política diu que ha de cobrir també les ordres que s'executen directament al servidor.
- **El difícil no és anotar, és que no hi hagi cap altre camí.** Avui qui administra pot fer `sudo -u xen xen-run show` o llegir el fitxer. Una anotació només val si llegir el registre d'un provador passa per una sola ordre que anota abans d'ensenyar res.
- **Per decidir a l'encàrrec:**
  - què compta com a obertura (`show`, `vista`, `exporta`, llegir el fitxer) i què no (el cicle diari, `verify`, la còpia xifrada);
  - on viu l'anotació. Proposo un registre encadenat amb hash, com el de `identitat/`, fora de la carpeta del Xen;
  - com arriba l'avís: per correu (depèn del port `Correu` de `xen-id` i del proveïdor de correu), dins l'app, o tots dos;
  - el termini de retenció, que a la política és un [PENDENT].
- **Límit que caldrà dir:** contra qui té `root` al VPS, l'anotació no és una barrera; és un procediment i una prova de bona fe. L'avís i la política no haurien de prometre més que això.
- **Depèn de:** P1 (quin compte s'ha d'avisar), del proveïdor de correu si l'avís és per correu, i de Marca pel text de l'avís.
- **Toca:** `cmd/xen-run/` o una ordre nova, `deploy/` (regles de `sudo`), potser `cmd/xen-id/`. Sensible.

### P5 · Decisions d'un sol compte

Les cinc que el registre de decisions marca per revisar abans del primer provador:

| Decisió | Avui | Amb més d'un compte |
|---|---|---|
| BUILDER208 | La contrasenya arriba per TLS i el servidor en fa l'Argon2id; no hi ha derivació al client | Només cal amb custòdia, i durant el pilot no n'hi ha (CTO30.2). Proposo **deixar-la com és** i dir-ho |
| BUILDER212 | Un compte és una fila JSON; un testimoni es busca recorrent-los tots | Índex pel hash. Canvi dins l'adaptador `sqlite` |
| BUILDER213 | Un sol fil dins del servei i quatre Argon2id alhora | Amb pocs provadors aguanta. Proposo **mesurar-ho** abans de canviar res |
| BUILDER214 | `ErrEspera` revela que el compte existeix | Amb provadors és una fuita de qui té compte: la resposta ha de ser igual |
| BUILDER217 | El registre de seguretat no caduca | Esborrat als 90 dies (CTO30.5) |

- **Depèn de:** res. **Toca:** `identitat/`, `adapter/comptes/sqlite`, `cmd/xen-id/`. Sensible.
- Comparteix fitxers amb la meitat «compte» de P3: mateixa branca, o P5 primer.

### E22 · Telemetria

| Part | Què | Depèn de |
|---|---|---|
| T1 | Paquet `telemetry/`, catàleg `v1`, vectors, proves a–d, `xen-porta`, guió a `deploy/` (Caddy, Umami, Postgres, usuaris, tallafoc, tasques nocturnes) | El catàleg sencer del lliurament 07; la versió d'Umami fixada. Comparteix el `Caddyfile` amb l'E21b |
| T1b | `xen-run comptadors` i la bústia | T1 (el catàleg) |
| T2 | Port en TypeScript, interruptor, «Què enviem» | T1 i les pantalles de Marca |

- **No depèn de P1–P5.** És el carril més independent i el més llarg (el doc 25 hi posa 3 dies).
- **No es pot provar al VPS fins després del 12/1:** a `main` hi arribarà provat només en local i al CI, i ho diré així.
- **Dos riscos que el doc 24 ja apunta:** si Umami s'instal·la bé sense Docker i amb usuari propi, i si neutralitzar-ne la sessió i arrodonir les hores aguanta. Si no, el pla B és el col·lector propi (opció B de la CTO43), sense canviar ni el port ni el catàleg. Proposo comprovar-ho **el primer dia**, abans d'escriure el guió.
- `xen-run comptadors` no s'ha d'executar durant la validació (CTO62 bis). Com que no hi ha desplegament fins al 12/1, n'hi ha prou que la unitat no existeixi.

### E24 · Preparació de l'auditoria

- ASVS nivell 2, model d'amenaces d'una màquina amb fonts i model, i procediment de bretxes. Només documents.
- **Es pot començar ja**, però s'ha de tancar l'últim: el model d'amenaces ha de descriure P1–P4 i l'E22 tal com quedin.

## 3. Què pot anar en paral·lel

```
Carril A (motor i API)   P1 ──► P2 ──► P4
Carril B (comptes)       P5 ──► P3 (compte) ─┐
                                 P3 (Xen) ◄──┴── necessita P1
Carril C (telemetria)    T1 ──► T1b ──► T2 (amb Marca)
Carril D (documents)     E24: esborrany ara, tancament al final
```

- **A, B, C i D no comparteixen fitxers de codi**, tret dels de la taula de sota.
- **Dins de cada carril, una PR darrere l'altra.** P2 i P4 toquen els mateixos fitxers que P1.
- **L'ordre `fonts` va abans de tot** i és a part: només `app/` i `cmd/xen-run/`.

**On xocaran les branques:**

| Fitxer | Qui el toca | Què proposo |
|---|---|---|
| `cmd/xen-api/main.go`, `cmd/xen-motor/main.go` | P1, P2, P4 | En sèrie, dins del carril A |
| `web/xen/` | P2, P3, P4 (avís), T2 | Una PR per pantalla; cap abans del text de Marca |
| `deploy/e21/` (unitats, `Caddyfile`, instal·lador) | P1, P3, P4, T1 | P1 primer; T1 en una carpeta pròpia (`deploy/telemetria/`) |
| `arch_test.go`, `security/camins-sensibles.txt` | Gairebé totes | Canvis petits; el conflicte és fàcil, però treu l'etiqueta |
| `VERIFICATION.md` | Totes | Vegeu §5 |

## 4. El que no depèn del Builder

| Què | De qui | Què bloqueja |
|---|---|---|
| Data de fi del pilot | Albert, després del 13/1 | L'avís i la política. No bloqueja cap codi |
| Si el compte s'esborra amb el Xen | Albert | P3 |
| Proveïdor de correu a la UE | Albert | L'avís per correu de P4; els correus de `xen-id` amb provadors |
| Còpia diària de 60 dies contra la promesa de 30 | CTO i Albert | Que la política sigui certa (P3) |
| Pantalles i textos: exportar, esborrar, avís d'obertura, interruptor | Marca | P2, P3, P4 i T2 a `web/xen/` |
| Si el Xen dels provadors fa servir un model extern | CTO i Albert | La política; `xen-explica` a P1 |
| Avaluació d'impacte (CTO30.5) | Albert | Convidar ningú. No bloqueja cap codi |

## 5. Capacitat i procés

- **Són unes deu PR sensibles** abans del 12/1 (P1, P2, P3 en dues, P4, P5, T1, T1b, T2, i el que surti de les proves). Cadascuna vol la revisió del CTO i l'etiqueta d'Albert.
- **El 22/12, les PR 126, 135 i 139 van perdre l'etiqueta per un conflicte al final de `VERIFICATION.md`**, sense cap canvi de codi. Amb quatre carrils passarà a cada fusió.
- **Proposta:** que cada PR escrigui la seva secció en un fitxer propi (per exemple `docs/verificacio/NN_nom.md`) i que `VERIFICATION.md` sigui l'índex, que es posa al dia en una PR de documents quan toqui. És una decisió de l'AGENTS.md («mantenir VERIFICATION.md»): la proposo, no la faig.
- **El `verify` del CI** va passar de just (12 minuts) a tenir marge amb la PR 137. Les proves noves del pilot hi tornaran a sumar; ho miraré a cada PR.

## 6. Ordre que proposo

1. **Fins al 24/12:** l'ordre `fonts`. Les correccions de la prova 1.
2. **26–29/12:** el que surti de la prova 2 i de l'E21b. En paral·lel, **P1** i **P5**, i la comprovació d'Umami de l'E22.
3. **30/12–12/1** (res al VPS): **P2**, **P3**, **P4**, **T1**, **T1b** i l'**E24**. **T2**, quan hi hagi les pantalles.
4. **Després del 12/1:** desplegament de tot, amb un runbook per peça.

Si només hi cap una part abans del 12/1, la prioritat que em sembla coherent amb la MARCA39 és: P1, P2, P3, P4 (condicions per convidar ningú), després P5, i l'E22 i l'E24 al final. La decisió és del CTO i d'Albert.
