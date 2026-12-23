# Munta la beta a dist-beta/: el lloc (docs/gtm/02_web/site) amb /beta/ a dins,
# i vista-previa.html, un sol fitxer que s'obre amb doble clic.
set -eu
cd "$(dirname "$0")/../.."
out=${1:-dist-beta}
rm -rf "$out/site" && mkdir -p "$out"
cp -R docs/gtm/02_web/site "$out/site"
b=$out/site/beta
mkdir -p "$b"
cp web/beta/index.html web/beta/*.css web/beta/*.js "$b/"
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$b/"
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -buildvcs=false -o "$out/motor.wasm" ./cmd/xen-navegador
gzip -9nc "$out/motor.wasm" > "$b/motor.wasm.gz"
rm "$out/motor.wasm"
python3 web/beta/vista_previa.py "$out"
ls -l "$b" "$out/vista-previa.html"
