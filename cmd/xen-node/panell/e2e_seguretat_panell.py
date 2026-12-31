#!/usr/bin/env python3
"""Regressions de seguretat del panell: focus de la proposta, esborrat, rèplica i esborrany.
Ús: python3 cmd/xen-node/panell/e2e_seguretat_panell.py /tmp/xn
Dades sintètiques. No forma part del binari.
"""
import json, os, subprocess, sys, tempfile, time, urllib.request
from playwright.sync_api import sync_playwright

BIN = sys.argv[1] if len(sys.argv) > 1 else "/tmp/xn"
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

def api(url, path, body=None, method=None):
    data = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request(url.rstrip("/") + path, data=data, method=method or ("GET" if body is None else "POST"))
    if body is not None:
        req.add_header("Content-Type", "application/json")
        req.add_header("Origin", url.rstrip("/"))
    with urllib.request.urlopen(req) as r:
        return json.loads(r.read().decode())

def arrenca():
    home = tempfile.mkdtemp(prefix="xn-seg-")
    dades = os.path.join(home, "dades")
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

def mcp(home, env, crides):
    s = json.load(open(os.path.join(home, ".config/Claude/claude_desktop_config.json")))["mcpServers"]["9xadn"]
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
    envia(1, "initialize", {"protocolVersion": "2025-06-18", "capabilities": {}, "clientInfo": {"name": "claude-ai", "version": "1"}})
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

def pendents(url):
    return [x for x in (api(url, "/api/estat").get("aprovacions_pendents") or []) if not x.get("aprovada")]

def pendent(url):
    ps = pendents(url)
    return len(ps) == 1 and not ps[0].get("aprovada")

def focus_segur(page):
    return page.evaluate("""() => {
      const a = document.activeElement;
      if (!a || !document.querySelector('dialog[open]')) return {ok:false, why:'sense diàleg'};
      const accio = a.dataset ? (a.dataset.a || '') : '';
      const canvia = ['aprova','rebutja','esborra','descon1','orgdel1','wsdel1','wscrea','wsdesa','wsmoua','restaura','pausa','defaprova','draftfora','tecnic'];
      const segur = accio === 'dlgx' || accio === 'draftqueda';
      const dolent = canvia.includes(accio) || (a.classList && a.classList.contains('perill')) || (a.classList && a.classList.contains('pri') && !segur);
      const outline = getComputedStyle(a).outlineStyle;
      return {ok: !dolent, why: (a.id || accio || a.tagName) + ' outline=' + outline, tag: a.tagName, id: a.id || '', outline};
    }""")

def tanca(page):
    if page.locator("dialog[open]").count():
        page.keyboard.press("Escape")
        page.wait_for_timeout(150)

def menu_obert(page, ample):
    if ample <= 800 and page.locator(".menu-mob").count():
        if page.locator(".menu-mob").get_attribute("aria-expanded") != "true":
            page.click(".menu-mob")
            page.wait_for_timeout(80)

def obre_menu(page, ample, boto):
    menu_obert(page, ample)
    if page.locator(".menu").count():
        page.keyboard.press("Escape")
        page.wait_for_timeout(80)
    page.click(boto)
    page.wait_for_selector(".menu")

def audita_dialeg(page, ample, nom):
    page.wait_for_selector("dialog[open]", timeout=8000)
    f = focus_segur(page)
    cal(f["ok"], "%d %s: el focus d'obertura no canvia l'estat (%s)" % (ample, nom, f["why"]))
    page.keyboard.press("Enter")
    page.wait_for_timeout(250)
    page.keyboard.press("Space")
    page.wait_for_timeout(250)
    tanca(page)

def ves(page, ample, nom):
    menu_obert(page, ample)
    page.click("nav button:has-text('%s')" % nom)
    page.wait_for_timeout(200)

def obre_proposta(page, url, via, com, ample):
    page.set_viewport_size({"width": ample, "height": 844 if ample < 800 else 900})
    page.goto(url + "?lang=ca")
    page.wait_for_selector("#avis-estat", timeout=10000)
    if ample <= 800 and page.locator(".menu-mob").count() and via == "detall":
        pass
    if via == "revisa":
        boto = page.locator("#avis-estat button:has-text('Revisa la petició')")
    else:
        boto = page.locator("button:has-text('Veure detall')")
    if boto.count() == 0:
        cal(False, "%s %s: no hi ha el botó per obrir la proposta" % (via, com))
        return False
    boto.wait_for(timeout=8000)
    if com == "ratoli":
        boto.click()
    else:
        boto.focus()
        page.keyboard.press("Enter")
    page.wait_for_selector("dialog[open]", timeout=8000)
    return True

def main():
    proc = None
    try:
        proc, url, home, env = arrenca()
        api(url, "/api/onboarding", {"accio": "salta"})
        creat = api(url, "/api/organismes", {"plantilla_id": "multi-llm-context", "idioma": "ca"})
        oid = creat["id"]
        api(url, "/api/organismes", {"plantilla_id": "personal", "idioma": "ca"})
        api(url, "/api/organismes/actiu", {"id": oid})
        espai = api(url, "/api/workspaces", {"nom": "Espai de prova"})["id"]
        api(url, "/api/organismes", {"plantilla_id": "personal", "idioma": "ca"})
        api(url, "/api/workspaces/personal", {"actiu": True}, method="PATCH")
        api(url, "/api/organismes/actiu", {"id": oid})
        api(url, "/api/memoria", {"accio": "crea", "clau": "La masia", "valor": "La masia necessita una teulada nova abans de la tardor."})
        api(url, "/api/memoria", {"accio": "crea", "clau": "Nota per esborrar", "valor": "Aquesta nota es pot esborrar."})
        api(url, "/api/mcp/connecta", {"client": "claude"})
        api(url, "/api/memoria", {"accio": "edita", "clau": "La masia", "nomes_lectura": True})
        mcp(home, env, [("9x_accio_proposa", {"agent": "claude", "accio": "canvi", "resum": "Canviar l'objectiu", "recurs": "La masia", "organisme": oid})])
        cal(pendent(url), "hi ha una proposta pendent abans de les proves")

        with sync_playwright() as p:
            b = p.chromium.launch()
            for ample in (1280, 390):
                ctx = b.new_context(viewport={"width": ample, "height": 844 if ample < 800 else 900}, locale="ca-ES")
                ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
                page = ctx.new_page()
                for via in ("revisa", "detall"):
                    for com in ("ratoli", "teclat"):
                        for tecla in ("Enter", "Space"):
                            if not obre_proposta(page, url, via, com, ample):
                                continue
                            f = focus_segur(page)
                            cal(f["ok"], "%d %s %s: el focus d'obertura no és una acció (%s)" % (ample, via, com, f["why"]))
                            cal(f.get("tag") == "H2" and f.get("id") == "dlg-t", "%d %s %s: el focus és el títol de la proposta" % (ample, via, com))
                            cal(f.get("outline") in ("none", ""), "%d %s %s: el títol no mostra contorn" % (ample, via, com))
                            page.keyboard.press(tecla)
                            page.wait_for_timeout(400)
                            cal(pendent(url), "%d %s %s %s: la proposta continua pendent" % (ample, via, com, tecla))
                            tanca(page)

                # Enter mantingut i repetit en obrir amb el teclat
                page.set_viewport_size({"width": ample, "height": 844 if ample < 800 else 900})
                page.goto(url + "?lang=ca")
                page.wait_for_selector("#avis-estat", timeout=10000)
                if page.locator("#avis-estat button:has-text('Revisa la petició')").count() == 0:
                    cal(False, "%d: Enter mantingut: no hi ha el botó de revisió" % ample)
                    ctx.close()
                    continue
                page.wait_for_selector("#avis-estat button:has-text('Revisa la petició')")
                page.locator("#avis-estat button:has-text('Revisa la petició')").focus()
                page.keyboard.down("Enter")
                page.wait_for_selector("dialog[open]", timeout=8000)
                cdp = page.context.new_cdp_session(page)
                for _ in range(8):
                    cdp.send("Input.dispatchKeyEvent", {"type": "keyDown", "key": "Enter", "code": "Enter", "windowsVirtualKeyCode": 13, "nativeVirtualKeyCode": 13, "autoRepeat": True, "text": "\r"})
                page.wait_for_timeout(200)
                page.keyboard.up("Enter")
                page.wait_for_timeout(400)
                cal(pendent(url), "%d: Enter mantingut i repetit no aprova la proposta" % ample)
                tanca(page)

                # auditoria de focus de tots els diàlegs, escriptori i telèfon
                page.goto(url + "?lang=ca")
                page.wait_for_selector("#avis-estat")
                menu_obert(page, ample)
                page.wait_for_selector(".ws-lab")
                page.click(".ws-lab")
                page.click(".menu button:has-text('Nou Workspace')")
                page.wait_for_selector("dialog[open]")
                f = focus_segur(page)
                cal(f["ok"] and page.evaluate("() => document.activeElement && document.activeElement.id") == "e-ws", "%d: Nou Workspace enfoca el camp" % ample)
                page.keyboard.press("Enter")
                page.wait_for_timeout(200)
                cal(page.locator("dialog[open]").count() == 1, "%d: Enter en Nou Workspace buit no el crea" % ample)
                tanca(page)

                obre_menu(page, ample, ".ws-lab")
                page.wait_for_selector(".menu button:has-text('Reanomena el Workspace')")
                page.click(".menu button:has-text('Reanomena el Workspace')")
                page.wait_for_selector("dialog[open]")
                cal(page.evaluate("() => document.activeElement && document.activeElement.id") == "e-ws", "%d: reanomena Workspace enfoca el camp" % ample)
                audita_dialeg(page, ample, "reanomena Workspace")

                obre_menu(page, ample, ".org-sw")
                page.wait_for_selector(".menu button:has-text('Mou a un altre Workspace')")
                page.click(".menu button:has-text('Mou a un altre Workspace')")
                page.wait_for_selector("dialog[open]")
                cal(page.evaluate("() => document.activeElement && /Cancel/.test(document.activeElement.innerText)"), "%d: moure Workspace enfoca Cancel·la" % ample)
                page.keyboard.press("Enter")
                page.wait_for_timeout(300)
                cal((api(url, "/api/workspaces").get("actiu_id") or "") == "personal", "%d: Enter en obrir moure no canvia el Workspace" % ample)
                tanca(page)

                api(url, "/api/workspaces/" + espai, {"actiu": True}, method="PATCH")
                page.goto(url + "?lang=ca")
                page.wait_for_selector("#avis-estat")
                obre_menu(page, ample, ".ws-lab")
                page.wait_for_selector(".menu button:has-text('Esborra el Workspace')")
                page.click(".menu button:has-text('Esborra el Workspace')")
                page.wait_for_selector("dialog[open]")
                cal(page.evaluate("() => document.activeElement && /Cancel/.test(document.activeElement.innerText)"), "%d: esborrar Workspace enfoca Cancel·la" % ample)
                page.keyboard.press("Enter")
                page.wait_for_timeout(300)
                cal(any(w.get("id") == espai for w in (api(url, "/api/workspaces").get("workspaces") or [])), "%d: Enter en obrir esborrar Workspace no l'esborra" % ample)
                tanca(page)
                api(url, "/api/workspaces/personal", {"actiu": True}, method="PATCH")
                api(url, "/api/organismes/actiu", {"id": oid})

                ves(page, ample, "Les teves IA")
                page.wait_for_selector("h1:has-text('Les teves IA')")
                if page.locator("button:has-text('Desconnecta')").count():
                    page.click("button:has-text('Desconnecta')")
                    page.wait_for_selector("dialog[open]")
                    cal(page.evaluate("() => document.activeElement && /Cancel/.test(document.activeElement.innerText)"), "%d: desconnectar enfoca Cancel·la" % ample)
                    page.keyboard.press("Enter")
                    page.wait_for_timeout(300)
                    cal(page.locator("button:has-text('Desconnecta')").count() >= 1, "%d: Enter en obrir desconnectar no desconnecta" % ample)
                    tanca(page)
                else:
                    cal(False, "%d: no hi ha el botó Desconnecta" % ample)

                ves(page, ample, "Memòria")
                page.wait_for_selector("h1:has-text('Memòria')")
                page.locator("article.nota-f", has_text="La masia necessita").locator("button:has-text('Versions anteriors')").click()
                page.wait_for_selector("dialog[open]")
                f = focus_segur(page)
                cal(f["ok"], "%d: historial: el focus no restaura (%s)" % (ample, f["why"]))
                page.keyboard.press("Enter")
                page.wait_for_timeout(250)
                cal(pendent(url), "%d: Enter en obrir l'historial no aprova la proposta" % ample)
                tanca(page)

                ves(page, ample, "Ajustos")
                page.wait_for_selector("h1:has-text('Ajustos')")
                page.click("button.set-obrir:has-text('Guia inicial')")
                page.wait_for_selector("button[data-a='com']")
                page.click("button[data-a='com']")
                audita_dialeg(page, ample, "ajuda")

                page.click("button.set-obrir:has-text('Organismes')")
                page.wait_for_selector("button:has-text('Esborra')")
                page.locator("button[data-a='orgdel']").first.click()
                page.wait_for_selector("dialog[open]")
                cal(page.evaluate("() => document.activeElement && /Cancel/.test(document.activeElement.innerText)"), "%d: esborrar organisme enfoca Cancel·la" % ample)
                page.keyboard.press("Enter")
                page.wait_for_timeout(300)
                cal(len(api(url, "/api/organismes").get("organismes") or []) >= 2, "%d: Enter en obrir esborrar organisme no l'esborra" % ample)
                tanca(page)

                page.locator("button.int[aria-label='Pausa'], button.int[data-a='pausa']").first.click()
                page.wait_for_selector("dialog[open]")
                cal(page.evaluate("() => document.activeElement && /Cancel/.test(document.activeElement.innerText)"), "%d: pausa enfoca Cancel·la" % ample)
                page.keyboard.press("Enter")
                page.wait_for_timeout(300)
                cal(pendent(url), "%d: Enter en obrir la pausa no atura ni aprova" % ample)
                tanca(page)
                ctx.close()

            # un clic deliberat, o Tab fins a Aprova i Enter, sí que aprova
            ctx = b.new_context(viewport={"width": 1280, "height": 900}, locale="ca-ES")
            ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
            page = ctx.new_page()
            obre_proposta(page, url, "revisa", "ratoli", 1280)
            for _ in range(12):
                page.keyboard.press("Tab")
                if page.evaluate("() => document.activeElement && document.activeElement.dataset.a") == "aprova":
                    break
            cal(page.evaluate("() => document.activeElement && document.activeElement.dataset.a") == "aprova", "Tab arriba a Aprova")
            page.keyboard.press("Enter")
            page.wait_for_timeout(800)
            cal(not pendents(url), "Tab fins a Aprova i Enter aprova la proposta")
            ctx.close()

            # nova proposta per al clic deliberat i per L1
            mcp(home, env, [("9x_accio_proposa", {"agent": "claude", "accio": "canvi", "resum": "Canviar l'objectiu", "recurs": "La masia", "organisme": oid})])
            cal(pendent(url), "hi ha una proposta nova per al clic")
            ctx = b.new_context(viewport={"width": 1280, "height": 900}, locale="ca-ES")
            ctx.add_init_script("localStorage.setItem('9xadn_lang','ca'); localStorage.setItem('9xadn_onboarding_completed','1');")
            page = ctx.new_page()

            print("L1 esborrar una nota amb proposta pendent")
            page.goto(url + "?lang=ca#memoria")
            page.wait_for_selector("h1:has-text('Memòria')")
            page.locator("article.nota-f", has_text="Aquesta nota es pot esborrar.").locator("button:has-text('Esborra')").click()
            page.wait_for_selector("text=Nota esborrada", timeout=8000)
            vis = page.locator("body").inner_text()
            cal("Desfés" in vis, "L1: la targeta de desfer es veu")
            cal("Revisa la petició" in vis, "L1: l'avís de proposta pendent i el botó de revisió es veuen")
            cal(page.locator("#avis-estat button:has-text('Revisa la petició')").count() == 1, "L1: el botó de revisió és visible")
            cal(pendent(url), "L1: la proposta continua pendent")

            print("L3 canviar d'organisme amb un esborrany")
            api(url, "/api/organismes", {"plantilla_id": "personal", "idioma": "ca"})
            api(url, "/api/organismes/actiu", {"id": oid})
            page.goto(url + "?lang=ca#memoria")
            page.wait_for_selector("button:has-text('Nova nota')")
            page.click("button:has-text('Nova nota')")
            page.wait_for_selector("#e-x")
            page.fill("#e-ti", "Esborrany viu")
            page.fill("#e-x", "Text que no s'ha de perdre ni desar a un altre organisme")
            page.click(".org-sw")
            page.wait_for_selector(".menu button[data-a='orgusa']")
            altres = page.locator(".menu button[data-a='orgusa']")
            triat = None
            for i in range(altres.count()):
                if altres.nth(i).get_attribute("data-v") != oid:
                    triat = altres.nth(i)
                    break
            cal(triat is not None, "L3: hi ha un altre organisme")
            triat.click()
            page.wait_for_timeout(300)
            page.wait_for_selector("dialog[open]", timeout=5000)
            cal(page.evaluate("() => document.activeElement && /Segueix editant|Keep editing|Sigue editando/.test(document.activeElement.innerText)"), "L3: el focus és a seguir editant")
            page.keyboard.press("Enter")
            page.wait_for_timeout(300)
            cal(page.locator("#e-x").count() == 1 and page.input_value("#e-x").startswith("Text que no s'ha de perdre"), "L3: seguir editant conserva l'esborrany")
            cal(api(url, "/api/organismes").get("actiu_id") == oid, "L3: seguir editant no canvia d'organisme")
            page.click(".org-sw")
            page.wait_for_selector(".menu button[data-a='orgusa']")
            altres = page.locator(".menu button[data-a='orgusa']")
            for i in range(altres.count()):
                if altres.nth(i).get_attribute("data-v") != oid:
                    altres.nth(i).click()
                    break
            page.wait_for_selector("dialog[open]")
            page.click("dialog button:has-text('Descarta')")
            page.wait_for_timeout(500)
            notes_nou = api(url, "/api/memoria").get("notes") or []
            cal(not any((n.get("clau") or n.get("ti") or "") == "Esborrany viu" for n in notes_nou), "L3: l'esborrany no s'ha desat a l'altre organisme")
            api(url, "/api/organismes/actiu", {"id": oid})
            notes_vell = api(url, "/api/memoria").get("notes") or []
            cal(not any((n.get("clau") or "") == "Esborrany viu" for n in notes_vell), "L3: l'esborrany no s'ha desat tampoc a l'organisme original")

            print("L3 canviar de Workspace amb un esborrany")
            api(url, "/api/workspaces", {"nom": "Altre espai"})
            api(url, "/api/workspaces/personal", {"actiu": True}, method="PATCH")
            api(url, "/api/organismes/actiu", {"id": oid})
            page.goto(url + "?lang=ca#memoria")
            page.wait_for_selector("button:has-text('Nova nota')")
            page.click("button:has-text('Nova nota')")
            page.wait_for_selector("#e-x")
            page.fill("#e-ti", "Esborrany workspace")
            page.fill("#e-x", "Text del Workspace que no s'ha de perdre")
            page.click(".ws-lab")
            page.wait_for_selector(".menu button[data-a='wsusa']")
            page.locator(".menu button[data-a='wsusa']", has_text="Altre espai").click()
            page.wait_for_selector("dialog[open]", timeout=5000)
            cal(page.evaluate("() => document.activeElement && /Segueix editant/.test(document.activeElement.innerText)"), "L3: canviar de Workspace enfoca seguir editant")
            page.keyboard.press("Enter")
            page.wait_for_timeout(300)
            cal(page.locator("#e-x").count() == 1 and page.input_value("#e-x").startswith("Text del Workspace"), "L3: seguir editant conserva l'esborrany del Workspace")
            cal((api(url, "/api/workspaces").get("actiu_id") or "personal") == "personal", "L3: seguir editant no canvia de Workspace")
            page.click(".ws-lab")
            page.locator(".menu button[data-a='wsusa']", has_text="Altre espai").click()
            page.wait_for_selector("dialog[open]")
            page.click("dialog button:has-text('Descarta')")
            page.wait_for_timeout(500)
            notes_ws = api(url, "/api/memoria").get("notes") or []
            cal(not any((n.get("clau") or "") == "Esborrany workspace" for n in notes_ws), "L3: l'esborrany no s'ha desat en canviar de Workspace")
            api(url, "/api/workspaces/personal", {"actiu": True}, method="PATCH")
            api(url, "/api/organismes/actiu", {"id": oid})

            print("L2 carpeta de rèplica buida")
            page.goto(url + "?lang=ca#configuracio")
            page.wait_for_selector("h1:has-text('Ajustos')")
            page.click("button.set-obrir:has-text('Rèplica')")
            page.wait_for_selector("#e-rpl")
            page.fill("#e-rpl", "")
            page.click("button[data-a='replfocus']")
            page.wait_for_timeout(300)
            cal(page.evaluate("() => document.activeElement && document.activeElement.id") == "e-rpl", "L2: el botó de la guia amb el camp buit enfoca el camp")
            cal("Escriu la carpeta" in page.locator("body").inner_text(), "L2: error visible en català des de la guia")
            page.fill("#e-rpl", "")
            page.locator("form[data-rpl] button", has_text="Desa la carpeta").click()
            page.wait_for_timeout(300)
            cal(page.evaluate("() => document.activeElement && document.activeElement.id") == "e-rpl", "L2: desar el formulari buit enfoca el camp")
            cal("Escriu la carpeta" in page.locator("body").inner_text(), "L2: error visible en català")
            page.click("button:has-text('EN')")
            page.wait_for_timeout(200)
            if page.locator("#e-rpl").count() == 0:
                page.click("button.set-obrir:has-text('Replication')")
            page.fill("#e-rpl", "")
            page.locator("button:has-text('Save folder')").last.click()
            page.wait_for_timeout(300)
            cal("Enter the folder" in page.locator("body").inner_text(), "L2: error visible en anglès")
            page.click("button:has-text('ES')")
            page.wait_for_timeout(200)
            if page.locator("#e-rpl").count() == 0:
                page.click("button.set-obrir:has-text('Réplica')")
            page.fill("#e-rpl", "")
            page.locator("button:has-text('Guardar la carpeta')").last.click()
            page.wait_for_timeout(300)
            cal("Escribe la carpeta" in page.locator("body").inner_text(), "L2: error visible en castellà")
            carpeta = (api(url, "/api/replica").get("carpeta") or "").strip()
            cal(carpeta == "", "L2: no s'ha desat cap carpeta buida")

            print("consequencies de la proposta")
            for ample in (1280, 390):
                page.set_viewport_size({"width": ample, "height": 844 if ample < 800 else 900})
                obre_proposta(page, url, "revisa", "ratoli", ample)
                dlg = page.locator("dialog[open]").inner_text()
                cal("rep el teu sí. Et portem a la nota perquè la canviïs." in dlg, "%d: Aprova diu la consequencia de la nota protegida" % ample)
                cal("La nota es queda igual" in dlg, "%d: Rebutja diu que la nota es queda igual" % ample)
                cal(page.locator("#q-si b").inner_text() == "Si aproves:" and page.locator("#q-no b").inner_text() == "Si rebutges:", "%d: les etiquetes en catala son dins de q-si i q-no" % ample)
                cal(page.locator("dialog [data-a=aprova]").get_attribute("aria-describedby") == "q-si", "%d: Aprova te aria-describedby" % ample)
                cal(page.locator("dialog [data-a=rebutja]").get_attribute("aria-describedby") == "q-no", "%d: Rebutja te aria-describedby" % ample)
                cal(page.evaluate("() => document.activeElement && document.activeElement.id") == "dlg-t", "%d: el focus segueix al titol" % ample)
                ordre = page.evaluate("""() => {
                  const si = document.getElementById('q-si'), boto = document.querySelector('dialog [data-a=aprova]');
                  return !!(si && boto && (si.compareDocumentPosition(boto) & Node.DOCUMENT_POSITION_FOLLOWING));
                }""")
                cal(ordre, "%d: la consequencia es llegeix abans dels botons" % ample)
                tanca(page)
                page.click("button:has-text('EN')")
                page.wait_for_timeout(200)
                page.click("button:has-text('Review the request'), button:has-text('View details')")
                page.wait_for_selector("dialog[open]")
                cal("gets your yes. We take you to the note so you can change it." in page.locator("dialog[open]").inner_text(), "%d: consequencia en angles" % ample)
                cal(page.locator("#q-si b").inner_text() == "If you approve:" and page.locator("#q-no b").inner_text() == "If you reject:", "%d: les etiquetes en angles son dins de q-si i q-no" % ample)
                tanca(page)
                page.click("button:has-text('ES')")
                page.wait_for_timeout(200)
                page.click("button:has-text('Revisa la petición'), button:has-text('Ver detalle')")
                page.wait_for_selector("dialog[open]")
                cal("recibe tu sí. Te llevamos a la nota para que la cambies." in page.locator("dialog[open]").inner_text(), "%d: consequencia en castellano" % ample)
                cal(page.locator("#q-si b").inner_text() == "Si apruebas:" and page.locator("#q-no b").inner_text() == "Si rechazas:", "%d: les etiquetes en castella son dins de q-si i q-no" % ample)
                tanca(page)
                page.click("button:has-text('CA')")
                page.wait_for_timeout(200)

            print("esborrany en crear un Workspace")
            for ample in (1280, 390):
                api(url, "/api/organismes/actiu", {"id": oid})
                api(url, "/api/workspaces/personal", {"actiu": True}, method="PATCH")
                page.set_viewport_size({"width": ample, "height": 844 if ample < 800 else 900})
                page.goto(url + "?lang=ca#memoria")
                page.wait_for_selector("button:has-text('Nova nota')")
                page.click("button:has-text('Nova nota')")
                page.wait_for_selector("#e-x")
                page.fill("#e-ti", "Esborrany workspace nou")
                page.fill("#e-x", "Text que ha de seguir al Workspace original")
                if ample <= 800:
                    page.click(".menu-mob")
                page.click(".ws-lab")
                page.click(".menu button:has-text('Nou Workspace')")
                page.wait_for_selector("dialog[open]")
                cal(page.evaluate("() => document.activeElement && /Segueix editant/.test(document.activeElement.innerText)"), "%d: crear Workspace amb esborrany enfoca seguir editant" % ample)
                page.keyboard.press("Enter")
                page.wait_for_timeout(300)
                cal(page.locator("#e-x").count() == 1 and page.input_value("#e-x").startswith("Text que ha de seguir"), "%d: seguir editant deixa el formulari amb el text" % ample)
                cal((api(url, "/api/workspaces").get("actiu_id") or "personal") == "personal", "%d: seguir editant deixa el Workspace original" % ample)
                if ample <= 800 and page.locator(".menu-mob").get_attribute("aria-expanded") != "true":
                    page.click(".menu-mob")
                if page.locator(".menu").count() == 0:
                    page.click(".ws-lab")
                page.wait_for_selector(".menu button:has-text('Nou Workspace')")
                page.click(".menu button:has-text('Nou Workspace')")
                page.wait_for_selector("dialog[open]")
                page.click("dialog button:has-text('Descarta')")
                page.wait_for_selector("#e-ws")
                page.fill("#e-ws", "Espai descartat")
                page.click("dialog button[data-a='wscrea']")
                page.wait_for_timeout(600)
                notes = api(url, "/api/memoria").get("notes") or []
                cal(not any((n.get("clau") or "") == "Esborrany workspace nou" for n in notes), "%d: descartar no desa l'esborrany" % ample)
                api(url, "/api/workspaces/personal", {"actiu": True}, method="PATCH")
                api(url, "/api/organismes/actiu", {"id": oid})

            print("esborrany en canviar de seccio")
            for ample in (1280, 390):
                api(url, "/api/organismes/actiu", {"id": oid})
                api(url, "/api/workspaces/personal", {"actiu": True}, method="PATCH")
                page.set_viewport_size({"width": ample, "height": 844 if ample < 800 else 900})

                def obre_esborrany(text):
                    page.goto(url + "?lang=ca#memoria")
                    page.wait_for_selector("button:has-text('Nova nota')")
                    page.click("button:has-text('Nova nota')")
                    page.wait_for_selector("#e-x")
                    page.fill("#e-ti", "Esborrany de seccio")
                    page.fill("#e-x", text)

                def ves_seccio(nom):
                    if ample <= 800:
                        if page.locator(".menu-mob").get_attribute("aria-expanded") != "true":
                            page.click(".menu-mob")
                    page.click("nav button:has-text('%s')" % nom)

                for seccio in ("Inici", "Exploració", "Les teves IA", "Ajustos"):
                    obre_esborrany("Text que no s'ha de perdre en sortir")
                    ves_seccio(seccio)
                    page.wait_for_selector("dialog[open]")
                    cal(page.locator("dialog").inner_text().find("Si continues, aquest text es perd.") >= 0, "%d %s: el dialeg diu que el text es perd" % (ample, seccio))
                    cal(page.evaluate("() => document.activeElement && /Segueix editant/.test(document.activeElement.innerText)"), "%d %s: el focus es seguir editant" % (ample, seccio))
                    page.keyboard.press("Enter")
                    page.wait_for_timeout(200)
                    cal(page.locator("#e-x").count() == 1 and page.input_value("#e-x").startswith("Text que no s'ha de perdre"), "%d %s: seguir editant conserva el formulari" % (ample, seccio))
                    cal(page.evaluate("() => location.hash") == "#memoria", "%d %s: seguir editant es queda a Memoria" % (ample, seccio))
                    ves_seccio(seccio)
                    page.wait_for_selector("dialog[open]")
                    page.keyboard.press("Escape")
                    page.wait_for_timeout(200)
                    cal(page.locator("dialog[open]").count() == 0 and page.input_value("#e-x").startswith("Text que no s'ha de perdre"), "%d %s: Escape es queda editant" % (ample, seccio))
                    ves_seccio(seccio)
                    page.wait_for_selector("dialog[open]")
                    page.click("dialog button:has-text('Descarta el text i continua')")
                    page.wait_for_timeout(300)
                    cal(page.locator("#e-x").count() == 0, "%d %s: descartar surt de Memoria" % (ample, seccio))
                    notes = api(url, "/api/memoria").get("notes") or []
                    cal(not any((n.get("clau") or "") == "Esborrany de seccio" for n in notes), "%d %s: descartar no desa l'esborrany" % (ample, seccio))

                obre_esborrany("Text per revisar")
                page.wait_for_selector("button:has-text('Revisa la petició')")
                page.click("button:has-text('Revisa la petició')")
                page.wait_for_selector("dialog[open]")
                cal("Si continues, aquest text es perd." in page.locator("dialog").inner_text(), "%d: Revisa la peticio pregunta per l'esborrany" % ample)
                page.keyboard.press("Escape")
                page.wait_for_timeout(200)
                cal(page.locator("#e-x").count() == 1, "%d: Escape en revisar es queda editant" % ample)
                page.click("button:has-text('Cancel·la')")
                page.wait_for_timeout(200)

                page.goto(url + "?lang=ca#inici")
                page.wait_for_selector("#avis-estat")
                page.goto(url + "?lang=ca#memoria")
                page.wait_for_selector("button:has-text('Nova nota')")
                page.click("button:has-text('Nova nota')")
                page.wait_for_selector("#e-x")
                page.fill("#e-x", "Text per tornar enrere")
                page.go_back()
                page.wait_for_selector("dialog[open]")
                cal(page.evaluate("() => location.hash") == "#memoria", "%d: Enrere amb esborrany es queda a Memoria" % ample)
                page.keyboard.press("Escape")
                page.wait_for_timeout(200)
                cal(page.input_value("#e-x") == "Text per tornar enrere", "%d: Escape despres d'Enrere conserva el text" % ample)
                ves_seccio("Inici")
                page.wait_for_selector("dialog[open]")
                page.click("dialog button:has-text('Descarta el text i continua')")
                page.wait_for_timeout(300)
                cal(page.evaluate("() => location.hash") == "#inici", "%d: descartar despres d'Enrere arriba a Inici" % ample)
                page.go_back()
                page.wait_for_timeout(300)
                cal(page.locator("dialog[open]").count() == 0, "%d: Enrere sense esborrany no pregunta" % ample)
                page.go_forward()
                page.wait_for_timeout(300)
                cal(page.locator("dialog[open]").count() == 0, "%d: Endavant sense esborrany no pregunta" % ample)

                page.goto(url + "?lang=ca#memoria")
                page.wait_for_selector("button:has-text('Nova nota')")
                page.click("button:has-text('Nova nota')")
                page.wait_for_selector("#e-x")
                ves_seccio("Inici")
                page.wait_for_timeout(300)
                cal(page.locator("dialog[open]").count() == 0 and page.evaluate("() => location.hash") == "#inici", "%d: un formulari buit no pregunta" % ample)

                page.goto(url + "?lang=ca#memoria")
                page.wait_for_selector("article.nota-f")
                page.locator("article.nota-f", has_text="La masia necessita").locator("button:has-text('Edita')").click()
                page.wait_for_selector("#e-x")
                ves_seccio("Inici")
                page.wait_for_timeout(300)
                cal(page.locator("dialog[open]").count() == 0, "%d: una nota sense canvis no pregunta" % ample)

                page.goto(url + "?lang=ca#memoria")
                page.locator("article.nota-f", has_text="La masia necessita").locator("button:has-text('Edita')").click()
                page.wait_for_selector("#e-ti")
                page.fill("#e-ti", "La masia canviada")
                ves_seccio("Inici")
                page.wait_for_selector("dialog[open]")
                cal("Si continues, aquest text es perd." in page.locator("dialog").inner_text(), "%d: un canvi nomes al titol pregunta" % ample)
                page.keyboard.press("Escape")
                page.wait_for_timeout(200)
                cal(page.input_value("#e-ti") == "La masia canviada", "%d: Escape conserva el titol canviat" % ample)
                page.click("button:has-text('Cancel·la')")
                page.wait_for_timeout(200)
                cal(page.locator("dialog[open]").count() == 0, "%d: Cancel·la no pregunta" % ample)
                ves_seccio("Memòria")
                page.wait_for_timeout(200)
                cal(page.locator("dialog[open]").count() == 0, "%d: quedar-se a Memoria no pregunta" % ample)

                page.click("button:has-text('Afegeix una regla')")
                page.wait_for_selector("#e-r")
                page.fill("#e-r", "Regla que no s'ha de perdre")
                ves_seccio("Inici")
                page.wait_for_selector("dialog[open]")
                page.click("dialog button:has-text('Segueix editant')")
                page.wait_for_timeout(200)
                cal(page.input_value("#e-r") == "Regla que no s'ha de perdre", "%d: seguir editant conserva la regla" % ample)
                page.click("button:has-text('Cancel·la')")

            print("clic deliberat a Aprova")
            page.click("button:has-text('CA')")
            obre_proposta(page, url, "detall", "ratoli", 1280)
            page.click("dialog button:has-text('Aprova')")
            page.wait_for_timeout(800)
            cal(not pendents(url), "un clic deliberat a Aprova aprova la proposta")
            ctx.close()
            b.close()
    finally:
        if proc and proc.poll() is None:
            proc.terminate()
            try:
                proc.wait(timeout=4)
            except Exception:
                proc.kill()

    if errors:
        print("FALLADES:", len(errors))
        for e in errors:
            print(" -", e)
        sys.exit(1)
    print("tot bé")

if __name__ == "__main__":
    main()
