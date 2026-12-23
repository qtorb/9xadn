# 40 · B2 (sisena part) · El fre de les recuperacions i el secret TOTP pendent

23/12/2026 · Builder · Encàrrec: [doc 33](../tech/33_encarrec_beta.md), B2: les troballes **S8** i **S9** de l'[issue 167](https://github.com/qtorb/9xadn/issues/167). Surt de la branca de la [PR 180](https://github.com/qtorb/9xadn/pull/180) i en depèn.

## 1. El fre global (S8)

- **El llindar creix amb el nombre de comptes.** El fre s'engega quan demanen una recuperació en 24 hores tants comptes com digui `--fre` (3) o el 10 % de tots els comptes, el que sigui més gran. Amb 50 comptes en calen 5.
- **Es compten comptes diferents, no peticions.** Un compte que demana, s'atura i torna a demanar compta una vegada.
- **Un avís al dia com a màxim,** al correu d'alerta i al registre. Abans cada petició amb el fre engegat n'enviava un.
- Una recuperació ja començada no s'allarga (ja era així; ara hi ha prova).

## 2. El secret TOTP pendent (S9)

- **Una recuperació aturada o caducada després d'obrir l'enllaç final esborra el secret que s'hi va preparar.** Qui tenia l'enllaç l'ha vist.
- **Una sessió no pot passar al secret d'una recuperació,** ni amb un codi bo: només ho pot fer l'últim pas de la recuperació.
- **Un canvi de TOTP preparat des d'una sessió caduca als 30 minuts.** La ronda d'avisos l'esborra i ho anota.

## 3. Què no fa

- No canvia els 14 dies del fre ni els 7 de l'espera.
- Amb pocs comptes (fins a 30) el llindar continua sent 3: tres comptes d'una sola persona encara l'engeguen. Amb 50 places, en calen 5.
- No s'ha desplegat res.

## 4. Decisions del Builder

Pendents d'Albert. El CTO les pot revisar; no les aprova.

| Núm. | Decisió | Per què |
|---|---|---|
| BUILDER337 | Llindar del fre: el més gran entre `--fre` i el 10 % dels comptes, arrodonit amunt | La revisió demana un llindar proporcional. El 10 % és una tria meva |
| BUILDER338 | Es compten comptes diferents, i el que demana | Una persona no ha de poder engegar el fre repetint peticions del mateix compte |
| BUILDER339 | Un avís de fre cada 24 hores, al correu i al registre | El que demana la revisió. El registre mateix fa de memòria: no cal cap estat nou |
| BUILDER340 | Un canvi de TOTP preparat val 30 minuts | El mateix temps que l'últim pas de la recuperació |
| BUILDER341 | Un secret pendent sense data (d'abans d'aquest canvi) no val: s'ha de tornar a preparar | Més segur que donar-lo per bo sense saber quan es va fer |
| BUILDER342 | El secret d'una recuperació no es pot confirmar des d'una sessió | L'ha vist qui tenia l'enllaç final; només l'ha de poder activar l'últim pas, amb la contrasenya nova |
