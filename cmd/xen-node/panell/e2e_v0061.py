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

def salta_benvinguda(url):
    try:
        api(url, "/api/installacio/sense", {})
    except Exception:
        pass

def cal(cond, msg):
    print(("  ok   " if cond else "  FALLA"), msg)
    if not cond:
        errors.append(msg)

def arrenca(ias=(), dnt=True):
    home = tempfile.mkdtemp(prefix="xn-")
    env = os.environ.copy()
    env.update(HOME=home, XEN_NODE_DADES=os.path.join(home, "dades"), XEN_NODE_SENSE_NAVEGADOR="1", BROWSER="true", DISPLAY="")
    if dnt:
        env["DO_NOT_TRACK"] = "1"
    else:
        env.pop("DO_NOT_TRACK", None)
        env.pop("XEN_TELEMETRIA", None)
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
    page.evaluate("window.scrollTo(0, 0)")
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
        page.wait_for_selector("h1:has-text('¿Qué quieres que haga tu organismo?')")
        page.locator("article.plantilla-carta").first.locator("button").click()
        page.wait_for_selector(".barra")

        print("Inicio y botón de crear")
        vis = text(page)
        cal(page.locator("button.org-nou").count() == 1, "botón + Nuevo organismo en la barra")
        cal("+ Nuevo organismo" in vis, "literal ES del botón")
        cal("Esta página muestra el organismo actual" in vis, "intro de Inicio")
        cal("Siguiente paso: Conecta Claude Desktop" not in vis, "Inicio no duplica el CTA del recorrido")
        cal(page.locator("nav button").count() == 5, "siguen cinco ítems de navegación")
        foto(page, "despues-inicio-es")

        print("Memoria")
        page.click("nav button:has-text('Memoria')")
        page.wait_for_selector("h1:text-is('Memoria')")
        vis = text(page)
        cal("Las reglas son lo que todas las IA deben seguir siempre" in vis, "reglas vs notas")
        cal("Ejemplo de regla" in vis and "Ejemplo:" in vis, "ejemplos visibles sin clic")
        cal("Proteger bloquea una nota" in vis and "Versiones anteriores" in vis, "Proteger y versiones junto a las acciones")
        cal("La memoria es lo que leen tus IA" not in vis, "sin intro duplicada")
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
            cal("Ver qué puertos" in vis, "lista de puertos detrás de un control secundario")
            page.click("summary:has-text('Ver qué puertos')")
            vis = text(page)
            cal("0.0.0.0:" in vis or "[::]:" in vis or "programa desconocido" in vis, "muestra los puertos concretos")
            cal("Ver puertos de este ordenador" in vis, "el siguiente paso apunta al filtro Puertos")
        foto(page, "despues-exploracion-es")

        print("Tus IA")
        page.click("nav button:has-text('Tus IA')")
        page.wait_for_selector("h1:has-text('Tus IA')")
        vis = text(page)
        cal("Mira qué puede leer cada IA" in vis, "intro Tus IA")
        cal("Copia esta pregunta" in vis, "pregunta de prueba explicada")
        cal("Para conectar una IA que no aparece" not in vis, "sin párrafo extra de conexión")
        foto(page, "despues-tus-ia-es")

        print("Ajustes")
        page.click("nav button:has-text('Ajustes')")
        page.wait_for_selector("h1:has-text('Ajustes')")
        vis = text(page)
        cal("Métricas anónimas" in vis, "telemetría arriba")
        cal("Encendidas por defecto. Un clic las apaga. Nunca tus notas, URL ni nombres de Wi-Fi." in vis, "redacción canónica intacta")
        cal("Vendrás pocas veces" in vis, "intro Ajustes")
        cal("Ajustes es para cosas que cambias poco" not in vis, "sin intro duplicada")
        cal("Ábrelo para copiar un organismo" in vis, "cada carta dice para qué abrirla")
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

        ctx.close(); proc.kill()

        print("Tus IA con una IA conectada")
        proc, url = arrenca(["claude"])
        ctx = b.new_context(viewport={"width": 1440, "height": 900})
        page = ctx.new_page()
        page.goto(url)
        page.wait_for_selector("h1")
        page.click("button:has-text('ES')")
        page.wait_for_timeout(200)
        page.wait_for_selector("h1:has-text('¿Qué quieres que haga tu organismo?')")
        page.locator("article.plantilla-carta").first.locator("button").click()
        page.wait_for_selector(".barra")
        page.click("nav button:has-text('Tus IA')")
        page.wait_for_selector("h1:has-text('Tus IA')")
        if page.locator("button:has-text('Conectar')").count():
            page.locator("button:has-text('Conectar')").first.click()
            page.wait_for_timeout(800)
        vis = text(page)
        cal("Ocultar los importes" in vis and "Oculta precios" in vis, "límites de lectura visibles con IA conectada")
        cal("Esta IA lee" in vis and "tus reglas" in vis, "dice organismo, reglas y notas visibles")
        foto(page, "despues-tus-ia-conectada-es")
        ctx.close(); proc.kill()

        print("Métricas por defecto ON")
        proc, url = arrenca(dnt=False)
        st, tel = api(url, "/api/telemetria")
        cal(st == 200 and tel.get("activa") is True and tel.get("bloquejada_env") is not True, "instalación normal: métricas ON")
        ctx = b.new_context(viewport={"width": 1440, "height": 900})
        page = ctx.new_page()
        page.goto(url)
        page.wait_for_selector("h1")
        page.click("button:has-text('ES')")
        page.wait_for_timeout(200)
        page.wait_for_selector("h1:has-text('¿Qué quieres que haga tu organismo?')")
        page.locator("article.plantilla-carta").first.locator("button").click()
        page.wait_for_selector(".barra")
        page.click("nav button:has-text('Ajustes')")
        page.wait_for_selector("h1:has-text('Ajustes')")
        cal(page.locator("[data-a=met]").get_attribute("aria-checked") == "true", "interruptor de métricas ON por defecto")
        foto(page, "despues-ajustes-metricas-on-es")
        ctx.close(); proc.kill(); b.close()

    if errors:
        print(f"\n{len(errors)} errors")
        sys.exit(1)
    print("\nTot be")

if __name__ == "__main__":
    main()
