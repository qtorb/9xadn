#!/bin/sh
# Fa el zip d'Albert a partir d'un clon net a l'etiqueta revisada:
#   sh fes-paquet.sh CLON DESTI.zip
# Per a un assaig abans de la revisió: ETIQUETA=nom d'una altra etiqueta del clon.
set -eu
aqui=$(cd "$(dirname "$0")" && pwd); clon=$(cd "$1" && pwd); desti=$2
[ -z "$(git -C "$clon" status --porcelain)" ] || { echo "el clon no és net" >&2; exit 1; }
etiqueta=${ETIQUETA:-beta-rc2}
[ "$(git -C "$clon" rev-parse HEAD)" = "$(git -C "$clon" rev-parse -q --verify "refs/tags/$etiqueta^{commit}")" ] || { echo "el clon no és a l'etiqueta $etiqueta" >&2; exit 1; }
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
(cd "$clon" && sh deploy/beta/paquet.sh "$t/beta")
# beta-vps.sh comprova el token nou abans de substituir el bo. Un xen-beta-token
# que no llegeixi el fitxer de l'argument comprovaria el vell, i passaria.
grep -q '^cred=.*\$[{]\{0,1\}1' "$t/beta/deploy/xen-beta-token" || { echo "aquest xen-beta-token no accepta cap fitxer com a argument" >&2; exit 1; }
z="$t/9xADN beta"; mkdir -p "$z/intern"
tar -C "$t/beta" --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -cf - . | gzip -n9 >"$z/intern/beta.tar.gz"
p=$(sha256sum "$z/intern/beta.tar.gz" | cut -d' ' -f1)
sed "s/@PAQUET@/$p/" "$aqui/intern/beta-vps.sh" >"$z/intern/beta-vps.sh"
e=$(sha256sum "$z/intern/beta-vps.sh" | cut -d' ' -f1)
{ printf '\357\273\277'; sed "s/@EMPREMTA@/$e/" "$aqui/intern/beta.ps1.in" | sed 's/$/\r/'; } >"$z/intern/beta.ps1"
cp "$aqui"/*.cmd "$aqui/GUIA.md" "$z/"
rm -f "$desti"; (cd "$t" && zip -qr - "9xADN beta") >"$desti"
echo "etiqueta $etiqueta"; echo "commit $(git -C "$clon" rev-parse HEAD)"; echo "paquet $p"; echo "guió   $e"; sha256sum "$desti"
