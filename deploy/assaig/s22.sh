#!/bin/sh
# 9xADN · assaig de la S22 i d'instal·lacions que fallen (B9). Com a root, a la
# màquina virtual, després de recorregut.sh:  sh s22.sh BINDIR
#
# Anna (compte 1) té b01 i un organisme. Es torna enrere, Anna entra, es
# reinstal·la, i una alta nova no rep mai b01.
set -u
here=$(cd "$(dirname "$0")" && pwd)
bindir=$(cd "$1" && pwd)
[ "$(hostname)" = assaig ] || exit 1
p() { python3 "$here/prova.py" "$@"; }
v=/var/lib/xens
places() { runuser -u xenid -- xen-id places --db /var/lib/xen-id/comptes.db | sort | tr '\n' ' '; }
sumes() { (cd "$1" && sha256sum xen-run xen-motor xen-id xen-api deploy/* web-xen/* >SHA256SUMS); }
estat() {
	echo "  comptes: $(places)"
	echo "  organisme de b01: $(ls $v/b01 2>/dev/null); motors actius: $(systemctl list-units --no-legend --state=active 'xen-motor@*' | wc -l); altes: $(xen-id altes estat --fitxer /etc/xen-run/altes)"
	echo "  fallides: $(systemctl --failed --no-legend --plain | awk '{print $1}' | tr '\n' ' ')"
}
echo "== abans"; estat
echo "== tornar enrere amb places ocupades"
sum=$(sha256sum /usr/local/bin/xen-id)
/usr/local/sbin/xen-beta-desfes; echo "  sortida $?"
[ "$sum" = "$(sha256sum /usr/local/bin/xen-id)" ] && echo "  xen-id no ha canviat" || echo "  MAL: xen-id ha canviat"
estat
p entra 1
p avui 1
p u
echo "== reinstal·lar"
sh "$bindir/deploy/install-beta.sh" "$bindir" | tail -n 2; estat
p entra 1
p avui 1
p exporta 1
echo "== una instal·lació que falla al final, amb places ocupades"
rm -rf /root/dolent; cp -r "$bindir" /root/dolent
printf '#!/bin/sh\nexit 1\n' >/root/dolent/xen-api
sumes /root/dolent
sh /root/dolent/deploy/install-beta.sh /root/dolent 2>&1 | tail -n 5; estat
p entra 1
p avui 1
echo "== una actualització que falla mentre algú obre les altes: xen-id no es toca"
(while [ ! -f /etc/xen-run/altes ]; do
	[ "$(sha256sum </root/dolent/xen-id)" = "$(sha256sum </usr/local/bin/xen-id)" ] && [ -f /var/lib/xen-beta/marca ] || { sleep 1; continue; }
	xen-id altes obre --fitxer /etc/xen-run/altes >/dev/null
done) &
obridor=$!
touch /var/lib/xen-beta/marca
echo >>/root/dolent/xen-id   # un xen-id que es distingeix del d'abans, i funciona
sumes /root/dolent
sh /root/dolent/deploy/install-beta.sh /root/dolent 2>&1 | tail -n 5
kill $obridor 2>/dev/null; rm -f /var/lib/xen-beta/marca
[ "$(sha256sum </root/dolent/xen-id)" = "$(sha256sum </usr/local/bin/xen-id)" ] && echo "  xen-id és el nou: no s'ha tornat enrere" || echo "  MAL: xen-id ha tornat enrere"
estat
sh "$bindir/deploy/install-beta.sh" "$bindir" 2>&1 | tail -n 1
echo "== una plaça amb dades i sense compte"
runuser -u xen-b45 -- touch $v/b45/orfe
sh "$bindir/deploy/install-beta.sh" "$bindir" 2>&1 | tail -n 4
rm -f $v/b45/orfe; estat
echo "== una alta nova"
sh "$here/obre.sh"
p alta 9
xen-id altes tanca --fitxer /etc/xen-run/altes >/dev/null
p avui 9
estat
