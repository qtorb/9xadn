#!/bin/bash
# 9xADN · guarda de la prova 2. Corre com a root el vespre del dia 24; cada 15 minuts fins que surt bé.
# Si el Xen no ha tornat del portàtil, reprèn el que s'ha quedat al VPS, fa el cicle del dia i engega l'app.
set -euo pipefail
. /etc/xen-run/xen-run.env
X=/usr/local/lib/xen-prova2/xen-run
app=0
systemctl enable --now xen-motor.service xen-api.service || app=1 # el Xen va primer: es torna a mirar al final
p=$(runuser -u xen -- "$X" identitat --data "$XEN_DATA" --xen "$XEN_ID" | sed -n 's/^en pausa: //p')
case "$p" in
sí)
	runuser -u xen -- "$X" resume --data "$XEN_DATA" --xen "$XEN_ID" >/dev/null
	systemctl start xen.timer
	systemctl start xen.service || echo "guarda: el cicle d'avui ha fallat"
	echo "guarda: Xen represa al VPS"
	;;
no) echo "guarda: el Xen no és en pausa" ;;
*) echo "guarda: no sé si el Xen és en pausa"; exit 1 ;;
esac
[ $app = 0 ] || systemctl enable --now xen-motor.service xen-api.service
systemctl disable xen-prova2-guarda.timer
