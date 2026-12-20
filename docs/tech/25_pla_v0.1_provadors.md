# 25 · Pla d'implementació de la v0.1: els primers provadors amb el seu Xen

20/12/2026 · CTO (Claude) · Estat: **proposta**. Res d'aquest document queda aprovat fins que Albert ho digui. Les decisions noves (CTO50–CTO61) són **proposades**.

Llegit abans d'escriure: registre de decisions (fins a CTO32-tel), `docs/CONTEXT_ADVISOR.md`, docs 14, 20, 21, 22, 23 i 24, GTM 03 i 04, Signals (`docs/gtm/06_signals.md`, a la branca de la PR 66, encara no a `main`) i el full de MARCA2–MARCA8.

---

## 0. En poques paraules

- **Objectiu de la v0.1:** 30–50 provadors de la llista d'espera tenen el seu propi Xen, que fa un cicle real cada dia (Wikidata i Wikipedia), i el miren i el valoren (Guardar / Segueix) des del mòbil. **Èxit:** un provador valora el seu Xen almenys 4 dies de 7 i guarda o segueix almenys 2 troballes per setmana.
- **La decisió que ho canvia tot (CTO50):** on corre el Xen de cada provador. Recomano que **corrin tots al VPS**, com el teu, i que el mòbil només els miri. És l'única manera que el cicle passi cada dia encara que el provador no obri l'app, i és la més ràpida de construir. El preu: durant el pilot, 9xadn pot llegir el diari dels provadors (CTO51). A canvi, ningú no pot perdre la memòria del seu Xen, i desapareixen la partició de la clau i el guardià en un altre proveïdor, que xocaven amb la teva ordre d'una sola màquina.
- **Tot en una màquina**, tal com vas ordenar: el VPS-2 d'OVHcloud que ja tens. **Cost mensual nou: 0 €.** L'únic cost nou és puntual: l'auditoria externa (cal demanar pressupost).
- **Dates objectiu:**

| Fita | Data | Què |
|---|---|---|
| F0 | **Dl 21/12** | El Xen #1 neix al VPS i fa el primer cicle |
| F1 | **Dl 28/12** | 7 dies reals tancats; Diari del Xen #1 publicable el **Dc 30/12** |
| F2 | **Dc 30/12** | Regles v3 congelades per als provadors, amb la porta de qualitat passada |
| F3 | **Dv 8/1** | Tota la plataforma del provador a `main`, amb proves |
| F4 | **Dt 12/1** | Desplegada al VPS; tu fas de provador 0; comença l'auditoria |
| F5 | **Dj 21/1** | Porta del primer provador extern: auditoria tancada, RGPD i textos |
| F6 | **Dv 22/1** | Invitació del lot 1 (10 provadors) |
| F7 | **Dv 29/1** | Lot 2 (fins a 50) si la primera setmana va bé |
| F8 | **Dg 7/2** | Primera lectura de la mètrica d'èxit (2 setmanes del lot 1) |

- **Si vols anar més de pressa**, l'únic tall que guanya de debò és fer l'auditoria després del lot 1 (CTO58, opció B): el primer provador entraria el **Dc 13/1**. No el recomano.
- **El que necessito de tu aquesta setmana:** les decisions CTO50–CTO54 i la CTO60 (dimarts 22/12), demanar pressupost d'auditoria abans de Nadal, i fer F0 dilluns (unes 2 hores al VPS).

---

## 1. Abast: què entra i què no

| # | Peça de l'encàrrec | A la v0.1? | Com |
|---|---|---|---|
| 1 | Cicle diari real (B4/B5), naixement al VPS (CTO39), prova de 7 dies, Diari del Xen #1 | **Sí, sencer** | F0–F1. És el camí crític del principi |
| 2 | PWA del provador: troballes del dia i valoració, primera vista segons MARCA2 | **Sí** | Encàrrecs E16–E18. Necessita que aixequis la pausa D13 per a poques pantalles (CTO60) |
| 3 | Comptes amb 2FA, recuperació de contrasenya, recuperació diferida de 7 dies, `.9x` v2, segur per disseny | **Sí, amb un canvi de disseny** | Amb el Xen al servidor (CTO50–CTO51), la recuperació de 7 dies ja no necessita partir cap clau ni cap guardià (CTO53). La `.9x` v2 és l'exportació del provador (E13) |
| 4 | Invitació des de MailerLite fins a l'alta | **Sí** | Codis d'un sol ús importats a MailerLite, sense clau d'API al VPS (CTO59, E20) |
| 5 | Telemetria MARCA9–MARCA13 | **Sí, capes 1–3** al VPS del Xen (CTO32-tel, CTO49) | E19. La pàgina pública `/estat` (aspecte) i el Bugsink de la T3 queden fora |
| 6 | Signals (SIG0–SIG12) | **Sí, amb prioritat baixa** | E23, quan la línia principal està esperant l'auditoria. Depèn que signis les regles i que la PR 66 sigui a `main` |

Res no queda fora de l'encàrrec. Sí que en queden fora coses que el pla anterior donava per fetes (§9).

---

## 2. Com queda el sistema

```
                    internet (només 443)
                           │
                    Caddy (usuari caddy)
        ┌──────────────────┼───────────────────────┐
  app.9xadn.com      app.9xadn.com/api       u.9xadn.com/v1/s
   (PWA estàtica)          │                        │
                    xen-api (usuari api)       xen-porta (usuari porta) → Umami → Postgres
                    sense disc del Xen,             (CTO49, sense canvis)
                    sense sortida
                      │            │
            socket local      socket local
                      │            │
          xen-id (usuari id)   xen-motor (usuari xen) ── sortida només a www.wikidata.org i *.wikipedia.org
          SQLite dels comptes  únic que llegeix i escriu diaris (/var/lib/xen, 0700)
          sortida només SMTP   cicles diaris de tots els Xens, naixements, feedback
          (proveïdor UE)       escriu «vistes» de només lectura per a xen-api
```

Idees que sostenen el disseny (hexagonal, CTO10):

- **El domini no canvia de forma.** `explore/` continua pur. Cada Xen de provador és una carpeta com la del Xen #1, amb el seu diari (`Trajectory` v1, congelat per la CTO13) i el seu `life.json` amb `Birth: "life"`.
- **Un sol escriptor de diaris: `xen-motor`.** És `xen-run` convertit en servei: fa el `tick` de tots els Xens a l'hora fixada, i atén per un socket local una llista tancada d'ordres (`cerca`, `neix`, `feedback`, `vista`, `exporta`). El bloqueig amb enllaç dur de la PR 57 continua valent.
- **`xen-api` no toca cap diari.** Llegeix les **vistes** (un fitxer per Xen amb el que mostra l'app: el resultat d'avui, les últimes troballes amb títol, resum i enllaç, l'ADN) i passa ordres al motor. Si algú trenca `xen-api`, veu el que els provadors ja veuen a l'app i prou.
- **Ports nous:** `Pages` (títol i resum de Wikipedia de la troballa, només per mostrar; CTO1), `Vista` (escriure la projecció per a l'app), `Identitat` (servidor de comptes, ja al doc 20 §7), `Correu`. Adaptadors substituïbles: `memory` per a proves, `files`, `sqlite`, `smtp`.
- **Res de la telemetria pot llegir el Xen** (CTO47, CTO49). La mètrica d'èxit no surt de la telemetria sinó dels diaris, al motor (CTO57).

---

## 3. Fites i criteri de «fet»

| Fita | Data | Fet vol dir… |
|---|---|---|
| **F0 · Naixement del Xen #1** | Dl 21/12 | (1) `wd-sample-v1` gravat al VPS i la CTO36 executada: el motor supera l'atzar en ≥ 3 de 5 àncores, o tu has decidit començar igualment; (2) instal·lat amb el runbook (doc 14 §10); (3) `xen-run neix` fet, `life.json` i diari amb `Birth: "laboratori"`; (4) primer cicle a mà, `xen-run verify` correcte; (5) temporitzador actiu. **Requisit previ:** que aprovis o rebutgis les CTO24–CTO29, que ja són al codi i de les quals depèn la fila DIA6-v2 |
| **F1 · 7 dies reals** | Dl 28/12 (Diari publicable Dc 30/12) | (1) 7 cicles en 7 dies UTC diferents (CTO38: si se'n perd un, l'execució s'allarga i F1 es mou, F3 no); (2) `verify` reprodueix el diari byte a byte cada dia; (3) cap petició fora de Wikidata i Wikipedia, cap cicle per sobre de 60 peticions; (4) la còpia `.9x` v2 del Xen #1 es reprodueix en un altre equip (E13); (5) el **Diari del Xen #1** existeix com a fitxer generat del diari (E12): per dia, resultat, troballa amb enllaç i el camí en paraules, sense el diari complet (GTM4). Publicar-lo a la web és cosa de GTM |
| **F2 · Regles v3** | Dc 30/12 | (1) Regles v3 a `main` amb vector de prova; el Xen #1 continua amb v2; (2) **porta de qualitat (§6)** passada: el panell de troballes que valores tu dona ≥ 60 % «bona» o «passable» i ≤ 15 % «dolenta»; (3) T amb v3 sobre `wd-sample-v1` no pitjor que amb v2 (validació, una sola execució) |
| **F3 · Plataforma a `main`** | Dv 8/1 | E13–E22 fusionats; CI verd amb la feina `seguretat` (E11); prova d'extrem a extrem automàtica: invitació → alta amb TOTP → naixement amb primer cicle en directe → feedback → cicle de l'endemà amb rellotge fals → exportació `.9x` → recuperació diferida de 7 dies amb rellotge fals |
| **F4 · Desplegament i provador 0** | Dt 12/1 | (1) Has executat la guia de `deploy/` al VPS sense aturar el Xen #1; (2) des de fora només respon el 443, i només `app.9xadn.com` i `u.9xadn.com/v1/s`; (3) tens compte i un Xen de provador nascut des del mòbil, i el veus l'endemà; (4) telemetria capes 1–3 rebent dades; (5) l'auditor té accés |
| **F5 · Porta del primer extern** | Dj 21/1 | (1) Auditoria feta, troballes altes i crítiques corregides i tornades a provar; (2) avaluació d'impacte RGPD signada per tu; (3) avís de privacitat i condicions del pilot publicats (inclou que 9xadn pot llegir el diari durant el pilot, CTO51); (4) llicència o condicions d'ús decidides (§8, dependència D-L); (5) `security.txt` i procediment de bretxes, provat un cop en simulacre; (6) còpia de seguretat restaurada una vegada de prova |
| **F6 · Lot 1** | Dv 22/1 | 10 invitacions enviades des de MailerLite; ≥ 7 altes en 72 h; tots els cicles de la nit fets |
| **F7 · Lot 2** | Dv 29/1 | Setmana 1 del lot 1 sense cap incident crític ni alt obert, ≥ 95 % dels cicles fets, cap Xen sense cicle 2 dies seguits. Llavors, invitacions fins a 50 |
| **F8 · Mètrica** | Dg 7/2 | Informe agregat de la mètrica d'èxit (CTO57) de les setmanes 1 i 2 del lot 1, amb recomptes (n < 20) |

---

## 4. Encàrrecs per al Builder

**Numeració.** Continuo la sèrie d'encàrrecs (01–10 ja existeixen; la T1 del doc 24 queda absorbida a l'E19). No faig servir «BUILDER1…» perquè `BUILDERn` ja és la numeració de les decisions del Builder (BUILDER1–BUILDER129 ja existeixen al repo) i les confondríem.

Dies = dies de feina del Builder. Cada encàrrec és una PR que reviso jo (amb la revisió de seguretat de la CTO32.5 quan toca servidors, claus, xarxa, `deploy/` o CI) i fusiones tu.

| Encàrrec | Què | Depèn de | Dies | Data objectiu |
|---|---|---|---|---|
| **E11** · Gate de seguretat al CI (S1) | Feina `seguretat` en paral·lel: `govulncheck`, `npm audit` (alta i crítica), `gitleaks`, SBOM amb `syft`, accions fixades per SHA, execució diària; comprovació `revisio-seguretat` per als camins sensibles | Aprovar CTO32.3 i CTO32.5 | 0,5 | Dt 22/12 |
| **E12** · Diari del Xen #1 publicable | `xen-run diari-public --dia D`: JSON i Markdown per dia (resultat, etiqueta de la troballa en ca/es/en, enllaç a Wikipedia, camí en paraules a partir de les relacions), sense QID crus, sense hores exactes, sense el diari complet. Proves amb fixture | B5 (a `main`) | 0,5 | Dc 23/12 |
| **E13** · `.9x` v2 (B6) | Capçalera `9X02` amb clau de dades i ranures (només `frase` a la v0.1; tipus desconeguts es conserven, CTO16), vectors compartits Go/navegador, exportació des del CLI i des del navegador (WASM: la frase mai arriba al servidor), migració de lectura `9X01`, reproduir en un altre directori = mateix diari | CTO51 | 1 | Dl 28/12 |
| **E14** · Comptes: `identitat/` i `cmd/xen-id` | Domini pur (contrasenya ≥ 12, TOTP RFC 6238 amb vectors, 10 codis, límits d'intents amb rellotge injectat, restabliment, **recuperació diferida de 7 dies** com a màquina d'estats, invitacions); servei amb SQLite (WAL), sessions, correu per port `Correu` (fitxer a proves, SMTP en producció), límits per IP, mida màxima de petició, secrets TOTP xifrats amb clau fora de la base. Dependències noves justificades a la PR (`golang.org/x/crypto`, `modernc.org/sqlite`) | CTO52, CTO53, CTO59 | 3 | Dc 30/12 |
| **E15** · `xen-motor`: molts Xens | `xen-run` com a servei: `tick` de tots els Xens en sèrie, repartits en una finestra nocturna; un error en un Xen no atura els altres; socket local amb ordres tancades i validades (`cerca`, `neix`, `feedback`, `vista`, `exporta`); naixement amb **primer cicle en directe** (MARCA2) i progrés a la vista; feedback a la cua del Xen, aplicat amb el bloqueig; port `Pages` (resum REST de Wikipedia, dins del pressupost de 60) i port `Vista`; comptadors de la capa 3 a la bústia (CTO49 punt 7). **Abans de començar:** llegir la política d'accés actual de Wikimedia (pàgina «Wikimedia APIs/Access policy» a mediawiki.org; jo no l'he pogut obrir) i aplicar-la (`maxlag`, `Retry-After`, lots de 50) | B5, CTO50, CTO54, CTO55 | 2 | Dj 31/12 |
| **E16** · Regles v3 i porta de qualitat | Tipus exclosos, article obligatori en un idioma del provador, fins a 2 troballes per cicle si cal (CTO56); gravació de desenvolupament `wd-sample-dev` (10 àncores noves, al VPS, la fas tu en ~1 h); panell de qualitat exportat en un full per valorar; vector de prova v3 | Dades dels dies 1–5 del Xen #1, CTO56 | 1,5 | Dc 30/12 |
| **E17** · `xen-api` | API JSON per a la PWA: sessió (valida amb `xen-id`), avui, historial, troballa, feedback, cerca de punt de partida, naixement, estat del naixement, exportació; esborrat del compte; cap accés al disc del Xen; sense sortida de xarxa; capçaleres i límits (CTO32.4) | E14, E15 | 1 | Dl 4/1 |
| **E18** · PWA del provador | Sobre l'esquelet React + WASM actual, pantalles de la CTO60 en baixa fidelitat: entrada (correu, contrasenya, TOTP), alta per invitació amb configuració del TOTP i codis, naixement (curiositat → triar entre 5 candidats → primer cicle en directe), **avui** (troballa, res, font fallida o pausa, MARCA2) amb Guardar / Segueix (i Per aquí no / Ja ho sabia, si UX ho vol), ADN i recorregut a un toc, exportar `.9x`. Vista d'avui en memòria cau per obrir-la sense xarxa. Només en català (MARCA6) | E17, E13, dissenys de la CTO60 | 3 | Dc 7/1 |
| **E19** · Telemetria (T1 + T2) | Port `Telemetry` a `app/`, catàleg tancat `telemetry/catalog.v1.json` amb vectors Go/TS i proves a–d, `xen-porta`, Umami + Postgres sense Docker, capa 1 (pàgines i naixement O1–O6), capa 2 amb interruptor apagat fins al sí i «Què enviem», capa 3 per la bústia; `estat.json` agregat (n ≥ 20) | CTO40, CTO41, CTO43, CTO44, CTO47, CTO49; T2 després de l'E18 | 3 | Dv 8/1 |
| **E20** · Invitacions i mètrica | `xen-id invita --lot N --entrada llista.csv` (genera un codi d'un sol ús per correu, desa només el hash, caduca als 14 dies) → CSV per importar a MailerLite; `xen-run cohort --setmana`: mètrica d'èxit agregada (CTO57) | E14, E15, CTO57, CTO59 | 0,5 | Dv 8/1 |
| **E21** · Desplegament | Guia i guió a `deploy/` per a tot el §2: usuaris, `systemd` endurit (`systemd-analyze security` ≤ 2,0 als serveis exposats), tallafoc d'entrada (SSH, 443) i de sortida per servei, Caddy, còpia nocturna xifrada amb `age`, avisos si un servei cau, `security.txt`, procediment de restaurar. Instal·lar **sense aturar** el Xen #1 | E14–E20 | 1 | Dv 8/1 |
| **E22** · Preparació de l'auditoria | Autoavaluació OWASP ASVS nivell 2, model d'amenaces actualitzat a l'arquitectura d'una màquina (substitueix doc 21 §1.5–§1.8 per a la v0.1), annex tècnic per a l'avaluació d'impacte RGPD, esborrany del procediment de bretxes | E21 | 0,5 | Dl 11/1 |
| **E23** · Signals | El que diu el §7 del doc 06 de GTM: `signals/fonts.json`, recollidor `cmd/observa` (reaprofita el parser de `cmd/digest`), senyals del laboratori a partir de `results.json`, esquema i `comprova.py`, fluxos de GitHub Actions que obren una PR del robot, `generar.py` llegint `signals/senyals/`. Cap xarxa del Xen ni del VPS | Signatura de SIG1–SIG12, PR 66 a `main` | 1,5 | Dv 15/1 |

**Total:** uns 19 dies del Builder entre el 21/12 i el 15/1. Hi caben perquè el Builder pot portar dues branques alhora; el coll d'ampolla real és que tu fusionis (vegeu el risc R3).

---

## 5. Camí crític i paral·lel

**Camí crític (si es retarda, es retarda el primer provador):**

```
CTO50–54 (Dt 22/12) → E14 comptes (Dc 30/12) → E17 API (Dl 4/1) → E18 PWA (Dc 7/1) → E19 T2 (Dv 8/1)
   → E21 desplegament (Dt 12/1) → auditoria (12–15/1) → correccions (18–20/1) → F5 (Dj 21/1) → lot 1 (Dv 22/1)
CTO60 (Dt 22/12) → pantalles de Marca/UX (Dl 28/12) ─┘ (entra a l'E18)
Pressupost d'auditoria demanat abans del 24/12 ─────────→ auditoria reservada per a la setmana de l'11/1
```

**En paral·lel, sense tocar el camí crític:**

| Línia | Quan | Qui |
|---|---|---|
| Xen #1: 7 dies reals i Diari #1 (F0–F1) | 21–30/12 | Tu (F0), el VPS sol, Builder (E12) |
| Regles v3 i porta de qualitat (F2, E16) | 26–30/12 | Builder, tu valores el panell (~1 h) |
| `.9x` v2 (E13), gate CI (E11) | 21–28/12 | Builder |
| Motor de molts Xens (E15) | 28–31/12 | Builder |
| Avaluació d'impacte RGPD, avís de privacitat, condicions del pilot, llicència | 28/12–20/1 | Tu, amb Marca/GTM per als textos |
| Signals (E23) | 12–15/1, mentre l'auditor treballa | Builder, després de la signatura |

**Regla que es manté:** durant els 7 dies reals (21–27/12) no s'instal·la res al VPS. Tot el que es construeix es prova al CI i en local, i es desplega a F4.

---

## 6. Riscos principals

| # | Risc | Probabilitat | Com el mitigo |
|---|---|---|---|
| **R1** | **Troballes pobres amb Wikidata real.** Els mons sintètics no diuen res de la qualitat real. Wikidata està plena d'elements que no són temes: articles científics (els enllaços entrants per «cita» poden inundar la cerca), pàgines de desambiguació, llistes, categories, plantilles, noms i cognoms, anys | **Alta** | (1) CTO36 a F0 amb alarma. (2) Regles v3 (CTO56): tipus exclosos, article obligatori en un idioma del provador, porta mínima d'enllaços per a l'àncora. (3) **Porta de qualitat humana (F2):** 10 àncores noves × 7 cicles sobre `wd-sample-dev`; tu valores cada troballa com a bona, passable o dolenta; cal ≥ 60 % bona+passable i ≤ 15 % dolenta, o no es convida ningú. (4) El provador tria el punt de partida d'una llista (CTO55), no text lliure. (5) Al pilot, informe de cada matí: % de cicles amb troballa, «res», font fallida; si baixa del 40 % en tots els Xens dos dies seguits, t'aviso |
| **R1b** | **L'aritmètica de la mètrica.** Amb 1 cicle al dia i com a molt 1 troballa per cicle, un Xen dona com a molt 7 troballes per setmana. Si troba en el 50 % dels cicles (3–4 per setmana), el provador hauria de guardar o seguir més de la meitat, i valorar 4 dies de 7 seria impossible per a un Xen que només troba 3 dies | **Alta** | CTO56: fins a 2 troballes per cicle (dins de les 60 peticions) si al Xen #1 la taxa de troballa és < 70 %. CTO57: un provador que la setmana ha tingut < 4 dies amb troballa no compta com a fracàs seu, sinó del motor (separa valor i motor, D12) |
| **R2** | **Tot en una màquina.** Comptes, diaris dels provadors, telemetria i el Xen #1 al mateix VPS, amb el 443 obert | Mitjana | Un sol escriptor de diaris (`xen-motor`) sense cap port obert; `xen-api` i `xen-porta` sense accés a `/var/lib/xen` ni sortida; un usuari per peça, `systemd` endurit; còpies xifrades; auditoria abans del primer extern. El risc residual (una fallada que arribi a administrador) l'acceptes amb la teva ordre i ho dic a la CTO54 |
| **R3** | **Fusionar durant les festes.** El pla vol una PR al dia de mitjana del 21/12 al 8/1 | Alta | Reviso cada PR en < 2 h des que s'obre; agrupo PR petites; el que no depèn de tu (proves, CI) avança igualment. Si no pots fusionar del 24 al 27/12, F3 passa al Dt 12/1 i F6 al Dt 26/1 |
| **R4** | **Auditoria no disponible al gener.** Moltes empreses tanquen fins al 7/1 | Mitjana | Demanar 2–3 pressupostos abans del 24/12 amb abast tancat (§8 CTO58). Si ningú pot la setmana de l'11/1, el lot 1 es mou a la setmana següent; no tallo l'auditoria sense que ho decideixis |
| **R5** | **Wikimedia ens limita o ens bloqueja** (50 Xens × 60 peticions = ~3.000 peticions al dia des d'una IP) | Baixa-mitjana | En sèrie, repartides en una finestra de nit, `maxlag`, respectar `Retry-After`, `User-Agent` amb https://qtorb.com (CTO2), una entitat no es torna a llegir (CTO37). El Builder llegeix la política vigent abans de l'E15 (jo no l'he pogut obrir) |
| **R6** | **El TOTP obligatori espanta públic general al mòbil** i perdem provadors a l'alta | Mitjana | Pas a pas clar a l'alta (disseny de UX), codis de recuperació, i comptar a la capa 1 on s'atura cada alta. Si a F6 menys de 7 de 10 acaben l'alta, ho porto a decidir |
| **R7** | **Legal:** el servidor guarda diaris que poden revelar interessos sensibles (salut, religió…) | Mitjana | Avaluació d'impacte abans de F5, dades mínimes (correu, contrasenya amb hash, secret TOTP xifrat, diari), esborrat en ≤ 30 dies, exportació `.9x`, avís clar (CTO51) |
| **R8** | **Es perd un dia del Xen #1** (CTO38) | Baixa | F1 s'allarga un dia; la línia del provador no en depèn |

---

## 7. Infraestructura i cost mensual

| Màquina / servei | Què hi va | Cost mensual |
|---|---|---|
| **VPS-2 d'OVHcloud (Estrasburg), el que ja tens** | Xen #1; `xen-motor` amb tots els Xens dels provadors; `xen-api`; `xen-id` amb SQLite; Caddy (PWA estàtica i API); `xen-porta`, Umami i Postgres (CTO49) | **0 € nou** (el que ja pagues) |
| Recursos del VPS | 50 Xens: ~3.000 peticions al dia i desenes de MB de disc a l'any. Umami + Postgres limitats a 1,5 GB i 1 CPU (CTO49). Sobra marge als 4 vCore / 8 GB / 75 GB | — |
| Còpies | Backup automàtic d'OVHcloud (ja inclòs) + còpia nocturna xifrada amb `age` que baixa el teu ordinador (la clau privada no és al VPS) | 0 € |
| Correu dels comptes (verificació, restabliment, avisos de recuperació) | Proveïdor transaccional europeu per SMTP; el pla gratuït de Brevo dona 300 correus al dia, prou per a 50 persones. Domini remitent amb SPF, DKIM i DMARC | 0 € (confirmar condicions en contractar) |
| Llista d'espera | MailerLite, pla gratuït (GTM9) | 0 € |
| Web pública | GitHub Pages, com ara (GTM7) | 0 € |
| Dominis | `app.9xadn.com` i `u.9xadn.com` al DNS d'OVH que ja tens (CTO61) | 0 € |
| GitHub | Repo privat; Signals cap dins dels minuts gratuïts d'Actions. La protecció de branca obligatòria (CTO32.5 A) necessita GitHub Pro | 0 €, o uns 4 $/mes si actives Pro |
| **Puntual** | Auditoria externa acotada (CTO58) | **Cal demanar pressupost** |

---

## 8. Decisions que necessito d'Albert

Les numero a partir de la CTO50 (la CTO49 és l'última; cap PR oberta en fa servir de més altes). Les que diuen «per a dimarts» són al camí crític.

### CTO50 · On corre el Xen de cada provador (per a dimarts 22/12)

| Opció | Pros | Contres |
|---|---|---|
| **A · Al VPS, com el teu** (el mòbil només el mira i el valora) | El cicle passa cada dia encara que el provador no obri l'app: és vida autònoma de debò. Reaprofita B4/B5 i la CTO39 tal com són. El més ràpid de construir. Ningú no perd mai la memòria | 9xadn pot llegir els diaris (CTO51). Concentra dades al VPS |
| B · Al mòbil (PWA amb el nucli WASM; el cicle es fa quan s'obre l'app) | La memòria no surt del dispositiu (D04, MARCA11) | Si el provador no obre l'app, el Xen no viu: contradiu «surt sol cada dia» i fa impossible la mètrica. 60 peticions des del mòbil a cada obertura. Cal portar B4 al navegador i canviar la CTO2 (ja no surt només del VPS). Afegeix 1–2 setmanes |
| C · Al VPS, però amb el diari xifrat amb una clau que només té el provador | Sembla el millor dels dos | No funciona: el motor ha de llegir el diari sencer per fer cada cicle. Només es pot si el provador obre l'app cada dia, i llavors és la B |

**Recomanació: A**, com a excepció del pilot (amplia l'excepció de la CTO4 v2 als provadors). La B torna quan es reprengui la UI i el Xen pugui viure al dispositiu (§9).

### CTO51 · Què guarda 9xadn i què es promet durant el pilot (per a dimarts 22/12)

Conseqüència de la CTO50 A. **Modifica, només per a la v0.1, la CTO30.2 i la CTO30.3** (clau embolcallada que 9xadn no pot obrir) **i la CTO31** (partició de la clau 2 de 2, guardià en un altre proveïdor, còpia xifrada al servidor).

| Opció | Què vol dir |
|---|---|
| **A · Diari al servidor, llegible per 9xadn amb accés restringit; `.9x` v2 exportable i xifrada al navegador** | El diari és a `/var/lib/xen` (només l'usuari `xen`); cap persona hi entra fora d'una incidència registrada; còpies xifrades; el provador pot baixar la seva `.9x` xifrada amb una frase que el servidor no veu, i esborrar-ho tot. El text als provadors ho diu clar: «durant el pilot, el teu Xen viu als nostres servidors i tècnicament el podem llegir» |
| B · Mantenir la custòdia Z i la partició de la clau | Només té sentit amb la CTO50 B |

**Recomanació: A.** Marca i GTM han d'ajustar la promesa als provadors (MARCA11 diu que el diari no surt del dispositiu); jo no toco els textos.

### CTO52 · On viu el servidor de comptes (per a dimarts 22/12)

La CTO30.4 recomanava un segon VPS i la CTO31 un guardià en un altre proveïdor. Xoca amb la teva ordre («ho poses tot a la mateixa màquina», «no penso contractar nova màquina, ni ara ni d'aquí 1 mes»).

| Opció | Pros | Contres |
|---|---|---|
| **A · Al VPS del Xen, aïllat com la CTO49** (usuari propi, SQLite propi, sortida només a l'SMTP, sense accés a `/var/lib/xen`) | Compleix la teva ordre. 0 € | Una fallada greu que arribi a administrador ho exposa tot alhora (R2) |
| B · Un segon VPS | Separació real | Contra la teva ordre |
| C · Servei de comptes gestionat de tercers | Menys codi | Vas demanar servidor de 9xadn; un encarregat més |

**Recomanació: A.** Amb la CTO51 A ja no cal cap guardià. Si rebutges la CTO51 A, el guardià de la CTO31 tornaria a necessitar una altra màquina, i això s'hauria de resoldre amb tu.

### CTO53 · Comptes de la v0.1 (per a dimarts 22/12)

Substitueix, per a la v0.1, el detall de la CTO30.1 i la CTO31:

1. Correu + contrasenya (≥ 12 caràcters, Argon2id) + **TOTP obligatori** + 10 codis de recuperació d'un sol ús.
2. Contrasenya oblidada: enllaç per correu **i** TOTP o un codi → canvi immediat.
3. Ho ha perdut tot (contrasenya, TOTP i codis): **recuperació diferida de 7 dies**. Avisos per correu els dies 0, 1, 3, 5, 6 i 7 i a cada sessió oberta; qualsevol sessió o l'enllaç «No he estat jo» l'atura; passats 7 dies i amb una confirmació final, contrasenya i TOTP nous. Activada per defecte; es pot desactivar (ho vas decidir tu). Sense partir cap clau: la memòria és al servidor (CTO51) i **no es perd mai**.
4. Cap via manual per escurçar l'espera; registre encadenat amb hash de cada pas; fre global de recuperacions (CTO32.4).
5. Límits del doc 20 §4.3; mai bloqueig permanent.

**Recomanació: aprovar tal com està.** Alternativa més suau per al públic general: segon factor per codi al correu en lloc de TOTP. No la recomano: el correu passa a ser l'única clau.

### CTO54 · Peces dins del VPS i aïllament (per a dimarts 22/12)

El disseny del §2 com a ampliació de la CTO49: un sol escriptor de diaris (`xen-motor`, sense ports oberts), `xen-api` sense disc del Xen ni sortida, `xen-id` amb sortida només a l'SMTP, Caddy amb el 443, comunicació per sockets locals amb ordres tancades. La llista de sortida del Xen (CTO2) no canvia; s'hi afegeixen l'SMTP per a `xen-id` i la renovació de certificats per a Caddy. **Recomanació: aprovar**, juntament amb la CTO49, que continua proposada.

### CTO55 · Com tria el provador el punt de partida (CTO6 simplificada)

| Opció | Pros | Contres |
|---|---|---|
| **A · Escriu la curiositat; el motor busca a Wikidata (`wbsearchentities`, ca → es → en) i en mostra 5 amb la descripció; el provador en tria una** | Ràpid; el provador sap què ha triat; es poden filtrar tipus pobres (persones vives privades, desambiguacions, articles científics) i àncores amb pocs enllaços | La curiositat ha de cabre en un tema de Wikidata |
| B · Tu assignes l'àncora a mà a cada provador | Control de qualitat | No escala; trenca la idea que el Xen és seu |
| C · Text lliure amb tria automàtica | Menys passos | Errors que el provador no veu, i et culparà el Xen |

**Recomanació: A.** La cerca la fa el motor des del VPS (dins de la CTO2) i no queda al diari més que l'àncora triada.

### CTO56 · Regles v3 per als provadors i porta de qualitat

Regles v3, congelades a F2 (Dc 30/12) abans de cap provador; el Xen #1 continua amb v2 fins al final, perquè la prova sigui neta:

1. Tipus exclosos com a troballa i com a pas: desambiguació, llista, categoria, plantilla, element intern de Wikimedia, article científic, nom i cognom, any i data.
2. Una troballa necessita article a la Viquipèdia en català o, si no n'hi ha, en castellà o anglès (MARCA6 per a l'app privada).
3. **Fins a 2 troballes per cicle**, dins de les mateixes 60 peticions, **només si** el Xen #1 troba en < 70 % dels cicles. Si troba ≥ 70 %, es manté 1 (CTO9).
4. Porta de qualitat humana de F2 (≥ 60 % bona+passable, ≤ 15 % dolenta) com a condició per convidar ningú.

**Recomanació: aprovar.** Els llindars del punt 4 són criteri meu, no una mesura: si prefereixes uns altres, és el moment.

### CTO57 · Com es mesura l'èxit

- **Dia valorat:** un dia (Europa/Madrid) amb almenys una resposta del provador (Guardar, Segueix, Per aquí no o Ja ho sabia) a una troballa.
- **Èxit del provador en una setmana:** ≥ 4 dies valorats **i** ≥ 2 troballes guardades o seguides.
- **Si el Xen ha tingut < 4 dies amb troballa**, aquella setmana d'aquell provador es compta a part, com a falla del motor, no del provador (D12: separar el valor de les troballes del motor).
- Es calcula **al motor, a partir dels diaris** (no de la telemetria), cada diumenge, i només en surten agregats: recomptes mentre n < 20, percentatges a partir de 20 (MARCA12). Ningú mira el comportament d'un provador concret.

**Recomanació: aprovar.** Ha de constar a l'avís del pilot (dependència de textos).

### CTO58 · Auditoria externa i data del primer provador

| Opció | Primer provador | Pros | Contres |
|---|---|---|---|
| **A · Auditoria acotada abans del lot 1**: prova d'intrusió de l'app, l'API i els comptes al VPS desplegat, i revisió de la configuració del VPS, amb OWASP ASVS nivell 2 com a llista; 2–3 dies d'un auditor de la UE, setmana de l'11/1 | **Dv 22/1** | Compleix la CTO32.5; mira el que els agents no veiem | Depèn de trobar auditor; cost puntual |
| B · Lot 1 sense auditoria, auditoria abans del lot 2 | Dc 13/1 | 9 dies abans | 10 persones amb comptes i diaris en un sistema que ningú de fora ha mirat |
| C · Auditoria completa de la CTO32.5 (incloent custòdia i guardià) | Febrer | La més completa | La custòdia i el guardià ja no hi són a la v0.1 (CTO51) |

**Recomanació: A.** Demana pressupost aquesta setmana; si cap auditor pot la setmana de l'11/1, el lot 1 es mou una setmana.

### CTO59 · Invitació des de la llista d'espera

1. Tu tries a MailerLite els primers provadors (grup nou «Provadors v0.1»). Lot 1 només amb `idioma = ca`, perquè l'app és en català (MARCA6).
2. Exportes aquell grup en CSV; `xen-id invita` genera un codi d'un sol ús per correu (caduca en 14 dies; el servidor només en desa el hash) i torna un CSV amb el camp `invitacio`.
3. L'importes a MailerLite (camp `invitacio`) i envies una campanya amb l'enllaç `https://app.9xadn.com/alta?c={$invitacio}`.
4. L'alta exigeix el mateix correu que el de la invitació.

Cap clau d'API de MailerLite al VPS ni al repo. **Recomanació: aprovar.** Dependència de GTM: confirmar que el consentiment de la llista («avís de llançament», GTM10) cobreix la invitació al pilot.

### CTO60 · Pantalles del provador i la pausa D13 (per a dimarts 22/12)

La PWA del provador necessita 5 pantalles: entrada, alta amb TOTP, naixement, avui (MARCA2) i exportar/esborrar. La D13 diu «encara no avancem a la UI definitiva». **Recomanació:** aixecar la pausa només per a aquestes pantalles, en baixa fidelitat amb el sistema MARCA1, dissenyades pel rol de Marca/UX i lliurades el **Dl 28/12**. No és la UI definitiva. El disseny no és cosa meva: jo dono el contracte de dades de cada pantalla a l'E17.

### CTO61 · Adreces

`app.9xadn.com` per a l'app i l'API (al VPS), `u.9xadn.com/v1/s` per a la telemetria (CTO49), i la web continua a GitHub Pages (GTM7). MARCA5 parla de `/app` dins de `9xadn.com`; amb la web a GitHub Pages això no es pot servir des del VPS, així que proposo el subdomini. Els correus dels comptes surten de `no-respongueu@9xadn.com` per un proveïdor transaccional europeu. **Recomanació: aprovar**; el nom exacte del subdomini el pot canviar Marca.

### Decisions pendents que ja existeixen i són al camí

| Decisió | Per a quan | Per què |
|---|---|---|
| CTO24–CTO29 (proposades, ja al codi) | **Abans de F0, Dl 21/12** | La fila DIA6-v2 en depèn abans de congelar el diari |
| CTO32.1–CTO32.6 (proposades) | Dt 22/12 | L'E11 i la revisió obligatòria en surten |
| CTO40, CTO41, CTO43, CTO44, CTO47 i CTO49 (proposades) | Dl 28/12 | L'E19 en surt |
| CTO30.5 (RGPD) i avaluació d'impacte | F5 | Condició del primer extern |

### Dependències que no són decisions del CTO

- **D-L · Llicència.** Res de distribució pública fins que la decideixis. Un servei privat per invitació no distribueix el codi del servidor, però sí que entrega la PWA (JavaScript i WASM) al mòbil de 50 persones. Cal que diguis si les condicions del pilot n'hi ha prou o si cal la llicència abans de F5.
- **Textos** (Marca/GTM, i tu): avís de privacitat de l'app, condicions del pilot amb la CTO51 i la CTO57, correus d'alta i d'invitació.
- **Signals:** signatura de SIG1–SIG12 i PR 66 a `main` abans de l'E23.

---

## 9. Què queda fora de la v0.1

| Fora | Per què | Quan torna |
|---|---|---|
| Xen al dispositiu i custòdia Z (CTO30.2/30.3), partició 2 de 2 i guardià (CTO31) | CTO50 A i CTO51 A | Quan es reprengui la UI i el Xen pugui viure al mòbil |
| Importar una `.9x` i moure el Xen a un altre lloc | Només cal exportar i verificar | v0.2 |
| Sincronització entre dispositius (CTO30.2 b), notificacions push | No calen per a la mètrica | Amb la UI represa |
| Publicar troballes, perfil públic, pàgines de troballa (MARCA4), Xens públics de demostració (GTM5), «Persona o Xen?» | Depenen de la D07 i de la llicència | Després de la v0.1 |
| Packs i superpoders (CTO14–CTO16), pol·linització creuada (CTO17) | No són necessaris per provar el valor | Després de la v0.1 |
| IA opcional (`Writer`, CTO7) | Nucli determinista primer (D11) | Decisió a part |
| App en castellà i anglès | MARCA6: català primer | Quan Marca tingui els textos |
| Pàgina pública `/estat` (aspecte), GoAccess, Bugsink (T3) | Les dades sí que hi són (`estat.json`) | T3, a partir de ~50 persones |
| Calibratge amb àncores reals (CTO11) i refresc d'entitats (CTO37) | Les regles es congelen a F2 | Després de 4 setmanes de pilot |

---

## 10. El que necessito de tu, en ordre

1. **Dl 21/12:** aprovar o rebutjar CTO24–CTO29; executar F0 al VPS (gravar `wd-sample-v1`, instal·lar, `neix`, primer cicle): unes 2 hores.
2. **Dt 22/12:** decidir CTO50–CTO54, CTO60 i CTO32.1–32.6 (es poden aprovar juntes: «CTO50–CTO54 i CTO60 tal com estan al doc 25»).
3. **Abans del 24/12:** demanar 2–3 pressupostos d'auditoria acotada per a la setmana de l'11/1 (CTO58).
4. **Dl 28/12:** CTO40–49 de telemetria, CTO55–CTO57, CTO59, CTO61; valorar el panell de qualitat (~1 h).
5. **Del 28/12 al 20/1:** llicència (D-L), avaluació d'impacte, textos amb Marca/GTM.
6. **Dt 12/1:** executar la guia de desplegament i fer de provador 0.
