"""Genera el lloc públic de 9xadn.com amb el disseny de Marca.

Us:  python3 docs/gtm/02_web/generar.py docs/gtm/02_web/site

Disseny: sistema de marca (docs/brand, lliurament 04), wireframes de les pàgines
públiques (lliurament 05) i les pàgines dissenyades «Què és 9xadn» i «Com funciona
un Xen per dins». Tot el contingut és HTML estàtic: es llegeix sense JavaScript.
L'únic JS és propi (enviar el formulari sense sortir de la pàgina i, a l'arrel,
triar l'idioma). Font Inter Tight allotjada al mateix domini. Cap galeta.

Formulari de la llista d'espera (GTM9/GTM10): cal definir les tres adreces de
MailerLite (ML_ACTION_CA, ML_ACTION_ES, ML_ACTION_EN). Textos aprovats a
textos_llista.py; textos de les pàgines a textos_web.py.

Fases de la beta amb compte (textos_beta.py, ../13_obertura_28-12.md):
  FASE=abans   (per defecte) l'alta encara no és oberta.
  FASE=proves  no anuncia la beta (GTM23).
  FASE=oberta  l'alta és oberta. Demana la portada (PR 166) i la política (PR 149) al repo, el grup
               nou de MailerLite (ML_GRUP_PLACES) i, si la prova 1 ja és a Signals, PROVA1=1.
               PLENES=1 quan s'omplin les 50 places. ESBORRANY=1, només per mirar-la en local.
  POLITICA=1   en qualsevol fase: hi afegeix la política de la beta amb compte (…/privacitat/beta/) i
               l'enllaç des de la privacitat general. Res no diu que l'alta sigui oberta. Serveix per
               tenir-la publicada abans de signar l'avaluació d'impacte (doc 35 §4) i d'obrir.
"""
import html, json, math, os, re, shutil, sys
from html.parser import HTMLParser

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from textos_web import C
from textos_llista import FORM, PRIV
import signals as OB
import textos_beta as TB

OUT = sys.argv[1]
ML = {l: os.environ.get("ML_ACTION_" + l.upper(), "").strip() for l in ("ca", "es", "en")}
if not all(ML.values()):
    sys.exit("Falten ML_ACTION_CA, ML_ACTION_ES o ML_ACTION_EN")
G_AVIS, G_NOVETATS = "207375708761097556", "207382516270630396"
FASE = os.environ.get("FASE", "abans")
PLENES, PROVA1, ESBORRANY, POLITICA = (os.environ.get(k) == "1" for k in ("PLENES", "PROVA1", "ESBORRANY", "POLITICA"))
if FASE not in ("abans", "proves", "oberta"): sys.exit("FASE ha de ser «abans», «proves» o «oberta»")
if FASE == "oberta":
    G_AVIS = os.environ.get("ML_GRUP_PLACES", "").strip()
    if not G_AVIS and not ESBORRANY: sys.exit("Falta ML_GRUP_PLACES: després d'obrir, la llista vella s'acaba i cal un grup nou")
POLITICA = POLITICA or FASE == "oberta"  # oberta, sempre
TB.aplica(C, FORM, PRIV, OB, FASE, PLENES)
BASE = "https://9xadn.com"
DATE = "2026-12-20"
# Data de la darrera revisió de cada pàgina; les que no hi són (privacitat, gràcies) porten DATE.
if FASE == "oberta" and not re.fullmatch(r"\d{4}-\d\d-\d\d", TB.OBERTURA): sys.exit("Falta OBERTURA=AAAA-MM-DD, el dia que s'obre l'alta")
_D = TB.OBERTURA if FASE == "oberta" else TB.REVISAT
PAGE_DATE = {k: _D for k in ("home", "how", "status", "privacy", "thanks", "beta_priv")}
def pdate(p): return OB.UPDATED if p == "obs" else PAGE_DATE.get(p, DATE)
LANGS = ["ca", "es", "en"]
BETA = "/beta/"
SLUG = {"home": {"ca": "", "es": "", "en": ""},
        "how": {"ca": "com-funciona/", "es": "como-funciona/", "en": "how-it-works/"},
        "status": {"ca": "estat/", "es": "estado/", "en": "status/"},
        "privacy": {"ca": "privacitat/", "es": "privacidad/", "en": "privacy/"},
        "beta_priv": {"ca": "privacitat/beta/", "es": "privacidad/beta/", "en": "privacy/beta/"},
        "thanks": {"ca": "gracies/", "es": "gracias/", "en": "thanks/"},
        "obs": {l: OB.T[l]["slug"] for l in ("ca", "es", "en")}}
PH = {"ca": "nom@exemple.com", "es": "nombre@ejemplo.com", "en": "name@example.com"}
OGLOC = {"ca": "ca_ES", "es": "es_ES", "en": "en_GB"}
def url(p, l): return f"{BASE}/{l}/{SLUG[p][l]}"
def path(p, l): return f"/{l}/{SLUG[p][l]}"
# x-default: l'arrel (selector d'idioma) per a la portada; l'anglès per a la resta.
def xdef(p): return BASE + "/" if p == "home" else url(p, "en")
E = html.escape
TERM = {"ca": "vida artificial personal", "es": "vida artificial personal", "en": "personal artificial life"}

FOUNDER = {"@type": "Person", "@id": BASE + "/#albert", "name": "Albert Garcia Pujadas", "url": "https://www.qtorb.com/",
           "sameAs": ["https://www.qtorb.com/", "https://x.com/qtorb", "https://www.linkedin.com/in/albertgpujadas/"]}
ORG = {"@type": "Organization", "@id": BASE + "/#org", "name": "9xADN", "url": BASE + "/", "logo": BASE + "/icon-512.png",
       "email": "hola@9xadn.com", "founder": {"@id": BASE + "/#albert"}}
SITE = {"@type": "WebSite", "@id": BASE + "/#site", "url": BASE + "/", "name": "9xADN", "publisher": {"@id": BASE + "/#org"}, "inLanguage": LANGS}
ALIFE = {"@type": "Thing", "name": "Artificial life", "sameAs": "https://en.wikipedia.org/wiki/Artificial_life"}

ARROW = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6"/></svg>'
MONO = '<span class="m" aria-hidden="true">9<i>x</i></span>'

CSS = r"""@font-face{font-family:"Inter Tight";font-style:normal;font-weight:100 900;font-display:swap;src:url(/fonts/inter-tight.woff2) format("woff2")}
:root{color-scheme:light dark;--tq:#00a39a;--bg:light-dark(#fff,#0f1112);--ink:light-dark(#0b0b0b,#f1f2f3);--soft:light-dark(#5d6168,#a5a9b0);--fog:light-dark(#eef0f2,#1b1e21);--water:light-dark(#d3f1ee,#0e3330);--hero:light-dark(#00a39a,#073a36);--heroink:light-dark(#0b0b0b,#f1f2f3);--line:light-dark(#0b0b0b,#4fd8cf);--ghost:light-dark(rgba(11,11,11,.3),rgba(241,242,243,.28));--x:light-dark(#fff,#4fd8cf);--amb:light-dark(#8a5a00,#ffb21e)}
*{box-sizing:border-box;min-width:0}html,body{margin:0}html{scroll-padding-top:16px;-webkit-text-size-adjust:100%}
body{background:var(--bg);color:var(--ink);font:17px/1.55 "Inter Tight",system-ui,-apple-system,"Segoe UI",sans-serif;overflow-x:clip;font-feature-settings:"ss01"}
a{color:inherit;text-decoration-thickness:1.5px;text-underline-offset:3px}
a:focus-visible,button:focus-visible,input:focus-visible{outline:3px solid var(--ink);outline-offset:3px}
.band{padding-block:clamp(48px,7vw,104px);padding-left:max(5vw,18px,env(safe-area-inset-left,0px));padding-right:max(5vw,18px,env(safe-area-inset-right,0px))}
.wrap{max-width:1180px;margin:0 auto}
h1,h2,h3{font-weight:700;line-height:1.04;margin:0;text-wrap:balance}
h1{font-size:clamp(42px,7vw,76px);letter-spacing:-.04em}
h2{font-size:clamp(32px,4.6vw,52px);letter-spacing:-.032em}
h3{font-size:21px;letter-spacing:-.015em;line-height:1.15}
p{margin:0}
code{font:600 .88em ui-monospace,SFMono-Regular,Menlo,monospace;overflow-wrap:anywhere}
.lead{font-size:clamp(19px,2.1vw,22px);max-width:30em;line-height:1.45}
.sub{color:var(--soft);margin-top:16px;max-width:40em}
.m{font-weight:700;letter-spacing:-.06em;line-height:.8}.m i{font-style:normal;color:var(--x)}
.skip{position:absolute;left:-999px;top:8px;background:var(--ink);color:var(--bg);padding:10px 16px;border-radius:999px;z-index:9}.skip:focus{left:12px}
.vh{position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0);white-space:nowrap}
/* capçalera */
.hero{background:var(--hero);color:var(--heroink)}
.top{display:flex;align-items:center;flex-wrap:wrap;gap:8px 20px;margin-bottom:clamp(36px,6vw,72px)}
.brand{display:inline-flex;align-items:center;gap:10px;font-weight:700;font-size:20px;letter-spacing:-.02em;text-decoration:none;min-height:44px}
.brand .m{font-size:36px}
.badge{font-size:13px;font-weight:600;padding:4px 10px;border-radius:999px;border:1.5px solid currentColor;opacity:.85}
.menu{display:flex;align-items:center;flex-wrap:wrap;gap:2px 4px;margin-left:auto;font-size:15px;font-weight:500}
.menu a{text-decoration:none;min-height:44px;display:inline-flex;align-items:center;padding:0 10px;border-radius:999px}
.menu a:hover,.menu a[aria-current]{background:rgba(11,11,11,.1)}
.menu .pill{background:#0b0b0b;color:#fff;font-weight:700;padding:0 16px;margin-left:6px}.menu .pill:hover{background:#0b0b0b;opacity:.9}
.menu .lg{font-size:13px;font-weight:700;letter-spacing:.04em;padding:0 8px;opacity:.85}
@media(max-width:700px){.badge{display:none}.menu{margin-left:0;width:100%;justify-content:flex-start}.menu .sp{flex:1}.top{margin-bottom:32px}}
@media(max-width:420px){.menu .pill{display:none}}
.hgrid{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:clamp(32px,5vw,72px);align-items:center}
.hgrid .lead{margin-top:24px}
@media(max-width:860px){.hgrid{grid-template-columns:minmax(0,1fr)}}
.go{display:inline-flex;align-items:center;gap:10px;min-height:54px;padding:0 28px;border-radius:999px;background:#0b0b0b;color:#fff;font:700 18px/1 "Inter Tight",system-ui,sans-serif;text-decoration:none;margin-top:32px;border:0;cursor:pointer;transition:transform .15s}
.go:hover{transform:translateY(-1px)}
.go svg{width:20px;height:20px;stroke:currentColor;fill:none;stroke-width:2.4;stroke-linecap:round;stroke-linejoin:round}
.hero .go:focus-visible,.cta .go:focus-visible{outline-color:#fff}
/* ADN */
.gen{display:grid;gap:12px;margin:0;padding:0;list-style:none}
.gen li{display:grid;grid-template-columns:8.6em minmax(0,1fr) 2.2em;gap:4px 12px;align-items:center}
.gen b{font-size:16px;letter-spacing:-.01em}
.gen .t{height:12px;border-radius:6px;background:light-dark(rgba(11,11,11,.14),rgba(241,242,243,.14));overflow:hidden}
.gen .t i{display:block;height:100%;border-radius:6px;background:var(--heroink);transform-origin:left;animation:g 1.2s cubic-bezier(.2,.7,.2,1) both}
.gen li:first-child .t i{background:var(--x)}
.gen .v{font-size:14px;font-weight:600;text-align:end;font-variant-numeric:tabular-nums}
.gen small{grid-column:1/-1;margin-top:-6px;font-size:14px;opacity:.8}
.gnote{font-size:13px;opacity:.75;margin-top:14px}
.defn{font-size:15px;line-height:1.5;max-width:36em;margin:14px 0 4px;opacity:.85}
.langs{display:flex;flex-wrap:wrap;gap:12px;margin-top:28px}.langs p{flex:1 1 16em;font-size:15px;line-height:1.5}.langs .go{margin-bottom:14px}
@keyframes g{from{transform:scaleX(0)}}
@media(max-width:420px){.gen li{grid-template-columns:7.4em minmax(0,1fr) 2em}.gen b{font-size:15px}}
/* xat vs Xen */
.vs{background:#0b0b0b;color:#f1f2f3}.vs h2{margin-bottom:36px;max-width:16em}
.vrow{display:grid;grid-template-columns:minmax(0,1fr) 40px minmax(0,1.25fr);gap:12px;align-items:center;padding:20px 0;border-top:1px solid #2c3034}
.vrow>span:first-child{color:#a5a9b0;text-decoration:line-through;text-decoration-color:#5d6168}
.vrow>b{font-size:clamp(20px,2.3vw,28px);letter-spacing:-.02em;line-height:1.15}
.vrow>b small{display:block;font-weight:400;font-size:15px;color:#a5a9b0;letter-spacing:0;margin-top:6px;line-height:1.45}
.vrow svg{width:28px;height:28px;stroke:#4fd8cf;fill:none;stroke-width:2.4;stroke-linecap:round;stroke-linejoin:round}
.vhead{border-top:0;padding:0 0 10px;font-size:14px;font-weight:600}.vhead span:first-child{text-decoration:none}.vhead span:last-child{color:#4fd8cf}
@media(max-width:600px){.vrow{grid-template-columns:minmax(0,1fr);gap:6px}.vrow svg,.vhead{display:none}}
/* explorar */
.how{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,.9fr);gap:clamp(32px,5vw,72px);align-items:center}
.panel{background:var(--hero);color:var(--heroink);border-radius:28px;padding:14px 18px;margin-top:30px}
.svgp{width:100%;max-width:520px;height:auto;display:block;margin:0 auto;overflow:visible}
.svgp text{font-family:"Inter Tight",system-ui,sans-serif;font-weight:500;font-size:15px;fill:var(--heroink)}
.svgp .big{font-weight:700;font-size:19px}.svgp .lab{font-size:13px;opacity:.75}
.draw{stroke-dasharray:1;animation:dr 2.6s ease-in-out .4s both}
@keyframes dr{from{stroke-dashoffset:1}to{stroke-dashoffset:0}}
.phone{width:min(330px,100%);margin:0 auto;border-radius:44px;background:#0b0b0b;padding:12px;box-shadow:0 40px 80px -36px rgba(0,0,0,.55)}
.scr{border-radius:34px;background:#fff;color:#0b0b0b;overflow:hidden;display:flex;flex-direction:column;padding:22px 18px;min-height:560px}
.bar{display:flex;align-items:center;gap:8px;font-size:13px;font-weight:500;color:#5d6168}.bar .m{font-size:20px;color:#0b0b0b}.bar .m i{color:#00a39a}
.card{margin-top:16px;border-radius:22px;background:#d3f1ee;padding:18px;flex:1;display:flex;flex-direction:column}
.card .k{font-size:13px;font-weight:600;color:#2c3034}
.card h3{font-size:27px;margin-top:8px;letter-spacing:-.025em}
.card .why{font-size:15px;margin-top:10px;line-height:1.4}
.trail{margin:16px 0 0;padding:0;list-style:none;font-size:13px;font-weight:500}
.trail li{position:relative;padding:3px 0 3px 18px}
.trail li::before{content:"";position:absolute;left:3px;top:9px;width:8px;height:8px;border-radius:50%;background:#0b0b0b}
.trail li:not(:last-child)::after{content:"";position:absolute;left:6px;top:17px;width:2px;height:calc(100% - 8px);background:#0b0b0b}
.trail li:last-child::before{background:#00a39a;width:12px;height:12px;left:1px;top:7px}
.src{margin-top:auto;padding-top:18px;font-size:13px;color:#2c3034}
.btns{display:flex;gap:8px;margin-top:14px}
.btns span{flex:1;text-align:center;font-size:14px;font-weight:700;padding:11px 0;border-radius:999px;background:#fff}.btns span:first-child{background:#0b0b0b;color:#fff}
.note{font-size:13px;color:var(--soft);text-align:center;margin-top:14px}
@media(max-width:860px){.how{grid-template-columns:minmax(0,1fr)}}
/* packs */
.packs{background:var(--water)}
.pk{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:16px;margin-top:36px}
.pk>div{border-radius:22px;padding:22px;background:var(--bg);border:2px dashed var(--soft);display:flex;flex-direction:column;gap:8px;min-height:210px}
.pk.two-up{grid-template-columns:minmax(0,1.3fr) minmax(0,1fr)}
.pk>div.on h3{font-size:30px}.pk>div.on p{font-size:17px}
.pk .later ul{list-style:none;margin:6px 0 0;padding:0;display:grid;gap:14px}
.pk .later li{display:grid;grid-template-columns:24px minmax(0,1fr);gap:10px;font-size:14.5px;color:var(--soft)}.pk .later li b{color:var(--ink);font-weight:600}
.pk .later svg{width:22px;height:22px}
@media(max-width:700px){.pk.two-up{grid-template-columns:minmax(0,1fr)}}
.pk>div.on{background:var(--hero);color:var(--heroink);border:2px solid transparent}
.pk em{font-style:normal;font-size:13px;font-weight:600;opacity:.8}
.pk h3{font-size:22px}.pk p{font-size:15px;margin-top:auto}
.pk svg{width:30px;height:30px;stroke:currentColor;fill:none;stroke-width:2;stroke-linecap:round;stroke-linejoin:round}
@media(max-width:900px){.pk{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(max-width:480px){.pk{grid-template-columns:minmax(0,1fr)}.pk>div{min-height:0}}
/* dos Xens */
.fog{background:var(--fog)}
.div{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.2fr);gap:clamp(32px,5vw,72px);align-items:center}
.div .lead{margin-top:20px;color:var(--soft)}
.svgt{width:100%;height:auto;display:block;overflow:visible}
.svgt text{font-family:"Inter Tight",system-ui,sans-serif;font-weight:500;font-size:15px;fill:var(--ink)}.svgt .t{font-weight:700;font-size:17px}
@media(max-width:860px){.div{grid-template-columns:minmax(0,1fr)}}
/* real */
.real{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:clamp(24px,4vw,56px);margin-top:40px}
.real h3{font-size:24px;padding-bottom:14px;border-bottom:2px solid var(--ink)}
.real ul{list-style:none;margin:0;padding:0}
.real li{display:grid;grid-template-columns:28px minmax(0,1fr);gap:12px;padding:15px 0;border-bottom:1px solid var(--fog);font-size:17px;font-weight:600}
.real li span{width:22px;height:22px;border-radius:50%;margin-top:2px}
.real .ok span{background:var(--tq)}.real .try span{border:2.5px dashed var(--soft)}
.real li small{display:block;color:var(--soft);font-size:15px;font-weight:400}
@media(max-width:720px){.real{grid-template-columns:minmax(0,1fr)}}
.more{display:inline-flex;align-items:center;gap:8px;margin-top:32px;font-weight:700;min-height:44px}
.more svg{width:18px;height:18px;stroke:currentColor;fill:none;stroke-width:2.4;stroke-linecap:round;stroke-linejoin:round}
/* control */
.trust{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:clamp(18px,3vw,36px);margin-top:40px}
.trust>div{border-top:2px solid var(--ink);padding-top:18px}
.trust p{color:var(--soft);margin-top:6px;font-size:16px}
.ic{width:52px;height:52px;border-radius:16px;background:var(--water);display:grid;place-items:center;margin-bottom:16px}
.ic svg{width:28px;height:28px;stroke:var(--ink);fill:none;stroke-width:2;stroke-linecap:round;stroke-linejoin:round}
@media(max-width:900px){.trust{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(max-width:520px){.trust{grid-template-columns:minmax(0,1fr)}}
/* crida i formulari */
.cta{background:var(--hero);color:var(--heroink)}
.cgrid{display:grid;grid-template-columns:auto minmax(0,1fr);gap:clamp(24px,5vw,80px);align-items:center}
.cgrid>.m{font-size:clamp(120px,19vw,240px)}
.cta .lead{margin-top:18px}
@media(max-width:700px){.cgrid{grid-template-columns:minmax(0,1fr)}.cgrid>.m{font-size:110px}}
.fm{margin-top:28px;max-width:34em}
.fm label.e{display:block;font-weight:700;font-size:15px;margin-bottom:8px}
.row{display:flex;flex-wrap:wrap;gap:10px}
.row input{flex:1 1 15rem;min-height:54px;font:inherit;font-size:18px;padding:0 20px;border:2px solid #0b0b0b;border-radius:999px;background:#fff;color:#0b0b0b}
.row .go{margin-top:0;flex:none}
@media(max-width:360px){.row .go{padding:0 18px;font-size:16px}}
.chk{display:flex;gap:12px;align-items:flex-start;margin-top:16px;font-size:16px;cursor:pointer}
.chk input{width:22px;height:22px;margin:2px 0 0;flex:none;accent-color:#0b0b0b}
.fine{font-size:14px;margin-top:14px;opacity:.85;line-height:1.5}
.st{margin-top:18px;font-weight:700;font-size:18px;line-height:1.45}
.st:empty{display:none}
.st.ok{background:#0b0b0b;color:#fff;border-radius:20px;padding:18px 20px}
/* peu */
.foot{background:#0b0b0b;color:#a5a9b0;font-size:15px}
.foot .wrap{display:grid;grid-template-columns:minmax(0,1.3fr) repeat(2,minmax(0,1fr));gap:28px}
.foot .m{font-size:40px;color:#f1f2f3}.foot .m i{color:#4fd8cf}
.foot p{margin-top:12px;max-width:28em}
.foot ul{list-style:none;margin:0;padding:0}
.foot li a{display:inline-flex;min-height:40px;align-items:center;color:#f1f2f3;text-decoration:none}
.foot li a:hover{text-decoration:underline}
.foot a:focus-visible{outline-color:#4fd8cf}
@media(max-width:700px){.foot .wrap{grid-template-columns:minmax(0,1fr) minmax(0,1fr)}.foot .wrap>div:first-child{grid-column:1/-1}}
/* com funciona */
.key{display:flex;flex-wrap:wrap;gap:10px 18px;margin-top:28px;font-size:15px;font-weight:600}
.key span{display:inline-flex;align-items:center;gap:8px}.key i{display:inline-block;width:28px;height:16px;border-radius:8px}
.k1{background:#0b0b0b}.k2{border:2px dashed currentColor}.k3{border:2px dotted currentColor;opacity:.7}
figure{margin:0}figcaption{font-size:14px;margin-top:12px;opacity:.85;max-width:36em;margin-inline:auto}
#hex{width:100%;height:auto;display:block;max-width:540px;margin:0 auto;color:var(--heroink);overflow:visible}
#hex text{font-family:"Inter Tight",system-ui,sans-serif;fill:currentColor}
#hex .ring{fill:rgba(255,255,255,.2);stroke:currentColor;stroke-width:2}#hex .core{fill:#0b0b0b;stroke:#0b0b0b}
#hex .ct{fill:#fff;font-weight:700;font-size:24px}#hex .cs{fill:#4fd8cf;font-size:13.5px;font-weight:500}
#hex .rl{font-size:14px;font-weight:700}#hex .ln{stroke:currentColor;stroke-width:2}#hex .ln.d{stroke-dasharray:5 5}
#hex .pf{fill:#0b0b0b}#hex .pf+text,#hex .pf+text+text{fill:#fff}
#hex .pd{fill:none;stroke:currentColor;stroke-width:2;stroke-dasharray:6 5}#hex .pp{fill:none;stroke:currentColor;stroke-width:2;stroke-dasharray:2 5;stroke-linecap:round}
#hex .nt{font-weight:700;font-size:16.5px}#hex .ns{font-size:13.5px;font-weight:500}
.nav{position:sticky;top:0;z-index:5;background:var(--bg);border-bottom:1px solid var(--fog);display:flex;gap:6px;overflow-x:auto;padding:10px max(5vw,18px);font-size:15px;font-weight:600}
.nav a{flex:none;text-decoration:none;padding:0 16px;border-radius:999px;background:var(--fog);min-height:44px;display:inline-flex;align-items:center}
html:has(.nav){scroll-padding-top:80px}
.cyc{display:grid;grid-template-columns:minmax(0,.8fr) minmax(0,1.2fr);gap:clamp(32px,5vw,80px);align-items:start;margin-top:8px}
@media(max-width:860px){.cyc{grid-template-columns:minmax(0,1fr)}}
.flow{list-style:none;margin:0;padding:0;counter-reset:s}
.flow li{display:grid;grid-template-columns:48px minmax(0,1fr);gap:16px;position:relative;padding-bottom:26px}
.flow li::before{counter-increment:s;content:counter(s);width:48px;height:48px;border-radius:50%;background:var(--ink);color:var(--bg);display:grid;place-items:center;font-weight:700;font-size:19px;position:relative;z-index:1}
.flow li::after{content:"";position:absolute;left:23px;top:48px;bottom:0;width:2px;background:var(--ink);opacity:.25}
.flow li:last-child::after{display:none}.flow li.loop::before{background:var(--tq);color:#0b0b0b}
.flow b{display:block;font-size:20px;letter-spacing:-.01em;line-height:1.25;padding-top:10px}
.flow p{color:var(--soft);margin-top:4px}
.tags{display:flex;flex-wrap:wrap;gap:6px;margin-top:10px}
.chip{display:inline-block;font-size:13px;font-weight:600;padding:3px 10px;border-radius:999px;background:var(--water);white-space:nowrap}
.outs{display:grid;gap:8px;margin-top:10px}
.outs span{display:grid;grid-template-columns:9.5em minmax(0,1fr);gap:10px;font-size:15px;color:var(--soft)}.outs span b{padding:0;font-size:15px;color:var(--ink)}
@media(max-width:480px){.outs span{grid-template-columns:minmax(0,1fr);gap:0}}
.facts{display:grid;gap:26px;margin-top:32px}.facts>div{border-top:2px solid var(--ink);padding-top:14px}
.big{font-size:clamp(72px,11vw,132px);font-weight:700;letter-spacing:-.05em;line-height:.9;color:var(--tq)}
.bigl{font-weight:700;font-size:20px;letter-spacing:-.01em;margin-top:8px}
.dark{background:#0b0b0b;color:#f1f2f3}.dark .sub{color:#a5a9b0}
.tgrid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,330px),1fr));gap:0 44px;margin-top:36px}
.tr{border-top:1px solid #2c3034;padding:24px 0}.tr h3{color:#fff}.tr p{color:#a5a9b0;margin-top:8px}
.tr .hw{color:#f1f2f3;font-size:15px;margin-top:12px;display:flex;gap:10px}
.tr .hw::before{content:"";flex:none;width:10px;height:10px;border-radius:50%;background:#4fd8cf;margin-top:7px}
.tr code{color:#4fd8cf}
.stack{display:grid;gap:12px;margin-top:36px}
.layer{display:grid;grid-template-columns:minmax(0,15em) minmax(0,1fr);gap:10px 28px;padding:22px 24px;border-radius:22px;background:var(--fog)}
.layer.c{background:#0b0b0b;color:#f1f2f3}.layer.c .chip{background:#1f2a29;color:#4fd8cf}.layer.c p{color:#a5a9b0}
.layer.w{background:var(--water)}
.layer p{color:var(--soft);font-size:15px;margin-top:4px}
.layer .tags{margin:0;gap:8px;align-content:start}
.layer .chip{background:var(--bg);font-size:14px;padding:6px 12px}
.chip.d{background:transparent!important;border:1.5px dashed currentColor}
@media(max-width:700px){.layer{grid-template-columns:minmax(0,1fr)}}
.arrow{text-align:center;font-size:14px;font-weight:600;color:var(--soft)}
.cols{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:16px;margin-top:36px}
@media(max-width:860px){.cols{grid-template-columns:minmax(0,1fr)}}
.col{border-radius:22px;padding:24px;background:var(--fog)}
.col.f{background:var(--tq);color:#0b0b0b}.col.e{background:transparent;border:2px dashed var(--ink)}.col.p{background:transparent;border:2px dotted var(--soft)}
.col h2{font-size:26px;display:flex;justify-content:space-between;align-items:baseline;gap:10px;letter-spacing:-.02em}
.col h2 span{font-size:44px;letter-spacing:-.04em}
.col ul{margin:16px 0 0;padding:0;list-style:none;display:grid;gap:12px}
.col li{font-size:15.5px;line-height:1.4}.col li b{display:block;font-size:16.5px}.col li small{opacity:.78;font-size:14.5px}
.not{display:grid;gap:12px;margin-top:22px;padding:0;list-style:none}
.not li{display:flex;gap:12px;font-size:17px}.not li::before{content:"×";font-weight:700;color:var(--amb);font-size:22px;line-height:1.1}
.fn{font-size:14px;color:var(--soft);margin-top:clamp(32px,5vw,56px);padding-top:18px;border-top:1px solid var(--fog)}
.prose{max-width:42em;font-size:18px}.prose p{margin-top:18px}.prose strong{display:block;font-size:21px;letter-spacing:-.015em;margin-top:36px;margin-bottom:-8px}
.prose p:first-child{margin-top:0}
.pol h2{font-size:clamp(24px,3vw,32px);margin-top:44px}.pol li{margin-top:10px}.pol table{border-collapse:collapse;margin-top:18px;font-size:16px}.pol th,.pol td{text-align:left;vertical-align:top;padding:10px 14px 10px 0;border-bottom:1px solid var(--ghost)}
/* signals */
.sigs{list-style:none;margin:0;padding:0}
.sig{display:grid;grid-template-columns:7.5em minmax(0,1fr);gap:8px 28px;padding:32px 0;border-top:1px solid var(--fog)}
.sig:first-child{border-top:2px solid var(--ink)}
.sig time{font-weight:700;font-variant-numeric:tabular-nums;color:var(--soft);font-size:15px;padding-top:4px}
.sig h3{font-size:clamp(21px,2.3vw,26px);letter-spacing:-.02em;max-width:30em}
.sig .meta{font-size:14px;color:var(--soft);margin-top:8px;line-height:1.45}.sig .meta a{color:var(--ink);font-weight:600}
.sig dl{margin:18px 0 0;display:grid;grid-template-columns:11em minmax(0,1fr);gap:10px 20px;max-width:56em}
.sig dt{font-size:14px;font-weight:700;padding-top:2px}
.sig dd{margin:0;font-size:16.5px;line-height:1.5}
.sig dd ul{list-style:none;margin:0;padding:0;display:grid;gap:6px}
.sig dd b{font-weight:700}.sig dd small{display:block;font-size:13.5px;color:var(--soft)}
.sig code{font-size:13px;padding:1px 7px;border-radius:6px;background:var(--fog)}
@media(max-width:720px){.sig{grid-template-columns:minmax(0,1fr)}.sig dl{grid-template-columns:minmax(0,1fr);gap:2px}.sig dd{margin-bottom:10px}}
.sig-h .sigs{margin-top:36px}.sig-h .lead{margin-top:16px}
.steps{list-style:none;margin:36px 0 0;padding:0;display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:16px;counter-reset:s}
.steps li{border-radius:22px;padding:22px;background:var(--bg);counter-increment:s}
.steps li::before{content:counter(s);display:block;font-weight:700;font-size:44px;letter-spacing:-.04em;line-height:1;color:var(--tq);margin-bottom:10px}
.steps b{display:block;font-size:20px;letter-spacing:-.015em}.steps p{font-size:15px;color:var(--soft);margin-top:6px}
@media(max-width:900px){.steps{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(max-width:480px){.steps{grid-template-columns:minmax(0,1fr)}}
.rules{list-style:none;margin:12px 0 0;padding:0;max-width:44em}.rules li{padding:12px 0 12px 26px;border-bottom:1px solid var(--bg);position:relative;font-size:16px}
.rules li::before{content:"";position:absolute;left:2px;top:20px;width:10px;height:10px;border-radius:50%;background:var(--tq)}
@media(prefers-reduced-motion:reduce){*{animation:none!important;transition:none!important}.dot{display:none}}
@media print{.menu,.nav,.cta form{display:none}}
.kick{font-size:14px;font-weight:700;letter-spacing:.01em;margin-bottom:12px;opacity:.8}
.hx{padding:clamp(40px,8vw,110px) 0 clamp(8px,2vw,24px)}.hx h1{max-width:13em;font-size:clamp(44px,7.4vw,92px)}.hx .lead{margin-top:20px;font-weight:600;font-size:clamp(24px,3.2vw,38px);line-height:1.2;letter-spacing:-.02em}.hn{margin-top:14px;max-width:38em;font-size:17px;line-height:1.5}
.acts{display:flex;flex-wrap:wrap;gap:12px;align-items:center;margin-top:32px}.acts .go{margin:0}
.stl{display:inline-flex;align-items:center;gap:10px;padding:13px 20px;border-radius:999px;background:light-dark(rgba(255,255,255,.55),rgba(255,255,255,.1));font-weight:600;font-size:15px;text-decoration:none;line-height:1.3}
.stl::before{content:"";width:8px;height:8px;border-radius:50%;background:currentColor;flex:none}
.vs .kick{color:#4fd8cf;opacity:1}.thesis{margin-top:18px;color:#d4d6d9;max-width:36em}
.cmps{display:grid;grid-template-columns:1fr 1fr;gap:16px;margin-top:32px}.cmp{background:#1b1e21;border-radius:20px;padding:22px 24px}.cmp h3{color:#a5a9b0}.cmp.y h3{color:#4fd8cf}.cmp p{margin-top:10px;color:#d4d6d9}
.vs .defn{margin-top:28px;color:#a5a9b0;opacity:1}.vs .gnote{color:#a5a9b0;opacity:1}
.xlog{list-style:none;padding:0;margin:26px 0 0;max-width:40em}.xlog li{display:grid;grid-template-columns:64px 1fr;gap:12px;padding:12px 0;border-bottom:1px solid var(--fog);font-size:18px}.xlog li:last-child{border:0}.xlog time{font:600 14px ui-monospace,SFMono-Regular,Menlo,monospace;color:var(--soft);padding-top:3px}
.pils{display:grid;grid-template-columns:repeat(4,1fr);gap:16px;margin-top:8px}.pils>div{background:var(--bg);border-radius:20px;padding:22px}.pils p{color:var(--soft);margin:10px 0 14px;font-size:16px}
.tag{display:inline-block;font-size:13px;font-weight:700;padding:4px 10px;border-radius:999px}.tag.f{background:var(--tq);color:#0b0b0b}.tag.p{background:var(--fog);color:var(--ink);outline:1px solid var(--ghost)}.tag.n{background:light-dark(#fde9c4,#3a2a08);color:var(--amb)}
.cal{list-style:none;padding:0;margin:28px 0 0;display:grid;grid-template-columns:repeat(4,1fr);gap:16px}.cal li{border-top:2px solid var(--ink);padding-top:16px}.cal b{display:block;font-size:26px;letter-spacing:-.02em;margin-bottom:8px}.cal span{color:var(--soft)}
.two{display:grid;grid-template-columns:1fr 1fr;gap:clamp(24px,5vw,64px)}.two .sub{margin-top:12px}
@media(max-width:900px){.pils,.cal{grid-template-columns:1fr 1fr}}
@media(max-width:600px){.cmps,.two,.pils,.cal{grid-template-columns:1fr}.stl{font-size:14px}.hx{padding-top:28px}}
"""

JS = """(()=>{const f=document.getElementById('ml');if(!f||!window.fetch)return;const st=document.getElementById('ml-st');f.addEventListener('submit',e=>{e.preventDefault();const b=f.querySelector('button');b.disabled=true;fetch(f.action,{method:'POST',body:new FormData(f),mode:'cors',credentials:'omit',referrerPolicy:'no-referrer'}).then(r=>r.ok?r.json():Promise.reject()).then(d=>{if(d&&d.success===false)throw 0;f.hidden=true;st.className='st ok';st.textContent=f.dataset.ok;st.focus()}).catch(()=>{st.className='st';st.textContent=f.dataset.ko;b.disabled=false})})})();"""

ROOT_JS = "(function(){var a=(navigator.languages&&navigator.languages.length?navigator.languages:[navigator.language||'']);for(var i=0;i<a.length;i++){var c=(a[i]||'').toLowerCase().slice(0,2);if(c==='ca'||c==='es'||c==='en'){location.replace('/'+c+'/');return}}location.replace('/en/')})();"

ICONS = {
 "src": '<path d="M6 3h9l4 4v14H6z"/><path d="M14 3v5h5M9 13h7M9 17h5"/>',
 "pause": '<circle cx="12" cy="12" r="9"/><path d="M10 8v8M14 8v8"/>',
 "rules": '<path d="M4 6h16M4 12h10M4 18h6"/><circle cx="18" cy="16" r="3"/>',
 "own": '<path d="M12 15V3M7 8l5-5 5 5"/><path d="M5 13v7h14v-7"/>',
 "explore": '<circle cx="4" cy="18" r="2"/><circle cx="12" cy="12" r="2"/><circle cx="20" cy="6" r="2"/><path d="M6 17l4-4M14 11l4-4"/>',
 "watch": '<path d="M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/>',
 "meet": '<circle cx="8" cy="9" r="3"/><circle cx="16" cy="9" r="3"/><path d="M3 20c0-3 2-5 5-5s5 2 5 5M11 20c0-3 2-5 5-5s5 2 5 5"/>',
 "kids": '<circle cx="12" cy="5" r="2.5"/><circle cx="6" cy="19" r="2.5"/><circle cx="18" cy="19" r="2.5"/><path d="M12 7.5v4M12 11.5l-5 5M12 11.5l5 5"/>',
}
def icon(k): return f'<svg viewBox="0 0 24 24" aria-hidden="true">{ICONS[k]}</svg>'

def curve(pts):
    out = []
    for i, p in enumerate(pts):
        if not i: out.append(f"M{p[0]:.0f},{p[1]:.0f}"); continue
        q = pts[i-1]; my = (q[1] + p[1]) / 2
        out.append(f"C{q[0]:.0f},{my:.0f} {p[0]:.0f},{my:.0f} {p[0]:.0f},{p[1]:.0f}")
    return " ".join(out)

def svg_path(c):
    w, h = 400, 440; top, bot = 34, h - 44; xs = [.06, .36, .1, .4, .18]
    P = [(round(xs[i]*w) + 12, round(top + i*(bot-top)/4)) for i in range(5)]
    s = [f'<svg class="svgp" viewBox="0 0 {w} {h}" role="img" aria-label="{E(c["path_label"])}">']
    for (i, dirn), t in zip([(1, 1), (2, -1)], c["ghosts"]):
        a = P[i]; b = (min(w - 120, a[0] + (150 if dirn > 0 else 120)), a[1] + (-26 if dirn > 0 else 30))
        s.append(f'<path d="{curve([a, b])}" fill="none" stroke="var(--ghost)" stroke-width="2" stroke-dasharray="3 6"/>')
        s.append(f'<circle cx="{b[0]}" cy="{b[1]}" r="5" fill="none" stroke="var(--ghost)" stroke-width="2"/>')
        s.append(f'<text x="{b[0]+12}" y="{b[1]+5}" class="lab">{E(t)}</text>')
    d = curve(P)
    s.append(f'<path class="draw" pathLength="1" d="{d}" fill="none" stroke="var(--line)" stroke-width="3" stroke-linecap="round"/>')
    for i, p in enumerate(P):
        last = i == 4; sub = c["path_sub"][0] if i == 0 else (c["path_sub"][1] if last else "")
        if last:
            s.append(f'<circle cx="{p[0]}" cy="{p[1]}" r="20" fill="var(--x)" opacity=".35"/><circle cx="{p[0]}" cy="{p[1]}" r="12" fill="var(--x)"/>')
        else:
            s.append(f'<circle cx="{p[0]}" cy="{p[1]}" r="{7 if i else 9}" fill="{"var(--hero)" if i else "var(--line)"}" stroke="var(--line)" stroke-width="3"/>')
        x = p[0] + (28 if last else 20)
        s.append(f'<text x="{x}" y="{p[1] + (-2 if sub else 5)}"{" class=\"big\"" if (last or not i) else ""}>{E(c["path"][i])}</text>')
        if sub: s.append(f'<text x="{x}" y="{p[1]+18}" class="lab">{E(sub)}</text>')
    s.append(f'<circle class="dot" r="6" fill="var(--x)" opacity="0"><set attributeName="opacity" to="1" begin="3s"/><animateMotion dur="5s" repeatCount="indefinite" begin="3s" path="{d}"/></circle>')
    s.append("</svg>")
    return "".join(s)

def svg_two(c):
    w, h = 460, 340; s0 = (22, h/2); n = 7; span = w - 200
    A = [s0]; B = [s0]
    for i in range(1, n + 1):
        x = 22 + span*i/n
        A.append((x, h/2 - math.sin(i*1.1)*18 - i*(h*.055)))
        B.append((x, h/2 + math.cos(i*1.3)*16 + i*(h*.05)))
    t = c["two"]
    s = [f'<svg class="svgt" viewBox="0 0 {w} {h}" role="img" aria-label="{E(c["two_label"])}">']
    s.append(f'<line x1="22" x2="{22+span}" y1="{h-28}" y2="{h-28}" stroke="var(--ghost)" stroke-width="1"/>')
    for pts, col, end, who, wd in [(B, "var(--ghost)", t[3], t[4], 3), (A, "var(--tq)", t[1], t[2], 4)]:
        d = " ".join(("L" if i else "M") + f"{p[0]:.0f},{p[1]:.0f}" for i, p in enumerate(pts))
        s.append(f'<path class="draw" pathLength="1" d="{d}" fill="none" stroke="{col}" stroke-width="{wd}" stroke-linejoin="round" stroke-linecap="round"/>')
        s += [f'<circle cx="{p[0]:.0f}" cy="{p[1]:.0f}" r="4.5" fill="{col}"/>' for p in pts[1:-1]]
        e = pts[-1]
        s.append(f'<circle cx="{e[0]:.0f}" cy="{e[1]:.0f}" r="9" fill="{col}"/><text x="{e[0]+16:.0f}" y="{e[1]-2:.0f}" class="t">{E(end)}</text><text x="{e[0]+16:.0f}" y="{e[1]+17:.0f}">{E(who)}</text>')
    s.append(f'<circle cx="{s0[0]}" cy="{s0[1]:.0f}" r="9" fill="var(--ink)"/><text x="{s0[0]-4}" y="{s0[1]+44:.0f}">{E(t[0])}</text>')
    s.append(f'<text x="22" y="{h-8}" opacity=".6">{E(t[5])}</text><text x="{22+span}" y="{h-8}" text-anchor="middle" opacity=".6">{E(t[6])}</text></svg>')
    return "".join(s)

def svg_hex(c):
    x = [E(v) for v in c["hex"]]
    return f'''<svg id="hex" viewBox="0 0 440 440" role="img" aria-label="{E(c["hex_label"])}">
<polygon class="ring" points="220,100 324,160 324,280 220,340 116,280 116,160"/><polygon class="core" points="220,150 281,185 281,255 220,290 159,255 159,185"/>
<text class="rl" x="220" y="132" text-anchor="middle">{x[0]}</text><text class="rl" x="220" y="322" text-anchor="middle">{x[1]}</text>
<text class="ct" x="220" y="218" text-anchor="middle">{x[2]}</text><text class="cs" x="220" y="238" text-anchor="middle">{x[3]}</text><text class="cs" x="220" y="254" text-anchor="middle">{x[4]}</text>
<line class="ln" x1="220" y1="100" x2="220" y2="60"/><line class="ln" x1="324" y1="160" x2="336" y2="153"/><line class="ln d" x1="324" y1="280" x2="336" y2="287"/><line class="ln" x1="220" y1="340" x2="220" y2="380"/><line class="ln" x1="116" y1="280" x2="104" y2="287"/><line class="ln" x1="116" y1="160" x2="104" y2="153"/>
<rect class="pf" x="158" y="12" width="124" height="48" rx="24"/><text class="nt" x="220" y="34" text-anchor="middle">{x[5]}</text><text class="ns" x="220" y="49" text-anchor="middle">{x[6]}</text>
<rect class="pf" x="320" y="104" width="118" height="48" rx="24"/><text class="nt" x="379" y="126" text-anchor="middle">{x[7]}</text><text class="ns" x="379" y="141" text-anchor="middle">{x[8]}</text>
<rect class="pp" x="320" y="288" width="118" height="48" rx="24"/><text class="nt" x="379" y="310" text-anchor="middle">{x[9]}</text><text class="ns" x="379" y="325" text-anchor="middle">{x[10]}</text>
<rect class="pf" x="158" y="380" width="124" height="48" rx="24"/><text class="nt" x="220" y="402" text-anchor="middle">{x[11]}</text><text class="ns" x="220" y="417" text-anchor="middle">{x[12]}</text>
<rect class="pf" x="2" y="288" width="118" height="48" rx="24"/><text class="nt" x="61" y="310" text-anchor="middle">{x[13]}</text><text class="ns" x="61" y="325" text-anchor="middle">{x[14]}</text>
<rect class="pf" x="2" y="104" width="118" height="48" rx="24"/><text class="nt" x="61" y="126" text-anchor="middle">{x[15]}</text><text class="ns" x="61" y="141" text-anchor="middle">{x[16]}</text>
</svg>'''

def topbar(p, l, badge):
    c = C[l]
    def nl(k, label):
        cur = ' aria-current="page"' if k == p else ""
        return f'<a href="{path(k, l)}"{cur}>{E(label)}</a>'
    langs = "".join(f'<a class="lg" href="{path(p, x)}" hreflang="{x}" lang="{x}" title="{C[x]["name"]}"><span class="vh">{C[x]["name"]}</span><span aria-hidden="true">{x.upper()}</span></a>' for x in LANGS if x != l)
    cta = f'<a class="pill" href="#llista">{E(c["nav_cta"])}</a>' if p not in ("privacy", "thanks", "beta_priv") else ""
    return f'''<div class="top"><a class="brand" href="{path("home", l)}" aria-label="9xADN">{MONO}<span>9xADN</span></a><span class="badge">{E(badge)}</span>
<nav class="menu" aria-label="9xADN">{nl("how", c["nav_how"])}{nl("obs", OB.T[l]["nav"])}{nl("status", c["nav_status"])}<span class="sp"></span>{langs}{cta}</nav></div>'''

def form_band(l):
    c, f = C[l], FORM[l]
    nov = f'''<label class="chk"><input type="checkbox" name="groups[]" value="{G_NOVETATS}"><span>{E(f["f_n"])}</span></label>
''' if f["f_n"] else ""
    return f'''<section class="cta band" id="llista" aria-labelledby="llista-t">
<div class="wrap"><div class="cgrid">{MONO}<div>
<h2 id="llista-t">{E(c["cta_h"])}</h2>
<p class="lead">{E(c["cta_p"])}</p>
<form id="ml" class="fm" method="post" action="{E(ML[l])}" data-ok="{E(f["f_ok"])}" data-ko="{E(f["f_ko"])}">
<label class="e" for="ml-em">{E(f["f_l"])}</label>
<div class="row"><input id="ml-em" type="email" name="fields[email]" required autocomplete="email" inputmode="email" placeholder="{PH[l]}"><button class="go" type="submit">{E(f["f_b"])} {ARROW}</button></div>
<input type="hidden" name="fields[idioma]" value="{l}"><input type="hidden" name="groups[]" value="{G_AVIS}">
{nov}<p class="fine">{f["f_priv"]}</p>
<input type="hidden" name="ml-submit" value="1"><input type="hidden" name="anticsrf" value="true">
</form>
<p id="ml-st" class="st" role="status" aria-live="polite" tabindex="-1"></p>
</div></div></div>
</section>
<script>{JS}</script>'''

def footer(l):
    c = C[l]
    langs = "".join(f'<li><a href="{path("home", x)}" hreflang="{x}" lang="{x}">{C[x]["name"]}</a></li>' for x in LANGS)
    return f'''<footer class="foot band"><div class="wrap">
<div>{MONO}<p>{E(c["foot_note"])}</p><p>{E(c["foot_by"])}<a href="https://www.qtorb.com/" rel="author">Albert Garcia Pujadas</a>.</p></div>
<ul><li><a href="{path("how", l)}">{E(c["nav_how"])}</a></li><li><a href="{path("obs", l)}">{E(OB.T[l]["nav"])}</a></li><li><a href="{path("status", l)}">{E(c["nav_status"])}</a></li><li><a href="{path("privacy", l)}">{E(c["foot_priv"])}</a></li><li><a href="mailto:hola@9xadn.com">hola@9xadn.com</a></li></ul>
<ul>{langs}</ul>
</div></footer>'''

def shell(p, l, title, desc, body, ld):
    alts = "".join(f'<link rel="alternate" hreflang="{x}" href="{url(p, x)}">' for x in LANGS)
    alts += f'<link rel="alternate" hreflang="x-default" href="{xdef(p)}">'
    robots = "noindex,follow" if p in ("privacy", "thanks", "beta_priv") else "index,follow,max-snippet:-1,max-image-preview:large"
    return f'''<!doctype html>
<html lang="{l}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<title>{E(title)}</title>
<meta name="description" content="{E(desc)}">
<meta name="robots" content="{robots}">
<link rel="canonical" href="{url(p, l)}">
{alts}
<link rel="alternate" type="text/markdown" href="{url(p, l)}index.md">
<link rel="icon" href="/favicon.ico" sizes="48x48"><link rel="icon" href="/icon.svg" type="image/svg+xml"><link rel="apple-touch-icon" href="/apple-touch-icon.png">
<link rel="preload" href="/fonts/inter-tight.woff2" as="font" type="font/woff2" crossorigin>
<meta name="theme-color" content="#00a39a" media="(prefers-color-scheme: light)">
<meta name="theme-color" content="#073a36" media="(prefers-color-scheme: dark)">
<meta property="og:type" content="website"><meta property="og:site_name" content="9xADN">
<meta property="og:title" content="{E(title)}"><meta property="og:description" content="{E(desc)}">
<meta property="og:url" content="{url(p, l)}"><meta property="og:locale" content="{OGLOC[l]}">
<meta property="og:image" content="{BASE}/og/{l}.png"><meta property="og:image:width" content="1200"><meta property="og:image:height" content="630"><meta property="og:image:alt" content="{E(OB.T[l]["og_alt"])}">
<meta name="twitter:card" content="summary_large_image"><meta name="twitter:image" content="{BASE}/og/{l}.png">
<link rel="stylesheet" href="/estil.css?v={CSSV}">
<script type="application/ld+json">{json.dumps(ld, ensure_ascii=False, separators=(",", ":"))}</script>
</head>
<body>
<a class="skip" href="#c">{E(C[l]["skip"])}</a>
{body}
{footer(l)}
</body>
</html>
'''

def ld_page(p, l, title, desc, extra=None):
    pg = {"@type": "WebPage", "@id": url(p, l), "url": url(p, l), "name": title, "description": desc, "inLanguage": l,
          "isPartOf": {"@id": BASE + "/#site"}, "about": ALIFE, "dateModified": pdate(p), "author": {"@id": BASE + "/#albert"}}
    g = [FOUNDER, ORG, SITE, pg] + (extra or [])
    return {"@context": "https://schema.org", "@graph": g}

def home(l):
    c = C[l]
    cmp = "".join(f'<div class="cmp{" y" if i else ""}"><h3>{E(a)}</h3><p>{E(b)}</p></div>' for i, (a, b) in enumerate(c["cmp"]))
    log = "".join(f'<li><time>{E(t)}</time><span>{E(x)}</span></li>' for t, x in c["log"])
    pil = "".join(f'<div><h3>{E(a)}</h3><p>{E(b)}</p><span class="tag {k}">{E(st)}</span></div>' for a, b, k, st in c["pil"])
    cal = "".join(f'<li><b>{E(d)}</b><span>{E(x)}</span></li>' for d, x in c["cal"])
    two = "".join(f'<div><p class="kick">{E(k)}</p><h2>{E(h)}</h2><p class="lead sub">{E(p)}</p></div>' for k, h, p in c["two"])
    body = f'''<header class="hero band"><div class="wrap">
{topbar("home", l, c["badge"])}
<div class="hx" id="c">
<h1>{E(c["h1"])}</h1>
<p class="lead">{E(c["lead"])}</p>
<p class="hn">{E(c["hn"])}</p>
<div class="acts"><a class="go" href="{"#llista" if FASE == "proves" else f"{BETA}?l={l}"}">{E(c["go"])} {ARROW}</a><a class="stl" href="{path("status", l) if FASE == "proves" else "#llista"}">{E(c["stl"])}</a></div>
</div></div></header>
<main>
<section class="band vs"><div class="wrap">
<p class="kick">{E(c["why_k"])}</p>
<h2>{E(c["why_h"])}</h2>
<p class="lead thesis">{E(c["why_p"])}</p>
<div class="cmps">{cmp}</div>
<p class="defn">{E(c["defn"])}</p>
<p class="gnote">{E(c["why_note"])}</p>
</div></section>
<section class="band"><div class="wrap">
<p class="kick">{E(c["log_k"])}</p>
<h2>{E(c["log_h"])}</h2>
<ol class="xlog" aria-label="{E(c["log_label"])}">{log}</ol>
<p class="gnote">{E(c["log_note"])}</p>
</div></section>
<section class="band fog"><div class="wrap">
<p class="kick">{E(c["pil_k"])}</p>
<div class="pils">{pil}</div>
<a class="more" href="{path("status", l)}">{E(c["real_more"])} {ARROW}</a>
</div></section>
<section class="band"><div class="wrap">
<p class="kick">{E(c["cal_k"])}</p>
<h2>{E(c["cal_h"])}</h2>
<ol class="cal">{cal}</ol>
<p class="gnote">{E(c["cal_note"])}</p>
</div></section>
<section class="band fog"><div class="wrap"><div class="two">{two}</div></div></section>
{home_obs(l)}
<section class="band vs"><div class="wrap">
<p class="kick">{E(c["lim_k"])}</p>
<h2>{E(c["lim_h"])}</h2>
<p class="lead thesis">{E(c["lim_p"])}</p>
<p class="gnote">{E(c["lim_note"])}</p>
<a class="more" href="{path("how", l)}">{E(c["tr_more"])} {ARROW}</a>
</div></section>
{form_band(l)}
</main>'''
    term = {"@type": "DefinedTerm", "@id": url("home", l) + "#vida-artificial", "name": TERM[l], "description": c["defn"], "inLanguage": l, "about": ALIFE}
    return shell("home", l, c["home_title"], c["home_desc"], body, ld_page("home", l, c["home_title"], c["home_desc"], [term]))

def chips(lst):
    return "".join(f'<span class="chip d">{E(x[1:])}</span>' if x.startswith("~") else f'<span class="chip">{E(x)}</span>' for x in lst)

def how(l):
    c = C[l]
    ids = ["cicle", "confianca", "stack"]
    nav = "".join(f'<a href="#{i}">{E(s)}</a>' for i, s in zip(ids, c["sec"][:3])) + f'<a href="{path("status", l)}">{E(c["sec"][3])}</a>'
    facts = "".join(f'<div><div class="big">{n}</div><div class="bigl">{E(a)}</div><p class="sub">{E(b)}</p></div>' for n, a, b in c["facts"])
    fl = []
    for i, (b, ptxt, tg) in enumerate(c["flow"]):
        cls = ' class="loop"' if i == len(c["flow"]) - 1 else ""
        if ptxt is None:
            inner = '<div class="outs">' + "".join(f"<span><b>{E(a)}</b>{E(d)}</span>" for a, d in c["outs"]) + "</div>"
        else:
            inner = f"<p>{E(ptxt)}</p>" + (f'<div class="tags">{chips(tg)}</div>' if tg else "")
        fl.append(f"<li{cls}><div><b>{E(b)}</b>{inner}</div></li>")
    ts = "".join(f'<div class="tr"><h3>{E(a)}</h3><p>{b}</p><p class="hw"><span>{d}</span></p></div>' for a, b, d in c["ts"])
    ly = []
    for L in c["layers"]:
        if L[0] == "a": ly.append(f'<div class="arrow" aria-hidden="true">{E(L[1])}</div>'); continue
        k, h3, p_, lst = L
        ly.append(f'<div class="layer{" " + k if k else ""}"><div><h3>{E(h3)}</h3><p>{E(p_)}</p></div><div class="tags">{chips(lst)}</div></div>')
    howto = {"@type": "HowTo", "name": c["cy_h"], "inLanguage": l, "step": [{"@type": "HowToStep", "position": i+1, "name": b, "text": (p_ or "; ".join(f"{a}: {d}" for a, d in c["outs"]))} for i, (b, p_, _) in enumerate(c["flow"])]}
    body = f'''<header class="hero band"><div class="wrap">
{topbar("how", l, c["how_badge"])}
<div class="hgrid" id="c"><div>
<h1>{E(c["how_h1"])}</h1>
<p class="lead">{E(c["how_lead"])}</p>
<div class="key"><span><i class="k1"></i>{E(c["key"][0])}</span><span><i class="k2"></i>{E(c["key"][1])}</span><span><i class="k3"></i>{E(c["key"][2])}</span></div>
</div><figure>{svg_hex(c)}<figcaption>{E(c["hex_cap"])}</figcaption></figure></div>
</div></header>
<nav class="nav" aria-label="{E(c["nav_how"])}">{nav}</nav>
<main>
<section class="band" id="cicle"><div class="wrap">
<h2>{E(c["cy_h"])}</h2><p class="sub">{E(c["cy_p"])}</p>
<div class="cyc"><div class="facts">{facts}</div><ol class="flow">{"".join(fl)}</ol></div>
</div></section>
<section class="band dark" id="confianca"><div class="wrap">
<h2>{E(c["ts_h"])}</h2><p class="sub">{E(c["ts_p"])}</p>
<div class="tgrid">{ts}</div>
</div></section>
<section class="band" id="stack"><div class="wrap">
<h2>{E(c["st_h"])}</h2><p class="sub">{E(c["st_p"])}</p>
<div class="stack">{"".join(ly)}</div>
<p class="sub">{E(c["st_note"])}</p>
<p class="fn">{E(c["how_foot"])}</p>
</div></section>
{form_band(l)}
</main>'''
    return shell("how", l, c["how_title"], c["how_desc"], body, ld_page("how", l, c["how_title"], c["how_desc"], [howto]))

def status(l):
    c = C[l]
    cols = "".join(f'<div class="col {k}"><h2>{E(h)} <span>{len(items)}</span></h2><ul>' + "".join(f"<li><b>{E(a)}</b><small>{E(b)}</small></li>" for a, b in items) + "</ul></div>" for k, h, items in c["cols"])
    ok = "".join(f'<li><span></span><div>{E(a)}<small>{E(b)}</small></div></li>' for a, b in c["real_ok"])
    tr_ = "".join(f'<li><span></span><div>{E(a)}<small>{E(b)}</small></div></li>' for a, b in c["real_try"])
    nots = "".join(f"<li>{E(x)}</li>" for x in c["nots"])
    body = f'''<header class="hero band"><div class="wrap">
{topbar("status", l, c["badge"])}
<div id="c"><h1>{E(c["status_h1"])}</h1><p class="lead" style="margin-top:24px">{E(c["status_lead"])}</p>
<div class="acts"><a class="go" href="{TB.alta(l) if FASE == "oberta" else "#llista" if FASE == "proves" else BETA}">{E(c["go"])} {ARROW}</a></div>
<p class="gnote" style="margin-top:24px">{E(c["status_updated"])} <time datetime="{pdate("status")}">{fdate(pdate("status"), l)}</time></p></div>
</div></header>
<main>
<section class="band"><div class="wrap">
<div class="cols" style="margin-top:0">{cols}</div>
<h2 style="margin-top:56px;font-size:clamp(26px,3vw,34px)">{E(c["not_h"])}</h2>
<ul class="not">{nots}</ul>
</div></section>
<section class="band fog"><div class="wrap">
<h2>{E(c["real_h"])}</h2>
<div class="real"><div><h3>{E(c["real_a"])}</h3><ul class="ok">{ok}</ul></div><div><h3>{E(c["real_b"])}</h3><ul class="try">{tr_}</ul></div></div>
<a class="more" href="{path("how", l)}">{E(c["tr_more"])} {ARROW}</a>
</div></section>
{form_band(l)}
</main>'''
    return shell("status", l, c["status_title"], c["status_desc"], body, ld_page("status", l, c["status_title"], c["status_desc"]))

BP = {"ca": "Privacitat de la beta amb compte", "es": "Privacidad de la beta con cuenta", "en": "Privacy in the beta with an account"}
def privacy(l):
    c = C[l]; title, desc, h1, txt = PRIV[l]
    body = f'''<header class="hero band"><div class="wrap">
{topbar("privacy", l, c["priv_badge"])}
<div id="c"><h1 style="max-width:14em">{E(h1)}</h1></div>
</div></header>
<main><section class="band"><div class="wrap"><div class="prose">
{txt}{f'<p><a href="{path("beta_priv", l)}">{BP[l]}</a></p>' if POLITICA else ""}
<p class="fn"><time datetime="{pdate("privacy")}">{pdate("privacy")}</time></p>
</div></div></section></main>'''
    return shell("privacy", l, title, desc, body, ld_page("privacy", l, title, desc))

THX = {
 "ca": ("Ja hi ets · 9xADN", "Has confirmat el correu. Ja ets a la llista d’espera de 9xADN.", "Confirmat", "Ja hi ets.",
        "El teu lloc a la llista d’espera de 9xADN està guardat. Quan puguis provar un Xen, seràs dels primers a saber-ho.",
        "Ara t’arribarà un correu de benvinguda. Si no el veus, mira a la carpeta de correu brossa.", "Mentrestant, fes-hi un cop d’ull"),
 "es": ("Ya estás dentro · 9xADN", "Has confirmado tu correo. Ya estás en la lista de espera de 9xADN.", "Confirmado", "Ya estás dentro.",
        "Tu sitio en la lista de espera de 9xADN está guardado. Cuando puedas probar un Xen, serás de los primeros en saberlo.",
        "Ahora te llegará un correo de bienvenida. Si no lo ves, mira en la carpeta de spam.", "Mientras tanto, echa un vistazo"),
 "en": ("You’re in · 9xADN", "You’ve confirmed your email. You’re on the 9xADN waiting list.", "Confirmed", "You’re in.",
        "Your place on the 9xADN waiting list is saved. When you can try a Xen, you’ll be among the first to know.",
        "A welcome email is on its way. If you can’t see it, check your spam folder.", "In the meantime, take a look"),
}
def thanks(l):
    c = C[l]; title, desc, badge, h1, lead, note, more = TB.gracies(THX[l], l, FASE)
    links = "".join(f'<a class="go" style="margin:0 12px 12px 0" href="{path(k, l)}">{E(n)} {ARROW}</a>' for k, n in (("how", c["nav_how"]), ("obs", OB.T[l]["nav"]), ("status", c["nav_status"])))
    body = f'''<header class="hero band" style="min-height:min(100vh,900px)"><div class="wrap">
{topbar("thanks", l, badge)}
<div class="cgrid" id="c">{MONO}<div>
<h1>{E(h1)}</h1>
<p class="lead" style="margin-top:22px">{E(lead)}</p>
<p class="fine" style="margin-top:18px;font-size:16px">{E(note)}</p>
<p style="margin-top:36px;font-weight:700">{E(more)}</p>
<div style="margin-top:4px">{links}</div>
</div></div></div></header>'''
    return shell("thanks", l, title, desc, body, ld_page("thanks", l, title, desc))

# ---- Portada i política del dia que s'obri (FASE=oberta) ----
MARCA = os.path.join(HERE, "..", "..", "brand", "lliuraments")
def llegeix(*tros):
    f = os.path.join(MARCA, *tros)
    if not os.path.exists(f): sys.exit(f"Falta {os.path.normpath(f)}. Ha de ser a main (PR 166, portada; PR 149, política)")
    return open(f, encoding="utf-8").read()

def home_oberta(l):
    """La portada de la MARCA52 tal com és al lliurament 16, amb la capçalera del lloc i sense el que encara no és cert."""
    h = llegeix("16_portada_beta", l + ".html")
    title, desc = (html.unescape(re.search(x, h)[1]) for x in (r"<title>(.*?)</title>", r'name="description" content="(.*?)"'))
    cos = h[h.index("<body>") + 6:h.index("</body>")]
    # Títol i lema, els de la portada vigent (textos_web.py): si l'Albert en canvia un, canvia a les dues fases.
    title = C[l]["home_title"]
    cos, n = re.subn(r"<h1>.*?</h1>", lambda m: f"<h1>{E(C[l]['h1'])}</h1>", cos, count=1); assert n == 1
    cos, n = re.subn(r'<p class="lead">.*?</p>', lambda m: '<p class="lead">' + " ".join(f"<span>{E(x)}</span>" for x in re.split(r"(?<=[.]) ", C[l]["lead"])) + "</p>", cos, count=1); assert n == 1
    for x in LANGS: cos = cos.replace(f'href="{x}.html"', f'href="/{x}/"')
    cos = cos.replace(f'href="{url("privacy", l)}">', f'href="{url("beta_priv", l)}">', 1)  # l'enllaç de «Abans d'entrar»
    if not PROVA1:  # C4: sense el senyal publicat, el paràgraf i l'enllaç de la prova surten
        cos, n = re.subn(r'<p class="proof">.*?</p><a href=.*?</a>', "", cos, flags=re.S); assert n == 1
    if PLENES:
        cos, n = re.subn(r'(<div class="band under"><div class="w"><p>).*?</p>', lambda m: m[1] + E(TB.PLE[l]) + f' <a href="{path("status", l)}#llista">{E(FORM[l]["f_b"])}</a></p>', cos); assert n == 1
    pagina = shell("home", l, title, desc, "", ld_page("home", l, title, desc))
    cap = re.sub(r'<link rel="stylesheet" href="/estil.css[^>]*>', '<link rel="stylesheet" href="/portada.css">', pagina[:pagina.index("<body>")])
    return cap + "<body>" + cos + "</body>\n</html>\n"

def md_html(t):
    """Markdown de la política (títols, llistes, taules, negreta i enllaços) a HTML."""
    def inl(x):
        x = re.sub(r"\[([^\]]+)\]\(([^)]+)\)", r'<a href="\2">\1</a>', E(x, quote=False))
        return re.sub(r"\*\*(.+?)\*\*", r"<b>\1</b>", x)
    out = []
    for b in re.split(r"\n\s*\n", t.strip()):
        ls = b.split("\n")
        if b.startswith("### "): out.append(f"<h2>{inl(b[4:])}</h2>")
        elif ls[0].startswith("|"):
            f = [[inl(c.strip()) for c in x.strip().strip("|").split("|")] for x in ls if not re.match(r"^\|[-| :]+\|$", x)]
            out.append("<table><tr>" + "".join(f"<th>{c}</th>" for c in f[0]) + "</tr>" + "".join("<tr>" + "".join(f"<td>{c}</td>" for c in r) + "</tr>" for r in f[1:]) + "</table>")
        elif re.match(r"(- |\d+\. )", ls[0]):
            tag = "ul" if ls[0].startswith("- ") else "ol"
            out.append(f"<{tag}>" + "".join(f"<li>{inl(re.sub(r'^(- |[0-9]+[.] )', '', x))}</li>" for x in ls) + f"</{tag}>")
        else: out.append(f"<p>{inl(' '.join(ls))}</p>")
    return "\n".join(out)

def politica(l):
    return llegeix("14_privacitat_beta", {"ca": "politica_beta.md", "es": "politica_beta_es.md", "en": "beta_policy_en.md"}[l]).split("\n---\n", 1)[1].strip()

def beta_priv(l):
    t = politica(l)
    if re.search(r"\[B\d\]|PENDENT|PENDIENTE|PENDING", t) and not ESBORRANY: sys.exit(f"La política de la beta ({l}) encara té marques per resoldre")
    h1, cos = t.split("\n", 1); h1 = h1.lstrip("# ").strip()
    body = f'''<header class="hero band"><div class="wrap">
{topbar("beta_priv", l, C[l]["priv_badge"])}
<div id="c"><h1 style="max-width:14em">{E(h1)}</h1></div>
</div></header>
<main><section class="band"><div class="wrap"><div class="prose pol">
{md_html(cos)}
<p class="fn"><time datetime="{pdate("beta_priv")}">{pdate("beta_priv")}</time></p>
</div></div></section></main>'''
    return shell("beta_priv", l, h1 + " · 9xADN", h1, body, ld_page("beta_priv", l, h1 + " · 9xADN", h1))

# ---- Signals ----
def fdate(d, l):
    y, m, dd = d.split("-")
    return f"{int(dd)}/{int(m)}/{y}" if l != "en" else f"{y}-{m}-{dd}"

def loc(v, l): return v[l] if isinstance(v, dict) else v

FIX = {"ca": "Corregit el", "es": "Corregido el", "en": "Corrected on"}

def sig_item(e, l):
    t = OB.T[l]; s = {k: loc(v, l) for k, v in e["src"].items()}
    src = f'<a href="{E(s["url"])}" rel="noopener">{E(s["label"])}</a>' if s["url"] else f'{E(s["label"])} ({E(t["internal"])})'
    meta = f'{E(OB.KIND[e["kind"]][l])} · {E(OB.SOLID[e["solid"]][l][0].lower())} · {E(s["who"])}, {s["year"]} · {src}'
    meta += "".join(f' · <a href="{E(u)}" rel="noopener">{E(n)}</a>' for n, u in e["src"].get("also", []))
    take = " ".join(E(n[l]) for _, _, _, n in e["links"])
    ch = "".join(f'<li><b>{E(OB.CHANGE[r][l])}</b> <code>{E(c)}</code> {E(OB.DEC[c][l])}.{" <small>" + E(t["after"]) + "</small>" if a else ""}</li>' for c, r, a, _ in e["links"])
    fix = e.get("fix")  # SIG8: una correcció es veu a la fitxa, amb la data i el motiu
    fx = f'<p class="meta"><b>{E(FIX[l])} {fdate(fix[0], l)}.</b> {E(fix[1][l])}</p>' if fix else ""
    return f'''<li class="sig{" lab" if e["kind"] == "lab" else ""}" id="{e["id"]}"><time datetime="{e["added"]}">{fdate(e["added"], l)}</time><div>
<h3>{E(e["t"][l])}</h3><p class="meta">{meta}</p>
<dl><dt>{E(t["saw"])}</dt><dd>{E(e["says"][l])}</dd><dt>{E(t["take"])}</dt><dd>{take}</dd><dt>{E(t["change"])}</dt><dd><ul>{ch}</ul></dd></dl>{fx}
</div></li>'''

for _e in OB.EV:  # SIG0: un senyal sense implicació per a 9xADN no existeix
    assert _e["links"], f"{_e['id']}: un senyal ha de canviar alguna cosa a 9xADN (SIG0)"
def sorted_ev():
    return sorted(OB.EV, key=lambda e: (e["added"], e["kind"] == "lab"), reverse=True)

def home_obs(l):
    t = OB.T[l]
    e = next(x for x in sorted_ev() if x["solid"] != "pendent")
    item = sig_item(e, l).replace(f'id="{e["id"]}"', "")
    return f'''<section class="band sig-h"><div class="wrap">
<h2>{ {"ca": "L’últim senyal", "es": "La última señal", "en": "Latest signal"}[l]}</h2><p class="lead">{E(t["home_p"])}</p>
<ol class="sigs">{item}</ol>
<a class="more" href="{path("obs", l)}">{E(t["home_go"])} {ARROW}</a>
</div></section>'''

def observatory(l):
    t = OB.T[l]
    draft = any(e["state"] == "proposta" for e in OB.EV)
    items = "".join(sig_item(e, l) for e in sorted_ev())
    steps = "".join(f"<li><b>{E(a)}</b><p>{E(b)}</p></li>" for a, b in t["how"])
    rules = "".join(f"<li>{E(x)}</li>" for x in t["rules"])
    dr = f' · {E(t["draft"])}' if draft else ""
    body = f'''<header class="hero band"><div class="wrap">
{topbar("obs", l, t["badge"])}
<div id="c"><h1>{E(t["h1"])}</h1><p class="lead" style="margin-top:24px">{E(t["lead"])}</p>
<p class="gnote">{E(t["updated"])} <time datetime="{OB.UPDATED}">{fdate(OB.UPDATED, l)}</time>{dr}</p></div>
</div></header>
<main>
<section class="band"><div class="wrap"><ol class="sigs">{items}</ol></div></section>
<section class="band fog"><div class="wrap">
<h2>{E(t["how_h"])}</h2>
<ol class="steps">{steps}</ol>
<h3 style="margin-top:48px;font-size:24px">{E(t["rules_h"])}</h3><ul class="rules">{rules}</ul>
<a class="more" href="/dades/signals.json">{E(t["data"])} {ARROW}</a>
</div></section>
{form_band(l)}
</main>'''
    ds = {"@type": "Dataset", "name": "9xADN Signals", "description": t["desc"], "url": url("obs", l), "license": "https://creativecommons.org/licenses/by/4.0/",
          "creator": {"@id": BASE + "/#org"}, "dateModified": OB.UPDATED, "inLanguage": l,
          "distribution": {"@type": "DataDownload", "encodingFormat": "application/json", "contentUrl": BASE + "/dades/signals.json"}}
    return shell("obs", l, t["title"], t["desc"], body, ld_page("obs", l, t["title"], t["desc"], [ds]))

def obs_json():
    return {"schema_version": 1, "name": "9xADN · Signals", "updated": OB.UPDATED,
            "license": "CC BY 4.0", "url": BASE + "/ca/" + OB.T["ca"]["slug"],
            "questions": [{"id": q, **{l: {"title": v[l][0], "about": v[l][1]} for l in LANGS}} for q, v in OB.Q],
            "decisions": OB.DEC, "relations": OB.REL, "change_wording": OB.CHANGE, "solidity": {k: {l: {"label": v[l][0], "means": v[l][1]} for l in LANGS} for k, v in OB.SOLID.items()},
            "evidence": [{"id": e["id"], "question": e["q"], "kind": e["kind"], "solidity": e["solid"], "state": e["state"], "added": e["added"],
                          "source": e["src"], "title": e["t"], "says": e["says"], "why_solidity": e["why"],
                          "decisions": [{"decision": c, "relation": r, "read_after_decision": a, "note": n} for c, r, a, n in e["links"]],
                          **({"correction": {"date": e["fix"][0], "text": e["fix"][1]}} if "fix" in e else {})} for e in OB.EV],
            "log": [{"date": d, "text": x} for d, x in OB.LOG]}

# ---- Markdown bessó (per a cercadors d'IA) ----
class MD(HTMLParser):
    """HTML -> Markdown net. Cada element d'una llista, fila de comparació o xifra
    surt en una sola línia (nom: valor · explicació), no en trossos solts."""
    BLOCK = {"p", "li", "h1", "h2", "h3", "div", "figcaption", "small", "section", "header", "footer", "ol", "ul", "b"}
    SKIPC = {"vrow vhead", "skip", "top", "btns", "key", "bar"}
    def __init__(self):
        super().__init__(); self.out = []; self.skip = 0; self.stk = []; self.href = None; self.buf = ""
        self.join = None; self.jdepth = 0; self.parents = []
    def flush(self, pre=""):
        t = re.sub(r"\s+", " ", self.buf).strip()
        if t: self.out.append(pre + t)
        self.buf = ""
    def sep(self):
        if self.buf.strip() and not self.buf.rstrip().endswith(("—", ":", "[")): self.buf = self.buf.rstrip() + " — "
    def handle_starttag(self, tag, a):
        a = dict(a); cls = a.get("class") or ""
        if tag in ("br", "img", "input", "hr", "wbr", "meta", "link", "source"):
            if tag == "br" and not self.skip: self.buf += " "
            return
        # Una llista amb aria-label (p. ex. l'ADN d'exemple) diu què és abans dels elements
        if self.skip or tag in ("script", "style", "svg", "nav", "form") or "aria-hidden" in a or cls in self.SKIPC:
            self.skip += 1; self.stk.append(tag); return
        parent = self.parents[-1] if self.parents else ("", "")
        self.parents.append((tag, cls))
        if self.join:
            self.jdepth += 1
            if tag in self.BLOCK or tag == "span": self.sep()
        elif tag == "li" or cls == "vrow" or parent[1] == "facts":
            self.flush(); self.join = tag; self.jdepth = 0
        elif tag in ("h1", "h2", "h3", "p", "b", "small", "figcaption", "div"):
            self.flush()
        if tag in ("ol", "ul") and a.get("aria-label"):
            self.flush(); self.out.append(a["aria-label"] + ":")
        if tag == "a": self.href = a.get("href"); self.buf += "["
    def handle_endtag(self, tag):
        if tag in ("br", "img", "input", "hr", "wbr", "meta", "link", "source"): return
        if self.skip:
            self.stk.pop(); self.skip -= 1
            return
        if self.parents: self.parents.pop()
        if tag == "a":
            h = self.href or ""; h = BASE + h if h.startswith("/") else h
            self.buf += f"]({h})"; self.href = None
        if self.join:
            if self.jdepth == 0 and tag == self.join:
                self.buf = self.buf.rstrip().rstrip("—").rstrip()
                self.flush("- "); self.join = None
            else:
                self.jdepth -= 1
                if tag in ("b", "strong"): self.sep()
            return
        pre = {"h1": "# ", "h2": "## ", "h3": "### ", "li": "- "}.get(tag, "")
        if tag in self.BLOCK: self.flush(pre)
    def handle_data(self, d):
        if not self.skip: self.buf += d

def to_md(page_html, p, l):
    if p == "beta_priv":  # ja és Markdown: es copia, perquè les taules hi surtin senceres
        return f"Canonical: {url(p, l)}\nUpdated: {pdate(p)}\n\n" + re.sub(r"^#(#+ )", r"\1", politica(l), flags=re.M) + "\n\n---\nhola@9xadn.com\n"
    m = re.search(r"<main>(.*)</main>", page_html, re.S)
    hd = re.search(r'<header class="hero band">(.*?)</header>', page_html, re.S)
    src = (hd.group(1) if hd else "") + (m.group(1) if m else "")
    src = re.sub(r'<section class="cta band".*?</section>', "", src, flags=re.S)
    x = MD(); x.feed(src); x.flush()
    lines = []
    for ln in x.out:
        ln = re.sub(r"^(## .+?) (\d+)$", r"\1 (\2)", ln)
        if lines and lines[-1] == ln: continue
        lines.append(ln)
    if p == "home" and FASE == "oberta":
        t1, t2 = (html.unescape(re.sub("<[^>]+>", "", re.search(x, page_html)[1])) for x in (r"<h1>(.*?)</h1>", r'<p class="lead">(.*?)</p>'))
        lines = [f"# {t1}", t2, f"[{C[l]['go']}]({TB.alta(l)})"] + lines
    head = f"Canonical: {url(p, l)}\nUpdated: {pdate(p)}\n\n"
    tail = f"\n\n---\n{C[l]['cta_h']} {BASE}{path('status' if FASE == 'oberta' or p == 'thanks' else p if p != 'privacy' else 'home', l)}#llista · hola@9xadn.com\n"
    return head + "\n\n".join(lines) + tail

# ---- escriptura ----
os.makedirs(OUT, exist_ok=True)
for sub in LANGS:
    shutil.rmtree(os.path.join(OUT, sub), ignore_errors=True)
os.makedirs(os.path.join(OUT, "fonts"), exist_ok=True)
for fn in ("inter-tight.woff2", "OFL.txt"):
    shutil.copy(os.path.join(HERE, "fonts", fn), os.path.join(OUT, "fonts", fn))
import hashlib, base64
# Icona: icon-512.png (de imatges.cjs) dins d'un SVG, perquè /icon.svg sigui el monograma de la marca
_ic = os.path.join(OUT, "icon-192.png")
if os.path.exists(_ic):
    open(os.path.join(OUT, "icon.svg"), "w").write('<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 192 192"><image width="192" height="192" xlink:href="data:image/png;base64,' + base64.b64encode(open(_ic, "rb").read()).decode() + '"/></svg>\n')
if FASE == "oberta":
    open(os.path.join(OUT, "portada.css"), "w").write(llegeix("16_portada_beta", "portada.css").replace("url(inter-tight.woff2)", "url(/fonts/inter-tight.woff2)"))
CSSV = hashlib.sha256(CSS.encode()).hexdigest()[:8]
open(os.path.join(OUT, "estil.css"), "w").write(CSS + "\n")

sitemap = []
for l in LANGS:
    for p, fn in (("home", home_oberta if FASE == "oberta" else home), ("how", how), ("obs", observatory), ("status", status), ("privacy", privacy), ("thanks", thanks)) + ((("beta_priv", beta_priv),) if POLITICA else ()):
        d = os.path.join(OUT, l, SLUG[p][l]); os.makedirs(d, exist_ok=True)
        h = fn(l)
        open(os.path.join(d, "index.html"), "w").write(h)
        open(os.path.join(d, "index.md"), "w").write(to_md(h, p, l))
        if p not in ("privacy", "thanks", "beta_priv"): sitemap.append((p, l))

sm = ['<?xml version="1.0" encoding="UTF-8"?>', '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">']
for p, l in sitemap:
    alts = "".join(f'<xhtml:link rel="alternate" hreflang="{x}" href="{url(p, x)}"/>' for x in LANGS) + f'<xhtml:link rel="alternate" hreflang="x-default" href="{xdef(p)}"/>'
    sm.append(f"<url><loc>{url(p, l)}</loc><lastmod>{pdate(p)}</lastmod>{alts}</url>")
r_alts = "".join(f'<xhtml:link rel="alternate" hreflang="{x}" href="{url("home", x)}"/>' for x in LANGS) + f'<xhtml:link rel="alternate" hreflang="x-default" href="{BASE}/"/>'
sm.insert(2, f"<url><loc>{BASE}/</loc><lastmod>{pdate("home")}</lastmod>{r_alts}</url>")
sm.append("</urlset>")
open(os.path.join(OUT, "sitemap.xml"), "w").write("\n".join(sm) + "\n")

os.makedirs(os.path.join(OUT, "dades"), exist_ok=True)
for _old in ("observatori.json",):
    if os.path.exists(os.path.join(OUT, "dades", _old)): os.remove(os.path.join(OUT, "dades", _old))
open(os.path.join(OUT, "dades", "signals.json"), "w").write(json.dumps(obs_json(), ensure_ascii=False, indent=1) + "\n")

# Arrel: selector d'idioma (x-default de la portada). Amb JS, va a l'idioma del navegador;
# sense JS (i per als cercadors que no l'executen), tria entre ca/es/en. Canonical a si mateixa:
# no és una còpia de /ca/, i així no contradiu la redirecció.
ralts = "".join(f'<link rel="alternate" hreflang="{x}" href="{url("home", x)}">' for x in LANGS) + f'<link rel="alternate" hreflang="x-default" href="{BASE}/">'
rlangs = "".join(f'<p lang="{x}"><a class="go" href="/{x}/" hreflang="{x}">{E(C[x]["name"])} {ARROW}</a><br>{E(C[x]["h1"])} {E(C[x]["defn"])}</p>' for x in LANGS)
rld = {"@context": "https://schema.org", "@graph": [FOUNDER, ORG, SITE, {"@type": "WebPage", "@id": BASE + "/", "url": BASE + "/", "name": "9xADN", "isPartOf": {"@id": BASE + "/#site"}, "about": ALIFE, "dateModified": pdate("home")}]}
open(os.path.join(OUT, "index.html"), "w").write(f'''<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<script>{ROOT_JS}</script>
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<title>9xADN · Vida artificial personal · Personal artificial life</title>
<meta name="description" content="{E(C["en"]["home_desc"])}">
<meta name="robots" content="index,follow,max-snippet:-1,max-image-preview:large">
<link rel="canonical" href="{BASE}/">
{ralts}
<link rel="icon" href="/favicon.ico" sizes="48x48"><link rel="icon" href="/icon.svg" type="image/svg+xml"><link rel="apple-touch-icon" href="/apple-touch-icon.png">
<meta property="og:type" content="website"><meta property="og:site_name" content="9xADN"><meta property="og:title" content="9xADN"><meta property="og:url" content="{BASE}/">
<meta property="og:description" content="{E(C["en"]["home_desc"])}">
<meta property="og:image" content="{BASE}/og/en.png"><meta property="og:image:width" content="1200"><meta property="og:image:height" content="630">
<meta name="twitter:card" content="summary_large_image"><meta name="twitter:image" content="{BASE}/og/en.png">
<link rel="stylesheet" href="/estil.css?v={CSSV}">
<script type="application/ld+json">{json.dumps(rld, ensure_ascii=False, separators=(",", ":"))}</script>
</head>
<body><main class="hero band" style="min-height:100vh"><div class="wrap"><div class="top"><a class="brand" href="/" aria-label="9xADN">{MONO}<span>9xADN</span></a></div>
<h1 style="margin-top:32px">9xADN</h1>
<div class="langs">{rlangs}</div></div></main></body></html>
''')

# 404
c = C["ca"]
nf = "".join(f'<a class="go" style="margin:12px 12px 0 0" href="/{x}/" hreflang="{x}" lang="{x}">{E(C[x]["nf_go"])}</a>' for x in LANGS)
open(os.path.join(OUT, "404.html"), "w").write(f'''<!doctype html>
<html lang="ca"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="robots" content="noindex"><title>404 · 9xADN</title>
<link rel="icon" href="/icon.svg" type="image/svg+xml"><link rel="stylesheet" href="/estil.css?v={CSSV}"></head>
<body><main class="hero band" style="min-height:100vh"><div class="wrap"><div class="top"><a class="brand" href="/" aria-label="9xADN">{MONO}<span>9xADN</span></a></div>
<p class="m" style="font-size:clamp(120px,22vw,260px)" aria-hidden="true">4<i>0</i>4</p>
<h1 style="margin-top:24px">{E(c["nf_h"])}</h1><p class="lead" style="margin-top:16px">{E(c["nf_p"])}</p>
<p lang="es" style="margin-top:8px">{E(C["es"]["nf_h"])}. {E(C["es"]["nf_p"])}</p><p lang="en">{E(C["en"]["nf_h"])}. {E(C["en"]["nf_p"])}</p>
<div style="margin-top:20px">{nf}</div></div></main></body></html>
''')

# llms.txt
open(os.path.join(OUT, "llms.txt"), "w").write(f"""# 9xADN

> We're building the organism that outlives the models. 9xADN is an open lab for personal artificial life («vida artificial personal»). A 9xADN organism is a digital organism that doesn't wait for orders: it decides on its own what to look at, and its identity, memory, judgement and agenda live outside any AI model. The model is a spare part, not the owner. Read-only by design: it doesn't write, send or run anything and never gets into your accounts. {TB.LLMS_ESTAT[FASE]}

Definition: {C["en"]["defn"]}

Thesis, not a claim yet: most of today's agents depend on a model or a platform for their judgement and decisions, even when some, such as Letta's, keep their memory when the model is swapped; an organism keeps its identity, memory, judgement and agenda outside the model. Two layers: the organism is the product and it is yours; 9xADN is the open lab, and what we learn from all organisms belongs to everyone (published on Signals).

{TB.LLMS[FASE]()}

Every page has a Markdown twin at the same URL plus `index.md`.

## Start here

- [What an organism is]({BASE}/en/index.md): the organism that outlives the models, what works today and what doesn't
- [How an organism works inside]({BASE}/en/how-it-works/index.md): hexagonal architecture, daily cycle in seven steps, why you can trust it, the stack
- [Signals]({BASE}/en/signals/index.md): what we see in research and in our own lab about artificial life, and what changes at 9xADN, dated and sourced; data at {BASE}/dades/signals.json (CC BY 4.0)
- [What is real today]({BASE}/en/status/index.md): done, in progress and planned, dated

## Other languages

- [Català]({BASE}/ca/index.md) · [Com funciona]({BASE}/ca/com-funciona/index.md) · [Signals]({BASE}/ca/signals/index.md) · [Estat]({BASE}/ca/estat/index.md)
- [Español]({BASE}/es/index.md) · [Cómo funciona]({BASE}/es/como-funciona/index.md) · [Signals]({BASE}/es/signals/index.md) · [Estado]({BASE}/es/estado/index.md)

## Optional

- [Privacy notice]({BASE}/en/privacy/)
- [Founder: Albert Garcia Pujadas](https://www.qtorb.com/)
- Contact: hola@9xadn.com
""")
print("OK", OUT)

# MARCA45: cap text públic diu «Xen». Es comprova sobre el que s'ha escrit, no sobre la font.
_mal = [os.path.relpath(os.path.join(d, f), OUT) for d, _, fs in os.walk(OUT) for f in fs if f.endswith((".html", ".md", ".txt", ".json")) and re.search(r"\bXens?\b", open(os.path.join(d, f), encoding="utf-8").read())]
if _mal: sys.exit("MARCA45: encara surt «Xen» a " + ", ".join(sorted(_mal)))
