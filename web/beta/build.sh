# Munta la beta a dist-beta/: el lloc (docs/gtm/02_web/site) amb /beta/ a dins,
# i vista-previa.html, un sol fitxer que s'obre amb doble clic.
set -eu
cd "$(dirname "$0")/../.."
out=${1:-dist-beta}
rm -rf "$out/site" && mkdir -p "$out"
cp -R docs/gtm/02_web/site "$out/site"
b=$out/site/beta
mkdir -p "$b"
cp web/beta/index.html web/beta/*.css web/beta/*.js web/beta/exemple.json "$b/"
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$b/"
# exemple.json és la vista del motor sense passos ni mirat, que la pàgina no
# ensenya. Per refer-lo, a la consola de la beta:
#   JSON.stringify({ ...JSON.parse(await motor.comenca("OWNER/REPO")).vista, passos: [], mirat: [] })
# El motor porta codi de Go: la seva llicència demana reproduir-ne l'avís.
{ echo "9xADN beta. © 2026 Albert Garcia Pujadas."
  echo "motor.wasm.gz and wasm_exec.js include code of Go (https://go.dev), under this license:"
  echo
  cat "$(go env GOROOT)/LICENSE"; } > "$b/llicencies.txt"
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -buildvcs=false -o "$out/motor.wasm" ./cmd/xen-navegador
gzip -9nc "$out/motor.wasm" > "$b/motor.wasm.gz"
rm "$out/motor.wasm"
python3 web/beta/vista_previa.py "$out"
ls -l "$b" "$out/vista-previa.html"
