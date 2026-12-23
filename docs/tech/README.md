# docs/tech · Disseny tècnic del CTO

Documents del rol [CTO](../rols/CTO.md). Tot el que hi ha aquí és **proposta** fins que Albert ho aprovi. Les decisions aprovades es copien al [registre](../brand/03_Registre_decisions.md).

**Glossari (CTO67, aprovada el 21/12/2026):** **registre** (es: registro, en: log) = el que abans dèiem «diari» o «log d'activitat» = `Trajectory` (nom del format, v1 i v2) = `Journal` (port del codi). El **registre de decisions** és una altra cosa i sempre es diu amb el nom sencer. Els logs dels serveis són **logs del sistema**. Els documents antics conserven el nom «diari» (són història).

| Document | Què és | Estat |
|---|---|---|
| [01 · Auditoria del main](01_auditoria_main.md) | Què es manté, es refà i sobra, incloses les restes del sistema immunitari | Proposta |
| [02 · Motor d'exploració oberta](02_motor_exploracio.md) | Arquitectura, criteri de salt, model de dades de la trajectòria i proves amb el Xen Lab | Proposta |
| [03 · Decisions proposades](03_decisions_proposades.md) | CTO1–CTO13 amb opcions, pros, contres i recomanació (CTO14–16 al 12) | CTO1, CTO2, CTO3 v2, CTO4 v2, CTO5, CTO9, CTO12 i CTO13 aprovades, CTO10 directriu, la resta proposades |
| [04 · Sprint d'autonomia de 7 dies](04_sprint_autonomia_7_dies.md) | Increments, calendari, criteris d'èxit i riscos | Proposta |
| [05 · Encàrrec 01 per al Builder](05_encarrec_builder_01.md) | Nucli `explore` sobre fixture sintètic: abast, criteris i proves | **Aprovat** (19/12/2026) |
| [06 · Arquitectura hexagonal](06_arquitectura_hexagonal.md) | Domini, ports i adaptadors, regla de dependències i paquets | Proposta |
| [07 · Encàrrec 02 per al Builder](07_encarrec_builder_02.md) | Diari persistent i represa (B2): ports `Journal` i `Clock`, `cmd/xen-run`, verificació sense font. Sense xarxa | **Aprovat** (19/12/2026), amb la CTO4 (emmagatzematge) aprovada |
| [08 · Revisió BUILDER12–18](08_revisio_builder_12_18.md) | Veredicte del CTO sobre les decisions del Builder a la PR 16 | Revisió |
| [09 · Evolució pròpia del Xen](09_evolucio_propia.md) | Com canvia el criteri del Xen per la seva experiència: senyals, perfil d'experiència, verificació, desfer, prova bessona al Lab i encaix a l'sprint (CTO12) | **Aprovat** (19/12/2026) |
| [10 · Encàrrec 03 per al Builder](10_encarrec_builder_03.md) | Experiència pròpia del Xen (B3b): perfil, esdeveniments `ajust` i `restaura`, `rules` v2 i prova bessona al Lab. Sense xarxa | Derivat de la CTO12 aprovada; es passa al Builder quan B3 estigui fusionat |
| [11 · Revisió de B2 i BUILDER19–32](11_revisio_b2_builder_19_32.md) | Veredicte sobre la PR 20, requisits per a B4 i B5 (bloqueig orfe) i congelació del contracte (CTO13) | Revisió |
| [13 · Encàrrec 04 per al Builder](13_encarrec_builder_04_lab_graf.md) | Lab de graf (B3): motor contra atzar i divergència E3 sobre fixture, informe inert. Sense xarxa | **Aprovat** (19/12/2026) |
| [14 · El Xen en un VPS](14_vps_desplegament.md) | Especificació mínima, pla de desplegament i requisits per a B5 (CTO3 v2) | Proposta per executar |
| [16 · Encàrrec 05 per al Builder](16_encarrec_builder_05_correccio_lab.md) | Correcció després del Lab de graf: cada cicle comença a l'àncora (CTO18), novetat contra les troballes (CTO19) i món sintètic v2 de validació (CTO20). Sense xarxa | **Aprovat** (19/12/2026): CTO18, CTO19 i CTO20 |
| [17 · Encàrrec 06 per al Builder](17_encarrec_builder_06_relacio_saturada.md) | Després del Lab sobre el v2: la relació compta fins a «prou relacionat» (CTO21), diversitat en igualtat (CTO22) i món de validació v3 (CTO23). Sense xarxa | **Aprovat** (19/12/2026): CTO21, CTO22 i CTO23 |
| [18 · Encàrrec 07 per al Builder](18_encarrec_builder_07_no_inferioritat.md) | Després del v3: a T, la diversitat ha de ser no inferior a l'atzar amb un marge d'1 grup (CTO24), i el món de validació v4 (CTO25). Sense xarxa | Proposta: decideix Albert |
| [19 · Encàrrec 08 per al Builder](19_encarrec_builder_08_experiencia.md) | Després de B3b: sequera per ratxes (CTO26), F5 demostrable (CTO27), mons bessons v3 (CTO28) i activació posterior de l'experiència sense trencar el diari (CTO29). Sense xarxa | Proposta: decideix Albert |
| [20 · Comptes d'usuari amb 2FA](20_comptes_identitat_custodia.md) | Identitat (correu, contrasenya, TOTP, codis, restabliment), què guarda el servidor, custòdia de la clau, `.9x` v2 amb ranures, stack, RGPD, calendari i ports `Identitat` i `Custòdia` (CTO30); recuperació en diferit de 7 dies amb la clau partida en dos servidors i còpia xifrada del diari (CTO31) | Aprovades 22/12/2026, tal com diu el §0 bis: CTO30.1–30.7, CTO31 (sense clau partida) i un motor per Xen |
| [21 · Segur per disseny](21_seguretat_per_disseny.md) | Model d'amenaces STRIDE de tot el sistema, riscos d'IA (injecció de prompts, agents que escriuen el codi), gate de seguretat al CI, enduriment del servidor de comptes, revisió obligatòria, auditoria externa, `security.txt` i calendari (CTO32) | Principi decidit per Albert; CTO32.1–32.6 proposades |
| [22 · Encàrrecs 09 i 10 (B4 i B5)](22_encarrec_builder_09_10_b4_b5.md) | Wikidata real (contracte `Graph` llegir/expandir, hubs per nombre de Viquipèdies, preferència pel feedback, gravació `wd-sample-v1` i T amb dades reals) i runner al VPS (`tick`, bloqueig orfe, feedback, informe, `deploy/`, congelació CTO13) per al primer dia real, el dia 6 | Aprovat; CTO33–CTO38 aprovades |
| [23 · Naixement de laboratori](23_naixement_laboratori.md) | D'on surt el Life del Xen del dia 6: la PWA no hi serveix; ordre `xen-run neix` al VPS amb ADN sortejat (MARCA3), camp `Birth` al diari i còpia del `life.json` (CTO39) | Aprovat; CTO39 aprovada |
| [24 · Telemetria](24_telemetria.md) | Port `Telemetry` de només sortida, catàleg tancat compartit Go/TS amb proves, porta pròpia davant d'Umami, capes 1–3 (la 3 per una bústia), robots i cercadors, `/estat` i fases (CTO40–CTO49), **tot al VPS del Xen** (CTO32-tel) amb l'aïllament de la CTO49 | **Decidit** (21/12/2026): CTO40, CTO41 i CTO43–CTO48 aprovades adaptades a la CTO32-tel; CTO42 rebutjada; CTO49 aprovada |
| [25 · Pla de la v0.1 (v2)](25_pla_v0.1_provadors.md) | Versió 2, després de la nova proposta de valor: el Xen #1 vigila els projectes d'Albert en només lectura (troballa amb prova, acció preparada, sí/no), Wikidata com a banc de proves, proves a l'inici (23–25/12), validació de 14 dies del 30/12 al 12/1 (CTO62 aprovada), **calendari vigent: beta oberta el 4/1 (BETA-4-1)**, encàrrecs E11–E24, tot al VPS actual. Provadors ajornats | Proposta: decideix Albert. CTO50–CTO54 tornades a proposar, CTO62 aprovada, CTO63–CTO64 noves, CTO55–CTO59 ajornades |
| [26 · Diari v2 i detectors](26_diari_v2_projectes.md) | Desbloqueja l'E14: contracte `Trajectory` v2 per al Xen #1 sobre els projectes (nodes propis, `mode`, `lectura`, `proposta`, `resposta`, `accio`), què no es guarda mai, regles `projectes-v1` per a l'agenda i els 4 detectors amb els seus llindars. E14 partit en E14a (23/12) i E14b (24/12) | Aprovada 20/12/2026 (CTO65, CTO66) |
| [31 · Encàrrec del pilot](31_encarrec_pilot.md) | D'un Xen a uns quants: un motor per Xen i alta per invitació, exportar des de l'app, esborrar compte i Xen, obertures anotades, revisió de les decisions d'un sol compte, telemetria i preparació de l'auditoria. A `main` abans del 12/1; res al VPS fins al 13/1 | **Encarregat** (23/12/2026) |
| [27 · El diari passa a dir-se «registre»](27_registre_nom.md) | Un sol nom (ca registre, es registro, en log) per al diari i el log d'activitat: què canvia, col·lisions (registre de decisions, «registre del Xen» dels packs, logs del sistema, paquet `log` de Go), compatibilitat sense cap canvi de format i encàrrec R1 per al Builder (CTO67) | **CTO67 aprovada** (21/12/2026), opció A. Encàrrec R1 passat al Builder |
| [28 · Encàrrec E16 i prova 1](28_encarrec_prova_model.md) | Canviar i apagar el model (Dc 23/12, o Dj 24/12 si falten les claus): port `Model`, `xen-explica`, `xen-prova-model`, sis passades i criteris P0–P9 | **Aprovat** (22/12/2026): CTO68 i CTO69 |
| [29 · Encàrrec M1 i prova 2](29_encarrec_prova_migracio.md) | Migrar el Xen #1 VPS → portàtil → VPS (23–25/12; reserva, 26–28/12): Windows, criteris M0–M11 i recorregut | **Aprovat** (22/12/2026): CTO70, amb un sol cicle curt al portàtil i esborrar-ho tot |
| [30 · Encàrrec E25: fonts del Xen #1](30_encarrec_fonts.md) | Afegir `masover-lab` i `rosmarops` i treure `rosmarops-web`: ordre `xen-run fonts`, `--permet`, entrada al VPS el 25/12 i soroll previst | **Aprovat** (23/12/2026) |

## Resum per a Albert (brief 01)

1. L'arquitectura actual serveix com a patró (nucli Go pur, diari reconstruïble, WASM, Lab reproduïble), però no conté res del Xen que explora.
2. El model de dades (12 fitxes, 3 interessos, `Card int`) no es pot estendre: cal un contracte nou de trajectòria al costat del v1, que es congela.
3. Motor: Wikidata com a graf de salts tipats i Wikipedia com a pàgina de la troballa; puntuació entera amb regles versionades i desempat amb llavor.
4. Nucli funcional sense xarxa ni rellotge: el shell obté les dades, el diari guarda les observacions i la reproducció és byte a byte encara que Wikidata canviï.
5. El motor distingeix pas, troballa, tornar enrere, «sense troballa» i «font fallida», i tot pas porta el desglossament.
6. Proves al Lab: determinisme, represa, porta de qualitat, motor contra atzar i divergència E3 sobre 30 llavors, sempre etiquetades com a sintètiques.
7. Proposo 10 decisions (CTO1–CTO10; la CTO10 és l'arquitectura hexagonal). Les urgents per a l'sprint són CTO2 (primera xarxa), CTO3 (CLI local) i CTO4 (`.9x` v2).
8. Sprint: 6 PR petites en 7 dies; l'execució de 7 dies transcorreguts comença el dia 5 i acaba el dia 12 (desplaçada un dia per la CTO12).
9. Restes del sistema immunitari: arxivar 9 documents i actualitzar el README i AGENTS.md (CTO8). Xen Live no existeix al repo.
10. L'encàrrec 01 per al Builder (nucli `explore` sobre fixture) no depèn de cap decisió oberta: només cal que l'aprovis.
