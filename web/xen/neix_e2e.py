"""Triar els repositoris i néixer, en un mòbil i en un ordinador (doc 33, B4).

Dades SINTÈTIQUES. El crida la prova TestNeixAlNavegador, de cmd/xen-api, que
serveix la pàgina i les rutes de xen-api de veritat, i fa de procés de la plaça.
Ús: neix_e2e.py URL
"""
import csv
import json
import re
import time
import os
import sys
import urllib.parse
import urllib.request
from playwright.sync_api import sync_playwright

url = sys.argv[1]
CAPTURES = os.getenv("XEN_CAPTURES")


def prova(que, **q):
    with urllib.request.urlopen(f"{url}/prova/{que}?{urllib.parse.urlencode(q)}") as r:
        return r.read().decode()


def captura(g, nom):
    if CAPTURES:
        g.screenshot(path=f"{CAPTURES}/neix_{nom}.png", full_page=True)


def pantalla(g, nom):
    try:
        g.wait_for_selector(f'[data-pantalla="{nom}"]', timeout=12000)
    except Exception:
        raise AssertionError(f"waiting for {nom} at {g.url}: " + g.inner_text("body"))
    text = g.inner_text("body")
    assert "Xen" not in text, text
    assert g.locator("h1").evaluate("e => e === document.activeElement"), f"{nom}: the focus is not on the title"
    for ample in (320, 412):
        g.set_viewport_size({"width": ample, "height": 839})
        assert g.evaluate("document.documentElement.scrollWidth <= innerWidth"), f"{nom} scrolls sideways at {ample}"
    return text


def error(g, vol):
    g.wait_for_function("t => { const e = document.querySelector('.err'); return e && !e.hidden && e.textContent === t }", arg=vol)


def triats(g):
    return g.locator(".triat b").all_inner_texts()


with sync_playwright() as p:
    browser = p.chromium.launch(executable_path=os.getenv("CHROMIUM") or None)
    fora, trencat = [], []

    def nova(ctx, cami):
        g = ctx.new_page()
        g.set_default_timeout(12000)
        g.on("pageerror", lambda e: trencat.append(str(e)))
        g.on("request", lambda r: fora.append(r.url) if not r.url.startswith((url, "blob:")) else None)
        g.goto(url + cami)
        return g

    def entra(g):
        g.fill("#correu", "nom@example.org")
        g.fill("#contrasenya", "frase sintètica llarga")
        g.locator("#f-entrada [type=submit]").click()
        g.fill("#e-codi", "111111")

    mobil = browser.new_context(**p.devices["Pixel 7"], locale="ca-ES")
    # Sense sessió, triar els repositoris porta a l'entrada. En entrar, qui
    # no en té cap va directe a triar-los.
    g = nova(mobil, "/beta?l=ca#repos")
    g.locator("#entrada").wait_for()
    entra(g)
    text = pantalla(g, "repos-b")
    assert "Pas 3 de 3" in text and "Tria què mirarà" in text, text
    assert "Fins a 3 projectes públics de GitHub." in text, text

    camp, afegeix, comenca = g.get_by_label("Repositori"), g.get_by_role("button", name="Afegeix-lo"), g.get_by_role("button", name="Comença")
    comenca.click()
    error(g, "Afegeix un repositori per començar.")
    for dolent in ("sintetic", "sintetic/alfa/beta", "https://example.org/sintetic/alfa", "github.com/sintetic", "sintetic/..", "-a/b", "<b>/x"):
        camp.fill(dolent)
        afegeix.click()
        error(g, "Escriu-lo com propietari/nom. O enganxa l'enllaç de GitHub.")
        assert triats(g) == [], dolent
    # El que la gent enganxa.
    for escrit in ("Sintetic/Alfa", "github.com/sintetic/alfa", "https://www.github.com/sintetic/alfa/", "https://github.com/sintetic/alfa.git",
                   " https://github.com/sintetic/alfa/tree/main/docs ", "https://github.com/sintetic/alfa?tab=readme-ov-file", "https://github.com/sintetic/alfa#readme"):
        camp.fill(escrit)
        camp.press("Enter")
        g.wait_for_function("() => document.querySelectorAll('.triat').length === 1")
        assert triats(g) == ["sintetic/alfa"], (escrit, triats(g))
        assert camp.input_value() == ""
        g.get_by_role("button", name="Treu sintetic/alfa").click()
        assert triats(g) == []
    for r in ("sintetic/web", "sintetic/alfa"):
        camp.fill(r)
        afegeix.click()
    camp.fill("sintetic/WEB")
    afegeix.click()
    error(g, "Aquest ja el tens.")
    camp.fill("sintetic/tres")
    afegeix.click()
    camp.fill("sintetic/quatre")
    afegeix.click()
    error(g, "Ja en tens 3, que és el màxim.")
    g.get_by_role("button", name="Treu sintetic/tres").click()
    camp.fill("")
    captura(g, "b7_repos")
    assert prova("demanats") == "[]"

    # Un que GitHub no ensenya: es veu quin és, i no es perd el que hi havia.
    comenca.click()
    text = pantalla(g, "prepara-b")
    assert "Comprovant els repositoris…" in text and "Pots tancar. Continuarà sol." in text, text
    assert prova("demanats") == "[[sintetic/alfa sintetic/web]]", prova("demanats")
    captura(g, "b8_comprovant")
    prova("acaba", repo="sintetic/web", motiu="no_disponible")
    pantalla(g, "repos-b")
    error(g, "No trobem sintetic/web. Revisa el nom. Si és privat, no el podem llegir.")
    assert triats(g) == ["sintetic/web", "sintetic/alfa"]
    captura(g, "b8_no_trobat")
    for motiu, vol in (("github", "GitHub no respon. El teu compte ja està creat. Torna-ho a provar més tard."),
                       ("intern", "La primera lectura no ha començat. El que has escrit continua aquí. Torna-ho a provar.")):
        g.get_by_role("button", name="Comença").click()
        pantalla(g, "prepara-b")
        prova("acaba", motiu=motiu)
        pantalla(g, "repos-b")
        error(g, vol)
        assert len(triats(g)) == 2

    # Després: l'app diu que el compte hi és i torna a portar aquí.
    g.get_by_role("button", name="Ho faré després").click()
    g.locator("#avui", has_text="El compte ja està creat.").wait_for()
    assert "Quan triïs un repositori, començarà." in g.inner_text("#avui")
    captura(g, "b9_sense")
    g.get_by_role("button", name="Tria’n un").click()
    pantalla(g, "repos-b")
    error(g, "Alguna cosa ha fallat al servidor. Torna-ho a provar.")

    # Escrit i sense afegir: «Comença» el compta. Es pot tancar a mig fer.
    g.get_by_label("Repositori").fill("sintetic/alfa")
    g.get_by_role("button", name="Comença").click()
    pantalla(g, "prepara-b")
    altra = nova(mobil, "/")
    altra.locator("#avui", has_text="Comprovant els repositoris…").wait_for()
    g.goto(url + "/beta?l=ca#repos")
    g.reload()
    pantalla(g, "prepara-b")
    # Nascut, però encara llegint: no diu que ha acabat.
    prova("neix")
    text = pantalla(g, "llegint-b")
    # Avui, a l'altra pestanya, tampoc no es queda aturat a mig camí: ni quan
    # l'organisme encara no ha llegit res, ni quan una petició falla.
    altra.locator("#avui", has_text="Avui encara no ha mirat res.").wait_for()
    cau = []
    altra.route("**/api/xen/avui", lambda r: (cau.append(1), r.abort() if len(cau) == 1 else r.continue_()))
    assert "Fent la primera lectura…" in text and "Primera lectura feta" not in text, text
    g.wait_for_timeout(2500)
    assert g.locator('[data-pantalla="llegint-b"]').count() == 1
    prova("llegeix")
    text = pantalla(g, "feta-b")
    for frase in ("Primera lectura feta", "Torna demà: fa una lectura cada dia."):
        assert frase in text, text
    captura(g, "b9_feta")
    altra.locator("#avui", has_text="Avui no hi ha res.").wait_for()
    assert len(cau) > 1, "the failed request was not made"
    g.get_by_role("button", name="Ves a Avui").click()
    g.locator("#avui", has_text="Avui no hi ha res.").wait_for()
    assert "Ja no trobem" not in g.inner_text("#avui")

    # Més endavant, un que desapareix.
    prova("perd", repo="sintetic/alfa")
    g.reload()
    g.locator("#avui .warn", has_text="Ja no trobem sintetic/alfa.").wait_for()
    assert "Potser ha canviat de nom o ja no és públic." in g.inner_text("#avui")
    captura(g, "b8_ja_no")
    # L'endemà, abans del cicle: la troballa d'ahir s'espera i el que sap del
    # projecte hi és. El text de la font és text, i cap enllaç surt de GitHub.
    prova("sap")
    g.reload()
    empremta = g.get_by_role("button", name="alfa: per decidir")
    empremta.wait_for()

    def avui_net(frases, imatges):
        text = g.inner_text("#avui")
        for frase in frases:
            assert frase in text, (frase, text)
        assert text.count("<img src=x onerror=alert(1)>") == imatges and g.locator("#avui img, #avui b b").count() == 0
        assert all(h.startswith("https://github.com/") for h in g.locator("#avui a").evaluate_all("as => as.map(a => a.href)"))
        for ample in (320, 412):
            g.set_viewport_size({"width": ample, "height": 839})
            assert g.evaluate("document.documentElement.scrollWidth <= innerWidth"), f"Avui scrolls sideways at {ample}"

    avui_net(("El teu organisme mira alfa.", "La PR 4 no es mou des del 20/12", "trobada el 01/01"), 1)
    captura(g, "avui_sap")
    # Tocar el projecte l'acosta, amb adreça pròpia, i enrere torna a Avui.
    # Un canvi de mida refà el dibuix: qui hi va amb el teclat no perd el lloc.
    empremta.focus()
    vella = empremta.element_handle()
    g.set_viewport_size({"width": 320, "height": 839})
    g.wait_for_function("e => !e.isConnected", arg=vella)
    assert g.evaluate("document.activeElement.matches('#org .empremta')"), "the redraw dropped the focus"
    g.keyboard.press("Enter")
    g.get_by_role("heading", name="alfa", exact=True).wait_for()
    assert g.url.endswith("#projecte-1"), g.url
    g.locator("summary", has_text="Tots els detalls").click()
    avui_net(("<b>tests</b>", "funciona", "Llegit ahir", "2 commits en 7 dies, l’últim ahir", "3 issues oberts",
              "Des de la lectura del 31/12", "1 commit nou", "Fa 13 dies que no es mou"), 1)
    captura(g, "avui_projecte")
    g.go_back()
    empremta.wait_for()
    assert "#" not in g.url and g.evaluate("document.activeElement.getAttribute('aria-label')") == "alfa: per decidir"
    empremta.press("Enter")
    g.get_by_role("heading", name="alfa", exact=True).wait_for()
    g.keyboard.press("Escape")
    empremta.wait_for()
    # Les fitxes: les mateixes dades, i un CSV on cap text de fora és fórmula.
    dolents = {}
    dolent = '=HYPERLINK("https://exemple.test";"x")\r\n(a\\b'

    def avui_dolent(ruta):
        r = ruta.fetch()
        v = r.json()
        f = v["fitxes"][0]
        dolents["repo"] = f["repo"]
        altra = json.loads(json.dumps(f))
        altra["repo"] = "zeta/alfa"
        v["fitxes"].append(altra)
        t = json.loads(json.dumps(v["troballes"][0]))
        t["repo"], t["seq"] = "zeta/alfa", 999
        t["titol"] = dolent
        v["troballes"][0]["titol"] = "\t@SUM(1)"
        v["troballes"].append(t)
        ruta.fulfill(response=r, json=v)
    g.route("**/api/xen/avui", avui_dolent)
    g.reload()
    g.get_by_role("button", name="Fitxes", exact=True).click()
    assert g.url.endswith("#fitxes"), g.url
    # Dos projectes amb el mateix nom porten el propietari, cada un la seva fitxa.
    assert sorted(g.locator(".targeta h2").all_inner_texts()) == sorted([dolents["repo"], "zeta/alfa"])
    captura(g, "avui_fitxes")
    for ample in (320, 412):
        g.set_viewport_size({"width": ample, "height": 839})
        assert g.evaluate("document.documentElement.scrollWidth <= innerWidth"), f"Fitxes scrolls sideways at {ample}"
    with g.expect_download() as d:
        g.get_by_role("button", name="Baixa les fitxes en CSV").click()
    with open(d.value.path(), encoding="utf-8-sig", newline="") as fh:
        files = list(csv.reader(fh, delimiter=";"))
    assert len(files) == 3 and len({len(x) for x in files}) == 1, files
    assert not [c for x in files for c in x if re.match(r"\s*[=+\-@]", c) or re.search(r"[\t\r\n]", c)], files
    assert any(c.startswith("'@SUM(1)") for c in files[1]) and "'" + dolent.replace("\r\n", " ") in files[2], files
    # El PDF és la impressió del navegador: s'obre i no porta res que s'executi.
    paper = g.pdf(format="A4", print_background=True)
    assert paper.startswith(b"%PDF") and not re.search(rb"/(JavaScript|JS|Launch|SubmitForm|EmbeddedFile)\b", paper)
    assert not re.search(rb"/URI \((?!https://github\.com/)", paper), re.findall(rb"/URI \([^)]*", paper)
    g.unroute("**/api/xen/avui")
    # El dibuix hi cap sempre: tres projectes quiets, o molt actius i sense
    # llegir, amb noms llargs, en mòbils baixos. Només surten les fitxes, sense
    # el botó, si el titular de la pregunta quedaria tapat. I una finestra que
    # s'encongeix un moment no deixa Avui a les fitxes.
    for n, falla in ((0, False), (90, True)):
        def avui_tres(ruta):
            r = ruta.fetch()
            v = r.json()
            f, t = v["fitxes"][0], v["troballes"][0]
            v["fitxes"] = [{**f, "repo": f"exemple/{nom}", "activitat": [{**d, "n": n} for d in f["activitat"]]}
                           for nom in ("un", "servidor-de-notificacions", "documentacio-tecnica")]
            v["troballes"] = [{**t, "repo": "exemple/un"}]
            v["fallides"] = [{**x, "repo": y["repo"]} for y in v["fitxes"] for x in [{"font": "x"}]] if falla else []
            ruta.fulfill(response=r, json=v)
        g.route("**/api/xen/avui", avui_tres)
        for mida in ((320, 568), (360, 640), (390, 664), (412, 839), (1440, 900)):
            g.set_viewport_size({"width": mida[0], "height": mida[1]})
            g.goto(url + "/")
            g.reload()
            g.locator("#avui-ttl:not(:empty)").wait_for()
            assert g.evaluate("document.querySelector('#avui-ttl').getBoundingClientRect().bottom <= innerHeight - (innerWidth < 640 ? 60 : 0)"), f"the headline is hidden at {mida}"
            if n and mida[0] < 412 and g.locator("#avui.graella").count():
                assert not g.locator("#modes").is_visible(), "a button that does nothing"
                continue
            g.locator("#org .etiqueta").nth(2).wait_for()
            g.set_viewport_size({"width": 4, "height": 4})
            g.locator("#avui.graella").wait_for(state="attached")
            assert g.locator("#modes").get_attribute("hidden") is not None, "a button that does nothing"
            g.set_viewport_size({"width": mida[0], "height": mida[1]})
            g.locator("#org .etiqueta").nth(2).wait_for()
            assert g.evaluate("document.documentElement.scrollWidth <= innerWidth"), f"Avui scrolls sideways at {mida}"
            alt = "document.querySelector('#org-lloc').clientHeight"
            abans = g.evaluate(alt)
            g.get_by_role("button", name="Agenda", exact=True).click()
            g.wait_for_function(f"{alt} === 0")
            g.get_by_role("button", name="Avui", exact=True).click()
            g.wait_for_function(f"{alt} > 0")
            g.wait_for_timeout(100)
            assert g.evaluate(alt) == abans, f"Avui came back with another height at {mida}"
        captura(g, f"avui_tres_{n}")
        g.unroute("**/api/xen/avui")
    g.set_viewport_size({"width": 412, "height": 839})
    g.goto(url + "/#fitxes")
    g.reload()
    g.reload()
    g.locator(".targeta").wait_for()
    g.get_by_role("button", name="Gràfic", exact=True).click()
    empremta.wait_for()
    assert "#" not in g.url, g.url
    g.locator("summary", has_text="Per què?").click()
    # Una resposta diu què passarà.
    g.route("**/api/xen/resposta", lambda r: r.fulfill(status=200, content_type="application/json", body="{}"))
    g.get_by_role("button", name="No m’ho tornis a dir en 30 dies").click()
    g.locator("#avis", has_text="D’acord. No t’ho torno a dir en 30 dies.").wait_for()
    # Amb l'organisme fet, aquesta pantalla ja no surt.
    g.goto(url + "/beta?l=ca#repos")
    g.locator("#avui .warn").wait_for()

    # En castellà i en anglès; i massa intents, amb l'espera en hores.
    prova("buida")
    for l, escriu, comenca, titol, espera in (("es", "Repositorio", "Empezar", "Elige qué mirará", "Demasiados intentos. Vuelve a probar dentro de "),
                                              ("en", "Repository", "Start", "Choose what it looks at", "Too many attempts. Try again in ")):
        g = nova(mobil, f"/beta?l={l}#repos")
        assert titol in pantalla(g, "repos-b")
        while True:
            g.get_by_label(escriu).fill("sintetic/alfa")
            g.get_by_role("button", name=comenca).click()
            g.wait_for_function("() => document.querySelector('[data-pantalla=prepara-b]') || (document.querySelector('.err') && !document.querySelector('.err').hidden)")
            if not g.locator('[data-pantalla="prepara-b"]').count():
                break
            prova("acaba", motiu="github")
            pantalla(g, "repos-b")
            g.get_by_role("button", name="sintetic/alfa").click()
        text = g.locator(".err").inner_text()
        assert text.startswith(espera) and ("hora" in text or "hour" in text or "minut" in text), text
        # El límit s'acaba amb el dia UTC: des de 60 minuts, en hores.
        resten = 1440 - (time.time() % 86400) / 60
        if resten > 61:
            assert "minut" not in text, text

    # Sense connexió, el que s'ha escrit es queda.
    g.route("**/api/xen/neix", lambda r: r.abort())
    g.get_by_role("button", name="Start").click()
    error(g, "You're offline. Try again when you're connected.")
    assert triats(g) == ["sintetic/alfa"]
    assert g.evaluate("localStorage.length + sessionStorage.length") == 0
    assert not fora and not trencat, (fora, trencat)
    browser.close()
print("ok")
