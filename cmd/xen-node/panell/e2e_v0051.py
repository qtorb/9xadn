#!/usr/bin/env python3
"""Regressió de la UI v0.05.1: onboarding, 5 vistes, idioma i evidència llegible.
Ús: go build -o /tmp/xn ./cmd/xen-node && python3 cmd/xen-node/panell/e2e_v0051.py /tmp/xn
Dades sintètiques. No forma part del binari.
"""
import json, os, subprocess, sys, tempfile, time, urllib.request
from playwright.sync_api import sync_playwright

BIN = sys.argv[1] if len(sys.argv) > 1 else "/tmp/xn"
errors = []

def cal(cond, msg):
    print(("  ok   " if cond else "  FALLA"), msg)
    if not cond:
        errors.append(msg)

def arrenca(ias=()):
    home = tempfile.mkdtemp(prefix="xn-")
    env = os.environ.copy()
    env.update(HOME=home, XEN_NODE_DADES=os.path.join(home, "dades"), XEN_NODE_SENSE_NAVEGADOR="1", BROWSER="true", DISPLAY="", DO_NOT_TRACK="1")
    env.pop("APPDATA", None)
    if "claude" in ias:
        os.makedirs(os.path.join(home, ".config/Claude"), exist_ok=True)
        with open(os.path.join(home, ".config/Claude/claude_desktop_config.json"), "w") as f:
            f.write('{"mcpServers":{"altre":{"command":"x"}}}')
    proc = subprocess.Popen([BIN], env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    url = ""
    t0 = time.time()
    while time.time() - t0 < 8:
        line = proc.stdout.readline()
        if "http://" in line:
            url = line.strip().split()[-1]
            if not url.endswith("/"):
                url += "/"
            break
    if not url:
        proc.kill()
        raise RuntimeError("el panell no ha arrencat")
    return home, env, proc, url

def api(url, path, body=None):
    data = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request(url.rstrip("/") + path, data=data, method="GET" if body is None else "POST")
    if body is not None:
        req.add_header("Content-Type", "application/json")
        req.add_header("Origin", url.rstrip("/"))
    with urllib.request.urlopen(req) as r:
        return r.status, json.loads(r.read().decode())

def mcp_llegeix(home, env):
    cfg = json.load(open(os.path.join(home, ".config/Claude/claude_desktop_config.json")))
    s = cfg["mcpServers"]["9xadn"]
    q = subprocess.Popen([s["command"], *s.get("args", [])], env=env, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
    def envia(obj):
        q.stdin.write(json.dumps(obj) + "\n")
        q.stdin.flush()
    def rep():
        while True:
            line = q.stdout.readline()
            if not line:
                raise RuntimeError("MCP sense resposta")
            j = json.loads(line)
            if "id" in j:
                return j
    envia({"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": {"protocolVersion": "2025-06-18", "capabilities": {}, "clientInfo": {"name": "claude-ai", "version": "1"}}})
    rep()
    envia({"jsonrpc": "2.0", "method": "notifications/initialized"})
    envia({"jsonrpc": "2.0", "id": 2, "method": "tools/call", "params": {"name": "9x_memoria_llegeix", "arguments": {}}})
    rep()
    q.stdin.close()
    q.kill()

def text(page):
    return page.locator("#arrel").inner_text()

def main():
    with sync_playwright() as p:
        b = p.chromium.launch()

        print("Onboarding, idioma i 5 vistes")
        home, env, proc, url = arrenca()
        ctx = b.new_context(viewport={"width": 1280, "height": 800})
        page = ctx.new_page()
        page.goto(url)
        page.wait_for_selector("h1")
        t = text(page)
        cal("9xADN" in t and "Skip" in t, "onboarding mostra 9xADN i Skip")
        cal(page.locator(".pasos").count() == 1 and page.locator(".prog").count() == 1, "stepper i barra de progrés")
        cal("Organism" in t and "Connect AI" in t and "First check" in t, "etiquetes del stepper")
        cal(page.locator(".barra").count() == 0, "onboarding sense barra")
        cal(page.locator(".lang-q").count() == 1, "selector d'idioma a la capçalera")
        cal(page.locator(".capçalera").count() == 1, "capçalera de 56px present")
        page.click("button:has-text('ES')")
        page.wait_for_selector("h1:has-text('Elige qué vigila')")
        cal("Saltar" in text(page), "ES tradueix l'onboarding")
        page.click("button:has-text('CA')")
        page.wait_for_selector("h1:has-text('Tria què vigila')")
        cal("Salta" in text(page), "CA tradueix l'onboarding")
        page.click("button:has-text('EN')")
        page.wait_for_selector("h1:has-text('Choose what your organism watches')")
        page.click("button:has-text('Continue')")
        page.wait_for_selector("h1:has-text('Try it with Claude or Grok Build')")
        cal("Waiting for first read" in text(page), "pas 2 espera la lectura")
        page.click("button:has-text('Continue')")
        page.wait_for_selector("h1:has-text('Optional first check')")
        page.click("button:has-text('Check my Wi-Fi now')")
        page.wait_for_selector("text=Wi-Fi check", timeout=15000)
        vis = text(page)
        cal("[EVIDENCE]" not in vis and "hash " not in vis and "1 checks" not in vis, "pas 3 sense JSON cru")
        page.click("button:has-text('Go to Home')")
        page.wait_for_selector(".barra")
        cal(page.locator("nav button").count() == 5, "cinc ítems de navegació")
        for nom in ["Home", "Memory", "Exploration", "Your AIs", "Settings"]:
            cal(page.locator(f"nav button:has-text('{nom}')").count() == 1, f"nav {nom}")

        page.evaluate("""async () => {
          await fetch('/api/memoria', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({accio:'crea', clau:'Pressupost tancat projecte tramuntana', valor:'Pressupost tancat projecte tramuntana'})});
        }""")
        page.reload()
        page.wait_for_selector("h1")
        vis = text(page)
        cal("Pressupost tancat projecte tramuntana" in vis, "la nota humana surt a Home")
        cal("[EVIDENCE]" not in vis and "wifi-local" not in vis, "Home no mostra evidència crua")

        page.click("nav button:has-text('Memory')")
        page.wait_for_selector("h1:has-text('Memory')")
        vis = text(page)
        cal("Ask before changing a saved rule" in vis or "Before changing or deleting" in vis, "regles de plantilla visibles")
        cal("[EVIDENCE]" not in vis and "Scheduled exploration" not in vis, "Memory sense evidència crua")
        page.click("button:has-text('ES')")
        page.wait_for_selector("h1:has-text('Memoria')")
        vis = text(page)
        cal("Pregunta antes de cambiar una regla guardada" in vis, "regla de plantilla traduïda a ES")
        cal("Ask before changing a saved rule" not in vis, "la regla anglesa no es veu en ES")

        page.click("nav button:has-text('Exploración')")
        page.wait_for_selector("h1:has-text('Exploración')")
        vis = text(page)
        cal("Auditar el sitio" in vis and "Comprobar el Wi-Fi ahora" in vis, "Exploración té URL i Wi-Fi")
        cal("Revisión de Wi-Fi" in vis, "troballa Wi-Fi llegible")
        cal("[EVIDENCE]" not in vis and "1 checks" not in vis, "Exploración sense hash ni checks")
        st, expl = api(url, "/api/explora")
        if expl.get("canvis_pendents", 0) > 0:
            cal("Marcar como visto" in vis, "el botó de vistos surt si hi ha canvis pendents")
            page.click("button:has-text('Marcar como visto')")
            page.wait_for_timeout(400)
            cal("Marcar como visto" not in text(page), "el botó desapareix quan ja no hi ha canvis pendents")
        else:
            cal("Marcar como visto" not in vis, "sense canvis pendents no hi ha Marcar como visto")

        page.click("nav button:has-text('Tus IA')")
        page.wait_for_selector("h1:has-text('Tus IA')")
        vis = text(page)
        cal("Claude Desktop" in vis and "Grok Build" in vis, "Tus IA mostra els dos assistents")

        page.click("nav button:has-text('Ajustes')")
        page.wait_for_selector("h1:has-text('Ajustes')")
        vis = text(page)
        cal("Métricas anónimas" in vis, "mètriques a dalt d'Ajustes")
        cal("Réplica entre dispositivos" in vis and "Ed25519" not in vis, "la targeta de rèplica no porta Ed25519 al títol")
        cal(page.locator(".lang-q").count() == 1, "idioma només a la capçalera")
        cal("English" not in vis and "Català" not in vis, "Ajustes no té el selector d'idioma al mig")
        ctx.close(); proc.kill()

        print("Pas 2 es queda quan arriba la lectura MCP")
        home, env, proc, url = arrenca(["claude"])
        ctx = b.new_context(viewport={"width": 1280, "height": 800})
        page = ctx.new_page()
        page.goto(url)
        page.wait_for_selector("h1")
        page.click("button:has-text('Continue')")
        page.wait_for_selector("h1:has-text('Try it with Claude or Grok Build')")
        if page.locator("button:has-text('Connect Claude Desktop')").count():
            page.click("button:has-text('Connect Claude Desktop')")
            page.wait_for_timeout(400)
        mcp_llegeix(home, env)
        page.wait_for_selector("text=Connected and read", timeout=8000)
        cal(page.locator("h1").inner_text() == "Try it with Claude or Grok Build", "la lectura no treu del pas 2")
        ctx.close(); proc.kill()

        print("Explore now en un organisme fresc")
        home, env, proc, url = arrenca()
        ctx = b.new_context(viewport={"width": 1280, "height": 800})
        page = ctx.new_page()
        page.goto(url)
        page.wait_for_selector("h1")
        page.click("button:has-text('Skip')")
        page.wait_for_selector("button:has-text('Explore now')")
        page.click("button:has-text('Explore now')")
        page.wait_for_selector("h1:has-text('Exploration')")
        t = text(page)
        cal("Check Wi-Fi now" in t and "That did not work" not in t, "Explore now va a Exploration sense 400")
        cal("Mark as seen" not in t, "Exploration buida no mostra Mark as seen")
        st, body = api(url, "/api/explora")
        cal(st == 200 and body.get("llest") is False, "GET explora diu que encara no és llest")
        ctx.close(); proc.kill()
        b.close()

    if errors:
        print(f"\n{len(errors)} errors")
        sys.exit(1)
    print("\nTot be")

if __name__ == "__main__":
    main()
