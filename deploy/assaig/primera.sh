#!/bin/sh
# 9xADN · assaig d'instal·lacions que no han de quedar, al servidor d'abans de la
# beta (B9). Com a root, a la màquina virtual:  sh primera.sh BINDIR
set -u
bindir=$(cd "$1" && pwd)
[ "$(hostname)" = assaig ] || exit 1
[ ! -e /var/lib/xen-beta/abans ] || { echo "la beta ja hi és" >&2; exit 1; }
foto() {
	find /etc/systemd/system /etc/xen-run /etc/caddy /usr/local /srv/xen-web -type f -o -type l | sort | xargs -d '\n' sha256sum 2>/dev/null
	nft list table inet xen_sortida | sed 's/packets [0-9]* bytes [0-9]*//'
	runuser -u xenid -- xen-id compte --db /var/lib/xen-id/comptes.db
	systemctl is-active xen-id xen-api caddy xen-motor xen-sortida xen.timer xen-id-copia.timer
	systemctl show -P MainPID xen-motor.service
	systemctl --failed --no-legend --plain
}
# El token de la beta, desat com ho fa token-beta.ps1.
printf 'github_pat_SINTETICbeta' | systemd-creds encrypt --name=github-beta - /etc/credstore.encrypted/xen-beta-github
foto >/run/foto-abans
echo "== el token del Xen #1 en lloc del de la beta"
cp -p /etc/credstore.encrypted/xen-beta-github /run/beta-bo
printf 'github_pat_SINTETICxen1' | systemd-creds encrypt --name=github-beta - /etc/credstore.encrypted/xen-beta-github
sh "$bindir/deploy/install-beta.sh" "$bindir" 2>&1 | tail -n 1
mv /run/beta-bo /etc/credstore.encrypted/xen-beta-github
foto | diff /run/foto-abans - && echo "  res no ha canviat"
echo "== un token que veu un repo privat"
touch /opt/assaig/estat/privat
sh "$bindir/deploy/install-beta.sh" "$bindir" 2>&1 | tail -n 2
rm -f /opt/assaig/estat/privat
foto | diff /run/foto-abans - && echo "  res no ha canviat"
echo "== un binari alterat"
rm -rf /root/dolent; cp -r "$bindir" /root/dolent
echo x >>/root/dolent/xen-id
sh /root/dolent/deploy/install-beta.sh /root/dolent 2>&1 | tail -n 1
foto | diff /run/foto-abans - && echo "  res no ha canviat"
echo "== falla al final: xen-api no s'engega"
cp "$bindir/xen-id" /root/dolent/xen-id
printf '#!/bin/sh\nexit 1\n' >/root/dolent/xen-api
(cd /root/dolent && sha256sum xen-run xen-motor xen-id xen-api deploy/* web-xen/* >SHA256SUMS)
sh /root/dolent/deploy/install-beta.sh /root/dolent 2>&1 | tail -n 6
foto | diff /run/foto-abans - && echo "  tot és com abans"
rm -rf /root/dolent
# L'xen-id d'abans, amb la base que ja ha obert el de la beta (S27).
python3 "$(dirname "$0")/prova.py" admin
runuser -u xenid -- xen-id verifica --db /var/lib/xen-id/comptes.db | sed 's/^/  /'
