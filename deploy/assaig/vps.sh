#!/bin/bash
# 9xADN · assaig del paquet de doble clic (deploy/beta-obre), tal com el fa servir
# beta.ps1. Com a root, a la màquina virtual preparada i sense la beta:
#
#   bash vps.sh CARPETA installa | obertura | desfes
#
# CARPETA té beta-vps.sh i beta.tar.gz, els que surten de fes-paquet.sh.
set -u
here=$(cd "$(dirname "$0")" && pwd)
cd "$1" || exit 1
[ "$(hostname)" = assaig ] || exit 1
cred=/etc/credstore.encrypted/xen-beta-github
v() { echo "-- $1"; bash beta-vps.sh "$1"; echo "   sortida $?"; }
amb() { echo "-- installa, $1"; printf '%s' "$2" | base64 -w0 | { cat; echo; } | bash beta-vps.sh installa 2>&1 | grep -v 'credential.secret' | tail -n "${3:-5}"; echo "   sortida ${PIPESTATUS[1]}"; }
quin() { # quin token hi ha desat
	t=$(systemd-creds decrypt --name=github-beta $cred - 2>/dev/null) || t=cap
	case "$t" in *SINTETICbeta*) echo "   desat: el de la beta" ;; *SINTETICxen1*) echo "   desat: EL DEL XEN #1" ;; *) echo "   desat: cap o un altre" ;; esac
}
bo=github_pat_SINTETICbeta0000000000000000
case "$2" in
installa)
	# Els tokens sintètics del Xen #1 han de tenir la forma d'un de veritat.
	cp -p /etc/credstore.encrypted/github-token /run/x1-bo
	printf 'github_pat_SINTETICxen10000000000000000' | systemd-creds encrypt --name=github-token - /etc/credstore.encrypted/github-token 2>/dev/null
	rm -f $cred /etc/xen-run/beta-privats
	v estat
	amb "sense token" ""
	amb "un que no té la forma" "ghp_classic"
	amb "el del Xen #1" github_pat_SINTETICxen10000000000000000
	quin
	touch /opt/assaig/estat/privat
	amb "un que veu un repo privat" $bo
	rm -f /opt/assaig/estat/privat
	touch /opt/assaig/estat/classic
	amb "un de clàssic amb permisos" $bo
	rm -f /opt/assaig/estat/classic
	[ -e /etc/systemd/system/xen-id.service.d/beta.conf ] && echo "   MAL: la beta s'ha instal·lat" || echo "   res no s'ha instal·lat"
	amb "el bo" $bo 18
	quin
	v estat
	amb "una segona vegada, amb una línia buida" "" 6
	amb "el del Xen #1, amb la beta en marxa" github_pat_SINTETICxen10000000000000000
	quin
	amb "un altre cop el bo" $bo 3
	quin
	v comprova
	;;
obertura)
	v prova
	echo "-- (es posa una política sintètica a l'app)"
	sh "$here/obre.sh" politica
	v prova
	systemctl list-timers --no-legend xen-beta-tanca.timer | awk '{print "   es tanca sol: " $1, $2, $3}'
	xen-id altes estat --fitxer /etc/xen-run/altes
	echo "-- passen els 45 minuts (s'engega ara la seva unitat)"
	systemctl start xen-beta-tanca.service
	sleep 2
	xen-id altes estat --fitxer /etc/xen-run/altes
	v obre
	v comprova
	v tanca
	xen-id altes estat --fitxer /etc/xen-run/altes
	;;
desfes)
	v desfes
	;;
esac
