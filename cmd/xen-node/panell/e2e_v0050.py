#!/usr/bin/env python3
"""Regressió de la UI v0.05.0: onboarding, lectura MCP, Explore now i idioma.
Ús: go build -o /tmp/xn ./cmd/xen-node && python3 cmd/xen-node/panell/e2e_v0050.py /tmp/xn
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
            url = line.strip().split()[-1].rstrip(".")
            if not url.endswith("/"):
                url += "/"
            break
    if not url:
        proc.kill()
        raise RuntimeError("el panell no ha arrencat")
    salta_benvinguda(url)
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

def main():
    with sync_playwright() as p:
        b = p.chromium.launch()

        print("Reobrir la guia amb dades_usades")
        home, env, proc, url = arrenca()
        ctx = b.new_context(viewport={"width": 1280, "height": 800})
        page = ctx.new_page()
        page.goto(url)
        page.wait_for_selector("h1")
        page.locator("article.plantilla-carta").first.locator("button").click()
        page.wait_for_selector(".barra")
        page.evaluate("""async () => {
          await fetch('/api/memoria', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({accio:'crea', clau:'nota', valor:'activitat'})});
        }""")
        page.click("nav button:has-text('Settings')")
        page.click("button.set-obrir:has-text('Onboarding guide and app')")
        page.click("button:has-text('Reopen onboarding guide')")
        page.wait_for_selector("h1:has-text('What do you want your organism to do?')")
        t = page.locator("#arrel").inner_text()
        cal("Continue" in t and "Shared memory for your AIs" in t, "reobrir mostra el pas 1 amb Continue")
        cal(page.locator(".barra").count() == 0, "reobrir treu la barra")
        page.click("button:has-text('CA')")
        page.wait_for_selector("h1:has-text('Què vols que faci el teu organisme?')")
        cal("Salta" in page.locator("#arrel").inner_text(), "el selector CA funciona durant l'onboarding")
        page.click("button:has-text('ES')")
        page.wait_for_selector("h1:has-text('¿Qué quieres que haga tu organismo?')")
        cal("Saltar" in page.locator("#arrel").inner_text(), "el selector ES funciona durant l'onboarding")
        ctx.close(); proc.kill()

        print("Pas 2 es queda quan arriba la lectura MCP")
        home, env, proc, url = arrenca(["claude"])
        ctx = b.new_context(viewport={"width": 1280, "height": 800})
        page = ctx.new_page()
        page.goto(url)
        page.wait_for_selector("h1")
        page.locator("article.plantilla-carta").first.locator("button").click()
        page.wait_for_selector(".barra")
        page.click("nav button:has-text('Settings')")
        page.click("button.set-obrir:has-text('Onboarding guide and app')")
        page.click("button:has-text('Reopen onboarding guide')")
        page.wait_for_selector("h1:has-text('What do you want your organism to do?')")
        page.click("button:has-text('Continue')")
        page.wait_for_selector("h1:has-text('Try it with Claude or Grok Build')")
        if page.locator("button:has-text('Connect Claude Desktop')").count():
            page.click("button:has-text('Connect Claude Desktop')")
            page.wait_for_timeout(400)
        mcp_llegeix(home, env)
        page.wait_for_selector("text=Connected and read", timeout=8000)
        cal(page.locator("h1").inner_text() == "Try it with Claude or Grok Build", "la lectura no treu del pas 2")
        cal("✓" in page.locator("#arrel").inner_text(), "estat verd de lectura")
        page.click("button:has-text('Continue')")
        page.wait_for_selector("h1:has-text('Optional first check')")
        cal(True, "Continue porta al pas 3")
        ctx.close(); proc.kill()

        print("Explore now en un organisme fresc")
        home, env, proc, url = arrenca()
        ctx = b.new_context(viewport={"width": 1280, "height": 800})
        page = ctx.new_page()
        page.goto(url)
        page.wait_for_selector("h1")
        page.locator("article.plantilla-carta").first.locator("button").click()
        page.wait_for_selector("button:has-text('Explore now')")
        page.click("button:has-text('Explore now')")
        page.wait_for_selector("h1:has-text('Exploration')")
        t = page.locator("#arrel").inner_text()
        cal("Check Wi-Fi" in t and "That did not work" not in t, "Explore now va a Exploration sense 400")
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
