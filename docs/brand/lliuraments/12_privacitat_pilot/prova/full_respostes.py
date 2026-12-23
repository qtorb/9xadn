"""Genera full_respostes.html: cinc fulls (P1-P5) i un resum. Ús: python3 full_respostes.py"""
from pathlib import Path

CSS = """
@page{size:A4;margin:0}
*{box-sizing:border-box}
body{margin:0;background:#eef0f2;color:#0b0b0b;font:9.5pt/1.3 "Inter Tight",Inter,system-ui,sans-serif}
section{width:210mm;height:297mm;margin:0 auto 6mm;padding:11mm 13mm;background:#fff;break-after:page;display:flex;flex-direction:column}
section:last-child{break-after:auto}
@media print{body{background:#fff}section{margin:0}}
h1{font-size:17pt;line-height:1.1;letter-spacing:-.02em;margin:0}
h2{font-size:10.5pt;margin:0}
p{margin:0}
header{display:flex;justify-content:space-between;align-items:flex-end;border-bottom:1.5pt solid #0b0b0b;padding-bottom:2.5mm}
.code{font-size:22pt;font-weight:700;line-height:1}
.meta{display:flex;gap:6mm;padding:3mm 0}
.meta span{flex:1;border-bottom:.6pt solid #7d8088;padding-bottom:1mm}
.q{flex:1;border-top:.6pt solid #7d8088;padding:2mm 0 1.5mm;display:flex;flex-direction:column}
.q.k{flex:1.35}
.top{display:flex;justify-content:space-between;gap:6mm;align-items:baseline}
.sc{white-space:nowrap;font-weight:700}
.b{display:inline-block;width:3.6mm;height:3.6mm;border:.9pt solid #0b0b0b;border-radius:.8mm;vertical-align:-.6mm;margin:0 1mm 0 3mm}
.b:first-child{margin-left:0}
.w{flex:1}
.h{color:#5d6168;font-size:8.5pt}
.foot{border-top:1.5pt solid #0b0b0b;padding-top:2mm;color:#5d6168;font-size:8.5pt}
table{width:100%;border-collapse:collapse;margin:2mm 0 5mm}
th,td{border:.6pt solid #7d8088;padding:2mm;text-align:left;vertical-align:top}
th{background:#eef0f2}
td.n{height:10.5mm;width:15mm}
.line{border-bottom:.6pt solid #7d8088;height:8.5mm}
"""
B = '<span class="b"></span>'
B0 = '<span class="b" style="margin-left:0"></span>'
SCORE = f'<span class="sc">{B}2{B}1{B}0{B}Error greu</span>'


def q(titol, dreta="", pista="", clau=False):
    return (f'<div class="q{" k" if clau else ""}"><div class="top"><h2>{titol}</h2>{dreta}</div>'
            f'<p class="h">{pista}</p><div class="w"></div></div>')


def persona(n):
    return f"""<section>
<header><h1>Full de respostes · Avís del provador</h1><div class="code">P{n}</div></header>
<div class="meta"><span>Data:</span><span>Versió de l'avís:</span><span>Condueix:</span><span>Temps de lectura:</span></div>
{q("Botó que tocaria, i per què", f'<span class="sc">{B}Continua{B}Ara no</span>', f"Ha arribat al final de la pantalla? {B}Sí{B}No")}
{q("0 · Què deia la pantalla, amb les seves paraules")}
{q("1 · On seria el teu organisme? On es guardaria el que va apuntant?", SCORE, "Escriu-ho literal. Si torna a mirar la pantalla, apunta també la segona resposta.", True)}
{q("2 · Qui ho podria arribar a llegir?", SCORE, "", True)}
{q("3 · Et vols endur el teu organisme. Què fas?", SCORE, "", True)}
{q("2b · En quin cas ho obriria una persona de 9xADN? Com ho sabries?", "", f"Ha dit: {B}si jo ho demano{B}per una avaria{B}m'avisarien")}
{q("3b · Ja te l'has endut. Què en queda, a 9xADN?", "", f"Ha dit: {B}queda una còpia al servidor{B}no hi queda res (error greu de la 3)")}
{q("4 · Què passa quan s'acaba el pilot?", "", f"Ha dit: {B}m'avisen{B}me'l puc baixar{B}l'esborren")}
{q("5 · Què entén per «el teu organisme»?")}
{q("Què l'ha sorprès, què li faria dir que no i què no hi connectaria")}
{q("On t'ha calgut ajudar, i paraules que no ha entès")}
<p class="foot"><b>2</b> correcta sense mirar la pantalla · <b>1</b> correcta després de tornar-la a mirar sola · <b>0</b> no ho troba o s'equivoca. Cap nom en aquest full. Es destrueix quan el resum estigui fet.</p>
</section>"""


def resum():
    cap = "".join(f"<th>P{i}</th>" for i in range(1, 6))
    buit = '<td class="n"></td>' * 5
    claus = ["1 · On viu", "2 · Qui el pot llegir", "3 · Com te l'emportes"]
    f1 = "".join(f"<tr><td><b>{c}</b></td>{buit}<td>{B0}Passa<br>{B0}Es retoca<br>{B0}Es refà</td></tr>" for c in claus)
    altres = ["2b · Quan l'obriria una persona", "2b · M'avisarien", "3b · Queda una còpia al servidor", "4 · L'esborren quan s'acaba"]
    f2 = "".join(f'<tr><td>{c}</td>{buit}<td class="n"></td></tr>' for c in altres)
    linies = '<div class="line"></div>'
    return f"""<section>
<header><h1>Resum de les cinc sessions</h1><div class="code">P1–P5</div></header>
<div class="meta"><span>Data:</span><span>Versió de l'avís:</span></div>
<h2>Les tres preguntes que decideixen</h2>
<p class="h">Posa-hi 2, 1 o 0, i una E si hi ha hagut error greu (per exemple, «1 E»).</p>
<table><tr><th>Pregunta</th>{cap}<th>Resultat</th></tr>{f1}</table>
<table><tr><th>Resultat</th><th>Quan</th><th>Què es fa</th></tr>
<tr><td><b>Passa</b></td><td>1 i 2: quatre persones o més amb un 2, cap 0 i cap error greu.<br>3: cap 0 i cap error greu.</td><td>El text es queda com està.</td></tr>
<tr><td><b>Es retoca</b></td><td>No passa, però cap error greu es repeteix.</td><td>Es canvia el paràgraf i es prova amb dues persones noves.</td></tr>
<tr><td><b>Es refà</b></td><td>Dues persones o més fan el mateix error greu.</td><td>Es reescriu l'avís i es prova amb cinc persones noves abans del primer provador.</td></tr></table>
<h2>Les altres preguntes</h2>
<p class="h">Marca qui ho ha dit. No decideixen si l'avís passa.</p>
<table><tr><th>Què ha dit</th>{cap}<th>Total</th></tr>{f2}</table>
<h2>Paraules o frases que han fallat</h2>{linies*2}
<h2 style="margin-top:4mm">Què es canvia a l'avís</h2>{linies*2}
<div class="w"></div>
<p class="foot">Cinc persones serveixen per trobar problemes, no per calcular percentatges.</p>
</section>"""


html = f"""<!doctype html>
<html lang="ca"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>9xADN · Full de respostes · Avís del provador</title><style>{CSS}</style></head><body>
{"".join(persona(i) for i in range(1, 6))}
{resum()}
</body></html>
"""
Path(__file__).with_name("full_respostes.html").write_text(html, encoding="utf-8")
