"""Baixa l'organisme a l'app, en un navegador de mòbil emulat (doc 31, P2).

Dades SINTÈTIQUES. El crida la prova TestBaixaAlNavegador, que serveix l'app
i comprova el fitxer. Ús: baixa_e2e.py URL CARPETA FRASE
"""
import os
import sys
from pathlib import Path
from playwright.sync_api import sync_playwright

url, out, frase = sys.argv[1], Path(sys.argv[2]), sys.argv[3]
with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv("CHROMIUM") or None)
    ctx = browser.new_context(**pw.devices["Pixel 7"], accept_downloads=True)
    p = ctx.new_page()
    p.set_default_timeout(20000)
    errors, sent = [], []
    p.on("pageerror", lambda e: errors.append(str(e)))
    p.on("console", lambda m: errors.append(m.text) if m.type == "error" else None)

    def seen(r):
        if not r.url.startswith((url, "blob:")):
            errors.append("external request: " + r.url)
        sent.append(r.url + "\n" + (r.post_data or "") + "\n" + "\n".join(f"{k}: {v}" for k, v in r.headers.items()))

    p.on("request", seen)
    # El servidor d'aquesta prova no té la ruta de la B4: aquí l'organisme ja hi és.
    p.route("**/api/xen/naixement", lambda r: r.fulfill(json={"estat": "a_punt", "repos": ["sintetic/alfa"]}))
    p.goto(url)
    p.get_by_role("button", name="Compte").click()
    p.get_by_role("heading", name="El teu compte").wait_for()
    p.get_by_role("button", name="Baixa el teu organisme").click()
    p.get_by_role("heading", name="Baixa el teu organisme").wait_for()
    assert p.evaluate("document.documentElement.scrollWidth <= innerWidth"), "the screen scrolls sideways"

    # Frase curta i frases diferents: cada cas el seu missatge, i cap petició.
    n = len(sent)
    p.fill("#frase", "curta")
    p.fill("#frase2", "curta")
    p.get_by_role("button", name="Baixa el fitxer").click()
    p.get_by_text("En calen 12 caràcters o més.").wait_for()
    p.fill("#frase", frase)
    p.fill("#frase2", frase + "x")
    p.get_by_role("button", name="Baixa el fitxer").click()
    p.get_by_text("Les dues frases no coincideixen.").wait_for()
    assert len(sent) == n, "a refused form sent a request"

    p.fill("#frase2", frase)
    # El servidor diu que no de quatre maneres: cada una, el seu missatge, i
    # cap fitxer. Sense reintents: una petició per clic.
    for i, text in enumerate([
        "L’organisme està fent el cicle. Torna-ho a provar d’aquí a un moment.",
        "Ja l’has baixat 6 vegades en una hora. Torna-ho a provar d’aquí a 20 minuts.",
        "El fitxer no s’ha pogut crear. Al servidor no ha canviat res. Torna-ho a provar.",
        "El fitxer no s’ha pogut crear. Al servidor no ha canviat res. Torna-ho a provar.",
    ]):
        p.get_by_role("button", name="Baixa el fitxer").click()
        p.locator("#baixa-error", has_text=text).wait_for()
        p.locator("#b-baixa-fes:not([disabled])").wait_for()
        assert len([s for s in sent if "/api/xen/exporta" in s]) == i + 1, "a refusal was retried"
    if os.getenv("XEN_CAPTURES"):
        p.screenshot(path=str(Path(os.getenv("XEN_CAPTURES")) / "e1.png"), full_page=True)
    with p.expect_download() as d:
        p.get_by_role("button", name="Baixa el fitxer").click()
    name = d.value.suggested_filename
    d.value.save_as(out / "primer.9x")
    p.get_by_role("heading", name="Comprova que tens el fitxer").wait_for()
    assert p.locator("#baixat-nom").inner_text() == name, name
    # La frase no es queda a la pàgina.
    assert p.input_value("#frase") == "" and p.input_value("#frase2") == "", "the phrase stayed in the form"
    assert frase not in p.content(), "the phrase is in the page"
    assert p.evaluate("Object.keys(localStorage).length + Object.keys(sessionStorage).length") == 0, "storage used"

    # «Torna'l a baixar»: el mateix fitxer, sense demanar-lo un altre cop.
    n = len([s for s in sent if "/api/xen/exporta" in s])
    with p.expect_download() as d2:
        p.get_by_role("button", name="Torna’l a baixar").click()
    d2.value.save_as(out / "segon.9x")
    assert len([s for s in sent if "/api/xen/exporta" in s]) == n == 5, "downloading again asked the server again"
    if os.getenv("XEN_CAPTURES"):
        p.screenshot(path=str(Path(os.getenv("XEN_CAPTURES")) / "e2.png"), full_page=True)
    p.get_by_role("button", name="Ja el tinc").click()
    p.get_by_role("heading", name="El teu compte").wait_for()

    # La frase no surt a cap petició.
    for s in sent:
        assert frase not in s, "the phrase left the page: " + s.split("\n")[0]
    # El navegador escriu a la consola els tres refusos que la prova provoca.
    esperats = [e for e in errors if e.startswith("Failed to load resource: the server responded with a status of 5") or "status of 429" in e]
    assert len(esperats) == 3 and len(errors) == 3, errors
    (out / "nom.txt").write_text(name)
    browser.close()
