# GTM · 11 · Què ha de canviar a 9xadn.com el dia que s'obri la beta

Data: 23/12/2026. Rol: GTM. Estat: **proposta**. No s'ha publicat res: la web està aturada fins que l'Albert ho digui.

Context: l'Albert va decidir el 23/12 obrir la beta el **dl 4/1/2027**, en lloc del pilot amb 10 co-investigadors (substitueix la GTM14 v2 i la GTM16). Aquell dia també surten el Show HN i el correu «ja pots entrar». Si l'obertura es mou, tot això es mou amb ella.

Regla: **fins que la beta no estigui oberta, la web no pot dir que es pot provar.** Aquests canvis es publiquen el mateix 4/1, quan l'entrada funcioni, i no abans. Fins llavors, només canvia el calendari que ja no és cert (§2).

Noms: segueixo la MARCA45 («organisme» als textos públics, no «Xen»). Els textos es generen des de `docs/gtm/02_web/textos_web.py` (portada i estat) i `textos_llista.py` (formulari i privacitat). Entre `[ ]` hi ha el que encara no sabem i ha de dir el CTO o els resultats.

## 1. Què cal tenir abans de publicar res del 4/1

| Peça | Per què | Qui |
|---|---|---|
| L'adreça d'entrada a la beta (`[URL]`) | Tots els botons hi apunten | CTO |
| Què fa la persona en entrar (`[flux]`): crear compte, connectar un projecte en només lectura… | La web no pot descriure un flux que no existeix | CTO |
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
| `home_desc` | «…Primera prova pública: desembre de 2026, a Signals.» | «…Beta oberta des del 4 de gener de 2027.» | «…Beta abierta desde el 4 de enero de 2027.» | «…Open beta since 4 January 2027.» |
| `cta_h` | (§2) | La beta és oberta | La beta está abierta | The beta is open |
| `cta_p` | (§2) | «És una beta: pot fallar, i la pàgina d'estat diu què funciona i què no. [flux en una frase].» | «Es una beta: puede fallar, y la página de estado dice qué funciona y qué no. [flujo en una frase].» | «It's a beta: it can fail, and the status page says what works and what doesn't. [flow in one sentence].» |
| Formulari de la portada | Formulari de la llista d'espera | Botó a `[URL]`; el formulari, segons §5 | | |
| `case_note` | «En construcció…» | Només si el cas de la v0.1 ja funciona per a altres persones; si no, es manté | | |
| `real_try` → «Que sobrevisqui al model» | «Canviar-lo o apagar-lo sense perdre el criteri.» | El 23/12 la prova 1 havia passat segons la PR 159, que encara no està fusionada. Quan es fusioni, passa a «Ja funciona» amb el que digui el fitxer de resultats i l'enllaç al seu senyal | | |
| `real_try` → «Que te l'emportis» | «El fitxer portable encara no existeix.» | Segons el resultat de la prova 2: si ha passat, passa a «Ja funciona» amb el que digui el fitxer de resultats; si no, es manté i diu que va fallar | | |

## 4. El 4/1: pàgina d'estat

- `status_lead`: ha de dir que la beta és oberta des del 4/1, i quines proves s'han fet i com han anat. Només les que hi hagi als fitxers de resultats, i sense cap xifra que no hi surti.
- `cols` → Fet: les proves 1 i 2 només si han passat, amb l'enllaç al seu senyal de Signals. Si una ha fallat, va a «En construcció» i diu que va fallar.
- `cols` → «Comptes amb 2FA i app al mòbil»: a Fet només si són al servidor.
- `cols` → «Beta oberta»: a Fet, amb la data real.
- `cols` → «Validació de 14 dies» (30/12–12/1) i veredicte del 13/1: es mantenen mentre l'Albert no digui res més.
- `nots`: hi ha d'haver una línia sobre qui pot llegir les dades, igual que a l'avís de privacitat de la beta.

## 5. Llista d'espera i privacitat

L'avís de privacitat aprovat a la GTM10 diu: «La subscripció s'acaba quan et dones de baixa, **quan envio l'avís de llançament**…». El correu del 4/1 («ja pots entrar») és aquest avís. Per tant:

- Després del 4/1, totes les subscripcions s'acaben, també les de les persones que van marcar les novetats, i se n'han d'esborrar les dades en 30 dies.
- Si es volen enviar correus després del 4/1, cal un text nou de consentiment i una decisió GTM nova. No es pot fer amb les altes actuals.

Proposta per decidir: el 4/1 el formulari desapareix de la portada i el substitueix el botó d'entrada a la beta. L'avís de la llista d'espera es manté publicat (sense indexar) fins que s'hagin esborrat les dades, amb una frase al principi:

- ca: «La llista d'espera es va tancar el 4 de gener de 2027, quan es va enviar l'avís de llançament.»
- es: «La lista de espera se cerró el 4 de enero de 2027, cuando se envió el aviso de lanzamiento.»
- en: «The waiting list closed on 4 January 2027, when the launch notice was sent.»

Les frases de l'avís que parlen en futur («t'avisaré quan puguis provar un Xen») passen a passat el mateix dia. És un canvi de text aprovat a la GTM10 i l'ha d'aprovar l'Albert.

L'avís de privacitat de la **beta** és un altre document i s'enllaça des del peu i des del botó d'entrada.
