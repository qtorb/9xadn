"""Textos de la beta amb compte, en dues fases (ca/es/en). generar.py els posa damunt de textos_web.py.

FASE=abans   (per defecte) el que és cert mentre l'alta amb compte no és oberta. Es pot publicar ja.
FASE=proves  no anuncia la beta ni hi enllaça, mentre l'Albert la prova (GTM23).
FASE=oberta  el dia que l'alta respongui i s'hagi provat amb un compte nou, i no abans.

La fase «abans» no promet cap data per a l'alta amb compte (GTM21). La fase «oberta» agafa el dia d'OBERTURA=AAAA-MM-DD. Pla i condicions: ../13_obertura_28-12.md
"""
import os, re

OBERTURA = os.environ.get("OBERTURA", "")   # dia que s'obre de veritat l'alta amb compte; només FASE=oberta
REVISAT = "2026-12-23"    # darrera revisió dels textos de la fase «abans»
_M = {"ca": {12: "de desembre", 1: "de gener", 2: "de febrer"}, "es": {12: "de diciembre", 1: "de enero", 2: "de febrero"}, "en": {12: "December", 1: "January", 2: "February"}}

def dia(l, d=None, curt=False):
    d = d or OBERTURA or REVISAT
    _, m, dd = (int(x) for x in d.split("-"))
    if curt: return f"{dd} {_M['en'][m][:3]}" if l == "en" else f"{dd}/{m}"
    return f"{dd} {_M[l][m]}"

# ---- MARCA45: en públic, «organisme», mai «Xen» ----
# Es fa en generar i no a cada text, perquè un text nou no el pugui tornar a treure. generar.py falla si en queda cap.
_R = {
 "ca": [(r"Hi construïm els Xens: organismes digitals", "Hi construïm organismes digitals"), (r"\bUn Xen real\b", "Un organisme real"),
        (r"\bel Xen #1", "el primer organisme"), (r"\bEl Xen #1", "El primer organisme"), (r"\bXen Lab\b", "Lab de 9xADN"), (r"\bXen d’Albert", "Organisme d’Albert"),
        (r"\b([Dd])el Xen\b", r"\1e l’organisme"), (r"\b([Aa])l Xen\b", r"\1 l’organisme"), (r"\bel Xen\b", "l’organisme"), (r"\bEl Xen\b", "L’organisme"),
        (r"\bde Xens?\b", "d’organismes"), (r"\bXens\b", "organismes"), (r"\bXen\b", "organisme")],
 "es": [(r"En él construimos los Xens: organismos digitales", "En él construimos organismos digitales"),
        (r"\bel Xen #1", "el primer organismo"), (r"\bEl Xen #1", "El primer organismo"), (r"\bXen Lab\b", "Lab de 9xADN"), (r"\bXen de Albert", "Organismo de Albert"),
        (r"\bXens\b", "organismos"), (r"\bXen\b", "organismo")],
 "en": [(r"We build Xens: digital organisms", "We build digital organisms"), (r"\bXen #1", "the first organism"), (r"\bXen Lab\b", "9xADN Lab"),
        (r"\ba Xen\b", "an organism"), (r"\bA Xen\b", "An organism"), (r"\bXens\b", "organisms"), (r"\bXen\b", "organism")],
}
def organisme(v, l):
    if isinstance(v, str):
        for a, b in _R[l]: v = re.sub(a, b, v)
        return re.sub(r"(^|[.:] )the first organism", lambda m: m[1] + "The first organism", v) if l == "en" else v
    if isinstance(v, (list, tuple)): return type(v)(organisme(x, l) for x in v)
    if isinstance(v, dict): return {k: organisme(x, k if k in _R else l) for k, x in v.items()}
    return v

def _canvia(s, parells):
    for a, b in parells:
        assert a in s, f"No es troba el text que s'ha de canviar: {a[:60]}"
        s = s.replace(a, b)
    return s

def _dins(v, a, b):
    """Canvia a per b en qualsevol text de dins de v."""
    if isinstance(v, str): return v.replace(a, b)
    if isinstance(v, (list, tuple)): return type(v)(_dins(x, a, b) for x in v)
    return v

# ---- Comú a les dues fases ----
COMU = {
"ca": dict(foot_note="9xADN és un projecte en fase de proves. La imatge i les funcions poden canviar.",
  home_desc="Autònom, amb el teu permís. Dona-li un repositori públic de GitHub: el mira al teu navegador i t’ensenya què hi ha trobat, amb la prova. Només llegeix i decideix sense cap LLM. Beta oberta.",
  st_note="Les peces amb vora discontínua són en construcció o previstes. Des del 21/12, el primer organisme llegeix GitHub des d’aquest servidor, només en lectura. El servidor també publica l’app, a app.9xadn.com."),
"es": dict(foot_note="9xADN es un proyecto en fase de pruebas. La imagen y las funciones pueden cambiar.",
  home_desc="Autónomo, con tu permiso. Dale un repositorio público de GitHub: lo mira en tu navegador y te enseña qué ha encontrado, con la prueba. Solo lee y decide sin ningún LLM. Beta abierta.",
  st_note="Las piezas con borde discontinuo están en construcción o previstas. Desde el 21/12, el primer organismo lee GitHub desde este servidor, solo en lectura. El servidor también publica la app, en app.9xadn.com."),
"en": dict(foot_note="9xADN is a project under test. Its look and features may change.",
  home_desc="Autonomous, with your permission. Give it a public GitHub repository: it looks at it in your browser and shows you what it found, with the evidence. It only reads, and it decides without any LLM. Open beta.",
  st_note="Pieces with a dashed border are in progress or planned. Since 21 Dec, the first organism has been reading GitHub from this server, read-only. The server also hosts the app, at app.9xadn.com."),
}
PILOT = {"ca": ("Durant el pilot, al servidor de 9xADN", "Al servidor de 9xADN o, a la beta sense compte, al teu navegador"),
         "es": ("Durante el piloto, en el servidor de 9xADN", "En el servidor de 9xADN o, en la beta sin cuenta, en tu navegador"),
         "en": ("During the pilot, on 9xADN’s server", "On 9xADN’s server or, in the beta without an account, in your browser")}

# ---- FASE «abans» ----
def abans(l):
    return {
"ca": dict(
  go="Prova la beta al navegador", stl="Beta oberta des del 23 de desembre. Amb compte, encara no: obrirà quan estigui provada.",
  cal=[("21/12", "Fet: el primer organisme comença a treballar cada dia sobre qtorb/9xadn i qtorb/rosmarops-web, només en lectura."),
       ("23/12", "Fet: s’obre la beta. Funciona al navegador, amb un repositori públic i sense compte."),
       ("Ara", "En marxa: beta amb compte. Un organisme que treballa sol cada dia, amb 50 places i només repositoris públics.")],
  cal_note="La prova de migració està ajornada, encara sense data. Si una data es mou, ho direm aquí.",
  cta_h="Beta amb compte: t’aviso quan obri",
  cta_p="Hi haurà 50 places i només llegirà repositoris públics de GitHub. Obrirà quan estigui a punt i provada. Deixa el correu i t’avisaré quan la puguis provar.",
  status_lead="Preferim dir-ho clar. Des del 21 de desembre, el primer organisme treballa cada dia al nostre servidor i tria què mira de dos projectes reals. Fins al dia 22 no hi havia trobat res per proposar. Des del 23, la beta és oberta: en pots provar un al navegador, sense compte. Ara ve la beta amb compte.",
  f_nova=[("Beta oberta, al navegador", "Des del 23/12, a 9xadn.com/beta: un repositori públic, sense compte. El registre es queda al teu navegador i encara no treballa sol cada dia")],
  e=[("Beta amb compte", f"L’estem acabant: 50 places, fins a 3 repositoris públics i un organisme que treballa sol cada dia. No obrirà si hi falta cap peça de seguretat"),
     ("Comptes amb 2FA i app al mòbil", "L’app ja és a app.9xadn.com, de moment només per al compte de l’Albert. Falta l’alta oberta"),
     ("Prova del model", "Feta el 23/12 amb dos models reals i tres dies de laboratori. El resultat sortirà a Signals, encara sense data"),
     ("Fitxer portable", "El pots baixar quan hi hagi la beta amb compte. La prova de migració, del servidor a un portàtil i tornada, està ajornada i encara no té data")],
  p=[("Validació de 14 dies", "Del 30/12 al 12/1, a cegues, sobre els projectes de l’Albert"),
     ("Auditoria externa de seguretat", "Es farà quan la beta amb compte sigui oberta. Encara no se n’ha fet cap"),
     ("Model opcional", "Substituïble; només explica, mai decideix. A la beta no n’hi ha cap")],
  try_model="El vam canviar i apagar el 23/12, en una prova de laboratori. El resultat sortirà a Signals, encara sense data.",
  tuyo="A la beta amb compte, l’organisme viurà al servidor de 9xADN i en podrem llegir el registre. Te’l podràs endur en un fitxer quan vulguis: encara ho estem construint, i no obrirem sense això.",
  tuyo2="L’alta amb compte encara no és oberta. Quan obri: comptes amb verificació en dos passos (2FA) i recuperació de la contrasenya des del primer dia."),
"es": dict(
  go="Prueba la beta en el navegador", stl="Beta abierta desde el 23 de diciembre. Con cuenta, todavía no: abrirá cuando esté probada.",
  cal=[("21/12", "Hecho: el primer organismo empieza a trabajar cada día sobre qtorb/9xadn y qtorb/rosmarops-web, solo en lectura."),
       ("23/12", "Hecho: se abre la beta. Funciona en el navegador, con un repositorio público y sin cuenta."),
       ("Ahora", "En marcha: beta con cuenta. Un organismo que trabaja solo cada día, con 50 plazas y solo repositorios públicos.")],
  cal_note="La prueba de migración está aplazada, aún sin fecha. Si una fecha se mueve, lo diremos aquí.",
  cta_h="Beta con cuenta: te aviso cuando abra",
  cta_p="Habrá 50 plazas y solo leerá repositorios públicos de GitHub. Abrirá cuando esté lista y probada. Deja tu correo y te avisaré cuando puedas probarla.",
  status_lead="Preferimos decirlo claro. Desde el 21 de diciembre, el primer organismo trabaja cada día en nuestro servidor y elige qué mira de dos proyectos reales. Hasta el día 22 no había encontrado nada que proponer. Desde el 23, la beta está abierta: puedes probar uno en el navegador, sin cuenta. Ahora viene la beta con cuenta.",
  f_nova=[("Beta abierta, en el navegador", "Desde el 23/12, en 9xadn.com/beta: un repositorio público, sin cuenta. El registro se queda en tu navegador y todavía no trabaja solo cada día")],
  e=[("Beta con cuenta", f"La estamos terminando: 50 plazas, hasta 3 repositorios públicos y un organismo que trabaja solo cada día. No abrirá si falta alguna pieza de seguridad"),
     ("Cuentas con 2FA y app en el móvil", "La app ya está en app.9xadn.com, de momento solo para la cuenta de Albert. Falta el alta abierta"),
     ("Prueba del modelo", "Hecha el 23/12 con dos modelos reales y tres días de laboratorio. El resultado saldrá en Signals, aún sin fecha"),
     ("Archivo portable", "Podrás descargarlo cuando esté la beta con cuenta. La prueba de migración, del servidor a un portátil y vuelta, está aplazada y aún no tiene fecha")],
  p=[("Validación de 14 días", "Del 30/12 al 12/1, a ciegas, sobre los proyectos de Albert"),
     ("Auditoría externa de seguridad", "Se hará cuando la beta con cuenta esté abierta. Todavía no se ha hecho ninguna"),
     ("Modelo opcional", "Sustituible; solo explica, nunca decide. En la beta no hay ninguno")],
  try_model="Lo cambiamos y lo apagamos el 23/12, en una prueba de laboratorio. El resultado saldrá en Signals, aún sin fecha.",
  tuyo="En la beta con cuenta, el organismo vivirá en el servidor de 9xADN y podremos leer su registro. Podrás llevártelo en un archivo cuando quieras: aún lo estamos construyendo, y no abriremos sin eso.",
  tuyo2="El alta con cuenta aún no está abierta. Cuando abra: cuentas con verificación en dos pasos (2FA) y recuperación de la contraseña desde el primer día."),
"en": dict(
  go="Try the beta in your browser", stl="Beta open since 23 December. With an account, not yet: it opens once it’s tested.",
  cal=[("21 Dec", "Done: the first organism starts working every day on qtorb/9xadn and qtorb/rosmarops-web, read-only."),
       ("23 Dec", "Done: the beta opens. It runs in your browser, with one public repository and no account."),
       ("Now", "Under way: beta with an account. An organism that works on its own every day, with 50 places and public repositories only.")],
  cal_note="The migration proof is postponed, with no date yet. If a date moves, we’ll say so here.",
  cta_h="Beta with an account: I’ll tell you when it opens",
  cta_p="There will be 50 places, and it will only read public GitHub repositories. It opens once it’s ready and tested. Leave your email and I’ll tell you when you can try it.",
  status_lead="We’d rather say it plainly. Since 21 December, the first organism has been working every day on our server, choosing what to look at in two real projects. As of the 22nd, it hadn’t found anything to propose. Since the 23rd, the beta has been open: you can try one in your browser, no account needed. The beta with an account comes next.",
  f_nova=[("Open beta, in your browser", "Since 23 Dec, at 9xadn.com/beta: one public repository, no account. The log stays in your browser, and it doesn’t work on its own every day yet")],
  e=[("Beta with an account", f"We’re finishing it: 50 places, up to 3 public repositories and an organism that works on its own every day. It won’t open if any security piece is missing"),
     ("Accounts with 2FA and mobile app", "The app is already at app.9xadn.com, for now only for Albert’s account. Open sign-up is still missing"),
     ("Model proof", "Run on 23 Dec with two real models and three days of lab data. The result will go up on Signals, no date yet"),
     ("Portable file", "You’ll be able to download it once the beta with an account is here. The migration proof, from the server to a laptop and back, is postponed with no date yet")],
  p=[("14-day validation", "30 Dec to 12 Jan, blind, on Albert’s projects"),
     ("External security audit", "To be done once the beta with an account is open. There hasn’t been one yet"),
     ("Optional model", "Swappable; it only explains, never decides. The beta doesn’t have one")],
  try_model="We swapped it and switched it off on 23 Dec, in a lab test. The result will go up on Signals, no date yet.",
  tuyo="In the beta with an account, your organism will live on 9xADN’s server and we will be able to read its log. You’ll be able to take it with you as a file whenever you like: we’re still building that, and we won’t open without it.",
  tuyo2="Sign-up with an account isn’t open yet. When it opens: accounts with two-step verification (2FA) and password recovery from day one."),
}[l]

# ---- FASE «proves»: no anuncia la beta (GTM23) ----
# Parteix d'«abans». La beta continua a 9xadn.com/beta, i per això la privacitat en continua parlant, però cap pàgina hi convida.
def proves(l):
    t = abans(l)
    n = {
"ca": dict(
  go="Avisa’m quan obri", stl="La beta està en proves. Encara no és oberta.",
  home_desc="Autònom, amb el teu permís. Un organisme digital que tria què mira dels teus projectes i t’ensenya què hi ha trobat, amb la prova. Només llegeix i decideix sense cap LLM. En proves.",
  hn="Tu tries quins projectes mira. Ell decideix en què es fixa i t’ensenya què hi ha trobat, amb la prova. Només llegeix i decideix sense cap LLM. Encara l’estem provant.",
  cal=[t["cal"][0], ("23/12", "Fet: canviem i apaguem el model en una prova de laboratori."), ("Ara", "En marxa: provem la beta a fons abans d’obrir-la.")],
  cta_h="Beta: t’aviso quan obri", cta_p="Abans la volem provar bé. Només llegirà repositoris públics de GitHub. Deixa el correu i t’avisaré quan la puguis provar.",
  status_lead="Preferim dir-ho clar. Des del 21 de desembre, el primer organisme treballa cada dia al nostre servidor i tria què mira de dos projectes reals. Fins al dia 22 no hi havia trobat res per proposar. Ara provem la beta, i no l’obrirem fins que funcioni bé.",
  e0=("Beta", "En proves, sense data. Al navegador, amb un repositori públic, i més endavant amb compte i un organisme que treballa sol cada dia. No obrirà si hi falta cap peça de seguretat")),
"es": dict(
  go="Avísame cuando abra", stl="La beta está en pruebas. Todavía no está abierta.",
  home_desc="Autónomo, con tu permiso. Un organismo digital que elige qué mira de tus proyectos y te enseña qué ha encontrado, con la prueba. Solo lee y decide sin ningún LLM. En pruebas.",
  hn="Tú eliges qué proyectos mira. Él decide en qué se fija y te enseña qué ha encontrado, con la prueba. Solo lee y decide sin ningún LLM. Todavía lo estamos probando.",
  cal=[t["cal"][0], ("23/12", "Hecho: cambiamos y apagamos el modelo en una prueba de laboratorio."), ("Ahora", "En marcha: probamos la beta a fondo antes de abrirla.")],
  cta_h="Beta: te aviso cuando abra", cta_p="Antes la queremos probar bien. Solo leerá repositorios públicos de GitHub. Deja tu correo y te avisaré cuando puedas probarla.",
  status_lead="Preferimos decirlo claro. Desde el 21 de diciembre, el primer organismo trabaja cada día en nuestro servidor y elige qué mira de dos proyectos reales. Hasta el día 22 no había encontrado nada que proponer. Ahora probamos la beta, y no la abriremos hasta que funcione bien.",
  e0=("Beta", "En pruebas, sin fecha. En el navegador, con un repositorio público, y más adelante con cuenta y un organismo que trabaja solo cada día. No abrirá si falta alguna pieza de seguridad")),
"en": dict(
  go="Tell me when it opens", stl="The beta is being tested. It isn’t open yet.",
  home_desc="Autonomous, with your permission. A digital organism that chooses what to look at in your projects and shows you what it found, with the evidence. It only reads, and it decides without any LLM. Being tested.",
  hn="You choose which projects it looks at. It decides what to focus on and shows you what it found, with the evidence. It only reads, and it decides without any LLM. We’re still testing it.",
  cal=[t["cal"][0], ("23 Dec", "Done: we swap the model and switch it off in a lab test."), ("Now", "Under way: testing the beta thoroughly before opening it.")],
  cta_h="Beta: I’ll tell you when it opens", cta_p="We want to test it properly first. It will only read public GitHub repositories. Leave your email and I’ll tell you when you can try it.",
  status_lead="We’d rather say it plainly. Since 21 December, the first organism has been working every day on our server, choosing what to look at in two real projects. As of the 22nd, it hadn’t found anything to propose. Now we’re testing the beta, and we won’t open it until it works well.",
  e0=("Beta", "Being tested, no date. In the browser, with one public repository, and later with an account and an organism that works on its own every day. It won’t open if any security piece is missing")),
}[l]
    t["e"] = [n.pop("e0")] + t["e"][1:]
    return {**t, **n, "f_nova": []}

# ---- FASE «oberta» (la portada és la MARCA52, de la PR 166) ----
def oberta(l, plenes):
    d = dia(l, curt=True)
    t = {
"ca": dict(
  badge="Beta oberta", go="Prova la beta",
  cta_h="Et guardo l’avís per quan hi hagi plaça", cta_p="La beta té 50 places. Si ara és plena, deixa el correu i t’avisaré quan n’hi torni a haver.",
  status_lead=f"Preferim dir-ho clar. La beta amb compte és oberta des del {d}, amb 50 places i només per a repositoris públics de GitHub. El teu organisme viu al nostre servidor i el podem llegir. Encara no ha passat cap auditoria externa. És una beta: pot fallar.",
  f_nova=[("Beta amb compte", f"Oberta des del {d}: 50 places, fins a 3 repositoris públics i un organisme que els mira cada dia"),
          ("Comptes amb 2FA i app al mòbil", "A app.9xadn.com. Una part de l’app encara és només en català"),
          ("Baixar-te’l i esborrar-lo", "Des de l’app: un fitxer xifrat, i l’esborrat del compte i de l’organisme alhora"),
          ("Beta al navegador", "A 9xadn.com/beta: un repositori públic, sense compte. El registre es queda al teu navegador")],
  e=[("Obrir el fitxer que baixes", "Encara no hi ha cap pàgina per fer-ho: de moment només el pots desar"),
     ("Fitxer portable, d’una màquina a una altra", "La prova de migració està ajornada i encara no té data")],
  p=[("Auditoria externa de seguretat", "Es farà amb la beta oberta. Encara no se n’ha fet cap"),
     ("Repositoris privats", "Després de la beta de repositoris públics"),
     ("Validació de 14 dies", "Del 30/12 al 12/1, a cegues, sobre els projectes de l’Albert"),
     ("Model opcional", "Substituïble; només explica, mai decideix. A la beta no n’hi ha cap")],
  try_model="El vam canviar i apagar el 23/12, en una prova de laboratori de tres dies. És a Signals.",
  try_file="Te’l pots baixar. Encara no hem provat de fer-lo continuar en una altra màquina.",
  tuyo="A la beta amb compte, l’organisme viu al servidor de 9xADN i en podem llegir el registre. Te’l pots baixar en un fitxer xifrat i esborrar-lo quan vulguis.",
  tuyo2="Comptes amb verificació en dos passos (2FA) i recuperació de la contrasenya."),
"es": dict(
  badge="Beta abierta", go="Prueba la beta",
  cta_h="Te aviso cuando haya plaza", cta_p="La beta tiene 50 plazas. Si ahora está llena, deja tu correo y te avisaré cuando vuelva a haber.",
  status_lead=f"Preferimos decirlo claro. La beta con cuenta está abierta desde el {d}, con 50 plazas y solo para repositorios públicos de GitHub. Tu organismo vive en nuestro servidor y podemos leerlo. Todavía no ha pasado ninguna auditoría externa. Es una beta: puede fallar.",
  f_nova=[("Beta con cuenta", f"Abierta desde el {d}: 50 plazas, hasta 3 repositorios públicos y un organismo que los mira cada día"),
          ("Cuentas con 2FA y app en el móvil", "En app.9xadn.com. Una parte de la app aún está solo en catalán"),
          ("Descargarlo y borrarlo", "Desde la app: un archivo cifrado, y el borrado de la cuenta y del organismo a la vez"),
          ("Beta en el navegador", "En 9xadn.com/beta: un repositorio público, sin cuenta. El registro se queda en tu navegador")],
  e=[("Abrir el archivo que descargas", "Todavía no hay ninguna página para hacerlo: de momento solo puedes guardarlo"),
     ("Archivo portable, de una máquina a otra", "La prueba de migración está aplazada y aún no tiene fecha")],
  p=[("Auditoría externa de seguridad", "Se hará con la beta abierta. Todavía no se ha hecho ninguna"),
     ("Repositorios privados", "Después de la beta de repositorios públicos"),
     ("Validación de 14 días", "Del 30/12 al 12/1, a ciegas, sobre los proyectos de Albert"),
     ("Modelo opcional", "Sustituible; solo explica, nunca decide. En la beta no hay ninguno")],
  try_model="Lo cambiamos y lo apagamos el 23/12, en una prueba de laboratorio de tres días. Está en Signals.",
  try_file="Puedes descargarlo. Todavía no hemos probado a hacerlo continuar en otra máquina.",
  tuyo="En la beta con cuenta, el organismo vive en el servidor de 9xADN y podemos leer su registro. Puedes descargarlo en un archivo cifrado y borrarlo cuando quieras.",
  tuyo2="Cuentas con verificación en dos pasos (2FA) y recuperación de la contraseña."),
"en": dict(
  badge="Open beta", go="Try the beta",
  cta_h="I’ll tell you when there’s a place", cta_p="The beta has 50 places. If it’s full right now, leave your email and I’ll tell you when there’s room again.",
  status_lead=f"We’d rather say it plainly. The beta with an account has been open since {d}, with 50 places and for public GitHub repositories only. Your organism lives on our server and we can read it. There hasn’t been an external audit yet. It’s a beta: it can fail.",
  f_nova=[("Beta with an account", f"Open since {d}: 50 places, up to 3 public repositories and an organism that looks at them every day"),
          ("Accounts with 2FA and mobile app", "At app.9xadn.com. Part of the app is still only in Catalan"),
          ("Download it and delete it", "From the app: an encrypted file, and deletion of the account and the organism together"),
          ("Beta in your browser", "At 9xadn.com/beta: one public repository, no account. The log stays in your browser")],
  e=[("Opening the file you download", "There’s no page for it yet: for now you can only keep it"),
     ("Portable file, from one machine to another", "The migration proof is postponed, with no date yet")],
  p=[("External security audit", "To be done while the beta is open. There hasn’t been one yet"),
     ("Private repositories", "After the public-repository beta"),
     ("14-day validation", "30 Dec to 12 Jan, blind, on Albert’s projects"),
     ("Optional model", "Swappable; it only explains, never decides. The beta has none")],
  try_model="We swapped it and switched it off on 23 Dec, in a three-day lab test. It’s on Signals.",
  try_file="You can download it. We haven’t yet tried to make it carry on on another machine.",
  tuyo="In the beta with an account, your organism lives on 9xADN’s server and we can read its log. You can download it as an encrypted file and delete it whenever you like.",
  tuyo2="Accounts with two-step verification (2FA) and password recovery."),
}[l]
    return t

# Llista d'espera després d'obrir: avisa de places, no del llançament. Canvia textos de la GTM10: falta l'OK de l'Albert.
LLISTA = {
"ca": (dict(f_b="Avisa’m quan hi hagi plaça", f_n="", f_priv=("enviar-te l'avís i, si ho tries, les novetats", "avisar-te quan hi hagi plaça a la beta")), [
   ("t’avisaré quan puguis provar un Xen. Si ho has demanat, també rebràs novetats de 9xADN fins al llançament, com a màxim un cop al mes.", "t’avisaré quan hi hagi plaça a la beta."),
   ("faig servir el correu, l’idioma del formulari i la teva tria per enviar-te els missatges que has demanat", "faig servir el correu i l’idioma del formulari per enviar-te l’avís"),
   ("quan envio l’avís de llançament", "quan t’aviso que hi ha plaça a la beta"),
   (" Per mantenir l’avís i deixar de rebre novetats, tria «Desactiva les novetats» als correus.", "")]),
"es": (dict(f_b="Avísame cuando haya plaza", f_n="", f_priv=("enviarte el aviso y, si lo eliges, las novedades", "avisarte cuando haya plaza en la beta")), [
   ("te avisaré cuando puedas probar un Xen. Si lo has pedido, también recibirás novedades de 9xADN hasta el lanzamiento, como máximo una vez al mes.", "te avisaré cuando haya plaza en la beta."),
   ("uso el correo, el idioma del formulario y tu elección para enviarte los mensajes que has solicitado", "uso el correo y el idioma del formulario para enviarte el aviso"),
   ("cuando envío el aviso de lanzamiento", "cuando te aviso de que hay plaza en la beta"),
   (" Para conservar el aviso y dejar de recibir novedades, elige «Desactivar novedades» en los correos.", "")]),
"en": (dict(f_b="Tell me when there’s a place", f_n="", f_priv=("send you the launch notice and any updates you've opted into", "tell you when there's a place in the beta")), [
   ("I’ll let you know when you can try a Xen. If you’ve asked for updates, you’ll also hear from me at most once a month until launch.", "I’ll let you know when there’s a place in the beta."),
   ("I use your email address, the language of the form and your preferences to send the messages you requested", "I use your email address and the language of the form to send you the notice"),
   ("when I send the launch notice", "when I tell you there’s a place in the beta"),
   (" To keep the launch notice, select “Stop updates” in my emails.", "")]),
}

LLMS = {
"proves": lambda: f"""What is real today, 23 Dec 2026 (see the status page, the source of truth, dated): a core that decides with explainable, versioned rules and no AI model, a replayable activity log, and the first organism running every day since 21 Dec on our EU server, read-only. The app at app.9xadn.com is only for the founder's account. Dated plan (planned, not done): a beta, being tested and not open yet, no date; 30 Dec to 12 Jan, a 14-day blind validation. No date: the result of the model proof on Signals. Postponed, no date: the migration proof. No external security audit yet.""",
"abans": lambda: f"""What is real today, 23 Dec 2026 (see the status page, the source of truth, dated): a core that decides with explainable, versioned rules and no AI model, a replayable activity log, the first organism running every day since 21 Dec on our EU server, read-only, and an open beta in the browser since 23 Dec at https://9xadn.com/beta/ (one public GitHub repository, no account; the log stays in the visitor's browser and it does not work on its own every day). The app at app.9xadn.com is only for the founder's account. Dated plan (planned, not done): the beta with an account, in progress and not open yet, no date (50 places, up to 3 public GitHub repositories, the organism lives on our server and we can read it); 30 Dec to 12 Jan, a 14-day blind validation. No date: the result of the model proof on Signals. Postponed, no date: the migration proof. No external security audit yet.""",
"oberta": lambda: f"""What is real today (see the status page, the source of truth, dated): the beta with an account is open since {dia("en")} 2026 at https://app.9xadn.com/beta (50 places, up to 3 public GitHub repositories, read-only, no external AI model). The organism lives on our EU server and we can read it. You can download it as an encrypted file and delete it; there is no page to open that file yet. A browser beta without an account is at https://9xadn.com/beta/. Not proven: moving an organism to another machine and carrying on. No external security audit yet.""",
}
LLMS_ESTAT = {"proves": "Being tested, not open yet: waiting list.", "abans": "Beta in the browser, no account. Beta with an account not open yet: waiting list.", "oberta": "Open beta with an account, 50 places, public GitHub repositories only."}

def aplica(C, FORM, PRIV, OB, fase, plenes=False):
    for l in ("ca", "es", "en"):
        if fase == "oberta":
            f, canvis = LLISTA[l]
            FORM[l].update({k: v for k, v in f.items() if k != "f_priv"}, f_priv=_canvia(FORM[l]["f_priv"], [f["f_priv"]]))
            PRIV[l] = PRIV[l][:3] + (_canvia(PRIV[l][3], canvis),)
        FORM[l], PRIV[l], C[l] = organisme(FORM[l], l), organisme(PRIV[l], l), organisme(C[l], l)
        t = {**COMU[l], **(oberta(l, plenes) if fase == "oberta" else proves(l) if fase == "proves" else abans(l))}
        c = C[l]
        fet, constr, prev = c["cols"]
        c["cols"] = [(fet[0], fet[1], t.pop("f_nova") + fet[2]), (constr[0], constr[1], t.pop("e")), (prev[0], prev[1], t.pop("p"))]
        for no in (" Encara no va al mòbil", " Aún no va en el móvil", " Not on mobile yet"): c["cols"] = _dins(c["cols"], no, "")  # ja hi ha app.9xadn.com
        rt = list(c["real_try"]); rt[1] = (rt[1][0], t.pop("try_model"))
        if "try_file" in t: rt[2] = (rt[2][0], t.pop("try_file"))
        c["real_try"] = rt
        ts = [list(x) for x in c["ts"]]; ts[3][1], ts[3][2] = t.pop("tuyo"), t.pop("tuyo2")
        c["ts"] = [tuple(x) for x in ts]
        a, b = PILOT[l]; c["layers"] = _dins(c["layers"], a, b)
        c.update(t)
    for nom in ("Q", "LOG", "EV", "KIND", "SOLID", "CHANGE", "DEC", "T"):
        if hasattr(OB, nom): setattr(OB, nom, organisme(getattr(OB, nom), "en"))

def alta(l): return f"https://app.9xadn.com/beta?l={l}"

PLE = {"ca": "Ara mateix no queden places.", "es": "Ahora mismo no quedan plazas.", "en": "There are no places left right now."}
_G = {"ca": "Quan hi hagi plaça a la beta, t’avisaré.", "es": "Cuando haya plaza en la beta, te avisaré.", "en": "I’ll let you know when there’s a place in the beta."}
def gracies(t, l, fase):
    """Pàgina de gràcies: el lead diu què s'ha demanat de debò en cada fase."""
    t = list(organisme(t, l))
    if fase == "oberta": t[4] = t[4].split(". ")[0] + ". " + _G[l]
    return t
