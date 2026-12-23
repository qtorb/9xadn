#!/bin/bash
# 9xADN · guarda de la prova 2. Corre com a root el vespre del dia 24; cada 15 minuts fins que surt bé.
# Si el Xen no ha tornat del portàtil, reprèn el que s'ha quedat al VPS, fa el cicle del dia i engega l'app.
set -eu
. /etc/xen-run/xen-run.env
X=/usr/local/lib/xen-prova2/xen-run
p=$(runuser -u xen -- "$X" identitat --data "$XEN_DATA" --xen "$XEN_ID" | sed -n 's/^en pausa: //p')
systemctl enable --now xen-motor.service xen-api.service
if [ "$p" = sí ]; then
	runuser -u xen -- "$X" resume --data "$XEN_DATA" --xen "$XEN_ID" >/dev/null
	systemctl start xen.timer
	systemctl start xen.service || echo "guarda: el cicle d'avui ha fallat"
	echo "guarda: Xen represa al VPS"
else
	echo "guarda: el Xen no és en pausa"
fi
systemctl disable xen-prova2-guarda.timer 2>/dev/null || true
