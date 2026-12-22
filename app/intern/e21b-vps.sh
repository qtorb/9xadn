#!/bin/bash
# 9xADN · E21b guiada al VPS (runbook docs/ops/02_e21.md §4). CTO, 22/12/2026.
#
#        bash e21b-vps.sh abans            només mira si es pot fer (no cal sudo)
#   sudo bash e21b-vps.sh installa [age1…] comptes, app, Caddy i ports 80 i 443
#        bash e21b-vps.sh comprova         només mira (no cal sudo)
#   sudo bash e21b-vps.sh desfes           tanca els ports i atura l'app
#
# Es pot tornar a executar: no sobreescriu mai el compte ni la clau del servidor.
# Si falla quan ja ha obert els ports, els torna a tancar.
set -euo pipefail
export LC_ALL=C.UTF-8 PATH=/usr/sbin:/usr/bin:/sbin:/bin

BASE=$(cd "$(dirname "$0")" && pwd)
ENV=/etc/xen-run/e21.env
CLAU=/etc/credstore.encrypted/xen-id-clau
DB=/var/lib/xen-id/comptes.db
HOST=app.9xadn.com
CONTACTE=albert@9xadn.com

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

demana() { # demana TEXT → resposta sense espais als extrems
	local r
	read -r -p "   $1: " r </dev/tty
	r=${r//$'\r'/}
	r=${r#"${r%%[![:space:]]*}"}
	printf '%s' "${r%"${r##*[![:space:]]}"}"
}

es_correu() { [[ "$1" =~ ^[A-Za-z0-9._+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$ ]]; }

# adreces_dns TIPUS: les adreces d'$HOST segons el DNS.
adreces_dns() { getent "$1" "$HOST" | awk '{ print $1 }' | sort -u || true; }

abans() {
	local ara u v pr propies
	pas "Comprovacions abans de tocar res"
	[ -e /etc/xen-run/e21a.fet ] || falla "primer cal l'E21a (el doble clic 1-INSTALLA de l'altre paquet)"
	ara=$((10#$(date -u +%H) * 60 + 10#$(date -u +%M)))
	if { [ $ara -ge 140 ] && [ $ara -le 170 ]; } || { [ $ara -ge 220 ] && [ $ara -le 270 ]; } || { [ $ara -ge 350 ] && [ $ara -le 375 ]; }; then
		falla "ara són les $(date -u +%H:%M) UTC, massa a prop del reinici (02:30), del cicle (04:00) o de la còpia (06:00). Torna-ho a provar d'aquí a una hora"
	fi
	for u in xen-motor.service xen-sortida.service xen.timer; do
		systemctl is-active --quiet "$u" || falla "$u no funciona: passa abans el 2-COMPROVA de l'E21a"
	done
	v=$(systemctl --failed --no-legend --plain | awk '{print $1}')
	[ -z "$v" ] || falla "hi ha serveis fallats: $v"
	be "l'E21a va bé i no és mala hora"
	(cd "$BASE" && sha256sum --quiet -c SHA256SUMS) || falla "algun fitxer no és el revisat"
	be "tots els fitxers són els revisats"
	propies=$(ip -o addr show scope global | awk '{ sub("/.*", "", $4); print $4 }')
	v=$(adreces_dns ahostsv4)
	[ -n "$v" ] || falla "$HOST encara no existeix. Falta el registre A al panell d'OVHcloud, o encara s'està propagant"
	for pr in $v; do
		grep -qxF "$pr" <<<"$propies" || falla "$HOST porta a una altra adreça, no a aquest VPS. Revisa el destí del registre A"
	done
	for pr in $(getent ahostsv6 "$HOST" | awk '$1 !~ /^::ffff:/ { print $1 }' | sort -u); do
		grep -qxF "$pr" <<<"$propies" || falla "$HOST té un registre AAAA que no porta a aquest VPS. Esborra'l al panell"
	done
	be "$HOST porta a aquest VPS"
}

paquets() {
	pas "1/8 · Caddy, age i qrencode (paquets d'Ubuntu)"
	if ! command -v caddy >/dev/null || ! command -v age >/dev/null || ! command -v qrencode >/dev/null; then
		export DEBIAN_FRONTEND=noninteractive NEEDRESTART_SUSPEND=1
		apt-get -q -o DPkg::Lock::Timeout=180 update >/dev/null || falla "no s'han pogut llegir els paquets d'Ubuntu"
		apt-get -q -y -o DPkg::Lock::Timeout=180 install --no-install-recommends caddy age qrencode >/dev/null || falla "no s'han pogut instal·lar els paquets"
		# El paquet engega Caddy amb una pàgina de mostra (els ports són tancats).
		systemctl disable --now caddy.service 2>/dev/null
	fi
	be "caddy $(caddy version | cut -d' ' -f1), age i qrencode"
}

configura() { # configura CLAU_AGE
	pas "2/8 · Configuració"
	posa XEN_HOST "$HOST"
	posa XEN_ORIGEN "https://$HOST"
	posa SEGURETAT_CONTACTE "$CONTACTE"
	# e21.env ve de l'E21a: aquestes línies poden no ser-hi.
	if ! [[ "$(valor AGE_DESTINATARI)" =~ ^age1[a-z0-9]{58}$ ]]; then
		[[ "${1:-}" =~ ^age1[a-z0-9]{58}$ ]] || falla "falta la clau pública age de la còpia dels comptes"
		posa AGE_DESTINATARI "$1"
	fi
	if [ ! -s "$CLAU" ]; then
		[ ! -e "$DB" ] || falla "hi ha comptes però no la clau que els obre: no toco res"
		openssl rand -hex 32 | systemd-creds encrypt --with-key=host --name=clau - "$CLAU.nou" 2>/dev/null
		chmod 0400 "$CLAU.nou" && mv -f "$CLAU.nou" "$CLAU"
		be "clau del servidor creada i desada xifrada"
	else
		be "la clau del servidor ja hi era: no es toca"
	fi
}

programes() {
	pas "3/8 · Instal·lar els programes (res no s'engega encara)"
	sh "$BASE/deploy/install-e21.sh" b "$BASE" "$BASE/SHA256SUMS" >"$BASE/installa.log" 2>&1 || {
		tail -n 15 "$BASE/installa.log" | sed 's/^/   | /'
		falla "la instal·lació s'ha aturat"
	}
	# L'script de l'E21 hi posa l'enviament de la còpia en clar (.tar.gz), però
	# des del 21/12 la còpia del Xen és la .9x xifrada (runbook 01 §12.3).
	cat >/usr/local/sbin/xen-copia-envia.nou <<'FI'
#!/bin/sh
# 9xADN · l'única cosa que pot fer la clau xen_copia: sense ordre, envia la
# còpia del Xen (la .9x xifrada, si n'hi ha); amb «comptes», la dels comptes.
case "${SSH_ORIGINAL_COMMAND:-}" in
"")
	[ ! -e /var/lib/xen-export/xen-latest.9x ] || exec cat /var/lib/xen-export/xen-latest.9x
	exec cat /var/lib/xen-export/xen-latest.tar.gz
	;;
comptes) exec cat /var/lib/xen-export/comptes-latest.db.age ;;
*) echo "xen-copia-envia: ordre no admesa" >&2; exit 1 ;;
esac
FI
	chmod 0755 /usr/local/sbin/xen-copia-envia.nou
	mv -f /usr/local/sbin/xen-copia-envia.nou /usr/local/sbin/xen-copia-envia
	be "instal·lat"
}

# comptes_ref: la referència de l'únic compte, o res.
comptes_ref() {
	[ -e "$DB" ] || return 0
	runuser -u xenid -- /usr/local/bin/xen-id compte --db "$DB"
}

compte() {
	local ref adreca pw pw2 out uri
	pas "4/8 · El teu compte de l'app"
	ref=$(comptes_ref) || falla "no s'han pogut llegir els comptes"
	if [ -n "$ref" ]; then
		be "el compte ja existeix: entra amb el correu, la contrasenya i el codi que ja tens"
	else
		echo "   Serà el correu i la contrasenya per entrar a l'app. Crea la contrasenya a Proton Pass."
		while :; do
			adreca=$(demana "El teu correu per entrar a l'app")
			es_correu "$adreca" || { nota "«$adreca» no sembla una adreça"; continue; }
			read -rs -p "   Contrasenya nova de l'app (no es veurà): " pw </dev/tty; echo
			read -rs -p "   Un altre cop: " pw2 </dev/tty; echo
			pw=${pw//$'\r'/} pw2=${pw2//$'\r'/}
			[ "$pw" = "$pw2" ] || { nota "no coincideixen; torna-hi"; continue; }
			if out=$(printf '%s\n' "$pw" | systemd-run --collect --wait --pipe --quiet -p User=xenid -p Group=xenid-sock \
				-p StateDirectory=xen-id -p StateDirectoryMode=0700 -p UMask=0077 -p LoadCredentialEncrypted=clau:"$CLAU" \
				/bin/sh -c 'exec /usr/local/bin/xen-id alta --db "$1" --clau "$CREDENTIALS_DIRECTORY/clau" --correu "$2" 2>&1' _ "$DB" "$adreca"); then
				break
			fi
			[ -z "$(comptes_ref)" ] || falla "l'alta ha quedat a mig fer"
			case "$out" in
			*"xen-id: contrasenya: "* | *"adreça"*) nota "no ha acceptat les dades: ${out##*xen-id: }" ;;
			*) falla "no s'ha pogut crear el compte: ${out##*xen-id: }" ;;
			esac
		done
		unset pw pw2
		uri=$(grep -m1 '^otpauth://' <<<"$out") || falla "l'alta no ha donat el codi d'autenticació"
		echo
		echo "   A. Escaneja aquest codi amb l'app d'autenticació del mòbil:"
		echo
		printf '%s' "$uri" | qrencode -t ansiutf8 -m 2
		echo "   Si no es pot escanejar, escriu-hi aquesta clau: $(sed -n 's/.*[?&]secret=\([A-Z2-7]*\).*/\1/p' <<<"$uri")"
		echo
		echo "   B. Copia aquests codis de recuperació a Proton Pass. Només surten ara:"
		echo
		sed -n '/^Codis de recuperació:/,$p' <<<"$out" | tail -n +2
		echo
		echo "   No enganxis res d'això al fil."
		while [ "$(demana "Quan tinguis A i B, escriu FET i prem Intro" | tr '[:upper:]' '[:lower:]')" != fet ]; do :; done
		unset out uri
		printf '\033[2J\033[3J\033[H'
		be "compte creat"
		ref=$(comptes_ref) || falla "no s'han pogut llegir els comptes"
	fi
	[[ "$ref" =~ ^[0-9a-f]{16}$ ]] || falla "la referència del compte no és bona"
	posa XEN_COMPTE "$ref"
}

serveis() {
	local u
	pas "5/8 · Engegar els comptes i l'app (els ports encara són tancats)"
	systemctl restart xen-sortida.service || falla "el tallafoc de sortida no s'ha carregat"
	nft list table inet xen_sortida | grep -q 'dport { 80, 443 } accept' || falla "falta la regla de Caddy al tallafoc"
	for u in xen-id xen-api; do
		systemctl enable "$u.service" 2>/dev/null
		systemctl restart "$u.service" || true
	done
	sleep 3
	for u in xen-id xen-api; do
		systemctl is-active --quiet "$u.service" || {
			journalctl -u "$u.service" -n 8 --no-pager -o cat | sed 's/^/   | /'
			falla "$u no funciona"
		}
		[ -S "/run/$u/${u#xen-}.sock" ] || falla "$u no ha obert el socket"
		be "$u funciona"
	done
}

# web CAMÍ → codi HTTP, amb el certificat i el nom comprovats, des del VPS.
web() { curl -s -o /dev/null -m 10 -w '%{http_code}' --resolve "$HOST:443:127.0.0.1" "https://$HOST$1" 2>/dev/null || true; }

obre() {
	local i
	pas "6/8 · Obrir els ports 80 i 443 i demanar el certificat"
	ufw allow 80/tcp >/dev/null && ufw allow 443/tcp >/dev/null || falla "ufw no ha obert els ports"
	systemctl enable caddy.service 2>/dev/null
	systemctl restart caddy.service || falla "Caddy no s'ha engegat"
	for i in $(seq 40); do
		[ "$(web /)" = 200 ] && break
		[ "$i" -lt 40 ] || {
			journalctl -u caddy.service -n 100 --no-pager -o cat | grep -o '"error":"[^}]*' | tail -n 3 | cut -c1-300 | sed 's/^/   | /' || true
			falla "el certificat no arriba (Let's Encrypt)"
		}
		sleep 3
	done
	be "https://$HOST respon amb un certificat bo"
}

proves() {
	local c
	pas "7/8 · Sense entrar, no es veu res del Xen"
	[ "$(web /api/xen/avui)" = 401 ] || falla "l'app no exigeix entrar"
	be "sense sessió, l'app no dona cap dada (401)"
	c=$(curl -s -m 10 -D - -o /dev/null --resolve "$HOST:443:127.0.0.1" "https://$HOST/" | tr '[:upper:]' '[:lower:]')
	grep -q '^strict-transport-security:' <<<"$c" || falla "falta la capçalera HSTS"
	grep -q '^content-security-policy:' <<<"$c" || falla "falta la capçalera CSP"
	if grep -q '^server:' <<<"$c"; then falla "surt la capçalera Server"; fi
	[ "$(web /.well-known/security.txt)" = 200 ] || falla "falta security.txt"
	be "capçaleres de seguretat i security.txt"
}

copies() {
	pas "8/8 · Còpia dels comptes i vigilància del certificat"
	systemctl enable --now xen-id-copia.timer xen-certificat.timer 2>/dev/null
	systemctl start xen-id-copia.service || falla "la còpia dels comptes falla"
	[ "$(stat -c '%U:%G %a' /var/lib/xen-export/comptes-latest.db.age)" = "root:copia 640" ] || falla "els permisos de la còpia no són els que toquen"
	systemctl start xen-certificat.service || falla "la comprovació del certificat falla"
	be "la còpia surt xifrada, i el certificat es mira cada dia"
	touch /etc/xen-run/e21b.fet
}

comprova() {
	local mal=0 v u
	pas "Estat del VPS · $(date -u '+%d/%m/%Y %H:%M UTC')"
	echo "   engegat des de: $(uptime -s) UTC"
	v=$(systemctl --failed --no-legend --plain | awk '{print $1}' | tr '\n' ' ')
	if [ -z "$v" ]; then be "cap servei fallat"; else printf '   MAL  serveis fallats: %s\n' "$v"; mal=1; fi
	for u in xen-sortida.service xen-motor.service xen-id.service xen-api.service caddy.service xen.timer xen-id-copia.timer xen-certificat.timer; do
		if systemctl is-active --quiet "$u" && systemctl is-enabled --quiet "$u"; then be "$u funciona"; else
			printf '   MAL  %s no funciona o no arrencaria després d'\''un reinici\n' "$u"
			mal=1
		fi
	done
	for v in "/ 200" "/api/xen/avui 401"; do
		u=$(web "${v% *}")
		if [ "$u" = "${v#* }" ]; then be "https://$HOST${v% *} respon $u, com ha de fer"; else
			printf '   MAL  https://%s%s respon %s i hauria de ser %s\n' "$HOST" "${v% *}" "$u" "${v#* }"
			mal=1
		fi
	done
	v=$(systemctl show -p ExecMainExitTimestamp --value xen.service)
	if [ -z "$v" ]; then
		nota "el cicle diari encara no ha corregut des de l'últim reinici (és a les 04:00 UTC)"
	elif [ "$(systemctl show -p Result --value xen.service)" = success ]; then
		be "últim cicle correcte: $v"
	else
		echo "   MAL  l'últim cicle ha fallat: $v"
		mal=1
	fi
	echo "   pròxim cicle: $(systemctl show -p NextElapseUSecRealtime --value xen.timer)"
	if grep -q '^SMTP_HOST=pendent.invalid$' "$ENV"; then
		nota "avisos per correu PENDENTS: tampoc no pots recuperar la contrasenya per correu"
	fi
	if [ "$mal" = 0 ]; then printf '\n   TOT BÉ\n'; else
		printf '\n   HI HA COSES MALAMENT: enganxa-ho al fil del CTO.\n'
		return 1
	fi
}

desfes() {
	pas "Tancar l'app (el compte es conserva)"
	ufw delete allow 80/tcp >/dev/null 2>&1 || true
	ufw delete allow 443/tcp >/dev/null 2>&1 || true
	systemctl disable --now caddy.service xen-api.service xen-id.service xen-id-copia.timer xen-certificat.timer 2>/dev/null || true
	systemctl reset-failed
	be "ports 80 i 443 tancats, i app aturada"
	systemctl is-active --quiet xen.timer || falla "xen.timer no funciona"
	be "el cicle diari continua actiu"
}

case "${1:-}" in
abans) abans ;;
comprova) comprova ;;
installa | desfes)
	[ "$(id -u)" -eq 0 ] || falla "cal sudo"
	if [ "$1" = desfes ]; then
		desfes
		exit 0
	fi
	OBERT="" c=0
	trap 'c=$?; if [ "$c" -ne 0 ] && [ -n "$OBERT" ]; then OBERT=; desfes; fi' EXIT
	abans
	paquets
	configura "${2:-}"
	programes
	compte
	OBERT=1
	serveis
	obre
	proves
	copies
	comprova
	OBERT=
	printf '\n   APP INSTAL·LADA. Ara es reinicia el VPS per comprovar que tot torna sol.\n'
	;;
*)
	echo "ús: e21b-vps.sh abans | installa [age1…] | comprova | desfes" >&2
	exit 2
	;;
esac
