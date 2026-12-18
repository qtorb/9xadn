set -eu
mkdir -p dist
GOOS=js GOARCH=wasm go build -buildvcs=false -o dist/core.wasm ./cmd/web
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" public/* dist/
npx --no-install tsc --strict --noEmit --target es2022 --module esnext --moduleResolution bundler --jsx react-jsx app.tsx
npx --no-install esbuild app.tsx --jsx=automatic --bundle --minify --outfile=dist/app.js
