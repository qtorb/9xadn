#!/usr/bin/env python3
"""Regressió v0.06.5: rèplica xifrada d'extrem a extrem al panell.
Ús: go build -o /tmp/xn ./cmd/xen-node && python3 cmd/xen-node/panell/e2e_v0064.py /tmp/xn
Dades sintètiques. No forma part del binari.
"""
import json, os, subprocess, sys, tempfile, time, urllib.request
from playwright.sync_api import sync_playwright

BIN = sys.argv[1] if len(sys.argv) > 1 else "/tmp/xn"
errors = []

def api(url, path, body=None):
    data = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request(url.rstrip("/") + path, data=data, method="GET" if body is None else "POST")
    if body is not None:
        req.add_header("Content-Type", "application/json")
        req.add_header("Origin", url.rstrip("/"))
    with urllib.request.urlopen(req) as r:
        return json.loads(r.read().decode())

def salta_benvinguda(url):
    try:
        api(url, "/api/installacio/sense", {})
    except Exception:
        pass

def cal(cond, msg):
    print(("  ok   " if cond else "  FALLA"), msg)
    if not cond:
        errors.append(msg)

def arrenca():
    home = tempfile.mkdtemp(prefix="xn-")
    env = os.environ.copy()
    env.update(HOME=home, XEN_NODE_DADES=os.path.join(home, "dades"), XEN_NODE_SENSE_NAVEGADOR="1", BROWSER="true", DISPLAY="", DO_NOT_TRACK="1")
    env.pop("APPDATA", None)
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
    return proc, url

def main():
    with sync_playwright() as p:
        b = p.chromium.launch()
        proc, url = arrenca()
        ctx = b.new_context(viewport={"width": 1440, "height": 900})
        page = ctx.new_page()
        page.goto(url)
        page.wait_for_selector("h1")
        page.click("button:has-text('EN')")
        page.wait_for_timeout(200)
        if page.locator("button:has-text('Create this organism')").count():
            page.locator("button:has-text('Create this organism')").first.click()
            page.wait_for_timeout(500)
        page.click("nav button:has-text('Settings')")
        page.wait_for_selector("h1:has-text('Settings')")
        page.click("button:has-text('Device replication')")
        page.wait_for_timeout(400)
        vis = page.locator("#arrel").inner_text()
        cal("end-to-end encrypted" in vis, "frase E2E en anglès")
        cal("sync service only sees encrypted files" in vis, "el servei de sync només veu fitxers xifrats")
        cal("Cursor" not in vis, "sense Cursor")
        page.click("button:has-text('ES')")
        page.wait_for_timeout(300)
        vis = page.locator("#arrel").inner_text()
        if "cifrada de extremo a extremo" not in vis and page.locator("button:has-text('Réplica entre dispositivos')").count():
            page.click("button:has-text('Réplica entre dispositivos')")
            page.wait_for_timeout(300)
            vis = page.locator("#arrel").inner_text()
        cal("cifrada de extremo a extremo" in vis, "frase E2E en castellà")
        page.click("button:has-text('CA')")
        page.wait_for_timeout(300)
        vis = page.locator("#arrel").inner_text()
        if "xifrada d’extrem a extrem" not in vis and page.locator("button:has-text('Rèplica entre dispositius')").count():
            page.click("button:has-text('Rèplica entre dispositius')")
            page.wait_for_timeout(300)
            vis = page.locator("#arrel").inner_text()
        cal("xifrada d’extrem a extrem" in vis, "frase E2E en català")
        proc.kill()
        b.close()
    if errors:
        print("FALLADES:", errors)
        sys.exit(1)
    print("tot ok")

if __name__ == "__main__":
    main()
