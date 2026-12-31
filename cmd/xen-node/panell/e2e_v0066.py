#!/usr/bin/env python3
"""Regressió v0.06.6: etiqueta de la carpeta de rèplica, propostes només a
l'organisme que toca, «Veure detall» petit, Defensa integral i Defensa digital
amb imatge i subtítol propis, panell tècnic amb 10 esdeveniments i
«xen-node mcp» sense arguments.
Ús: python3 cmd/xen-node/panell/e2e_v0066.py /tmp/xn [carpeta-captures]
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

def api_p(page, ruta, cos=None):
    return page.evaluate("""async ([ruta, cos]) => {
      const r = await fetch(ruta, cos === undefined || cos === null ? { cache: 'no-store' } : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(cos) });
      const j = await r.json().catch(() => ({}));
      if (!r.ok) throw new Error(ruta + ' ' + r.status + ' ' + JSON.stringify(j));
      return j;
    }""", [ruta] if cos is None else [ruta, cos])

def arrenca():
    home = tempfile.mkdtemp(prefix="xn66-")
    dades = os.path.join(home, "dades")
    env = os.environ.copy()
    env.update(HOME=home, XEN_NODE_DADES=dades, XEN_NODE_SENSE_NAVEGADOR="1", BROWSER="true", DISPLAY="", DO_NOT_TRACK="1")
    proc = subprocess.Popen([BIN], env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    url = ""
    t0 = time.time()
    while time.time() - t0 < 10:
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
    return proc, url, dades, env

def mcp_sense_args(env, crides):
    q = subprocess.Popen([BIN, "mcp"], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=env, text=True)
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
    envia(1, "initialize", {"protocolVersion": "2025-06-18", "capabilities": {}, "clientInfo": {"name": "prova", "version": "1"}})
    r1 = rep(1)
    envia(0, "notifications/initialized", {})
    out = [r1]
    n = 2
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
    page.wait_for_timeout(300)
    page.screenshot(path=os.path.join(CAP, nom + ".png"), full_page=True)

L = {
    "en": dict(b="EN", multi="Shared memory for your AIs", crear="Create this organism", set="Settings", repl="Device replication", folder="Sync folder",
               nou="New organism", integ="Integral Defense", dig="Digital Defense: Web & Wi-Fi",
               si="Start from the AI apps, ports and connections on this computer", sd="Start from this computer’s Wi-Fi and a website you choose",
               det="View details"),
    "ca": dict(b="CA", multi="Memòria compartida per a les teves IA", crear="Crea aquest organisme", set="Ajustos", repl="Rèplica entre dispositius", folder="Carpeta de sincronització",
               nou="Nou organisme", integ="Defensa integral", dig="Defensa digital: web i Wi-Fi",
               si="Comença des de les apps d’IA, els ports i les connexions d’aquest ordinador", sd="Comença des del Wi-Fi d’aquest ordinador i d’un web que triïs",
               det="Veure detall"),
    "es": dict(b="ES", multi="Memoria compartida para tus IA", crear="Crear este organismo", set="Ajustes", repl="Réplica entre dispositivos", folder="Carpeta de sincronización",
               nou="Nuevo organismo", integ="Defensa integral", dig="Defensa digital: web y Wi-Fi",
               si="Empieza desde las apps de IA, los puertos y las conexiones de este ordenador", sd="Empieza desde el Wi-Fi de este ordenador y un sitio que elijas",
               det="Ver detalle"),
}

def acaba_primera(page, t):
    page.wait_for_selector("h1")
    page.click("button:has-text('%s')" % t["b"])
    page.wait_for_timeout(300)
    page.locator("article.plantilla-carta", has_text=t["multi"]).first.locator("button").click()
    page.wait_for_timeout(800)
    if not page.locator(".barra").count():
        btn = page.get_by_role("button", name=t["crear"], exact=True)
        if btn.count():
            btn.first.click()
    page.wait_for_selector(".barra", timeout=15000)
    page.wait_for_timeout(500)

def main():
    procs = []
    with sync_playwright() as p:
        b = p.chromium.launch()
        for lang, t in L.items():
            print("Idioma", lang)
            proc, url, dades, env = arrenca(); procs.append(proc)
            page = b.new_context(viewport={"width": 1440, "height": 900}).new_page()
            page.goto(url)
            acaba_primera(page, t)

            page.click("nav button:has-text('%s')" % t["set"])
            page.click("button:has-text('%s')" % t["repl"])
            page.locator("#e-rpl").wait_for()
            lab = page.locator("label[for=e-rpl]")
            cal(lab.count() == 1 and lab.first.is_visible() and lab.first.inner_text().strip() == t["folder"],
                "%s: el camp de la carpeta de rèplica té l'etiqueta visible «%s»" % (lang, t["folder"]))
            foto(page, "replica-etiqueta-%s" % lang)

            page.locator("button:has-text('%s')" % t["nou"]).first.click()
            page.wait_for_selector("button.tria-o.org-card")
            page.wait_for_timeout(600)
            cards = {}
            for c in page.locator("button.tria-o.org-card").all():
                nom = c.locator("b").first.inner_text().strip()
                cards[nom] = (c.locator("img").get_attribute("src"), c.locator(".org-start").inner_text().strip(), c.locator("img").evaluate("i => i.naturalWidth"))
            ci, cd = cards.get(t["integ"]), cards.get(t["dig"])
            cal(bool(ci and cd and ci[0] != cd[0] and "digital-defense-explorer" in cd[0] and cd[2] > 0), "%s: imatges diferents: %s / %s" % (lang, ci and ci[0], cd and cd[0]))
            cal(bool(ci and cd and ci[1] == t["si"] and cd[1] == t["sd"]), "%s: subtítols propis: %s / %s" % (lang, ci and ci[1], cd and cd[1]))
            foto(page, "plantilles-%s" % lang)

            seo = api_p(page, "/api/organismes", {"plantilla_id": "seo-technical-guardian", "idioma": lang})["id"]
            res = mcp_sense_args(env, [("9x_accio_proposa", {"agent": "claude", "accio": "canvia", "resum": "Proposta de prova per a la memoria compartida", "organisme": "multi-llm-context"})])
            cal("serverInfo" in json.dumps(res[0]), "%s: «xen-node mcp» sense arguments respon a initialize" % lang)
            api_p(page, "/api/organismes/actiu", {"id": seo})
            page.goto(url)
            page.wait_for_selector(".barra")
            page.wait_for_timeout(800)
            cos = page.locator("body").inner_text()
            cal("Proposta de prova per a la memoria compartida" not in cos and page.locator("[data-a=detallp]").count() == 0,
                "%s: l'inici del guardià SEO no mostra la proposta de memòria compartida" % lang)
            foto(page, "seo-inici-sense-proposta-%s" % lang)
            api_p(page, "/api/organismes/actiu", {"id": "multi-llm-context"})
            page.goto(url)
            page.wait_for_selector(".barra")
            page.wait_for_timeout(800)
            cos = page.locator("body").inner_text()
            cal("Proposta de prova per a la memoria compartida" in cos, "%s: l'inici de memòria compartida sí que mostra la seva proposta" % lang)
            d = page.locator("[data-a=detallp]")
            if d.count():
                fs = d.first.evaluate("e => getComputedStyle(e).fontSize")
                cal(d.first.inner_text().strip() == t["det"] and fs == "13px", "%s: «%s» fa %s" % (lang, t["det"], fs))
            else:
                cal(False, "%s: no hi ha el botó de detall" % lang)
            foto(page, "memoria-proposta-detall-%s" % lang)

            page.goto(url.rstrip("/") + "/tecnic")
            page.wait_for_timeout(800)
            txt = page.locator("#telemetria-text").text_content() or ""
            cal("10" in txt and "5 esdeveniments" not in txt, "%s: panell tècnic: %s" % (lang, txt.strip()))
            if lang == "en":
                foto(page, "tecnic-telemetria")
            page.context.close(); proc.kill()
        b.close()
    for p_ in procs:
        try:
            p_.kill()
        except Exception:
            pass
    if errors:
        print("\n%d errors" % len(errors))
        sys.exit(1)
    print("tot ok")

if __name__ == "__main__":
    main()
