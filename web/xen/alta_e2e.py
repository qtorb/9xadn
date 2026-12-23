"""L'alta de la beta, en un navegador de mòbil i en un d'ordinador (doc 33, B3).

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


def pantalla(g, nom):
    try:
        g.wait_for_selector(f'[data-pantalla="{nom}"]', timeout=8000)
    except Exception:
        raise AssertionError(f"waiting for {nom} at {g.url}: " + g.inner_text("body"))
    text = g.inner_text("body")
    assert "Xen" not in text and "pilot" not in text.lower(), f"{nom}: {text!r}"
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

    # ---- Mòbil, en català: de l'avís als 10 codis ----
    mobil = browser.new_context(**p.devices["Pixel 7"], locale="ca-ES", accept_downloads=True)
    g = nova(mobil, "/beta?l=ca")
    text = pantalla(g, "avis-b")
    assert "On viu el teu organisme durant la beta" in text and "28 de febrer de 2027" in text and "o tot si la còpia també falla" in text, text
    assert g.get_by_role("link", name="Política de privacitat completa").get_attribute("href") == "https://9xadn.com/ca/privacitat/beta/"
    assert g.locator("input").count() == 0, "the notice asks for something"
    captura(g, "b1_avis")
    g.get_by_role("button", name="Ho he llegit, continua").click()

    pantalla(g, "compte-b")
    assert g.locator('input[type=password]').get_attribute("autocomplete") == "new-password"
    captura(g, "b2_compte")
    g.get_by_label("Correu").fill("nom@example")
    g.get_by_role("button", name="Continua").click()
    error(g, "Aquest correu no sembla complet.")
    g.get_by_label("Correu").fill("mobil@example.org")
    g.get_by_label("Contrasenya").fill("curta")
    g.get_by_role("button", name="Continua").click()
    error(g, "En calen 12 caràcters o més.")
    g.get_by_label("Contrasenya").fill(COMUNA)
    g.get_by_role("button", name="Continua").click()
    error(g, "La beta és només per a majors d'edat.")
    assert prova("correus", correu="mobil@example.org") == "0", "a mail went out before the form was right"
    g.get_by_label("Tinc 18 anys o més.").check()
    g.get_by_role("button", name="Continua").click()

    text = pantalla(g, "codi-b")
    assert "Hem enviat un codi de 6 xifres a mobil@example.org. Val 15 minuts." in text, text
    assert g.locator("input[autocomplete=one-time-code]").count() == 1
    captura(g, "b3_codi")
    # El servidor mira la contrasenya abans que el codi: la massa coneguda es
    # canvia aquí mateix, sense gastar cap intent del codi.
    g.get_by_label("Codi del correu").fill("000000")
    g.get_by_role("button", name="Comprova el codi").click()
    error(g, "Aquesta contrasenya és massa coneguda. Tria'n una altra. El codi encara val.")
    captura(g, "b3_comuna")
    g.get_by_label("Contrasenya").fill(PW)
    g.get_by_role("button", name="Comprova el codi").click()
    error(g, "El codi no coincideix. Revisa'l o demana'n un altre.")
    # Un altre codi: arriba un segon correu, i el codi nou és bo.
    g.get_by_role("button", name="Envia'n un altre").click()
    g.wait_for_function("() => document.querySelector('.err').hidden")
    assert prova("correus", correu="mobil@example.org") == "2"
    bo = prova("codi", correu="mobil@example.org")
    assert re.fullmatch(r"\d{6}", bo), bo
    g.get_by_label("Codi del correu").fill(bo)
    g.get_by_role("button", name="Comprova el codi").click()

    text = pantalla(g, "app-b")
    assert "Per entrar et caldrà també un codi d'una app d'autenticació." in text and "Tens 30 minuts." in text, text
    href = g.get_by_role("link", name="Afegeix 9xADN a l'app").get_attribute("href")
    assert href.startswith("otpauth://totp/"), href
    secret = re.search(r"secret=([A-Z2-7]+)", href).group(1)
    assert secret not in text, "the key is on the screen before it is asked for"
    captura(g, "b4_app")
    g.get_by_label("Codi de l'app d'autenticació").fill("000000")
    g.get_by_role("button", name="Comprova el codi").click()
    error(g, "El codi no coincideix. Espera el següent i torna-ho a provar.")
    assert prova("comptes") == "", "an account before the second factor"
    g.get_by_label("Codi de l'app d'autenticació").fill(prova("totp", secret=secret))
    g.get_by_role("button", name="Comprova el codi").click()

    text = pantalla(g, "codis-b")
    assert "Desa els 10 codis" in text and g.locator(".codis li").count() == 10, text
    captura(g, "b6_codis")
    codis = g.locator(".codis li").all_inner_texts()
    with g.expect_download() as d:
        assert g.get_by_role("button", name="Continua").count() == 0, "it goes on before the codes are kept"
        g.get_by_role("button", name="Baixa'ls").click()
    baixat = open(d.value.path(), encoding="utf-8").read()
    assert baixat.split() == codis, baixat
    # Baixar-los no els treu de la pantalla: només «Continua».
    g.wait_for_timeout(1000)
    assert g.locator(".codis li").all_inner_texts() == codis, "the codes went away by themselves"
    g.get_by_role("button", name="Continua").click()
    pantalla(g, "repos-b")
    assert codis[0] not in g.content(), "the codes stayed in the page"
    g.get_by_role("button", name="Ho faré després").click()
    # Després, l'app, amb la sessió oberta.
    g.wait_for_url(url + "/")
    g.wait_for_selector("#avui:not([hidden])")
    galetes = {c["name"]: c for c in mobil.cookies()}
    assert "__Host-xen-sessio" in galetes and galetes["__Host-xen-sessio"]["httpOnly"], galetes.keys()
    assert "__Host-alta" not in galetes, "the cookie of the sign-up is still there"
    assert g.evaluate("() => localStorage.length + sessionStorage.length") == 0
    assert prova("comptes").startswith("mobil@example.org=b0"), prova("comptes")

    # ---- Ordinador, en anglès: el QR ----
    taula = browser.new_context(locale="en-GB", viewport={"width": 1100, "height": 800})
    g = nova(taula, "/beta?l=en")
    text = pantalla(g, "avis-b")
    assert "Where your organism lives during the beta" in text, text
    g.get_by_role("button", name="I've read this, continue").click()
    pantalla(g, "compte-b")
    g.get_by_label("Email").fill("taula@example.org")
    g.get_by_label("Password").fill(PW)
    g.get_by_label("I'm 18 or older.").check()
    g.get_by_role("button", name="Continue").click()
    pantalla(g, "codi-b")
    g.get_by_label("Code from the email").fill(prova("codi", correu="taula@example.org"))
    g.get_by_role("button", name="Check the code").click()
    text = pantalla(g, "qr-b")
    assert "Scan the QR code with an authenticator app." in text, text
    assert g.locator("svg.qr rect").count() > 200
    captura(g, "b5_qr")
    taula.grant_permissions(["clipboard-read", "clipboard-write"])
    g.get_by_role("button", name="Copy the key").click()
    secret2 = g.evaluate("() => navigator.clipboard.readText()")
    assert re.fullmatch(r"[A-Z2-7]{16,}", secret2), secret2
    g.get_by_label("Code from your authenticator app").fill(prova("totp", secret=secret2))
    g.get_by_role("button", name="Check the code").click()
    pantalla(g, "codis-b")
    codis = g.locator(".codis li").all_inner_texts()
    g.get_by_role("button", name="Copy them").click()
    g.get_by_role("button", name="Continue").wait_for()
    assert g.evaluate("() => navigator.clipboard.readText()").split() == codis
    # S26: en marxar i tornar enrere, els codis ja no hi són.
    # Chromium sense finestra no sempre desa la pàgina: els dos moments es
    # proven també un per un.
    g.evaluate("() => { window.vella = true; dispatchEvent(new PageTransitionEvent('pagehide', { persisted: true })); }")
    assert codis[0] not in g.content(), "the codes stay on the page when it goes away"
    g.evaluate("() => dispatchEvent(new PageTransitionEvent('pageshow', { persisted: true }))")
    g.wait_for_function("() => !window.vella")
    pantalla(g, "ple-b")
    g.goto(url + "/")
    g.wait_for_selector("#avui:not([hidden])")
    g.go_back()
    pantalla(g, "ple-b")
    assert codis[0] not in g.content(), "«Back» shows the codes again"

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
    assert "Hem aturat les altes una estona" in text and "No hem desat cap dada teva." in text, text
    assert g.locator("input").count() == 0
    captura(g, "b12_aturades")

    assert len(prova("comptes").split(",")) == 2, prova("comptes")
    # Els únics errors de consola són les respostes que la prova ha provocat.
    esperats = [c for c in consola if "Failed to load resource" in c and ("401" in c or "400" in c)]
    assert len(consola) == len(esperats) == 3, consola
    browser.close()
print("ok")
