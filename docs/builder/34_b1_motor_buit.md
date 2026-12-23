# 34 · B1 · El motor d'una plaça arrenca buit

23/12/2026 · Builder · Encàrrec: [doc 33](../tech/33_encarrec_beta.md), §1 i B1. Surt de la branca de la [PR 156](https://github.com/qtorb/9xadn/pull/156) i en depèn.

## 1. Què fa

- **`xen-motor serveix` sense `--xen` és el motor d'una plaça.** Arrenca encara que la carpeta sigui buida o no existeixi, i respon `sense_organisme` a qualsevol ordre.
- **El `XenID` surt de la carpeta, no d'una opció.** A cada ordre, el motor mira la carpeta de dades: si hi ha una sola carpeta amb nom de `XenID`, aquell és l'organisme. Quan l'organisme neix (B4), el mateix motor el serveix a l'ordre següent, sense reiniciar res. Quan la plaça es buida (B6), torna a respondre `sense_organisme`.
- **Dos organismes a la mateixa plaça:** el motor no arrenca, i si passa amb el motor engegat respon `refused`. Cap ordre tria entre dos.
- **Amb `--xen`, tot és com abans.** El Xen #1 no canvia: si el Xen no hi és, el motor no arrenca (`no_xen`).
- **`xen-api` passa `sense_organisme` a l'app** amb un 409 i aquest mateix codi. Abans hauria estat un 502 «motor».

## 2. Què no fa

- No hi ha cap ordre `neix` (B4), ni plantilles `systemd` (B9), ni pantalla. L'app encara no sap què fer amb `sense_organisme`: ho ensenyarà com un error fins a B4.
- Sense `--xen` no s'accepta `--sorteig`: el sorteig porta el nom del seu Xen i a la beta no n'hi ha.
- No s'ha desplegat res.

## 3. Decisions del Builder

Pendents d'Albert. El CTO les pot revisar; no les aprova.

| Núm. | Decisió | Per què |
|---|---|---|
| BUILDER308 | El motor busca l'organisme a cada ordre, no només en arrencar | Néixer i esborrar no han de reiniciar cap motor. Costa llegir una carpeta amb un sol element |
| BUILDER309 | Una ordre desconeguda però ben formada, en una plaça buida, rep `sense_organisme` i no `bad_request` | El motor mira primer si hi ha organisme. Una ordre que no és JSON o que porta camps de més continua rebent `bad_request` |
| BUILDER310 | Dos organismes en una plaça és un error (`refused`), no «el primer» | Triar-ne un seria ensenyar a algú un registre que potser no és el seu |
| BUILDER311 | `xen-api` respon 409 `sense_organisme` | És un estat del compte, no una fallada del motor. L'app el necessita per ensenyar la pantalla de triar repos (B4) |
