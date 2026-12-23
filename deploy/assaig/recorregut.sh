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
echo "== neixen, com ho demana xen-api, i fan el primer cicle"
sh "$here/neix.sh" b01 exemple/un
sh "$here/neix.sh" b02 exemple/dos exemple/tres
sh "$here/neix.sh" b03 exemple/no-hi-es
sh "$here/neix.sh" b03 exemple/tres
for b in b01 b02 b03 b04; do
	systemctl start "xen@$b.service"
	echo "  $b cicle: $(systemctl show -P Result "xen@$b.service")"
done
echo "== un naixement que mor sempre"
sh "$here/limit.sh" b30
grep -c 'amb token' /opt/assaig/estat/peticions | sed 's/^/  peticions amb token: /'
grep -c 'sense token' /opt/assaig/estat/peticions | sed 's/^/  peticions sense token: /'
for n in 1 2 3; do p avui $n; p exporta $n; done
