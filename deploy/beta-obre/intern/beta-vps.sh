#!/bin/bash
# 9xADN · la beta amb compte al VPS, amb un doble clic (runbooks 05 i 06 de
# docs/ops). CTO, 23/12/2026. L'engega beta.ps1 des de l'ordinador d'Albert.
#
#   sudo bash beta-vps.sh estat      hi ha el token i serveix? (només mira)
#   sudo bash beta-vps.sh installa   instal·la la beta, amb les altes tancades
#   sudo bash beta-vps.sh comprova   mira que tot funciona i envia un avís de prova
#   sudo bash beta-vps.sh revisa     el mateix, sense l'avís (després d'actualitzar)
#   sudo bash beta-vps.sh prova      obre les altes 45 minuts, i es tanquen soles
#   sudo bash beta-vps.sh obre       obre les altes
#   sudo bash beta-vps.sh tanca      tanca les altes
#   sudo bash beta-vps.sh desfes     torna enrere
#
# «installa» rep el token de GitHub per l'entrada, en base64 i en una línia, o
# una línia buida per fer servir el que ja hi ha. No el desa ni l'escriu enlloc
# que no sigui la credencial xifrada.
set -euo pipefail
export LC_ALL=C.UTF-8 PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin DEBIAN_FRONTEND=noninteractive
umask 022

PAQUET=@PAQUET@ # SHA-256 de beta.tar.gz
CRED=/etc/credstore.encrypted/xen-beta-github
PRIVATS=/etc/xen-run/beta-privats
ALTES=/etc/xen-run/altes
DINS=/var/lib/xen-beta-paquet
LOG=/var/log/xen-beta-installa.log
UNITAT=xen-beta-installa
TEMPS=/etc/systemd/system/xen-beta-tanca # .service i .timer, només durant la prova

be() { printf '   BÉ   %s\n' "$*"; }
nota() { printf '   NOTA %s\n' "$*"; }
falla() { printf '   MAL  %s\n' "$*"; exit 1; }

estat() {
	local i
	if [ ! -s "$CRED" ]; then
		echo TOKEN-NO
		return
	fi
	# Si GitHub cau un moment, el token no té la culpa: es prova tres vegades.
	if [ -x /usr/local/sbin/xen-beta-token ]; then
		for i in 1 2 3; do
			if /usr/local/sbin/xen-beta-token >/dev/null 2>&1; then
				echo TOKEN-SI
				return
			fi
			[ "$i" -eq 3 ] || sleep 10
		done
		echo TOKEN-FALLA
	else
		echo TOKEN-SI # encara no hi ha amb què comprovar-lo: ho fa installa
	fi
}

programes() {
	if ! command -v setquota >/dev/null || ! command -v curl >/dev/null; then
		{ apt-get -qq update && apt-get -qq install -y quota curl; } >/dev/null 2>&1 || falla "no s'han pogut instal·lar quota i curl"
	fi
	if ! modprobe quota_v2 2>/dev/null; then
		{ apt-get -qq update && apt-get -qq install -y "linux-modules-extra-$(uname -r)"; } >/dev/null 2>&1 || true
		modprobe quota_v2 2>/dev/null || falla "el nucli del VPS no té quotes de disc. No he canviat res"
	fi
	be "programes del servidor a punt"
}

installa() {
	local b64 token codi=0 cua
	IFS= read -r b64 || true
	b64=$(printf '%s' "$b64" | tr -cd 'A-Za-z0-9+/=')
	! systemctl is-active --quiet "$UNITAT.service" || falla "ja s'està instal·lant. Espera cinc minuts i torna-hi"
	[ "$(sha256sum beta.tar.gz | cut -d' ' -f1)" = "$PAQUET" ] || falla "el paquet no ha arribat sencer. No he canviat res"
	programes

	rm -rf "$DINS"
	install -d -m 0755 "$DINS"
	tar -xzf beta.tar.gz -C "$DINS" --no-same-owner --no-same-permissions
	(cd "$DINS" && sha256sum --quiet -c SHA256SUMS) || falla "algun fitxer del paquet no és bo. No he instal·lat res"

	[ -s "$PRIVATS" ] || (umask 077; echo qtorb/9xadn >"$PRIVATS")
	if [ -n "$b64" ]; then
		token=$(printf '%s' "$b64" | base64 -d) || falla "el token no ha arribat sencer. No he canviat res"
		[[ "$token" =~ ^github_pat_[A-Za-z0-9_]{20,}$ ]] || falla "això no té la forma d'un token fine-grained. No he canviat res"
		trap 'rm -f "$CRED.nou"' EXIT
		printf '%s' "$token" | (umask 077; systemd-creds encrypt --name=github-beta - "$CRED.nou" 2>/dev/null) || falla "no s'ha pogut xifrar el token"
		unset token b64
		chmod 0400 "$CRED.nou"
		# Es comprova abans de substituir el bo: amb la beta en marxa, els
		# organismes farien servir el dolent al cicle següent.
		/bin/sh "$DINS/deploy/xen-beta-token" "$CRED.nou" || falla "aquest token no serveix (el motiu és a dalt). El que hi havia no ha canviat"
		mv -f "$CRED.nou" "$CRED"
		be "token comprovat i desat, xifrat"
	fi
	[ -s "$CRED" ] || falla "falta el token de GitHub de la beta"

	# En una unitat pròpia: si es talla la connexió, la instal·lació no es queda
	# a mitges.
	(umask 077; : >"$LOG")
	systemctl reset-failed "$UNITAT.service" 2>/dev/null || true
	tail -n +1 -f "$LOG" 2>/dev/null &
	cua=$!
	systemd-run --quiet --wait --collect --unit="$UNITAT" -p "StandardOutput=append:$LOG" -p "StandardError=append:$LOG" \
		/bin/sh "$DINS/deploy/install-beta.sh" "$DINS" || codi=$?
	sleep 1
	kill "$cua" 2>/dev/null || true
	wait "$cua" 2>/dev/null || true
	[ "$codi" -eq 0 ] || falla "la instal·lació ha fallat i s'ha desfet (el motiu és a les línies de dalt)"
	be "beta instal·lada, amb les altes tancades"
}

# Després d'un reinici, els motors poden trigar.
espera() {
	local _
	for _ in $(seq 60); do
		if [ "$(systemctl list-units --no-legend --state=active 'xen-motor@b*.service' | wc -l)" -eq 50 ] &&
			systemctl is-active --quiet xen-id xen-api xen-correu xen-motor caddy; then return 0; fi
		sleep 2
	done
	return 1
}

comprova() {
	local mal=0 u n f host
	espera || true
	for u in xen-id xen-api xen-correu xen-motor xen-sortida caddy; do
		systemctl is-active --quiet "$u.service" || { nota "$u no funciona"; mal=1; }
	done
	n=$(systemctl list-units --no-legend --state=active 'xen-motor@b*.service' | wc -l)
	if [ "$n" -eq 50 ]; then be "els 50 motors funcionen"; else nota "funcionen $n motors de 50"; mal=1; fi
	n=$(systemctl list-units --no-legend --state=active 'xen@b*.timer' | wc -l)
	if [ "$n" -eq 50 ]; then be "els 50 cicles estan programats"; else nota "hi ha $n cicles programats de 50"; mal=1; fi
	systemctl is-active --quiet xen.timer && be "el Xen #1 continua programat" || { nota "el Xen #1 no està programat"; mal=1; }
	host=$(sed -n 's/^XEN_HOST=//p' /etc/xen-run/e21.env | tail -n 1)
	if [ "$(curl -s --max-time 10 --resolve "$host:443:127.0.0.1" -o /dev/null -w '%{http_code}' "https://$host/beta")" = 200 ]; then
		be "la pantalla de l'alta respon a https://$host/beta"
	else
		nota "la pantalla de l'alta no respon"; mal=1
	fi
	if systemctl is-active --quiet xen-beta-esborra.timer && systemctl is-active --quiet xen-beta-esborra.path; then
		be "la tasca que esborra comptes està programada"
	else
		nota "la tasca que esborra comptes no està programada"; mal=1
	fi
	# El que s'esborra també ha de marxar dels blocs lliures del disc. Si el disc
	# no ho admet, no és cap error: cal una altra manera abans del 29/12.
	systemctl enable --quiet --now fstrim.timer 2>/dev/null || true
	if n=$(fstrim -v / 2>&1) && systemctl is-active --quiet fstrim.timer; then
		be "disc: admet trim ($n)"
	else
		nota "disc: NO admet trim ($n). No has de fer res: ho arreglem nosaltres"
	fi
	if /usr/local/sbin/xen-beta-token >/dev/null 2>&1; then be "el token no veu cap repositori privat"; else nota "el token no passa la comprovació"; mal=1; fi
	if [ -n "${SENSE_AVIS:-}" ]; then :; elif systemctl start xen-avis@prova.service; then be "avís de prova a la cua: t'ha d'arribar un correu"; else nota "l'avís de prova no ha sortit"; mal=1; fi
	if [ -e "$ALTES" ]; then nota "les altes són OBERTES"; else be "les altes són tancades"; fi
	f=$(systemctl --failed --no-legend --plain | awk '{print $1}' | tr '\n' ' ')
	if [ -z "$f" ]; then be "cap servei fallat"; else nota "han fallat: $f"; mal=1; fi
	[ "$mal" -eq 0 ] || falla "alguna cosa no va bé (mira les línies NOTA)"
}

revisa() { SENSE_AVIS=1 comprova; }

# El final de la prova. No depèn d'xen-id, i és al disc: si el servidor es
# reinicia, el servei tanca les altes en arrencar, abans que la web respongui.
posa_temps() {
	cat >"$TEMPS.service" <<-FI
		[Unit]
		Description=9xADN: final de la prova de les altes
		DefaultDependencies=no
		After=local-fs.target
		Before=xen-id.service caddy.service

		[Service]
		Type=oneshot
		ExecStart=/bin/rm -f $ALTES

		[Install]
		WantedBy=multi-user.target
	FI
	cat >"$TEMPS.timer" <<-FI
		[Unit]
		Description=9xADN: final de la prova de les altes

		[Timer]
		OnActiveSec=45min
		AccuracySec=1s
	FI
	systemctl daemon-reload && systemctl -q enable xen-beta-tanca.service && systemctl restart xen-beta-tanca.timer &&
		systemctl is-active --quiet xen-beta-tanca.timer && systemctl is-enabled --quiet xen-beta-tanca.service
}

treu_temps() {
	systemctl stop xen-beta-tanca.timer 2>/dev/null || true
	systemctl -q disable xen-beta-tanca.service 2>/dev/null || true
	rm -f "$TEMPS.service" "$TEMPS.timer"
	systemctl daemon-reload
}

# Primer amb xen-id; si és trencat, esborrar el fitxer també tanca.
tanca_altes() {
	/usr/local/bin/xen-id altes tanca --fitxer "$ALTES" >/dev/null 2>&1 || true
	rm -f "$ALTES"
	[ ! -e "$ALTES" ] || falla "no s'han tancat"
}

prova() {
	[ ! -e "$ALTES" ] || falla "les altes ja són obertes"
	# Primer el tancament programat i després obrir: mai obertes sense final.
	posa_temps || { treu_temps; falla "no s'ha pogut programar el tancament. No he obert res"; }
	/usr/local/sbin/xen-beta-obre || { tanca_altes; treu_temps; falla "no s'ha obert (el motiu és a dalt)"; }
	be "altes obertes fins a les $(TZ=Europe/Madrid date -d '+45 min' +%H:%M). Es tanquen soles"
}

obre() {
	/usr/local/sbin/xen-beta-obre || falla "no s'ha obert (el motiu és a dalt)"
	treu_temps
	# Per si la prova s'ha acabat just ara.
	[ -e "$ALTES" ] || /usr/local/sbin/xen-beta-obre || falla "no s'ha obert"
	be "ALTES OBERTES"
}

tanca() {
	tanca_altes
	treu_temps
	be "altes tancades. Qui ja té compte hi continua entrant"
}

desfes() {
	tanca_altes
	treu_temps
	/usr/local/sbin/xen-beta-desfes || falla "no s'ha desfet del tot"
	be "fet"
}

case "${1:-}" in
estat | installa | comprova | revisa | prova | obre | tanca | desfes)
	[ "$(id -u)" -eq 0 ] || falla "cal sudo"
	"$1"
	;;
*)
	echo "ús: beta-vps.sh estat | installa | comprova | revisa | prova | obre | tanca | desfes" >&2
	exit 2
	;;
esac
