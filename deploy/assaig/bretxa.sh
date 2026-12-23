#!/bin/sh
# 9xADN · simulacre de bretxa (docs/ops/04_bretxes.md). Com a root, a la màquina
# virtual, amb la beta instal·lada, les altes obertes i algun compte amb la
# sessió oberta:  sh bretxa.sh
# Fa servir les mateixes ordres que diu la pàgina.
set -u
[ "$(hostname)" = assaig ] || exit 1
altes=/etc/xen-run/altes
db=/var/lib/xen-id/comptes.db
host=$(sed -n 's/^XEN_HOST=//p' /etc/xen-run/e21.env | tail -n 1)
mal=0
t0=$(date +%s)
vol() { # QUÈ VOL HI-HA
	if [ "$2" = "$3" ]; then r=BÉ; else r="MAL (volia «$2»)"; mal=1; fi
	echo "  $r · $1: $3 · $(($(date +%s) - t0)) s"
}
web() { curl -sk --max-time 10 --resolve "$host:443:127.0.0.1" -o /dev/null -w '%{http_code}' "https://$host/beta"; }

vol "abans, altes" "altes: obertes" "$(xen-id altes estat --fitxer $altes)"
vol "abans, la web" 200 "$(web)"

xen-id altes tanca --fitxer $altes >/dev/null
vol "altes" "altes: tancades" "$(xen-id altes estat --fitxer $altes)"

systemctl stop caddy
vol "accés de fora" 000 "$(web)"
vol "el Xen #1 continua programat" active "$(systemctl is-active xen.timer)"

# La mateixa ordre que el pas 5 de la pàgina.
tanca() {
	systemd-run --wait --pipe --quiet -p User=xenid -p Group=xenid-sock -p StateDirectory=xen-id -p StateDirectoryMode=0700 -p LoadCredentialEncrypted=clau:/etc/credstore.encrypted/xen-id-clau /bin/sh -c 'exec /usr/local/bin/xen-id tanca-sessions --db /var/lib/xen-id/comptes.db --clau "$CREDENTIALS_DIRECTORY/clau"' 2>&1
}
surt=$(tanca)
echo "  $surt"
case "$surt" in "Sessions tancades: 0,"*) r="cap: obre una sessió abans" ;; "Sessions tancades: "*) r=sí ;; *) r=no ;; esac
vol "sessions tancades" sí "$r"
case "$(tanca)" in "Sessions tancades: 0,"*) r=sí ;; *) r=no ;; esac
vol "ja no en queda cap" sí "$r"
vol "la base verifica" sí "$(runuser -u xenid -- xen-id verifica --db $db >/dev/null 2>&1 && echo sí || echo no)"

systemctl start caddy
sleep 3
vol "torna la web" 200 "$(web)"
xen-beta-obre >/dev/null 2>&1
vol "tornen les altes" "altes: obertes" "$(xen-id altes estat --fitxer $altes)"
xen-id altes tanca --fitxer $altes >/dev/null
vol "i es deixen tancades" "altes: tancades" "$(xen-id altes estat --fitxer $altes)"
exit $mal
