#!/usr/bin/env python3
"""Regressió v0.06.1: panell pedagògic, crear organisme, troballes llegibles.
Ús: go build -o /tmp/xn ./cmd/xen-node && python3 cmd/xen-node/panell/e2e_v0061.py /tmp/xn [carpeta]
Dades sintètiques. No forma part del binari.
"""
import json, os, subprocess, sys, tempfile, time, urllib.request
from playwright.sync_api import sync_playwright

BIN = sys.argv[1] if len(sys.argv) > 1 else "/tmp/xn"
CAP = sys.argv[2] if len(sys.argv) > 2 else ""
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
    page.wait_for_timeout(3200)
    page.screenshot(path=os.path.join(CAP, nom + ".png"), full_page=True)

def main():
    with sync_playwright() as p:
        b = p.chromium.launch()
        proc, url = arrenca()
        ctx = b.new_context(viewport={"width": 1440, "height": 900})
        page = ctx.new_page()
        page.goto(url)
        page.wait_for_selector("h1")
        page.click("button:has-text('ES')")
        page.wait_for_timeout(200)
        page.click("button:has-text('Saltar')")
        page.wait_for_selector(".barra")

        print("Inicio y botón de crear")
        vis = text(page)
        cal(page.locator("button.org-nou").count() == 1, "botón + Nuevo organismo en la barra")
        cal("+ Nuevo organismo" in vis, "literal ES del botón")
        cal("Inicio muestra este organismo" in vis, "intro de Inicio")
        cal(page.locator("nav button").count() == 5, "siguen cinco ítems de navegación")
        foto(page, "despues-inicio-es")

        print("Memoria")
        page.click("nav button:has-text('Memoria')")
        page.wait_for_selector("h1:has-text('Memoria')")
        vis = text(page)
        cal("Las reglas son lo que todas las IA deben seguir siempre" in vis, "reglas vs notas")
        cal("Cómo funciona?" in vis, "ayuda desplegable")
        page.click("summary:has-text('Cómo funciona?')")
        vis = text(page)
        cal("Protege una nota" in vis and "Versiones anteriores" in vis, "Protegerla y versiones explicadas")
        foto(page, "despues-memoria-es")

        print("Exploración")
        page.click("nav button:has-text('Exploración')")
        page.wait_for_selector("h1:has-text('Exploración')")
        vis = text(page)
        cal("1. Este ordenador" in vis and "2. Wi-Fi de este ordenador" in vis and "3. Un sitio que elijas" in vis, "flujo guiado")
        cal("Comprobar este ordenador ahora" in vis and "Comprobar el Wi-Fi ahora" in vis and "Auditar el sitio" in vis, "acciones de comprobación")
        cal("Cuando esto está encendido" in vis, "interruptor programado explicado")
        cal("Ver datos técnicos" not in vis, "sin volcado técnico por defecto")
        page.click("button:has-text('Comprobar el Wi-Fi ahora')")
        page.wait_for_selector("text=Revisión de Wi-Fi", timeout=25000)
        vis = text(page)
        cal("[EVIDENCE]" not in vis and "Ver datos técnicos" not in vis, "hallazgo Wi-Fi sin JSON")
        if "puertos locales abiertos" in vis:
            cal("aceptan conexiones de otros equipos" in vis, "explica los puertos 0.0.0.0")
        foto(page, "despues-exploracion-es")

        print("Tus IA")
        page.click("nav button:has-text('Tus IA')")
        page.wait_for_selector("h1:has-text('Tus IA')")
        vis = text(page)
        cal("Esta página muestra qué IA pueden leer" in vis, "intro Tus IA")
        cal("Copia esta pregunta" in vis, "pregunta de prueba explicada")
        cal("Sin conectar" in vis, "cómo conectar una IA")
        foto(page, "despues-tus-ia-es")

        print("Ajustes")
        page.click("nav button:has-text('Ajustes')")
        page.wait_for_selector("h1:has-text('Ajustes')")
        vis = text(page)
        cal("Métricas anónimas" in vis, "telemetría arriba")
        cal("Encendidas por defecto. Un clic las apaga. Nunca tus notas, URL ni nombres de Wi-Fi." in vis, "redacción canónica intacta")
        cal("Cada tarjeta dice qué es, qué cambia y por qué" in vis, "intro Ajustes")
        foto(page, "despues-ajustes-es")

        print("Crear organismo")
        page.click("button.org-nou")
        page.wait_for_selector("h1:has-text('Crear un organismo nuevo')")
        vis = text(page)
        cal("Defensa integral" in vis and "Empezar en blanco" in vis, "plantillas con frase llana")
        cal("Guardián SEO técnico" in vis, "plantilla SEO")
        foto(page, "despues-nou-organisme-es")
        page.click("button.tria-o:has-text('Defensa integral')")
        page.click("button:has-text('Crear este organismo')")
        page.wait_for_selector("h1:has-text('Defensa integral')")
        st, orgs = api(url, "/api/organismes")
        cal(st == 200 and any(o.get("plantilla_origen") == "integral-defense" for o in orgs.get("organismes", [])), "organismo Integral Defense creado")
        cal(any(o.get("id") == "multi-llm-context" for o in orgs.get("organismes", [])), "el organismo inicial sigue")
        st, onb = api(url, "/api/onboarding")
        cal(onb.get("estat") != "in_progress", "crear no reabre el onboarding")

        print("Catalán")
        page.click("button:has-text('CA')")
        page.click("nav button:has-text('Inici')")
        page.wait_for_selector(".barra")
        vis = text(page)
        cal("+ Nou organisme" in vis, "botón CA")
        foto(page, "despues-inici-ca")

        ctx.close(); proc.kill(); b.close()

    if errors:
        print(f"\n{len(errors)} errors")
        sys.exit(1)
    print("\nTot be")

if __name__ == "__main__":
    main()
