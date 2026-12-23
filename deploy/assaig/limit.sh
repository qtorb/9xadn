#!/bin/sh
# 9xADN · assaig del límit d'intents d'un naixement que mor sempre (B4). Com a
# root, a la màquina virtual, amb una plaça buida:  sh limit.sh bNN
set -u
[ "$(hostname)" = assaig ] || exit 1
b=$1
d=/run/systemd/system/xen-neix@$b.service.d
mkdir -p "$d"
printf '[Service]\nExecStart=\nExecStart=/bin/false\n' >"$d/mor.conf"
systemctl daemon-reload
t=$(date +%s)
runuser -u "xen-$b" -- touch "/var/lib/xens/$b/neix.json"
sleep 40
echo "  intents en 40 s: $(journalctl -u "xen-neix@$b.service" --since "@$t" -o cat | grep -c '^Starting')"
echo "  el .path: $(systemctl show -P Result "xen-neix@$b.path"); el servei: $(systemctl show -P Result "xen-neix@$b.service")"
rm -rf "$d" "/var/lib/xens/$b/neix.json"
systemctl daemon-reload
systemctl reset-failed "xen-neix@$b.path" "xen-neix@$b.service"
systemctl start "xen-neix@$b.path"
echo "  desencallat: $(systemctl is-active "xen-neix@$b.path")"
