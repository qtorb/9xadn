# GTM · 11 · Què ha de canviar a 9xadn.com el dia que s'obri la beta

Data: 23/12/2026. Rol: GTM. Estat: **proposta**. No s'ha publicat res: la web està aturada fins que l'Albert ho digui.

Context: l'Albert va decidir el 23/12 obrir la beta el **dl 4/1/2027**, en lloc del pilot amb 10 co-investigadors (substitueix la GTM14 v2 i la GTM16). Aquell dia també surten el Show HN i el correu «ja pots entrar». Si l'obertura es mou, tot això es mou amb ella.

Regla: **fins que la beta no estigui oberta, la web no pot dir que es pot provar.** Aquests canvis es publiquen el dia que obri, quan l'entrada funcioni, i no abans. Fins llavors, només canvia el calendari que ja no és cert (§2).

**Data variable.** Segons el CTO, si el 3/1 falta algun punt, no s'obre el 4/1. Per això els textos diuen `[DATA]`: s'hi posa la data real el dia que s'obri.

**Què sabem de la beta (CTO, 23/12, encara no és al registre de main):** 50 places i, després, llista d'espera. Només repositoris públics de GitHub, fins a 3 per persona. Alta amb correu verificat, contrasenya i TOTP. Sense model extern. Cada persona pot descarregar el seu organisme i esborrar el compte. La prova 2 (migració) queda ajornada sense data. La validació ja no condiciona res, i el veredicte del 13/1 està pendent de confirmar.

Noms: segueixo la MARCA45 («organisme» als textos públics, no «Xen»). Els textos es generen des de `docs/gtm/02_web/textos_web.py` (portada i estat) i `textos_llista.py` (formulari i privacitat). Entre `[ ]` hi ha el que encara no sabem i ha de dir el CTO o els resultats.

## 1. Què cal tenir abans de publicar res del 4/1

| Peça | Per què | Qui |
|---|---|---|
| L'adreça d'entrada a la beta (`[URL]`) | Tots els botons hi apunten | CTO |
| Confirmar el flux: compte amb correu verificat, contrasenya i TOTP; fins a 3 repositoris públics de GitHub; descàrrega i esborrat | La web no pot descriure un flux que no existeix | CTO |
| Com es diu a la web que hi ha 50 places i quan s'han acabat | Si les places s'acaben, el botó ha de tornar a la llista d'espera | CTO i GTM |
| L'avís de privacitat de la beta: quines dades es llegeixen, on viuen i **qui les pot llegir** (avui la pàgina d'estat diu del pilot: «el podrem llegir») | És la primera objecció de l'HN, i sense aquest avís no es pot obrir | Marca (PR 149, avís del pilot) i l'Albert |
| Decisió sobre la llista d'espera després del 4/1 (§5) | L'avís actual diu que la subscripció s'acaba quan s'envia l'avís de llançament | Albert (decisió GTM nova) |
| Com es compten altes, retorns al dia 7 i troballes amb un sí | Si s'afegeix analítica al web, cal canviar l'avís de privacitat del web, que avui diu «No hi he instal·lat cap eina d'analítica» | CTO (CTO32-tel) |

## 2. Abans del 4/1: el que ja no és cert

A la pàgina d'estat, columna «Previst», la fila del pilot ja no correspon a la decisió vigent.

| Clau | Actual (ca) | Proposta |
|---|---|---|
| `cols` → Previst → «Pilot amb 10 persones» | «Quan els comptes i el fitxer portable funcionin. Durant el pilot, el Xen viurà al nostre servidor i el podrem llegir» | ca: «Beta oberta» · «Prevista el 4/1/2027. Abans s'ha de publicar qui pot llegir les dades.» |
| | | es: «Beta abierta» · «Prevista el 4/1/2027. Antes hay que publicar quién puede leer los datos.» |
| | | en: «Open beta» · «Planned for 4 Jan 2027. Who can read the data has to be published first.» |
| Portada `cta_h` | «Primer, 10 persones amb projectes vius» | ca: «Beta oberta, prevista el 4 de gener» · es: «Beta abierta, prevista el 4 de enero» · en: «Open beta, planned for 4 January» |
| Portada `cta_p` | «Busquem 10 persones amb diversos projectes digitals en marxa per provar-lo com a co-investigadores…» | ca: «Deixa el correu i t'avisaré el dia que obri.» · es: «Deja tu correo y te avisaré el día que abra.» · en: «Leave your email and I'll tell you the day it opens.» |

## 3. El 4/1: portada

| Clau | Actual (ca) | ca | es | en |
|---|---|---|---|---|
| `badge` | Laboratori obert | Beta oberta | Beta abierta | Open beta |
| `go` | Avisa'm quan el pugui provar | Entra a la beta | Entra en la beta | Join the beta |
| `home_desc` | «…Primera prova pública: desembre de 2026, a Signals.» | «…Beta oberta des del [DATA], amb 50 places.» | «…Beta abierta desde el [DATA], con 50 plazas.» | «…Open beta since [DATE], with 50 places.» |
| `cta_h` | (§2) | La beta és oberta | La beta está abierta | The beta is open |
| `cta_p` | (§2) | «Hi ha 50 places. Crees el compte amb el correu i un segon factor, i hi connectes fins a 3 repositoris públics de GitHub. Només els llegeix, sense cap model extern. Pots descarregar el teu organisme i esborrar el compte quan vulguis. És una beta: pot fallar, i la pàgina d'estat diu què funciona.» | «Hay 50 plazas. Creas la cuenta con tu correo y un segundo factor, y conectas hasta 3 repositorios públicos de GitHub. Solo los lee, sin ningún modelo externo. Puedes descargar tu organismo y borrar la cuenta cuando quieras. Es una beta: puede fallar, y la página de estado dice qué funciona. Por ahora, la app solo está en catalán.» | «There are 50 places. You create an account with your email and a second factor, and connect up to 3 public GitHub repositories. It only reads them, with no external model. You can download your organism and delete your account whenever you like. It's a beta: it can fail, and the status page says what works. For now, the app is only in Catalan.» |
| Formulari de la portada | Formulari de la llista d'espera | Botó a `[URL]` mentre quedin places; quan s'acabin, torna la llista d'espera (§5) | | |
| `case_note` | «En construcció…» | Només si el cas de la v0.1 ja funciona per a altres persones; si no, es manté | | |
| `real_try` → «Que sobrevisqui al model» | «Canviar-lo o apagar-lo sense perdre el criteri.» | El 23/12 la prova 1 havia passat segons la PR 159, que encara no està fusionada. Quan es fusioni, passa a «Ja funciona» amb el que digui el fitxer de resultats i l'enllaç al seu senyal | | |
| `real_try` → «Que te l'emportis» | «El fitxer portable encara no existeix.» | La prova 2 està ajornada sense data: es manté com està. La web no pot dir que l'organisme sobreviu al canvi de màquina. Sí que es pot dir que el pots descarregar, si el CTO ho confirma | | |

## 4. El 4/1: pàgina d'estat

- `status_lead`: ha de dir que la beta és oberta des del 4/1, i quines proves s'han fet i com han anat. Només les que hi hagi als fitxers de resultats, i sense cap xifra que no hi surti.
- `cols` → Fet: les proves 1 i 2 només si han passat, amb l'enllaç al seu senyal de Signals. Si una ha fallat, va a «En construcció» i diu que va fallar.
- `cols` → «Comptes amb 2FA i app al mòbil»: a Fet només si són al servidor.
- `cols` → «Beta oberta»: a Fet, amb la data real.
- `cols` → «Validació de 14 dies» (30/12–12/1) i veredicte del 13/1: es mantenen mentre l'Albert no digui res més.
- `nots`: hi ha d'haver una línia sobre qui pot llegir les dades, igual que a l'avís de privacitat de la beta.

## 5. Llista d'espera i privacitat

Amb 50 places, la llista d'espera continua fent falta després del 4/1. Però l'avís de privacitat aprovat a la GTM10 diu: «La subscripció s'acaba quan et dones de baixa, **quan envio l'avís de llançament**…», i el correu «ja pots entrar» és aquest avís. Si no es canvia res, aquell correu tanca la llista per a tothom.

Cal una decisió GTM nova abans de l'obertura. Proposta, alineada amb el correu del dia d'obertura (PR 163, `docs/gtm/12_correu_ja_pots_entrar.md`):

- El correu del dia d'obertura **és** l'avís de llançament. Amb ell s'acaba la llista actual, com diu l'avís de la GTM10, i se n'esborren les dades. Canviar-li el nom o avisar del canvi amb una baixa a un clic no allarga el permís: seria fer valer el silenci com a sí.
- Les places de la beta es donen per ordre d'alta **a la beta**: qualsevol persona s'hi apunta sola (fila BETA-4-1 de la PR 160), també qui era a la llista.
- Per a qui no tingui plaça, hi ha una **llista nova** amb un text nou. Cadascú s'hi apunta amb un clic des del correu o des de la web. Calen tres formularis nous de MailerLite (ca, es, en) i els seus enllaços.
- Avís de la llista nova, frase de la fi de la subscripció. ca: «La subscripció s'acaba quan et dones de baixa, quan t'avisem que hi ha plaça a la beta, si cancel·lo el projecte o quan fa 12 mesos que vas confirmar l'alta, el que passi primer.» es: «La suscripción termina cuando te das de baja, cuando te avisamos de que hay plaza en la beta, si cancelo el proyecto o cuando hace 12 meses que confirmaste el alta, lo que ocurra primero.» en: «Your subscription ends when you unsubscribe, when we tell you a beta place is free, if I cancel the project or 12 months after you confirmed, whichever comes first.»
- Formulari de la llista nova: `f_h` «Les places de la beta s'han acabat? Apunta't a la llista» (es: «¿Se han acabado las plazas de la beta? Apúntate a la lista»; en: «Beta full? Join the waiting list»). `f_b` «Avisa'm quan hi hagi plaça» (es: «Avísame cuando haya plaza»; en: «Tell me when there's a place»).

Són canvis de textos aprovats a la GTM10, i els ha d'aprovar l'Albert.

L'avís de privacitat de la **beta** és un altre document. Ha de dir quines dades es llegeixen (repositoris públics), on viuen, qui les pot llegir, que no s'envien a cap model extern i com es descarreguen i s'esborren. S'enllaça des del peu i des del botó d'entrada.
