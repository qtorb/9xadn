#!/usr/bin/env bash
# Captura l'escriptori Linux amb la icona 9xADN i la pantalla d'Ajustos.
set -euo pipefail
mkdir -p captures-linux "$HOME/Desktop"
pcmanfm --desktop --profile=9xadn >/tmp/pcmanfm.log 2>&1 &
sleep 4
export XEN_NODE_SENSE_NAVEGADOR=1 BROWSER=true DO_NOT_TRACK=1
unset XEN_NODE_ESCRIPTORI || true
/tmp/xn >/tmp/xn-linux-desk.log 2>&1 &
pid=$!
dades="$HOME/.local/share/9xadn"
url=""
for i in $(seq 1 60); do
  if [ -f "$dades/panell.url" ]; then url=$(tr -d '\r\n' < "$dades/panell.url"); break; fi
  sleep 0.25
done
if [ -z "$url" ]; then
  echo 'el panell Linux no ha arrencat'
  cat /tmp/xn-linux-desk.log || true
  find "$HOME" -name panell.url -print || true
  exit 1
fi
url=${url%/}
tok=""
if [ -f "$dades/casa/instancia.token" ]; then tok=$(tr -d '\r\n' < "$dades/casa/instancia.token"); fi
curl -fsS -X POST "$url/api/installacio" -H 'Content-Type: application/json' -H "Origin: $url" -H "X-9xADN-Instancia: $tok" --data '{"icona_escriptori":true,"moure_app":false}'
echo
ls -la "$HOME/Desktop" || true
test -f "$HOME/Desktop/9xADN.desktop"
sleep 2
scrot -o "$GITHUB_WORKSPACE/captures-linux/linux-escriptori.png"
export PANEL_URL="$url"
python3 - <<'PY'
import os
from playwright.sync_api import sync_playwright
url = os.environ["PANEL_URL"].rstrip("/") + "/"
with sync_playwright() as p:
    b = p.chromium.launch(headless=False, args=["--window-size=1100,760", "--window-position=60,20"])
    page = b.new_page(viewport={"width": 1100, "height": 740})
    page.goto(url + "#configuracio")
    page.wait_for_selector("text=Add an icon to the desktop", timeout=20000)
    page.locator("text=Add an icon to the desktop").first.scroll_into_view_if_needed()
    page.wait_for_timeout(800)
    page.screenshot(path="captures-linux/linux-ajustos.png")
    b.close()
PY
kill "$pid" || true
test -s captures-linux/linux-escriptori.png
test -s captures-linux/linux-ajustos.png
