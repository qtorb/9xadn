#!/bin/sh
# 9xADN · assaig d'esborrar un compte (B6), amb systemd, usuaris i volum de veritat.
# Com a root, a la màquina virtual, amb la beta instal·lada:  sh esborra.sh
#
# MOU EL RELLOTGE 30 dies endavant: va l'últim de tots. Els comptes 71 a 74 només
# existeixen aquí, i les seves sessions i correus són en memòria: així el que es
# troba després al disc ho ha escrit el servidor, i no l'assaig.
set -u
here=$(cd "$(dirname "$0")" && pwd)
[ "$(hostname)" = assaig ] || exit 1
export ASSAIG_D=/run/assaig-b6
p() { python3 "$here/prova.py" "$@"; }
id() { runuser -u xenid -- /usr/local/bin/xen-id "$@" --db /var/lib/xen-id/comptes.db; }
v=/var/lib/xens
t=xen-beta-esborra
mal=0
vol() { if [ "$2" = "$3" ]; then echo "  bé: $1 ($3)"; else echo "  MAL: $1: esperava $2 i és $3"; mal=1; fi; }
passa() { # espera la tasca, i una ronda de xen-id
	sleep "${1:-75}"
	while systemctl is-active --quiet $t.service || [ "$(systemctl show -P ActiveState $t.service)" = activating ]; do sleep 2; done
}
feines() { id feines | awk '{print $1, $2}' | sort | tr '\n' ' ' | sed 's/ $//'; }
placa() { id places | grep -v '^[-x]' | sort >/run/b6-ara; comm -13 /run/b6-abans /run/b6-ara; }

horaris=$(seq -f 'xen@b%02g.timer' 1 50)
# salta QUANT: mou el rellotge. Els 50 cicles, que van repartits en dues hores,
# saltarien tots alhora, i això només passa si es mou el rellotge: les hores
# queden aturades fins al final. En engegar-les de nou també saltarien.
salta() {
	systemctl stop $horaris
	date -s "$1" >/dev/null
	sleep 75
	while systemctl is-active --quiet xen-id-copia.service || [ "$(systemctl show -P ActiveState xen-id-copia.service)" = activating ]; do sleep 2; done
}

mkdir -p $ASSAIG_D
cp /opt/assaig/compte1 $ASSAIG_D/
mount -t tmpfs tmpfs /opt/assaig/bustia
systemctl restart assaig-smtp
ln -sfn /opt/assaig/bustia $ASSAIG_D/bustia
systemctl restart xen-correu.service
echo "== tres comptes amb organisme i còpia"
sh "$here/obre.sh"
for n in 71 72 73; do
	id places | grep -v '^[-x]' | sort >/run/b6-abans
	p alta $n
	b=$(placa)
	eval "b$n=$b"
	sh "$here/neix.sh" "$b" exemple/un
	systemctl start "xen@$b.service"
	eval "x$n=$(ls $v/$b | grep -E '^[0-9a-f-]{36}$')"
done
xen-id altes tanca --fitxer /etc/xen-run/altes >/dev/null
systemctl start xen-id-copia.service
vol "còpies de la plaça de 71" sí "$(ls /var/lib/xen-beta-copies/$b71-* >/dev/null 2>&1 && echo sí || echo no)"
echo "== dia 0: es demana"
for n in 71 72 73; do p esborra $n; done
passa 20
vol "feines" "pausa $b71 pausa $b72 pausa $b73" "$(feines)"
# La referència surt d'aquí: demanar-la per l'adreça la deixaria al registre.
r71=$(id feines | awk -v b="$b71" '$2 == b {print $3}')
r73=$(id feines | awk -v b="$b73" '$2 == b {print $3}')
vol "la tasca, cridada per xen-id" success "$(systemctl show -P Result $t.service)"
journalctl -u $t.service -o cat --since -3min | grep pausa | sed 's/^/  /'
a=$(sha256sum "$v/$b71/$x71/trajectory.json")
systemctl start "xen@$b71.service" 2>/dev/null
vol "un cicle amb l'organisme en pausa no el canvia" "$a" "$(sha256sum "$v/$b71/$x71/trajectory.json")"
p entra 71
p exporta 71
echo "== 72 l'atura amb l'enllaç del correu"
p atura 72
p entra 72
echo "== dia 7: han passat més de 3 hores de l'última passada, com després de restaurar una còpia"
touch "$v/$b73/clavat" && chattr +i "$v/$b73/clavat"
systemctl stop $t.timer $t.path
printf '#!/bin/sh\n[ "$1" != buidada ] || { : >/run/lock/b6-tall; sleep 600; }\nexec /usr/local/bin/xen-id "$@"\n' >/usr/local/bin/assaig-xen-id
chmod 755 /usr/local/bin/assaig-xen-id
chmod 1777 /run/lock
mkdir -p /run/systemd/system/$t.service.d
printf '[Service]\nEnvironment=XEN_BETA_ID=/usr/local/bin/assaig-xen-id\n' >/run/systemd/system/$t.service.d/tall.conf
systemctl daemon-reload
salta '+7 days 1 hour'
systemctl start $t.service 2>/dev/null
vol "la tasca avisa" exit-code "$(systemctl show -P Result $t.service)"
journalctl -u $t.service -o cat --since -1min | grep "esborrats" | sed 's/^/  /'
vol "i no tanca cap compte" "pausa $b71 pausa $b73" "$(feines)"
vol "ni buida cap plaça" "$x71" "$(ls "$v/$b71" | grep -E '^[0-9a-f-]{36}$')"
p entra 73
/usr/local/sbin/xen-beta-esborra confirma | sed 's/^/  /'
systemctl reset-failed $t.service
echo "== confirmat: 71 es talla a mig fer, i a 73 hi ha un fitxer que no es pot esborrar"
systemctl start --no-block $t.service
for _ in $(seq 120); do [ ! -e /run/lock/b6-tall ] || break; sleep 1; done
vol "s'ha arribat al tall" sí "$([ -e /run/lock/b6-tall ] && echo sí || echo no)"
systemctl kill -s KILL $t.service
sleep 3
vol "tallada: la carpeta de 71" "" "$(ls -A $v/$b71)"
vol "tallada: el compte de 71 encara hi és" sí "$(id places | grep -qx "$b71" && echo sí || echo no)"
rm -rf /run/systemd/system/$t.service.d /usr/local/bin/assaig-xen-id /run/lock/b6-tall
systemctl daemon-reload
systemctl reset-failed $t.service 2>/dev/null
echo "== la passada següent ho acaba"
systemctl start $t.path $t.timer
systemctl start $t.service
vol "amb un fitxer clavat, la tasca falla" exit-code "$(systemctl show -P Result $t.service)"
journalctl -u $t.service -o cat --since -2min | grep "xen-beta-esborra:\|: buida" | sed 's/^/  /'
passa 75
vol "la plaça de 71 és lliure" no "$(id places | grep -qx "$b71" && echo sí || echo no)"
vol "la de 73, encara no" sí "$(id places | grep -qx "$b73" && echo sí || echo no)"
chattr -i "$v/$b73/clavat"
systemctl reset-failed $t.service
systemctl start $t.service
vol "sense el fitxer clavat" success "$(systemctl show -P Result $t.service)"
passa 75
vol "la plaça de 73 és lliure" no "$(id places | grep -qx "$b73" && echo sí || echo no)"
vol "72, que l'ha aturat, hi és" sí "$(id places | grep -qx "$b72" && echo sí || echo no)"
vol "l'organisme de 72" "$x72" "$(ls $v/$b72 | grep -E '^[0-9a-f-]{36}$')"
echo "  còpies xifrades de les places buides, que caduquen soles: $(ls /var/lib/xen-beta-copies | grep -cE "^($b71|$b73)-")"
for b in $b71 $b72 $b73; do vol "el motor de $b" active "$(systemctl is-active xen-motor@$b.service)"; done
p fora 71
p entra 72
p u
p correus 71
echo "== una alta nova"
sh "$here/obre.sh"
id places | grep -v '^[-x]' | sort >/run/b6-abans
p alta 74
xen-id altes tanca --fitxer /etc/xen-run/altes >/dev/null
b74=$(placa)
echo "  li toca $b74; a la carpeta hi ha: $(ls -A $v/$b74 | tr '\n' ' ')"
p avui 74
echo "== dia 30"
salta '+23 days'
systemctl start xen-id-copia.service
vol "la còpia diària" success "$(systemctl show -P Result xen-id-copia.service)"
vol "còpies de més de 10 dies" 0 "$(find /var/lib/xen-beta-copies -name '*.age' -mtime +10 | wc -l)"
vol "referències de 71 i 73 desades" 0 "$(cat /var/lib/xen-id/esborrats/* 2>/dev/null | grep -c "$r71\|$r73")"
adreca=prova71@; adreca=${adreca}assaig.test # sencera no pot ser en aquest fitxer
disc=$(lsblk -no pkname "$(findmnt -no SOURCE /)" | head -n 1)
al_disc() { # COM VOL: quantes vegades hi és cada cosa de 71
	sync
	echo 3 >/proc/sys/vm/drop_caches
	# A trossos, saltant els que són tot zeros: per a grep, una zona a zeros és una
	# sola línia de gigues, i es queda sense memòria.
	python3 - "/dev/$disc" "$adreca" "$r71" "$x71" "$x72" >/run/b6-disc <<'E'
import sys
que = [x.encode() for x in sys.argv[2:]]
n, zeros, cua = dict.fromkeys(que, 0), bytes(1 << 22), b""
with open(sys.argv[1], "rb", buffering=0) as d:
    while b := d.read(len(zeros)):
        if b == zeros:
            cua = b""
            continue
        for q in que:  # amb la cua del tros d'abans, per si en queda partit
            n[q] += (cua[len(cua) - min(len(cua), len(q) - 1):] + b).count(q)
        cua = b[-100:]
for q in que:  # el que no hi és no surt: així la comprovació de 72 vol dir alguna cosa
    if n[q]:
        print(n[q], q.decode())
E
	for x in "adreça:$adreca" "referència:$r71" "organisme:$x71"; do
		n=$(awk -v x="${x#*:}" '$2 == x {print $1}' /run/b6-disc)
		if [ -n "$2" ]; then vol "$1, ${x%%:*}" "$2" "${n:-0}"; else echo "  $1, ${x%%:*}: ${n:-0}"; fi
	done
	vol "i la cerca troba el que sí que hi és (72)" sí "$(grep -qF "$x72" /run/b6-disc && echo sí || echo no)"
}
echo "== què en queda als fitxers"
for x in "adreça:$adreca" "referència:$r71" "organisme:$x71"; do
	echo "  ${x%%:*}: $(grep -rlaF --exclude=xens.img -- "${x#*:}" /etc /home /opt /root /srv /tmp /usr/local /var 2>/dev/null | tr '\n' ' ')"
done
for x in "$adreca" "$r71" "$x71"; do journalctl --no-pager -o verbose | grep -F -- "$x" | grep -o '^ *[A-Z_]*=.\{0,60\}' | sort | uniq -c | sort -rn | head -n 4 | sed "s/$x/…/; s/^/  registre: /"; done
for x in "adreça:$adreca" "referència:$r71" "organisme:$x71"; do
	vol "al registre (journalctl, tots els camps), ${x%%:*}" 0 "$(journalctl --no-pager -a -o verbose | grep -cF -- "${x#*:}")"
	vol "a /var/log, també als .gz, ${x%%:*}" 0 "$(find /var/log -type f ! -path '*/journal/*' -exec zgrep -aF -- "${x#*:}" {} + | wc -l)"
done
vol "i journalctl troba el que sí que hi és" sí "$(journalctl --no-pager -a -o verbose | grep -qF "xen@$b71.service" && echo sí || echo no)"
echo "== què en queda a tot el disc, també als blocs lliures"
al_disc "abans del fstrim" ""
fstrim -v / 2>&1 | sed 's/^/  /' # el que fa fstrim.timer cada setmana
al_disc "després del fstrim" 0
echo "  fstrim del disc dels comptes, amb l'aïllament de la tasca: $(systemd-run --quiet --wait --pipe -p ProtectSystem=strict -p "ReadWritePaths=/var/lib/xens /var/lib/xen-id" -p PrivateDevices=yes -p NoNewPrivileges=yes -p ProtectKernelTunables=yes fstrim -v /var/lib/xen-id 2>&1)"
systemctl is-enabled fstrim.timer | sed 's/^/  fstrim.timer: /'
systemctl --failed --no-legend --plain | sed 's/^/  fallida: /'
umount /opt/assaig/bustia
systemctl restart assaig-smtp
exit $mal
