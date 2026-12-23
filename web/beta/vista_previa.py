"""Fa vista-previa.html: la beta en un sol fitxer, per ensenyar-la abans de publicar."""
import base64, pathlib, re, sys

out = pathlib.Path(sys.argv[1])
site, b = out / "site", out / "site/beta"
b64 = lambda p: base64.b64encode(p.read_bytes()).decode()
css = (site / "estil.css").read_text().replace("/fonts/inter-tight.woff2", "data:font/woff2;base64," + b64(site / "fonts/inter-tight.woff2"))
css += (b / "beta.css").read_text()
h = (b / "index.html").read_text()
csp = ("default-src 'none'; script-src 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'unsafe-inline'; font-src data:; "
       "connect-src https://api.github.com; base-uri 'none'; form-action 'none'")
h = re.sub(r'(http-equiv="Content-Security-Policy" content=")[^"]*', lambda m: m[1] + csp, h)
h = re.sub(r'<link rel="(?:stylesheet|icon|canonical)"[^>]*>\s*', "", h)
h = re.sub(r'<script src="[^"]*" defer></script>\s*', "", h)
h = h.replace("</head>", f"<style>{css}</style>\n</head>")
exemple = (b / "exemple.json").read_text().replace("<", "\\u003c")
js = "".join(f"<script>{(b / n).read_text()}</script>\n" for n in ("wasm_exec.js", "textos.js", "beta.js"))
h = h.replace("</body>", f'<script type="text/plain" id="motor-b64">{b64(b / "motor.wasm.gz")}</script>\n<script type="application/json" id="exemple-json">{exemple}</script>\n{js}</body>')
# Els enllaços del lloc han d'anar al lloc real.
h = h.replace(': "/', ': "https://9xadn.com/').replace('href="/ca/"', 'href="https://9xadn.com/ca/"')
(out / "vista-previa.html").write_text(h)
