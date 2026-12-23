#!/usr/bin/env python3
"""Sonda de la prova 1: una explicació per proveïdor, amb una troballa inventada.

  python3 sonda-model.py SOCKET

Escriu «bo» o el codi d'error, el model que diu la resposta i els mil·lisegons.
No envia res de cap Xen ni ensenya cap clau. El text sí que surt, per poder-lo llegir.
"""
import json, socket, sys, time

e = {"detector": "ci_vermell/1", "tipus": "CI", "node": "gh:sintetic/alfa/run/2080792",
     "camps": {"last_run": "gh:sintetic/alfa/run/2080793", "since_day": "20805", "workflow": "7"}}
s = socket.socket(socket.AF_UNIX)
s.settimeout(25)
t = time.time()
s.connect(sys.argv[1])
s.sendall(json.dumps({"evidencia": e}).encode() + b"\n")
b = b""
while True:
    x = s.recv(65536)
    if not x:
        break
    b += x
r = json.loads(b)
ms = int((time.time() - t) * 1000)
if r.get("text"):
    print(f"bo · model {r.get('model')} · {ms} ms · {len(r['text'])} caràcters\n{r['text']}")
else:
    print(f"error {r.get('error')} · {ms} ms")
    sys.exit(1)
