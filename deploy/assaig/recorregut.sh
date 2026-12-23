#!/bin/sh
# 9xADN · assaig de la beta instal·lada (B9): tres altes, tres organismes i
# l'aïllament entre places. Com a root, a la màquina virtual.
set -u
here=$(cd "$(dirname "$0")" && pwd)
[ "$(hostname)" = assaig ] || exit 1
p() { python3 "$here/prova.py" "$@"; }
v=/var/lib/xens
altes=/etc/xen-run/altes
echo "== el compte d'administració veu el Xen #1"
p u
echo "== altes tancades, i després obertes"
p tancada
xen-beta-obre 2>&1 | sed 's/^/  /'
[ ! -e $altes ] || echo "  MAL: s'han obert sense política"
sh "$here/obre.sh"
for n in 1 2 3; do p alta $n; done
xen-id altes tanca --fitxer $altes | sed 's/^/  /'
echo "== plaça buida"
p avui 1
echo "== neixen (a mà: B4 encara no hi és) i fan el primer cicle amb la seva unitat"
i=1
for f in un dos tres; do
	b=b0$i
	runuser -u xen-$b -- env HOME=/nonexistent /usr/local/lib/xen-beta/xen-run crea --data $v/$b --graph projectes --font github:exemple/$f >/dev/null
	systemctl start xen@$b.service
	echo "  $b $(ls $v/$b) cicle: $(systemctl show -P Result xen@$b.service)"
	i=$((i + 1))
done
systemctl start xen@b04.service
echo "  b04 (buida) cicle: $(systemctl show -P Result xen@b04.service)"
grep -c 'amb token' /opt/assaig/estat/peticions | sed 's/^/  peticions amb token: /'
for n in 1 2 3; do p avui $n; p exporta $n; done
