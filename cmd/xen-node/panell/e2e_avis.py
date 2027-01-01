#!/usr/bin/env python3
"""Avís d'estat d'Inici i Memòria: pantalles A-H, lectura per organisme i EN/CA/ES.
Ús: python3 cmd/xen-node/panell/e2e_avis.py /tmp/xn [carpeta-captures]
Dades sintètiques. No forma part del binari.
"""
import json, os, subprocess, sys, tempfile, time, urllib.request
from playwright.sync_api import sync_playwright

BIN = sys.argv[1] if len(sys.argv) > 1 else "/tmp/xn"
CAP = sys.argv[2] if len(sys.argv) > 2 else ""
errors = []

def salta_benvinguda(url):
    try:
        api(url, "/api/installacio/sense", {})
    except Exception:
        pass

def cal(cond, msg):
    print(("  ok   " if cond else "  FALLA"), msg)
    if not cond:
        errors.append(msg)

def api(url, path, body=None):
    data = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request(url.rstrip("/") + path, data=data, method="GET" if body is None else "POST")
    if body is not None:
        req.add_header("Content-Type", "application/json")
        req.add_header("Origin", url.rstrip("/"))
    with urllib.request.urlopen(req) as r:
        return json.loads(r.read().decode())

def arrenca(claude=True):
    home = tempfile.mkdtemp(prefix="xn-avis-")
    dades = os.path.join(home, "dades")
    if claude:
        os.makedirs(os.path.join(home, ".config/Claude"), exist_ok=True)
        with open(os.path.join(home, ".config/Claude/claude_desktop_config.json"), "w") as f:
            f.write('{"mcpServers":{}}')
    env = os.environ.copy()
    env.update(HOME=home, XEN_NODE_DADES=dades, XEN_NODE_SENSE_NAVEGADOR="1", BROWSER="true", DISPLAY="", DO_NOT_TRACK="1")
    proc = subprocess.Popen([BIN], env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    url = ""
    t0 = time.time()
    while time.time() - t0 < 12:
        line = proc.stdout.readline()
        if "http://" in line:
            url = line.strip().split()[-1].rstrip(".")
            if not url.endswith("/"):
                url += "/"
            break
    if not url:
        proc.kill()
        raise RuntimeError("el panell no ha arrencat")
    salta_benvinguda(url)
    return proc, url, home, env

def mcp(home, env, nom, crides):
    f = ".config/Claude/claude_desktop_config.json" if "claude" in nom else ".cursor/mcp.json"
    s = json.load(open(os.path.join(home, f)))["mcpServers"]["9xadn"]
    q = subprocess.Popen([s["command"], *s.get("args", [])], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=env, text=True)
    def envia(i, method, params):
        q.stdin.write(json.dumps({"jsonrpc": "2.0", **({"id": i} if i else {}), "method": method, "params": params}) + "\n")
        q.stdin.flush()
    def rep(i):
        t0 = time.time()
        while time.time() - t0 < 10:
            line = q.stdout.readline()
            if not line:
                break
            j = json.loads(line)
            if j.get("id") == i:
                return j
        raise RuntimeError("sense resposta MCP")
    envia(1, "initialize", {"protocolVersion": "2025-06-18", "capabilities": {}, "clientInfo": {"name": nom, "version": "1"}})
    rep(1)
    envia(0, "notifications/initialized", {})
    out, n = [], 2
    for name, args in crides:
        envia(n, "tools/call", {"name": name, "arguments": args})
        out.append(rep(n)); n += 1
    q.stdin.close()
    try:
        q.wait(timeout=5)
    except Exception:
        q.kill()
    return out

def foto(page, nom):
    if not CAP:
        return
    os.makedirs(CAP, exist_ok=True)
    page.evaluate("window.scrollTo(0,0)")
    page.wait_for_timeout(3200)
    page.screenshot(path=os.path.join(CAP, nom + ".png"), full_page=True)

def text_avis(page):
    page.wait_for_selector("#avis-estat", timeout=12000)
    return page.locator("#avis-estat").inner_text()

def u16(s):
    return len(s.encode("utf-16-le")) // 2

def secret_fora(page, secret):
    avis = page.locator("#avis-estat").inner_text()
    html = page.locator("#avis-estat").inner_html()
    magatzem = page.evaluate("() => JSON.stringify(localStorage)")
    return secret not in avis and secret not in html and secret not in magatzem

def desa_nota(page, titol, cos):
    if page.locator("#e-x").count() == 0:
        page.click("button:has-text('Nova nota')")
        page.wait_for_selector("#e-x")
    page.fill("#e-ti", titol)
    page.fill("#e-x", cos)
    page.click(".edit button:has-text('Desa')")
    page.wait_for_selector("button:has-text('Edita el fragment')", timeout=8000)

TEXT_TIRA = {
    "ca": {"done": "Fet", "now": "Ara", "pick": "Tria què farà l’organisme", "copy": "Copia la pregunta", "paste": "Enganxa-la a ", "connect": "Connecta ", "install": "Instal·la", "optional": "opcional", "name": "Passos"},
    "es": {"done": "Hecho", "now": "Ahora", "pick": "Elige qué hará el organismo", "copy": "Copia la pregunta", "paste": "Pégala en ", "connect": "Conecta ", "install": "Instala", "optional": "opcional", "name": "Pasos"},
    "en": {"done": "Done", "now": "Now", "pick": "Choose what the organism will do", "copy": "Copy the question", "paste": "Paste it into ", "connect": "Connect ", "install": "Install", "optional": "optional", "name": "Steps"},
}

def llegeix_tira(page):
    return page.evaluate("""() => {
      const ol = document.querySelector('#avis-passos');
      if (!ol) return null;
      return {
        name: ol.getAttribute('aria-label'),
        tag: ol.tagName,
        items: [...ol.querySelectorAll(':scope > li')].map(li => ({
          text: li.innerText,
          current: li.getAttribute('aria-current'),
          cls: li.className,
          tick: li.innerText.includes('✓'),
          button: li.querySelector('button') !== null,
          cursor: getComputedStyle(li).cursor,
        })),
      };
    }""")

def comprova_tira(page, lang, esperat, ia, msg):
    tira = llegeix_tira(page)
    tx = TEXT_TIRA[lang]
    cal(tira is not None and tira["tag"] == "OL" and tira["name"] == tx["name"], msg + ": llista ordenada amb nom")
    if not tira:
        return
    if len(tira["items"]) == 5 and len(esperat) == 4:
        esperat = ["opcional"] + list(esperat)
    cal(len(tira["items"]) == len(esperat), msg + ": nombre de passos")
    noms = []
    for i, pas in enumerate(esperat):
        estat = pas[0] if isinstance(pas, tuple) else pas
        mena = pas[1] if isinstance(pas, tuple) else ""
        if len(esperat) == 5 and i == 0:
            noms.append(tx["install"])
        elif mena == "connect" or (not mena and i == len(esperat) - 3):
            noms.append(tx["connect"] + ia)
        elif mena == "paste" or i == len(esperat) - 1:
            noms.append(tx["paste"] + ia)
        elif mena == "copy" or i == len(esperat) - 2:
            noms.append(tx["copy"])
        else:
            noms.append(tx["pick"])
    for i, pas in enumerate(esperat):
        estat = pas[0] if isinstance(pas, tuple) else pas
        if i >= len(tira["items"]):
            break
        item = tira["items"][i]
        cal(noms[i] in item["text"], msg + ": text del pas " + str(i + 1))
        cal(not item["button"] and item["cursor"] != "pointer", msg + ": el pas " + str(i + 1) + " no és un botó")
        if estat == "fet":
            cal(item["tick"] and tx["done"] in item["text"] and item["current"] is None, msg + ": pas " + str(i + 1) + " fet")
        elif estat == "ara":
            cal((not item["tick"]) and tx["now"] in item["text"] and item["current"] == "step", msg + ": pas " + str(i + 1) + " actual")
        elif estat == "opcional":
            cal(tx["optional"] in item["text"] and item["current"] is None, msg + ": pas " + str(i + 1) + " opcional")
        else:
            cal((not item["tick"]) and tx["now"] not in item["text"] and tx["done"] not in item["text"] and item["current"] is None, msg + ": pas " + str(i + 1) + " pendent")

def tira_en_idiomes(page, esperat, ia, msg):
    for lang in ("ca", "es", "en"):
        page.click('button[data-a="llengua"][data-v="%s"]' % lang)
        page.wait_for_timeout(80)
        if esperat is None:
            sense_tira(page, msg + " " + lang)
        else:
            comprova_tira(page, lang, esperat, ia, msg + " " + lang)

def sense_tira(page, msg):
    cal(page.locator("#avis-passos").count() == 0, msg + ": sense tira de passos")

def cap_desbordament(page, msg):
    mal = page.evaluate("""() => {
      const ample = document.documentElement.clientWidth;
      if (document.documentElement.scrollWidth > ample + 1) return 'pagina';
      for (const sel of ['#avis-passos', '#avis-estat', 'header']) {
        const el = document.querySelector(sel);
        if (!el) continue;
        const r = el.getBoundingClientRect();
        if (r.right > ample + 1 || r.left < -1) return sel;
        if (el.scrollWidth > el.clientWidth + 1) return sel + ' interior';
      }
      return '';
    }""")
    cal(mal == "", msg + ": res tallat ni desbordat" + ((" (" + mal + ")") if mal else ""))

def seleccio(page, camp):
    return page.eval_on_selector(camp, "e => [e.selectionStart, e.selectionEnd, e.value]")

def obre(p, url, lang, mida):
    ctx = p.chromium.launch().new_context(viewport=mida, locale="ca-ES", permissions=["clipboard-read", "clipboard-write"])
    ctx.add_init_script("l => { localStorage.setItem('9xadn_lang', l); localStorage.setItem('9xadn_onboarding_completed','1'); }", lang)
    page = ctx.new_page()
    page.goto(url + "?lang=" + lang)
    page.wait_for_selector("#avis-estat, h1", timeout=15000)
    return ctx, page

def prepara(url, notes=1, regles=2, connecta=True, nom="Projecte d'exemple"):
    api(url, "/api/onboarding", {"accio": "salta"})
    creat = api(url, "/api/organismes", {"plantilla_id": "personal", "idioma": "ca"})
    oid = creat["id"]
    api(url, "/api/organismes/edita", {"id": oid, "nom": nom})
    orgs = api(url, "/api/organismes")
    org = next(o for o in orgs["organismes"] if o["id"] == oid)
    while len(org.get("regles_humanes") or []) < regles:
        api(url, "/api/organismes/regles", {"organisme": oid, "accio": "crea", "regla": "Regla de prova %d." % (len(org.get("regles_humanes") or []) + 1)})
        orgs = api(url, "/api/organismes")
        org = next(o for o in orgs["organismes"] if o["id"] == oid)
    while len(org.get("regles_humanes") or []) > regles:
        rid = org["regles_humanes"][-1]["id"]
        api(url, "/api/organismes/regles", {"organisme": oid, "accio": "esborra", "id": rid})
        orgs = api(url, "/api/organismes")
        org = next(o for o in orgs["organismes"] if o["id"] == oid)
    if notes:
        api(url, "/api/memoria", {"accio": "crea", "clau": "Objectiu del projecte", "valor": "Tenir les notes i les regles a punt."})
    if connecta:
        api(url, "/api/mcp/connecta", {"client": "claude"})
    return oid

def main():
    procs = []
    try:
        _main(procs)
    finally:
        for proc in procs:
            if proc.poll() is None:
                proc.terminate()
                try:
                    proc.wait(timeout=4)
                except Exception:
                    proc.kill()

def _main(procs):
    with sync_playwright() as p:
        b = p.chromium.launch()
        ORD = {"width": 1280, "height": 860}
        MOB = {"width": 390, "height": 844}

        print("A/B/C i lectura")
        proc, url, home, env = arrenca(); procs.append(proc)
        prepara(url)
        ctx = b.new_context(viewport=ORD, locale="ca-ES", permissions=["clipboard-read", "clipboard-write"])
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
        page = ctx.new_page(); page.goto(url + "?lang=ca"); page.wait_for_selector("#avis-estat")
        tx = text_avis(page)
        cal("Claude està connectat." in tx and "Encara no ha llegit res." in tx, "A: connectat i encara sense lectura")
        comprova_tira(page, "ca", ["fet", "fet", "ara", "pendent"], "Claude", "A")
        cal(page.locator("#cont .avis-files").count() == 0, "A: Inici ja no repeteix les files de Memòria")
        cal(page.locator(".org-nou.pri").count() == 0 and page.locator(".org-nou.sec").count() == 1, "A: Nou organisme és secundari")
        cal("copia la pregunta" in tx and "Claude" in tx, "A: següent pas honest")
        cal("entén" not in tx and "ja ho sap" not in tx, "A: no diu que la IA ho entén")
        cal(page.locator("#avis-estat [role=status], #avis-estat").count() >= 1, "role=status")
        cal(page.locator("#avis-estat").get_attribute("role") == "status", "l'avís és role=status")
        src = open(os.path.join(os.path.dirname(__file__), "nou", "app.js"), encoding="utf-8").read()
        cos = src.split("function campSecret", 1)[1].split("function mapaTrim", 1)[0]
        cal("Object.hasOwn" in cos, "campSecret usa Object.hasOwn")
        cal(page.locator("#cont button.pri").count() == 1, "A: un sol botó primari a Inici")
        foto(page, "after-A-inici-1280")
        page.click('nav button:has-text("Memòria")'); page.wait_for_selector("#avis-estat")
        foto(page, "after-A-memoria-1280")
        page.click("#avis-estat button.pri")
        page.wait_for_timeout(200)
        tx = text_avis(page)
        cal("Ara enganxa-la a Claude i envia-la" in tx and "porta-retalls" in tx, "B: el títol és la feina de l'usuari i diu que és al porta-retalls")
        cal("Pregunta copiada" not in tx, "B: ja no diu «Pregunta copiada» com si tot estigués fet")
        page.reload(); page.wait_for_selector("#avis-estat")
        cal("Ara enganxa-la a Claude i envia-la" in text_avis(page), "B: recarregar el panell no torna al pas 4")
        comprova_tira(page, "ca", ["fet", "fet", "fet", "ara"], "Claude", "B")
        tira_en_idiomes(page, ["fet", "fet", "fet", "ara"], "Claude", "B")
        page.click('button[data-a="llengua"][data-v="ca"]')
        cal(not llegeix_tira(page)["items"][-1]["tick"], "B: copiar no marca la lectura")
        cap = page.locator("header").inner_text()
        cal(cap.count("Claude") == 1 and "Esperant" not in cap, "B: la capçalera diu les IA connectades una sola vegada: " + cap.replace("\n", " | "))
        foto(page, "after-B-memoria-1280")
        page.set_viewport_size(MOB); foto(page, "after-B-memoria-390"); page.set_viewport_size(ORD)
        mcp(home, env, "claude-ai", [("9x_memoria_llegeix", {})])
        page.wait_for_selector("#avis-estat >> text=ha llegit", timeout=8000)
        tx = text_avis(page)
        cal("Claude ha llegit" in tx, "C: lectura registrada d'aquest organisme")
        cal("Tots els passos fets" in page.locator("body").inner_text(), "C: tots els passos fets")
        comprova_tira(page, "ca", ["fet", "fet", "fet", "fet"], "Claude", "C")
        tira_en_idiomes(page, ["fet", "fet", "fet", "fet"], "Claude", "C")
        page.click('button[data-a="llengua"][data-v="ca"]')
        foto(page, "after-C-projecte-memoria-1280")
        page.set_viewport_size(MOB); foto(page, "after-C-projecte-memoria-390")
        page.set_viewport_size(ORD)
        cal(tx.count("tancar") == 1 and "Ja pots tancar aquesta pestanya." in tx, "C: al navegador, tancar es diu una sola vegada")
        cal(page.locator("#via .via-cta").count() == 0, "C: el recorregut no competeix amb un botó destacat")
        cal(page.locator("#avis-estat button.pri").inner_text() == "Copia un primer encàrrec", "C: el primari és copiar l'encàrrec")
        foto(page, "after-C-memoria-1280")
        page.click('nav button:has-text("Inici")'); page.wait_for_selector("#avis-estat")
        foto(page, "after-C-inici-1280")
        api(url, "/api/memoria", {"accio": "crea", "clau": "Nota arxivada", "valor": "Una nota antiga."})
        api(url, "/api/memoria", {"accio": "edita", "clau": "Nota arxivada", "tier": "archive"})
        mcp(home, env, "claude-ai", [("9x_memoria_llegeix", {})])
        page.wait_for_selector("#avis-estat >> text=Claude ha llegit les regles i les notes.", timeout=8000)
        tx = text_avis(page)
        cal("Claude ha llegit les regles i les notes actives." not in tx, "C arxiu: no diu notes actives")
        cal("Claude ha llegit les regles i les notes." in tx, "C arxiu: diu regles i notes")
        for lang, esperat in (
            ("en", "✓ Claude has read the rules and the notes."),
            ("ca", "✓ Claude ha llegit les regles i les notes."),
            ("es", "✓ Claude ha leído las reglas y las notas."),
        ):
            page.click('button[data-a="llengua"][data-v="%s"]' % lang)
            page.wait_for_timeout(80)
            cal(esperat in text_avis(page), "C arxiu: text senzill en " + lang)
        page.click('button[data-a="llengua"][data-v="ca"]')
        cal("ha llegit el projecte" not in tx, "C arxiu: no diu que ha llegit el projecte")
        page.click('nav button:has-text("Memòria")'); page.wait_for_selector("#avis-estat")
        foto(page, "after-C-arxiu-memoria-1280")
        page.set_viewport_size(MOB); foto(page, "after-C-arxiu-memoria-390")
        page.set_viewport_size(ORD)
        api(url, "/api/memoria", {"accio": "crea", "clau": "Canvi nou", "valor": "Una nota posterior."})
        page.wait_for_selector("#avis-estat >> text=copia la pregunta", timeout=8000)
        cal("Claude ha llegit" not in text_avis(page), "una edició nova torna a A")
        cal("Claude està connectat." in text_avis(page), "després de l'edició torna a l'estat connectat pendent de lectura")
        comprova_tira(page, "ca", ["fet", "fet", "ara", "pendent"], "Claude", "lectura caducada")
        cal(not llegeix_tira(page)["items"][-1]["tick"], "lectura caducada: el pas d'enganxar perd el vistiplau")
        ctx.close()

        print("un altre organisme no compta")
        altre = api(url, "/api/organismes", {"plantilla_id": "personal", "idioma": "ca"})["id"]
        api(url, "/api/organismes/actiu", {"id": altre})
        mcp(home, env, "claude-ai", [("9x_memoria_llegeix", {"organisme": altre})])
        api(url, "/api/organismes/actiu", {"id": "personal"})
        ctx = b.new_context(viewport=ORD, locale="ca-ES")
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
        page = ctx.new_page(); page.goto(url + "?lang=ca"); page.wait_for_selector("#avis-estat")
        cal("Claude ha llegit" not in text_avis(page), "la lectura d'un altre organisme no posa C")
        ctx.close(); proc.terminate()

        print("E buit")
        proc, url, home, env = arrenca(); procs.append(proc)
        prepara(url, notes=0, regles=0, connecta=False)
        ctx = b.new_context(viewport=ORD, locale="ca-ES")
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
        page = ctx.new_page(); page.goto(url + "?lang=ca"); page.wait_for_selector("#avis-estat")
        tx = text_avis(page)
        cal("Connecta Claude" in tx, "E: sense IA, el pas següent és connectar")
        comprova_tira(page, "ca", ["fet", ("ara", "connect"), ("pendent", "copy"), ("pendent", "paste")], "Claude", "E sense IA")
        tira_en_idiomes(page, ["fet", ("ara", "connect"), ("pendent", "copy"), ("pendent", "paste")], "Claude", "E")
        page.click('button[data-a="llengua"][data-v="ca"]')
        foto(page, "after-E-inici-1280")
        ctx.close(); proc.terminate()

        print("E amb IA")
        proc, url, home, env = arrenca(); procs.append(proc)
        prepara(url, notes=0, regles=0, connecta=True)
        ctx = b.new_context(viewport=ORD, locale="ca-ES")
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
        page = ctx.new_page(); page.goto(url + "?lang=ca"); page.wait_for_selector("#avis-estat")
        comprova_tira(page, "ca", ["fet", "fet", "ara", "pendent"], "Claude", "E amb IA")
        ctx.close(); proc.terminate()

        print("F sense IA")
        proc, url, home, env = arrenca(); procs.append(proc)
        prepara(url, connecta=False)
        ctx = b.new_context(viewport=ORD, locale="ca-ES")
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
        page = ctx.new_page(); page.goto(url + "?lang=ca"); page.wait_for_selector("#avis-estat")
        tx = text_avis(page)
        cal("organisme està creat" in tx and "cap IA" in tx, "F: organisme creat sense IA")
        cal("Connecta Claude" in tx, "F: connectar la primera")
        comprova_tira(page, "ca", ["fet", ("ara", "connect"), ("pendent", "copy"), ("pendent", "paste")], "Claude", "F")
        tira_en_idiomes(page, ["fet", ("ara", "connect"), ("pendent", "copy"), ("pendent", "paste")], "Claude", "F")
        page.click('button[data-a="llengua"][data-v="ca"]')
        for ample, alt in [(390, 844), (768, 1024), (1280, 860)]:
            page.set_viewport_size({"width": ample, "height": alt})
            page.wait_for_timeout(80)
            cap_desbordament(page, "F ca %d" % ample)
        page.set_viewport_size(ORD)
        foto(page, "after-F-inici-1280")
        page.set_viewport_size(MOB); foto(page, "after-F-inici-390"); page.set_viewport_size(ORD)
        ctx.close(); proc.terminate()

        print("D secret")
        proc, url, home, env = arrenca(); procs.append(proc)
        prepara(url, connecta=False)
        ctx = b.new_context(viewport=ORD, locale="ca-ES")
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
        page = ctx.new_page(); page.goto(url + "?lang=ca#memoria"); page.wait_for_selector("#avis-estat")
        secret = "ghp_" + "abcdefghijklmnopQRSTUV"
        desa_nota(page, "Clau de prova", secret)
        tx = text_avis(page)
        cal("El teu text no s’ha perdut." in tx, "D: el text no s'ha perdut")
        cal(page.locator("#avis-passos li").count() == 2, "D: el formulari té dos passos")
        cal("Desa-la" in page.locator("#avis-passos").inner_text() or "Desa" in page.locator("#avis-passos").inner_text(), "D: el pas de desar és el actual")
        foto(page, "after-D-memoria-1280")
        page.set_viewport_size(MOB); foto(page, "after-D-memoria-390"); page.set_viewport_size(ORD)
        for lang in ("es", "en"):
            page.click('button[data-a="llengua"][data-v="%s"]' % lang)
            page.wait_for_timeout(80)
            if page.locator(".edit button[data-a='cancel']").count():
                page.click(".edit button[data-a='cancel']")
                page.wait_for_timeout(80)
            if page.locator("#e-x").count() == 0:
                page.click("button:has-text('Nova nota'), button:has-text('New note'), button:has-text('Nueva nota')")
                page.wait_for_selector("#e-x")
            page.fill("#e-ti", "Clau de prova")
            page.fill("#e-x", secret)
            page.click(".edit button:has-text('Desa'), .edit button:has-text('Save'), .edit button:has-text('Guardar')")
            page.wait_for_function("() => /Edita el fragment|Edit the fragment|Edita el fragmento/.test(document.body.innerText)", timeout=8000)
            cal(page.locator("#avis-passos li").count() == 2, "D " + lang + ": dos passos del formulari")
        page.click('button[data-a="llengua"][data-v="ca"]')
        cal("No és cap clau" not in tx, "D: sense l'enllaç d'excepció")
        cal(page.input_value("#e-x").startswith("ghp_"), "D: el camp conserva el text")
        cal(secret_fora(page, secret), "D: el secret sencer no surt de l'avís ni de localStorage")
        page.set_viewport_size(MOB)
        boto = page.locator(".cap button:has-text('Nova nota')").bounding_box()
        cal(boto and boto["height"] < 52, "390: + Nova nota no es parteix")
        ctx.close()

        print("D fragment i selecció")
        ctx = b.new_context(viewport=ORD, locale="ca-ES")
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
        page = ctx.new_page(); page.goto(url + "?lang=ca#memoria"); page.wait_for_selector("#avis-estat")
        clau = "ghp_" + ("A1b2" * 9)
        casos = [
            ("cos", "Nota amb clau", "  Nota café 😀 " + clau, "#e-x"),
            ("titol", "  Títol 😀 " + clau, "Cos de la nota sense clau.", "#e-ti"),
            ("url", "Adreça de prova", "  Enllaç: https://usuari:contrasenya@exemple.test/cami", "#e-x"),
        ]
        amb_fragment = None
        for nom, titol, cos, camp in casos:
            desa_nota(page, titol, cos)
            tx = text_avis(page)
            frag = page.locator("#avis-estat .avis-frag")
            if amb_fragment is None:
                amb_fragment = frag.count() == 1
            if amb_fragment:
                cal(frag.count() == 1 and frag.inner_text() != "", "D %s: mostra el fragment emmascarat" % nom)
                cal(clau not in tx and "contrasenya" not in tx, "D %s: l'avís no porta el secret sencer" % nom)
                cal(secret_fora(page, clau) and secret_fora(page, "contrasenya"), "D %s: secret fora de l'avís i de localStorage" % nom)
                page.click("button:has-text('Edita el fragment')")
                page.wait_for_timeout(150)
                ini, fi, valor = seleccio(page, camp)
                if nom != "url":
                    brut = titol if camp == "#e-ti" else cos
                    pos = brut.find(clau)
                    cal(pos >= 0 and ini == u16(brut[:pos]) and fi == u16(brut[:pos]) + u16(clau), "D %s: selecciona exactament la clau" % nom)
                if nom == "url":
                    triat = valor[ini:fi]
                    cal(triat == "https://usuari:contrasenya@exemple.test", "D url: selecciona la URL detectada, amb l'espai inicial compensat")
                    cal(frag.inner_text() == "usuari:…@exemple.test", "D url: el fragment amaga la contrasenya")
                cal(page.evaluate("() => document.activeElement && document.activeElement.id") == camp[1:], "D %s: el focus és al camp" % nom)
                if nom == "cos":
                    foto(page, "after-D-fragment-merge333-1280")
                    page.set_viewport_size(MOB)
                    foto(page, "after-D-fragment-merge333-390")
                    page.set_viewport_size(ORD)
            else:
                cal("Aquest fragment sembla una clau" not in tx, "D %s: sense camps de fragment, missatge genèric" % nom)
                page.click("button:has-text('Edita el fragment')")
                page.wait_for_timeout(150)
                cal(page.evaluate("() => document.activeElement && ['e-x','e-ti','e-r','e-pr'].includes(document.activeElement.id)"), "D %s: sense posició, enfoca el camp" % nom)
            page.click(".edit button:has-text('Cancel·la')")
            page.wait_for_timeout(150)
        ctx.close(); proc.terminate()

        print("G pendent")
        proc, url, home, env = arrenca(); procs.append(proc)
        oid = prepara(url)
        api(url, "/api/memoria", {"accio": "edita", "clau": "Objectiu del projecte", "nomes_lectura": True})
        mcp(home, env, "claude-ai", [("9x_accio_proposa", {"agent": "claude", "accio": "canvi", "resum": "Canviar l'objectiu", "recurs": "Objectiu del projecte", "organisme": oid})])
        ctx = b.new_context(viewport=ORD, locale="ca-ES")
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
        page = ctx.new_page(); page.goto(url + "?lang=ca"); page.wait_for_selector("#avis-estat")
        tx = text_avis(page)
        cal("demana permís" in tx and "Revisa la petició" in tx, "G: pendent d'aprovació")
        cal("No queda res pendent" not in tx, "G: no diu que no queda res pendent")
        cal("objectiu" in tx.lower() and "nota" not in tx.lower(), "G: descriu l'objectiu, no una nota")
        cal(page.locator("#avis-passos li").count() == 2, "G: mira la petició i decideix")
        cal("Revisa la petició" in tx, "G: acció de revisar")
        page.click('button[data-a="llengua"][data-v="ca"]')
        foto(page, "after-G-inici-1280")
        page.set_viewport_size(MOB); foto(page, "after-G-inici-390"); page.set_viewport_size(ORD)
        ctx.close(); proc.terminate()

        print("G agent desconegut")
        proc, url, home, env = arrenca(); procs.append(proc)
        oid = prepara(url)
        mcp(home, env, "claude-ai", [("9x_accio_proposa", {"agent": "un-altre", "accio": "canvi", "resum": "Canviar una nota", "recurs": "Nota que no existeix", "organisme": oid})])
        ctx = b.new_context(viewport=ORD, locale="ca-ES")
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
        page = ctx.new_page(); page.goto(url + "?lang=ca"); page.wait_for_selector("#avis-estat")
        tx = text_avis(page)
        cal("Les teves IA" in tx and "Grok Build" not in tx, "G: un agent desconegut no es diu Grok Build")
        cal("Vol canviar una nota" not in tx, "G: una nota inexistent no es descriu com a nota")
        ctx.close(); proc.terminate()

        print("H aturat")
        proc, url, home, env = arrenca(); procs.append(proc)
        prepara(url)
        api(url, "/api/atura-tot", {})
        ctx = b.new_context(viewport=ORD, locale="ca-ES")
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
        page = ctx.new_page(); page.goto(url + "?lang=ca"); page.wait_for_selector("#avis-estat")
        tx = text_avis(page)
        cal("Tot està aturat." in tx and "Pots tancar" in tx, "H: aturat, es pot tancar")
        cal("Torna-ho a engegar" in tx, "H: acció per reprendre")
        cal(page.locator("#avis-estat button.pri").count() == 0, "H: sense botó primari inventat")
        sense_tira(page, "H")
        tira_en_idiomes(page, None, "Claude", "H")
        page.click('button[data-a="llengua"][data-v="ca"]')
        foto(page, "after-H-inici-1280")
        ctx.close(); proc.terminate()

        print("mides i idiomes")
        proc, url, home, env = arrenca(); procs.append(proc)
        prepara(url)
        for lang, espera in [("en", "Claude is connected."), ("ca", "Claude està connectat."), ("es", "Claude está conectado.")]:
            ctx = b.new_context(viewport=ORD, locale="ca-ES")
            ctx.add_init_script("localStorage.setItem('9xadn_lang','%s'); localStorage.setItem('9xadn_onboarding_completed','1');" % lang)
            page = ctx.new_page(); page.goto(url + "?lang=" + lang); page.wait_for_selector("#avis-estat")
            cal(espera in text_avis(page), "idioma " + lang)
            comprova_tira(page, lang, ["fet", "fet", "ara", "pendent"], "Claude", "A " + lang)
            for ample, alt in [(390, 844), (768, 1024), (1280, 860)]:
                page.set_viewport_size({"width": ample, "height": alt})
                page.wait_for_timeout(100)
                cap_desbordament(page, "A %s %d" % (lang, ample))
            ctx.close()
        ctx = b.new_context(viewport=MOB, locale="ca-ES")
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
        page = ctx.new_page(); page.goto(url + "?lang=ca"); page.wait_for_selector("#avis-estat")
        cal(page.locator("#avis-estat").bounding_box()["y"] < 844, "390: l'avís es veu sense desplaçar")
        cal(page.evaluate("document.querySelector('header').scrollWidth <= document.querySelector('header').clientWidth + 1"), "390: la capçalera no es parteix")
        foto(page, "after-A-inici-390"); page.click(".menu-mob"); page.click('nav button:has-text("Memòria")')
        page.wait_for_selector("h1:has-text('Memòria')")
        foto(page, "after-A-memoria-390")
        cal(page.locator(".avis-files").count() == 0, "Memòria no repeteix les files de regles i notes")
        mcp(home, env, "claude-ai", [("9x_memoria_llegeix", {})])
        page.wait_for_selector("#avis-estat >> text=ha llegit", timeout=8000)
        foto(page, "after-C-memoria-390"); page.click(".menu-mob"); page.click('nav button:has-text("Inici")'); foto(page, "after-C-inici-390")
        ctx.close()

        ctx = b.new_context(viewport=ORD, locale="ca-ES")
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
        page = ctx.new_page()
        page.route("**/api/avis-lectura", lambda route: route.fulfill(status=200, content_type="application/json", body='{"organisme_id":"un-altre","ultima_modificacio":"2026-12-30T12:00:00Z","clients":{"claude":{"quan":"2026-12-30T12:01:00Z","completa":true,"conegut":true}}}'))
        page.goto(url + "?lang=ca"); page.wait_for_selector("#avis-estat")
        cal("Claude ha llegit" not in text_avis(page), "L3: si l'id de l'avís no és el de la pantalla, no hi ha lectura")
        page.unroute("**/api/avis-lectura")
        page.route("**/api/windows", lambda route: route.fulfill(status=200, content_type="application/json", body='{"windows":true,"finestra_propia":true}'))
        page.goto(url + "?lang=ca"); page.wait_for_selector("#avis-estat")
        tx = text_avis(page)
        cal("Tanca" in tx and "pestanya" not in tx, "C finestra: el botó Tanca amaga la finestra")
        foto(page, "after-C-finestra-1280")
        ctx.close(); proc.terminate()
        b.close()

    if errors:
        print("FALLADES:", len(errors))
        sys.exit(1)
    print("tot bé")

if __name__ == "__main__":
    main()
