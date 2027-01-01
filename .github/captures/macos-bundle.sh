#!/usr/bin/env bash
# Construeix 9xADN.app, l'executa amb l'escriptori real i en fa captures.
set -euo pipefail
mkdir -p captures-macos
app="$RUNNER_TEMP/baixat/9xADN.app"
rm -rf "$RUNNER_TEMP/baixat"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
go build -o "$app/Contents/MacOS/xen-node" ./cmd/xen-node
cp assets/macos/AppIcon.icns "$app/Contents/Resources/AppIcon.icns"
cat > "$app/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleExecutable</key><string>xen-node</string>
  <key>CFBundleIdentifier</key><string>com.qtorb.9xadn</string>
  <key>CFBundleName</key><string>9xADN</string>
  <key>CFBundleDisplayName</key><string>9xADN</string>
  <key>CFBundleIconFile</key><string>AppIcon</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>0.06.10</string>
</dict>
</plist>
PLIST
codesign --force --deep -s - "$app"
codesign -dv "$app" 2>&1 | tee captures-macos/codesign.txt || true
dades="$RUNNER_TEMP/dades-bundle"
rm -rf "$dades"
mkdir -p "$dades" "$HOME/Desktop"
export XEN_NODE_DADES="$dades"
export XEN_NODE_SENSE_NAVEGADOR=1
unset XEN_NODE_ESCRIPTORI || true
unset XEN_NODE_APPS || true
"$app/Contents/MacOS/xen-node" > captures-macos/bundle.log 2>&1 &
pid=$!
url=""
for i in $(seq 1 80); do
  if [ -f "$dades/panell.url" ]; then url=$(tr -d '\r\n' < "$dades/panell.url"); break; fi
  sleep 0.25
done
if [ -z "$url" ]; then
  echo 'el bundle no ha obert el panell'
  cat captures-macos/bundle.log || true
  exit 1
fi
url=${url%/}
export PANEL_URL="$url"
/tmp/pw/bin/python - <<'PY'
import os
from playwright.sync_api import sync_playwright
url = os.environ["PANEL_URL"].rstrip("/") + "/"
with sync_playwright() as p:
    b = p.chromium.launch()
    for lang, name in (("en", "macos-bundle-benvinguda-en.png"), ("ca", "macos-bundle-benvinguda-ca.png")):
        ctx = b.new_context(viewport={"width": 1280, "height": 1100})
        ctx.add_init_script("localStorage.setItem('9xadn_lang','%s');" % lang)
        page = ctx.new_page()
        page.goto(url + "?lang=" + lang)
        page.wait_for_selector("text=9xADN", timeout=20000)
        page.wait_for_timeout(1000)
        page.screenshot(path=os.path.join("captures-macos", name), full_page=True)
        ctx.close()
    b.close()
PY
tok=""
if [ -f "$dades/casa/instancia.token" ]; then tok=$(tr -d '\r\n' < "$dades/casa/instancia.token"); fi
echo "escriptori osascript: $(osascript -e 'POSIX path of (path to desktop folder)' 2>&1 || true)"
echo "HOME=$HOME"
ls -lad "$HOME/Desktop" "$HOME/Applications" || true
ls -la "$HOME/Desktop" || true
if ! touch "$HOME/Desktop/.9xadn-ci-write"; then
  echo 'no es pot escriure a l’escriptori del runner'
else
  rm -f "$HOME/Desktop/.9xadn-ci-write"
fi
cos=$(mktemp)
codi=$(curl -sS -o "$cos" -w '%{http_code}' -X POST "$url/api/installacio" -H 'Content-Type: application/json' -H "Origin: $url" -H "X-9xADN-Instancia: $tok" --data '{"icona_escriptori":true,"moure_app":true}')
echo "installacio HTTP $codi"
cat "$cos"
echo
ls -la "$HOME/Desktop" || true
ls -la "$HOME/Applications" || true
if [ "$codi" != 200 ]; then
  echo 'la instal·lació del bundle ha fallat'
  if [ -e "$HOME/Desktop/9xADN" ]; then
    file "$HOME/Desktop/9xADN" || true
    XEN_ALIAS_PATH="$HOME/Desktop/9xADN" osascript -l JavaScript -e 'ObjC.import("Foundation"); var raw = $.NSProcessInfo.processInfo.environment.objectForKey("XEN_ALIAS_PATH"); var p = raw.js; var err = $(); var resolved = $.NSURL.URLByResolvingAliasFileAtURLOptionsError($.NSURL.fileURLWithPath(p), 0, err); if (!resolved || resolved.isNil()) { "resolve-failed"; } else { ObjC.unwrap(resolved.path); }' || true
    osascript -e "tell application \"Finder\" to get POSIX path of (original item of (POSIX file \"$HOME/Desktop/9xADN\" as alias))" || true
  fi
  cat captures-macos/bundle.log || true
  exit 1
fi
test -e "$HOME/Desktop/9xADN" || test -L "$HOME/Desktop/9xADN"
/tmp/pw/bin/python - <<'PY'
import os
from playwright.sync_api import sync_playwright
url = os.environ["PANEL_URL"].rstrip("/") + "/"
with sync_playwright() as p:
    b = p.chromium.launch()
    page = b.new_page(viewport={"width": 1280, "height": 1100})
    page.goto(url + "#configuracio")
    page.wait_for_selector("text=Add an icon to the desktop", timeout=20000)
    page.locator("text=Add an icon to the desktop").first.scroll_into_view_if_needed()
    page.wait_for_timeout(800)
    page.screenshot(path="captures-macos/macos-ajustos.png", full_page=True)
    b.close()
PY
osascript -e 'tell application "Finder" to activate' || true
osascript -e 'tell application "System Events" to set visible of every process whose visible is true and name is not "Finder" to false' || true
sleep 2
screencapture -x captures-macos/macos-escriptori.png
ls -la captures-macos
test -s captures-macos/macos-escriptori.png
kill "$pid" || true
