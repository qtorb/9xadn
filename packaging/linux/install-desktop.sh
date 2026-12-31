#!/bin/sh
# 9xADN: instal·la l'accés directe al menú d'aplicacions per a aquest usuari (sense sudo) i obre 9xADN.
set -eu
DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
BIN="$HOME/.local/bin"
APPS="$HOME/.local/share/applications"
ICONS="$HOME/.local/share/icons/hicolor/scalable/apps"
mkdir -p "$BIN" "$APPS" "$ICONS"
cp "$DIR/xen-node" "$BIN/xen-node"
chmod 0755 "$BIN/xen-node"
cp "$DIR/9xadn.svg" "$ICONS/9xadn.svg"
chmod 0644 "$ICONS/9xadn.svg"
# Exec: un sol argument entre cometes dobles. Dins les cometes cal escapar
# \ " ` $ amb una barra invertida, i l'escapament de cadenes del fitxer
# .desktop dobla cada barra invertida. Un % és un codi de camp i s'escriu %%.
EXEC=$(printf '%s' "$BIN/xen-node" | awk '
{
  s = $0
  gsub(/%/, "%%", s)
  if (s !~ /[ \t\n"'"'"'`\\><~|&;$*?#()]/) { print s; exit }
  out = "\""
  n = length(s)
  for (i = 1; i <= n; i++) {
    c = substr(s, i, 1)
    if (c == "\\") out = out "\\\\\\\\"
    else if (c == "`" || c == "$") out = out "\\\\" c
    else if (c == "\"") out = out "\\\\\""
    else out = out c
  }
  print out "\""
}')
{
cat <<'EOF'
[Desktop Entry]
Version=1.0
Type=Application
Name=9xADN
Comment=Digital organisms that give the AIs you already use your rules and memory, under your control.
Comment[ca]=Organismes digitals que donen a les IA que ja fas servir les teves regles i memòria, sota el teu control.
Comment[es]=Organismos digitales que dan a las IA que ya usas tus reglas y memoria, bajo tu control.
EOF
printf 'Exec=%s\n' "$EXEC"
cat <<'EOF'
Icon=9xadn
Terminal=false
Categories=Utility;
EOF
} > "$APPS/9xadn.desktop"
chmod 0644 "$APPS/9xadn.desktop"
if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$APPS" >/dev/null 2>&1 || true
fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then
  gtk-update-icon-cache -q -t "$HOME/.local/share/icons/hicolor" >/dev/null 2>&1 || true
fi
echo "9xADN is installed. You will find it in the applications menu as 9xADN."
if [ "${1:-}" != "--sense-obrir" ]; then
  "$BIN/xen-node" >/dev/null 2>&1 &
fi
