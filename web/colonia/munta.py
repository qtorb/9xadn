"""Munta la pàgina privada d'un sol fitxer: python3 web/colonia/munta.py sortida.html"""
import base64, pathlib, sys
d = pathlib.Path(__file__).parent
f = base64.b64encode((d.parent.parent / "docs/gtm/02_web/fonts/inter-tight.woff2").read_bytes()).decode()
face = '@font-face{font-family:"Inter Tight";src:url(data:font/woff2;base64,' + f + ') format("woff2");font-weight:100 900;font-display:swap}\n'
h = (d / "index.html").read_text()
for a, b in {
    '<link rel="stylesheet" href="colonia.css">': "<style>" + face + (d / "colonia.css").read_text() + "</style>",
    '<script src="font.js"></script>\n': "",
    '<script src="colonia.js"></script>': "<script>\n" + (d / "font-artifact.js").read_text() + (d / "colonia.js").read_text() + "</script>",
}.items():
    assert h.count(a) == 1, a
    h = h.replace(a, b)
pathlib.Path(sys.argv[1]).write_text(h)
