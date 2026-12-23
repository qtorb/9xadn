#!/bin/bash
# 9xADN · assaig: Caddy torna sol. Com a root, a la màquina virtual amb la beta
# instal·lada i sense altes obertes:  bash caddy.sh CARPETA   (deploy/beta)
# Primer ensenya què passa sense el canvi; després el posa i el deixa posat.
set -u
[ "$(hostname)" = assaig ] || exit 1
d=$1; u=/etc/systemd/system; mal=0
host=$(sed -n 's/^XEN_HOST=//p' /etc/xen-run/e21.env | tail -n 1)
web() { curl -sk --max-time 10 --resolve "$host:443:127.0.0.1" -o /dev/null -w '%{http_code}' "https://$host/beta"; }
vol() { if [ "$2" = "$3" ]; then echo "  bé: $1 ($3)"; else echo "  MAL: $1: esperava $2 i és $3"; mal=1; fi; }
torna() { for i in $(seq "$1"); do [ "$(web)" = 200 ] && { echo 200; return; }; sleep 2; done; web; }
espatlla() { # QUANTS COM: els propers QUANTS engegaments fallen
	mkdir -p $u/caddy.service.d /run/assaig-caddy; echo "$1" >/run/assaig-caddy/queden; chmod -R a+rwX /run/assaig-caddy
	printf '[Service]\n%s\nExecStartPre=/bin/sh -c '\''n=$(cat /run/assaig-caddy/queden); [ "$n" -gt 0 ] || exit 0; echo $((n - 1)) >/run/assaig-caddy/queden; %s'\''\n' "${3:-}" "$2" >$u/caddy.service.d/zz-assaig.conf
	systemctl daemon-reload
}
inici=$(date '+%F %T')
net() { rm -f $u/caddy.service.d/zz-assaig.conf; systemctl daemon-reload; }
veus() { systemctl show -P NRestarts caddy; }
echo "systemd $(systemctl --version | sed -n '1s/^systemd \([0-9]*\).*/\1/p')"
echo "== sense el canvi: un engegament que falla el deixa aturat"
rm -f $u/caddy.service.d/beta.conf; espatlla 1 'exit 1'
systemctl restart caddy; sleep 20
vol "l'app no respon" 000 "$(web)"; vol "i ningú no l'engega" failed "$(systemctl is-active caddy)"
net; systemctl reset-failed caddy; systemctl start caddy; vol "a mà, torna" 200 "$(torna 30)"
echo "== amb el canvi"
install -m 0644 "$d/xen-caddy-beta.conf" $u/caddy.service.d/beta.conf; install -m 0644 "$d/xen-avis-beta.conf" $u/xen-avis@.service.d/beta.conf; systemctl daemon-reload
systemctl show caddy -p Restart -p RestartUSec -p StartLimitIntervalUSec
systemctl kill -s KILL caddy; sleep 1; vol "mort de cop, torna sol" 200 "$(torna 60)"
espatlla 1 'exit 1'; systemctl restart caddy; vol "el primer engegament falla" 1 $?; vol "i torna sol" 200 "$(torna 60)"
espatlla 1 'sleep 60' 'TimeoutStartSec=8s'; systemctl restart caddy; vol "el primer engegament no acaba a temps" 1 $?
sed -i '/^TimeoutStartSec/d' $u/caddy.service.d/zz-assaig.conf; systemctl daemon-reload
vol "i torna sol" 200 "$(torna 60)"; journalctl -u caddy -o cat -n 60 --no-pager | grep -E "timed out|timeout" | tail -2 | sed 's/^/    /'
espatlla 12 'exit 1'; systemctl restart caddy; vol "dotze engegaments seguits que fallen, més dels 5 de systemd, i torna sol" 200 "$(torna 120)"; echo "  engegaments automàtics: $(veus)"
echo "  avisos per Caddy en aquesta prova: $(journalctl -u xen-avis@caddy.service.service -o cat --no-pager -S "$inici" | grep -c '^Starting')"
vol "els avisos, com a molt 6 per hora" sí "$([ "$(journalctl -u xen-avis@caddy.service.service -o cat --no-pager -S "$inici" | grep -c '^Starting')" -le 6 ] && echo sí || echo no)"
net; vol "aturar-lo a mà el deixa aturat" "" "$(systemctl stop caddy)"; sleep 12; vol "(12 segons després)" inactive "$(systemctl is-active caddy)"; systemctl start caddy; vol "engegat a mà" 200 "$(torna 30)"
echo "== un avís que falla una vegada"
systemctl reset-failed 'xen-avis@*' 2>/dev/null
mkdir -p $u/xen-avis@.service.d /run/assaig-avis; echo 1 >/run/assaig-avis/queden; chmod -R a+rwX /run/assaig-avis
printf '[Service]\nExecStartPre=/bin/sh -c '\''n=$(cat /run/assaig-avis/queden); [ "$n" -gt 0 ] || exit 0; echo $((n - 1)) >/run/assaig-avis/queden; exit 1'\''\n' >$u/xen-avis@.service.d/zz-assaig.conf; systemctl daemon-reload
systemctl start xen-avis@assaig.service.service; vol "falla" 1 $?; sleep 75
vol "i un minut després surt" success "$(systemctl show -P Result xen-avis@assaig.service.service)"; journalctl -u xen-avis@assaig.service.service -o cat --no-pager | tail -6 | sed 's/^/    /'
rm -f $u/xen-avis@.service.d/zz-assaig.conf; systemctl daemon-reload; systemctl reset-failed; systemctl is-system-running
exit $mal
