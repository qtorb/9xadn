#!/bin/sh
# 9xADN · S10: un cicle amb cada resposta de GitHub de gairebé 8 MiB, i què
# respon la resta mentrestant. Com a root, a la màquina virtual.
set -u
[ "$(hostname)" = assaig ] || exit 1
b=${1:-b40}
v=/var/lib/xens/$b
runuser -u "xen-$b" -- env HOME=/nonexistent /usr/local/lib/xen-beta/xen-run crea --data "$v" --graph projectes --font github:exemple/un --font github:exemple/dos --font github:exemple/tres >/dev/null
abans=$(wc -l </opt/assaig/estat/peticions)
touch /opt/assaig/estat/gran
systemctl start --no-block "xen@$b.service"
pic=0
pitjor=0
while :; do
	sleep 1
	m=$(systemctl show -P MemoryPeak "xen@$b.service")
	case "$m" in *[!0-9]* | "") ;; *) [ "$m" -le "$pic" ] || pic=$m ;; esac
	t=$(curl -sk -o /dev/null -w '%{time_total}' -X POST -H 'Origin: https://app.assaig.localhost' -H 'Content-Type: application/json' -d '{}' https://app.assaig.localhost/api/alta/estat)
	pitjor=$(awk -v a="$t" -v b="$pitjor" 'BEGIN{print (a>b)?a:b}')
	case "$(systemctl show -P ActiveState "xen@$b.service")" in activating) ;; *) break ;; esac
done
rm -f /opt/assaig/estat/gran
echo "cicle gran a $b: $(systemctl show -P Result "xen@$b.service"), $(($(wc -l </opt/assaig/estat/peticions) - abans)) respostes, pic $((pic / 1048576)) MiB"
echo "mentrestant, xen-id ha respost; el pitjor temps, $pitjor s (processador emulat)"
journalctl -u "xen@$b.service" -n 6 --no-pager -o cat
