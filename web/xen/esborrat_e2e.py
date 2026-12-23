"""Les pantalles d'esborrar el compte, D1 a D7, en un navegador de mòbil (B6).

L'app és la de veritat; l'API la fa aquest fitxer, amb el contracte de la B6
(POST /api/esborrat i /api/esborrat/atura, i Esborrat a GET /api/estat). Dades
SINTÈTIQUES. El crida enllacos_e2e.py.
"""
import json
import os
from datetime import datetime, timezone
from pathlib import Path

CAPTURES = os.getenv("XEN_CAPTURES")
TOK = "A" * 43
PW, CODI = "una frase sintètica llarga", "123456"


def seg(*d):
    return int(datetime(*d, 12, tzinfo=timezone.utc).timestamp())


class Servidor:
    """El que diria el servidor: un compte, amb organisme o sense."""

    def __init__(self, naixement="a_punt", fi=seg(2027, 1, 27), copies=seg(2027, 2, 19), segon="totp"):
        self.segon = segon
        self.naixement, self.fi, self.copies = naixement, fi, copies
        self.sessio, self.esborrat, self.esborrant, self.respon, self.vist = True, False, False, None, []

    def __call__(self, r):
        cami = r.request.url.split("/api/", 1)[1]
        cos = r.request.post_data_json if r.request.method == "POST" else None
        self.vist.append((cami, cos))
        assert TOK not in r.request.url
        estat, j = self.contesta(cami, cos)
        if estat == 0:
            r.abort()
        else:
            r.fulfill(status=estat, content_type="application/json", body=json.dumps(j))

    def contesta(self, cami, cos):
        if cami == "esborrat/atura" and cos.get("testimoni"):
            if self.respon:
                return self.respon
            if not self.esborrat:
                return 400, {"error": "enllac"}
            self.esborrat = self.sessio = False
            return 200, {"ok": True}
        if cami == "entrada":
            return 200, {"repte": "r", "segon": self.segon}
        if cami == "entrada/segon":
            self.sessio = True
            return 200, {"ok": True}
        if not self.sessio:
            return 401, {"error": "sessio"}
        if cami == "sortida":
            self.sessio = False
            return 200, {"ok": True}
        if cami == "estat":
            return 200, {"Compte": "0123456789abcdef", "Segon": self.segon, **({"Esborrat": self.fi, "EsborratCopies": self.copies} if self.esborrat else {})}
        if cami == "esborrat":
            if self.respon:
                return self.respon
            self.esborrat, self.sessio = True, False
            return 200, {"fi": self.fi, "copies": self.copies}
        if cami == "esborrat/atura":
            if self.respon:
                return self.respon
            self.esborrat = False
            return 200, {"ok": True}
        if self.esborrant:
            return 409, {"error": "esborrat"}
        if cami == "xen/naixement":
            return 200, {"estat": self.naixement}
        if self.esborrat:
            return 409, {"error": "esborrat"}
        if self.naixement != "a_punt":
            return 409, {"error": "sense_organisme"}
        return 200, {"versio": 1, "estat": "res", "data": "2027-01-20", "agenda": {"mirat": [], "no_mirat": []}}


def prova(p, browser, url):
    errors = []

    def nova(s, hash="", **mes):
        c = browser.new_context(**p.devices["Pixel 7"], locale="ca-ES", timezone_id="Europe/Madrid", **mes)
        g = c.new_page()
        g.set_default_timeout(15000)
        g.on("pageerror", lambda e: errors.append(str(e)))
        g.route("**/api/**", s)
        g.goto(url + "/" + hash)
        return g

    def titol(g, text):
        g.get_by_role("heading", name=text, exact=True).wait_for()
        for ample in (320, 412):
            g.set_viewport_size({"width": ample, "height": 839})
            assert g.evaluate("document.documentElement.scrollWidth <= innerWidth"), f"«{text}» scrolls sideways at {ample}"
        return g.locator("body").inner_text()

    def captura(g, nom):
        if CAPTURES:
            g.screenshot(path=str(Path(CAPTURES) / f"{nom}.png"), full_page=True)

    def toca(g, nom):
        g.get_by_role("button", name=nom, exact=True).click()

    def fins_d2(g, boto="Esborra l’organisme i el compte"):
        toca(g, "Compte")
        toca(g, boto)
        titol(g, boto)
        toca(g, "Continua")
        titol(g, "Confirma que ho vols esborrar")

    def omple(g, codi=CODI):
        g.fill("#d2-contrasenya", PW)
        g.fill("#d2-codi", codi)
        g.locator("#b-d2").click()

    def entra(g):
        g.fill("#correu", "nom@example.org")
        g.fill("#contrasenya", PW)
        g.locator("#f-entrada [type=submit]").click()
        g.fill("#e-codi", CODI)

    def demanats(s):
        return [c for n, c in s.vist if n == "esborrat"]

    def esborrant(g):
        t = titol(g, "Ja no es pot aturar")
        assert "S’està esborrant tot. T’ho confirmarem per correu." in t, t
        assert g.locator("#b-d5-baixa").is_hidden() and g.locator("#b-d5").is_hidden() and g.locator("#b-d5-surt").is_visible()

    # D1: què passa. Baixar-lo abans torna aquí.
    s = Servidor()
    g = nova(s)
    g.locator("#avui", has_text="Avui no hi ha res.").wait_for()
    toca(g, "Compte")
    toca(g, "Esborra l’organisme i el compte")
    t = titol(g, "Esborra l’organisme i el compte")
    for frase in ("S’esborra tot alhora. Tens 7 dies per aturar-ho.", "En 30 dies com a màxim", "la llista de repositoris", "Els fitxers que t’has baixat són teus."):
        assert frase in t, t
    captura(g, "d1")
    toca(g, "Baixa el teu organisme abans")
    titol(g, "Baixa el teu organisme")
    toca(g, "Compte")
    fins_d2(g)

    # D2 i D4: cada no diu que no s'ha esborrat res; sense resposta, no ho sap.
    omple(g, "12")
    g.locator("#d2-error", has_text="No s’ha esborrat res.Revisa la contrasenya i el codi.").wait_for()
    assert demanats(s) == [], "a code of two digits was sent"
    for respon, text in (((401, {"error": "credencials"}), "No s’ha esborrat res.Revisa la contrasenya i el codi."),
                         ((429, {"error": "espera", "segons": 7200}), "No s’ha esborrat res.Massa intents. Torna-ho a provar d’aquí a 2 hores."),
                         ((503, {"error": "no_disponible"}), "No s’ha esborrat res.Ara no es pot esborrar des de l’app. Escriu a hola@9xadn.com."),
                         ((409, {"error": "protegit"}), "No s’ha esborrat res.Aquest compte no es pot esborrar des de l’app."),
                         ((502, {}), "No sabem si ha arribat.Torna a entrar: si ha arribat, veuràs la data d’esborrat. També t’ho direm per correu."),
                         ((0, {}), "No sabem si ha arribat.Torna a entrar: si ha arribat, veuràs la data d’esborrat. També t’ho direm per correu.")):
        s.respon, n = respon, len(demanats(s))
        omple(g)
        g.wait_for_function("(t) => { const e = document.querySelector('#d2-error'); return !e.hidden && e.textContent === t }", arg=text)
        assert len(demanats(s)) == n + 1, f"{respon}: asked more than once"
    captura(g, "d4")
    # Sortir de la pantalla oblida la contrasenya.
    g.locator("#b-d2-no").click()
    titol(g, "El teu compte")
    assert g.input_value("#d2-contrasenya") == "" and g.input_value("#d2-codi") == ""

    # D3: les dates són les del servidor, i no queda res a la pàgina.
    s.respon = None
    fins_d2(g)
    captura(g, "d2")
    toca(g, "Fes servir un codi de recuperació")
    omple(g, "ABCD EFGH")
    t = titol(g, "L’organisme està aturat")
    assert demanats(s)[-1] == {"contrasenya": PW, "codi": "ABCDEFGH"}
    for frase in ("L’esborrarem el 27 de gener, amb el compte.", "Fins al 27/01", "El 27/01", "Com a molt tard, el 19/02"):
        assert frase in t, t
    assert "fonts" not in t and "cada font" not in t, t
    assert g.input_value("#d2-contrasenya") == "" and g.locator("#avui-cos").inner_text() == ""
    captura(g, "d3")

    # D5: en tornar a entrar, no hi ha res més que baixar, aturar o sortir.
    toca(g, "Tanca")
    g.locator("#entrada").wait_for()
    entra(g)
    t = titol(g, "S’esborrarà el 27 de gener")
    assert "El teu organisme està aturat. Després del dia 27 no el podrem recuperar." in t, t
    assert g.locator("#pestanyes").is_hidden() and g.locator("#b-compte").is_hidden()
    captura(g, "d5")
    toca(g, "Baixa el teu organisme")
    titol(g, "Baixa el teu organisme")
    assert g.locator("#pestanyes").is_hidden() and g.locator("#b-compte").is_hidden()
    g.reload()
    titol(g, "S’esborrarà el 27 de gener")
    toca(g, "Surt")
    g.locator("#entrada").wait_for()
    entra(g)
    titol(g, "S’esborrarà el 27 de gener")
    s.respon = (400, {"error": "enllac"})
    toca(g, "Atura l’esborrat")
    esborrant(g)
    s.respon = None
    # Ja s'ha aturat des d'un altre lloc: l'app torna a Avui.
    s.esborrat, s.respon = False, (409, {"error": "estat"})
    g.reload()
    g.locator("#avui", has_text="Avui no hi ha res.").wait_for()
    s.esborrat = True
    g.reload()
    titol(g, "S’esborrarà el 27 de gener")
    s.esborrat = False
    toca(g, "Atura l’esborrat")
    g.locator("#avui", has_text="Avui no hi ha res.").wait_for()
    # I si diu que no i l'esborrat hi continua sent, ja és tard.
    s.esborrat = True
    g.reload()
    toca(g, "Atura l’esborrat")
    esborrant(g)
    s.respon = None
    # El dia 7, en entrar, tampoc no s'ofereix res que ja no es pugui fer.
    s.esborrant = True
    g.reload()
    esborrant(g)
    captura(g, "d5_esborrant")
    s.esborrant = False
    g.reload()
    titol(g, "S’esborrarà el 27 de gener")
    assert g.locator("#b-d5-baixa").is_visible()
    toca(g, "Atura l’esborrat")
    t = titol(g, "Esborrat aturat")
    assert "L’organisme continua en pausa fins que el tornis a posar en marxa." in t, t
    assert s.vist[-1] == ("esborrat/atura", {})
    captura(g, "d5_fet")
    toca(g, "Continua")
    g.locator("#avui", has_text="Avui no hi ha res.").wait_for()
    assert g.locator("#pestanyes").is_visible() and g.locator("#b-compte").is_visible()

    # Demanat des d'un altre lloc: l'app oberta passa a D5 en la petició següent.
    s.esborrat = True
    g.evaluate("document.dispatchEvent(new Event('visibilitychange'))")
    titol(g, "S’esborrarà el 27 de gener")
    s.esborrat = False
    g.evaluate("document.dispatchEvent(new Event('visibilitychange'))")
    g.locator("#avui", has_text="Avui no hi ha res.").wait_for()

    # D7: qui no ha triat cap repositori. Només es parla del compte.
    s = Servidor("sense_repos", fi=seg(2027, 2, 1), copies=seg(2027, 3, 11))
    g = nova(s)
    g.locator("#avui", has_text="El compte ja està creat.").wait_for()
    toca(g, "Compte")
    assert g.locator("#b-baixa").is_hidden()
    toca(g, "Esborra el compte")
    t = titol(g, "Esborra el compte")
    assert "Encara no tens cap organisme. Tens 7 dies per aturar-ho." in t and "Baixa" not in t and "fitxers" not in t, t
    captura(g, "d7")
    toca(g, "Cancel·la")
    fins_d2(g, "Esborra el compte")
    omple(g)
    t = titol(g, "Hem tancat totes les sessions")
    for frase in ("Esborrarem el compte l’1 de febrer.", "Fins a l’01/02", "L’01/02", "Com a molt tard, l’11/03"):
        assert frase in t, t
    assert "rganisme" not in t, t
    toca(g, "Tanca")
    entra(g)
    t = titol(g, "S’esborrarà l’1 de febrer")
    assert "Després del dia 1 no podrem recuperar el compte." in t and "Baixa" not in t, t
    toca(g, "Atura l’esborrat")
    assert "rganisme" not in titol(g, "Esborrat aturat").replace("El teu organisme", "", 1)

    # Sense l'app de codis, n'hi ha prou amb la contrasenya (doc 53).
    s = Servidor(segon="correu")
    g = nova(s)
    g.locator("#avui", has_text="Avui no hi ha res.").wait_for()
    fins_d2(g)
    assert g.locator("#d2-codi").is_hidden() and g.locator("#b-d2-canvia").is_hidden()
    g.locator("#b-d2").click()
    g.locator("#d2-error", has_text="No s’ha esborrat res.Revisa la contrasenya.").wait_for()
    assert demanats(s) == [], "it was asked with no password"
    captura(g, "d2_correu")
    g.fill("#d2-contrasenya", PW)
    g.locator("#b-d2").click()
    titol(g, "L’organisme està aturat")
    assert demanats(s) == [{"contrasenya": PW, "codi": ""}]

    # D6: l'enllaç del correu no fa res fins que es toca el botó.
    s = Servidor()
    s.sessio, s.esborrat = False, True
    g = nova(s, "#esborrat=" + TOK)
    titol(g, "Han demanat esborrar el teu compte")
    g.wait_for_timeout(300)
    assert s.vist == [] and g.url == url + "/" and TOK not in g.content(), (s.vist, g.url)
    captura(g, "d6")
    s.respon = (0, {})
    toca(g, "Atura l’esborrat")
    g.locator("#d6-error", has_text="No hi ha connexió amb el servidor.").wait_for()
    s.respon = None
    toca(g, "Atura l’esborrat")
    t = titol(g, "Esborrat aturat. Ara canvia la contrasenya.")
    assert "Hem tancat totes les sessions." in t and s.vist[-1] == ("esborrat/atura", {"testimoni": TOK}), t
    captura(g, "d6_fet")
    toca(g, "Posa una contrasenya nova")
    titol(g, "Posa una contrasenya nova")
    # Usat, inventat o mal escrit: el mateix.
    vist = []
    for e in (TOK, "curt"):
        g = nova(s, "#esborrat=" + e)
        if e == TOK:
            toca(g, "Atura l’esborrat")
        vist.append(titol(g, "Aquest enllaç ja no val"))
    assert vist[0] == vist[1] and "Ha caducat o ja s’ha fet servir." in vist[0], vist
    captura(g, "d6_no")

    assert g.evaluate("localStorage.length + sessionStorage.length") == 0
    assert errors == [], errors
