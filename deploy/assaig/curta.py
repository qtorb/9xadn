#!/usr/bin/env python3
"""9xADN · assaig de l'alta curta (doc 53) contra xen-id de veritat. Com a root, a
la màquina virtual, amb les altes obertes. Comptes 21 a 23, que només són d'aquí.

  curta.py tot      curta.py caducat (mou el rellotge 11 minuts)
  curta.py s35 (mou el rellotge fins a dues hores; amb rc2 sense S35 ha de fallar)

Cada línia diu què havia de passar i què ha passat. SINTÈTIC."""
import glob, subprocess, sys, time
import prova
from prova import D, PW, XIFRES, cal, cos_correu, espera_correu, fes, obre, totp, ultim

mal = 0
vistos = set()  # tots els codis enviats, per buscar-los al registre


def vol(que, v, h):
    global mal
    if h == v:
        print(f"  bé: {que} ({h})", flush=True)
    else:
        mal = 1
        print(f"  MAL: {que}: esperava {v} i és {h}", flush=True)


def f(o, cami, cos=None):
    """Una petició; si és el fre per adreça d'internet, espera i hi torna."""
    for _ in range(8):
        r = fes(o, cami, cos)
        if not (r[0] == 429 and isinstance(r[1], dict) and r[1].get("error") == "massa_peticions"):
            return r
        time.sleep(20)
    sys.exit("FALLA: massa peticions")


def er(r):
    return f"{r[0]} {r[1].get('error', 'ok') if isinstance(r[1], dict) else r[1]}"


def adreca(n):
    return f"prova{n}@assaig.test"


def quants(n):
    """Quants correus amb un codi ha rebut: els avisos poden arribar uns segons més tard."""
    return len([x for x in glob.glob(f"{D}/bustia/*-{adreca(n)}") if prova.re.search(XIFRES, cos_correu(x))])


def nou(n):
    return prova.urllib.request.build_opener(
        prova.urllib.request.HTTPSHandler(context=prova.ssl._create_unverified_context()),
        prova.urllib.request.HTTPCookieProcessor(prova.http.cookiejar.CookieJar()))


def codi(n, abans):
    x = espera_correu(adreca(n), abans, XIFRES)
    vistos.add(x)
    return x


def altre(x):
    return "%06d" % ((int(x) + 1) % 10**6)


def entrada(n, o, pw=None):
    abans = ultim(adreca(n))
    r = f(o, "/api/entrada", {"correu": adreca(n), "contrasenya": pw or PW + str(n)})
    return r, abans


def segon(o, repte, c):
    return f(o, "/api/entrada/segon", {"repte": repte, "codi": c})


def alta(n, dolent=False):
    o = nou(n)
    abans = ultim(adreca(n))
    cal("alta", f(o, "/api/alta", {"correu": adreca(n), "avis": "2026-12-23", "l": "ca", "major": True}))
    c = codi(n, abans)
    if dolent:
        vol("alta amb un codi que no és", "401 codi", er(f(o, "/api/alta/codi", {"codi": altre(c), "contrasenya": PW + str(n)})))
    r = f(o, "/api/alta/codi", {"codi": c, "contrasenya": PW + str(n)})
    vol(f"alta {n}: amb el codi bo neix el compte", (200, {"ok": True}), r)
    e = f(o, "/api/estat")
    vol("i ja té la sessió oberta, amb el correu com a segon factor", (200, "correu"), (e[0], e[1].get("Segon")))
    if dolent:
        vol("el mateix codi d'alta, un altre cop", "410 alta_caducada", er(f(o, "/api/alta/codi", {"codi": c, "contrasenya": PW + str(n)})))
        x = f(o, "/api/alta/totp", {"codi": "123456"})
        vol("/api/alta/totp ja no hi és", 404, x[0])
    return o


def compte21():
    print("== 21: entrar amb el codi del correu")
    s = alta(21, True)
    o = nou(21)
    q = quants(21)
    r, _ = entrada(21, o, "aquesta no és la contrasenya de ningú")
    z = f(o, "/api/entrada", {"correu": "ningu-del-tot@assaig.test", "contrasenya": "aquesta no és la contrasenya de ningú"})
    vol("contrasenya dolenta i compte que no hi és, la mateixa resposta", z, r)
    vol("401", 401, r[0])
    time.sleep(8)
    vol("amb una contrasenya dolenta no s'envia cap correu", q, quants(21))
    r1, a = entrada(21, o)
    vol("amb la bona, el segon factor és el correu", (200, "correu"), (r1[0], r1[1].get("segon")))
    c1 = codi(21, a)
    vol("un codi que no és", "401 credencials", er(segon(o, r1[1]["repte"], altre(c1))))
    vol("el bo", 200, segon(o, r1[1]["repte"], c1)[0])
    vol("el mateix, un altre cop: ja no val", "400 enllac", er(segon(nou(21), r1[1]["repte"], c1)))
    n = nou(21)
    r2, a = entrada(21, n)
    c2 = codi(21, a)
    r3, a = entrada(21, n)
    c3 = codi(21, a)
    if c2 != c3:
        vol("demanar-ne un de nou anul·la el d'abans", 401, segon(n, r3[1]["repte"], c2)[0])
    vol("i el nou val", 200, segon(n, r3[1]["repte"], c3)[0])
    print("== 21: els codis no s'intercanvien")
    a = ultim(adreca(21))
    vol("un codi per activar l'app", 200, f(n, "/api/codi", {})[0])
    c4 = codi(21, a)
    m = nou(21)
    r5, a = entrada(21, m)
    c5 = codi(21, a)
    vol("el d'activar l'app no serveix per entrar", 401, segon(m, r5[1]["repte"], c4)[0])
    vol("el d'entrar no serveix per activar l'app", 401, f(n, "/api/totp", {"contrasenya": PW + "21", "codi": c5})[0])
    r6, _ = entrada(21, m)
    vol("el sisè correu en una hora", "429 espera", er(r6))
    vol("i demanar-ne un altre per activar l'app, també", "429 espera", er(f(n, "/api/codi", {})))
    vol("però l'últim enviat encara val", 200, segon(m, r5[1]["repte"], c5)[0])
    print("== 21: contrasenya nova amb l'enllaç")
    a = ultim(adreca(21))
    vol("demanar-lo", 202, f(o, "/api/restabliment", {"correu": adreca(21)})[0])
    t = espera_correu(adreca(21), a, r"#contrasenya=[\w.~-]+").split("=", 1)[1]
    x = nou(21)
    vol("amb l'enllaç n'hi ha prou", 200, f(x, "/api/restabliment/fi", {"testimoni": t, "codi": "", "nova": PW + "21 nova"})[0])
    vol("no obre cap sessió", 401, f(x, "/api/estat")[0])
    vol("tanca les que hi havia", [401, 401, 401], [f(y, "/api/estat")[0] for y in (s, o, m)])
    vol("el mateix enllaç, un altre cop", "400 enllac", er(f(x, "/api/restabliment/fi", {"testimoni": t, "codi": "", "nova": PW + "21 altra"})))
    vol("la contrasenya d'abans ja no val", 401, entrada(21, x)[0][0])
    r7, a = entrada(21, x, PW + "21 nova")
    vol("amb la nova s'hi entra, i torna a haver-hi correus", (200, "correu"), (r7[0], r7[1].get("segon")))
    vol("i el codi obre la sessió", 200, segon(x, r7[1]["repte"], codi(21, a))[0])
    print("== 21: canviar la contrasenya des de Compte, sense codi")
    vol("amb una contrasenya dolenta", 401, f(x, "/api/contrasenya", {"actual": "aquesta no és la contrasenya", "codi": "", "nova": PW + "21 tres"})[0])
    a = ultim(adreca(21))
    vol("amb la bona", 200, f(x, "/api/contrasenya", {"actual": PW + "21 nova", "codi": "", "nova": PW + "21 tres"})[0])
    espera_correu(adreca(21), a, r"(?s).+")
    vol("tanca la sessió, i n'arriba un avís", 401, f(x, "/api/estat")[0])
    print("== 21: «he perdut el mòbil» en un compte sense app")
    a = ultim(adreca(21))
    vol("mateixa resposta que la d'un compte que no hi és", f(x, "/api/recuperacio", {"correu": "ningu-del-tot@assaig.test"}), f(x, "/api/recuperacio", {"correu": adreca(21)}))
    espera_correu(adreca(21), a, r"#contrasenya=[\w.~-]+")
    vol("i rep l'enllaç de contrasenya nova, sense 7 dies d'espera", True, True)


def compte22():
    print("== 22: activar l'app tanca les altres portes")
    s = alta(22)
    a = ultim(adreca(22))
    f(s, "/api/restabliment", {"correu": adreca(22)})
    vell = espera_correu(adreca(22), a, r"#contrasenya=[\w.~-]+").split("=", 1)[1]
    p = nou(22)
    rp, a = entrada(22, p)
    cp = codi(22, a)
    a = ultim(adreca(22))
    cal("codi", f(s, "/api/codi", {}))
    c = codi(22, a)
    vol("demanar l'app amb un codi que no és", 401, f(s, "/api/totp", {"contrasenya": PW + "22", "codi": altre(c)})[0])
    uri = cal("totp", f(s, "/api/totp", {"contrasenya": PW + "22", "codi": c}))["uri"]
    k = f(s, "/api/totp/confirma", {"codi": totp(uri)})
    recs = k[1].get("codis") or []
    vol("amb el primer codi de l'app, activada, i dona els 10 codis", (200, 10), (k[0], len(recs)))
    with open(f"{D}/totp-22", "w") as w:
        w.write(uri)
    vol("tanca la sessió", 401, f(s, "/api/estat")[0])
    vol("un codi de correu enviat abans ja no obre", "400 enllac", er(segon(p, rp[1]["repte"], cp)))
    vol("ni l'enllaç de contrasenya enviat abans", "400 enllac", er(f(p, "/api/restabliment/fi", {"testimoni": vell, "codi": "", "nova": PW + "22 robada"})))
    q = quants(22)
    o = nou(22)
    r, _ = entrada(22, o)
    vol("ara el segon factor és l'app", (200, "totp"), (r[0], r[1].get("segon")))
    time.sleep(8)
    vol("i no s'envia cap codi", q, quants(22))
    time.sleep(30)
    vol("amb l'app s'hi entra", 200, segon(o, r[1]["repte"], totp(uri))[0])
    e = f(o, "/api/estat")
    vol("/api/estat ho diu", "totp", e[1].get("Segon"))
    vol("no es pot demanar cap codi al correu", "409 estat", er(f(o, "/api/codi", {})))
    a = ultim(adreca(22))
    vol("restabliment, mateixa resposta", 202, f(o, "/api/restabliment", {"correu": adreca(22)})[0])
    t = espera_correu(adreca(22), a, r"#restabliment=[\w.~-]+").split("=", 1)[1]
    vol("l'enllaç sol no n'hi ha prou", 401, f(o, "/api/restabliment/fi", {"testimoni": t, "codi": "", "nova": PW + "22 robada"})[0])
    vol("la sessió continua oberta", 200, f(o, "/api/estat")[0])
    vol("esborrar el compte sense el codi de l'app", 401, f(o, "/api/esborrat", {"contrasenya": PW + "22", "codi": ""})[0])
    vol("canviar la contrasenya sense el codi de l'app", 401, f(o, "/api/contrasenya", {"actual": PW + "22", "codi": "", "nova": PW + "22 robada"})[0])
    vol("treure l'app sense cap codi", 401, f(o, "/api/totp/treu", {"contrasenya": PW + "22", "codi": ""})[0])
    vol("amb un codi de recuperació, sí", 200, f(o, "/api/totp/treu", {"contrasenya": PW + "22", "codi": recs[0]})[0])
    n = nou(22)
    r, a = entrada(22, n)
    vol("i torna a ser el correu", (200, "correu"), (r[0], r[1].get("segon")))
    vol("amb el codi del correu s'hi entra", 200, segon(n, r[1]["repte"], codi(22, a))[0])


def compte23():
    print("== 23: massa codis dolents")
    s = alta(23)
    o = nou(23)
    r = None
    fets = 0
    for _ in range(3):
        r, a = entrada(23, o)
        if r[0] != 200:
            break
        c = codi(23, a)
        res = [segon(o, r[1]["repte"], altre(c))[0] for _ in range(5)]
        fets += 5
        vol("cinc codis dolents", [401] * 5, res)
        vol("i després el bo ja no val", "400 enllac", er(segon(o, r[1]["repte"], c)))
    vol("deu en una hora bloquegen l'entrada", (10, "429 espera"), (fets, er(r)))
    vol("les sessions obertes no es tanquen", 200, f(s, "/api/estat")[0])
    a = ultim(adreca(23))
    f(o, "/api/restabliment", {"correu": adreca(23)})
    t = espera_correu(adreca(23), a, r"#contrasenya=[\w.~-]+").split("=", 1)[1]
    vol("bloquejat, l'enllaç de contrasenya nova val", 200, f(o, "/api/restabliment/fi", {"testimoni": t, "codi": "", "nova": PW + "23 nova"})[0])


def admin():
    print("== el compte d'administració")
    prova.u()
    _, o = obre("u")
    vol("continua amb l'app, sense fer res", "totp", f(o, "/api/estat")[1].get("Segon"))
    vol("i no pot demanar codis al correu", "409 estat", er(f(o, "/api/codi", {})))
    import re
    uri = re.search(r"otpauth://\S+", open(f"{D}/compte1").read())[0]
    time.sleep(31)
    vol("ni treure l'app, ni amb el codi bo", True, f(o, "/api/totp/treu", {"contrasenya": PW + "u", "codi": totp(uri)})[0] in (401, 409))
    vol("i continua amb l'app", "totp", f(o, "/api/estat")[1].get("Segon"))


def registre():
    print("== el registre del servidor")
    j = subprocess.run(["journalctl", "--no-pager", "-a", "-o", "cat", "-b"], capture_output=True, text=True).stdout
    # Un codi de 6 xifres pot sortir per casualitat dins d'un altre número: només val sencer.
    import re
    surten = [x for x in vistos if re.search(rf"(?<!\d){x}(?!\d)", j)]
    vol(f"cap dels {len(vistos)} codis enviats hi surt", [], surten)
    vol("i la cerca troba el que sí que hi és", True, "xen-id" in j)


def topall():
    """El topall de 60 codis per hora entre tots els comptes: 12 comptes a 5 cada un, i el 13è."""
    print("== 60 codis per hora, entre tots els comptes")
    if time.gmtime().tm_min > 25:  # és per hora de rellotge: que no en salti cap pel mig
        subprocess.run(["date", "-s", time.strftime("%Y-%m-%d %H:01:00", time.localtime(time.time() + 3600))], check=True, stdout=subprocess.DEVNULL)
    for n in range(30, 43):
        if n % 3 == 0:  # 3 altes per xarxa i dia, comptades en memòria
            subprocess.run(["systemctl", "restart", "xen-id"], check=True)
            time.sleep(4)
        o = nou(n)
        a = ultim(adreca(n))
        cal("alta", f(o, "/api/alta", {"correu": adreca(n), "avis": "2026-12-23", "l": "ca", "major": True}))
        cal("codi", f(o, "/api/alta/codi", {"codi": codi(n, a), "contrasenya": PW + str(n)}))
    alertes = lambda: len([x for x in glob.glob(f"{D}/bustia/*") if "@assaig.test" in x and not x.split("-", 1)[1].startswith("prova")])
    subprocess.run(["systemctl", "restart", "xen-id"], check=True)
    time.sleep(4)
    a0, enviats = alertes(), 0
    for n in range(30, 42):
        for _ in range(5):
            r, _a = entrada(n, nou(n))
            enviats += r[0] == 200
    vol("codis enviats", 60, enviats)
    o = nou(42)
    vol("el 61è, d'un compte que no n'havia demanat cap", "429 espera", er(entrada(42, o)[0]))
    vol("i un altre cop", "429 espera", er(entrada(42, o)[0]))
    vol("amb una contrasenya dolenta no es nota", "401 credencials", er(entrada(42, o, "aquesta no és la contrasenya")[0]))
    time.sleep(8)
    vol("un sol avís a l'operador", 1, alertes() - a0)
    vol("les altes no es tanquen", "obertes", f(nou(42), "/api/alta/estat", {})[1].get("altes"))
    prova.admin()
    vol("i qui entra amb l'app no en depèn", True, True)


def s35():
    """Cap compte no gasta més de 10 dels 60 codis en una hora de rellotge, encara que restableixi."""
    print("== S35: 3 comptes que restableixen la contrasenya per tornar a començar")
    # L'hora de rellotge no pot canviar pel mig: si ja és tard, a la següent.
    if time.gmtime().tm_min > 20:
        subprocess.run(["date", "-s", time.strftime("%Y-%m-%d %H:01:00", time.localtime(time.time() + 3600))], check=True, stdout=subprocess.DEVNULL)
    subprocess.run(["systemctl", "restart", "xen-id"], check=True)
    time.sleep(4)
    for n in range(24, 28):  # 3 altes per xarxa i dia, comptades en memòria
        if n == 27:
            subprocess.run(["systemctl", "restart", "xen-id"], check=True)
            time.sleep(4)
        alta(n)
    h = time.gmtime().tm_hour
    for n in (24, 25, 26):
        pw, enviats, per_volta = PW + str(n), 0, []
        for volta in range(3):
            o, fets = nou(n), 0
            for _ in range(6):
                r, a = entrada(n, o, pw)
                if r[0] != 200:
                    break
                codi(n, a)
                fets += 1
            per_volta.append((fets, er(r)))
            enviats += fets
            a = ultim(adreca(n))
            cal("restabliment", f(o, "/api/restabliment", {"correu": adreca(n)}))
            t = espera_correu(adreca(n), a, r"#contrasenya=[\w.~-]+").split("=", 1)[1]
            pw = PW + f"{n} volta {volta}"
            cal("fi", f(o, "/api/restabliment/fi", {"testimoni": t, "codi": "", "nova": pw}))
        print(f"  {n}: codis a cada volta, i com acaba: {per_volta}")
        vol(f"{n}: codis en una hora, restablint 2 cops", 10, enviats)
        vol(f"{n}: i el següent no surt", "429 espera", per_volta[-1][1])
    vol("tot ha passat dins la mateixa hora de rellotge", h, time.gmtime().tm_hour)
    o = nou(27)
    r, a = entrada(27, o)
    vol("una altra persona rep el seu codi", 200, r[0])
    vol("i hi entra", 200, segon(o, r[1]["repte"], codi(27, a))[0])
    subprocess.run(["date", "-s", time.strftime("%Y-%m-%d %H:01:00", time.localtime(time.time() + 3600))], check=True, stdout=subprocess.DEVNULL)
    o = nou(24)
    r, a = entrada(24, o, PW + "24 volta 2")
    vol("l'hora següent, el 24 torna a rebre codis", 200, r[0])
    vol("i hi entra", 200, segon(o, r[1]["repte"], codi(24, a))[0])


def caducat():
    """Un codi de fa 11 minuts. Va a part, perquè mou el rellotge."""
    print("== un codi caducat")
    o = nou(21)
    r, a = entrada(21, o, PW + "21 tres")
    if r[0] != 200:
        sys.exit(f"FALLA: {r}")
    c = codi(21, a)
    subprocess.run(["date", "-s", "+11 minutes"], check=True, stdout=subprocess.DEVNULL)
    vol("11 minuts després ja no val", "400 enllac", er(segon(o, r[1]["repte"], c)))


if __name__ == "__main__":
    if sys.argv[1] == "tot":
        for x in (compte21, compte22, compte23, admin, registre):
            x()
    else:
        globals()[sys.argv[1]]()
    sys.exit(mal)
