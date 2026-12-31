#!/usr/bin/env python3
"""Panell nou: activació de capacitats i targeta Tier B. Dades sintètiques."""
import hashlib, json, os, subprocess, sys, tempfile, time, urllib.request
from playwright.sync_api import sync_playwright

BIN = sys.argv[1]
errors = []

def salta_benvinguda(url):
    try:
        req = urllib.request.Request(url.rstrip("/") + "/api/installacio/sense", data=b"{}", method="POST")
        req.add_header("Content-Type", "application/json")
        req.add_header("Origin", url.rstrip("/"))
        urllib.request.urlopen(req).read()
    except Exception:
        pass

def cal(c, x):
    if not c:
        errors.append(x)
        print("  FALLA", x)
    else:
        print("  ok   ", x)

def sha(v):
    return hashlib.sha256(v.encode()).hexdigest()

def mcp(casa, bustia, env, crides):
    q = subprocess.Popen([BIN, "mcp", "--casa", casa, "--bustia", bustia], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=env, text=True)
    def envia(i, method, params):
        q.stdin.write(json.dumps({"jsonrpc": "2.0", **({"id": i} if i else {}), "method": method, "params": params}) + "\n")
        q.stdin.flush()
    def rep(i):
        t0 = time.time()
        while time.time() - t0 < 8:
            line = q.stdout.readline()
            if not line:
                break
            j = json.loads(line)
            if j.get("id") == i:
                return j
        raise RuntimeError("sense resposta MCP")
    envia(1, "initialize", {"protocolVersion": "2025-06-18", "capabilities": {}, "clientInfo": {"name": "grok-shell", "version": "1"}})
    rep(1)
    envia(0, "notifications/initialized", {})
    out = []
    n = 2
    for name, args in crides:
        envia(n, "tools/call", {"name": name, "arguments": args})
        r = rep(n)
        out.append(r["result"]["content"][0]["text"] if r.get("result") else json.dumps(r))
        n += 1
    q.stdin.close()
    q.kill()
    return out

def api(p, ruta, cos=None):
    return p.evaluate("""async ([ruta, cos]) => {
      const r = await fetch(ruta, cos === undefined || cos === null ? { cache: 'no-store' } : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(cos) });
      const j = await r.json().catch(() => ({}));
      if (!r.ok) throw new Error(ruta + ' ' + r.status + ' ' + JSON.stringify(j));
      return j;
    }""", [ruta] if cos is None else [ruta, cos])

def nota(p, clau):
    notes = api(p, "/api/memoria")["notes"]
    return next(n for n in notes if n["clau"] == clau)

def main():
    home = tempfile.mkdtemp(prefix="xn-ex-")
    dades = os.path.join(home, "dades")
    env = {**os.environ, "HOME": home, "XEN_NODE_DADES": dades, "XEN_NODE_SENSE_NAVEGADOR": "1", "BROWSER": "true", "DISPLAY": "", "DO_NOT_TRACK": "1"}
    proc = subprocess.Popen([BIN], env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    url, buf, t0 = None, "", time.time()
    while time.time() - t0 < 8:
        line = proc.stdout.readline()
        buf += line
        if "http://" in buf:
            url = [x for x in buf.replace("\n", " ").split() if x.startswith("http://")][0].rstrip(".")
            break
    if not url:
        raise SystemExit("no arrenca: " + buf)
    salta_benvinguda(url)
    casa, bustia = os.path.join(dades, "casa"), os.path.join(dades, "bustia")
    plantilla = {
        "format": "9xadn-organism-template", "schema_version": 1,
        "organism": {
            "nom": "Auditor sintetic", "missio": "", "plantilla_origen": "imported",
            "regles_humanes": [{"regla": "No canviis el preu sense evidencia"}],
            "execucio": {
                "versio": 1, "dominis_autoritzats": ["audit.test"],
                "comprovacions": [{"id": "portada", "tipus": "http_audit", "url": "https://audit.test/", "inclou": ["meta"], "desa_evidencia": False}],
                "accions": [{"id": "nota", "tipus": "aplica_nota"}, {"id": "exp", "tipus": "exporta_artefacte", "format": "google_ads_negatives_csv"}],
            },
        },
    }
    with sync_playwright() as pw:
        b = pw.chromium.launch()
        ctx = b.new_context(viewport={"width": 1366, "height": 860}, locale="en-US")
        p = ctx.new_page()
        p.set_default_timeout(12000)
        p.on("pageerror", lambda e: errors.append("pagina: " + e.message))
        p.goto(url)
        p.wait_for_selector("h1")
        p.locator("article.plantilla-carta, .org-card").first.locator("button").click()
        p.wait_for_selector("#avis-estat")
        if p.locator("button[data-a='obsalta']").count():
            p.click("button[data-a='obsalta']")
            p.wait_for_selector("#avis-estat")
        cal(p.locator(".ex-card").count() == 0, "sense bloc execucio no hi ha carta d'activacio")

        vista = api(p, "/api/organismes/importa", plantilla)
        oid = vista["id"]
        api(p, "/api/organismes/actiu", {"id": oid})
        p.reload()
        p.wait_for_selector("[data-a=execact]")
        text = p.locator("#arrel").inner_text()
        cal("Activate" in text and "Not now" in text, "carta d'activacio amb Activate i Not now")
        p.click("[data-a=execlater]")
        p.wait_for_timeout(300)
        cal(p.locator("[data-a=execact]").count() == 0, "Not now amaga la carta")
        p.evaluate("sessionStorage.clear()")
        p.reload()
        p.wait_for_selector("[data-a=execact]")
        p.click("[data-a=execact]")
        p.wait_for_function("() => !document.querySelector('[data-a=execact]')")
        actives = api(p, "/api/organismes").get("execucio_actives") or {}
        cal(actives.get(oid) is True, "Activate engega les capacitats")

        p.click("nav button:has-text('Settings')")
        p.click("button.set-obrir:has-text('Organisms')")
        p.wait_for_selector("[data-a=execsw]")
        cal(p.get_attribute("[data-a=execsw]", "aria-checked") == "true", "l'interruptor de Settings queda engegat")
        shown = p.locator("#arrel").inner_text()
        cal("On for this organism" in shown, "Settings mostra les capacitats engegades")
        exportat = api(p, "/api/organismes/exporta-complet?id=" + oid)
        text_export = json.dumps(exportat)
        if "audit.test" in shown or "https://audit.test/" in shown:
            cal("audit.test" in shown and "https://audit.test/" in shown, "Settings mostra els dominis audit.test")
        else:
            cal("audit.test" in text_export and "https://audit.test/" in text_export, "Settings ja no mostra els dominis; l'exportacio de l'organisme si que porta audit.test i https://audit.test/")

        api(p, "/api/memoria", {"accio": "crea", "clau": "client/abast", "valor": "fase 1 <img src=x onerror=window.dolent=1>", "nomes_lectura": True})
        n = nota(p, "client/abast")
        out = mcp(casa, bustia, env, [("9x_accio_proposa", {
            "agent": "grok", "accio": "actualitza", "resum": "el model diu un resum inventat", "organisme": oid,
            "execucio": {"accio": "nota", "parametres": {"clau": "client/abast", "valor_nou": "fase 2 <script>alert(1)</script>", "versio_base": n["versio"], "sha256_base": sha(n["valor"])}},
        })])
        cal("pendent" in out[0] or "solicitud" in out[0], "proposta aplica_nota: " + out[0][:180])
        p.goto(url + "#inici")
        p.wait_for_selector("#avis-estat")
        if p.locator("[data-a=aprova]").count() == 0:
            p.click("button:has-text('Review the request'), button:has-text('View details')")
        p.wait_for_selector(".decideix")
        t = p.locator("dialog[open]").inner_text() if p.locator("dialog[open]").count() else p.locator("#arrel").inner_text()
        cal("Apply to note client/abast" in t, "insigne aplica_nota")
        cal("fase 1 <img src=x" in t and "fase 2 <script>alert(1)</script>" in t, "diff Now / After del motor, HTML com a text")
        cal(not p.evaluate("() => window.dolent"), "cap XSS des del valor de la nota")
        p.click("dialog[open] [data-a=aprova]")
        p.wait_for_timeout(800)
        cal(nota(p, "client/abast")["valor"].startswith("fase 2"), "despres d'aprovar, la nota queda actualitzada")
        p.click("[data-a=segueix]")

        files = [{"campaign": "Brand", "ad_group": "Core", "keyword": f"k{i}", "criterion_type": "Negative", "match_type": "Exact"} for i in range(6)]
        out = mcp(casa, bustia, env, [("9x_accio_proposa", {
            "agent": "grok", "accio": "exporta", "resum": "csv local", "organisme": oid,
            "execucio": {"accio": "exp", "parametres": {"files": files}},
        })])
        cal("solicitud" in out[0], "proposta exporta: " + out[0][:180])
        p.goto(url + "#inici")
        p.wait_for_selector("#avis-estat")
        if p.locator("text=Generate CSV").count() == 0:
            p.click("button:has-text('Review the request'), button:has-text('View details')")
        p.wait_for_selector("text=Generate CSV")
        t = p.locator("dialog[open]").inner_text() if p.locator("dialog[open]").count() else p.locator("#arrel").inner_text()
        cal("6 rows" in t and "k0" in t and "k4" in t and "keyword: k5" not in t, "vista previa de 5 files i recompte total")
        p.click("dialog[open] [data-a=aprova]")
        p.wait_for_selector("text=Done: file created at")
        cal(p.locator("[data-a=copiacami]").count() == 1, "Copy path despres d'exportar")

        for lang, badge in [("ca", "Aplica a la nota"), ("es", "Aplicar a la nota")]:
            api(p, "/api/memoria", {"accio": "edita", "clau": "client/abast", "valor": "fase 3 " + lang, "nomes_lectura": True})
            n = nota(p, "client/abast")
            mcp(casa, bustia, env, [("9x_accio_proposa", {
                "agent": "grok", "accio": "actualitza", "resum": "canvi", "organisme": oid,
                "execucio": {"accio": "nota", "parametres": {"clau": "client/abast", "valor_nou": "fase 4", "versio_base": n["versio"], "sha256_base": sha(n["valor"])}},
            })])
            ctx2 = b.new_context(viewport={"width": 390, "height": 844}, locale="en-US")
            ctx2.add_init_script(f"localStorage.setItem('9xadn_lang', '{lang}')")
            q = ctx2.new_page()
            q.goto(url + "#inici")
            q.wait_for_selector("#avis-estat")
            if q.locator(".decideix").count() == 0:
                boto = "Revisa la petició" if lang == "ca" else "Revisa la petición"
                if q.locator("button:has-text('%s')" % boto).count():
                    q.click("button:has-text('%s')" % boto)
                elif q.locator("button:has-text('Veure detall'), button:has-text('Ver detalle')").count():
                    q.click("button:has-text('Veure detall'), button:has-text('Ver detalle')")
            q.wait_for_selector(".decideix")
            cal(badge in (q.locator("dialog[open]").inner_text() if q.locator("dialog[open]").count() else q.locator("#arrel").inner_text()), f"insigne en {lang}")
            q.click("dialog[open] [data-a=rebutja]")
            ctx2.close()

        b.close()
    proc.kill()
    print("\nTot be." if not errors else f"\n{len(errors)} errors:\n" + "\n".join(errors))
    sys.exit(1 if errors else 0)

if __name__ == "__main__":
    main()
