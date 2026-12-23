#!/bin/bash
# 9xADN · assaig de l'actualització d'un doble clic (deploy/beta-obre, pas
# «actualitza»). Com a root, a la màquina virtual, amb la versió d'abans
# instal·lada i comptes a dins:  bash actualitza.sh CARPETA N…
#
# CARPETA té beta-vps.sh i beta.tar.gz; N són els comptes que ja hi havia. Fa les
# mateixes ordres que beta.ps1, en el mateix ordre: estat, installa amb una línia
# buida, revisa i prova. Mai no escriu cap token.
set -u
here=$(cd "$(dirname "$0")" && pwd)
[ "$(hostname)" = assaig ] || exit 1
cd "$1" || exit 1
shift
mal=0
vol() { if [ "$2" = "$3" ]; then echo "  bé: $1 ($3)"; else echo "  MAL: $1: esperava $2 i és $3"; mal=1; fi; }
p() { python3 "$here/prova.py" "$@"; }
cred=/etc/credstore.encrypted/xen-beta-github
v=/var/lib/xens
comptes() { runuser -u xenid -- xen-id places --db /var/lib/xen-id/comptes.db | sort | tr '\n' ' '; }
organismes() { for d in $v/b*/*/trajectory.json; do sha256sum "$d"; done; }
xen1() { sha256sum /usr/local/bin/xen-run /usr/local/bin/xen-motor /etc/systemd/system/xen.service /etc/systemd/system/xen.timer 2>/dev/null; systemctl show -P MainPID -P ActiveEnterTimestamp xen-motor.service; }
echo "== abans"
c0=$(comptes); o0=$(organismes); t0=$(sha256sum <$cred); x0=$(xen1); b0=$(uptime -s)
echo "  comptes: $c0"
echo "== GitHub no respon quan es mira el token"
systemctl stop assaig-github
vol "ho diu, i no demana cap token: beta.ps1 s'atura" TOKEN-FALLA "$(bash beta-vps.sh estat)"
systemctl start assaig-github; sleep 2
echo "== un doble clic a 1-ACTUALITZA-I-PROVA"
s=$(date +%s)
vol "estat: hi ha token, i no obre cap quadre" TOKEN-SI "$(bash beta-vps.sh estat)"
echo "-- installa"; echo | bash beta-vps.sh installa 2>&1; vol "installa" 0 "${PIPESTATUS[1]}"
vol "les altes, tancades" "altes: tancades" "$(xen-id altes estat --fitxer /etc/xen-run/altes)"
echo "-- revisa"; bash beta-vps.sh revisa 2>&1; vol "revisa" 0 $?
sh "$here/obre.sh" politica # l'assaig no té sortida: la política de veritat no hi respon
echo "-- prova"; bash beta-vps.sh prova 2>&1; vol "prova" 0 $?
echo "  ha trigat $(($(date +%s) - s)) segons en aquesta màquina, que és lenta"
echo "== després"
vol "els mateixos comptes i places" "$c0" "$(comptes)"
[ "$o0" = "$(organismes)" ] && r=sí || r=no; vol "els organismes són iguals, byte a byte" sí $r
[ "$t0" = "$(sha256sum <$cred)" ] && r=sí || r=no; vol "el token desat és el mateix fitxer" sí $r
[ "$x0" = "$(xen1)" ] && r=sí || r=no; vol "el Xen #1 és com abans, i el motor no s'ha reiniciat" sí $r
[ "$b0" = "$(uptime -s)" ] && r=sí || r=no; vol "el servidor no s'ha reiniciat" sí $r
vol "les altes, obertes" "altes: obertes" "$(xen-id altes estat --fitxer /etc/xen-run/altes)"
for n in "$@"; do p entra "$n"; p avui "$n"; p exporta "$n"; done
p u
vol "cap servei fallat" "" "$(systemctl --failed --no-legend --plain | awk '{print $1}' | tr '\n' ' ')"
vol "el token no surt al registre" 0 "$(journalctl --no-pager -a -b | grep -c 'github_pat_')"
exit $mal
