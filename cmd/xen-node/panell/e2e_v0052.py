#!/usr/bin/env python3
"""Regressió v0.05.2: favicon, títol de pestanya i recorregut de 4 passos.
Ús: go build -o /tmp/xn ./cmd/xen-node && python3 cmd/xen-node/panell/e2e_v0052.py /tmp/xn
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

def get_raw(url, path):
    with urllib.request.urlopen(url.rstrip("/") + path) as r:
        return r.status, r.headers.get_content_type(), r.read()

def text(page):
    return page.locator("#arrel").inner_text()

proc = None

def main():
    global proc
    try:
        _main()
    finally:
        if proc:
            proc.kill()

def _main():
    global proc
    with sync_playwright() as p:
        b = p.chromium.launch()
        proc, url = arrenca()
        ctx = b.new_context(viewport={"width": 1440, "height": 900})
        page = ctx.new_page()
        morts = []
        page.on("response", lambda r: morts.append((r.status, r.url)) if r.status == 404 else None)

        print("Favicon i títol")
        st, ct, raw = get_raw(url, "/favicon.svg")
        cal(st == 200 and b"#00A39A" in raw and b"<svg" in raw, "/favicon.svg 200 amb marca 9xADN")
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
        page.wait_for_function("() => document.title === '9xADN · Home'")
        cal(page.title() == "9xADN · Home", "títol Home EN")

        print("Passos de primera vegada, sense el recorregut antic")
        vis = text(page)
        cal("Your 9xADN journey" not in vis and "of 4 completed" not in vis, "el recorregut antic no surt a Inici")
        cal(page.locator("#via").count() == 0, "sense carta del recorregut")
        cal("Connect Claude" in vis or "Copy the question" in vis, "el pas actual és visible")
        cal(page.locator("#avis-passos li").count() == 5, "hi ha cinc passos amb la instal·lació")
        ample = page.locator(".llen").evaluate("e => getComputedStyle(e).maxWidth")
        cal(ample == "920px", "contenidor centrat a 920px")
        page.click("nav button:has-text('Settings')")
        page.wait_for_selector("h1:has-text('Settings')")
        cal(page.title() == "9xADN · Settings", "títol Settings")
        page.click("button.set-obrir:has-text('Onboarding guide and app')")
        page.wait_for_selector("button:has-text('Reopen onboarding guide')")
        cal("Show the journey on Home" not in text(page), "Ajustos ja no ofereix el recorregut antic")

        page.click("nav button:has-text('Memory')")
        page.wait_for_selector("h1:text-is('Memory')")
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
        page.wait_for_selector("#avis-estat")
        page.wait_for_function("() => document.title === '9xADN · Inicio'")
        cal(page.title() == "9xADN · Inicio", "títol Inicio ES")
        vis = text(page)
        cal("Tu recorrido con 9xADN" not in vis, "sense recorregut antic en ES")
        cal("Your 9xADN journey" not in vis and "Hide" not in vis, "sense anglès filtrat a Inicio ES")
        cal("Conecta" in vis or "Copia la pregunta" in vis, "pas actual en ES")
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
        page.wait_for_function("() => document.title === '9xADN · Inicio'")
        page.wait_for_selector("#avis-estat button.pri")
        pri = page.locator("#avis-estat button.pri")
        cal(pri.count() == 1, "Inici ES té un botó principal")
        etiqueta = pri.inner_text()
        cal("Conecta" in etiqueta or "Copia la pregunta" in etiqueta, "el botó principal d'Inici és connectar o copiar: " + etiqueta)
        pri.click()
        page.wait_for_timeout(600)
        despres = text(page)
        if "Conecta" in etiqueta:
            cal("Copia la pregunta" in despres or "conectado" in despres, "Conecta Claude deixa Claude connectat i demana copiar la pregunta")
        else:
            cal("Ahora pégala en Claude y envíala" in despres or "Ara enganxa-la a Claude i envia-la" in despres, "Copia la pregunta deixa el pas 5: ara enganxa-la i envia-la")
        page.wait_for_timeout(500)
        if "pasos" in page.title() or "passos" in page.title() or "steps" in page.title().lower():
            page.goto(url + "#primera-vegada")
            page.wait_for_selector("button[data-a='obsalta'], button[data-a='obcontinua']")
            if page.locator("button[data-a='obsalta']").count() == 0:
                page.click("button[data-a='obcontinua']")
                page.wait_for_selector("button[data-a='obsalta']")
            page.click("button[data-a='obsalta']")
            page.wait_for_function("() => /Inicio|Home|Inici/.test(document.title)")

        page.click("button:has-text('CA')")
        page.click("nav button:has-text('Inici')")
        page.wait_for_selector("#avis-estat")
        vis = text(page)
        cal(page.title() == "9xADN · Inici", "títol Inici CA")
        cal("El teu recorregut amb 9xADN" not in vis, "sense recorregut antic en CA")
        cal("Connecta" in vis or "Copia la pregunta" in vis, "pas actual en CA")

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
