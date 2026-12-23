"""Els enllaços dels correus del compte, en un navegador de mòbil (doc 33, B7).

Compte SINTÈTIC. El crida la prova TestEnllacosAlNavegador, de cmd/xen-id, que
serveix l'app i l'API de xen-id de veritat i mou el rellotge.
Ús: enllacos_e2e.py URL CORREU CONTRASENYA SECRET CODI
"""
import os
import sys
import urllib.parse
import urllib.request
from pathlib import Path
from playwright.sync_api import sync_playwright

sys.dont_write_bytecode = True  # cap __pycache__ al repositori
import esborrat_e2e

url, correu, pw, secret, codi_rec, codi_rec2 = sys.argv[1:]
PW2, PW3, PW4 = "segona frase sintètica llarga", "tercera frase sintètica llarga", "quarta frase sintètica llarga"
CAPTURES = os.getenv("XEN_CAPTURES")


def prova(cami, **q):
    with urllib.request.urlopen(f"{url}/prova/{cami}?{urllib.parse.urlencode(q)}") as r:
        return r.read().decode()


def totp(s=None):
    return prova("totp", secret=s or secret)


def enllac(plantilla, tipus):
    e = prova("enllac", plantilla=plantilla, tipus=tipus)
    assert e, f"no mail {plantilla} with a link {tipus}"
    return e


with sync_playwright() as p:
    browser = p.chromium.launch(executable_path=os.getenv("CHROMIUM") or None)
    ctx = browser.new_context(**p.devices["Pixel 7"], locale="ca-ES", timezone_id="Europe/Madrid")
    errors = []

    def pagina(c=ctx):
        g = c.new_page()
        g.set_default_timeout(15000)
        g.peticions = []
        g.on("pageerror", lambda e: errors.append(str(e)))
        g.on("request", lambda r: g.peticions.append((r.method, urllib.parse.urlparse(r.url).path, g.url)) if "/api/" in r.url else None)
        g.on("request", lambda r: errors.append("external: " + r.url) if not r.url.startswith((url, "blob:")) else None)
        return g

    def titol(g, text):
        h = g.get_by_role("heading", name=text, exact=True)
        h.wait_for()
        assert h.evaluate("e => e === document.activeElement"), f"focus is not on «{text}»"
        for ample in (320, 412):
            g.set_viewport_size({"width": ample, "height": 839})
            assert g.evaluate("document.documentElement.scrollWidth <= innerWidth"), f"«{text}» scrolls sideways at {ample}"

    def captura(g, nom):
        if CAPTURES:
            g.screenshot(path=str(Path(CAPTURES) / f"{nom}.png"), full_page=True)

    def obre(e, text):
        """Open a link in a new page: its screen, no request, a clean bar."""
        g = pagina()
        g.goto(e)
        titol(g, text)
        g.wait_for_timeout(300)
        assert g.peticions == [], f"opening the link asked {g.peticions}"
        assert g.url == url + "/", f"the token stayed in the bar: {g.url}"
        assert e.split("=")[1] not in g.content(), "the token is in the page"
        return g

    def entra(g, contrasenya, s=None):
        g.fill("#correu", correu)
        g.fill("#contrasenya", contrasenya)
        g.locator("#f-entrada [type=submit]").click()
        g.locator("#f-segon").wait_for()
        # Amb l'app de codis no s'ofereix mai un codi al correu.
        assert g.locator("#b-altre").is_hidden() and "correu" not in g.locator("#f-segon").inner_text().lower()
        g.fill("#e-codi", totp(s))
        g.locator("#app").wait_for()

    # R1: the same answer for an account and for an address with none.
    g = pagina()
    g.goto(url)
    g.fill("#correu", correu)
    g.get_by_role("button", name="Has oblidat la contrasenya?").click()
    titol(g, "Posa una contrasenya nova")
    assert g.input_value("#r1-correu") == correu
    vist = []
    for a in ("ningu@example.org", correu):
        g.fill("#r1-correu", a)
        g.get_by_role("button", name="Envia’m l’enllaç").click()
        g.locator("#r1-fet").wait_for()
        vist.append(g.locator("#r1").inner_text())
    assert vist[0] == vist[1], "R1 says whether there is an account"
    captura(g, "r1")

    # R2: errors first, each with its text; then the change.
    e = enllac("restabliment", "restabliment")
    g = obre(e, "Tria la contrasenya nova")
    desa = g.get_by_role("button", name="Desa-la")
    g.fill("#r2-nova", "curta")
    g.fill("#r2-codi", "000000")
    desa.click()
    g.locator("#r2-error", has_text="En calen 12 caràcters o més.").wait_for()
    assert g.peticions == [], "a short password was sent"
    g.fill("#r2-nova", "passwordpassword")
    desa.click()
    g.locator("#r2-error", has_text="Aquesta contrasenya és massa coneguda. Prova’n una altra.").wait_for()
    g.fill("#r2-nova", PW2)
    bo = totp()
    g.fill("#r2-codi", f"{(int(bo) + 1) % 1000000:06d}")
    desa.click()
    g.locator("#r2-error", has_text="No s’ha canviat. Revisa el codi.").wait_for()
    captura(g, "r2")
    g.fill("#r2-codi", bo[:3] + " " + bo[3:])
    desa.click()
    titol(g, "Contrasenya canviada")
    assert g.input_value("#r2-nova") == "", "the password stayed in the form"
    g.locator("#r2-fet .b-entra").click()
    g.locator("#entrada").wait_for()

    # R5: the same link again, and one that was never a link of ours.
    g = obre(e, "Tria la contrasenya nova")
    g.fill("#r2-nova", PW3)
    g.fill("#r2-codi", totp())
    g.get_by_role("button", name="Desa-la").click()
    titol(g, "Aquest enllaç ja no val")
    captura(g, "r5")
    g.get_by_role("button", name="Demana’n un altre").click()
    titol(g, "Posa una contrasenya nova")
    obre(url + "/#atura=inventat", "Aquest enllaç ja no val")

    # R2 with a recovery code, in a page that was already open.
    g.fill("#r1-correu", correu)
    g.get_by_role("button", name="Envia’m l’enllaç").click()
    g.locator("#r1-fet").wait_for()
    abans = len(g.peticions)
    g.evaluate("e => { location.href = e }", enllac("restabliment", "restabliment"))
    titol(g, "Tria la contrasenya nova")
    assert g.url == url + "/" and len(g.peticions) == abans
    g.get_by_role("button", name="Fes servir un codi de recuperació").click()
    g.get_by_role("textbox", name="Codi de recuperació", exact=True).fill(codi_rec)
    g.fill("#r2-nova", PW3)
    g.get_by_role("button", name="Desa-la").click()
    titol(g, "Contrasenya canviada")

    # R6: a recovery that starts while the app is open shows there, with no
    # way to hide it, and stops with the session.
    # The way in without the phone: a recovery code, good only once.
    g = pagina(browser.new_context())
    for cop in (1, 2):
        g.goto(url)
        g.fill("#correu", correu)
        g.fill("#contrasenya", PW3)
        g.locator("#f-entrada [type=submit]").click()
        g.get_by_role("button", name="Fes servir un codi de recuperació").click()
        g.fill("#e-codi", codi_rec2)
        g.locator("#f-segon [type=submit]").click()
        if cop == 1:
            g.locator("#app").wait_for()
            assert g.input_value("#e-codi") == "", "the code stayed in the form"
            g.context.clear_cookies()
        else:
            g.locator("#segon-error", has_text="Aquest codi no val, o ja s’ha fet servir.").wait_for()

    app = pagina()
    app.goto(url)
    entra(app, PW3)
    assert app.locator("#r6").is_hidden()

    def recupera():
        g = pagina(altre)
        g.goto(url)
        g.get_by_role("button", name="Has oblidat la contrasenya?").click()
        g.fill("#r1-correu", correu)
        with g.expect_response("**/api/recuperacio"):
            g.get_by_role("button", name="Has perdut el mòbil amb l’app de codis?").click()

    altre = browser.new_context()  # another person, with no session
    # A server that fails is not told as a mail on its way.
    g = pagina(altre)
    for estat, text in ((500, "Alguna cosa ha fallat al servidor. Torna-ho a provar."), (202, "Si és el correu d’un compte, t’hi arribaran els passos de la recuperació.")):
        g.route("**/api/recuperacio", lambda r, _q, e=estat: r.fulfill(status=e, json={"error": "intern"} if e == 500 else {"ok": True}))
        g.goto(url)
        g.get_by_role("button", name="Has oblidat la contrasenya?").click()
        g.fill("#r1-correu", correu)
        g.get_by_role("button", name="Has perdut el mòbil amb l’app de codis?").click()
        g.locator("#avis", has_text=text).wait_for()
        g.unroute("**/api/recuperacio")
    g.close()
    recupera()
    app.evaluate("document.dispatchEvent(new Event('visibilitychange'))")
    app.locator("#r6").wait_for()
    assert "atura-ho abans del 8 de gener." in app.locator("#r6").inner_text(), app.locator("#r6").inner_text()
    captura(app, "r6")
    for b in ("Compte", "Baixa el teu organisme"):
        app.get_by_role("button", name=b).click()
        assert app.locator("#r6").is_visible(), "the notice hides on another screen"
    app.reload()
    app.locator("#r6").wait_for()
    app.get_by_role("button", name="Atura la recuperació").click()
    app.get_by_text("Recuperació aturada. La teva contrasenya i els teus codis són els mateixos.").wait_for()
    assert app.locator("#r6").is_hidden()
    app.reload()
    app.locator("#app").wait_for()
    assert app.locator("#r6").is_hidden()

    # R3: «No he estat jo», with no session needed; the second time, R5.
    recupera()
    e = enllac("recuperacio_avis", "atura")
    obre(e, "Algú vol recuperar el teu compte")
    app.reload()
    app.locator("#r6").wait_for()  # opening the link has stopped nothing
    g = obre(e, "Algú vol recuperar el teu compte")
    captura(g, "r3")
    g.get_by_role("button", name="Atura la recuperació").click()
    titol(g, "Recuperació aturada")
    app.reload()
    app.locator("#app").wait_for()
    assert app.locator("#r6").is_hidden()
    g = obre(e, "Algú vol recuperar el teu compte")
    g.get_by_role("button", name="Atura la recuperació").click()
    titol(g, "Aquest enllaç ja no val")

    # R4 and P5: after the 7 days, to the end.
    recupera()
    prova("avanca", segons=7 * 86400)
    e = enllac("recuperacio_final", "confirma")
    obre(e, "Recupera el teu compte")  # opened by a scanner: still good
    g = obre(e, "Recupera el teu compte")
    captura(g, "r4_inici")
    g.locator("#b-r4").click()
    g.locator("#f-r4").wait_for()
    nou = g.locator("#r4-clau").inner_text().replace(" ", "")
    assert len(nou) >= 32 and nou != secret
    assert g.get_attribute("#r4-obre", "href").startswith("otpauth://totp/")
    # On a mobile the app opens with a link: no QR.
    assert g.locator("#r4-qr").is_hidden() and g.locator("svg.qr").count() == 0
    captura(g, "r4")
    acaba = g.locator("#f-r4 [type=submit]")
    g.fill("#r4-nova", PW4)
    bo = totp(nou)
    g.fill("#r4-codi", f"{(int(bo) + 1) % 1000000:06d}")
    acaba.click()
    g.locator("#r4-error", has_text="El codi no coincideix. Espera el següent i torna-ho a provar.").wait_for()
    g.fill("#r4-codi", bo)
    acaba.click()
    titol(g, "Guarda els 10 codis")
    codis = g.locator("#p5-codis li").all_inner_texts()
    assert len(set(codis)) == 10 and codi_rec not in codis
    assert nou not in g.content(), "the key stayed in the page"
    captura(g, "p5")
    with g.expect_download() as d:
        g.get_by_role("button", name="Baixa’ls").click()
    assert Path(d.value.path()).read_text().split() == codis
    fi = g.get_by_role("button", name="Acaba")
    assert fi.is_disabled(), "«Acaba» does not wait for the codes to be kept"
    g.get_by_label("Els he desat fora d’aquest mòbil.").check()
    fi.click()
    g.locator("#entrada").wait_for()
    assert codis[0] not in g.content(), "the codes stayed in the page"
    entra(g, PW4, nou)

    # R4 on a computer: the QR of the same key. The link is spent by then, so
    # a QR that does not load leaves the key; and one that comes late does not
    # bring the key back to a page that has forgotten it.
    escriptori = browser.new_context(viewport={"width": 1280, "height": 900}, locale="ca-ES")
    for cas in ("bé", "falla", "tard"):
        prova("avanca", segons=60 * 86400)  # past the limit of recoveries
        recupera()
        prova("avanca", segons=7 * 86400)
        g = pagina(escriptori)
        aturades = []
        if cas == "falla":
            g.route("**/qr.mjs", lambda r: r.abort())
        if cas == "tard":
            g.route("**/qr.mjs", lambda r: aturades.append(r))
        g.goto(enllac("recuperacio_final", "confirma"))
        titol(g, "Recupera el teu compte")
        with g.expect_event("request", lambda r: r.url.endswith("/qr.mjs")):
            g.locator("#b-r4").click()
        g.locator("#f-r4").wait_for()
        clau = g.locator("#r4-clau").inner_text().replace(" ", "")
        if cas == "bé":
            g.locator("svg.qr").wait_for()
            assert g.locator("svg.qr").count() == 1
            href = g.get_attribute("#r4-obre", "href")
            assert f"secret={clau}" in href
            assert g.evaluate("""async (u) => (await import('./qr.mjs')).qrSVG(u).outerHTML
                === document.querySelector('svg.qr').outerHTML""", href), "the QR is not the one of the key"
            assert g.locator("#r4-qr p").inner_text() == "Escaneja el QR amb una app d’autenticació i escriu el codi de 6 xifres."
            assert g.locator("#r4-com").inner_text() == "No el pots escanejar? Afegeix aquesta clau a l’app."
            for ample in (320, 1280):
                g.set_viewport_size({"width": ample, "height": 900})
                assert g.evaluate("document.documentElement.scrollWidth <= innerWidth"), f"R4 with the QR scrolls sideways at {ample}"
            captura(g, "r4_qr")
        else:
            g.wait_for_timeout(300)
            assert g.locator("#r4-qr").is_hidden()
            assert "Afegeix aquesta clau" in g.locator("#r4-com").inner_text()
        g.fill("#r4-nova", PW4)
        g.fill("#r4-codi", totp(clau))
        g.locator("#f-r4 [type=submit]").click()
        titol(g, "Guarda els 10 codis")
        if cas == "tard":
            aturades[0].continue_()
            g.wait_for_timeout(500)
        assert g.locator("svg.qr").count() == 0, f"{cas}: the QR stayed in the page"

    assert g.evaluate("Object.keys(localStorage).length + Object.keys(sessionStorage).length") == 0
    assert "Xen" not in g.locator("body").inner_text(), "a visible text says «Xen»"
    assert errors == [], errors
    # Les pantalles d'esborrar el compte (B6), amb una API de prova.
    esborrat_e2e.prova(p, browser, url)
    browser.close()
