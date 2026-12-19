"""Genera el lloc public de 9xadn.com (docs/gtm/02_web/site).

Us:  python3 docs/gtm/02_web/generar.py docs/gtm/02_web/site
Formulari de la llista d'espera (GTM9): nomes apareix si es defineixen les tres adreces
de formulari de MailerLite (pestanya HTML de cada formulari incrustat):
     ML_ACTION_CA=... ML_ACTION_ES=... ML_ACTION_EN=... python3 docs/gtm/02_web/generar.py docs/gtm/02_web/site
Sense aquestes variables, les pagines surten sense formulari.
"""
import json, os, sys, html
OUT = sys.argv[1]
ML = {l: os.environ.get("ML_ACTION_" + l.upper(), "").strip() for l in ("ca", "es", "en")}
FORM_ON = all(ML.values())
# Llista tancada d'origens (GTM2). Qualsevol altre valor es desa com "altre".
ORIGENS = ["web", "linkedin", "x", "hn", "reddit", "bluesky", "mastodon", "qtorb", "betalist", "producthunt", "butlleti"]
BASE = "https://9xadn.com"
DATE = "2026-12-19"
LANGS = ["ca", "es", "en"]
SLUG = {"home": {"ca": "", "es": "", "en": ""},
        "privacy": {"ca": "privacitat/", "es": "privacidad/", "en": "privacy/"},
        "how": {"ca": "com-funciona/", "es": "como-funciona/", "en": "how-it-works/"},
        "status": {"ca": "estat/", "es": "estado/", "en": "status/"}}
def url(p, l): return f"{BASE}/{l}/{SLUG[p][l]}"
def xdef(p): return BASE + "/" if p == "home" else url(p, "en")

FOUNDER = {"@type": "Person", "@id": BASE + "/#albert", "name": "Albert Garcia Pujadas",
           "url": "https://www.qtorb.com/",
           "sameAs": ["https://www.qtorb.com/", "https://x.com/qtorb", "https://www.linkedin.com/in/albertgpujadas/"]}
ORG = {"@type": "Organization", "@id": BASE + "/#org", "name": "9xADN", "url": BASE + "/",
       "logo": BASE + "/icon.svg", "founder": {"@id": BASE + "/#albert"}}
ALIFE = {"@type": "Thing", "name": "Artificial life", "sameAs": "https://en.wikipedia.org/wiki/Artificial_life"}

T = {
"ca": dict(
  name="Català", skip="Vés al contingut", nav=["Inici", "Com funciona", "Què és real avui"],
  foot="Projecte en prova privada. Sense llicència ni app pública encara. Fet per",
  tags={"real": "real", "dis": "dissenyat", "hip": "en estudi"},
  f_h="Llista d'espera",
  f_p="Deixa'm el teu correu i t'escriuré quan puguis fer néixer el teu Xen. Abans, com a molt, un correu al mes amb el que ha fet el meu.",
  f_l="Correu electrònic", f_b="Apunta-m'hi",
  f_ok="Fet. Ara mira el correu i confirma l'alta amb l'enllaç que t'he enviat.",
  f_ko="No s'ha pogut enviar. Torna-ho a provar d'aquí a una estona.",
  f_priv="Només guardo el teu correu, l'idioma i per on has arribat, per avisar-te. Ho gestiona MailerLite per encàrrec meu, amb servidors a la UE. Te'n pots donar de baixa a cada correu. <a href=\"/ca/privacitat/\">Privacitat</a>.",
  f_cta="Vols que t'avisi quan puguis provar-lo? <a href=\"/ca/#llista\">Apunta't a la llista d'espera</a>.",
  home_t="9xADN · Un experiment de vida sintètica",
  home_d="9xADN és un experiment de vida sintètica: el Xen, una entitat digital amb un ADN de nou trets que explora el coneixement obert pel seu compte.",
  home_h1="Un experiment de vida sintètica",
  home_body="""
<p class="lead">9xADN és un experiment de <strong>vida sintètica</strong> digital. Cada Xen neix amb un ADN de nou trets que no es tria, surt a explorar el coneixement obert pel seu compte i torna amb poques troballes i el camí que ha fet.</p>
<h2>Què és un Xen</h2>
<ul>
<li>Una entitat digital amb identitat pròpia: neix una sola vegada amb un <strong>ADN de nou trets</strong>, que no canvia mai. {real}</li>
<li>Decideix amb <strong>regles que s'expliquen</strong>, no amb un model de llenguatge. Cada pas té un motiu en números. {real}</li>
<li>Té un <strong>diari</strong> que guarda tot el que ha viscut i rebutja un historial alterat. {real}</li>
<li>Surt <strong>sol un cop al dia</strong> a Wikidata, amb un límit de 60 peticions i 12 passos, i torna amb una troballa com a màxim, o amb res. {dis}</li>
<li>Canvia amb el que viu, i diu per què. Aquest canvi es pot desfer; l'ADN, no. {dis}</li>
</ul>
<h2>Què no és</h2>
<ul>
<li>No és un xat ni un assistent: no li fas preguntes, li deixes un punt de partida.</li>
<li>No és un agent que actua per tu: només llegeix fonts obertes i t'ensenya el camí.</li>
<li>No és biologia sintètica: és vida sintètica <em>digital</em>, a la tradició de la <a href="https://en.wikipedia.org/wiki/Artificial_life">vida artificial</a>.</li>
<li>No té consciència ni intel·ligència pròpia, i no ho diem.</li>
</ul>
<h2>On som</h2>
<p>Prova privada. El primer Xen real, el de l'Albert, comença a sortir cada dia al desembre de 2026. Encara no hi ha app pública ni llicència. Tot el que és real i tot el que encara és disseny és a <a href="{status}">què és real avui</a>.</p>
<h2>Per què el 9</h2>
<p>Multiplica per 9 qualsevol enter positiu i suma'n les xifres fins que en quedi una: sempre surt 9 (2026 × 9 = 18234 → 18 → 9). Una identitat que persisteix encara que tot canviï. I nou trets: un ADN nou.</p>
""",
  how_t="Com funciona un Xen · 9xADN",
  how_d="Com neix, surt a explorar i torna un Xen de 9xADN, pas a pas, amb el que ja és real i el que encara és disseny.",
  how_h1="Com funciona un Xen",
  how_body="""
<p class="lead">Un Xen neix, surt sol a explorar Wikidata un cop al dia i torna amb una troballa o amb res, sempre amb el camí que ha fet. Són cinc passos.</p>
<ol class="steps">
<li><h2>1. Li deixes un punt de partida</h2><p>Una inquietud àmplia, per exemple «com es falsifica una imatge». El text es converteix en una entitat de Wikidata, sense IA. Tu tries on comença; el camí és seu. {dis}</p></li>
<li><h2>2. Neix amb un ADN de nou trets</h2><p>Surt a l'atzar en néixer i no es torna a sortejar. Els nou trets són curiositat, prudència, persistència, plasticitat, sociabilitat, especialització, retenció, eficiència i autonomia, i cadascun canvia una regla concreta de l'exploració. {real}</p></li>
<li><h2>3. Surt sol un cop al dia</h2><p>Recorre relacions entre entitats de Wikidata amb un pressupost fix: 60 peticions, 12 passos com a màxim i una troballa com a màxim. Dins dels límits que poses, i el pots aturar. {dis}</p></li>
<li><h2>4. Torna amb una troballa, o amb res</h2><p>Cada troballa porta el camí, la font i el motiu de cada pas en números. Molts dies torna sense res, i ho diu. {real} amb dades de prova.</p></li>
<li><h2>5. Canvia amb el que viu</h2><p>El que guardes o descartes ajusta la seva experiència, i ho pots desfer. L'ADN no es toca. {dis}</p></li>
</ol>
<h2>Preguntes</h2>
<h3>Fa servir intel·ligència artificial?</h3><p>No per decidir. El Xen tria cada pas amb regles explicables i deterministes. Es poden reproduir i comprovar.</p>
<h3>Quines dades llegeix?</h3><p>Només fonts públiques obertes. La primera és Wikidata. No llegeix els teus fitxers, ni els teus contactes, ni res del teu dispositiu.</p>
<h3>Puc provar-lo?</h3><p>Encara no. És en prova privada. Ho direm aquí quan es pugui.</p>
""",
  st_t="Què és real avui · 9xADN",
  st_d="Llista datada del que 9xADN ja fa i es pot comprovar, el que està dissenyat sense codi i el que encara és en estudi.",
  st_h1="Què és real avui",
  st_intro="Aquesta pàgina diu què és real, què és disseny aprovat i què és hipòtesi. Si una frase d'aquest lloc no hi és, no la prenguis com a fet. Actualitzat el",
  st_cols=["Afirmació", "Estat"],
  st_rows=[("El Xen neix amb un ADN de nou trets que no es torna a sortejar", "real"),
           ("Decideix amb regles explicables, sense model de llenguatge", "real"),
           ("El diari rebutja un historial alterat", "real"),
           ("Torna amb una troballa o amb res, amb el camí i el motiu de cada pas", "real"),
           ("Surt sol un cop al dia a Wikidata (60 peticions, 12 passos, 1 troballa)", "dis"),
           ("Canvia amb el que viu, i es pot desfer", "dis"),
           ("Publicar una troballa, una a una i només si la persona vol", "dis"),
           ("Descendència dins del teu dispositiu i amb permís", "hip")],
  st_tail="«Real» vol dir al codi i provat amb dades de prova. «Dissenyat» vol dir aprovat i encara sense codi o sense dies reals. «En estudi» vol dir hipòtesi.",
),
"es": dict(
  name="Español", skip="Ir al contenido", nav=["Inicio", "Cómo funciona", "Qué es real hoy"],
  foot="Proyecto en prueba privada. Aún sin licencia ni app pública. Hecho por",
  tags={"real": "real", "dis": "diseñado", "hip": "en estudio"},
  f_h="Lista de espera",
  f_p="Déjame tu correo y te escribiré cuando puedas hacer nacer tu Xen. Antes, como mucho, un correo al mes con lo que ha hecho el mío.",
  f_l="Correo electrónico", f_b="Apúntame",
  f_ok="Hecho. Ahora mira tu correo y confirma el alta con el enlace que te he enviado.",
  f_ko="No se ha podido enviar. Vuelve a probar dentro de un rato.",
  f_priv="Solo guardo tu correo, el idioma y por dónde has llegado, para avisarte. Lo gestiona MailerLite por encargo mío, con servidores en la UE. Puedes darte de baja en cada correo. <a href=\"/es/privacidad/\">Privacidad</a>.",
  f_cta="¿Quieres que te avise cuando puedas probarlo? <a href=\"/es/#llista\">Apúntate a la lista de espera</a>.",
  home_t="9xADN · Un experimento de vida sintética",
  home_d="9xADN es un experimento de vida sintética: el Xen, una entidad digital con un ADN de nueve rasgos que explora el conocimiento abierto por su cuenta.",
  home_h1="Un experimento de vida sintética",
  home_body="""
<p class="lead">9xADN es un experimento de <strong>vida sintética</strong> digital. Cada Xen nace con un ADN de nueve rasgos que no se elige, sale a explorar el conocimiento abierto por su cuenta y vuelve con pocos hallazgos y el camino que ha hecho.</p>
<h2>Qué es un Xen</h2>
<ul>
<li>Una entidad digital con identidad propia: nace una sola vez con un <strong>ADN de nueve rasgos</strong>, que no cambia nunca. {real}</li>
<li>Decide con <strong>reglas que se explican</strong>, no con un modelo de lenguaje. Cada paso tiene un motivo en números. {real}</li>
<li>Tiene un <strong>diario</strong> que guarda todo lo que ha vivido y rechaza un historial alterado. {real}</li>
<li>Sale <strong>solo una vez al día</strong> a Wikidata, con un límite de 60 peticiones y 12 pasos, y vuelve con un hallazgo como máximo, o con nada. {dis}</li>
<li>Cambia con lo que vive, y dice por qué. Ese cambio se puede deshacer; el ADN, no. {dis}</li>
</ul>
<h2>Qué no es</h2>
<ul>
<li>No es un chat ni un asistente: no le haces preguntas, le dejas un punto de partida.</li>
<li>No es un agente que actúa por ti: solo lee fuentes abiertas y te enseña el camino.</li>
<li>No es biología sintética: es vida sintética <em>digital</em>, en la tradición de la <a href="https://en.wikipedia.org/wiki/Artificial_life">vida artificial</a>.</li>
<li>No tiene conciencia ni inteligencia propia, y no lo decimos.</li>
</ul>
<h2>Dónde estamos</h2>
<p>Prueba privada. El primer Xen real, el de Albert, empieza a salir cada día en diciembre de 2026. Aún no hay app pública ni licencia. Todo lo que es real y lo que aún es diseño está en <a href="{status}">qué es real hoy</a>.</p>
<h2>Por qué el 9</h2>
<p>Multiplica por 9 cualquier entero positivo y suma sus cifras hasta que quede una: siempre sale 9 (2026 × 9 = 18234 → 18 → 9). Una identidad que persiste aunque todo cambie. Nueve rasgos. Un ADN nuevo.</p>
""",
  how_t="Cómo funciona un Xen · 9xADN",
  how_d="Cómo nace, sale a explorar y vuelve un Xen de 9xADN, paso a paso, con lo que ya es real y lo que aún es diseño.",
  how_h1="Cómo funciona un Xen",
  how_body="""
<p class="lead">Un Xen nace, sale solo a explorar Wikidata una vez al día y vuelve con un hallazgo o con nada, siempre con el camino que ha hecho. Son cinco pasos.</p>
<ol class="steps">
<li><h2>1. Le dejas un punto de partida</h2><p>Una inquietud amplia, por ejemplo «cómo se falsifica una imagen». El texto se convierte en una entidad de Wikidata, sin IA. Tú eliges dónde empieza; el camino es suyo. {dis}</p></li>
<li><h2>2. Nace con un ADN de nueve rasgos</h2><p>Sale al azar al nacer y no se vuelve a sortear. Los nueve rasgos son curiosidad, prudencia, persistencia, plasticidad, sociabilidad, especialización, retención, eficiencia y autonomía, y cada uno cambia una regla concreta de la exploración. {real}</p></li>
<li><h2>3. Sale solo una vez al día</h2><p>Recorre relaciones entre entidades de Wikidata con un presupuesto fijo: 60 peticiones, 12 pasos como máximo y un hallazgo como máximo. Dentro de los límites que pones, y lo puedes parar. {dis}</p></li>
<li><h2>4. Vuelve con un hallazgo, o con nada</h2><p>Cada hallazgo trae el camino, la fuente y el motivo de cada paso en números. Muchos días vuelve sin nada, y lo dice. {real} con datos de prueba.</p></li>
<li><h2>5. Cambia con lo que vive</h2><p>Lo que guardas o descartas ajusta su experiencia, y lo puedes deshacer. El ADN no se toca. {dis}</p></li>
</ol>
<h2>Preguntas</h2>
<h3>¿Usa inteligencia artificial?</h3><p>No para decidir. El Xen elige cada paso con reglas explicables y deterministas. Se pueden reproducir y comprobar.</p>
<h3>¿Qué datos lee?</h3><p>Solo fuentes públicas abiertas. La primera es Wikidata. No lee tus archivos, ni tus contactos, ni nada de tu dispositivo.</p>
<h3>¿Puedo probarlo?</h3><p>Todavía no. Está en prueba privada. Lo diremos aquí cuando se pueda.</p>
""",
  st_t="Qué es real hoy · 9xADN",
  st_d="Lista fechada de lo que 9xADN ya hace y se puede comprobar, lo que está diseñado sin código y lo que aún está en estudio.",
  st_h1="Qué es real hoy",
  st_intro="Esta página dice qué es real, qué es diseño aprobado y qué es hipótesis. Si una frase de este sitio no está aquí, no la tomes como un hecho. Actualizado el",
  st_cols=["Afirmación", "Estado"],
  st_rows=[("El Xen nace con un ADN de nueve rasgos que no se vuelve a sortear", "real"),
           ("Decide con reglas explicables, sin modelo de lenguaje", "real"),
           ("El diario rechaza un historial alterado", "real"),
           ("Vuelve con un hallazgo o con nada, con el camino y el motivo de cada paso", "real"),
           ("Sale solo una vez al día a Wikidata (60 peticiones, 12 pasos, 1 hallazgo)", "dis"),
           ("Cambia con lo que vive, y se puede deshacer", "dis"),
           ("Publicar un hallazgo, uno a uno y solo si la persona quiere", "dis"),
           ("Descendencia dentro de tu dispositivo y con permiso", "hip")],
  st_tail="«Real» significa en el código y probado con datos de prueba. «Diseñado» significa aprobado y aún sin código o sin días reales. «En estudio» significa hipótesis.",
),
"en": dict(
  name="English", skip="Skip to content", nav=["Home", "How it works", "What is real today"],
  foot="Private test. No licence or public app yet. Made by",
  tags={"real": "real", "dis": "designed", "hip": "under study"},
  f_h="Waiting list",
  f_p="Leave me your email and I'll write when you can bring your own Xen to life. Until then, at most one email a month about what mine has been doing.",
  f_l="Email address", f_b="Add me",
  f_ok="Done. Now check your inbox and confirm with the link I've just sent you.",
  f_ko="That didn't go through. Please try again in a while.",
  f_priv="I only keep your email, your language and where you came from, to let you know. MailerLite handles it on my behalf, on servers in the EU. You can unsubscribe from any email. <a href=\"/en/privacy/\">Privacy</a>.",
  f_cta="Want me to tell you when you can try it? <a href=\"/en/#llista\">Join the waiting list</a>.",
  home_t="9xADN · An experiment in synthetic life",
  home_d="9xADN is an experiment in synthetic life: the Xen, a digital entity with nine-trait DNA that explores open knowledge on its own.",
  home_h1="An experiment in synthetic life",
  home_body="""
<p class="lead">9xADN is an experiment in digital <strong>synthetic life</strong>. Each Xen is born with nine-trait DNA it does not choose, goes out to explore open knowledge on its own, and comes back with a few findings and the path it took.</p>
<h2>What a Xen is</h2>
<ul>
<li>A digital entity with its own identity: it is born once with <strong>nine-trait DNA</strong> that never changes. {real}</li>
<li>It decides with <strong>rules that explain themselves</strong>, not with a language model. Every step has a reason in numbers. {real}</li>
<li>It keeps a <strong>journal</strong> of everything it has lived, and rejects a tampered history. {real}</li>
<li>It goes out <strong>on its own once a day</strong> to Wikidata, within 60 requests and 12 steps, and returns with at most one finding, or nothing. {dis}</li>
<li>It changes with what it lives, and says why. That change can be undone; the DNA cannot. {dis}</li>
</ul>
<h2>What it is not</h2>
<ul>
<li>Not a chatbot or an assistant: you don't ask it questions, you give it a starting point.</li>
<li>Not an agent acting for you: it only reads open sources and shows you the path.</li>
<li>Not synthetic biology: it is <em>digital</em> synthetic life, in the tradition of <a href="https://en.wikipedia.org/wiki/Artificial_life">artificial life</a>.</li>
<li>It has no consciousness or intelligence of its own, and we don't claim it does.</li>
</ul>
<h2>Where we are</h2>
<p>Private test. The first real Xen, Albert's, starts going out daily in December 2026. There is no public app or licence yet. Everything that is real, and everything that is still design, is listed under <a href="{status}">what is real today</a>.</p>
<h2>Why 9</h2>
<p>Multiply any positive integer by 9 and add up its digits until one is left: it is always 9 (2026 × 9 = 18234 → 18 → 9). An identity that persists while everything changes. Nine traits, a brand-new DNA.</p>
""",
  how_t="How a Xen works · 9xADN",
  how_d="How a 9xADN Xen is born, goes out to explore and comes back, step by step, with what is already real and what is still design.",
  how_h1="How a Xen works",
  how_body="""
<p class="lead">A Xen is born, goes out alone to explore Wikidata once a day, and comes back with a finding or with nothing, always with the path it took. Five steps.</p>
<ol class="steps">
<li><h2>1. You give it a starting point</h2><p>A broad question, such as "how is an image faked". The text becomes a Wikidata entity, without AI. You choose where it starts; the path is its own. {dis}</p></li>
<li><h2>2. It is born with nine-trait DNA</h2><p>Drawn at random at birth and never redrawn. The nine traits are curiosity, prudence, persistence, plasticity, sociability, specialisation, retention, efficiency and autonomy, and each one changes a specific exploration rule. {real}</p></li>
<li><h2>3. It goes out alone once a day</h2><p>It follows relations between Wikidata entities on a fixed budget: 60 requests, at most 12 steps and at most one finding. Within the limits you set, and you can stop it. {dis}</p></li>
<li><h2>4. It comes back with a finding, or nothing</h2><p>Each finding carries the path, the source and the reason for every step in numbers. Many days it returns empty-handed, and says so. {real} with test data.</p></li>
<li><h2>5. It changes with what it lives</h2><p>What you keep or discard adjusts its experience, and you can undo it. The DNA is never touched. {dis}</p></li>
</ol>
<h2>Questions</h2>
<h3>Does it use artificial intelligence?</h3><p>Not to decide. The Xen picks every step with explainable, deterministic rules that can be replayed and checked.</p>
<h3>What data does it read?</h3><p>Only open public sources, starting with Wikidata. It does not read your files, your contacts or anything on your device.</p>
<h3>Can I try it?</h3><p>Not yet. It is in a private test. We will say so here when you can.</p>
""",
  st_t="What is real today · 9xADN",
  st_d="A dated list of what 9xADN already does and can be checked, what is designed without code, and what is still under study.",
  st_h1="What is real today",
  st_intro="This page says what is real, what is approved design and what is a hypothesis. If a sentence on this site is not backed here, do not take it as fact. Updated",
  st_cols=["Claim", "Status"],
  st_rows=[("A Xen is born with nine-trait DNA that is never redrawn", "real"),
           ("It decides with explainable rules, without a language model", "real"),
           ("Its journal rejects a tampered history", "real"),
           ("It returns with a finding or nothing, with the path and the reason for each step", "real"),
           ("It goes out alone once a day to Wikidata (60 requests, 12 steps, 1 finding)", "dis"),
           ("It changes with what it lives, and that can be undone", "dis"),
           ("Publishing a finding, one by one and only if the person wants to", "dis"),
           ("Offspring inside your own device and with permission", "hip")],
  st_tail="\"Real\" means in the code and tested with test data. \"Designed\" means approved but without code or real days yet. \"Under study\" means a hypothesis.",
),
}
OGLOC = {"ca": "ca_ES", "es": "es_ES", "en": "en_GB"}
CSS = """:root{color-scheme:light dark;--fg:#111522;--bg:#EEF0F2;--mut:#4a5163;--acc:#00A39A}@media(prefers-color-scheme:dark){:root{--fg:#EEF0F2;--bg:#111522;--mut:#b6bccb}}*{box-sizing:border-box}body{margin:0;font:17px/1.55 system-ui,-apple-system,"Segoe UI",sans-serif;color:var(--fg);background:var(--bg)}a{color:inherit;text-underline-offset:3px}.w{max-width:42rem;margin:0 auto;padding:1rem}header nav,footer nav{display:flex;flex-wrap:wrap;gap:.25rem 1rem;align-items:center}header a,footer a{min-height:44px;display:inline-flex;align-items:center}.logo{font-weight:700;text-decoration:none;border-left:4px solid var(--acc);padding-left:.5rem}h1{font-size:2rem;line-height:1.15;margin:1.5rem 0 1rem}h2{font-size:1.25rem;margin:2rem 0 .5rem}h3{font-size:1.05rem;margin:1.25rem 0 .25rem}.lead{font-size:1.15rem}.t{font-size:.75rem;border:1px solid currentColor;border-radius:999px;padding:0 .45rem;white-space:nowrap;color:var(--mut)}.steps{list-style:none;padding:0}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.5rem .25rem;border-bottom:1px solid var(--mut);vertical-align:top}footer{color:var(--mut);font-size:.9rem;margin-top:3rem}.skip{position:absolute;left:-999px}.skip:focus{left:1rem}#llista form{display:flex;flex-wrap:wrap;gap:.5rem;align-items:end}#llista label{flex-basis:100%}#llista input[type=email]{flex:1 1 14rem;min-height:44px;font:inherit;padding:.4rem .6rem;border:1px solid var(--mut);border-radius:6px;background:transparent;color:inherit}#llista button{min-height:44px;font:inherit;font-weight:600;padding:.4rem 1rem;border:0;border-radius:6px;background:var(--fg);color:var(--bg)}.small{font-size:.85rem;color:var(--mut)}"""

JS = """(()=>{const f=document.getElementById('ml');if(!f||!window.fetch)return;const O=%s;const q=(new URLSearchParams(location.search).get('o')||'').toLowerCase();if(q)f.elements['fields[origen]'].value=O.includes(q)?q:'altre';const st=document.getElementById('ml-st');f.addEventListener('submit',e=>{e.preventDefault();const b=f.querySelector('button');b.disabled=true;fetch(f.action,{method:'POST',body:new FormData(f),mode:'cors',credentials:'omit',referrerPolicy:'no-referrer'}).then(r=>r.ok?r.json():Promise.reject()).then(d=>{if(d&&d.success===false)throw 0;f.hidden=true;st.textContent=f.dataset.ok}).catch(()=>{st.textContent=f.dataset.ko;b.disabled=false})})})();""" % json.dumps(ORIGENS)

def form(l):
    t = T[l]
    return f"""<section id="llista" aria-labelledby="llista-t">
<h2 id="llista-t">{t["f_h"]}</h2>
<p>{t["f_p"]}</p>
<form id="ml" method="post" action="{html.escape(ML[l])}" data-ok="{html.escape(t["f_ok"])}" data-ko="{html.escape(t["f_ko"])}">
<label for="ml-em">{t["f_l"]}</label>
<input id="ml-em" type="email" name="fields[email]" required autocomplete="email" inputmode="email">
<input type="hidden" name="fields[idioma]" value="{l}">
<input type="hidden" name="fields[origen]" value="web">
<input type="hidden" name="ml-submit" value="1">
<input type="hidden" name="anticsrf" value="true">
<button type="submit">{t["f_b"]}</button>
</form>
<p id="ml-st" role="status" aria-live="polite"></p>
<p class="small">{t["f_priv"]}</p>
</section>
<script>{JS}</script>
"""

PRIV = {'ca': ('Privacitat · 9xADN', "Com tracta 9xADN les dades de la llista d'espera.", 'Privacitat', '<p class="lead">Aquest lloc no fa servir galetes ni cap eina de seguiment. L\'únic que recull és el correu de qui s\'apunta a la llista d\'espera.</p>\n<h2>Llista d\'espera</h2>\n<ul>\n<li><strong>Responsable:</strong> Albert Garcia Pujadas, que fa 9xADN. Contacte: <a href="mailto:hola@9xadn.com">hola@9xadn.com</a>.</li>\n<li><strong>Què guardo:</strong> el correu, l\'idioma de la pàgina, per on has arribat (per exemple «linkedin» o «web», d\'una llista tancada) i la data i la prova de la confirmació.</li>\n<li><strong>Per a què:</strong> avisar-te quan puguis fer néixer un Xen i, com a molt un cop al mes, explicar-te què fa el Xen. Res més, i no ho cedeixo a ningú.</li>\n<li><strong>Base:</strong> el teu consentiment, que dones en confirmar l\'alta des del correu. El pots retirar quan vulguis amb l\'enllaç de baixa de cada correu.</li>\n<li><strong>Qui ho gestiona per encàrrec meu:</strong> MailerLite, amb un contracte d\'encàrrec de tractament. Diu que guarda les dades a la UE (Google Cloud, Alemanya i Països Baixos).</li>\n<li><strong>Quant de temps:</strong> mentre siguis a la llista. Si et dones de baixa, només en conservo el correu marcat com a baixa perquè no et torni a escriure.</li>\n<li><strong>Els teus drets:</strong> accés, rectificació, supressió, oposició, limitació i portabilitat, escrivint a hola@9xadn.com. També pots reclamar a l\'Agència Espanyola de Protecció de Dades.</li>\n</ul>'), 'es': ('Privacidad · 9xADN', 'Cómo trata 9xADN los datos de la lista de espera.', 'Privacidad', '<p class="lead">Este sitio no usa cookies ni ninguna herramienta de seguimiento. Lo único que recoge es el correo de quien se apunta a la lista de espera.</p>\n<h2>Lista de espera</h2>\n<ul>\n<li><strong>Responsable:</strong> Albert Garcia Pujadas, que hace 9xADN. Contacto: <a href="mailto:hola@9xadn.com">hola@9xadn.com</a>.</li>\n<li><strong>Qué guardo:</strong> el correo, el idioma de la página, por dónde has llegado (por ejemplo «linkedin» o «web», de una lista cerrada) y la fecha y la prueba de la confirmación.</li>\n<li><strong>Para qué:</strong> avisarte cuando puedas hacer nacer un Xen y, como mucho una vez al mes, contarte qué hace el Xen. Nada más, y no lo cedo a nadie.</li>\n<li><strong>Base:</strong> tu consentimiento, que das al confirmar el alta desde el correo. Puedes retirarlo cuando quieras con el enlace de baja de cada correo.</li>\n<li><strong>Quién lo gestiona por encargo mío:</strong> MailerLite, con un contrato de encargo de tratamiento. Dice que guarda los datos en la UE (Google Cloud, Alemania y Países Bajos).</li>\n<li><strong>Cuánto tiempo:</strong> mientras estés en la lista. Si te das de baja, solo conservo el correo marcado como baja para no volver a escribirte.</li>\n<li><strong>Tus derechos:</strong> acceso, rectificación, supresión, oposición, limitación y portabilidad, escribiendo a hola@9xadn.com. También puedes reclamar ante la Agencia Española de Protección de Datos.</li>\n</ul>'), 'en': ('Privacy · 9xADN', 'How 9xADN handles waiting-list data.', 'Privacy', '<p class="lead">This site uses no cookies and no tracking tools. The only thing it collects is the email of people who join the waiting list.</p>\n<h2>Waiting list</h2>\n<ul>\n<li><strong>Controller:</strong> Albert Garcia Pujadas, who makes 9xADN. Contact: <a href="mailto:hola@9xadn.com">hola@9xadn.com</a>.</li>\n<li><strong>What I keep:</strong> your email, the page language, where you came from (for example "linkedin" or "web", from a closed list) and the date and proof of your confirmation.</li>\n<li><strong>Why:</strong> to tell you when you can bring a Xen to life and, at most once a month, what the Xen is doing. Nothing else, and I share it with no one.</li>\n<li><strong>Legal basis:</strong> your consent, given when you confirm from the email. You can withdraw it at any time with the unsubscribe link in every email.</li>\n<li><strong>Who handles it for me:</strong> MailerLite, under a data processing agreement. It says it stores data in the EU (Google Cloud, Germany and the Netherlands).</li>\n<li><strong>How long:</strong> while you are on the list. If you unsubscribe, I only keep your address marked as unsubscribed so I never write to you again.</li>\n<li><strong>Your rights:</strong> access, rectification, erasure, objection, restriction and portability, by writing to hola@9xadn.com. You can also complain to the Spanish Data Protection Agency (AEPD).</li>\n</ul>')}

def tag(l, k): return f'<span class="t">{T[l]["tags"][k]}</span>'

def page(p, l, title, desc, h1, body, ld):
    t = T[l]
    alts = "".join(f'<link rel="alternate" hreflang="{x}" href="{url(p,x)}">' for x in LANGS)
    alts += f'<link rel="alternate" hreflang="x-default" href="{xdef(p)}">'
    nav = "".join(f'<a href="/{l}/{SLUG[k][l]}"{" aria-current=\"page\"" if k==p else ""}>{n}</a>' for k, n in zip(["home","how","status"], t["nav"]))
    langs = "".join(f'<a href="{url(p,x)}" hreflang="{x}" lang="{x}">{T[x]["name"]}</a>' for x in LANGS if x != l)
    return f"""<!doctype html>
<html lang="{l}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{html.escape(title)}</title>
<meta name="description" content="{html.escape(desc)}">
<meta name="robots" content="{"noindex,follow" if p == "privacy" else "index,follow,max-snippet:-1,max-image-preview:large"}">
<link rel="canonical" href="{url(p,l)}">
{alts}
<link rel="alternate" type="text/markdown" href="{url(p,l)}index.md">
<link rel="icon" href="/icon.svg" type="image/svg+xml">
<meta name="theme-color" content="#111522">
<meta property="og:type" content="website">
<meta property="og:site_name" content="9xADN">
<meta property="og:title" content="{html.escape(title)}">
<meta property="og:description" content="{html.escape(desc)}">
<meta property="og:url" content="{url(p,l)}">
<meta property="og:locale" content="{OGLOC[l]}">
<meta name="twitter:card" content="summary">
<style>{CSS}</style>
<script type="application/ld+json">{json.dumps(ld, ensure_ascii=False, separators=(",",":"))}</script>
</head>
<body>
<a class="skip" href="#c">{t["skip"]}</a>
<header class="w"><nav aria-label="9xADN"><a class="logo" href="/{l}/">9xADN</a>{nav}</nav></header>
<main id="c" class="w">
<h1>{h1}</h1>
{body}
</main>
<footer class="w"><p>{t["foot"]} <a href="https://www.qtorb.com/" rel="author">Albert Garcia Pujadas</a>. <time datetime="{DATE}">{DATE}</time></p><nav aria-label="lang">{langs}</nav></footer>
</body>
</html>
"""

def fill(l, s): return s.replace("{real}", tag(l,"real")).replace("{dis}", tag(l,"dis")).replace("{hip}", tag(l,"hip")).replace("{status}", "/"+l+"/"+SLUG["status"][l])

sitemap_urls = []
for l in LANGS:
    t = T[l]
    common = [FOUNDER, ORG, {"@type": "WebSite", "@id": BASE + "/#site", "url": BASE + "/", "name": "9xADN", "publisher": {"@id": BASE + "/#org"}, "inLanguage": LANGS}]
    home_body = fill(l, t["home_body"])
    how_body = fill(l, t["how_body"])
    if FORM_ON:
        i = home_body.rindex("<h2>")  # abans de «Per què el 9»
        home_body = home_body[:i] + form(l) + home_body[i:]
        how_body += f"<p>{t['f_cta']}</p>\n"
    defs = {
      "home": (t["home_t"], t["home_d"], t["home_h1"], home_body,
               {"@type": "WebPage", "about": [ALIFE, {"@id": BASE + "/#org"}]}),
      "how": (t["how_t"], t["how_d"], t["how_h1"], how_body,
              {"@type": ["WebPage"], "mainEntity": {"@type": "TechArticle", "headline": t["how_h1"], "author": {"@id": BASE + "/#albert"}, "publisher": {"@id": BASE + "/#org"}, "datePublished": DATE, "dateModified": DATE, "inLanguage": l, "about": [ALIFE, {"@type": "Thing", "name": "Wikidata", "sameAs": "https://www.wikidata.org/wiki/Q2013"}]}}),
    }
    rows = "".join(f"<tr><td>{a}</td><td>{tag(l,k)}</td></tr>" for a, k in t["st_rows"])
    st_body = f'<p class="lead">{t["st_intro"]} <time datetime="{DATE}">{DATE}</time>.</p><table><thead><tr><th>{t["st_cols"][0]}</th><th>{t["st_cols"][1]}</th></tr></thead><tbody>{rows}</tbody></table><p>{t["st_tail"]}</p>'
    claims = {"@type": "ItemList", "name": t["st_h1"], "itemListElement": [{"@type": "ListItem", "position": i+1, "name": a, "description": t["tags"][k]} for i, (a, k) in enumerate(t["st_rows"])]}
    defs["status"] = (t["st_t"], t["st_d"], t["st_h1"], st_body, {"@type": "WebPage", "mainEntity": claims})
    if FORM_ON:
        pt, pd, ph, pb = PRIV[l]
        defs["privacy"] = (pt, pd, ph, pb, {"@type": "WebPage"})
    for p, (title, desc, h1, body, extra) in defs.items():
        wp = {"@id": url(p,l) + "#page", "url": url(p,l), "name": title, "description": desc, "inLanguage": l, "isPartOf": {"@id": BASE + "/#site"}, "dateModified": DATE, **extra}
        ld = {"@context": "https://schema.org", "@graph": common + [wp]}
        d = os.path.join(OUT, l, SLUG[p][l]); os.makedirs(d, exist_ok=True)
        open(os.path.join(d, "index.html"), "w").write(page(p, l, title, desc, h1, body, ld))
        # markdown twin for AI fetchers
        import re
        md = re.sub(r"<span class=\"t\">([^<]+)</span>", r"[\1]", body)
        md = re.sub(r"<h2>(.*?)</h2>", r"\n## \1\n", md); md = re.sub(r"<h3>(.*?)</h3>", r"\n### \1\n", md)
        md = re.sub(r"<li><h2>", "<h2>", md); md = re.sub(r"<li>", "- ", md); md = re.sub(r"<tr><td>(.*?)</td><td>(.*?)</td></tr>", r"- \1: \2\n", md)
        md = re.sub(r'<a href="([^"]+)">(.*?)</a>', lambda m: f"[{m.group(2)}]({m.group(1) if m.group(1).startswith('http') else BASE + m.group(1)})", md)
        md = re.sub(r"</?(strong)>", "**", md); md = re.sub(r"</?em>", "_", md)
        md = re.sub(r"<[^>]+>", "", md); md = md.replace("- \n## ", "## "); md = re.sub(r"\n{3,}", "\n\n", md).strip()
        open(os.path.join(d, "index.md"), "w").write(f"# {h1}\n\n> {desc}\n\nURL: {url(p,l)} · {DATE}\n\n{md}\n")
        if p != "privacy":
            sitemap_urls.append((p, l))

sm = ['<?xml version="1.0" encoding="UTF-8"?>', '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">']
for p, l in sitemap_urls:
    sm.append(f"<url><loc>{url(p,l)}</loc><lastmod>{DATE}</lastmod>" + "".join(f'<xhtml:link rel="alternate" hreflang="{x}" href="{url(p,x)}"/>' for x in LANGS) + f'<xhtml:link rel="alternate" hreflang="x-default" href="{xdef(p)}"/></url>')
sm.append(f'<url><loc>{BASE}/</loc><lastmod>{DATE}</lastmod></url>')
sm.append("</urlset>")
open(os.path.join(OUT, "sitemap.xml"), "w").write("\n".join(sm) + "\n")
