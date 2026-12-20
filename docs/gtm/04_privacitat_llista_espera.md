# 9xADN · Privacitat de la llista d’espera

Albert Garcia Pujadas · 20 de desembre de 2026 · Proposta per a revisió jurídica · versió final

## Correu per a l’advocat

**Assumpte — 9xADN. Revisió del formulari i dels correus de la llista d’espera**

Hola,

Abans d’obrir la llista d’espera de 9xadn.com, voldria que revisessis què demano a qui s’hi apunta i què em comprometo a fer amb les seves dades. És un projecte personal, de moment sense societat ni activitat econòmica.

9xADN és un experiment de vida sintètica. Un «Xen» és un programa que neix amb un ADN de nou trets i explora pel seu compte Wikidata un cop al dia. «Fer néixer un Xen» vol dir crear-ne un de propi quan el projecte s’obri al públic. No és un producte físic ni un servei de pagament.

La idea és que qui vulgui saber quan podrà fer néixer un Xen rebi l’avís de llançament. A qui també vulgui seguir l’evolució del projecte, li enviaria com a màxim una actualització al mes fins al llançament.

T’adjunto la configuració actual i dues opcions. Voldria oferir les novetats si puc gestionar-ne la baixa per separat. Si no, obriré la llista només per a l’avís. M’interessa especialment que em confirmis si el formulari recull bé les dues opcions sense una casella de consentiment per a l’avís, quines dades meves he de fer públiques i què he de conservar després d’una baixa. Hi pots fer les correccions directament.

Gràcies,

Albert Garcia Pujadas  
albert@9xadn.com

---

## 1. Punt de partida

Aquesta revisió cobreix la visita al web i la llista d’espera. Apuntar-s’hi no crea cap Xen ni autoritza altres usos del correu. El funcionament dels Xen queda fora d’aquest document.

Configuració feta el 20 de desembre. El formulari encara no és públic i encara no s’han fet altes de prova ni enviaments reals.

| Element | Configuració actual |
| --- | --- |
| Responsable | Albert Garcia Pujadas, persona física. Contacte públic a hola@9xadn.com |
| Web | GitHub Pages, web estàtica en català, castellà i anglès. Sense analítica ni scripts de tercers declarats. GitHub registra la IP de les visites per seguretat. |
| Formulari | El navegador envia directament a assets.mailerlite.com el correu, l’idioma i, si es vol, la tria de novetats. No s’envia cap codi d’origen (apartat 2). L’usuari només escriu el correu. |
| Alta | Sol·licitud al web i confirmació per correu des de hola@9xadn.com, sense casella. Segons la configuració descrita, MailerLite registra la data de sol·licitud, la data de confirmació i la IP de confirmació. Cal comprovar els camps addicionals. |
| Enviaments previstos | Confirmació, benvinguda, fins a una actualització al mes i avís de llançament. El text curt original només parla d’avisar. |
| Proveïdors | MailerLite, pla gratuït. OVH Zimbra per a la bústia albert@9xadn.com, amb els àlies hola@ i dmarc@. Les respostes i els informes tècnics tenen un circuit propi. |

## 2. Canvis que proposo abans d’obrir

1. **Separar les dues decisions.** El botó demana l’avís de llançament. Una casella opcional, desmarcada, permet demanar novetats. La benvinguda només confirma què ha triat cadascú. Si el pla no permet gestionar bé les preferències, començaria només amb l’avís i eliminaria les referències a les novetats.
2. **Prescindir del canal a la fitxa personal.** El canal serveix per comparar captació. Si interessa mesurar-lo, estudiaria un recompte agregat sense associar-lo al correu. En aquesta proposta es deixa d’enviar el camp i es comprova si el proveïdor recull automàticament la URL o el referent.
3. **Tancar la llista quan compleixi la funció.** Proposo iniciar la supressió de pendents als 7 dies i donar de baixa cada persona quan s’enviï l’avís, si s’abandona el projecte o als 12 mesos de la seva confirmació, el que passi primer. Són terminis proposats, pendents de validació i implementació. No hi ha alta automàtica a cap butlletí posterior.
4. **Comprovar el seguiment dins dels correus.** Desactivar el seguiment de les obertures i verificar per separat els clics. Revisar els enllaços reescrits, els píxels i les pàgines de confirmació i baixa. Si hi ha mesurament individual, resoldre’l abans de publicar aquests textos.

**Condició per oferir les novetats.** La persona ha de poder retirar aquesta opció des dels correus amb la mateixa facilitat amb què l’ha activat. L’adreça de contacte queda com a alternativa. Si això o la prova de la tria falla, aplicar la variant de l’apartat 5. No cal afegir una casella genèrica d’acceptació de la política per resoldre aquests problemes.

## 3. Decisions per a l’advocat

| Qüestió | Què voldria concretar |
| --- | --- |
| Identificació i LSSI | En aquesta fase, hi ha activitat econòmica directa o indirecta a efectes de la LSSI? Cal avís legal amb NIF i domicili? Quina adreça postal vàlida puc fer servir al peu dels correus de MailerLite sense exposar innecessàriament el domicili particular? |
| Sol·licitud i consentiment | El botó «Avisa’m del llançament», la informació prèvia i la confirmació per correu acrediten una acció afirmativa inequívoca per a l’avís? Per a les novetats, n’hi ha prou amb la casella independent desmarcada? Valida la base per tractar l’adreça mentre l’alta està pendent i per acreditar les dues decisions. |
| Baixa parcial | Permetre desactivar només les novetats i, per separat, cancel·lar tota la subscripció satisfà l’article 7.3 del RGPD en el circuit provat? |
| Primera capa | El text del formulari identifica el responsable, la finalitat i els drets, i enllaça a la pàgina completa. Compleix la informació per capes? |
| Idioma | Si les proves mostren que la confirmació arriba en anglès encara que el formulari sigui en català o castellà, és suficient anticipar-ne el contingut en l’idioma del formulari? Si no, adaptar el circuit abans d’obrir. |
| Proveïdors i transferències | Confirmar rols de GitHub, MailerLite i OVH. Amb els fluxos reals, quins destinataris, països, garanties i mitjans per obtenir-ne còpia cal indicar? És suficient l’enllaç a la relació de subencarregats? |
| Galetes i seguiment | Amb el resultat de la prova de navegació i dels correus, hi ha algun accés o emmagatzematge al dispositiu que requereixi consentiment previ? Valorar també el seguiment dels enllaços. |
| Conservació | Validar els 7 dies i els 12 mesos. Concretar quines proves, registres de baixa o dades bloquejades cal mantenir, amb quina base i fins quan, inclòs l’article 32 de la LOPDGDD. Distingir la baixa de novetats de la baixa total i de la supressió. |

## 4. Comprovacions tècniques abans de publicar

MailerLite reserva l’edició del correu de confirmació als plans de pagament. Això no determina en quin idioma arribarà. També documenta que una adreça activa que repeteix l’alta amb un formulari de MailerLite no rep una nova confirmació. Comprovar el comportament del formulari propi amb dades de prova.

| Prova | Resultat esperat |
| --- | --- |
| Alta nova sense marcar | Després de confirmar, només benvinguda de servei i avís. |
| Alta nova marcada | La tria queda acreditada. La benvinguda indica que rebrà novetats i com deixar de rebre-les. |
| Adreça activa només amb avís, reenviada amb la casella marcada | Cap canvi sense verificació del titular. Si canvia, desactivar l’opció de novetats fins a resoldre-ho. |
| Baixa només de novetats | Es pot fer en un sol pas des de l’enllaç dels correus, sense escriure a ningú. Cap més actualització. L’avís continua actiu. Si no funciona, aplicar la variant només amb avís. |
| Baixa total i nova sol·licitud sense confirmar | Cap reactivació ni enviament de continguts. |
| Sol·licitud pendent al dia 8 | Verificar l’inici de la supressió i què passa amb l’enllaç antic. No esborrar una alta vigent per una petició repetida. |
| Llançament, cancel·lació o venciment individual | Aturar els enviaments corresponents i executar la política de conservació. Verificar que una alta que venç no afecta les altres. |

### Altres comprovacions

- [ ] Verificar el país del compte. Si és Espanya i el pla és gratuït, les condicions identifiquen MailerLite Limited (Irlanda). Arxivar el DPA aplicable. La clàusula 13 preveu transferències internacionals, sense demostrar per si sola que aquest compte en faci.
- [ ] Fer altes de prova amb casella marcada i desmarcada, i una sense confirmar. Registrar la versió del text, l’idioma, l’opció triada i les dates. Verificar què desa MailerLite sobre IP, ubicació i origen. No enviar novetats als pendents ni als qui només volen l’avís.
- [ ] Provar la baixa de novetats mantenint l’avís, la baixa total i la supressió. Comprovar que una nova sol·licitud sense confirmar no altera una preferència anterior. Programar i verificar la neteja. MailerLite diferencia Unsubscribe, Delete i Forget i indica 30 dies per completar l’esborrament amb Forget.
- [ ] Inspeccionar galetes, emmagatzematge i peticions de xarxa abans i després d’enviar. Revisar un correu real en cada idioma, inclosos remitent, domicili, seguiment i baixa.
- [ ] Completar els camps entre claudàtors de les tres versions amb els resultats i la validació jurídica. Si canvia la configuració, ajustar també els textos curts.

---

## 5. Formulari

### Variant de sortida si només s’ofereix l’avís

Fer servir els textos següents en lloc del bloc amb casella. Mantenir l’enllaç de privacitat i el botó de cada idioma. A la pàgina corresponent de l’apartat 6, eliminar la frase sobre les novetats, les referències a la tria i la frase sobre la baixa parcial. A la benvinguda, confirmar només l’avís. No enviar actualitzacions mensuals.

- **CA** · Vols que t’avisi quan puguis fer néixer un Xen? Soc l’Albert Garcia Pujadas. Amb el teu consentiment faré servir el correu per confirmar l’alta i avisar-te del llançament. La inscripció dura com a màxim 12 mesos des de la confirmació. Pots donar-te de baixa o exercir els teus drets a hola@9xadn.com.
- **ES** · ¿Quieres que te avise cuando puedas hacer nacer un Xen? Soy Albert Garcia Pujadas. Con tu consentimiento usaré tu correo para confirmar el alta y avisarte del lanzamiento. La inscripción dura como máximo 12 meses desde la confirmación. Puedes darte de baja o ejercer tus derechos en hola@9xadn.com.
- **EN** · Want to know when you can bring a Xen to life? I’m Albert Garcia Pujadas. With your consent, I’ll use your email to confirm your sign-up and let you know when 9xADN launches. Your sign-up lasts up to 12 months from confirmation. You can unsubscribe or exercise your rights at hola@9xadn.com.

### Variant amb avís i novetats opcionals

Mostrar l’opció i la informació bàsica abans del botó. Enllaçar «Privacitat» a la pàgina de l’idioma corresponent. No premarcar la casella.

### Català

**Quan podré fer néixer un Xen?**  
Deixa’m el teu correu i t’avisaré quan puguis fer-ho.

☐ També vull rebre novetats de 9xADN fins al llançament, com a màxim un cop al mes.

Soc l’Albert Garcia Pujadas. Amb el teu consentiment faré servir el correu per enviar-te l’avís i, si ho tries, les novetats. La inscripció dura com a màxim 12 mesos des de la confirmació. Pots donar-te de baixa o exercir els teus drets a hola@9xadn.com. [Privacitat](https://9xadn.com/ca/privacitat/)

**Botó · Avisa’m del llançament**

Després d’enviar el formulari — Si és una alta nova, busca el correu de 9xADN i confirma la sol·licitud en un termini de 7 dies. [Si aplica: El correu de confirmació pot arribar en anglès.]

### Castellano

**¿Cuándo podré hacer nacer un Xen?**  
Déjame tu correo y te avisaré en cuanto puedas hacerlo.

☐ También quiero recibir novedades de 9xADN hasta el lanzamiento, como máximo una vez al mes.

Soy Albert Garcia Pujadas. Con tu consentimiento usaré tu correo para enviarte el aviso y, si lo eliges, las novedades. La inscripción dura como máximo 12 meses desde la confirmación. Puedes darte de baja o ejercer tus derechos en hola@9xadn.com. [Privacidad](https://9xadn.com/es/privacidad/)

**Botón · Avísame del lanzamiento**

Tras enviar el formulario — Si es un alta nueva, busca el correo de 9xADN y confirma la solicitud en un plazo de 7 días. [Si aplica: El correo de confirmación puede llegar en inglés.]

### English

**When can I bring a Xen to life?**  
Leave your email and I’ll let you know as soon as you can.

☐ I’d also like to receive 9xADN updates until launch, at most once a month.

I’m Albert Garcia Pujadas. With your consent, I’ll use your email to send you the launch notice and any updates you’ve opted into. Your sign-up lasts up to 12 months from confirmation. You can unsubscribe or exercise your rights at hola@9xadn.com. [Privacy](https://9xadn.com/en/privacy/)

**Button · Notify me at launch**

After submission — If this is your first sign-up, look for an email from 9xADN and confirm within 7 days.

---

## 6. Pàgines de privacitat

**Nota interna.** Els textos assumeixen la variant amb novetats i els canvis de l’apartat 2. Abans de publicar, fer coincidir els noms dels enllaços amb els reals, completar els claudàtors i validar la base i el termini de conservació de la prova de l’alta. Verificar també si cal ampliar la informació sobre els registres de seguretat i la gestió de consultes. Retirar aquesta nota.

### Català · /ca/privacitat/

#### Privacitat de la llista d’espera de 9xADN

Soc l’Albert Garcia Pujadas, responsable del tractament de les teves dades. Em pots escriure a hola@9xadn.com.

**Què passa quan visites el web?** GitHub Pages allotja aquest web i registra la teva adreça IP per motius de seguretat. No hi he instal·lat cap eina d’analítica. [Confirmar l’absència de galetes i de seguiment un cop feta la prova.]

**Què rebràs si t’hi apuntes?** Necessito el teu correu per enviar-te un enllaç de confirmació. Si confirmes l’alta, rebràs una benvinguda i t’avisaré quan puguis fer néixer un Xen. Si ho has demanat, també rebràs novetats de 9xADN fins al llançament, com a màxim un cop al mes.

**Quines dades faig servir?** Amb el teu consentiment, faig servir el correu, l’idioma del formulari i la teva tria per enviar-te els missatges que has demanat. Per acreditar l’alta, es registren les dates de sol·licitud i confirmació i l’adreça IP de confirmació.

**Qui hi intervé?** Quan envies el formulari, el navegador transmet les dades directament a MailerLite Limited (Irlanda), que gestiona la llista i envia els correus per compte meu. Si em respons, OVH allotja la bústia on rebo el missatge. [Completar les transferències i garanties aplicables i com obtenir-ne còpia.]

**Fins quan?** Si no confirmes l’alta en 7 dies, iniciaré l’esborrament de la sol·licitud. La subscripció s’acaba quan et dones de baixa, quan envio l’avís de llançament, si cancel·lo el projecte o quan fa 12 mesos que vas confirmar l’alta, el que passi primer. [Concretar el termini d’esborrament i les dades que es conserven després, amb la base i el termini.]

**Com pots canviar d’opinió?** Pots retirar el consentiment en qualsevol moment amb l’enllaç de baixa dels enviaments o escrivint-me. Per mantenir l’avís i deixar de rebre novetats, tria «Desactiva les novetats» als correus. La retirada no afecta la licitud del tractament anterior.

A la mateixa adreça pots demanar accés, rectificació, supressió, limitació i portabilitat de les dades o oposar-te al tractament quan correspongui. També pots reclamar davant l’[Agència Espanyola de Protecció de Dades](https://www.aepd.es/).

### Castellano · /es/privacidad/

#### Privacidad de la lista de espera de 9xADN

Soy Albert Garcia Pujadas, responsable del tratamiento de tus datos. Puedes escribirme a hola@9xadn.com.

**¿Qué ocurre cuando visitas la web?** GitHub Pages aloja esta web y registra tu dirección IP por motivos de seguridad. No he instalado herramientas de analítica. [Confirmar la ausencia de cookies y de seguimiento una vez hecha la prueba.]

**¿Qué recibirás si te apuntas?** Necesito tu correo para enviarte un enlace de confirmación. Si confirmas el alta, recibirás una bienvenida y te avisaré cuando puedas hacer nacer un Xen. Si lo has pedido, también recibirás novedades de 9xADN hasta el lanzamiento, como máximo una vez al mes.

**¿Qué datos utilizo?** Con tu consentimiento, uso el correo, el idioma del formulario y tu elección para enviarte los mensajes que has solicitado. Para acreditar el alta, se registran las fechas de solicitud y confirmación y la dirección IP de confirmación.

**¿Quién interviene?** Al enviar el formulario, tu navegador transmite los datos directamente a MailerLite Limited (Irlanda), que gestiona la lista y envía los correos por mi cuenta. Si me respondes, OVH aloja el buzón donde recibo el mensaje. [Completar las transferencias y garantías aplicables y cómo obtener una copia.]

**¿Hasta cuándo?** Si no confirmas el alta en 7 días, iniciaré el borrado de la solicitud. La suscripción termina cuando te das de baja, cuando envío el aviso de lanzamiento, si cancelo el proyecto o al cumplirse 12 meses desde la confirmación, lo que ocurra primero. [Concretar el plazo de borrado y los datos que se conservan después, con su base y plazo.]

**¿Cómo puedes cambiar de opinión?** Puedes retirar tu consentimiento en cualquier momento mediante el enlace de baja de los envíos o escribiéndome. Para conservar el aviso y dejar de recibir novedades, elige «Desactivar novedades» en los correos. La retirada no afecta a la licitud del tratamiento anterior.

En esa misma dirección puedes solicitar acceso, rectificación, supresión, limitación y portabilidad de tus datos u oponerte al tratamiento cuando corresponda. También puedes reclamar ante la [Agencia Española de Protección de Datos](https://www.aepd.es/).

### English · /en/privacy/

#### Privacy notice — 9xADN waiting list

I’m Albert Garcia Pujadas, the data controller. You can reach me at hola@9xadn.com.

**What happens when you visit the site?** GitHub Pages hosts this site and logs your IP address for security purposes. I haven’t installed any analytics tools on the site. [Confirm there are no cookies or tracking once the test is done.]

**What will you receive?** I need your email address to send you a confirmation link. Once you confirm, you’ll receive a welcome email, and I’ll let you know when you can bring a Xen to life. If you’ve asked for updates, you’ll also hear from me at most once a month until launch.

**What data do I use?** With your consent, I use your email address, the language of the form and your preferences to send the messages you requested. The sign-up and confirmation dates and the IP address used to confirm are recorded as evidence of your request.

**Who handles your data?** When you submit the form, your browser sends the data directly to MailerLite Limited (Ireland), which manages the list and sends emails on my behalf. If you reply, OVH hosts the mailbox where I receive your message. [Add applicable international transfers, safeguards and how to obtain a copy.]

**How long do I keep your data?** If you don’t confirm within 7 days, I’ll start deleting your request. Your subscription ends when you unsubscribe, when I send the launch notice, if I cancel the project or 12 months after you confirm, whichever comes first. [Specify the deletion period and any data retained afterwards, the legal basis and retention period.]

**How can you change your mind?** You can withdraw consent at any time using the unsubscribe link in my emails or by contacting me. To keep the launch notice, select “Stop updates” in my emails. Withdrawing consent does not affect the lawfulness of earlier processing.

You can also contact me at that address to request access, correction, erasure, restriction or portability of your data, or to object to processing where applicable. You may lodge a complaint with the [Spanish Data Protection Agency](https://www.aepd.es/).

---

## 7. Fonts per a la revisió

- [RGPD](https://eur-lex.europa.eu/legal-content/ES/TXT/?uri=CELEX:32016R0679), articles 5, 6, 7, 13, 28 i 44 a 49.
- [LOPDGDD](https://www.boe.es/buscar/act.php?id=BOE-A-2018-16673), articles 11 i 32. [LSSI](https://www.boe.es/buscar/act.php?id=BOE-A-2002-13758), articles 10 i 20 a 22 i annex.
- [GitHub Pages i registre d’IP](https://docs.github.com/en/pages/getting-started-with-github-pages/what-is-github-pages).
- MailerLite · [Condicions](https://www.mailerlite.com/legal/terms-of-service) · [DPA i annexos](https://www.mailerlite.com/legal/data-processing-agreement) · [Supressió de subscriptors](https://www.mailerlite.com/help/how-to-delete-or-forget-a-subscriber).
- MailerLite · [Confirmació, plans i altes repetides](https://www.mailerlite.com/help/how-to-use-double-opt-in-when-collecting-subscribers) · [Gestió de preferències](https://www.mailerlite.com/help/how-to-use-the-preference-center). Verificar les funcions disponibles al compte.
- Comitè Europeu de Protecció de Dades · [Consentiment i retirada](https://www.edpb.europa.eu/system/files_en?file=2026-11%2Fedpb_guidelines-at-a-glance_consent-regulation_en.pdf).
