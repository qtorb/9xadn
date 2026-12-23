"""Parteix un estat.json en un fitxer per document: python3 carrega.py estat.json carpeta/
Escriu carpeta/llista.json amb els camins de la base de dades de la pàgina."""
import json, pathlib, re, sys
e = json.load(open(sys.argv[1])); d = pathlib.Path(sys.argv[2]); d.mkdir(parents=True, exist_ok=True)
docs = {"colonia/actual": e["colonia"]}
for k in ("territori", "membres", "fets"):
    for x in e.get(k) or []:
        docs[k + "/" + re.sub(r"[^A-Za-z0-9_-]", "_", x["id"])[:120]] = x
ll = []
for p, x in docs.items():
    f = d / (p.replace("/", "__") + ".json"); f.write_text(json.dumps(x, ensure_ascii=False)); ll.append({"op": "set", "path": p, "file_path": str(f.resolve())})
(d / "llista.json").write_text(json.dumps(ll)); print(len(ll), "documents")
