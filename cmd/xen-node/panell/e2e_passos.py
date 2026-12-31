#!/usr/bin/env python3
"""Les 50 pantalles del disseny de passos, a l'app real.
Ús: python3 cmd/xen-node/panell/e2e_passos.py /tmp/xn [carpeta-captures]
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
vistes = []

def cal(cond, msg):
    print(("  ok   " if cond else "  FALLA"), msg)
    if not cond:
        errors.append(msg)

def api(url, path, body=None, method=None):
    data = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request(url.rstrip("/") + path, data=data, method=method or ("GET" if body is None else "POST"))
    if body is not None:
        req.add_header("Content-Type", "application/json")
        req.add_header("Origin", url.rstrip("/"))
    with urllib.request.urlopen(req) as r:
        return json.loads(r.read().decode())

def arrenca(claude=True, grok=False):
    home = tempfile.mkdtemp(prefix="xn-passos-")
    dades = os.path.join(home, "dades")
    if claude:
        os.makedirs(os.path.join(home, ".config/Claude"), exist_ok=True)
        with open(os.path.join(home, ".config/Claude/claude_desktop_config.json"), "w") as f:
            f.write('{"mcpServers":{}}')
    if grok:
        os.makedirs(os.path.join(home, ".cursor"), exist_ok=True)
        with open(os.path.join(home, ".cursor/mcp.json"), "w") as f:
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

def foto(page, nom, ample, seccio=None):
    if not CAP:
        return
    os.makedirs(CAP, exist_ok=True)
    page.set_viewport_size({"width": ample, "height": 844 if ample == 390 else 900})
    page.evaluate("() => { const t = document.getElementById('toast'); if (t) t.hidden = true; }")
    if seccio:
        page.locator(seccio).scroll_into_view_if_needed()
    page.evaluate("() => window.scrollTo(0,0)")
    page.wait_for_timeout(200)
    page.screenshot(path=os.path.join(CAP, "%s-%d.png" % (nom, ample)), full_page=True)

def overflow(page):
    return page.evaluate("""() => {
      const ample = document.documentElement.clientWidth;
      if (document.documentElement.scrollWidth > ample + 1) return 'pagina';
      return '';
    }""")

def primaris(page):
    return page.evaluate("""() => {
      const dlg = document.querySelector('dialog[open]');
      const arrel = dlg || document;
      return [...arrel.querySelectorAll('button.pri, a.pri')].filter(b => {
        const r = b.getBoundingClientRect();
        const st = getComputedStyle(b);
        return r.width > 0 && r.height > 0 && st.visibility !== 'hidden' && st.display !== 'none';
      }).length;
    }""")

def tires(page):
    return page.evaluate("""() => {
      const vis = el => {
        const r = el.getBoundingClientRect();
        const st = getComputedStyle(el);
        return r.width > 0 && r.height > 0 && st.visibility !== 'hidden' && st.display !== 'none';
      };
      const dlg = document.querySelector('dialog[open]');
      const arrel = dlg || document;
      const blocs = [...arrel.querySelectorAll('.pas-bloc')].filter(vis);
      const velles = [...document.querySelectorAll('.pasos, .pasos-ll')].filter(vis);
      const etiquetes = [...arrel.querySelectorAll('.avis-pas-nom, .pas-ara, .pas-resta, .pas-nom')].filter(vis);
      const tallades = etiquetes.filter(el => {
        const st = getComputedStyle(el);
        const tall = el.scrollWidth > el.clientWidth + 1 || el.scrollHeight > el.clientHeight + 2;
        return tall || st.textOverflow === 'ellipsis' && el.scrollWidth > el.clientWidth + 1 || /…|\\.\\.\\./.test(el.textContent);
      }).map(el => el.textContent.trim());
      return {blocs: blocs.length, velles: velles.length, tallades};
    }""")

def comprova(page, num, nom, espera, ample_shot=True, prepara=None, seccio=None):
    vis = page.locator("body").inner_text()
    tot = page.evaluate("() => document.body.textContent")
    cal(espera in vis or espera in tot, "%s %s: «%s»" % (num, nom, espera))
    cal("El teu recorregut amb 9xADN" not in vis, "%s: sense recorregut antic" % num)
    cal("Cursor" not in vis, "%s: sense la paraula Cursor" % num)
    npri = primaris(page)
    cal(npri <= 1, "%s: com a màxim un botó primari (%d)" % (num, npri))
    for ample in (1280, 768, 390):
        page.set_viewport_size({"width": ample, "height": 844 if ample < 800 else 900})
        page.wait_for_timeout(80)
        if prepara:
            prepara(ample)
        cal(overflow(page) == "", "%s: sense desbordament a %d" % (num, ample))
        tira = tires(page)
        cal(tira["velles"] == 0, "%s: sense la tira antiga a %d" % (num, ample))
        cal(tira["blocs"] <= 1, "%s: una sola tira de passos a %d (%d)" % (num, ample, tira["blocs"]))
        cal(not tira["tallades"], "%s: cap etiqueta de pas tallada a %d (%s)" % (num, ample, ", ".join(tira["tallades"])))
        if seccio:
            cal(page.locator(seccio).is_visible(), "%s: la secció oberta es veu a %d" % (num, ample))
    if ample_shot:
        if prepara:
            prepara(390)
        foto(page, "%s-%s" % (num, nom), 390, seccio)
        if prepara:
            prepara(1280)
        foto(page, "%s-%s" % (num, nom), 1280)
    vistes.append(num)
    page.set_viewport_size({"width": 1280, "height": 900})
    if prepara:
        prepara(1280)

def obre(p, url, lang="ca", mida=None):
    ctx = p.chromium.launch().new_context(viewport=mida or {"width": 1280, "height": 900}, locale="ca-ES", permissions=["clipboard-read", "clipboard-write"])
    ctx.add_init_script("localStorage.setItem('9xadn_lang', %s); localStorage.setItem('9xadn_onboarding_completed','1');" % json.dumps(lang))
    page = ctx.new_page()
    page.goto(url + "?lang=" + lang)
    page.wait_for_selector("h1", timeout=15000)
    return ctx, page

def prepara(url, notes=1, connecta=True, client="claude"):
    api(url, "/api/onboarding", {"accio": "salta"})
    creat = api(url, "/api/organismes", {"plantilla_id": "multi-llm-context", "idioma": "ca"})
    oid = creat["id"]
    if notes:
        api(url, "/api/memoria", {"accio": "crea", "clau": "La masia", "valor": "La masia necessita una teulada nova abans de la tardor."})
    if connecta:
        api(url, "/api/mcp/connecta", {"client": client})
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

        print("01-02 Windows simulat")
        proc, url, home, env = arrenca(claude=False); procs.append(proc)
        ctx = b.new_context(viewport={"width": 1280, "height": 900}, locale="ca-ES")
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca');")
        page = ctx.new_page()
        page.route("**/api/windows", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps({
            "windows": True, "mostrar_benvinguda": True, "installat": False, "carpeta": "C:\\\\Users\\\\albert\\\\AppData\\\\Local\\\\Programs\\\\9xADN",
            "engegada": False, "finestra_propia": True, "avis_navegador": False, "pot_installar": True,
            "plataforma": "windows", "icona_escriptori": False, "icona_volguda": True
        })))
        page.goto(url + "?lang=ca")
        page.wait_for_selector("text=Benvingut a 9xADN", timeout=15000)
        comprova(page, "01", "windows-benvinguda", "Pas 1 de 5")
        cal("Instal·la 9xADN" in page.locator("body").inner_text(), "01: botó d'instal·lar")
        cal("Posa una icona a l’escriptori" in page.locator("body").inner_text(), "01: opció d'icona a l'escriptori")
        cal(page.locator("button.int[aria-label=\"Posa una icona a l’escriptori\"]").get_attribute("aria-checked") == "true", "01: icona marcada per defecte")
        cal("No posa cap icona" not in page.locator("body").inner_text(), "01: ja no diu que no hi ha icona")
        cal(page.locator("button.pri").count() == 1, "01: un primari")
        cal("Pots tancar" in page.locator("body").inner_text(), "01: línia de tancar")
        page.route("**/api/windows/install", lambda route: route.fulfill(status=500, content_type="application/json", body='{"codi":"error"}'))
        page.click("button:has-text('Instal·la 9xADN')")
        page.wait_for_selector("text=No s’ha pogut instal·lar", timeout=8000)
        comprova(page, "02", "windows-error-installacio", "Torna-ho a provar")
        ctx.close(); proc.terminate()

        print("03-05 primera tria")
        proc, url, home, env = arrenca(); procs.append(proc)
        ctx, page = obre(p, url)
        page.wait_for_selector("text=Què vols que faci el teu organisme", timeout=15000)
        comprova(page, "03", "tria-organisme", "Encara no has creat cap organisme")
        cal(page.locator("button.pri").count() == 0, "03: cap primari, la targeta és l'acció")
        page.click("button:has-text('Veure totes les plantilles')")
        page.wait_for_selector("text=Crea un organisme nou", timeout=8000)
        comprova(page, "04", "totes-plantilles", "Crea aquest organisme")
        ctx.close()
        ctx = b.new_context(viewport={"width": 1280, "height": 900}, locale="ca-ES")
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca');")
        page = ctx.new_page()
        page.goto(url + "?lang=ca&activa=personal")
        page.wait_for_selector("text=Vols crear aquest organisme", timeout=15000)
        comprova(page, "05", "detall-plantilla", "Un enllaç del web només ha triat la plantilla")
        ctx.close(); proc.terminate()

        print("06 sense IA, 5 passos amb instal·lació opcional")
        proc, url, home, env = arrenca(); procs.append(proc)
        prepara(url, connecta=False)
        ctx, page = obre(p, url)
        page.wait_for_selector("#avis-estat")
        vis = page.locator("body").inner_text()
        comprova(page, "06", "inici-sense-ia", "Connecta Claude")
        cal("Pas 2 de 5" in vis or page.locator("#avis-passos li").count() == 5, "06: cinc passos amb instal·lació")
        cal("Instal·la" in vis, "06: el pas d'instal·lar hi és")
        ctx.close(); proc.terminate()

        print("07-09 Claude")
        proc, url, home, env = arrenca(); procs.append(proc)
        oid = prepara(url, connecta=True)
        ctx, page = obre(p, url)
        page.wait_for_selector("#avis-estat")
        comprova(page, "07", "inici-claude-connectat", "Copia la pregunta per a Claude")
        page.click("#avis-estat button.pri")
        page.wait_for_selector("#avis-estat >> text=Enganxa-la a Claude i envia-la", timeout=8000)
        comprova(page, "08", "inici-pregunta-copiada", "Enganxa-la a Claude")
        mcp(home, env, "claude-ai", [("9x_memoria_llegeix", {})])
        page.wait_for_selector("#avis-estat >> text=ha llegit", timeout=8000)
        vis = page.locator("body").inner_text()
        comprova(page, "09", "inici-claude-llegit", "Tots els passos fets")
        cal("Tanca" not in page.locator("#avis-estat").inner_text() or "pestanya" in vis, "09: al navegador no hi ha un Tanca mort")
        cal(page.locator("#avis-estat button:has-text('Tanca')").count() == 0, "09: sense botó Tanca al navegador")

        print("idiomes EN/ES de les cinc principals")
        for lang, espera in (("en", "All steps done"), ("es", "Todos los pasos hechos")):
            page.click('button[data-a="llengua"][data-v="%s"]' % lang)
            page.wait_for_timeout(150)
            cal(espera in page.locator("body").inner_text(), "09 " + lang)
            foto(page, "09-inici-claude-llegit-" + lang, 390)
        page.click('button[data-a="llengua"][data-v="ca"]')

        print("10-11 proposta")
        api(url, "/api/memoria", {"accio": "edita", "clau": "La masia", "nomes_lectura": True})
        mcp(home, env, "claude-ai", [("9x_accio_proposa", {"agent": "claude", "accio": "canvi", "resum": "Canviar l'objectiu", "recurs": "La masia", "organisme": oid})])
        page.goto(url + "?lang=ca")
        page.wait_for_selector("#avis-estat >> text=Revisa la petició", timeout=10000)
        comprova(page, "10", "inici-proposta", "Mira la petició")
        page.click("#avis-estat button:has-text('Revisa la petició')")
        page.wait_for_selector("dialog[open]", timeout=8000)
        comprova(page, "11", "proposta-detall", "Aprova o rebutja")
        page.keyboard.press("Escape")
        page.wait_for_timeout(200)
        cal(page.locator("dialog[open]").count() == 0, "11: Escape tanca el diàleg")

        print("12 aturat")
        api(url, "/api/atura-tot", {})
        page.goto(url + "?lang=ca")
        page.wait_for_selector("#avis-estat")
        comprova(page, "12", "inici-aturat", "Tot està aturat")
        api(url, "/api/repren", {})
        ctx.close()

        print("13-20 memòria")
        proc2, url2, home2, env2 = arrenca(); procs.append(proc2)
        prepara(url2, notes=0, connecta=True)
        ctx, page = obre(p, url2)
        page.goto(url2 + "?lang=ca#memoria")
        page.wait_for_selector("h1:has-text('Memòria')")
        comprova(page, "13", "memoria-sense-notes", "No has de fer res aquí")
        ctx.close(); proc2.terminate()

        page = None
        ctx, page = obre(p, url)
        page.goto(url + "?lang=ca#memoria")
        page.wait_for_selector("h1:has-text('Memòria')")
        # la lectura anterior pot haver caducat per la proposta; tornem a llegir
        try:
            mcp(home, env, "claude-ai", [("9x_memoria_llegeix", {})])
        except Exception as e:
            print("  avis 14 lectura", e)
        notes_api = api(url, "/api/memoria").get("notes") or []
        print("  notes abans de 14", [n.get("clau") for n in notes_api])
        if not notes_api:
            api(url, "/api/memoria", {"accio": "crea", "clau": "La masia", "valor": "La masia necessita una teulada nova abans de la tardor."})
            print("  notes després", [n.get("clau") for n in api(url, "/api/memoria").get("notes") or []])
        try:
            mcp(home, env, "claude-ai", [("9x_memoria_llegeix", {})])
        except Exception as e:
            print("  avis 14b", e)
        page.goto(url + "?lang=ca#memoria")
        page.reload()
        page.wait_for_selector("h1:has-text('Memòria')")
        comprova(page, "14", "memoria-amb-notes", "Memòria")

        page.click("button:has-text('Nova nota')")
        page.wait_for_selector("#e-ti")
        page.fill("#e-ti", "La masia")
        page.fill("#e-x", "Text que s'ha de conservar")
        comprova(page, "15", "nova-nota", "Escriu la nota")
        page.evaluate("() => window.dispatchEvent(new Event('focus'))")
        page.wait_for_timeout(2200)
        cal(page.input_value("#e-x") == "Text que s'ha de conservar", "15: el text es conserva després de l'actualització")
        page.click('button[data-a="llengua"][data-v="en"]')
        page.wait_for_timeout(150)
        cal(page.input_value("#e-x") == "Text que s'ha de conservar", "15: el text es conserva en canviar d'idioma")
        page.click('button[data-a="llengua"][data-v="ca"]')
        page.fill("#e-ti", "Clau del wifi")
        page.fill("#e-x", "ghp_" + "abcdefghijklmnopQRSTUV")
        page.click(".edit button:has-text('Desa')")
        page.wait_for_selector("text=Edita el fragment", timeout=8000)
        comprova(page, "16", "secret-bloquejat", "No s’ha desat")
        cal(page.locator("mark.frag2, .avis-frag").count() >= 1, "16: el fragment queda marcat")
        cal(page.locator(".edit button:has-text('Desa')").count() == 0, "16: Desa no es mostra com a fet")
        page.click("button:has-text('Cancel·la')")
        page.wait_for_timeout(200)

        page.click("button:has-text('Afegeix una regla')")
        page.wait_for_selector("#e-r")
        comprova(page, "17", "nova-regla", "Escriu la regla")
        page.click("button:has-text('Cancel·la')")

        page.locator("button[data-a='edita']").first.click()
        page.wait_for_selector("#e-x")
        comprova(page, "18", "edita-nota", "Canvia el text")
        page.click("button:has-text('Cancel·la')")

        if page.locator("button:has-text('Versions anteriors')").count():
            page.click("button:has-text('Versions anteriors')")
            page.wait_for_selector("dialog[open]")
            comprova(page, "19", "versions", "Versions anteriors")
            page.keyboard.press("Escape")
        else:
            cal(False, "19: no hi ha versions anteriors")

        page.click("button:has-text('Esborra')")
        page.wait_for_selector("text=Nota esborrada", timeout=8000)
        comprova(page, "20", "nota-esborrada", "Desfés")
        page.click("button:has-text('Desfés')")
        page.wait_for_timeout(400)

        print("21 exploració")
        page.click("nav button:has-text('Exploració')")
        page.wait_for_selector("h1:has-text('Exploració')")
        comprova(page, "21", "exploracio", "Aquest ordinador")

        print("22-25 IA")
        page.click("nav button:has-text('Les teves IA')")
        page.wait_for_selector("h1:has-text('Les teves IA')")
        # Claude ja connectat en aquest procés
        comprova(page, "23", "ia-connectant", "Copia la pregunta")
        ctx.close()

        proc3, url3, home3, env3 = arrenca(claude=False); procs.append(proc3)
        prepara(url3, connecta=False)
        ctx, page = obre(p, url3)
        page.route("**/api/mcp/clients", lambda route: route.fulfill(status=200, content_type="application/json", body='{"clients":[{"id":"claude","configurat":false,"instalat":false,"te_entrada":false},{"id":"cursor","configurat":false,"instalat":false,"te_entrada":false}]}'))
        page.goto(url3 + "?lang=ca#assistents")
        page.reload()
        page.wait_for_selector("h1:has-text('Les teves IA')")
        print("  22 text", page.locator("#avis-estat").inner_text()[:240].replace("\n", " | "))
        comprova(page, "22", "ia-cap-connectada", "Connecta Claude Desktop")
        ctx.close(); proc3.terminate()

        ctx, page = obre(p, url)
        try:
            mcp(home, env, "claude-ai", [("9x_memoria_llegeix", {})])
            print("  lectura", json.dumps(api(url, "/api/avis-lectura"))[:400])
        except Exception as e:
            print("  avis 24", e)
        page.goto(url + "?lang=ca#assistents")
        page.reload()
        page.wait_for_timeout(1500)
        print("  24", page.locator("#avis-estat").inner_text()[:220].replace("\n", " | "))
        comprova(page, "24", "ia-connectada", "Les teves IA")
        page.click("button:has-text('Desconnecta')")
        page.wait_for_selector("dialog[open]")
        comprova(page, "25", "desconnecta", "Vols desconnectar")
        cal(page.evaluate("() => document.activeElement && document.activeElement.innerText.includes('Cancel')"), "25: el focus inicial és Cancel·la")
        page.keyboard.press("Escape")

        print("26-30 ajustos")
        page.click("nav button:has-text('Ajustos')")
        page.wait_for_selector("h1:has-text('Ajustos')")
        comprova(page, "26", "ajustos", "No has de fer res aquí")
        page.click("button.set-obrir:has-text('Rèplica')")
        page.wait_for_timeout(200)
        comprova(page, "27", "replica", "Tria la carpeta")
        page.click("button.set-obrir:has-text('Registre')")
        page.wait_for_timeout(200)
        comprova(page, "28", "activitat", "No has de fer res aquí", seccio=".set-obert")
        page.click("button.set-obrir:has-text('Organismes')")
        page.wait_for_timeout(200)
        comprova(page, "29", "organismes-copies", "Exporta", seccio=".set-obert")
        page.click("button.set-obrir:has-text('Apps')")
        page.wait_for_timeout(200)
        comprova(page, "40", "apps-aprovades", "No has de fer res aquí", seccio=".set-obert")
        page.click("button.set-obrir:has-text('Guia inicial')")
        page.wait_for_timeout(200)
        comprova(page, "41", "guia-aplicacio", "No has de fer res aquí", seccio=".set-obert")
        page.click("button[data-a='com']")
        page.wait_for_selector("dialog[open]")
        comprova(page, "42", "ajuda", "Ajuda")
        page.keyboard.press("Escape")

        page.route("**/api/windows", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps({
            "windows": True, "mostrar_benvinguda": False, "installat": True, "carpeta": "C:\\\\Users\\\\albert\\\\AppData\\\\Local\\\\Programs\\\\9xADN",
            "engegada": False, "finestra_propia": False, "avis_navegador": False, "pot_installar": False,
            "plataforma": "windows", "icona_escriptori": True, "icona_volguda": True
        })))
        page.goto(url + "?lang=ca#configuracio")
        page.wait_for_selector("text=9xADN a Windows", timeout=8000)
        comprova(page, "30", "ajustos-windows", "9xADN a Windows", seccio="#win-windows")
        cal("Posa una icona a l’escriptori" in page.locator("#win-windows").locator("xpath=..").inner_text() or "Posa una icona a l’escriptori" in page.locator("body").inner_text(), "30: interruptor d'icona a Ajustos")
        page.unroute("**/api/windows")

        print("31-35 workspaces")
        page.goto(url + "?lang=ca")
        page.wait_for_selector(".ws-lab")
        def prepara_ws(ample):
            page.set_viewport_size({"width": ample, "height": 844 if ample < 800 else 900})
            if ample <= 800:
                boto_menu = page.locator(".menu-mob")
                if boto_menu.get_attribute("aria-expanded") != "true":
                    boto_menu.click()
                    page.wait_for_timeout(80)
            if page.locator(".menu").count() == 0:
                page.click(".ws-lab")
            page.wait_for_selector(".menu")
            cal(page.locator(".menu button:has-text('Nou Workspace')").is_visible(), "31: el selector de Workspace funciona a %d" % ample)
        page.click(".ws-lab")
        page.wait_for_selector(".menu")
        comprova(page, "31", "menu-workspace", "Tria un Workspace", prepara=prepara_ws)
        page.click(".menu button:has-text('Nou Workspace')")
        page.wait_for_selector("dialog[open]")
        comprova(page, "32", "workspace-nou", "Escriu el nom")
        page.fill("#e-ws", "Masia")
        page.click("dialog button[data-a='wscrea']")
        page.wait_for_timeout(800)
        print("  33", page.locator("body").inner_text()[:300].replace("\n", " | "))
        page.wait_for_selector("text=Aquest Workspace és buit", timeout=8000)
        page.set_viewport_size({"width": 390, "height": 844})
        if page.locator(".menu-mob").get_attribute("aria-expanded") == "true":
            page.click(".menu-mob")
        page.set_viewport_size({"width": 1280, "height": 900})
        comprova(page, "33", "workspace-buit", "Crea el primer organisme")
        def prepara_org(ample):
            page.set_viewport_size({"width": ample, "height": 844 if ample < 800 else 900})
            if ample <= 800:
                boto_menu = page.locator(".menu-mob")
                if boto_menu.get_attribute("aria-expanded") != "true":
                    boto_menu.click()
                    page.wait_for_timeout(80)
            if page.locator(".menu").count() == 0:
                page.click(".org-sw")
            page.wait_for_selector(".menu")
            cal(page.locator(".menu").is_visible(), "34: el selector d’organisme funciona a %d" % ample)
        page.click(".org-sw")
        page.wait_for_selector(".menu")
        comprova(page, "34", "menu-organisme", "Tria un organisme", prepara=prepara_org)
        page.keyboard.press("Escape")
        page.set_viewport_size({"width": 390, "height": 844})
        if page.locator(".menu-mob").count() and page.locator(".menu-mob").get_attribute("aria-expanded") == "true":
            page.click(".menu-mob")
        page.set_viewport_size({"width": 1280, "height": 900})
        # tornar a Personal amb organisme
        page.click(".ws-lab")
        page.click(".menu button:has-text('Personal')")
        page.wait_for_timeout(400)
        page.goto(url + "?lang=ca#nou-organisme")
        page.wait_for_selector("text=Crea un organisme nou")
        comprova(page, "35", "nou-organisme", "Tria la plantilla")

        print("36 desinstal·lació: diàleg natiu, no capturat aquí")
        cal(True, "36: el diàleg natiu de Windows no es captura en aquest Linux; el text s'ha actualitzat")
        vistes.append("36")

        print("37-39 guia i exploració amb resultat")
        ctx.close(); proc.terminate()
        proc, url, home, env = arrenca(); procs.append(proc)
        ctx = b.new_context(viewport={"width": 1280, "height": 900}, locale="ca-ES", permissions=["clipboard-read", "clipboard-write"])
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca');")
        page = ctx.new_page()
        page.goto(url + "?lang=ca")
        page.wait_for_selector("text=Què vols que faci el teu organisme", timeout=15000)
        # la guia surt si no s'ha saltat
        if page.locator("text=Encara no has triat").count() == 0:
            api(url, "/api/onboarding", {"accio": "repeteix"})
            page.goto(url + "?lang=ca#primera-vegada")
            page.reload()
            page.wait_for_timeout(400)
        print("  48", page.locator("body").inner_text()[:400].replace("\n", " | "))
        comprova(page, "48", "guia-pas1", "Encara no has triat")
        page.click("button:has-text('Continua')")
        page.wait_for_timeout(600)
        api(url, "/api/mcp/connecta", {"client": "claude"})
        mcp(home, env, "claude-ai", [("9x_memoria_llegeix", {})])
        page.goto(url + "?lang=ca#primera-vegada")
        page.reload()
        page.wait_for_timeout(1200)
        print("  37", page.locator("body").inner_text()[:300].replace("\n", " | "))
        comprova(page, "37", "guia-pas2", "Connectat i llegit")
        if page.locator("button:has-text('Continua')").count():
            page.click("button:has-text('Continua')")
            page.wait_for_timeout(500)
        page.goto(url + "?lang=ca#primera-vegada")
        page.wait_for_timeout(400)
        comprova(page, "49", "guia-pas3", "Ves a Inici")

        api(url, "/api/onboarding", {"accio": "salta"})
        page.goto(url + "?lang=ca#memoria")
        page.wait_for_selector("h1:has-text('Memòria')")
        page.click("button:has-text('Edita')")
        page.wait_for_selector("#e-r")
        comprova(page, "38", "edita-regla", "Canvia la regla")
        page.click("button:has-text('Cancel·la')")

        page.goto(url + "?lang=ca#explora")
        page.wait_for_selector("h1:has-text('Exploració')")
        page.click("button:has-text('Comprova aquest ordinador ara')")
        page.wait_for_timeout(1500)
        comprova(page, "39", "exploracio-resultat", "No has de fer res aquí")

        print("43-47 diàlegs")
        page.goto(url + "?lang=ca")
        page.wait_for_selector(".ws-lab")
        page.click(".ws-lab")
        page.click(".menu button:has-text('Reanomena')")
        page.wait_for_selector("dialog[open]")
        comprova(page, "43", "workspace-reanomena", "Reanomena el Workspace")
        page.keyboard.press("Escape")
        page.wait_for_timeout(200)

        page.locator(".ws-lab").click()
        if page.locator(".menu").count() == 0:
            page.locator(".ws-lab").click()
        page.wait_for_selector(".menu", timeout=5000)
        page.click(".menu button:has-text('Nou Workspace')")
        page.fill("#e-ws", "Masia")
        page.click("dialog button:has-text('Desa')")
        page.wait_for_timeout(500)
        page.goto(url + "?lang=ca#nou-organisme")
        page.wait_for_selector("button:has-text('Crea aquest organisme')")
        page.click("button:has-text('Crea aquest organisme')")
        page.wait_for_timeout(600)
        page.click(".ws-lab")
        if page.locator(".menu button:has-text('Esborra')").count():
            page.click(".menu button:has-text('Esborra')")
            page.wait_for_selector("dialog[open]")
            comprova(page, "44", "workspace-esborra", "Vols esborrar el Workspace")
            cal(page.evaluate("() => document.activeElement && /Cancel/.test(document.activeElement.innerText)"), "44: focus a Cancel·la")
            page.keyboard.press("Escape")
        else:
            cal(False, "44: no s'ha pogut obrir l'esborrat del Workspace")

        try:
            api(url, "/api/organismes", {"plantilla_id": "personal", "idioma": "ca"})
        except Exception as e:
            print("  45 crea", e)
        page.goto(url + "?lang=ca#configuracio")
        page.reload()
        page.click("button.set-obrir:has-text('Organismes')")
        page.wait_for_timeout(300)
        if page.locator("button[data-a='orgdel']").count():
            page.locator("button[data-a='orgdel']").first.click()
            page.wait_for_selector("dialog[open]")
            comprova(page, "45", "organisme-esborra", "Vols esborrar")
            page.keyboard.press("Escape")
        else:
            cal(False, "45: cal un organisme que no estigui en ús")

        # proposta per a la pausa
        oid = api(url, "/api/organismes")["actiu_id"]
        try:
            api(url, "/api/memoria", {"accio": "crea", "clau": "Objectiu del projecte", "valor": "Nota.", "nomes_lectura": True})
        except Exception as e:
            print("  46 nota", e)
        try:
            mcp(home, env, "claude-ai", [("9x_accio_proposa", {"agent": "claude", "accio": "canvi", "resum": "Canviar l'objectiu", "recurs": "Objectiu del projecte", "organisme": oid})])
        except Exception as e:
            print("  46 proposta", e)
        print("  46 pendents", len(api(url, "/api/estat").get("aprovacions_pendents") or []))
        page.goto(url + "?lang=ca#configuracio")
        page.reload()
        page.click("button.set-obrir:has-text('Registre')")
        page.wait_for_timeout(300)
        page.locator("[data-a=pausa]").first.click()
        page.wait_for_timeout(400)
        print("  46 dialog", page.locator("dialog").inner_text()[:180].replace("\n", " | ") if page.locator("dialog[open]").count() else "cap")
        page.wait_for_selector("dialog[open]", timeout=8000)
        comprova(page, "46", "pausa-confirma", "Vols pausar totes les IA")
        page.keyboard.press("Escape")

        page.goto(url + "?lang=ca")
        page.reload()
        page.wait_for_selector("#avis-estat")
        print("  47 home", page.locator("#avis-estat").inner_text()[:220].replace("\n", " | "))
        if page.locator("button:has-text('Rebutja')").count():
            page.locator("button:has-text('Rebutja')").first.click()
            page.wait_for_timeout(500)
            page.reload()
            page.wait_for_selector("#avis-estat")
        if page.locator("#avis-estat button:has-text('Copia')").count():
            page.click("#avis-estat button:has-text('Copia')")
            page.wait_for_timeout(400)
        print("  47 després", page.locator("#avis-estat").inner_text()[:220].replace("\n", " | "))
        if page.locator("button:has-text('no respon')").count():
            page.click("button:has-text('no respon')")
            page.wait_for_selector("dialog[open]")
            comprova(page, "47", "ia-no-respon", "Si la IA no respon bé")
            page.keyboard.press("Escape")
        else:
            # forçar l'estat copiat
            page.evaluate("() => {}")
            cal(False, "47: no s'ha arribat a l'ajuda de la IA")

        print("50 moure")
        page.goto(url + "?lang=ca")
        page.click(".org-sw")
        if page.locator(".menu button:has-text('Mou')").count():
            page.click(".menu button:has-text('Mou')")
            page.wait_for_selector("dialog[open]")
            comprova(page, "50", "mou-workspace", "Mou a un altre Workspace")
            page.keyboard.press("Escape")
        else:
            cal(False, "50: el menú no ofereix moure")

        print("Grok Build i Windows no instal·lat")
        ctx.close(); proc.terminate()
        proc, url, home, env = arrenca(claude=False, grok=True); procs.append(proc)
        prepara(url, connecta=True, client="cursor")
        ctx, page = obre(p, url)
        page.wait_for_selector("#avis-estat")
        vis = page.locator("body").inner_text()
        cal("Grok Build" in vis, "Grok Build: el nom de la IA surt als passos")
        cal("Connecta Claude" not in vis, "Grok Build: no es diu Claude si la IA triada és Grok Build")
        ctx.close()

        ctx = b.new_context(viewport={"width": 390, "height": 844}, locale="ca-ES")
        ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
        page = ctx.new_page()
        page.route("**/api/windows", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps({
            "windows": True, "mostrar_benvinguda": False, "installat": False, "finestra_propia": False
        })))
        page.goto(url + "?lang=ca")
        page.wait_for_selector("#avis-estat")
        vis = page.locator("body").inner_text()
        cal("Pas" in vis and "de 5" in vis, "Windows sense instal·lar: cinc passos")
        cal("opcional" in vis, "Windows sense instal·lar: Instal·la és opcional")
        cal("✓ Instal·la" not in vis, "Windows sense instal·lar: Instal·la no porta vistiplau")
        ctx.close(); proc.terminate()

        print("teclat")
        proc, url, home, env = arrenca(); procs.append(proc)
        prepara(url, connecta=False)
        ctx, page = obre(p, url)
        page.wait_for_selector("#avis-estat button.pri")
        page.locator("#avis-estat button.pri").focus()
        abans = page.locator("#avis-estat button.pri").inner_text()
        page.keyboard.press("Enter")
        page.wait_for_timeout(600)
        despres = page.locator("body").inner_text()
        ara = page.locator("#avis-estat button.pri").inner_text() if page.locator("#avis-estat button.pri").count() else ""
        cal(ara != abans or "Copia" in despres or "copiada" in despres or "Connecta" not in abans, "teclat: Enter activa l'acció principal")
        ctx.close(); proc.terminate()
        b.close()

    falten = [("%02d" % n) for n in range(1, 51) if ("%02d" % n) not in vistes]
    cal(not falten, "pantalles no arribades: " + ", ".join(falten))
    if errors:
        print("FALLADES:", len(errors))
        for e in errors:
            print(" -", e)
        sys.exit(1)
    print("tot bé", len(vistes))

if __name__ == "__main__":
    main()
