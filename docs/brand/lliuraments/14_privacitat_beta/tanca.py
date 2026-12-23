"""Treu les marques dels textos de la beta quan una dada queda confirmada. No canvia cap data ni cap text.

  python3 tanca.py dates    l'Albert ha confirmat el 28/2, el 14/2, el 14/3 i el 30/3 (MARCA47)
  python3 tanca.py copia    se sap quina còpia automàtica d'OVHcloud té el servidor, i el text hi quadra

Si alguna data és una altra, primer s'edita als textos i als correus_final.md. L'app té la seva còpia de l'avís a
web/xen/beta.js: allà també s'han de treure les marques «m».
"""
import os, re, sys

AQUI = os.path.dirname(os.path.abspath(__file__))
POL = ("politica_beta.md", "politica_beta_es.md", "beta_policy_en.md")
AVIS = ("avis.html", "avis_es.html", "avis_en.html")

def canvia(f, patro, nou):
    p = os.path.join(AQUI, f); t = open(p).read()
    # Només el cos: la capçalera de la política (abans de ---) parla de les marques.
    cap, sep, cos = t.partition("\n---\n") if f.endswith(".md") else ("", "", t)
    cos, n = re.subn(patro, nou, cos)
    open(p, "w").write(cap + sep + cos); print(f, n)

que = sys.argv[1] if len(sys.argv) == 2 else ""
if que == "dates":
    for f in POL: canvia(f, r" \*\*\[B1\]\*\*", "")
    for f in AVIS: canvia(f, r"</?mark>", "")
elif que == "copia":
    for f in POL: canvia(f, r" \*\*\[B6\]\*\*", "")
else: sys.exit(__doc__)
queden = sum(len(re.findall(r"\[B\d\]", open(os.path.join(AQUI, f)).read().partition("\n---\n")[2])) for f in POL)
print("Marques que queden a la política:", queden)
