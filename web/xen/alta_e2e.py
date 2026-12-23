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
        g = ctx.new_page()
        g.on("console", lambda m: consola.append(m.text) if m.type == "error" else None)
        g.on("pageerror", lambda e: consola.append(str(e)))
        g.goto(url + cami)
        return g

    # ---- Mòbil, en català: de l'avís als 10 codis ----
    mobil = browser.new_context(**p.devices["Pixel 7"], locale="ca-ES", accept_downloads=True)
    g = nova(mobil, "/beta?l=ca")
    text = pantalla(g, "avis-b")
    assert "On viu el teu organisme durant la beta" in text and "28 de febrer de 2027" in text, text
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
    # Baixar no canvia de pantalla: els codis continuen aquí i surt «Continua».
    segueix = g.get_by_role("button", name="Continua", exact=True)
    assert not segueix.is_visible(), "«Continua» before the codes were saved"
    with g.expect_download() as d:
        g.get_by_role("button", name="Baixa'ls i continua").click()
    baixat = open(d.value.path(), encoding="utf-8").read()
    assert baixat.split() == codis, baixat
    g.wait_for_timeout(800)
    assert g.locator(".codis li").all_inner_texts() == codis, "the codes left the screen after the download"
    galetes = {c["name"]: c for c in mobil.cookies()}
    assert "__Host-xen-sessio" in galetes and galetes["__Host-xen-sessio"]["httpOnly"], galetes.keys()
    assert "__Host-alta" not in galetes, "the cookie of the sign-up is still there"
    assert prova("comptes").startswith("mobil@example.org=b0"), prova("comptes")
    segueix.click()

    # ---- Pas 4: fins a 3 repositoris públics (B7 i B8) ----
    text = pantalla(g, "repos-b")
    assert "Pas 4 de 4" in text and "Tria què mirarà" in text and "0 de 3" in text, text
    assert "Fins a 3 repositoris públics de GitHub. Només els llegeix: no hi escriu res." in text, text
    assert g.locator(".codis").count() == 0
    captura(g, "b7_repos")
    camp = g.get_by_label("Repositori")
    g.get_by_role("button", name="Comença").click()
    error(g, "Afegeix un repositori per començar.")
    for dolent in ["sintetic", "exemple/", "http://github.com/exemple/alfa", "https://example.org/exemple/alfa", "exemple/alfa/issues", "-exemple/alfa", "exemple/.."]:
        camp.fill(dolent)
        g.get_by_role("button", name="Afegeix-lo").click()
        error(g, "Escriu-lo com propietari/nom. O enganxa l'enllaç de GitHub.")
        assert g.locator(".repos li").count() == 0, dolent
    # El que la gent enganxa: el mateix que naixement.Repo, del servidor.
    for enganxat, vol in [("github.com/exemple/alfa", "exemple/alfa"), ("https://www.github.com/Exemple/Alfa/tree/main/docs", "exemple/alfa"),
                          ("https://github.com/exemple/alfa?tab=readme-ov-file#readme", "exemple/alfa"), ("https://github.com/exemple/alfa.git/", "exemple/alfa"),
                          ("https://gist.github.com/exemple/alfa", ""), ("https://github.com/exemple", ""), ("https://github.com/exemple/..", ""),
                          ("https://github.com@example.org/exemple/alfa", ""), ("github.com.example.org/exemple/alfa", "")]:
        assert g.evaluate("s => repoDe(s)", enganxat) == vol, enganxat
    camp.fill("https://github.com/Exemple/Beta.git")
    g.get_by_role("button", name="Afegeix-lo").click()
    g.wait_for_function("() => document.querySelectorAll('.repos li').length === 1")
    assert g.locator(".repos li span").all_inner_texts() == ["exemple/beta"]
    camp.fill("EXEMPLE/beta")
    g.get_by_role("button", name="Afegeix-lo").click()
    error(g, "Aquest ja el tens.")
    captura(g, "b8_repetit")
    for r in ["exemple/alfa", "exemple/gamma"]:
        camp.fill(r)
        camp.press("Enter")
    g.wait_for_function("() => document.querySelectorAll('.repos li').length === 3")
    text = g.inner_text("body")
    assert "3 de 3" in text and "Ja en tens 3, que és el màxim." in text, text
    assert not camp.is_visible(), "a fourth repository can be written"
    captura(g, "b8_tres")
    g.locator(".repos li").filter(has_text="exemple/gamma").get_by_role("button", name="Treu").click()
    g.wait_for_function("() => document.querySelectorAll('.repos li').length === 2")
    assert "2 de 3" in g.inner_text("body") and camp.is_visible()

    # Un dels dos no es troba: no neix res, i el text no diu si no hi és o és privat.
    prova("neix", final='{"estat":"error","repo":"exemple/beta","motiu":"no_disponible"}')
    g.get_by_role("button", name="Comença").click()
    text = pantalla(g, "llegint-b")
    assert "Fent la primera lectura…" in text and "Pots tancar. Continuarà sol." in text, text
    assert prova("neix") == "exemple/alfa,exemple/beta", prova("neix")
    captura(g, "b9_llegint")
    pantalla(g, "repos-b")
    error(g, "No trobem exemple/beta. Revisa el nom. Si és privat, no el podem llegir.")
    # El que s'havia triat continua aquí.
    assert g.locator(".repos li span").all_inner_texts() == ["exemple/alfa", "exemple/beta"]
    captura(g, "b8_no_trobat")
    # GitHub no respon.
    prova("neix", final='{"estat":"error","motiu":"github"}')
    g.get_by_role("button", name="Comença").click()
    pantalla(g, "llegint-b")
    pantalla(g, "repos-b")
    error(g, "GitHub no respon. El teu compte ja està creat. Torna-ho a provar més tard.")
    assert g.locator(".repos li").count() == 2

    # «Ho faré després»: el compte hi és, i l'app torna a ensenyar el pas.
    camp.fill("exemple/a-mig-escriure")
    g.get_by_role("button", name="Ho faré després").click()
    text = pantalla(g, "sense-b")
    assert "El compte ja està creat." in text and "Quan triïs un repositori, començarà." in text, text
    captura(g, "b9_sense")
    g.goto(url + "/")
    g.wait_for_url(url + "/beta?pas=repos")
    pantalla(g, "sense-b")
    g.get_by_role("button", name="Tria'n un").click()
    pantalla(g, "repos-b")
    assert g.locator(".repos li").count() == 0  # una càrrega nova: la llista era de la pàgina
    camp = g.get_by_label("Repositori")
    # El que hi ha escrit i no s'ha afegit també compta en començar.
    camp.fill("exemple/alfa")
    prova("neix", final='{"estat":"a_punt","repos":["exemple/alfa"]}')
    g.get_by_role("button", name="Comença").click()
    pantalla(g, "llegint-b")
    assert prova("neix") == "exemple/alfa", prova("neix")
    text = pantalla(g, "feta-b")
    for vol in ["Primera lectura feta", "Quan torno?", "Demà. Fa una lectura cada dia.", "M'avisareu?", "I si falla alguna cosa?", "És una beta. Escriu a hola@9xadn.com."]:
        assert vol in text, (vol, text)
    captura(g, "b9_feta")
    g.get_by_role("link", name="Ves a Avui").click()
    # Després, l'app, amb la sessió oberta. Un repositori que ja no es troba es diu a Avui.
    g.wait_for_url(url + "/")
    g.wait_for_selector("#avui:not([hidden])")
    g.wait_for_function("() => document.querySelector('#avui-cos .warn')")
    assert g.inner_text("#avui-cos .warn") == "Ja no trobem exemple/alfa. Potser ha canviat de nom o ja no és públic."
    captura(g, "b8_avui")
    assert g.evaluate("() => localStorage.length + sessionStorage.length") == 0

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
    prova("neix", reinicia="1")
    assert not g.get_by_role("button", name="Continue", exact=True).is_visible()
    g.get_by_role("button", name="Copy and continue").click()
    assert len(g.evaluate("() => navigator.clipboard.readText()").split()) == 10
    assert g.locator(".codis li").count() == 10
    g.get_by_role("button", name="Continue", exact=True).click()
    text = pantalla(g, "repos-b")
    assert "Step 4 of 4" in text and "Choose what it looks at" in text and "0 of 3" in text, text
    g.get_by_role("button", name="I'll do it later").click()
    text = pantalla(g, "sense-b")
    assert "Your account is ready." in text and "It will start once you choose a repository." in text, text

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
    esperats = [c for c in consola if "Failed to load resource" in c and ("401" in c or "400" in c or "409" in c)]
    # El 409 és l'app que troba el compte sense organisme i torna al pas 4.
    assert len(consola) == len(esperats) == 4, consola
    browser.close()
print("ok")
