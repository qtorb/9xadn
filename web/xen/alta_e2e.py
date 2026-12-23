"""L'alta curta, l'entrada amb codi del correu i la contrasenya nova (doc 53).

En un navegador de mòbil i en un d'ordinador.

Comptes SINTÈTICS. El crida la prova TestAltaAlNavegador, de cmd/xen-id, que
serveix la pàgina i l'API de xen-id de veritat, amb dues places.
Ús: alta_e2e.py URL
"""
import os
import re
import sys
import urllib.parse
import urllib.request
from playwright.sync_api import sync_playwright

url = sys.argv[1]
PW = "primera frase sintètica llarga"
COMUNA = "1qaz2wsx3edc"
CAPTURES = os.getenv("XEN_CAPTURES")
consola = []


def prova(cami, **q):
    with urllib.request.urlopen(f"{url}/prova/{cami}?{urllib.parse.urlencode(q)}") as r:
        return r.read().decode()


def captura(g, nom):
    if CAPTURES:
        g.screenshot(path=f"{CAPTURES}/alta_{nom}.png", full_page=True)


def no_es_mou(g, nom):
    """Cap desplaçament de costat, tampoc en un mòbil estret."""
    mida = g.viewport_size
    for ample in (320, 412):
        g.set_viewport_size({"width": ample, "height": 839})
        assert g.evaluate("document.documentElement.scrollWidth <= innerWidth"), f"{nom} scrolls sideways at {ample}"
    g.set_viewport_size(mida)


def pantalla(g, nom):
    try:
        g.wait_for_selector(f'[data-pantalla="{nom}"]', timeout=8000)
    except Exception:
        raise AssertionError(f"waiting for {nom} at {g.url}: " + g.inner_text("body"))
    text = g.inner_text("body")
    assert "Xen" not in text and "pilot" not in text.lower(), f"{nom}: {text!r}"
    assert not re.search("QR|10 cod", text), f"{nom}: {text!r}"
    no_es_mou(g, nom)
    return text


def error(g, vol):
    g.wait_for_function("t => { const e = document.querySelector('.err'); return e && !e.hidden && e.textContent === t }", arg=vol)


with sync_playwright() as p:
    browser = p.chromium.launch(executable_path=os.getenv("CHROMIUM") or None)


    def nova(ctx, cami):
        # xen-api no hi és: la seva prova és neix_e2e.py.
        ctx.route("**/api/xen/naixement", lambda r: r.fulfill(json={"estat": "a_punt", "repos": ["sintetic/alfa"]}))
        g = ctx.new_page()
        g.on("console", lambda m: consola.append(m.text) if m.type == "error" else None)
        g.on("pageerror", lambda e: consola.append(str(e)))
        g.goto(url + cami)
        return g

    # ---- Mòbil, en català: els tres passos ----
    mobil = browser.new_context(**p.devices["Pixel 7"], locale="ca-ES")
    g = nova(mobil, "/beta?l=ca")
    text = pantalla(g, "compte-b")
    # Res que no calgui per continuar (Albert, 23/12): ni avís ni casella.
    assert "Pas 1 de 3" in text and "En continuar, declares que tens 18 anys o més." in text and "servidor" not in text, text
    assert g.locator("input").count() == 2
    assert g.get_by_role("link", name="Privacitat i drets").get_attribute("href") == "https://9xadn.com/ca/privacitat/beta/"
    pw = g.locator("input[type=password]")
    assert pw.get_attribute("autocomplete") == "new-password"
    captura(g, "1_compte")
    g.get_by_label("Correu").fill("nom@example")
    g.get_by_role("button", name="Continua").click()
    error(g, "Aquest correu no sembla complet.")
    g.get_by_label("Correu").fill("mobil@example.org")
    g.get_by_label("Contrasenya").fill("curta")
    g.get_by_role("button", name="Continua").click()
    error(g, "En calen 12 caràcters o més.")
    g.get_by_label("Contrasenya").fill(COMUNA)
    g.get_by_role("button", name="Mostra").click()
    assert g.get_by_label("Contrasenya").get_attribute("type") == "text"
    g.get_by_role("button", name="Amaga").click()
    assert prova("correus", correu="mobil@example.org") == "0", "a mail went out before the form was right"
    g.get_by_role("button", name="Continua").click()

    text = pantalla(g, "codi-b")
    assert "Pas 2 de 3" in text and "Hem enviat un codi de 6 xifres a mobil@example.org." in text, text
    assert g.locator("input[autocomplete=one-time-code]").count() == 1
    captura(g, "2_codi")
    codi = g.get_by_label("Codi del correu")
    # El servidor mira la contrasenya abans que el codi: la massa coneguda es
    # canvia aquí mateix, sense gastar cap intent del codi. Les 6 xifres
    # s'envien soles.
    codi.fill("000000")
    error(g, "Aquesta contrasenya és massa coneguda. Tria'n una altra. El codi encara val.")
    captura(g, "2_comuna")
    g.get_by_label("Contrasenya").fill(PW)
    g.get_by_role("button", name="Continua").click()
    error(g, "El codi no coincideix. Revisa'l o demana'n un altre.")
    # Un altre codi: el botó s'espera uns segons, arriba un segon correu, i el
    # codi nou és bo.
    altre = g.get_by_role("button", name="Envia'n un altre")
    g.get_by_role("button", name="Envia'n un altre", exact=True).click()
    g.get_by_text("N'hem enviat un altre. Només val l'últim.").wait_for()
    assert altre.is_disabled(), "a second tap sends a third mail"
    assert prova("correus", correu="mobil@example.org") == "2"
    bo = prova("codi", correu="mobil@example.org")
    assert re.fullmatch(r"\d{6}", bo), bo
    assert prova("comptes") == "", "an account before the code"
    # El mòbil torna a carregar la pàgina mentre la persona mira el correu: no
    # hi ha res desat, i amb el codi i una contrasenya n'hi ha prou.
    g.reload()
    text = pantalla(g, "codi-b")
    assert "mobil@example.org" not in text and "Torna a escriure la contrasenya" in text, text
    captura(g, "2_represa")
    g.get_by_label("Torna a escriure la contrasenya").fill(PW)
    codi.fill(f"{bo[:3]} {bo[3:]}")
    assert codi.input_value() == bo
    g.get_by_role("button", name="Continua").click()

    text = pantalla(g, "repos-b")
    assert "Pas 3 de 3" in text, text
    g.get_by_role("button", name="Ho faré després").click()
    # Després, l'app, amb la sessió oberta.
    g.wait_for_url(url + "/")
    g.wait_for_selector("#avui:not([hidden])")
    galetes = {c["name"]: c for c in mobil.cookies()}
    assert "__Host-xen-sessio" in galetes and galetes["__Host-xen-sessio"]["httpOnly"], galetes.keys()
    assert "__Host-alta" not in galetes, "the cookie of the sign-up is still there"
    assert g.evaluate("() => localStorage.length + sessionStorage.length") == 0
    assert prova("comptes").startswith("mobil@example.org=b0"), prova("comptes")

    # ---- Tornar a entrar: la contrasenya i un codi del correu ----
    g.get_by_role("button", name="Compte").click()
    g.get_by_role("button", name="Surt").click()
    vist = []
    for a, c in (("ningu@example.org", PW), ("mobil@example.org", "una altra frase sintètica")):
        g.fill("#correu", a)
        g.fill("#contrasenya", c)
        g.locator("#f-entrada [type=submit]").click()
        g.locator("#e-error").wait_for()
        vist.append(g.locator("#entrada").inner_text())
        assert g.locator("#f-segon").is_hidden()
        g.evaluate("document.querySelector('#e-error').hidden = true")
    assert vist[0] == vist[1] and "No has pogut entrar. Revisa el correu i la contrasenya." in vist[0], vist
    assert prova("correus", correu="mobil@example.org") == "2", "a wrong password sends a code"
    prova("avanca")  # després d'una contrasenya dolenta cal esperar una mica
    g.fill("#contrasenya", PW)
    g.locator("#f-entrada [type=submit]").click()
    g.get_by_role("heading", name="Mira el correu").wait_for()
    text = g.locator("#f-segon").inner_text()
    assert "Hem enviat un codi de 6 xifres a mobil@example.org." in text and "app" not in text and "recuperació" not in text, text
    no_es_mou(g, "f-segon")
    captura(g, "entrada_codi")
    bo = prova("codi", correu="mobil@example.org", plantilla="codi_entrada")
    g.fill("#e-codi", f"{(int(bo) + 1) % 1000000:06d}")
    g.locator("#segon-error", has_text="El codi no coincideix o ja no val. Revisa’l o demana’n un altre.").wait_for()
    g.get_by_role("button", name="Envia’n un altre", exact=True).click()
    g.locator("#segon-text", has_text="N’hem enviat un altre. Només val l’últim.").wait_for()
    nou = prova("codi", correu="mobil@example.org", plantilla="codi_entrada")
    g.fill("#e-codi", nou)
    g.wait_for_selector("#avui:not([hidden])")
    assert g.input_value("#e-codi") == "" and g.input_value("#contrasenya") == "", "the password or the code stayed in the form"

    # ---- Contrasenya nova des de l'enllaç, sense segon codi ----
    g2 = nova(browser.new_context(**p.devices["Pixel 7"], locale="ca-ES"), "/")
    g2.get_by_role("button", name="Has oblidat la contrasenya?").click()
    g2.fill("#r1-correu", "mobil@example.org")
    g2.get_by_role("button", name="Envia’m l’enllaç").click()
    g2.locator("#r1-fet").wait_for()
    e = prova("enllac", plantilla="restabliment_correu", tipus="contrasenya")
    assert "/#contrasenya=" in e, e
    g2.goto("about:blank")
    g2.goto(e)
    g2.locator("#r2").wait_for()
    assert g2.url == url + "/" and g2.locator("#r2-codi").is_hidden() and g2.locator("#b-r2-canvia").is_hidden()
    g2.fill("#r2-nova", PW + " nova")
    g2.get_by_role("button", name="Desa-la").click()
    g2.get_by_role("heading", name="Contrasenya canviada").wait_for()
    # No obre cap sessió, i tanca la que hi havia.
    g2.locator("#r2-fet .b-entra").click()
    g2.locator("#entrada").wait_for()
    g.reload()
    g.locator("#entrada").wait_for()

    # ---- Ordinador, en anglès ----
    taula = browser.new_context(locale="en-GB", viewport={"width": 1100, "height": 800})
    g = nova(taula, "/beta?l=en")
    text = pantalla(g, "compte-b")
    assert "By continuing, you declare that you're 18 or older." in text, text
    g.get_by_label("Email").fill("taula@example.org")
    g.get_by_label("Password").fill(PW)
    g.get_by_role("button", name="Continue").click()
    pantalla(g, "codi-b")
    # S26: en marxar, la contrasenya no es queda a la pàgina.
    bo = prova("codi", correu="taula@example.org")
    g.get_by_label("Code from the email").fill(bo)
    pantalla(g, "repos-b")
    assert g.evaluate("location.hash") == "#repos"
    g.evaluate("() => { window.vella = true; dispatchEvent(new PageTransitionEvent('pagehide', { persisted: true })); }")
    assert g.locator("#alta").inner_text() == "", "the page keeps its text when it goes away"

    # ---- Sense places: no es demana res ----
    tercer = browser.new_context(**p.devices["Pixel 7"], locale="es-ES")
    g = nova(tercer, "/beta?l=es")
    text = pantalla(g, "ple-b")
    assert "Las 50 plazas están ocupadas" in text and "Ir a la lista de espera" in text, text
    assert g.locator("input").count() == 0
    assert g.get_by_role("link", name="Ir a la lista de espera").get_attribute("href") == "https://9xadn.com/es/estado/#llista"
    captura(g, "b10_ple")

    # ---- Altes aturades ----
    prova("interruptor", altes="tancades")
    g = nova(tercer, "/beta")
    text = pantalla(g, "aturades-b")
    assert "Ara mateix no s'hi pot apuntar ningú" in text and "Obrirem l'alta aviat." in text, text
    assert g.locator("input").count() == 0
    captura(g, "b12_aturades")

    assert len(prova("comptes").split(",")) == 2, prova("comptes")
    # Els únics errors de consola són les respostes que la prova ha provocat
    # (400, la contrasenya coneguda; 401, sense sessió o amb un codi dolent).
    esperats = [c for c in consola if "Failed to load resource" in c and ("401" in c or "400" in c)]
    assert consola == esperats, consola
    browser.close()
print("ok")
