#!/bin/sh
# 9xADN · instal·la xen-run i el seu servei al VPS (B5, encàrrec 10; runbook
# docs/ops/01 §10). Es pot tornar a executar: no duplica res, no sobreescriu
# mai /etc/xen-run/xen-run.env i no activa el temporitzador (això es fa a mà
# després del primer cicle, pas 7 del runbook).
#
#   sudo sh deploy/install.sh ./xen-run <SHA-256 esperat>
set -eu

bin=${1:?ús: install.sh XEN_RUN SHA256}
want=${2:?ús: install.sh XEN_RUN SHA256}
here=$(cd "$(dirname "$0")" && pwd)

[ "$(id -u)" -eq 0 ] || { echo "install.sh: cal sudo" >&2; exit 1; }

# 1. El binari, només si el SHA-256 coincideix.
got=$(sha256sum "$bin" | cut -d' ' -f1)
if [ "$got" != "$want" ]; then
	echo "install.sh: el SHA-256 no coincideix ($got): no s'instal·la res" >&2
	exit 1
fi
install -m 0755 -o root -g root "$bin" /usr/local/bin/xen-run

# 2. L'usuari xen i la configuració (ja els crea el runbook §6; aquí només si falten).
if ! id xen >/dev/null 2>&1; then
	useradd --system --user-group --home-dir /var/lib/xen --no-create-home --shell /usr/sbin/nologin xen
fi
install -d -m 0755 -o root -g root /etc/xen-run
if [ ! -e /etc/xen-run/xen-run.env ]; then
	install -m 0644 -o root -g root "$here/xen-run.env" /etc/xen-run/xen-run.env
fi
XEN_DATA=$(sed -n 's/^XEN_DATA=//p' /etc/xen-run/xen-run.env | tail -n 1)
case "$XEN_DATA" in
/*) ;;
*) echo "install.sh: XEN_DATA ha de ser un camí absolut" >&2; exit 1 ;;
esac
case "$XEN_DATA" in
*[!A-Za-z0-9/._-]*) echo "install.sh: XEN_DATA té caràcters no admesos" >&2; exit 1 ;;
esac
install -d -m 0700 -o xen -g xen "$XEN_DATA"

# 3. Les unitats, i ReadWritePaths = XEN_DATA en un fitxer d'ampliació.
install -m 0644 -o root -g root "$here/xen.service" /etc/systemd/system/xen.service
install -m 0644 -o root -g root "$here/xen.timer" /etc/systemd/system/xen.timer
install -d -m 0755 -o root -g root /etc/systemd/system/xen.service.d
printf '[Service]\nReadWritePaths=%s\n' "$XEN_DATA" >/etc/systemd/system/xen.service.d/data.conf
chmod 0644 /etc/systemd/system/xen.service.d/data.conf
systemctl daemon-reload

# 4. Comprovacions.
systemd-analyze verify /etc/systemd/system/xen.service /etc/systemd/system/xen.timer
systemd-analyze security --no-pager xen.service | tail -n 1
echo "xen-run $(sha256sum /usr/local/bin/xen-run | cut -d' ' -f1) instal·lat; XEN_DATA=$XEN_DATA"
if ! grep -q '^XEN_ID=..*' /etc/xen-run/xen-run.env; then
	echo "Falta XEN_ID a /etc/xen-run/xen-run.env: crea el Xen (runbook §10, pas 6) i posa-l'hi."
fi
echo "El temporitzador NO s'ha activat. Després del primer cicle a mà: sudo systemctl enable --now xen.timer"
