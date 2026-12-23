"""Munta la pàgina d'un sol fitxer: python3 web/colonia/munta.py sortida.html"""
import base64, pathlib, sys
d = pathlib.Path(__file__).parent
f = base64.b64encode((d.parent.parent / "docs/gtm/02_web/fonts/inter-tight.woff2").read_bytes()).decode()
h = (d / "index.src.html").read_text()
h = h.replace("/*FONT*/", '@font-face{font-family:"Inter Tight";src:url(data:font/woff2;base64,' + f + ') format("woff2");font-weight:100 900;font-display:swap}')
h = h.replace("/*JS*/", (d / "font.js").read_text() + (d / "colonia.js").read_text())
pathlib.Path(sys.argv[1]).write_text(h)
