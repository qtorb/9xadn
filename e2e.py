"""Synthetic browser fixtures only. Run after npm run build."""
import functools
import http.server
import os
import tempfile
import threading
from pathlib import Path
from playwright.sync_api import sync_playwright

handler = functools.partial(http.server.SimpleHTTPRequestHandler, directory="dist")
with http.server.ThreadingHTTPServer(("127.0.0.1", 0), handler) as server, sync_playwright() as pw, tempfile.TemporaryDirectory() as tmp:
    threading.Thread(target=server.serve_forever, daemon=True).start()
    browser = pw.chromium.launch(executable_path=os.getenv("CHROMIUM"))
    for width in (360, 1366):
        p = browser.new_page(viewport={"width": width, "height": 820})
        p.set_default_timeout(5000)
        errors = []
        p.on("pageerror", lambda e: errors.append(str(e)))
        p.on("request", lambda r: errors.append("external") if not r.url.startswith(("http://127.0.0.1:", "blob:")) else None)
        p.goto(f"http://127.0.0.1:{server.server_port}/")
        def click(label):
            p.get_by_text(label, exact=True).first.click()
            assert p.evaluate("document.documentElement.scrollWidth <= innerWidth")
        p.fill("input[placeholder^=Nom]", "Synthetic")
        click("Dona-li vida")
        click("Veure descoberta")
        click("Guarda")
        p.get_by_text("Última tria", exact=False).wait_for()
        click("Per què aquesta descoberta?")
        p.get_by_text("120", exact=True).wait_for()
        click("Memòria")
        p.get_by_text("Natura · 70 → 73").wait_for()
        click("Evolució")
        assert p.locator("meter").first.get_attribute("value") == "1"
        click("Opcions")
        uid = p.locator("section p").first.inner_text()
        p.evaluate("navigator.serviceWorker.ready.then(()=>true)")
        p.context.set_offline(True)
        p.reload()
        click("Synthetic")
        click("Opcions")
        click("Còpia i restauració")
        p.fill("input[type=password]", "synthetic-only")
        with p.expect_download() as download:
            click("Exporta còpia xifrada")
        path = Path(tmp) / "backup.9x"
        download.value.save_as(path)
        assert uid.encode() not in path.read_bytes()
        p.on("dialog", lambda d: d.accept())
        click("Esborra l’individu")
        click("Còpia i restauració")
        p.fill("input[type=password]", "wrong-password")
        p.set_input_files("input[type=file]", path)
        p.get_by_text("Còpia o frase", exact=False).wait_for()
        p.fill("input[type=password]", "synthetic-only")
        p.set_input_files("input[type=file]", path)
        click("Opcions")
        click(uid)
        click("Memòria")
        p.get_by_text("Natura · 70 → 73").wait_for()
        assert not errors, errors
        print(width, "passed")
        p.close()
    browser.close()
    server.shutdown()
