#!/bin/sh
# 9xADN · instal·la la beta amb compte (doc 33 de docs/tech, B9; runbook
# docs/ops/05_beta.md). Un sol guió, que es pot repetir:
#
#   sudo sh BINDIR/deploy/install-beta.sh BINDIR
#
# BINDIR és la carpeta de paquet.sh, amb el seu SHA256SUMS, que Albert ha
# comprovat amb l'empremta de l'ordinador. Demana l'E21 (a i b) instal·lat.
#
# - Primer ho comprova tot. Si falta res, no toca res.
# - Si falla a mig fer, es desfà sol (xen-beta-desfes) i torna a comprovar el
#   Xen #1.
# - Cap plaça no canvia de mans (S22): si una plaça té res a dins i cap compte
#   no la té, no s'instal·la.
# - El Xen #1 no canvia: ni els seus binaris, ni les seves unitats, ni el seu
#   motor, que no es reinicia. Es compara abans i després.
# - Acaba sempre amb les altes tancades. No les obre mai.
set -eu
umask 022

bindir=$(cd "${1:?ús: install-beta.sh BINDIR}" && pwd)
here=$(cd "$(dirname "$0")" && pwd)
sums=$bindir/SHA256SUMS
estat=/var/lib/xen-beta      # còpies per desfer (0700)
lib=/usr/local/lib/xen-beta  # binaris de les places
unitats=/etc/systemd/system
imatge=/var/lib/xens.img     # volum de les places
volum=/var/lib/xens
mida_mib=6144                # del volum
quota_kib=102400             # de cada plaça (100 MiB)
quota_fitxers=20000
uid_base=60100               # xen-bNN és uid_base+NN; el tallafoc diu 60101-60150
altes=/etc/xen-run/altes

falla() {
	echo "install-beta.sh: $*" >&2
	exit 1
}
diu() { echo "· $*"; }

[ "$(id -u)" -eq 0 ] || falla "cal sudo"
places=$(seq -f 'b%02g' 1 50)

# --- 1. Comprovacions: fins a «2.» no es toca res ---------------------------

comprova() {
	want=$(awk -v n="$1" '$2 == n || $2 == "*" n { print $1 }' "$sums")
	[ -n "$want" ] || falla "$1 no és a SHA256SUMS"
	got=$(sha256sum "$bindir/$1" | cut -d' ' -f1)
	[ "$got" = "$want" ] || falla "el SHA-256 de $1 no coincideix: no s'instal·la res"
}
[ -f "$sums" ] || falla "falta $sums"
[ "$here" = "$bindir/deploy" ] || falla "aquest script ha de ser a BINDIR/deploy"
for b in xen-run xen-motor xen-id xen-api; do comprova "$b"; done
[ -f "$bindir/web-xen/index.html" ] && [ -f "$bindir/web-xen/beta.html" ] || falla "falta l'app a $bindir/web-xen"
for d in deploy web-xen; do
	for f in "$bindir/$d"/* "$bindir/$d"/.[!.]*; do
		[ -e "$f" ] || continue
		[ -f "$f" ] && [ ! -L "$f" ] || falla "$f no és un fitxer"
		comprova "$d/${f##*/}"
	done
done

for o in age flock fstrim setquota quotaon mkfs.ext4 nft caddy curl runuser systemd-creds openssl; do
	command -v "$o" >/dev/null || falla "falta l'ordre $o (runbook 05 §1)"
done
modprobe quota_v2 2>/dev/null || falla "aquest nucli no té quotes de disc (mòdul quota_v2, runbook 05 §1)"
# Amb la beta ja instal·lada, tornar-la a instal·lar és la manera d'arreglar un
# xen-id, un xen-api o un Caddy que no s'engega: només es demana la resta.
cal="xen-motor xen-sortida"
[ -e "$unitats/xen-id.service.d/beta.conf" ] || cal="$cal xen-id xen-api caddy"
for u in $cal; do
	systemctl is-active --quiet "$u.service" || falla "$u no funciona: primer l'E21 (runbook 02)"
done
! systemctl is-active --quiet xen.service || falla "el Xen #1 fa el seu cicle ara mateix: torna-ho a provar d'aquí a uns minuts"
[ -e /etc/credstore.encrypted/xen-id-smtp ] || falla "falta la credencial xen-id-smtp"
id copia >/dev/null 2>&1 || falla "falta l'usuari copia (runbook 01 §7)"
[ -f "$unitats/xen-id-copia.service" ] && [ -f "$unitats/xen-avis@.service" ] || falla "falten unitats de l'E21"
for g in xenapi xenid; do id "$g" >/dev/null 2>&1 || falla "falta l'usuari $g"; done
valor() { sed -n "s/^$1=//p" /etc/xen-run/e21.env | tail -n 1; }
host=$(valor XEN_HOST)
compte=$(valor XEN_COMPTE)
origen=$(valor XEN_ORIGEN)
case "$host" in
"" | *[!a-z0-9.-]* | .* | *. | *..*) falla "XEN_HOST ha de ser un domini en minúscules" ;;
esac
[ "$origen" = "https://$host" ] || falla "XEN_ORIGEN ha de ser https://$host"
case "$compte" in
*[!0-9a-f]*) falla "XEN_COMPTE no és una referència de compte" ;;
esac
[ ${#compte} -eq 16 ] || falla "XEN_COMPTE no és una referència de compte (xen-id compte)"
[ -f /var/lib/xen-id/comptes.db ] || falla "falta la base de comptes"
case "$(valor AGE_DESTINATARI)" in
age1*) ;;
*) falla "AGE_DESTINATARI ha de ser una clau pública age1..." ;;
esac
[ -S /run/xen-motor/motor.sock ] || falla "el motor del Xen #1 no té el socket"

# Cada UID de l'interval és lliure o ja és de la seva plaça.
for p in $places; do
	n=${p#b}
	uid=$((uid_base + ${n#0}))
	for taula in passwd group; do
		nom=$(getent "$taula" "$uid" | cut -d: -f1)
		[ -z "$nom" ] || [ "$nom" = "xen-$p" ] || falla "l'UID o GID $uid ja és de $nom"
	done
	nom=$(getent passwd "xen-$p" | cut -d: -f3)
	[ -z "$nom" ] || [ "$nom" = "$uid" ] || falla "xen-$p ja existeix amb un altre UID"
done
if [ ! -e "$imatge" ]; then
	lliure=$(df -Pm /var/lib | awk 'NR == 2 { print $4 }')
	[ "$lliure" -ge $((mida_mib + 4096)) ] || falla "calen $((mida_mib + 4096)) MiB lliures a /var/lib i n'hi ha $lliure"
fi
sh "$here/xen-beta-token"

# places BINARI: la plaça de cada compte, una per línia («-» si no en té cap).
# Mira una còpia, feta amb el binari instal·lat: aquí encara no es toca la base.
# El binari nou s'ha de poder executar com a xenid, i la carpeta d'Albert no.
eina=$(mktemp -d /run/xen-beta.XXXXXX)
# La còpia va en memòria i no al disc, i només xenid i root la poden llegir (S34).
clar=$(mktemp -d /run/xen-beta-clar.XXXXXX)
idb=$clar/copia-beta.db
neteja_eina() { rm -rf "${eina:?}" "${clar:?}"; }
trap neteja_eina EXIT
chmod 0755 "$eina"
chown xenid "$clar"
install -m 0755 "$bindir/xen-id" "$eina/xen-id"
places_de() {
	rm -f "$idb" "$idb-wal" "$idb-shm"
	runuser -u xenid -- /usr/local/bin/xen-id copia --db /var/lib/xen-id/comptes.db --out "$idb" >/dev/null &&
		runuser -u xenid -- "$1" places --db "$idb"
}
ocupades=$(places_de "$eina/xen-id") || falla "no es pot llegir quines places són ocupades"
# Amb algú més que Albert, el xen-id instal·lat ha de conèixer les places: és on
# es torna si això falla. Un que no les coneix les ha pogut esborrar (S22).
if [ "$(echo "$ocupades" | wc -l)" -gt 1 ] || echo "$ocupades" | grep -q '^b'; then
	places_de /usr/local/bin/xen-id >/dev/null 2>&1 ||
		falla "hi ha comptes de més i el xen-id instal·lat no coneix les places: mira-ho abans de continuar (runbook 05 §6)"
fi
neteja_eina
trap - EXIT
diu "comprovacions fetes"

# --- 2. Còpia per desfer -----------------------------------------------------

# xen1: l'empremta de tot el que és del Xen #1, i el procés del seu motor.
xen1() {
	find /usr/local/bin/xen-run /usr/local/bin/xen-motor /etc/xen-run/xen-run.env /etc/xen-run/e21.env \
		"$unitats"/xen.service "$unitats"/xen.service.d "$unitats"/xen.timer "$unitats"/xen.timer.d \
		"$unitats"/xen-motor.service "$unitats"/xen-motor.service.d \
		"$unitats"/xen-export.service "$unitats"/xen-export.service.d "$unitats"/xen-export.timer \
		-type f 2>/dev/null | sort | xargs -d '\n' sha256sum
	systemctl show xen-motor.service -p MainPID -p InvocationID
	systemctl is-active xen.timer || true
	systemctl is-enabled xen.timer || true
}

install -d -m 0700 -o root -g root "$estat"
# Si la màquina es va aturar a mig instal·lar, hi queda una base de comptes.
rm -f "$estat"/*/comptes.db
abans_xen1=$(xen1)
copia=$estat/$(date -u +%Y%m%dT%H%M%SZ)
mkdir -m 0700 "$copia"
: >"$copia/nous"
: >"$copia/hi-ha"
gestionats() {
	printf '%s\n' /usr/local/bin/xen-id /usr/local/bin/xen-api "$lib" \
		/usr/local/sbin/xen-beta-token /usr/local/sbin/xen-beta-desfes /usr/local/sbin/xen-beta-copia /usr/local/sbin/xen-beta-obre /usr/local/sbin/xen-beta-esborra /usr/local/sbin/xen-obre \
		"$unitats/xen-motor@.service" "$unitats/xen@.service" "$unitats/xen@.timer" \
		"$unitats/xen-neix@.service" "$unitats/xen-neix@.path" \
		"$unitats/xen-beta-esborra.service" "$unitats/xen-beta-esborra.path" "$unitats/xen-beta-esborra.timer" \
		"$unitats/xen-beta.slice" "$unitats/var-lib-xens.mount" \
		"$unitats/xen-api.service.d/beta.conf" "$unitats/xen-id.service.d/beta.conf" \
		"$unitats/xen-correu.service" "$unitats/xen-avis@.service.d/beta.conf" "$unitats/caddy.service.d/beta.conf" \
		"$unitats/xen-id-copia.service.d/beta.conf" "$unitats/xen-id-copia.timer.d/beta.conf" \
		/etc/xen-run/beta.env /etc/xen-run/places.llista /etc/xen-run/places-motors.llista \
		/etc/xen-run/xen-sortida.d/beta.nft /etc/caddy/Caddyfile /srv/xen-web/app
	for p in $places; do echo "$unitats/xen@$p.timer.d"; done
}
gestionats | while read -r f; do
	if [ -e "$f" ]; then echo "$f" >>"$copia/hi-ha"; else echo "$f" >>"$copia/nous"; fi
done
tar -cpf "$copia/fitxers.tar" -P -T "$copia/hi-ha"
if systemctl is-enabled --quiet xen-motor@b01.service 2>/dev/null; then : >"$copia/amb-places"; fi

acabat=
surt() {
	codi=$?
	trap - EXIT INT TERM HUP
	[ -z "$acabat" ] || exit "$codi"
	echo "install-beta.sh: ha fallat; es desfà" >&2
	exec 9>&- # xen-beta-desfes agafa el mateix pany
	sh "$here/xen-beta-desfes" "$copia" || echo "install-beta.sh: NO S'HA POGUT DESFER DEL TOT: mira el missatge de dalt" >&2
	rm -f "$copia/comptes.db"
	rm -rf "${clar:?}"
	if [ "$(xen1)" = "$abans_xen1" ]; then
		echo "install-beta.sh: el Xen #1 és com abans" >&2
	else
		echo "install-beta.sh: ATENCIÓ: el Xen #1 HA CANVIAT" >&2
	fi
	[ "$codi" -ne 0 ] || codi=1
	exit "$codi"
}
trap surt EXIT
trap 'exit 130' INT TERM HUP

# Des d'aquí i fins al final, cap alta, i la tasca que buida places (B6) aturada:
# si es talla a mig fer, la primera passada de després ho acaba.
rm -f "$altes"
systemctl stop xen-beta-esborra.path xen-beta-esborra.timer xen-beta-esborra.service 2>/dev/null || true
# El pany de les places, el mateix que agafen aquella tasca i xen-beta-desfes.
install -d -m 0700 -o root -g root /var/lib/xen-beta-esborra
exec 9>/var/lib/xen-beta-esborra/pany
flock -w 600 9 || falla "una altra tasca té agafades les places: torna-ho a provar d'aquí a uns minuts"

# --- 3. Usuaris, volum i carpetes --------------------------------------------

getent group xen-motors >/dev/null || groupadd --system xen-motors
for p in $places; do
	n=${p#b}
	uid=$((uid_base + ${n#0}))
	getent group "xen-$p" >/dev/null || groupadd --gid "$uid" "xen-$p"
	id "xen-$p" >/dev/null 2>&1 ||
		useradd -K UID_MIN=60101 -K UID_MAX=60150 --uid "$uid" --gid "$uid" --home-dir /nonexistent --no-create-home --shell /usr/sbin/nologin "xen-$p"
done

# S23: qui envia els correus, i la cua que comparteix amb xen-id. La clau de la
# cua és només seva: la de xen-id també xifra els TOTP.
getent group xencorreu >/dev/null || groupadd --system xencorreu
id xencorreu >/dev/null 2>&1 ||
	useradd --system --gid xencorreu --home-dir /nonexistent --no-create-home --shell /usr/sbin/nologin xencorreu
install -d -m 2770 -o xenid -g xencorreu /var/lib/xen-cua
if [ ! -e /etc/credstore.encrypted/xen-cua-clau ]; then
	openssl rand -hex 32 | systemd-creds encrypt --name=cua-clau - /etc/credstore.encrypted/xen-cua-clau
fi
install -d -m 0700 -o root -g root /var/lib/xen-beta-copies

if [ ! -e "$imatge" ]; then
	diu "volum de les places: $mida_mib MiB"
	rm -f "$imatge.nou"
	(umask 077 && fallocate -l "${mida_mib}MiB" "$imatge.nou")
	mkfs.ext4 -q -F -m 1 -O quota -E quotatype=usrquota -L xens "$imatge.nou"
	mv "$imatge.nou" "$imatge"
fi

unitat() { install -m 0644 -o root -g root "$here/$1" "$unitats/$1"; }
for u in xen-motor@.service xen@.service xen@.timer xen-neix@.service xen-neix@.path xen-beta.slice var-lib-xens.mount xen-correu.service xen-beta-esborra.service xen-beta-esborra.path xen-beta-esborra.timer; do unitat "$u"; done
for s in xen-api xen-id; do
	install -d -m 0755 -o root -g root "$unitats/$s.service.d"
	install -m 0644 -o root -g root "$here/$s-beta.conf" "$unitats/$s.service.d/beta.conf"
done
for x in xen-avis@.service:xen-avis-beta.conf caddy.service:xen-caddy-beta.conf xen-id-copia.service:xen-id-copia-beta.conf xen-id-copia.timer:xen-id-copia-timer-beta.conf; do
	install -d -m 0755 -o root -g root "$unitats/${x%%:*}.d"
	install -m 0644 -o root -g root "$here/${x#*:}" "$unitats/${x%%:*}.d/beta.conf"
done
i=0
for p in $places; do
	# 50 cicles entre les 05:00:00 i les 06:57:36 UTC, un cada 2 min 24 s.
	s=$((5 * 3600 + i * 144))
	i=$((i + 1))
	install -d -m 0755 -o root -g root "$unitats/xen@$p.timer.d"
	printf '[Timer]\nOnCalendar=*-*-* %02d:%02d:%02d UTC\n' $((s / 3600)) $((s % 3600 / 60)) $((s % 60)) >"$unitats/xen@$p.timer.d/hora.conf"
done
install -d -m 0755 "$volum"
systemctl daemon-reload
# Els avisos que van arribar al límit tornen a comptar des de zero.
systemctl reset-failed 'xen-avis@*' 2>/dev/null || true
systemctl enable --quiet --now var-lib-xens.mount
mountpoint -q "$volum" || falla "el volum de les places no s'ha muntat"
chmod 0711 "$volum"
quotaon -pu "$volum" 2>/dev/null | grep -q 'is on' || falla "les quotes del volum no estan engegades"
for p in $places; do
	install -d -m 0700 -o "xen-$p" -g "xen-$p" "$volum/$p"
	# setquota avisa de cada muntatge que no pot mirar (les credencials de
	# systemd): només s'ensenya si falla.
	avisos=$(setquota -u "xen-$p" "$quota_kib" "$quota_kib" "$quota_fitxers" "$quota_fitxers" "$volum" 2>&1) || falla "quota de $p: $avisos"
done

# S22: el motor serveix el que troba a la carpeta. Si una plaça té res a dins i
# no és de cap compte, una alta la donaria a una altra persona.
for p in $places; do
	[ -z "$(ls -A "$volum/$p")" ] || echo "$ocupades" | grep -qx "$p" ||
		falla "la plaça $p té dades i no és de cap compte: no es pot donar a ningú (runbook 05 §6)"
done

# --- 4. Binaris de les places, llistes i tallafoc ----------------------------

install -d -m 0755 -o root -g root "$lib"
for b in xen-run xen-motor; do install -m 0755 -o root -g root "$bindir/$b" "$lib/$b"; done
for s in xen-beta-token xen-beta-desfes xen-beta-copia xen-beta-obre xen-beta-esborra xen-obre; do install -m 0755 -o root -g root "$here/$s" "/usr/local/sbin/$s"; done

printf '# UID de xenapi: cada motor de plaça només respon a aquest usuari.\nXEN_API_UID=%s\n' "$(id -u xenapi)" >/etc/xen-run/beta.env
{
	echo "# Places que una alta pot ocupar (xen-id). x1, la del Xen #1, no hi va mai."
	for p in $places; do echo "$p"; done
} >/etc/xen-run/places.llista
(
	umask 077
	{
		echo "# plaça → socket del seu motor (xen-api). No canvia mai."
		echo "x1 /run/xen-motor/motor.sock"
		for p in $places; do echo "$p /run/xen-motors/$p/motor.sock"; done
	} >/etc/xen-run/places-motors.llista
)

# El tallafoc es recarrega d'un sol cop i sense aturar xen-sortida.service:
# reiniciar-lo aturaria tot el que en depèn.
install -m 0644 -o root -g root "$here/xen-sortida-beta.nft" /etc/xen-run/xen-sortida.d/beta.nft
nft -c -f /etc/xen-run/xen-sortida.nft
nft -f /etc/xen-run/xen-sortida.nft

systemd-analyze verify "$unitats/xen-motor@b01.service" "$unitats/xen@b01.service" "$unitats/xen@b01.timer" "$unitats/xen-neix@b01.service" "$unitats/xen-neix@b01.path" "$unitats/xen-beta-esborra.service" "$unitats/xen-beta-esborra.path" "$unitats/xen-beta-esborra.timer" 2>&1 | sed 's/^/  /' || true

# --- 5. Comptes: còpia, binaris nous i la plaça del Xen #1 -------------------

diu "se substitueixen xen-id i xen-api"
systemctl stop xen-api.service xen-id.service
clar=$(mktemp -d /run/xen-beta-clar.XXXXXX)
chown xenid "$clar"
runuser -u xenid -- /usr/local/bin/xen-id copia --db /var/lib/xen-id/comptes.db --out "$clar/copia-beta.db" >/dev/null
mv "$clar/copia-beta.db" "$copia/comptes.db"
rm -rf "${clar:?}"
for b in xen-id xen-api; do install -m 0755 -o root -g root "$bindir/$b" "/usr/local/bin/$b"; done
runuser -u xenid -- /usr/local/bin/xen-id verifica --db /var/lib/xen-id/comptes.db
runuser -u xenid -- /usr/local/bin/xen-id placa --db /var/lib/xen-id/comptes.db --compte "$compte" --placa x1
# Amb aquesta llista, desfer-ho sap si algun compte ha canviat a partir d'aquí. Va
# després de posar la plaça x1, que ja és un canvi.
llista=$(runuser -u xenid -- /usr/local/bin/xen-id places --db /var/lib/xen-id/comptes.db)
echo "$llista" | sort >"$copia/ocupades"

# --- 6. L'app i Caddy --------------------------------------------------------

sed "s/@HOST@/$host/g" "$here/Caddyfile.in" >/etc/caddy/Caddyfile.nou
chmod 0644 /etc/caddy/Caddyfile.nou
caddy validate --adapter caddyfile --config /etc/caddy/Caddyfile.nou >/dev/null 2>&1 || falla "el Caddyfile no és vàlid"
mv -f /etc/caddy/Caddyfile.nou /etc/caddy/Caddyfile
rm -rf /srv/xen-web/app.nou
install -d -m 0755 -o root -g root /srv/xen-web/app.nou
for f in "$bindir"/web-xen/*; do install -m 0644 -o root -g root "$f" "/srv/xen-web/app.nou/${f##*/}"; done
rm -rf /srv/xen-web/app
mv /srv/xen-web/app.nou /srv/xen-web/app

# --- 7. Engegar i comprovar --------------------------------------------------

systemctl daemon-reload
systemctl enable --quiet xen-correu.service
systemctl restart xen-correu.service
# S27: des d'aquí la gent ja pot canviar el seu compte. Si falla, la base es
# queda com és: tornar la còpia desfaria una contrasenya canviada o un esborrat.
rm -f "$copia/comptes.db"
systemctl start xen-id.service
if systemctl is-active --quiet xen-id-copia.timer; then systemctl restart xen-id-copia.timer; fi
motors=$(for p in $places; do echo "xen-motor@$p.service"; done)
horaris=$(for p in $places; do echo "xen@$p.timer"; done)
naixements=$(for p in $places; do echo "xen-neix@$p.path"; done)
systemctl enable --quiet $motors $horaris $naixements
systemctl restart $motors
systemctl restart $horaris $naixements
systemctl start xen-api.service
systemctl restart caddy.service

prova() { # prova DESCRIPCIÓ ORDRE…: fins a 90 s
	que=$1
	shift
	t=0
	until "$@" >/dev/null 2>&1; do
		t=$((t + 1))
		[ "$t" -lt 45 ] || falla "$que"
		sleep 2
	done
	diu "$que: bé"
}
motors_a_punt() {
	for p in $places; do
		systemctl is-active --quiet "xen-motor@$p.service" && [ -S "/run/xen-motors/$p/motor.sock" ] || return 1
	done
}
altes_tancades() {
	curl -sS --max-time 5 --unix-socket /run/xen-id/id.sock -X POST -H "Origin: $origen" -H 'Content-Type: application/json' -d '{}' \
		http://xen-id/api/alta/estat | grep -q '"altes":"tancades"'
}
api_demana_sessio() {
	[ "$(curl -sS --max-time 5 --unix-socket /run/xen-api/api.sock -o /dev/null -w '%{http_code}' http://xen-api/api/xen/avui)" = 401 ]
}
prova "els 50 motors funcionen" motors_a_punt
prova "xen-id respon i les altes són tancades" altes_tancades
prova "xen-correu funciona" systemctl is-active --quiet xen-correu.service
prova "xen-api respon i demana sessió" api_demana_sessio
prova "Caddy funciona" systemctl is-active --quiet caddy.service
pantalles() { # /beta i els seus mòduls, com els rep un navegador
	for x in beta:text/html beta.js:text/javascript qr.mjs:text/javascript ninex.mjs:text/javascript; do
		curl -sSk --max-time 5 --resolve "$host:443:127.0.0.1" -o /dev/null -w '%{http_code} %{content_type}' "$origen/${x%%:*}" | grep -q "^200 ${x#*:}" || return 1
	done
}
prova "les pantalles de l'alta se serveixen bé" pantalles
# Una plaça no arriba a cap servei del mateix servidor: Caddy hi escolta.
if runuser -u xen-b01 -- timeout 5 bash -c '</dev/tcp/127.0.0.1/443' 2>/dev/null; then
	falla "el tallafoc deixa entrar una plaça als serveis locals"
fi
diu "el tallafoc de les places: bé"
# S24: la còpia d'avui ja és la nova, i la del portàtil no porta ningú més.
systemctl start xen-id-copia.service || falla "la còpia diària no funciona"
diu "la còpia diària: bé"
[ ! -e "$altes" ] || falla "les altes no són tancades"
if [ "$(xen1)" != "$abans_xen1" ]; then falla "el Xen #1 ha canviat"; fi
diu "el Xen #1 és com abans: binaris, unitats i motor"
systemctl enable --quiet --now xen-beta-esborra.path xen-beta-esborra.timer

# La primera còpia és la de l'estat sense beta: és la que fa servir
# xen-beta-desfes. La base de comptes no s'hi guarda: seria una còpia de dades
# de persones que cap esborrat no trobaria.
rm -f "$copia/comptes.db"
if [ -e "$estat/abans" ]; then rm -rf "$copia"; else mv "$copia" "$estat/abans"; fi
acabat=1
# La primera passada de la tasca en desa l'hora. Sense, el primer esborrat
# esperaria una confirmació. Si falla, la beta es queda: la tasca ja avisa.
exec 9>&-
systemctl start xen-beta-esborra.service || diu "ATENCIÓ: la tasca d'esborrar no ha anat bé (runbook 07)"
echo
echo "Beta instal·lada, amb les altes TANCADES. Segueix el runbook 05 §4."
