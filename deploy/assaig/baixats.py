#!/usr/bin/env python3
"""9xADN · mira el CSV baixat i el PDF imprès des de la pantalla, amb els títols hostils de
falsos.py. Va fora de la màquina: baixats.py FITXER.csv FITXER.pdf. SINTÈTIC."""
import csv, io, re, subprocess, sys

mal = 0


def vol(que, be, h=""):
    global mal
    mal |= not be
    print(f"  {'bé' if be else 'MAL'}: {que}{f' ({h})' if h != '' else ''}")


cru = open(sys.argv[1], "rb").read()
t = cru.decode("utf-8-sig")
print("  CSV, sencer:\n" + "\n".join("    " + x for x in t.splitlines()))
sep = csv.Sniffer().sniff(t.splitlines()[0], ",;\t").delimiter
files = list(csv.reader(io.StringIO(t, newline=""), delimiter=sep, strict=True))
vol("totes les files tenen les mateixes columnes", len({len(f) for f in files}) == 1, f"{len(files)} files, columnes {sorted({len(f) for f in files})}, separador {sep!r}")
cel = [c for f in files for c in f if "HYPERLINK" in c]
vol("el títol hostil hi és", bool(cel), len(cel))
vol("sencer dins d'una sola cel·la: cometes, parèntesis i barra", bool(cel) and all('"https://exemple.test";"x"' in c and "\\" in c and "(a) )" in c for c in cel), repr(cel[:1]))
perill = [c for f in files for c in f if c[:1] in "=+-@\t\r" and c and not re.fullmatch(r"-?\d+([.,]\d+)?", c)]
vol("cap cel·la no comença com una fórmula", not perill, repr(perill[:3]))

import pypdf
from pypdf.generic import IndirectObject
b = open(sys.argv[2], "rb").read()
vol("és un PDF", b.startswith(b"%PDF-") and b"%%EOF" in b[-64:], f"{len(b)} bytes")
r = pypdf.PdfReader(sys.argv[2], strict=True)
text = "\n".join(p.extract_text() for p in r.pages)
vol("un lector estricte l'obre", len(r.pages) > 0, f"{len(r.pages)} pàgines")
o = subprocess.run(["pdftotext", "-layout", sys.argv[2], "-"], capture_output=True, text=True)
vol("pdftotext l'obre sense cap avís", o.returncode == 0 and not o.stderr.strip(), o.stderr.strip()[:200])
print("  PDF, el text:\n" + "\n".join("    " + x for x in o.stdout.splitlines() if x.strip()))
pla = re.sub(r"\s+", "", o.stdout)
vol("el títol hostil hi surt com a text", "HYPERLINK" in pla and "exemple.test" in pla and "\\" in pla)
accions = [k for k in (b"/JavaScript", b"/JS", b"/Launch", b"/OpenAction", b"/AA", b"/EmbeddedFile") if re.search(re.escape(k) + rb"\b", b)]
vol("no porta cap acció ni cap guió", not accions, accions)
urls = [str(a.get_object().get("/A", {}).get("/URI", "")) for p in r.pages for a in (p.get("/Annots") or [])]
fora = [u for u in urls if u and not u.startswith("https://github.com/")]
vol("els enllaços del PDF només van a GitHub", not fora, fora[:3] or len(urls))
sys.exit(mal)
