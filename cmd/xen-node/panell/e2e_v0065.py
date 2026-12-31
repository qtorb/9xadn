#!/usr/bin/env python3
"""Regressió v0.06.5: nom localitzat de Memoria compartida, una fila per
dispositiu a Réplica i text llegible del canvi pendent de la rèplica.
Ús: go build -o /tmp/xn ./cmd/xen-node && python3 cmd/xen-node/panell/e2e_v0065.py /tmp/xn [carpeta]
Dades sintètiques. No forma part del binari.
"""
import json, os, socket, subprocess, sys, tempfile, time, urllib.request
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

def port_lliure():
    s = socket.socket(); s.bind(("127.0.0.1", 0)); p = s.getsockname()[1]; s.close()
    assert p != 18787
    return p

def arrenca_defecte():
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

def arrenca_instancia(nom):
    home = tempfile.mkdtemp(prefix="xn-" + nom)
    casa, bustia = os.path.join(home, "casa"), os.path.join(home, "bustia")
    os.makedirs(bustia, exist_ok=True)
    env = dict(os.environ, HOME=home, XEN_NODE_SENSE_NAVEGADOR="1", BROWSER="true", DO_NOT_TRACK="1")
    subprocess.run([BIN, "inicialitza", "--casa", casa, "--node", "dispositiu:prova-" + nom, "--propietari", "propietari-prova"], env=env, capture_output=True)
    port = port_lliure()
    proc = subprocess.Popen([BIN, "panell", "--casa", casa, "--bustia", bustia, "--addr", "127.0.0.1:%d" % port], env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    url = "http://127.0.0.1:%d/" % port
    for _ in range(80):
        try:
            api(url, "/api/estat"); break
        except Exception:
            time.sleep(0.15)
    salta_benvinguda(url)
    return proc, url

def foto(page, nom):
    if not CAP:
        return
    os.makedirs(CAP, exist_ok=True)
    page.wait_for_timeout(300)
    page.screenshot(path=os.path.join(CAP, nom + ".png"), full_page=True)

LANGS = {
    "es": ("ES", "Memoria compartida para tus IA", "Memoria compartida", "Crear este organismo", "Nuevo organismo", "Ajustes", "Réplica entre dispositivos"),
    "ca": ("CA", "Memòria compartida per a les teves IA", "Memòria compartida", "Crea aquest organisme", "Nou organisme", "Ajustos", "Rèplica entre dispositius"),
    "en": ("EN", "Shared memory for your AIs", "Shared memory", "Create this organism", "New organism", "Settings", "Device replication"),
}

def noms(url):
    return [(o.get("id"), o.get("nom"), o.get("plantilla_origen")) for o in api(url, "/api/organismes").get("organismes", [])]

def main():
    procs = []
    with sync_playwright() as p:
        b = p.chromium.launch()
        for lang, (boto_lang, carta, esperat, crear, nou, ajustos, replica) in LANGS.items():
            print("Primera vegada", lang)
            proc, url = arrenca_defecte(); procs.append(proc)
            page = b.new_context(viewport={"width": 1440, "height": 900}).new_page()
            page.goto(url)
            page.wait_for_selector("h1")
            page.click("button:has-text('%s')" % boto_lang)
            page.wait_for_timeout(300)
            card = page.locator("article.plantilla-carta", has_text=carta).first
            card.locator("button").click()
            page.wait_for_timeout(800)
            if not page.locator(".barra").count():
                btn = page.get_by_role("button", name=crear, exact=True)
                if btn.count():
                    btn.first.click()
            page.wait_for_selector(".barra", timeout=15000)
            page.wait_for_timeout(500)
            ns = noms(url)
            cal(len(ns) == 1 and ns[0][1] == esperat and ns[0][0] == "multi-llm-context", "%s: primera vegada crea «%s» amb id multi-llm-context: %s" % (lang, esperat, ns))
            cal("Multi-LLM Context" not in page.locator("body").inner_text(), "%s: la interfície no mostra Multi-LLM Context" % lang)
            foto(page, "nom-%s-primera-vegada" % lang)

            print("+ Nou organisme", lang)
            page.locator("button:has-text('%s')" % nou).first.click()
            page.wait_for_timeout(500)
            card = page.locator("button.tria-o", has_text=carta).first
            if card.count():
                card.click()
            page.get_by_role("button", name=crear, exact=True).first.click()
            page.wait_for_timeout(1000)
            ns = noms(url)
            nous = [n for n in ns if n[2] == "multi-llm-context"]
            cal(len(ns) == 2 and len(nous) == 2 and all(n[1] == esperat for n in nous), "%s: + Nou organisme crea «%s»: %s" % (lang, esperat, ns))
            foto(page, "nom-%s-nou-organisme" % lang)
            page.context.close(); proc.kill()

        print("Réplica: una fila per dispositiu i text del canvi pendent")
        pa, ua = arrenca_instancia("a"); pb, ub = arrenca_instancia("b"); procs += [pa, pb]
        sync = tempfile.mkdtemp(prefix="sync-")
        ids = []
        for u in (ua, ub):
            o = api(u, "/api/organismes", {"nom": "Organisme de prova", "missio": "prova"})
            ids.append(o.get("id") or o.get("organisme", {}).get("id"))
        assert ids[0] == ids[1], ids
        pages = {}
        for nom, u in (("a", ua), ("b", ub)):
            pg = b.new_context(viewport={"width": 1440, "height": 900}).new_page()
            pg.goto(u + "?lang=es")
            pg.wait_for_selector("h1")
            pg.click("nav button:has-text('Ajustes')")
            pg.click("button:has-text('Réplica entre dispositivos')")
            pg.locator("form[data-rpl] button", has_text="Guardar la carpeta").wait_for()
            pg.locator("#e-rpl").fill(sync)
            pg.locator("form[data-rpl] button", has_text="Guardar la carpeta").click()
            pg.wait_for_timeout(800)
            pages[nom] = pg
        for me, other in (("a", ub), ("b", ua)):
            code = api(other, "/api/replica")["parell"]
            pg = pages[me]
            pg.locator("#e-pair").fill(code)
            pg.get_by_role("button", name="Autorizar", exact=True).click()
            pg.wait_for_timeout(1000)
        regla = "Regla replicada de prova: respon en català."
        api(ua, "/api/organismes/regles", {"organisme": ids[0], "accio": "crea", "titol": "Prova", "regla": regla})
        api(ua, "/api/replica/sync", {})
        api(ub, "/api/replica/sync", {})
        vb = api(ub, "/api/replica")
        cal(any(c.get("remot") == regla for c in vb.get("conflictes") or []), "B té el canvi pendent")
        pg = pages["b"]
        pg.reload()
        pg.wait_for_selector("h1")
        pg.click("nav button:has-text('Ajustes')")
        boto = pg.locator("button.set-obrir", has_text="Réplica entre dispositivos").first
        if boto.count() and boto.get_attribute("aria-expanded") != "true":
            boto.click()
        pg.wait_for_timeout(800)
        files = pg.locator("li.org-f")
        textos = [files.nth(i).inner_text() for i in range(files.count())]
        revocar = pg.get_by_role("button", name="Revocar", exact=True).count()
        propi = vb.get("device_name")
        cal(len(textos) == 1 and revocar == 1, "un sol ordinador aparellat, una sola fila amb Revocar: %s (Revocar=%d)" % (textos, revocar))
        cal(not any(propi and propi in x for x in textos), "aquest ordinador no surt com a altre dispositiu: %s" % textos)
        cos = pg.locator("body").inner_text()
        cal(regla in cos, "el canvi pendent mostra el text de la regla")
        cal("regla: rh-" not in cos, "el canvi pendent no mostra l'identificador")
        cal(pg.locator(".repl-conflicte-text").count() == 1 and "<" not in pg.locator(".repl-conflicte-text").first.inner_html().replace("&lt;", ""), "text del conflicte com a text, no HTML")
        foto(pg, "replica-b-una-fila-i-text")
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
