#!/usr/bin/env python3
"""9xADN · serveis falsos de l'assaig de la beta (B9). SINTÈTIC: només per a la
màquina virtual, que no té sortida a internet.

  falsos.py github IP CERT CLAU ESTAT   api.github.com fals, TLS al 443
  falsos.py smtp   IP CERT CLAU BÚSTIA  SMTP amb STARTTLS (TLS 1.2) al 587

ESTAT/privat fa que el token «vegi» un repo privat; ESTAT/gran, que cada
resposta pesi gairebé 8 MiB (S10); ESTAT/vius, que els tres repos tinguin feina
de debò: canvis d'aquesta setmana, execucions, issues i PR; ESTAT/hostil, que
els títols siguin hostils."""
import json, os, socketserver, ssl, sys, threading, time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

mode, ip, cert, key, base = sys.argv[1:6]
ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
ctx.load_cert_chain(cert, key)
# Una entrada que val com a commit, issue o execució: el cicle hi troba què
# seguir i arriba al màxim de respostes.
def element(n):
    d = "2026-12-%02dT10:00:00Z" % (n % 20 + 1)
    return {"id": n, "number": n, "sha": "%040x" % n, "state": "open", "status": "completed", "conclusion": "failure",
            "title": f"element {n}", "body": "", "name": f"feina {n}", "head_sha": "%040x" % n, "head_branch": "main",
            "created_at": d, "updated_at": d, "comments": 5, "user": {"login": f"algu{n % 7}"}, "labels": [], "event": "push", "run_number": n,
            "html_url": f"https://github.com/exemple/un/issues/{n}", "author": {"login": f"algu{n % 7}"},
            "commit": {"message": f"canvi {n}", "author": {"name": "a", "date": d}, "committer": {"name": "a", "date": d}}}


PUBLICS = {"exemple/un", "exemple/dos", "exemple/tres"}


def dia(fa):
    return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(time.time() - fa * 86400))


# Per repo: execucions de main (bé o no, la més nova primer), issues i PR oberts.
VIUS = {
    "exemple/un": ("servidor", [False, False, False, True], [(12, "La prova de src/servidor.py falla des de dilluns", 2)], [(14, "Puja la versió del client", 5)]),
    "exemple/dos": ("web", [True, True], [(7, "El formulari de web/index.html no desa l'adreça", 3), (8, "Falta documentar la instal·lació", 6)], []),
    "exemple/tres": ("dades", [True, False, True], [], [(31, "Canvia el format de dades/esquema.json", 6), (32, "Arregla la lectura de dates", 1)]),
}
HOSTIL = '=HYPERLINK("https://exemple.test";"x"), \'y\'\n+1 (a) ) \\ <img src=x onerror=alert(1)> · '
FITXERS = {"servidor": ["src/servidor.py", "proves/servidor_test.py"], "web": ["web/index.html", "web/estil.css"], "dades": ["dades/esquema.json", "dades/llegeix.py"]}


def viu(repo, seg):
    """El cos d'una ruta d'un repo amb feina, o None si no hi és."""
    qui, execs, issues, prs = VIUS[repo]
    k = sorted(VIUS).index(repo) + 1
    sha = lambda i: "%040x" % (0xA0000 * k + i)
    commit = lambda i: {"sha": sha(i), "commit": {"message": f"Canvi {i}", "committer": {"name": "algu", "date": dia(i)}, "author": {"name": "algu", "date": dia(i)}}}
    exec_ = lambda i: {"id": 9000 * k + i, "name": (HOSTIL if os.path.exists(base + "/hostil") else "") + "proves", "head_branch": "main", "head_sha": sha(min(i, 2)), "status": "completed", "workflow_id": 70 + k,
                       "conclusion": "success" if execs[i] else "failure", "created_at": dia(i), "updated_at": dia(i), "event": "push", "run_number": 50 - i}
    if os.path.exists(base + "/hostil"):  # títols fets per trencar un CSV, un PDF o una pantalla
        issues, prs = ([(n, HOSTIL + t, d) for n, t, d in x] for x in (issues, prs))
    issue = lambda n, t, d: {"id": n, "number": n, "title": t, "body": "", "state": "open", "comments": 0, "created_at": dia(d), "updated_at": dia(d), "user": {"login": "algu"}, "labels": []}
    if not seg:
        return {"full_name": repo, "private": False, "default_branch": "main", "pushed_at": dia(0), "open_issues_count": len(issues) + len(prs)}
    if seg == ["commits"]:
        return [commit(i) for i in range(3)]
    if seg[0] == "commits" and len(seg) == 2:
        for i in range(3):
            if seg[1] == sha(i):
                return {**commit(i), "files": [{"filename": f, "patch": "@@"} for f in FITXERS[qui][: i + 1]]}
    if seg == ["actions", "runs"]:
        return {"total_count": len(execs), "workflow_runs": [exec_(i) for i in range(len(execs))]}
    if seg[:2] == ["actions", "runs"] and len(seg) == 3 and seg[2].isdigit() and 0 <= int(seg[2]) - 9000 * k < len(execs):
        return exec_(int(seg[2]) - 9000 * k)
    if seg == ["issues"]:
        return [issue(*x) for x in issues] + [{**issue(*x), "pull_request": {}} for x in prs]
    if seg == ["pulls"]:
        return [{**issue(*x), "draft": False} for x in prs]
    if len(seg) == 2 and seg[0] in ("issues", "pulls"):
        for x in issues + prs:
            if seg[1] == str(x[0]):
                return issue(*x)
    if len(seg) == 3 and seg[0] == "pulls" and seg[2] == "files":
        return [{"filename": FITXERS[qui][0], "patch": "@@"}]
    if len(seg) == 3 and seg[2] in ("comments", "check-runs"):
        return [] if seg[2] == "comments" else {"total_count": 0, "check_runs": []}
    return None


class GitHub(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def do_GET(self):
        path = self.path.split("?")[0]
        seg = path.strip("/").split("/")
        priv = os.path.exists(base + "/privat")
        gran = os.path.exists(base + "/gran")
        codi, cos = 404, {"message": "Not Found"}
        if path == "/rate_limit":
            codi, cos = 200, {"resources": {}}
        elif seg[0] == "politica-de-prova":
            codi, cos = 200, {"politica": seg[-1]}
        elif path == "/user/repos":
            codi, cos = 200, ([{"full_name": "albert/privat", "private": True}] if priv else [])
        elif path == "/repos/albert/privat" and priv:
            codi, cos = 200, {"full_name": "albert/privat", "private": True}
        elif os.path.exists(base + "/vius") and seg[0] == "repos" and "/".join(seg[1:3]) in VIUS and (v := viu("/".join(seg[1:3]), seg[3:])) is not None:
            codi, cos = 200, v
        elif seg[0] == "repos" and "/".join(seg[1:3]) in PUBLICS and not os.path.exists(base + "/vius"):
            codi = 200
            cos = [] if len(seg) > 3 else {"full_name": "/".join(seg[1:3]), "private": False, "default_branch": "main", "pushed_at": "2026-12-20T10:00:00Z"}
            if gran and len(seg) > 3:
                ultim = seg[-1]
                if ultim == "runs":
                    cos = {"total_count": 100, "workflow_runs": [element(n) for n in range(1, 101)]}
                elif ultim == "check-runs":
                    cos = {"total_count": 100, "check_runs": [element(n) for n in range(1, 101)]}
                elif ultim == "jobs":
                    cos = {"total_count": 100, "jobs": [element(n) for n in range(1, 101)]}
                elif ultim.isdigit():
                    cos = element(int(ultim))
                elif len(ultim) == 40:
                    cos = element(int(ultim, 16))
                else:
                    cos = [element(n) for n in range(1, 101)]
        b = json.dumps(cos).encode()
        if gran and seg[0] == "repos" and codi == 200:
            b += b" " * ((8 << 20) - 1024 - len(b))
        self.send_response(codi)
        self.send_header("Content-Type", "application/json")
        if os.path.exists(base + "/classic"):
            self.send_header("X-OAuth-Scopes", "repo, read:org")
        self.send_header("Content-Length", str(len(b)))
        self.send_header("ETag", '"%x"' % (hash(self.path) & 0xFFFFFFFF))
        if gran and codi == 200 and len(seg) > 3:
            self.send_header("Link", '<https://api.github.com/x?page=2>; rel="next"')
        self.end_headers()
        self.wfile.write(b)
        auth = "amb token" if self.headers.get("Authorization") else "sense token"
        with open(base + "/peticions", "a") as f:
            f.write(f"{time.time():.0f} {codi} {self.path} {auth}\n")

    def log_message(self, *a):
        pass


class SMTP(socketserver.StreamRequestHandler):
    def handle(self):
        c, f = self.request, self.rfile
        diu = lambda s: c.sendall((s + "\r\n").encode())
        diu("220 fals")
        a, dades = "", []
        while True:
            l = f.readline().decode(errors="replace").strip()
            if not l:
                return
            v = l.split(" ")[0].upper()
            if v == "EHLO":
                tls = isinstance(c, ssl.SSLSocket)
                diu("250-fals\r\n250 " + ("AUTH PLAIN" if tls else "STARTTLS"))
            elif v == "STARTTLS":
                diu("220 ara")
                c = ctx.wrap_socket(c, server_side=True)
                f = c.makefile("rb")
            elif v == "AUTH":
                diu("235 bé")
            elif v == "RCPT":
                a = l.split("<")[1].split(">")[0]
                diu("250 bé")
            elif v == "DATA":
                diu("354 va")
                dades = []
                while (d := f.readline().decode(errors="replace")) not in (".\r\n", ""):
                    dades.append(d)
                with open(f"{base}/{time.time_ns()}-{a}", "w") as o:
                    o.write("".join(dades))
                diu("250 bé")
            elif v == "QUIT":
                diu("221 adéu")
                return
            else:
                diu("250 bé")


if mode == "github":
    ctx.set_alpn_protocols(["http/1.1"])
    s = ThreadingHTTPServer((ip, 443), GitHub)
    s.socket = ctx.wrap_socket(s.socket, server_side=True, do_handshake_on_connect=False)
else:
    ctx.minimum_version = ctx.maximum_version = ssl.TLSVersion.TLSv1_2  # com OVHcloud (PR 202)
    socketserver.ThreadingTCPServer.allow_reuse_address = True
    s = socketserver.ThreadingTCPServer((ip, 587), SMTP)
s.serve_forever()
