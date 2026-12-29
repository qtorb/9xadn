#!/usr/bin/env python3
"""Regressió v0.05.2: favicon, títol de pestanya i recorregut de 4 passos.
Ús: go build -o /tmp/xn ./cmd/xen-node && python3 cmd/xen-node/panell/e2e_v0052.py /tmp/xn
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
            url = line.strip().split()[-1]
            if not url.endswith("/"):
                url += "/"
            break
    if not url:
        proc.kill()
        raise RuntimeError("el panell no ha arrencat")
    return proc, url

def get_raw(url, path):
    with urllib.request.urlopen(url.rstrip("/") + path) as r:
        return r.status, r.headers.get_content_type(), r.read()

def text(page):
    return page.locator("#arrel").inner_text()

def main():
    with sync_playwright() as p:
        b = p.chromium.launch()
        proc, url = arrenca()
        ctx = b.new_context(viewport={"width": 1440, "height": 900})
        page = ctx.new_page()
        morts = []
        page.on("response", lambda r: morts.append((r.status, r.url)) if r.status == 404 else None)

        print("Favicon i títol")
        st, ct, raw = get_raw(url, "/favicon.svg")
        cal(st == 200 and b"#0F766E" in raw and b"<svg" in raw, "/favicon.svg 200 amb marca 9xADN")
        st, ct, raw = get_raw(url, "/favicon.ico")
        cal(st == 200 and len(raw) > 16, "/favicon.ico 200")
        page.goto(url)
        page.wait_for_selector("h1")
        cal(page.title() == "9xADN · What do you want your organism to do?", "títol de primera vegada EN")
        html = page.content()
        cal('href="/favicon.svg"' in html, "index.html demana /favicon.svg")
        page.click("button:has-text('ES')")
        page.wait_for_selector("h1:has-text('¿Qué quieres que haga tu organismo?')")
        cal(page.title() == "9xADN · ¿Qué quieres que haga tu organismo?", "títol de primera vegada ES")
        page.click("button:has-text('CA')")
        page.wait_for_selector("h1:has-text('Què vols que faci el teu organisme?')")
        cal(page.title() == "9xADN · Què vols que faci el teu organisme?", "títol de primera vegada CA")
        page.click("button:has-text('EN')")
        page.wait_for_selector("h1:has-text('What do you want your organism to do?')")
        page.locator("article.plantilla-carta").first.locator("button").click()
        page.wait_for_selector("#via")
        cal(page.title() == "9xADN · Home", "títol Home EN")

        print("Recorregut de 4 passos")
        vis = text(page)
        cal("Your 9xADN journey" in vis, "carta del recorregut visible")
        cal("1 of 4 completed" in vis or "2 of 4 completed" in vis, "recompte viu del recorregut")
        cal(page.locator(".via-prog").count() == 1, "barra de progrés")
        cal(page.locator(".via-pas").count() == 4, "quatre passos")
        cal("Organism created" in vis and "AI connected" in vis and "First exploration" in vis, "etiquetes dels passos")
        cal("Replica on another computer" in vis, "pas opcional de rèplica")
        cal(page.locator(".via-pas.ara").count() == 1, "el pas següent queda marcat")
        cal(page.locator(".via-cta").count() == 1, "CTA d'un clic al pas següent")
        ample = page.locator(".llen").evaluate("e => getComputedStyle(e).maxWidth")
        cal(ample == "920px", "contenidor centrat a 920px")
        page.click("button:has-text('Hide')")
        page.wait_for_timeout(200)
        cal(page.locator("#via").count() == 0, "Ocultar amaga el recorregut")
        page.reload()
        page.wait_for_selector("h1")
        cal(page.locator("#via").count() == 0, "l'ocultació es desa")
        page.click("nav button:has-text('Settings')")
        page.wait_for_selector("h1:has-text('Settings')")
        cal(page.title() == "9xADN · Settings", "títol Settings")
        page.click("button.set-obrir:has-text('Onboarding guide and app')")
        page.wait_for_selector("button:has-text('Show the journey on Home')")
        page.click("button:has-text('Show the journey on Home')")
        page.wait_for_selector("#via")
        cal("Your 9xADN journey" in text(page), "Ajustos torna a mostrar el recorregut")

        page.click("nav button:has-text('Memory')")
        page.wait_for_selector("h1:has-text('Memory')")
        cal(page.title() == "9xADN · Memory", "títol Memory")
        page.click("nav button:has-text('Exploration')")
        page.wait_for_selector("h1:has-text('Exploration')")
        cal(page.title() == "9xADN · Exploration", "títol Exploration")
        page.click("nav button:has-text('Your AIs')")
        page.wait_for_selector("h1:has-text('Your AIs')")
        cal(page.title() == "9xADN · Your AIs", "títol Your AIs")

        page.click("button:has-text('ES')")
        page.wait_for_timeout(200)
        page.click("nav button:has-text('Inicio')")
        page.wait_for_selector("#via")
        cal(page.title() == "9xADN · Inicio", "títol Inicio ES")
        vis = text(page)
        cal("Tu recorrido con 9xADN" in vis and "Ocultar" in vis, "recorregut en ES")
        cal("Your 9xADN journey" not in vis and "Hide" not in vis, "sense anglès filtrat a Inicio ES")
        page.click("nav button:has-text('Memoria')")
        page.wait_for_selector("h1:has-text('Memoria')")
        cal(page.title() == "9xADN · Memoria", "títol Memoria ES")
        page.click("nav button:has-text('Exploración')")
        page.wait_for_selector("h1:has-text('Exploración')")
        cal(page.title() == "9xADN · Exploración", "títol Exploración ES")
        page.click("nav button:has-text('Tus IA')")
        page.wait_for_selector("h1:has-text('Tus IA')")
        cal(page.title() == "9xADN · Tus IA", "títol Tus IA ES")
        page.click("nav button:has-text('Ajustes')")
        page.wait_for_selector("h1:has-text('Ajustes')")
        cal(page.title() == "9xADN · Ajustes", "títol Ajustes ES")

        page.click("nav button:has-text('Inicio')")
        page.wait_for_selector("#via")
        page.click(".via-cta")
        page.wait_for_selector("h1:has-text('Tus IA')")
        cal(True, "el CTA del pas 2 porta a Tus IA")

        page.click("button:has-text('CA')")
        page.click("nav button:has-text('Inici')")
        page.wait_for_selector("#via")
        vis = text(page)
        cal(page.title() == "9xADN · Inici", "títol Inici CA")
        cal("El teu recorregut amb 9xADN" in vis and "Amaga" in vis, "recorregut en CA")

        cal(not morts, "cap 404: " + ", ".join(u for _, u in morts))
        vis = text(page)
        cal("[EVIDENCE]" not in vis and "innerHTML" not in vis, "sense evidència crua")
        ctx.close(); proc.kill()
        b.close()

    if errors:
        print(f"\n{len(errors)} errors")
        sys.exit(1)
    print("\nTot be")

if __name__ == "__main__":
    main()
