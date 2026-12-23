"""Fa ca.html, es.html, en.html i textos.md a partir de textos.py.  Ús: python3 genera.py"""
import html, pathlib
from textos import T, SLUG, ALTA, APP
D = pathlib.Path(__file__).parent
E = html.escape
MONO = '<span class="m" aria-hidden="true">9<i>x</i></span>'
ARROW = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6"/></svg>'
BASE = "https://9xadn.com"

def frases(s): return " ".join(f"<span>{E(x)}</span>" for x in s.replace(". ", ".|").split("|"))

def page(l):
    t = T[l]; u = [f"{BASE}/{l}/{s}/" for s in SLUG[l]]
    langs = "".join(f'<a class="l" href="{x}.html" hreflang="{x}" lang="{x}" aria-label="{T[x]["name"]}"{" aria-current=\"page\"" if x == l else ""}>{x.upper()}</a>' for x in T)
    li = lambda xs: "".join(f"<li><h3>{E(a)}</h3><p>{E(b)}</p></li>" for a, b in xs)
    return f'''<!doctype html>
<html lang="{l}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{E(t["title"])}</title><meta name="description" content="{E(t["desc"])}"><meta name="robots" content="noindex">
<link rel="stylesheet" href="portada.css"></head><body>
<a class="skip" href="#c">{E(t["skip"])}</a>
<div id="pag">
<header class="top"><div class="w"><a class="brand" href="{l}.html" aria-label="9xADN">{MONO}<span>9xADN</span></a>
<nav aria-label="{E(t["langs"])}">{langs}</nav><a class="l in" href="{APP}">{E(t["enter"])}</a></div></header>
<div class="band hero" id="c"><div class="w"><h1>{E(t["h1"])}</h1><p class="lead">{frases(t["lead"])}</p></div></div>
<div class="act"><div class="w"><a class="go" href="{ALTA}?l={l}">{E(t["go"])} {ARROW}</a></div></div>
<div class="band under"><div class="w"><p>{E(t["under"])}</p></div></div>
<main>
<section class="band how"><div class="w g2"><div><h2>{E(t["how_h"])}</h2><ol class="steps">{li(t["steps"])}</ol></div>
<figure class="card" style="margin:0"><div class="k"><span>{E(t["ex_who"])}</span><span class="tag">{E(t["ex_k"])}</span></div>
<h3>{E(t["ex_t"])}</h3><p>{E(t["ex_why"])}</p><p class="s">{E(t["ex_src"])}</p><p class="n">{E(t["ex_no"])}</p></figure></div></section>
<section class="band th"><div class="w g2"><div><h2>{E(t["th_h"])}</h2><p class="cat">{E(t["cat"])}</p><p class="proof">{E(t["proof"])}</p><a href="{u[1]}">{E(t["proof_a"])}</a></div>
<div><div class="org"><b>{E(t["org"])}</b><ul>{"".join(f"<li>{E(p)}</li>" for p in t["parts"])}</ul></div>
<div class="slot"><b>{E(t["model"])}</b><span>{E(t["model_s"])}</span></div></div></div></section>
<section class="band fog"><div class="w"><h2>{E(t["bf_h"])}</h2><ul class="bf">{li(t["bf"])}</ul><a href="{u[3]}">{E(t["priv"])}</a></div></section>
</main>
<footer class="band foot"><div class="w">{MONO}<ul>{"".join(f'<li><a href="{a}">{E(n)}</a></li>' for a, n in zip(u, t["nav"]))}<li><a href="mailto:hola@9xadn.com">hola@9xadn.com</a></li></ul>
<p>{E(t["foot"])}<a href="https://www.qtorb.com/" rel="author">Albert Garcia Pujadas</a></p></div></footer>
</div></body></html>
'''

def flat(v):
    if isinstance(v, str): return [v]
    return [y for x in v for y in flat(x)]

NOM = dict(title="Títol de la pestanya", desc="Descripció (cercadors)", h1="Títol", lead="A sota", go="Botó", under="Sota el botó", full="Sota el botó, quan s'omple (es canvia a mà)", enter="Qui ja té compte", how_h="Com va", steps="Passos",
  ex_k="Targeta: etiqueta", ex_who="Targeta: capçalera", ex_t="Targeta: títol", ex_why="Targeta: per què", ex_src="Targeta: font", ex_no="Targeta: res nou", th_h="Tesi", cat="Tesi: a sota", org="Dibuix", parts="Dibuix: peces",
  model="Dibuix: model", model_s="Dibuix: estat del model", proof="Prova [C4]", proof_a="Enllaç de la prova", bf_h="Avís", bf="Avís: punts", priv="Enllaç a la política", foot="Peu", nav="Peu: enllaços")
def md():
    r = ["# Textos de la portada de la beta", "", "Generat amb `genera.py` des de [textos.py](textos.py): no l'editis a mà. El castellà i l'anglès els ha escrit Claude i no els ha revisat cap altra persona.", "", "| On | Català | Castellà | Anglès |", "|---|---|---|---|"]
    for k, n in NOM.items():
        for i, row in enumerate(zip(*(flat(T[l][k]) for l in T))):
            r.append(f"| {n if not i else ''} | " + " | ".join(row) + " |")
    return "\n".join(r) + "\n"

assert all(T[l].keys() == T["ca"].keys() and len(flat(list(T[l].values()))) == len(flat(list(T["ca"].values()))) for l in T)
assert not any("xen" in s.lower() for l in T for s in flat(list(T[l].values()))), "MARCA45"
for l in T: (D / f"{l}.html").write_text(page(l), encoding="utf-8")
(D / "textos.md").write_text(md(), encoding="utf-8")
