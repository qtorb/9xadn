#!/bin/sh
# 9xADN · assaig: de la versió d'abans a la nova, i la nova no s'engega. Ha de
# tornar a la d'abans amb els comptes i els organismes intactes. Com a root, a la
# màquina virtual:  sh falla-rc1.sh PAQUET N…      (PAQUET, la carpeta desfeta)
set -u
here=$(cd "$(dirname "$0")" && pwd)
bindir=$(cd "$1" && pwd)
shift
[ "$(hostname)" = assaig ] || exit 1
mal=0
vol() { if [ "$2" = "$3" ]; then echo "  bé: $1 ($3)"; else echo "  MAL: $1: esperava $2 i és $3"; mal=1; fi; }
p() { python3 "$here/prova.py" "$@"; }
fitxers() { sha256sum /usr/local/bin/xen-* /usr/local/lib/xen-beta/* /usr/local/sbin/xen-beta-* /etc/systemd/system/xen* /etc/caddy/Caddyfile 2>/dev/null; find /srv/xen-web -type f -exec sha256sum {} + | sort; }
comptes() { runuser -u xenid -- xen-id places --db /var/lib/xen-id/comptes.db | sort | tr '\n' ' '; }
organismes() { sha256sum /var/lib/xens/b*/*/trajectory.json; }
f0=$(fitxers); c0=$(comptes); o0=$(organismes)
rm -rf /root/dolent; cp -r "$bindir" /root/dolent
printf '#!/bin/sh\nexit 1\n' >/root/dolent/xen-api
(cd /root/dolent && find . -type f ! -name SHA256SUMS | sed 's#^\./##' | sort | xargs sha256sum >SHA256SUMS)
sh /root/dolent/deploy/install-beta.sh /root/dolent 2>&1
[ "$(comptes)" = "$c0" ] && r=sí || r=no; vol "els mateixos comptes" sí $r
[ "$(organismes)" = "$o0" ] && r=sí || r=no; vol "els organismes, byte a byte" sí $r
fitxers >/run/f1; echo "$f0" | diff - /run/f1 >/run/fd && r=sí || r=no; vol "programes, unitats, pantalles i Caddy, com abans" sí $r
[ $r = sí ] || head -n 20 /run/fd
vol "les altes, tancades" "altes: tancades" "$(xen-id altes estat --fitxer /etc/xen-run/altes)"
for n in "$@"; do p entra "$n" && p exporta "$n"; done
p u
vol "cap servei fallat" "" "$(systemctl --failed --no-legend --plain | awk '{print $1}' | tr '\n' ' ')"
exit $mal
