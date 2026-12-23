# 43 · B2: les tres correccions de la revisió de la PR 183

23/12/2026 · Builder · branca `claude/b2-tancament` (surt de `claude/b2-bloqueig-ip`).

El CTO va donar la PR 183 per correcta i va demanar tres correccions curtes abans d'obrir les altes. Són aquestes.

## Què canvia

1. **La parella es compta per /48 quan és IPv6, i el topall de l'adreça puja de 100 a 1.000 per hora (S4).** Fins ara, qui tingués un /48 podia repartir 10 errors a cada un de 10 /64 i bloquejar l'adreça 15 minuts per a tothom. Ara els 10 errors d'un /48 bloquegen aquell /48 i prou, i bloquejar l'adreça demana 1.000 errors en una hora, que amb el límit de 10 per xarxa són 100 xarxes diferents.
2. **Cap petició sense sessió ni contrasenya bona escriu una entrada pròpia.** Les contrasenyes errònies i els bloquejos s'agrupen en una entrada per compte, tipus, resultat i hora, amb el recompte i sense IP. L'única que va sola, amb la IP, és la del bloqueig que envia el correu del dia.
3. **`_txlock=immediate` a la connexió de SQLite.** `Obre` llegeix i després escriu dins d'una transacció. Si el servidor escrivia entremig, SQLite la refusava de seguida i `tanca-sessions` hauria fallat just en una emergència. Ara espera el seu torn.

## Decisions del Builder (pendents d'Albert)

- **BUILDER362.** La xarxa d'una IP la diu `xen-id` al domini (`Config.Xarxa`), perquè el domini no pot importar `net`. Sense aquesta funció, cada adreça és la seva pròpia xarxa. El registre continua desant l'adreça tal com arriba, no la xarxa.
- **BUILDER363.** Un bloqueig el correu del qual falla en enviar-se tampoc té entrada pròpia: queda agrupat com `bloqueig, correu fallat`. La regla del CTO parla només del que envia el correu.

## Límits que queden escrits

- SQLite no reparteix torns. Si el servidor escrivís sense parar durant més de 5 segons, obrir la base de dades encara podria fallar per esgotament de l'espera. Amb un servidor que escriu sovint però amb pauses, la prova obre 60 vegades sense cap fallada.
- El titular ja no veu al registre cada contrasenya errònia amb la IP, sinó quantes n'hi ha hagut cada hora. La IP només surt a l'entrada del bloqueig amb correu.
- Els recomptes en memòria es perden en reiniciar, com abans.
