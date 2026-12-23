# 41 · B2 (última part) · Bloqueig per adreça i IP, i el que demana la revisió de la PR 181

23/12/2026 · Builder · Encàrrec: [doc 33](../tech/33_encarrec_beta.md), B2: la troballa **S4** de l'[issue 167](https://github.com/qtorb/9xadn/issues/167) i la resta de la **BUILDER214** ([doc 31](../tech/31_encarrec_pilot.md)). Surt de la branca de la [PR 181](https://github.com/qtorb/9xadn/pull/181) i en depèn.

## 1. Què fa

- **Les contrasenyes errònies es compten per adreça i per IP.** L'espera creixent i el bloqueig de 15 minuts són d'aquella parella. Qui sap una adreça ja no pot deixar fora el titular, que entra des d'una altra xarxa.
- **Un topall per adreça, molt més alt:** 100 contrasenyes errònies en una hora, vinguin d'on vinguin, bloquegen l'adreça 15 minuts per a tothom. Sense això, moltes IP juntes podrien provar sense límit.
- **Un correu d'avís de bloqueig al dia com a màxim.**
- **Una adreça sense compte espera i es bloqueja igual** que una amb compte: mateix codi, mateixes esperes, un hash lent a cada intent. La resposta no diu si el compte existeix.
- **Els comptadors són en memòria,** amb un topall de 20.000 entrades, i no desen cap adreça: les claus són hashes amb una sal que es fa en arrencar.
- Un bloqueig per contrasenyes ja no impedeix restablir la contrasenya.

## 1 bis. El que demana la revisió del CTO de la PR 181

- **Les peticions anònimes contra un compte que existeix també s'agreguen.** Una entrada dins d'una espera, un restabliment per sobre del límit de l'hora i una recuperació ja en curs, bloquejada o desactivada es compten, i s'escriuen com una entrada per compte, tipus, resultat i hora. Qui sap una adreça ja no pot fer sortir les entrades de debò de les 200 que veu el titular.
- **La vida d'un correu a la cua depèn de la plantilla.** Un enllaç de restabliment espera 30 minuts (el que val l'enllaç). Els avisos de seguretat i els correus de recuperació esperen 48 hores: amb el servidor de correu caigut un dia i mig, l'enllaç final d'una recuperació i la manera d'aturar-la encara arriben.
- **Lloc reservat a la cua:** dels 500 correus, els que qualsevol pot demanar (el restabliment i, a B3, els codis d'alta) n'ocupen 400 com a molt. Els altres 100 són per als de seguretat.
- **Temps mínim de resposta,** comptat des que arriba la petició: 1 segon a `entrada` i 500 ms a `restabliment` i `recuperacio`, amb compte o sense.
- **`xen-id tanca-sessions --db F --clau F`:** tanca totes les sessions i les entrades a mig fer de tots els comptes, i ho anota (una entrada per compte afectat i una de resum). Es pot executar amb el servidor engegat.
- `adapter/correu/` i `adapter/comptes/` passen a ser camins sensibles.

## 2. Què no fa

- **Moltes IP encara poden deixar fora el titular:** amb 100 errors per hora des de xarxes diferents, l'adreça es bloqueja 15 minuts per a tothom. Cal una xarxa d'ordinadors, no una sola IP.
- **Els comptadors es perden si `xen-id` es reinicia.** Qui provi contrasenyes recupera els seus intents en aquell moment.
- El bloqueig pel segon factor (després d'una contrasenya bona) continua sent del compte, com abans.
- Els errors de contrasenya amb una sessió oberta (canvis de contrasenya, de TOTP, de codis) continuen comptant-se al compte.
- **El temps mínim no tapa res si la feina triga més:** amb la cua de contrasenyes plena, una entrada pot passar d'1 segon. No s'ha mesurat amb l'Argon2id de producció ni al VPS.
- Una contrasenya errònia contra un compte que existeix continua escrivint una entrada (fins a 100 per hora, pel topall de l'adreça): és informació de debò per al titular, amb la IP.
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
| BUILDER350 | Les entrades agregades d'un compte no porten IP | Com les de les adreces sense compte (BUILDER332, acceptada pel CTO) |
| BUILDER351 | Restabliment: 30 minuts a la cua. La resta de plantilles: 48 hores | El que diu la revisió: la vida de l'enllaç, i 48 hores per a seguretat i recuperació |
| BUILDER352 | 100 llocs de 500 reservats per als correus de seguretat | La revisió demana reservar-ne; la xifra és meva |
| BUILDER353 | Temps mínim: 1 s a l'entrada, 500 ms a restabliment i recuperació | L'entrada fa un hash lent (uns 0,5 s mesurats amb quatre alhora, PR 174); les altres dues només escriuen. Tota entrada passa a trigar 1 s |
| BUILDER354 | `tanca-sessions` demana la clau del servidor i tanca també les entrades a mig fer | La clau, perquè l'ordre obre el servei sencer com `alta`. Una entrada a mig fer acabaria en una sessió nova |
