#!/usr/bin/env python3
"""9xADN · un compte nou acaba amb un Avui que no és buit (PR 235). Com a root, a
la màquina virtual, amb les altes obertes i ESTAT/vius:  dia1.py primer | endema
«endema» mou el rellotge un dia. SINTÈTIC."""
import json, os, pathlib, re, subprocess, sys, time
import prova
from curta import f, vol
import curta

N = "60"
REPOS = ["exemple/un", "exemple/dos", "exemple/tres"]
V = pathlib.Path("/var/lib/xens")


def avui():
    c, v = f(prova.obre(N)[1], "/api/xen/avui")
    return v if c == 200 else sys.exit(f"FALLA avui: {c} {v}")


def cua(u):
    return subprocess.run(["journalctl", "-u", u, "-o", "cat", "--no-pager", "-b"], capture_output=True, text=True).stdout


def fitxes(v):
    return [x for x in v.get("fitxes") or [] if x.get("data")]


def primer():
    print("== el primer dia, amb tres repositoris")
    prova.alta(N)
    _, o = prova.obre(N)
    b = f(o, "/api/estat")[1]["Placa"]
    vol("demana el naixement", 200, f(o, "/api/xen/neix", {"repos": REPOS})[0])
    for _ in range(90):
        e = f(o, "/api/xen/naixement")[1]
        if e.get("estat") != "preparant":
            break
        time.sleep(2)
    vol("naixement", "a_punt", e.get("estat"))
    for _ in range(60):
        v = avui()
        if v.get("mode"):
            break
        time.sleep(2)
    t = cua(f"xen-neix@{b}.service")
    m = re.search(r"cicle 1: (\d+) peticions.*", t)
    vol("un organisme amb 3 fonts", True, "organisme creat amb 3 fonts" in t)
    vol("com a molt 30 peticions: " + (m[0] if m else "cap línia"), True, bool(m) and int(m[1]) <= 30)
    vol("mode", "llista", v.get("mode"))
    vol("mirats", 3, v.get("mirats"))
    vol("fitxes amb data", 3, len(fitxes(v)))
    vol("trets", 9, len(v.get("trets") or []))
    print("  Avui:", json.dumps(v, ensure_ascii=False)[:1500])
    json.dump(v, open("/run/dia1.json", "w"))


def endema():
    print("== l'endemà")
    _, o = prova.obre(N)
    b = f(o, "/api/estat")[1]["Placa"]
    abans = json.load(open("/run/dia1.json"))
    subprocess.run("systemctl stop 'xen@*.timer'; date -s '+1 day' >/dev/null", shell=True, check=True)
    v = avui()
    vol("abans del cicle, els projectes hi són", 3, len(fitxes(v)))
    print("  Avui, abans del cicle:", json.dumps(v, ensure_ascii=False)[:900])
    subprocess.run(["systemctl", "start", f"xen@{b}.service"])
    vol("el cicle", "success", subprocess.run(["systemctl", "show", "-P", "Result", f"xen@{b}.service"], capture_output=True, text=True).stdout.strip())
    v = avui()
    vol("mode", "agenda", v.get("mode"))
    vol("mirats", 1, v.get("mirats"))
    vol("fitxes", 3, len(fitxes(v)))
    vol("la troballa d'ahir, si n'hi havia, hi és", True, len(json.dumps(v)) > 200 and (abans["estat"] != "troballes" or v["estat"] == "troballes"))
    print("  Avui, després del cicle:", json.dumps(v, ensure_ascii=False)[:1200])


def xen1():
    prova.u()
    c, v = f(prova.obre("u")[1], "/api/xen/avui")
    vol("el Xen #1 no porta fitxes", (200, False), (c, "fitxes" in v))


globals()[sys.argv[1]]()
sys.exit(curta.mal)
