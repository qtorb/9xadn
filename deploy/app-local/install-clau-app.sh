#!/bin/sh
# Instal·la al VPS la clau pròpia de l'app local (CTO71): un usuari que només
# pot executar xen-ordres, i xen-ordres només pot fer quatre ordres del Xen.
#
#   sudo sh install-clau-app.sh CLAU.pub XEN_ID XEN-ORDRES SHA256 [COLONIA]
#
#   CLAU.pub    la clau pública de l'app (una sola línia, ssh-ed25519)
#   XEN_ID      el Xen que l'app pot veure
#   XEN-ORDRES  el binari compilat de cmd/xen-ordres
#   SHA256      el seu SHA-256, del mateix lloc d'on ha sortit el binari
#   COLONIA     opcional: la carpeta de la colònia. L'app podrà veure-la i
#               deixar-hi ordres (organisme estat i organisme ordre, res més)
#
# Es pot tornar a executar: deixa el mateix estat. No toca la clau
# d'administració, ni el Xen, ni el servei. Per desfer-ho: «desfer» al final.
set -eu

USUARI=xenapp
CASA=/var/lib/xen-app
BIN=/usr/local/bin/xen-ordres
DADES=/var/lib/xen
SUDOERS=/etc/sudoers.d/xen-app
SSHD=/etc/ssh/sshd_config.d/00-9xadn.conf

falla() { echo "install-clau-app: $*" >&2; exit 1; }

[ "$(id -u)" -eq 0 ] || falla "cal executar-lo amb sudo"
[ "$#" -eq 4 ] || [ "$#" -eq 5 ] || falla "ús: install-clau-app.sh CLAU.pub XEN_ID XEN-ORDRES SHA256 [COLONIA]"
PUB=$1 XEN=$2 NOU=$3 SUMA=$4 COLONIA=${5:-}

echo "$XEN" | grep -Eq '^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$' || falla "XEN_ID no és un identificador de Xen"
[ -d "$DADES/$XEN" ] || falla "no hi ha cap Xen $XEN a $DADES"
[ -x /usr/local/bin/xen-run ] || falla "no hi ha /usr/local/bin/xen-run"
id xen >/dev/null 2>&1 || falla "no hi ha l'usuari xen"
if [ -n "$COLONIA" ]; then
	echo "$COLONIA" | grep -Eq '^/[A-Za-z0-9/._-]{1,200}$' || falla "COLONIA no és un camí vàlid"
	[ -d "$COLONIA" ] || falla "no hi ha la carpeta $COLONIA"
	[ -x /usr/local/bin/organisme ] || falla "no hi ha /usr/local/bin/organisme"
fi

# La clau: una sola línia, ed25519, sense opcions pròpies.
[ -f "$PUB" ] || falla "no trobo $PUB"
[ "$(grep -c . "$PUB")" -eq 1 ] || falla "la clau pública ha de ser una sola línia"
CLAU=$(awk '$1 == "ssh-ed25519" && $2 ~ /^[A-Za-z0-9+\/=]+$/ { print $1 " " $2 }' "$PUB")
[ -n "$CLAU" ] || falla "la clau pública no és ssh-ed25519"
printf '%s\n' "$CLAU" | ssh-keygen -l -f - >/dev/null || falla "ssh-keygen no accepta la clau pública"

# El binari: només si el SHA-256 coincideix.
echo "$SUMA" | grep -Eq '^[0-9a-f]{64}$' || falla "SHA256 no és un SHA-256"
[ "$(sha256sum "$NOU" | cut -d' ' -f1)" = "$SUMA" ] || falla "el SHA-256 de xen-ordres no coincideix: no instal·lo res"

# La regla de sudo es comprova abans de posar-la.
TMP=$(mktemp)
trap 'rm -f "$TMP"' EXIT
printf '%s ALL=(xen) NOPASSWD: /usr/local/bin/xen-run\n' "$USUARI" >"$TMP"
[ -z "$COLONIA" ] || printf '%s ALL=(xen) NOPASSWD: /usr/local/bin/organisme estat *, /usr/local/bin/organisme ordre *\n' "$USUARI" >>"$TMP"
visudo -cf "$TMP" >/dev/null || falla "la regla de sudo no és vàlida"

install -m 0755 -o root -g root "$NOU" "$BIN"

id "$USUARI" >/dev/null 2>&1 ||
	useradd --system --user-group --create-home --home-dir "$CASA" --shell /bin/sh "$USUARI"
passwd -l "$USUARI" >/dev/null
install -d -m 0700 -o "$USUARI" -g "$USUARI" "$CASA/.ssh"
printf 'restrict,command="%s --data %s --xen %s%s" %s app-local\n' "$BIN" "$DADES" "$XEN" "${COLONIA:+ --colonia $COLONIA}" "$CLAU" >"$CASA/.ssh/authorized_keys"
chown "$USUARI:$USUARI" "$CASA/.ssh/authorized_keys"
chmod 0600 "$CASA/.ssh/authorized_keys"

install -m 0440 -o root -g root "$TMP" "$SUDOERS"

# sshd només deixa entrar els usuaris d'AllowUsers (runbook 01 §4).
if [ -f "$SSHD" ] && grep -q '^AllowUsers ' "$SSHD" && ! grep -Eq "^AllowUsers .*\b$USUARI\b" "$SSHD"; then
	cp -p "$SSHD" "$SSHD.abans-app"
	sed -i "s/^AllowUsers .*/& $USUARI/" "$SSHD"
	if ! sshd -t; then
		cp -p "$SSHD.abans-app" "$SSHD"
		falla "sshd no accepta la configuració nova: l'he deixada com era"
	fi
	systemctl reload ssh
fi

echo "Fet. L'usuari $USUARI només pot executar $BIN per al Xen $XEN."
echo "Per desfer-ho: userdel -r $USUARI; rm $SUDOERS $BIN; i treure $USUARI d'AllowUsers a $SSHD."
