#!/bin/bash
# 9xADN · E21a guiada al VPS (runbook docs/ops/02_e21.md §3). CTO, 21/12/2026.
#
#   sudo bash e21a-vps.sh installa    tot l'E21a, pas a pas i comprovant cada pas
#        bash e21a-vps.sh comprova    només mira (no cal sudo)
#        bash e21a-vps.sh correus     quins servidors de correu serveixen (no cal sudo)
#   sudo bash e21a-vps.sh correu      posa la bústia dels avisos i la prova
#   sudo bash e21a-vps.sh desfes      torna el banc a com estava
#
# Es pot tornar a executar. Si un pas falla, s'atura, diu què ha passat i, si
# calia, desfà el que havia engegat.
# No obre cap port, no toca xen.timer i no ensenya cap secret.
set -euo pipefail
export LC_ALL=C.UTF-8 PATH=/usr/sbin:/usr/bin:/sbin:/bin

BASE=$(cd "$(dirname "$0")" && pwd)
ENV=/etc/xen-run/e21.env
CRED=/etc/credstore.encrypted/xen-id-smtp
SORTEIG=/var/lib/xen-sorteig/sorteig.json
MARCA=/etc/xen-run/e21a.fet

pas() { printf '\n== %s\n' "$*"; }
be() { printf '   BÉ   %s\n' "$*"; }
nota() { printf '   NOTA %s\n' "$*"; }
falla() {
	printf '\n   ATURAT: %s\n' "$*" >&2
	printf '   Copia tot el que surt en aquesta finestra i enganxa-ho al fil del CTO.\n' >&2
	exit 1
}
valor() { sed -n "s/^$1=//p" "$ENV" | tail -n 1; }

# posa NOM VALOR: canvia la línia NOM= d'e21.env (el valor no s'interpreta).
posa() {
	local tmp
	tmp=$(mktemp "$ENV.XXXXXX")
	N="$1" V="$2" awk 'BEGIN { n = ENVIRON["N"]; v = ENVIRON["V"] }
		index($0, n "=") == 1 { if (!f) print n "=" v; f = 1; next }
		{ print }
		END { if (!f) print n "=" v }' "$ENV" >"$tmp"
	chown root:root "$tmp" && chmod 0644 "$tmp" && mv -f "$tmp" "$ENV"
}

# connecta USUARI HOST PORT: prova una connexió TCP amb aquell usuari.
connecta() {
	timeout 8 runuser -u "$1" -- /bin/bash -c 'exec 3<>"/dev/tcp/$1/$2"' _ "$2" "$3" 2>/dev/null
}

es_correu() { [[ "$1" =~ ^[A-Za-z0-9._+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$ ]]; }

# ---------------------------------------------------------------- comprova
comprova() {
	local mal=0 v f
	pas "Estat del VPS · $(date -u '+%d/%m/%Y %H:%M UTC')"
	echo "   engegat des de: $(uptime -s) UTC"
	v=$(systemctl --failed --no-legend --plain | awk '{print $1}')
	if [ -z "$v" ]; then be "cap servei fallat"; else
		printf '   MAL  serveis fallats: %s\n' "$(echo "$v" | tr '\n' ' ')"
		mal=1
	fi
	for f in xen-sortida.service xen-motor.service xen.timer; do
		if systemctl is-active --quiet "$f"; then be "$f funciona"; else
			printf '   MAL  %s no funciona\n' "$f"
			mal=1
		fi
		if systemctl is-enabled --quiet "$f"; then :; else
			printf '   MAL  %s no arrencaria després d'\''un reinici\n' "$f"
			mal=1
		fi
	done
	if [ "$(systemctl show -p NRestarts --value xen-motor.service)" = 0 ]; then be "xen-motor no s'ha reiniciat sol"; else
		nota "xen-motor s'ha reiniciat sol $(systemctl show -p NRestarts --value xen-motor.service) vegades"
	fi
	if systemctl show -p Requires --value xen.service | grep -qw xen-sortida.service; then be "el cicle diari exigeix el tallafoc"; else
		echo "   MAL  el cicle diari no exigeix el tallafoc"
		mal=1
	fi
	v=$(systemctl show -p ExecMainExitTimestamp --value xen.service)
	if [ -z "$v" ]; then
		nota "el cicle diari encara no ha corregut des de l'últim reinici (és a les 04:00 UTC)"
	elif [ "$(systemctl show -p Result --value xen.service)" = success ]; then
		be "últim cicle correcte: $v"
	else
		echo "   MAL  l'últim cicle ha fallat: $v"
		mal=1
	fi
	if [ -e "$MARCA" ] && [ -n "$v" ] && [ "$(date -d "$v" +%s)" -gt "$(stat -c %Y "$MARCA")" ]; then
		be "aquest cicle ja s'ha fet amb l'E21a instal·lada"
	fi
	echo "   pròxim cicle: $(systemctl show -p NextElapseUSecRealtime --value xen.timer)"
	if grep -q '^SMTP_HOST=pendent.invalid$' "$ENV" 2>/dev/null; then
		nota "avisos per correu PENDENTS: cap fallada no t'arribarà al correu"
	fi
	if [ "$mal" = 0 ]; then printf '\n   TOT BÉ\n'; else
		printf '\n   HI HA COSES MALAMENT: enganxa-ho al fil del CTO.\n'
		return 1
	fi
}

# tls13 HOST: respon al 587 amb STARTTLS, TLS 1.3 i un certificat bo?
tls13() {
	timeout 15 openssl s_client -starttls smtp -tls1_3 -verify_return_error -verify_hostname "$1" -connect "$1:587" </dev/null >/dev/null 2>&1
}

correus() {
	local h
	pas "Servidors de correu que serveixen per als avisos (port 587, TLS 1.3)"
	for h in ssl0.ovh.net smtp.mail.ovh.net smtp-relay.brevo.com smtp.protonmail.ch; do
		if tls13 "$h"; then printf '   SÍ   %s\n' "$h"; else printf '   NO   %s\n' "$h"; fi
	done
}

# ---------------------------------------------------------------- desfes
desfes() {
	pas "Desfer l'E21a (el banc queda com abans)"
	systemctl disable --now xen-motor.service 2>/dev/null || true
	rm -f /etc/systemd/system/xen.service.d/sortida.conf /etc/systemd/system/xen.service.d/avis.conf \
		/etc/systemd/system/xen-export.service.d/avis.conf "$MARCA"
	systemctl daemon-reload
	systemctl disable --now xen-sortida.service 2>/dev/null || true
	systemctl reset-failed
	systemctl is-active --quiet xen.timer || falla "xen.timer no funciona"
	be "motor i tallafoc aturats; xen.timer continua actiu"
	nota "els usuaris, els binaris i la credencial es queden: no fan res sols"
}

# ---------------------------------------------------------------- installa
abans() {
	local ara u
	pas "1/9 · Comprovacions abans de tocar res"
	. /etc/os-release
	[ "${ID:-}" = ubuntu ] || falla "això no és un Ubuntu"
	ara=$((10#$(date -u +%H) * 60 + 10#$(date -u +%M)))
	if { [ $ara -ge 140 ] && [ $ara -le 170 ]; } || { [ $ara -ge 220 ] && [ $ara -le 270 ]; } || { [ $ara -ge 350 ] && [ $ara -le 375 ]; }; then
		falla "ara són les $(date -u +%H:%M) UTC, massa a prop del reinici (02:30), del cicle (04:00) o de la còpia (06:00). Torna-ho a provar d'aquí a una hora"
	fi
	for u in xen copia; do id "$u" >/dev/null 2>&1 || falla "falta l'usuari $u"; done
	for u in nft runuser openssl systemd-creds; do command -v $u >/dev/null || falla "falta el programa $u"; done
	grep -q '^XEN_ID=..*' /etc/xen-run/xen-run.env || falla "falta XEN_ID a xen-run.env"
	systemctl is-active --quiet xen.timer || falla "xen.timer no està actiu"
	[ "$(systemctl show -p ActiveState --value xen.service)" != activating ] || falla "el cicle diari s'està fent ara mateix; espera cinc minuts"
	if systemctl is-failed --quiet xen.service; then falla "l'últim cicle del banc va fallar: abans cal mirar-ho"; fi
	if [ ! -f "$SORTEIG" ] || [ ! -f "$SORTEIG.sha256" ]; then falla "falta el sorteig de la validació"; fi
	be "el banc va bé i no és mala hora"
	(cd "$BASE" && sha256sum --quiet -c SHA256SUMS) || falla "algun fitxer no és el revisat"
	be "tots els fitxers són els revisats"
}

usuaris() {
	pas "2/9 · Usuari xenapi"
	# xen-sortida.nft l'anomena, però install-e21.sh només el crea a la fase b;
	# sense ell, nft refusa el fitxer. Es crea igual que ho farà la fase b.
	getent group xenapi-sock >/dev/null || groupadd --system xenapi-sock
	id xenapi >/dev/null 2>&1 || useradd --system --gid xenapi-sock --home-dir /nonexistent --no-create-home --shell /usr/sbin/nologin xenapi
	be "xenapi existeix (sense accés)"
}

demana() { # demana TEXT → resposta sense espais als extrems
	local r
	read -r -p "   $1: " r </dev/tty
	r=${r//$'\r'/}
	r=${r#"${r%%[![:space:]]*}"}
	printf '%s' "${r%"${r##*[![:space:]]}"}"
}

configura() {
	pas "3/9 · Configuració"
	install -d -m 0755 -o root -g root /etc/xen-run
	[ -e "$ENV" ] || install -m 0644 -o root -g root "$BASE/deploy/e21.env" "$ENV"
	posa XEN_HOST app.9xadn.com
	posa XEN_ORIGEN https://app.9xadn.com
	posa XEN_MOTOR_OPCIONS "--sorteig $SORTEIG"
	install -d -m 0700 -o root -g root /etc/credstore.encrypted
	if [ -s "$CRED" ] && [ -n "$(valor SMTP_HOST)" ] && [ "$(valor SMTP_HOST)" != pendent.invalid ]; then
		be "el correu ja estava configurat ($(valor SMTP_HOST))"
		return
	fi
	posa SMTP_HOST pendent.invalid
	posa SMTP_USUARI pendent
	posa SMTP_DE pendent@pendent.invalid
	posa XEN_ALERTA pendent@pendent.invalid
	printf 'pendent' | systemd-creds encrypt --with-key=host --name=smtp - "$CRED" 2>/dev/null
	nota "els avisos per correu queden pendents: es posen després amb CORREU"
}

correu() {
	local h host usuari de alerta pw
	pas "Correu dels avisos"
	[ -e "$MARCA" ] || falla "primer cal instal·lar l'E21a"
	echo "   Enganxa cada dada i prem Intro."
	usuari=$(demana "Adreça que envia els avisos (ex.: avisos@9xadn.com)")
	es_correu "$usuari" || falla "«$usuari» no sembla una adreça"
	de=$usuari
	alerta=$(demana "Adreça on vols rebre'ls")
	es_correu "$alerta" || falla "«$alerta» no sembla una adreça"
	host=$(demana "Usuari SMTP de Brevo (Intro = la bústia és d'OVHcloud)")
	if [ -n "$host" ]; then
		# Brevo dona un usuari propi, diferent de l'adreça que envia.
		es_correu "$host" || falla "«$host» no sembla l'usuari SMTP de Brevo (és com una adreça de correu)"
		usuari=$host
		host=smtp-relay.brevo.com
		tls13 "$host" || falla "$host no respon al port 587 amb TLS 1.3, que és el que exigeix xen-id."
	else
		host=""
		for h in ssl0.ovh.net smtp.mail.ovh.net; do
			if tls13 "$h"; then
				host=$h
				break
			fi
		done
		[ -n "$host" ] || falla "cap servidor d'OVHcloud no respon al port 587 amb TLS 1.3, que és el que exigeix xen-id: cal fer servir Brevo. El correu continua pendent"
	fi
	be "$host respon amb TLS 1.3"
	read -rs -p "   Contrasenya de la bústia, o clau SMTP de Brevo (no es veurà): " pw </dev/tty
	echo
	pw=${pw//$'\r'/}
	[ -n "$pw" ] || falla "la contrasenya és buida"
	printf '%s' "$pw" | systemd-creds encrypt --with-key=host --name=smtp - "$CRED.nou" 2>/dev/null
	unset pw
	chmod 0400 "$CRED.nou" && mv -f "$CRED.nou" "$CRED"
	posa SMTP_USUARI "$usuari"
	posa SMTP_DE "$de"
	posa XEN_ALERTA "$alerta"
	posa SMTP_HOST "$host"
	be "contrasenya desada xifrada; no queda enlloc en clar"
}

programes() {
	pas "4/9 · Instal·lar els programes (res no s'engega encara)"
	sh "$BASE/deploy/install-e21.sh" a "$BASE" "$BASE/SHA256SUMS" 2>&1 | sed -e "s/ Res no s'ha engegat.*//" -e 's/^/   | /' ||
		falla "la instal·lació s'ha aturat; el motor i el tallafoc no s'han engegat"
	be "instal·lat"
}

tallafoc() {
	pas "5/9 · Tallafoc de sortida"
	systemctl enable xen-sortida.service 2>/dev/null
	systemctl restart xen-sortida.service || falla "el tallafoc no s'ha carregat"
	nft list table inet xen_sortida >/dev/null || falla "la taula del tallafoc no hi és"
	connecta xen api.github.com 443 || falla "l'usuari xen no arriba a GitHub: el cicle diari fallaria"
	be "xen arriba a GitHub (443)"
	if connecta xen api.github.com 80; then falla "xen surt pel port 80 i no hauria de poder"; fi
	be "xen no pot sortir per cap altre port (provat el 80)"
	if connecta xenid api.github.com 443; then falla "xenid surt pel 443 i no hauria de poder"; fi
	be "xenid no pot sortir pel 443"
}

avis() {
	pas "${1:-6/9} · Prova de l'avís per correu"
	if [ "$(valor SMTP_HOST)" = pendent.invalid ]; then
		nota "saltat: el correu és pendent"
		return
	fi
	if ! systemctl start xen-avis@prova.service; then
		journalctl -u xen-avis@prova.service -n 8 --no-pager -o cat | sed 's/^/   | /'
		systemctl reset-failed xen-avis@prova.service || true
		posa SMTP_HOST pendent.invalid
		falla "el correu no ha sortit (si diu «autenticació refusada», la contrasenya no és bona). La resta de l'E21a continua bé. Repeteix CORREU amb les dades bones"
	fi
	be "enviat a $(valor XEN_ALERTA): «Avís del servidor: prova ha fallat» (mira també el correu brossa)"
}

registres() {
	pas "7/9 · Registres del sistema, com a molt 90 dies"
	systemctl restart systemd-journald
	be "fet"
}

motor() {
	local _
	pas "8/9 · El motor, com a servei a part"
	systemctl enable xen-motor.service 2>/dev/null
	systemctl restart xen-motor.service || true
	for _ in 1 2 3 4 5 6 7 8 9 10; do
		[ -S /run/xen-motor/motor.sock ] && break
		sleep 1
	done
	if [ ! -S /run/xen-motor/motor.sock ]; then
		journalctl -u xen-motor.service -n 8 --no-pager -o cat | sed 's/^/   | /'
		falla "xen-motor no ha obert el socket"
	fi
	[ "$(stat -c '%U:%G %a' /run/xen-motor/motor.sock)" = "xen:xen-motor 660" ] || falla "els permisos del socket no són els que toquen: $(stat -c '%U:%G %a' /run/xen-motor/motor.sock)"
	[ -z "$(getent group xen-motor | cut -d: -f4)" ] || falla "el grup xen-motor té membres i no n'ha de tenir cap"
	be "motor.sock: xen:xen-motor 660, i el grup no té cap membre"
	# La vista porta dades del Xen: només se'n mira l'«ok», no s'ensenya res més.
	runuser -u xen -- python3 -c '
import json, socket, sys
s = socket.socket(socket.AF_UNIX); s.settimeout(10); s.connect("/run/xen-motor/motor.sock")
s.sendall(b"{\"ordre\":\"vista\"}\n"); s.shutdown(socket.SHUT_WR)
r = json.loads(b"".join(iter(lambda: s.recv(65536), b"")))
sys.exit(0 if r.get("ok") else "el motor respon: " + str(r.get("error")))' || falla "el motor no respon bé"
	be "el motor respon"
}

banc() {
	pas "9/9 · El banc continua bé"
	systemctl start xen.service || {
		journalctl -u xen.service -n 15 --no-pager -o cat | sed 's/^/   | /'
		falla "el cicle del banc falla amb l'E21a posada"
	}
	journalctl -u xen.service -n 4 --no-pager -o cat | sed 's/^/   | /'
	be "el servei del cicle acaba bé (si el d'avui ja estava fet, no escriu res)"
	sleep 1
	touch "$MARCA"
}

case "${1:-}" in
comprova) comprova ;;
correus) correus ;;
installa | correu | desfes)
	[ "$(id -u)" -eq 0 ] || falla "cal sudo"
	if [ "$1" = desfes ]; then
		desfes
		exit 0
	fi
	if [ "$1" = correu ]; then
		correu
		avis Prova
		exit 0
	fi
	# Si falla amb el tallafoc o el motor ja engegats, el banc torna sol a com estava.
	c=0
	trap 'c=$?; if [ "$c" -ne 0 ] && [ -n "${OBERT:-}" ]; then OBERT=; desfes; fi' EXIT
	abans
	usuaris
	configura
	programes
	OBERT=1
	tallafoc
	avis
	registres
	motor
	banc
	comprova
	OBERT=
	printf '\n   E21a INSTAL·LADA. Ara es reinicia el VPS per comprovar que tot torna sol.\n'
	;;
*)
	echo "ús: e21a-vps.sh installa | comprova | correus | correu | desfes" >&2
	exit 2
	;;
esac
