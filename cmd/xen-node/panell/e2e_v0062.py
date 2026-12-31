#!/usr/bin/env python3
"""Regressió v0.06.2: Inici amb plantilles, activació per URL, memòria sense demo.
Ús: go build -o /tmp/xn ./cmd/xen-node && python3 cmd/xen-node/panell/e2e_v0062.py /tmp/xn [carpeta]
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

def api(url, path, body=None):
    data = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request(url.rstrip("/") + path, data=data, method="GET" if body is None else "POST")
    if body is not None:
        req.add_header("Content-Type", "application/json")
        req.add_header("Origin", url.rstrip("/"))
    with urllib.request.urlopen(req) as r:
        return r.status, json.loads(r.read().decode())

def text(page):
    return page.locator("#arrel").inner_text()

def foto(page, nom):
    if not CAP:
        return
    os.makedirs(CAP, exist_ok=True)
    page.wait_for_timeout(400)
    page.evaluate("window.scrollTo(0, 0)")
    page.screenshot(path=os.path.join(CAP, nom + ".png"), full_page=True)

def main():
    with sync_playwright() as p:
        b = p.chromium.launch()

        print("Primera vegada ES")
        proc, url = arrenca()
        ctx = b.new_context(viewport={"width": 1440, "height": 900})
        page = ctx.new_page()
        page.goto(url)
        page.wait_for_selector("h1")
        page.click("button:has-text('ES')")
        page.wait_for_selector("h1:has-text('¿Qué quieres que haga tu organismo?')")
        vis = text(page)
        cal("Memoria compartida para tus IA" in vis, "carta memòria compartida")
        cal("Defensa integral" in vis, "carta defensa integral")
        cal("Guardián SEO técnico" in vis, "carta SEO")
        cal("Ver todas las plantillas" in vis, "veure totes")
        cal("Tramuntana" not in vis, "sense demo Tramuntana")
        cal(page.locator("button:has-text('Crear este organismo')").count() >= 3, "un botó de crear per carta")
        foto(page, "inicio-plantillas-es")
        page.locator("article.plantilla-carta").nth(1).locator("button").click()
        page.wait_for_selector(".barra")
        vis = text(page)
        cal("Defensa integral" in vis, "Inici després de crear")
        cal("Tu recorrido con 9xADN" not in vis, "el recorregut antic ja no surt")
        cal(page.locator("button.pri:has-text('Activar')").count() == 0, "Activar capacitats no és l'acció primària")
        cal(page.locator("#avis-estat button.pri").count() == 1, "Inici té un sol botó primari")
        foto(page, "inicio-despues-crear-es")
        page.click("nav button:has-text('Memoria')")
        page.wait_for_selector("h1:has-text('Memoria')")
        vis = text(page)
        cal("Tramuntana" not in vis and "1.200" not in vis, "Memoria sense notes demo")
        cal("[EVIDENCIA]" not in vis and "[HIPÓTESIS]" not in vis, "regles sense etiquetes crues")
        cal("Separa los hechos de las suposiciones" in vis, "regla en llenguatge planer")
        cal("Aún no hay notas" in vis, "estat buit de notes")
        foto(page, "memoria-vacia-es")
        ctx.close(); proc.kill()

        print("Activació per URL")
        proc, url = arrenca()
        ctx = b.new_context(viewport={"width": 1440, "height": 900})
        page = ctx.new_page()
        page.goto(url.rstrip("/") + "/?activa=seo-technical-guardian&lang=es")
        page.wait_for_selector("text=¿Crear este organismo?")
        vis = text(page)
        cal("Guardián SEO técnico" in vis, "plantilla preseleccionada")
        cal("solo eligió la plantilla" in vis, "avís que l'enllaç no crea")
        cal("exploración queda apagada" in vis, "exploració apagada")
        st, orgs = api(url, "/api/organismes")
        cal(st == 200 and orgs.get("primera_vegada") is True, "GET activa no crea")
        foto(page, "activacio-confirmacio-es")
        page.click("button:has-text('Crear este organismo')")
        page.wait_for_selector(".barra")
        st, orgs = api(url, "/api/organismes")
        cal(any("SEO" in (o.get("nom") or "") or o.get("plantilla_origen") in ("custom", "seo-technical-guardian") for o in orgs.get("organismes", [])), "organisme SEO creat després de confirmar")
        ctx.close(); proc.kill()

        print("lang invalid")
        proc, url = arrenca()
        ctx = b.new_context(viewport={"width": 1280, "height": 800})
        page = ctx.new_page()
        page.goto(url.rstrip("/") + "/?lang=constructor")
        page.wait_for_selector("h1")
        vis = text(page)
        cal("What do you want your organism to do?" in vis, "lang constructor no deixa la pantalla en blanc")
        cal(page.evaluate("() => localStorage.getItem('9xadn_lang')") != "constructor", "no desa un idioma invalid")
        ctx.close(); proc.kill()

        print("Id desconegut")
        proc, url = arrenca()
        ctx = b.new_context(viewport={"width": 1280, "height": 800})
        page = ctx.new_page()
        page.goto(url.rstrip("/") + "/?activa=no-existeix&lang=ca")
        page.wait_for_selector("h1:has-text('Què vols que faci el teu organisme?')")
        vis = text(page)
        cal("Veure totes les plantilles" in vis, "id desconegut mostra el selector")
        foto(page, "inicio-plantillas-ca")
        ctx.close(); proc.kill()
        b.close()

    if errors:
        print(f"\n{len(errors)} errors")
        sys.exit(1)
    print("\nTot be")

if __name__ == "__main__":
    main()
