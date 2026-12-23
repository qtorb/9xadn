#!/bin/sh
# 9xADN · assaig de les tanques entre places i dels límits (B9, S10). Com a
# root, a la màquina virtual, després de recorregut.sh.
set -u
[ "$(hostname)" = assaig ] || exit 1
v=/var/lib/xens
mal=0
vol() { # vol DESCRIPCIÓ ESPERAT OBTINGUT
	if [ "$2" = "$3" ]; then echo "  bé: $1 ($3)"; else echo "  MAL: $1: esperava $2 i és $3"; mal=1; fi
}
com() { u=$1 g=$2; shift 2; setpriv --reuid "$u" --regid "$g" --clear-groups -- "$@"; }
port() { com "$1" "$(id -g "$1")" timeout 4 bash -c "</dev/tcp/$2/$3" 2>/dev/null && echo obert || echo tancat; }
ordre() { # ordre USUARI GRUP PLAÇA: què respon el motor de PLAÇA
	com "$1" "$2" python3 -c '
import json, socket, sys
s = socket.socket(socket.AF_UNIX); s.settimeout(15)
try:
    s.connect(sys.argv[1]); s.sendall(b"{\"ordre\":\"vista\"}"); s.shutdown(1)
    b = b""
    while d := s.recv(65536): b += d
    r = json.loads(b); print(r.get("error") or "vista")
except PermissionError: print("sense permís")' "/run/xen-motors/$3/motor.sock"
}
echo "== motors: qui hi pot parlar"
vol "xen-api al motor de b01" vista "$(ordre xenapi xen-motors b01)"
vol "el motor de b01 al de b02" forbidden "$(ordre xen-b01 xen-motors b02)"
vol "un tercer usuari amb el grup" forbidden "$(ordre copia xen-motors b02)"
vol "el cicle de b01 al motor de b02" "sense permís" "$(ordre xen-b01 xen-b01 b02)"
echo "== carpetes"
vol "b01 llegeix la carpeta de b02" no "$(com xen-b01 xen-motors ls $v/b02 >/dev/null 2>&1 && echo sí || echo no)"
vol "b01 llista les places" no "$(com xen-b01 xen-b01 ls $v >/dev/null 2>&1 && echo sí || echo no)"
vol "xenid llegeix b01" no "$(com xenid xenid-sock ls $v/b01 >/dev/null 2>&1 && echo sí || echo no)"
vol "Caddy llegeix la llista de motors" no "$(com caddy xenapi-sock cat /etc/xen-run/places-motors.llista >/dev/null 2>&1 && echo sí || echo no)"
echo "== tallafoc"
vol "b01 al 443 de fora" obert "$(port xen-b01 10.99.0.2 443)"
vol "b50 al 443 de fora" obert "$(port xen-b50 10.99.0.2 443)"
vol "b01 al 587 de fora" tancat "$(port xen-b01 10.99.0.2 587)"
vol "b01 al 443 local (Caddy)" tancat "$(port xen-b01 127.0.0.1 443)"
vol "b01 al 22 per l'adreça pròpia" tancat "$(port xen-b01 10.99.0.1 22)"
vol "b01 al DNS local" obert "$(port xen-b01 127.0.0.53 53)"
vol "xencorreu al 587 de fora" obert "$(port xencorreu 10.99.0.2 587)"
vol "xencorreu al 443 de fora" tancat "$(port xencorreu 10.99.0.2 443)"
vol "xencorreu al 443 local" tancat "$(port xencorreu 127.0.0.1 443)"
vol "xenid al 587 de fora" tancat "$(port xenid 10.99.0.2 587)"
vol "xenid al 443 de fora" tancat "$(port xenid 10.99.0.2 443)"
echo "== la contrasenya de la bústia (S23)"
te() { ls "/run/credentials/$1/" 2>/dev/null | sort | tr '\n' ' '; }
vol "credencials de xen-id" "clau cua-clau " "$(te xen-id.service)"
vol "credencials de xen-correu" "cua-clau smtp " "$(te xen-correu.service)"
vol "xencorreu llegeix els comptes" no "$(com xencorreu xencorreu cat /var/lib/xen-id/comptes.db >/dev/null 2>&1 && echo sí || echo no)"
vol "b01 llegeix la cua" no "$(com xen-b01 xen-motors ls /var/lib/xen-cua >/dev/null 2>&1 && echo sí || echo no)"
vol "interfícies de xarxa de xen-id" "lo " "$(nsenter -t "$(systemctl show -P MainPID xen-id.service)" -n ip -br link | awk '{print $1}' | tr '\n' ' ')"
# Amb un nom que només surt aquí: un altre avís pot arribar alhora.
avis=prova-$(date +%s)
systemctl restart xen-correu.service # el límit d'avisos per hora, des de zero
systemctl start "xen-avis@$avis.service"
sleep 5
vol "un avís de servei arriba per la cua" 1 "$(grep -l -- "$avis" /opt/assaig/bustia/* | wc -l)"
# Un servei de veritat, amb OnFailure: engegant xen-avis@ sol, systemd l'oblida
# entre un cop i l'altre, i amb ell el compte de cops.
printf '[Unit]\nStartLimitIntervalSec=0\nOnFailure=xen-avis@%%n.service\n[Service]\nType=oneshot\nExecStart=/bin/false\n' >"/run/systemd/system/bucle-$avis.service"
systemctl daemon-reload
for _ in 1 2 3 4 5 6 7 8; do
	systemctl start "bucle-$avis.service" 2>/dev/null
	sleep 1
	while [ "$(systemctl show -P ActiveState "xen-avis@bucle-$avis.service.service")" = activating ]; do sleep 1; done
done
sleep 5
vol "un servei que cau vuit cops envia, com a molt, sis avisos" 6 "$(grep -l -- "bucle-$avis" /opt/assaig/bustia/* | wc -l)"
rm "/run/systemd/system/bucle-$avis.service"
systemctl reset-failed "xen-avis@bucle-$avis.service.service" "bucle-$avis.service"
systemctl daemon-reload
for n in $(seq 20); do systemctl start "xen-avis@tots-$avis-$n.service"; done
sleep 10
n=$(grep -l -- "tots-$avis" /opt/assaig/bustia/* | wc -l)
vol "dels de vint serveis més, amb els 7 d'abans, només en surten 5 (12 per hora)" sí "$([ "$n" -eq 5 ] && echo sí || echo "$n")"
vol "en total, l'avís de prova, els del que cau i els dels vint" 12 "$(grep -l -- "$avis" /opt/assaig/bustia/* | wc -l)"
# La causa, a la vista: qui té el compte de cops és systemd, i només mentre la
# unitat és carregada. La d'un servei amb OnFailure la reté el servei; la que
# s'engega sola, com el pas de prova del runbook 05, no la reté ningú.
acabats() { journalctl -u "$1" -o cat --no-pager | grep -c '^Finished'; }
for _ in 1 2 3 4 5 6 7 8; do systemctl start "xen-avis@sol-$avis.service" 2>/dev/null; done
echo "  vuit cops amb un servei que cau: xen-avis@ s'engega $(acabats "xen-avis@bucle-$avis.service.service"); vuit cops engegat sol, a mà: $(acabats "xen-avis@sol-$avis.service")"
sleep 5
vol "la cua queda buida" 0 "$(ls /var/lib/xen-cua | grep -c correu)"
systemctl restart xen-correu.service # el compte de l'hora torna a zero
echo "== còpies (S24)"
systemctl start xen-id-copia.service
vol "la còpia diària" success "$(systemctl show -P Result xen-id-copia.service)"
com copia copia env SSH_ORIGINAL_COMMAND=comptes /usr/local/sbin/xen-copia-envia | age -d -i /opt/assaig/age.key >/run/assaig-un.db
vol "la del portàtil: comptes" 1 "$(python3 -c 'import sqlite3; print(sqlite3.connect("/run/assaig-un.db").execute("select count(*) from comptes").fetchone()[0])')"
vol "la del portàtil: adreces de provadors" 0 "$(grep -ac 'prova[0-9]*@' /run/assaig-un.db)"
rm -f /run/assaig-un.db*
vol "copia entra a les còpies del servidor" no "$(com copia copia ls /var/lib/xen-beta-copies >/dev/null 2>&1 && echo sí || echo no)"
f=$(ls /var/lib/xen-beta-copies/comptes-* | tail -n 1)
age -d -i /opt/assaig/age.key "$f" >/run/assaig-tot.db
vol "la sencera té tots els comptes" "$(runuser -u xenid -- xen-id places --db /var/lib/xen-id/comptes.db | wc -l)" "$(python3 -c 'import sqlite3; print(sqlite3.connect("/run/assaig-tot.db").execute("select count(*) from comptes").fetchone()[0])')"
rm -f /run/assaig-tot.db*
f=$(ls /var/lib/xen-beta-copies/b01-* | tail -n 1)
vol "la de b01 porta el seu organisme" 1 "$(age -d -i /opt/assaig/age.key "$f" | tar -tzf - | grep -c "$(ls $v/b01)/trajectory.json" | sed 's/^[2-9]$/1/')"
vol "el servidor respon al ping (paquets sense usuari)" sí "$(ip netns exec fora ping -c1 -W3 10.99.0.1 >/dev/null 2>&1 && echo sí || echo no)"
echo "== disc"
com xen-b49 xen-b49 dd if=/dev/zero of=$v/b49/gros bs=1M count=200 2>/dev/null
vol "b49 no passa de 100 MiB" sí "$(m=$(du -m $v/b49/gros | cut -f1); [ "$m" -le 100 ] && [ "$m" -ge 90 ] && echo sí || echo "$m")"
vol "b48 encara pot escriure" sí "$(com xen-b48 xen-b48 dd if=/dev/zero of=$v/b48/prova bs=1M count=10 2>/dev/null && echo sí || echo no)"
rm -f $v/b49/gros $v/b48/prova
echo "== límits de les unitats"
for x in xen-motor@b01:268435456 xen@b01:805306368 xen-api:402653184 xen-id:805306368; do
	vol "MemoryMax de ${x%%:*}" "${x#*:}" "$(systemctl show -P MemoryMax "${x%%:*}.service")"
done
echo "== memòria dels motors en repòs"
# Sense cap motor en marxa la slice no existeix, i això ja surt a dalt.
m=$(systemctl show -P MemoryCurrent xen-beta.slice)
case "$m" in *[!0-9]* | "") echo "  MAL: la slice de les places no funciona"; mal=1 ;; *) echo "  la slice de les places: $((m / 1048576)) MiB" ;; esac
for d in $(pgrep -u "$(seq -s, 60101 60150)" -f 'xen-motor serveix'); do awk '/^Pss:/{print $2}' "/proc/$d/smaps_rollup"; done | awk '{s += $1; n++} END {printf "  PSS de %d motors: %d MiB\n", n, s/1024}'
exit $mal
