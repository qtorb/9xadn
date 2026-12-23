# 41 · B2 (setena part) · Els errors d'una IP no deixen fora el titular, i una adreça sense compte respon igual

23/12/2026 · Builder · Encàrrec: [doc 33](../tech/33_encarrec_beta.md), B2: la troballa **S4** de l'[issue 167](https://github.com/qtorb/9xadn/issues/167) i la resta de la **BUILDER214** ([doc 31](../tech/31_encarrec_pilot.md)). Surt de la branca de la [PR 181](https://github.com/qtorb/9xadn/pull/181) i en depèn.

## 1. Què fa

- **Les contrasenyes errònies es compten per adreça i per IP.** L'espera creixent i el bloqueig de 15 minuts són d'aquella parella. Qui sap una adreça ja no pot deixar fora el titular, que entra des d'una altra xarxa.
- **Un topall per adreça, molt més alt:** 100 contrasenyes errònies en una hora, vinguin d'on vinguin, bloquegen l'adreça 15 minuts per a tothom. Sense això, moltes IP juntes podrien provar sense límit.
- **Un correu d'avís de bloqueig al dia com a màxim.**
- **Una adreça sense compte espera i es bloqueja igual** que una amb compte: mateix codi, mateixes esperes, un hash lent a cada intent. La resposta no diu si el compte existeix.
- **Els comptadors són en memòria,** amb un topall de 20.000 entrades, i no desen cap adreça: les claus són hashes amb una sal que es fa en arrencar.
- Un bloqueig per contrasenyes ja no impedeix restablir la contrasenya.

## 2. Què no fa

- **Moltes IP encara poden deixar fora el titular:** amb 100 errors per hora des de xarxes diferents, l'adreça es bloqueja 15 minuts per a tothom. Cal una xarxa d'ordinadors, no una sola IP.
- **Els comptadors es perden si `xen-id` es reinicia.** Qui provi contrasenyes recupera els seus intents en aquell moment.
- El bloqueig pel segon factor (després d'una contrasenya bona) continua sent del compte, com abans.
- Els errors de contrasenya amb una sessió oberta (canvis de contrasenya, de TOTP, de codis) continuen comptant-se al compte.
- No s'ha mesurat amb l'Argon2id de producció si el temps de resposta és semblant amb compte i sense. Tots dos camins fan un hash lent; el del compte, a més, escriu al registre.
- No s'ha desplegat res.

## 3. Decisions del Builder

Pendents d'Albert. El CTO les pot revisar; no les aprova.

| Núm. | Decisió | Per què |
|---|---|---|
| BUILDER343 | Espera i bloqueig per adreça i IP (la clau de xarxa: IPv4 o /64) | És la correcció que demana la revisió. El «dispositiu conegut» no hi és: caldria una galeta nova, i la IP ja resol el cas provat |
| BUILDER344 | Topall per adreça: 100 errors per hora, 15 minuts de bloqueig | Deu vegades el d'una IP. Sense topall, cada IP nova tindria 10 intents més |
| BUILDER345 | Un avís de bloqueig cada 24 hores per compte | El que demana la revisió: 75 correus al dia passen a 1 |
| BUILDER346 | Els comptadors d'entrada van en memòria per a tothom, amb compte o sense | Un sol camí per a tots dos casos és la manera més segura que responguin igual. Ho demana el doc 31 per a les adreces desconegudes |
| BUILDER347 | Topall de 20.000 entrades; amb la taula plena s'oblida la més vella | Unes 3 MB com a molt. Buidar-la demana milers de peticions, que el límit per IP ja frena |
| BUILDER348 | Una contrasenya bona neteja els errors d'aquella IP, no el topall de l'adreça | Encertar des d'un lloc no diu res dels intents dels altres |
| BUILDER349 | Les claus de la taula són hashes amb una sal feta en arrencar | Cap adreça en clar a la memòria dels comptadors, com demana el doc 31 |
