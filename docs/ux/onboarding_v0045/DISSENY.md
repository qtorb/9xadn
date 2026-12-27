# 9xADN v0.04.5: onboarding, Inici i barra lateral

27/12/2026 · **Estat: proposta, pendent d’aprovació.**

Tres passos (Choose, Connect, Test), una decisió per pantalla i sense barra lateral fins a la primera lectura real d’una IA. El prototip és a [`prototip/`](prototip/index.html).

## Per què avui l’onboarding pot no sortir

El panell només obre l’onboarding si no hi ha dades d’abans. Amb dades d’una versió anterior i l’executable en una altra carpeta, surt «No AI is connected», «Connect another AI» i «Multi-LLM Context». Reproduït amb la v0.04.4 a Linux ([captura](captures/error_reproduit_v0.04.4.png)).

Hi ha un segon problema: cada executable en una ruta nova desconnecta les IA, i el panell no ho explica. La proposta ho detecta i diu «Reconnect Claude Desktop».

## Pantalla per pantalla

| Pantalla | Què es veu primer | Acció principal | Sortida discreta |
| --- | --- | --- | --- |
| 1. Tria | Què és 9xADN en una frase i quatre targetes | Clicar una targeta | Import a .9x file · Skip setup |
| 1. Web | Un sol camp per al domini | Continue | Start without a website |
| 1. Regla (només Personal) | Una regla d’exemple editable | Continue | Another example |
| 1. Permís | Què podrà comprovar 9xADN i què no pot canviar | Allow | Not now |
| 2. Connecta | Només les IA trobades a l’ordinador | Connect | Skip setup |
| 2. Reinicia | «Config saved. Now restart Claude Desktop» i espera en viu | Avança sola | I have restarted it |
| 3. Comprova | El prompt i l’espera en viu | Copy prompt | Continue without testing |
| 3. Llegit | Confirmació verda, hora i regles per comparar amb la resposta | Go to Home |  |
| Inici | El pas que falta, o la decisió pendent, o «Nothing is waiting for you» | Una de sola | Hide this step |

A Inici, sota la targeta gran, només hi ha les teves IA i les tres últimes activitats. La llista de tres passos desapareix sola quan s’acaba.

## Microcopy en anglès

| Moment | Text |
| --- | --- |
| Tria · títol | One memory and one set of rules for all your AIs |
| Tria · subtítol | Stored on this computer and controlled by you. What do you want to start with? |
| Targeta 1 | SEO Technical Guardian: Rules for technical changes, checks of your site and redirect files. |
| Targeta 2 | GEO Entity & Authority: How AIs should name and cite you: facts, sources, llms.txt and JSON-LD. |
| Targeta 3 | Google Ads Performance: Review search terms and budget, and prepare negative keyword files. |
| Targeta 4 | Personal: Start blank, with one rule of your own. |
| Web · títol | Which website is it for? |
| Web · subtítol | Its first rules will be about this site. |
| Regla · títol | What should your AIs always do? |
| Regla · exemple | Answer me in English, with short sentences. |
| Permís · títol | Can your AIs use 9xADN to check yourbrand.com? |
| Permís · text | It reads public pages of yourbrand.com when an AI asks. It can update a note or create a redirects file on this computer, but only after you approve each one. It cannot change your website. |
| Connecta · títol | Connect your first AI |
| Connecta · text | We add 9xADN to its settings file on this computer and first save a copy of it (.9xadn.bak). |
| Reinicia · títol | Config saved. Now restart Claude Desktop |
| Reinicia · passos | Quit it completely. On Windows, right-click its icon next to the clock and choose Quit. Open it again. This page will notice and move on. |
| Reinicia · espera | Waiting for Claude Desktop to open again… |
| Cap IA trobada | We could not find Claude Desktop or Grok Build. Install one of them and this page will find it. Your organism is already saved. |
| Comprova · títol | Ask Claude Desktop to read your rules |
| Comprova · text | Paste this in a new chat. If it asks for permission to use 9xADN, allow it. |
| Prompt | Read my organism in 9xADN and list the rules you must follow when you work on yourbrand.com. |
| Espera | Waiting for the first read from Claude Desktop… |
| Ajuda | Nothing happens? Claude Desktop was probably still open when you connected it. Quit it completely, open it and send the prompt again. |
| Confirmació verda | Claude Desktop has just read your rules |
| Sota la confirmació | Check that its answer includes: (les regles) |
| Sortides | Skip setup · Continue without testing · Not now · Go to Home |
| Inici · tercer pas | Run your first check of yourbrand.com |
| Inici · tot fet | Nothing is waiting for you. Work in Claude Desktop as usual. Requests for your approval will appear here. |

La llista completa, amb català i castellà, és a [MICROCOPY.md](MICROCOPY.md).

## Quan surt l’onboarding

| Situació en obrir 9xADN | Què surt |
| --- | --- |
| Primera vegada, o dades d’abans que ningú ha fet servir | Pas 1 |
| El va deixar a mitges | El pas on era |
| El va acabar o el va saltar | Inici, amb el pas que falta si n’hi ha |
| Ja tenia notes, regles pròpies o una IA que llegeix | Inici |
| Té dades i l’executable és en una altra carpeta | Inici, amb «Reconnect» |

- **Tornar-hi:** la llista d’Inici reobre el pas que falta; Settings té «Repeat the setup».
- **Segon organisme:** selector de dalt, «New digital organism». Fa el mateix pas 1. Si una IA ja llegeix, va directe a la prova, sense reiniciar res.
- **Seguretat:** repetir-lo sempre crea un organisme nou. Mai toca els que ja tens.

## Barra lateral i noms

| Ara | Proposta | Motiu |
| --- | --- | --- |
| Memory | Rules and notes | Diu què hi trobaràs |
| Assistants | Your AIs | És el nom que fa servir la resta del panell |
| How 9xADN works | Help | Més curt i més esperable |
| Create another organism | New digital organism | El nom del producte |
| Multi-LLM Context | El nom real, per exemple «yourbrand.com SEO» | Identifica el teu organisme |
| Subtítol a cada element | Fora | Guanya l’alçada que faltava |
| Everything stays on this computer | Passa al pas 1 com a «Stored on this computer» | Al costat de les mètriques no era exacte |

Home, Activity, Settings i Pause all AIs es queden. La barra actual necessita 582 px d’alçada i es talla en un portàtil amb la pantalla al 125%. La nova hi cap, i Anonymous metrics sempre es veu.

## Tres fets del motor que condicionen el disseny

- **El senyal de lectura no és `connectat_el`.** És l’hora del clic a Connect. El verd surt amb l’estat `verificada`, que només arriba quan la IA llegeix de debò, i pot trigar fins a 2 segons a veure’s.
- **Les tres plantilles són noves.** Tenen tres regles cadascuna. El motor v0.04.4 les importa totes, en els tres idiomes.
- **El permís s’ha de demanar al pas 1.** Avui les capacitats no es poden afegir a un organisme ja creat.

## Tancament

- **Recomanació:** construir-ho com una sola versió. Al motor només li calen dos canvis petits: recordar si l’onboarding s’ha fet i detectar una IA que apunta a una altra còpia.
- **Risc principal:** el reinici de Claude Desktop. A Windows, tancar la finestra no el tanca del tot, i és on més gent es pot quedar parada.
- **Evidència que falta:** Windows amb Claude Desktop i Grok Build reals, una comprovació contra un web real i 5 persones cronometrades. Els menys de 2 minuts encara no s’han mesurat.
- **Decisió:** cal aprovar el flux i les nou regles de les plantilles abans de construir.
