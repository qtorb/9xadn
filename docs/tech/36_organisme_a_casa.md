# 36 · L'organisme a casa teva: dispositius, núvol i actuar

23/12/2026 · fil «Llevar el organismo a dispositivos y nube» de l'Advisor (Claude), a petició d'Albert · Estat: **esborrany**. Albert (23/12, 11:07 UTC): «empecemos ya! con 1, 2 y 3». Albert va aprovar la CASA2 i la CASA3 en una targeta (23/12, 11:18 UTC), i els tres passos són construïts en aquesta PR. Falta la revisió del CTO, que la farà quan la beta amb compte sigui oberta. No entra res a la beta ni al VPS, i el Xen #1 no es toca.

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

## 3. Pas 2 (CASA2): mirar una carpeta

`cmd/xen-casa/carpeta.go`. La troballa és **«potser només és aquí»**: un projecte que, pel que se'n pot saber, només existeix en aquesta màquina.

- La persona tria **una carpeta**. No n'hi ha cap per defecte, i es refusen el disc sencer i la carpeta personal sencera.
- Llegeix **noms, mides, dates i l'estat de git**. No executa mai `git`, perquè la configuració d'un repositori pot fer que executi programes: en llegeix els fitxers.
- Només diu el que pot provar: un repositori sense cap remot, una branca que ha avançat des del que es va pujar (segons el seu historial local), o una carpeta sense git. Si no ho sap, calla. No detecta els canvis sense desar ni les branques que no s'han pujat mai.
- No segueix enllaços simbòlics ni surt de la carpeta (`os.Root`), i té sostre d'entrades i de temps. En proposa tres com a màxim. Un «No cal» la fa callar 30 dies.
- **Res d'això no entra al registre de l'organisme ni a la `.9x`.** Viu en un fitxer a part, a la màquina. Així no cal cap format nou (CTO13), i els noms no viatgen.

## 4. Pas 3 (CASA3): actuar amb un sí

**L'única acció que hi ha és fer una còpia** d'un projecte a una altra carpeta que la persona ha triat, que pot ser la del seu núvol.

- **Un sí, una còpia.** Abans ensenya quants fitxers, quant ocupen, cap a on van i què en queda fora. El sí caduca al cap de 24 hores i es gasta abans de començar. Si el projecte ha canviat des que es va ensenyar, no copia res.
- **Sencera o cap.** El que no es pot llegir (sense permís, o obert per un altre programa) es diu amb el nom, i aquell projecte no es copia. La segona versió del programa podia deixar fora una carpeta il·legible sense avisar: els projectes que va copiar es tornen a proposar.
- **Només crea.** Cada còpia va a una carpeta nova. No sobreescriu, no mou i no esborra res de la persona. Cada fitxer es torna a llegir per comprovar-lo.
- **No copia el que sembla una clau** (`.env`, claus SSH, una configuració de git amb contrasenya) ni `node_modules`, i ho diu. **Límit:** un secret dins d'un altre fitxer, o dins de l'historial de git, sí que hi aniria.
- **«Atura-ho tot»** talla la còpia, n'esborra el tros a mitges i deixa l'organisme aturat.
- Cada còpia queda apuntada a `accions.jsonl`, encadenat. Si no quadra, no fa res més.

No fa servir `perimetre/`: el CTO encara no l'ha revisat, i per a una sola acció no cal.

## 5. Què canvia dels límits signats

| Decisió | Què diu avui | Per què hi és | Canvi | Pas |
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
| CASA2 | Font nova: una carpeta triada per la persona. Noms, mides, dates i estat de git, mai el contingut | Aprovada per Albert (23/12, targeta) |
| CASA3 | La CTO53 passa a permetre accions d'una llista tancada, aprovades una per una. Primera acció: copiar a una carpeta triada | Aprovada per Albert (23/12, targeta) |

## 7. Què ve després de l'obertura

1. Revisió de seguretat del CTO dels tres passos.
2. Repos privats, i el botó «Porta'l» de la beta amb compte.
3. Cap acció nova fins que la primera hagi resultat útil a Albert. Cada acció nova és una decisió nova.
