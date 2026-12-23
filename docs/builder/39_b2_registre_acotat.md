# 39 · B2 (cinquena part) · El registre de seguretat no creix amb peticions anònimes

23/12/2026 · Builder · Encàrrec: [doc 33](../tech/33_encarrec_beta.md), B2: la troballa alta **S3** de l'[issue 167](https://github.com/qtorb/9xadn/issues/167). Surt de la branca de la [PR 179](https://github.com/qtorb/9xadn/pull/179) i en depèn.

## 1. Què fa

- **Els intents contra adreces sense compte ja no escriuen una entrada cadascun.** Es compten en memòria i, quan s'acaba l'hora, s'escriu una sola entrada per tipus (entrada, restabliment, recuperació) amb el nombre de vegades. Sense adreça i sense IP.
- **Cada compte veu les seves últimes 200 entrades,** llegides amb un índex. Abans es llegia el registre sencer i es filtrava.
- **El fre de les recuperacions llegeix només les peticions de les últimes 24 hores,** també amb un índex. Abans llegia el registre sencer a cada petició.
- **Cap petició llegeix ja el registre sencer.** Només ho fa l'ordre de l'operador que en comprova la cadena.
- Una base de dades d'abans rep les columnes i els índexs noves en obrir-se. Les entrades no es toquen, i la cadena es continua comprovant igual.

## 2. Què no fa

- **Els comptadors d'adreces desconegudes són en memòria:** si `xen-id` es reinicia, es perden els de l'hora en curs (com a molt una hora de recomptes, cap entrada d'un compte).
- **L'entrada agregada no porta la IP.** Abans cada intent contra una adreça sense compte deixava la IP al registre; ara no. Els límits per IP continuen igual.
- Els intents contra comptes que existeixen continuen escrivint una entrada cadascun: els acoten els límits per IP i el bloqueig del compte.
- No s'ha desplegat res. No s'ha provat amb la base de dades del VPS.

## 3. Decisions del Builder

Pendents d'Albert. El CTO les pot revisar; no les aprova.

| Núm. | Decisió | Per què |
|---|---|---|
| BUILDER331 | Una entrada per tipus i hora per als intents contra adreces sense compte, amb el nombre de vegades | És el que demana la revisió: el registre creix com a molt 72 entrades al dia per aquesta via, sigui quin sigui el trànsit |
| BUILDER332 | L'entrada agregada no desa cap IP | Una IP per entrada obligaria a una entrada per IP, i el registre tornaria a créixer amb qui canvia d'adreça |
| BUILDER333 | El recompte de l'hora és en memòria i es perd en reiniciar | Desar-lo a cada petició anònima seria tornar a escriure a disc per cada petició, que és el que es volia evitar |
| BUILDER334 | Un compte veu les seves últimes 200 entrades | El límit de la revisió. Les més velles continuen al registre i a la còpia |
| BUILDER335 | El camp nou `Vegades` no s'escriu quan és zero | Així les entrades d'abans conserven la seva empremta i la cadena del registre de l'E21 continua sent vàlida |
| BUILDER336 | Tres columnes noves al registre (compte, tipus, hora) copiades del contingut, amb dos índexs | Són les que necessiten les dues consultes. El contingut encadenat no canvia |
