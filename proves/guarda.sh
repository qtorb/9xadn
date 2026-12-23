#!/bin/bash
# 9xADN · guarda de la prova 2. Corre com a root, un sol cop, el vespre del dia 24.
# Si el Xen no ha tornat del portàtil, reprèn el que s'ha quedat al VPS, fa el cicle del dia i engega l'app.
set -eu
. /etc/xen-run/xen-run.env
X=/usr/local/lib/xen-prova2/xen-run
p=$(runuser -u xen -- "$X" identitat --data "$XEN_DATA" --xen "$XEN_ID" | sed -n 's/^en pausa: //p')
systemctl disable xen-prova2-guarda.timer 2>/dev/null || true
[ "$p" = sí ] || { echo "guarda: el Xen no és en pausa, res a fer"; exit 0; }
runuser -u xen -- "$X" resume --data "$XEN_DATA" --xen "$XEN_ID" >/dev/null
systemctl enable --now xen-motor.service xen-api.service
systemctl start xen.timer xen.service
echo "guarda: Xen represa al VPS"
