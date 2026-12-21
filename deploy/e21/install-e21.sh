#!/bin/sh
# 9xADN · instal·la l'E21 al VPS (doc 25 §4, runbook docs/ops/02_e21.md).
#
#   sudo sh deploy/e21/install-e21.sh a BINDIR SUMS   # E21a: motor, avisos, tallafoc
#   sudo sh deploy/e21/install-e21.sh b BINDIR SUMS   # E21b: xen-id, xen-api, Caddy
#
# BINDIR és la carpeta que es porta de l'ordinador (runbook 02 §1): els
# binaris per a linux/amd64, aquest script i la resta de deploy/e21 a
# BINDIR/deploy, i l'app a BINDIR/web-xen. SUMS és el seu SHA256SUMS, que
# Albert ha comprovat amb el de l'ordinador. No s'instal·la res si un fitxer
# no hi coincideix, o si a deploy/ o a web-xen/ n'hi ha un que no hi és.
#
# Es pot tornar a executar: no duplica usuaris, no sobreescriu mai
# /etc/xen-run/e21.env ni el Caddyfile d'un altre domini sense deixar-ne
# còpia, i no activa ni engega res: això es fa a mà, pas a pas, al runbook.
set -eu

fase=${1:?ús: install-e21.sh a|b BINDIR SUMS}
bindir=${2:?ús: install-e21.sh a|b BINDIR SUMS}
sums=${3:?ús: install-e21.sh a|b BINDIR SUMS}
here=$(cd "$(dirname "$0")" && pwd)

[ "$(id -u)" -eq 0 ] || { echo "install-e21.sh: cal sudo" >&2; exit 1; }
case "$fase" in
a | b) ;;
*) echo "install-e21.sh: la fase és a o b" >&2; exit 1 ;;
esac

falla() {
	echo "install-e21.sh: $*" >&2
	exit 1
}

# comprova NOM: el SHA-256 de BINDIR/NOM és el de SUMS.
comprova() {
	want=$(awk -v n="$1" '$2 == n || $2 == "*" n { print $1 }' "$sums")
	[ -n "$want" ] || falla "$1 no és a $sums"
	got=$(sha256sum "$bindir/$1" | cut -d' ' -f1)
	[ "$got" = "$want" ] || falla "el SHA-256 de $1 no coincideix ($got): no s'instal·la res"
}

# binari NOM: el torna a comprovar i l'instal·la a /usr/local/bin.
binari() {
	comprova "$1"
	install -m 0755 -o root -g root "$bindir/$1" "/usr/local/bin/$1"
	echo "$1 $got"
}

# Abans d'instal·lar res: aquest script és a BINDIR/deploy, i tots els fitxers
# de deploy/ (unitats i scripts que corren com a root), els binaris de la fase
# i, a la fase b, l'app tenen el SHA-256 de SUMS.
[ "$here" = "$(cd "$bindir" && pwd)/deploy" ] || falla "aquest script ha de ser a BINDIR/deploy"
for f in "$bindir"/deploy/* "$bindir"/deploy/.[!.]*; do
	[ -e "$f" ] || continue
	[ -f "$f" ] || falla "$f no és un fitxer"
	comprova "deploy/${f##*/}"
done
if [ "$fase" = a ]; then
	for b in xen-id xen-motor; do comprova "$b"; done
else
	for b in xen-id xen-api; do comprova "$b"; done
	[ -f "$bindir/web-xen/index.html" ] || falla "falta l'app a $bindir/web-xen"
	for f in "$bindir"/web-xen/* "$bindir"/web-xen/.[!.]*; do
		[ -e "$f" ] || continue
		[ -f "$f" ] || falla "$f no és un fitxer"
		comprova "web-xen/${f##*/}"
	done
fi

grup() {
	getent group "$1" >/dev/null || groupadd --system "$1"
}

# usuari NOM GRUP CASA
usuari() {
	if ! id "$1" >/dev/null 2>&1; then
		useradd --system --gid "$2" --home-dir "$3" --no-create-home --shell /usr/sbin/nologin "$1"
	fi
}

unitat() {
	install -m 0644 -o root -g root "$here/$1" "/etc/systemd/system/$1"
}

# ampliacio UNITAT FITXER ORIGEN
ampliacio() {
	install -d -m 0755 -o root -g root "/etc/systemd/system/$1.d"
	install -m 0644 -o root -g root "$here/$3" "/etc/systemd/system/$1.d/$2"
}

script() {
	install -m 0755 -o root -g root "$here/$1" "/usr/local/sbin/$1"
}

# valor NOM: el valor de NOM a e21.env (l'última línia).
valor() {
	sed -n "s/^$1=//p" /etc/xen-run/e21.env | tail -n 1
}

# Comú a les dues fases: la configuració i els avisos per correu.
install -d -m 0755 -o root -g root /etc/xen-run
if [ ! -e /etc/xen-run/e21.env ]; then
	install -m 0644 -o root -g root "$here/e21.env" /etc/xen-run/e21.env
	echo "S'ha creat /etc/xen-run/e21.env buit: omple'l (runbook 02 §2) i torna a executar."
	exit 0
fi
[ -e /etc/xen-run/xen-run.env ] || falla "falta /etc/xen-run/xen-run.env (runbook 01 §10)"
for v in XEN_ALERTA SMTP_HOST SMTP_USUARI SMTP_DE; do
	[ -n "$(valor "$v")" ] || falla "falta $v a /etc/xen-run/e21.env"
done
[ -e /etc/credstore.encrypted/xen-id-smtp ] || falla "falta la credencial xen-id-smtp (runbook 02 §3, pas 1)"
grup xenid-sock
usuari xenid xenid-sock /var/lib/xen-id
binari xen-id
unitat xen-avis@.service
ampliacio xen.service avis.conf xen-avis.conf
ampliacio xen-export.service avis.conf xen-avis.conf

if [ "$fase" = a ]; then
	# E21a: xen-motor sense cap port, el tallafoc de sortida i els registres.
	XEN_DATA=$(sed -n 's/^XEN_DATA=//p' /etc/xen-run/xen-run.env | tail -n 1)
	case "$XEN_DATA" in
	/*) ;;
	*) falla "XEN_DATA ha de ser un camí absolut" ;;
	esac
	case "$XEN_DATA" in
	*[!A-Za-z0-9/._-]*) falla "XEN_DATA té caràcters no admesos" ;;
	esac
	id xen >/dev/null 2>&1 || falla "falta l'usuari xen (runbook 01 §6)"
	id copia >/dev/null 2>&1 || falla "falta l'usuari copia (runbook 01 §7)"
	grup xen-motor
	binari xen-motor
	unitat xen-motor.service
	install -d -m 0755 -o root -g root /etc/systemd/system/xen-motor.service.d
	printf '[Service]\nReadWritePaths=%s\n' "$XEN_DATA" >/etc/systemd/system/xen-motor.service.d/data.conf
	chmod 0644 /etc/systemd/system/xen-motor.service.d/data.conf

	install -d -m 0755 -o root -g root /etc/xen-run/xen-sortida.d
	install -m 0644 -o root -g root "$here/xen-sortida.nft" /etc/xen-run/xen-sortida.nft
	unitat xen-sortida.service
	ampliacio xen.service sortida.conf xen-sortida.conf
	nft -c -f /etc/xen-run/xen-sortida.nft

	install -d -m 0755 -o root -g root /etc/systemd/journald.conf.d
	install -m 0644 -o root -g root "$here/journald-90dies.conf" /etc/systemd/journald.conf.d/9xadn-90dies.conf

	systemctl daemon-reload
	systemd-analyze verify /etc/systemd/system/xen-motor.service /etc/systemd/system/xen-sortida.service
	systemd-analyze security --no-pager xen-motor.service | tail -n 1
	echo "E21a instal·lada. Res no s'ha engegat: segueix el runbook 02 §3."
	exit 0
fi

# E21b: xen-id, xen-api, Caddy, la còpia dels comptes, el certificat i security.txt.
XEN_HOST=$(valor XEN_HOST)
CONTACTE=$(valor SEGURETAT_CONTACTE)
case "$XEN_HOST" in
"" | *[!a-z0-9.-]* | .* | *. | *..*) falla "XEN_HOST ha de ser un domini en minúscules" ;;
esac
case "$CONTACTE" in
*@*.*) ;;
*) falla "SEGURETAT_CONTACTE ha de ser una adreça de correu" ;;
esac
case "$CONTACTE" in
*[!A-Za-z0-9@._+-]*) falla "SEGURETAT_CONTACTE té caràcters no admesos" ;;
esac
case "$(valor AGE_DESTINATARI)" in
age1*) ;;
*) falla "AGE_DESTINATARI ha de ser una clau pública age1..." ;;
esac
[ "$(valor XEN_ORIGEN)" = "https://$XEN_HOST" ] || falla "XEN_ORIGEN ha de ser https://$XEN_HOST"
[ -e /etc/credstore.encrypted/xen-id-clau ] || falla "falta la credencial xen-id-clau (runbook 02 §4, pas 3)"
command -v age >/dev/null || falla "falta age (sudo apt install age)"
id caddy >/dev/null 2>&1 || falla "falta Caddy (sudo apt install caddy, runbook 02 §4)"
systemctl is-active --quiet xen-motor.service || falla "xen-motor no funciona: primer l'E21a"

grup xenapi-sock
usuari xenapi xenapi-sock /nonexistent
binari xen-api
unitat xen-id.service
unitat xen-api.service
unitat xen-id-copia.service
unitat xen-id-copia.timer
unitat xen-certificat.service
unitat xen-certificat.timer
script xen-id-copia
script xen-certificat
script xen-copia-envia
ampliacio caddy.service 9xadn.conf caddy-xen.conf
install -m 0644 -o root -g root "$here/xen-sortida-caddy.nft" /etc/xen-run/xen-sortida.d/caddy.nft
nft -c -f /etc/xen-run/xen-sortida.nft

# El Caddyfile i security.txt, amb el domini i l'adreça ja comprovats.
if [ -e /etc/caddy/Caddyfile ] && ! grep -q '^# 9xADN' /etc/caddy/Caddyfile; then
	cp -p /etc/caddy/Caddyfile /etc/caddy/Caddyfile.abans-9xadn
fi
sed "s/@HOST@/$XEN_HOST/g" "$here/Caddyfile.in" >/etc/caddy/Caddyfile.nou
chmod 0644 /etc/caddy/Caddyfile.nou
caddy validate --adapter caddyfile --config /etc/caddy/Caddyfile.nou
mv -f /etc/caddy/Caddyfile.nou /etc/caddy/Caddyfile
install -d -m 0755 -o root -g root /srv/xen-web /srv/xen-web/app /srv/xen-web/.well-known
for f in "$bindir"/web-xen/*; do
	install -m 0644 -o root -g root "$f" "/srv/xen-web/app/${f##*/}"
done
caduca=$(date -u -d '+365 days' +%Y-%m-%dT00:00:00Z)
sed -e "s/@HOST@/$XEN_HOST/g" -e "s/@CONTACTE@/$CONTACTE/g" -e "s/@CADUCA@/$caduca/g" \
	"$here/security.txt.in" >/srv/xen-web/.well-known/security.txt
chmod 0644 /srv/xen-web/.well-known/security.txt

systemctl daemon-reload
systemd-analyze verify /etc/systemd/system/xen-id.service /etc/systemd/system/xen-api.service \
	/etc/systemd/system/xen-id-copia.timer /etc/systemd/system/xen-certificat.timer
for u in xen-id xen-api; do
	systemd-analyze security --no-pager "$u.service" | tail -n 1
done
echo "E21b instal·lada; security.txt caduca el $caduca. Res no s'ha engegat: segueix el runbook 02 §4."
