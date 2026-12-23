# 36 · L'organisme a casa teva: dispositius, núvol i actuar

23/12/2026 · fil «Llevar el organismo a dispositivos y nube» de l'Advisor (Claude), a petició d'Albert · Estat: **esborrany**. Albert (23/12, 11:07 UTC): «empecemos ya! con 1, 2 y 3». Les decisions CASA2 i CASA3 són **proposades**, i cap codi no en depèn. Falta la revisió del CTO, que la farà quan la beta amb compte sigui oberta. No entra res a la beta ni al VPS, i el Xen #1 no es toca.

## 1. Què vol dir «els meus dispositius» i «el meu núvol»

Són tres productes diferents, amb tres riscos diferents. Els fem per aquest ordre:

| Pas | Què guanya la persona | On pot fer mal si falla |
|---|---|---|
| 1. **On viu** | L'organisme viu al seu ordinador, o en una màquina seva al núvol, i es pot moure | Poc: llegeix el que ja és públic a GitHub |
| 2. **Què mira** | Mira una carpeta que ella tria, també la que el seu núvol sincronitza | Mitjà: el registre passa a saber noms de projectes i de fitxers |
| 3. **Què fa** | Quan diu que sí, ho fa ell | Alt: un error canvia coses de veritat |

**El núvol, sense la clau del núvol.** Google Drive, OneDrive o Dropbox ja deixen una carpeta sincronitzada a l'ordinador. Mirar-la com una carpeta més dona el núvol sense demanar cap contrasenya ni cap permís al proveïdor. Límit: només s'hi veu el que està sincronitzat en aquella màquina.

## 2. Pas 1, construït en aquesta PR: `cmd/xen-casa`

Un sol programa, sense compte i sense servidor de 9xADN:

- **Neix aquí**, amb 1 a 3 repositoris **públics**, i fa un cicle al dia mentre el programa és obert.
- **Es mou.** «Porta'l a una altra màquina» l'atura i el treu en una `.9x` xifrada. A l'altra màquina, el mateix programa el rep, el verifica sencer i continua. Una màquina al núvol és una màquina més (`--sense-navegador`, i s'hi entra per un túnel SSH).
- **No es perd vida.** Regles del [doc 29 §2.1](29_encarrec_prova_migracio.md): el que arriba ha d'estar aturat, i el que hi havia ha d'estar aturat i ser-ne un prefix exacte. L'estat vell s'aparta a `arxiu/`, no s'esborra.

**Reutilitza sense canviar-ho:** el cicle (`app`), el registre (`adapter/journal/files`), la `.9x` (`adapter/ninex`), la lectura de GitHub (`adapter/github`) i la vista. No toca cap format.

**Per què no canvia cap límit signat.** La MARCA24 ja preveu que es repliqui «dins de l'entorn de la persona», i la CTO30.7 i la MARCA37 esperen el dia que «visqui al dispositiu». La CTO3 v2 (el Xen al VPS i no al portàtil) és sobre el Xen #1, que es queda on és. La CTO51 (només `GET`) i la CTO53 (no executa mai) es compleixen igual. Ho registrem com a CASA1.

**Què no fa encara**

- **Repos privats.** Cal un token, i a Windows no hi ha credencials de `systemd` (CTO51). Hauria d'anar al magatzem de claus del sistema. És la primera millora útil, perquè els repos principals d'Albert són privats.
- **Portar-hi l'organisme de la beta amb compte.** El fitxer que baixa l'app surt sense aturar-lo, i en quedarien dos de vius. Aquí es refusa i s'explica. Cal un botó «Porta'l» al servidor, per després de l'obertura.
- **Engegar-se sol** amb l'ordinador, i **signar** el programa: Windows avisarà que no en coneix l'autor.
- **Impedir del tot dues còpies.** Qui importa el mateix fitxer en dues màquines té dos organismes. Es detecta quan es volen ajuntar, i es refusa.

**Seguretat.** Només escolta a la mateixa màquina, i refusa altres `Host` i orígens (com `xen-local`). Només surt cap a `api.github.com`, amb `GET` i sense token. La frase no es desa. Riscos que queden: qui pot obrir la sessió de l'ordinador pot llegir el registre, que és en clar al disc, i qualsevol programa d'aquell usuari hi pot parlar.

## 3. Pas 2, proposat (CASA2): mirar una carpeta

**La primera troballa que val la pena:** «Aquest projecte només existeix en aquest ordinador». És a dir, commits que no s'han pujat enlloc, canvis sense desar des de fa dies, o carpetes de feina que no són a cap còpia. Continua el que l'organisme ja sap fer, que és vigilar projectes.

- La persona tria **una carpeta** des del mateix programa. No n'hi ha cap per defecte, ni mai el disc sencer.
- Llegeix **noms, mides, dates i l'estat de git**. No obre el contingut dels fitxers.
- Salta els enllaços simbòlics i no surt mai de la carpeta. Té un sostre de fitxers i de temps per cicle.
- No desa cap nom que sembli un secret. Els noms queden al registre i viatgen a la `.9x`; per això aquest organisme no es pot pujar al servidor de 9xADN sense avisar-ho abans.
- La troballa surt a l'app. No s'envia enlloc.

**Què canvia:** la CTO51 obre una font nova, local, i calen un tipus de node nou al registre i una versió nova del format (CTO13). La prohibició de l'AGENTS.md d'accedir a fitxers és sobre equips de **tercers**; s'hi ha d'aclarir que la màquina del propietari, amb permís per carpeta, no ho és.

## 4. Pas 3, proposat (CASA3): actuar amb un sí

**La primera acció:** «Fes-ne una còpia». Si diu que sí, l'organisme copia el projecte a una altra carpeta que la persona ha triat abans, que pot ser la del seu núvol.

- **Llista tancada d'accions**, amb una de sola per començar. Mai una ordre lliure, i mai el text d'un model.
- **Un sí, una acció.** Ensenya abans què copiarà, cap a on i quant ocupa. El sí caduca i no es pot repetir.
- **Només crea.** No sobreescriu, no mou i no esborra. Desfer-ho és esborrar la còpia.
- **«Atura-ho tot»** sempre a la vista, i cada acció apuntada al registre amb el resultat.

`perimetre/` (PR 193, ja a `main` des del 23/12 a les 10:23 UTC) en porta la base: destins permesos, aprovació d'un sol ús amb caducitat, aturada general i detector de secrets. Avui no el fa servir ningú, i el CTO encara no l'ha revisat. No s'hi ha de recolzar res abans.

## 5. Què canviaria dels límits signats

| Decisió | Què diu avui | Per què hi és | Canvi proposat | Pas |
|---|---|---|---|---|
| CTO51 | Fonts només de lectura, d'una llista tancada | Una clau robada no pot canviar res | S'hi afegeix «una carpeta triada per la persona», també només de lectura | 2 |
| CTO53 | «El Xen no executa mai» | Un error o un text hostil no pot arribar a fer res | «Només executa, una per una, accions d'una llista tancada que la persona aprova. La primera: copiar a una carpeta que ella ha triat» | 3 |
| MARCA24 | «Mai sobre els comptes de la persona» | És la promesa que el separa d'un cuc | **No canvia.** La còpia va a una carpeta, i cap compte no s'obre | — |
| MARCA15 | Masover es queda l'orquestració d'agents | Dos productes que no se solapen | **No canvia.** Una acció tancada no és coordinar agents | — |
| CTO52 | El model, opcional, només redacta | Cap model no mou els límits | **No canvia** | — |

La PR 187, oberta, ja obre incidències i PR a GitHub en nom d'Albert. Això sí que toca la MARCA24, i necessita la seva pròpia decisió: aquesta no la cobreix.

## 6. Decisions

| Núm. | Decisió | Estat |
|---|---|---|
| CASA1 | L'organisme pot viure en una màquina del seu propietari, sense compte ni servidor de 9xADN, i s'hi mou aturat. El Xen #1 no hi entra | Demanada per Albert (23/12, pas 1); la redacció, per revisar |
| CASA2 | Font nova: una carpeta triada per la persona. Noms, mides, dates i estat de git, mai el contingut | Proposada |
| CASA3 | La CTO53 passa a permetre accions d'una llista tancada, aprovades una per una. Primera acció: copiar a una carpeta triada | Proposada |

## 7. Què ve després de l'obertura

1. Revisió de seguretat del CTO del pas 1.
2. Repos privats al pas 1, i el botó «Porta'l» de la beta amb compte.
3. Pas 2, si s'aprova la CASA2. Pas 3, quan el 2 hagi donat troballes que Albert consideri útils.
