#!/usr/bin/env python3
"""9xADN · recorreguts de l'assaig de la beta (B9), a la màquina virtual i com a
root, per HTTPS i a través de Caddy. Adreces i contrasenyes SINTÈTIQUES.

  prova.py alta N        alta pública de provaN@assaig.test; desa la sessió
  prova.py u             el compte d'administració entra i veu el Xen #1
  prova.py entra N       el compte N entra amb contrasenya i TOTP; diu la plaça
  prova.py tancada       una alta amb les altes tancades: 503
  prova.py admin         el compte d'administració entra, i prou
  prova.py avui N        què respon l'app al compte N
  prova.py exporta N     baixa l'organisme; en diu el XenID
  prova.py esborra N     demana d'esborrar el compte (B6)
  prova.py atura N       atura l'esborrat amb l'enllaç del correu
  prova.py fora N        el compte N ja no pot entrar
  prova.py correus N     els assumptes dels correus que ha rebut
"""
import base64, glob, hashlib, hmac, http.cookiejar, json, os, re, ssl, struct, sys, time
import urllib.error, urllib.parse, urllib.request

HOST = "https://app.assaig.localhost"
D = os.environ.get("ASSAIG_D", "/opt/assaig")  # sessions, TOTP i bústia
PW = "una frase de pas ben llarga per al compte "


def obre(nom):
    j = http.cookiejar.LWPCookieJar(f"{D}/sessio-{nom}")
    try:
        j.load(ignore_discard=True)
    except FileNotFoundError:
        pass
    ctx = ssl._create_unverified_context()  # la CA interna de Caddy
    return j, urllib.request.build_opener(urllib.request.HTTPSHandler(context=ctx), urllib.request.HTTPCookieProcessor(j))


def fes(o, cami, cos=None):
    r = urllib.request.Request(HOST + cami, headers={"Origin": HOST, "Content-Type": "application/json"},
                               data=None if cos is None else json.dumps(cos).encode())
    try:
        with o.open(r, timeout=60) as x:
            return x.status, json.load(x)
    except urllib.error.HTTPError as e:
        b = e.read()
        try:
            return e.code, json.loads(b)
        except ValueError:
            return e.code, b[:80].decode(errors="replace")


def totp(uri, pas=0):
    s = urllib.parse.parse_qs(urllib.parse.urlparse(uri).query)["secret"][0]
    k = base64.b32decode(s + "=" * (-len(s) % 8))
    h = hmac.new(k, struct.pack(">Q", int(time.time()) // 30 + pas), hashlib.sha1).digest()
    i = h[-1] & 15
    return "%06d" % ((struct.unpack(">I", h[i:i + 4])[0] & 0x7FFFFFFF) % 10**6)


def cal(que, r, codi=200):
    if r[0] != codi:
        sys.exit(f"FALLA {que}: {r}")
    return r[1]


def alta(n):
    a = f"prova{n}@assaig.test"
    j, o = obre(n)
    print("  estat:", cal("estat", fes(o, "/api/alta/estat", {}))["altes"])
    cal("alta", fes(o, "/api/alta", {"correu": a, "avis": "2026-12-23", "l": "ca", "major": True}))
    for _ in range(60):
        f = sorted(glob.glob(f"{D}/bustia/*-{a}"))
        m = f and re.search(r"\r?\n\r?\n(\d{6}) ", open(f[-1], newline="").read())
        if m:
            break
        time.sleep(1)
    else:
        sys.exit("FALLA: no arriba el correu del codi")
    uri = cal("codi", fes(o, "/api/alta/codi", {"codi": m[1], "contrasenya": PW + n}))["totp"]
    with open(f"{D}/totp-{n}", "w") as f:
        f.write(uri)
    codis = cal("totp", fes(o, "/api/alta/totp", {"codi": totp(uri)}))["codis"]
    j.save(ignore_discard=True)
    print(f"  compte {n}: {len(codis)} codis; plaça {cal('sessio', fes(o, '/api/estat')).get('Placa')}")


def segon(nom, correu, pw, uri):
    j, o = obre(nom)
    for pas in (0, 1):
        r = cal("entrada", fes(o, "/api/entrada", {"correu": correu, "contrasenya": pw}))
        x = fes(o, "/api/entrada/segon", {"repte": r["repte"], "codi": totp(uri, pas)})
        if x[0] == 200:
            break
        if pas == 0:
            time.sleep(1)
    cal("segon", x)
    j.save(ignore_discard=True)
    return cal("sessio", fes(o, "/api/estat"))


def u():
    segon("u", "u@assaig.test", PW + "u", re.search(r"otpauth://\S+", open(f"{D}/compte1").read())[0])
    avui("u")


def admin():
    segon("u", "u@assaig.test", PW + "u", re.search(r"otpauth://\S+", open(f"{D}/compte1").read())[0])
    print("  el compte d'administració entra")


def entra(n):
    e = segon(n, f"prova{n}@assaig.test", PW + n, open(f"{D}/totp-{n}").read())
    print(f"  entra {n}: bé; plaça {e.get('Placa')}")


def tancada():
    _, o = obre("zero")
    print("  alta amb les altes tancades:", fes(o, "/api/alta", {"correu": "zero@assaig.test", "avis": "2026-12-23", "l": "ca", "major": True}))


def avui(n):
    _, o = obre(n)
    c, v = fes(o, "/api/xen/avui")
    print(f"  avui {n}: {c}", v if c != 200 else sorted(v)[:4])


def exporta(n):
    _, o = obre(n)
    c, v = fes(o, "/api/xen/exporta")
    if c != 200:
        print(f"  exporta {n}: {c} {v}")
        return
    ids = {json.loads(base64.b64decode(b)).get("XenID") for k, b in v["blocs"].items() if k == "trajectoria"}
    print(f"  exporta {n}: 200, {len(v['blocs'])} blocs, {ids}")


def esborra(n):
    segon(n, f"prova{n}@assaig.test", PW + n, open(f"{D}/totp-{n}").read())
    _, o = obre(n)
    uri = open(f"{D}/totp-{n}").read()
    for _ in range(4):  # un codi només val un cop
        r = fes(o, "/api/esborrat", {"contrasenya": PW + n, "codi": totp(uri, 1)})
        if r[0] != 401:
            break
        time.sleep(20)
    print(f"  esborra {n}: {r}")
    print(f"  la sessió d'abans: {fes(o, '/api/estat')[0]}")


def correus(n):
    import email, email.header
    for f in sorted(glob.glob(f"{D}/bustia/*-prova{n}@assaig.test")):
        m = email.message_from_file(open(f, newline=""))
        print("  correu:", email.header.make_header(email.header.decode_header(m["Subject"])))


def atura(n):
    import email
    for f in sorted(glob.glob(f"{D}/bustia/*-prova{n}@assaig.test"), reverse=True):
        m = re.search(r"#esborrat=([\w.~-]+)", email.message_from_file(open(f, newline="")).get_payload(decode=True).decode())
        if m:
            _, o = obre("ningu")
            print(f"  atura {n}: {fes(o, '/api/esborrat/atura', {'testimoni': m[1]})}; un altre cop: {fes(o, '/api/esborrat/atura', {'testimoni': m[1]})}")
            return
    sys.exit("FALLA: cap correu amb l'enllaç")


def fora(n):
    _, o = obre("ningu")
    print(f"  entra {n}: {fes(o, '/api/entrada', {'correu': f'prova{n}@assaig.test', 'contrasenya': PW + n})}")


globals()[sys.argv[1]](*sys.argv[2:])
