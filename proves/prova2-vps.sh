#!/bin/bash
# 9xADN · prova 2 (doc 29 §4), part del VPS. Corre com a albert; el registre, sempre com a xen; root només mou carpetes i serveis.
#   prova2-vps.sh posa          instal·la el binari de la prova a /usr/local/lib/xen-prova2 (no toca el del servei)
#   prova2-vps.sh frase         diu si la frase de l'entrada és la de la còpia
#   prova2-vps.sh pausa         passos 1 a 3 i la guarda del vespre
#   prova2-vps.sh estat         pas 4 (M5) i pas 8: el Xen del VPS continua en pausa i igual
#   prova2-vps.sh torna HASH    passos 9 i 10 (entrada: frase; la còpia, a ~/prova-2/torna.9x)
#   prova2-vps.sh reprèn        marxa enrere abans del pas 9: el Xen continua aquí
#   prova2-vps.sh final         pas 13
#   prova2-vps.sh neteja        pas 14
# No ensenya mai la frase, el mode ni el contingut del registre.
set -euo pipefail
umask 077
D="$HOME/prova-2"; L=/usr/local/lib/xen-prova2; X=$L/xen-run
VELL=/var/lib/xen-abans-prova2; NOU=/var/lib/xen-torna
SORTEIG=${SORTEIG:-/var/lib/xen-sorteig/sorteig.json}
EMPREMTA=${EMPREMTA:-e42f4aff48cc2ce03de6e1e09bc656876e40b2ad8cde129e75f4d0b3d7cac868}
SERVEIS="xen-motor.service xen-api.service"
atura() { echo "ATURAT: $*"; exit 1; }
be() { echo "BÉ   $*   [$(date -u +%FT%TZ)]"; }
[ "$(id -u)" -ne 0 ] || atura "no com a root"
mkdir -p "$D"
. /etc/xen-run/xen-run.env
VIU="$XEN_DATA/$XEN_ID"
xen() { sudo -n -u xen "$X" "$@"; }
camp() { sed -n "s/^$1: //p"; } # camp NOM < identitat
id_de() { xen identitat --data "$1" --xen "$XEN_ID"; }
avui() { date -u +%F; }
engega() { sudo -n systemctl enable --now $SERVEIS 2>/dev/null; }
treu_guarda() { sudo -n systemctl disable --now xen-prova2-guarda.timer 2>/dev/null || true; }

case "${1:-}" in
posa)
	cd "$D"; sha256sum -c --quiet SHA256SUMS || atura "el binari no és el revisat"
	sudo -n install -d -m 0755 -o root -g root $L
	sudo -n install -m 0755 -o root -g root xen-run $L/xen-run
	sudo -n install -m 0755 -o root -g root guarda.sh $L/guarda.sh
	be "binari de la prova posat; el del servei no s'ha tocat"
	;;
frase)
	IFS= read -r F
	[ "$F" = "$(sudo -n head -n 1 /etc/xen-run/frase-copia)" ] && be "la frase és la de la còpia" || atura "la frase no és la de la còpia"
	;;
pausa)
	[ ! -e "$D/sortida" ] || atura "la pausa ja s'ha fet"
	! sudo -n test -e $VELL && ! sudo -n test -e $NOU || atura "hi ha carpetes d'una prova anterior"
	i=$(id_de "$XEN_DATA")
	[ "$(camp 'últim cicle' <<<"$i")" = "$(avui)" ] || atura "el cicle d'avui encara no és fet"
	[ "$(camp 'en pausa' <<<"$i")" = no ] || atura "el Xen ja és en pausa"
	be "pas 1: cicle del $(avui) fet"
	# La guarda, abans de la pausa: si res no torna, el Xen es reprèn sol.
	sudo -n tee /etc/systemd/system/xen-prova2-guarda.service >/dev/null <<-S
		[Unit]
		Description=9xADN prova 2: reprendre el Xen si no ha tornat
		StartLimitIntervalSec=0
		[Service]
		Type=oneshot
		Restart=on-failure
		RestartSec=15min
		ExecStart=/bin/bash $L/guarda.sh
	S
	sudo -n tee /etc/systemd/system/xen-prova2-guarda.timer >/dev/null <<-S
		[Unit]
		Description=9xADN prova 2: guarda del vespre
		[Timer]
		OnCalendar=${GUARDA:?falta GUARDA}
		Persistent=true
		[Install]
		WantedBy=timers.target
	S
	sudo -n systemctl daemon-reload
	sudo -n systemctl enable --now xen-prova2-guarda.timer 2>/dev/null
	# disable, i no només stop: el VPS es pot reiniciar sol a les 02:30 UTC.
	sudo -n systemctl disable --now $SERVEIS 2>/dev/null
	xen pause --data "$XEN_DATA" --xen "$XEN_ID" >/dev/null || { engega; treu_guarda; atura "no s'ha pogut posar en pausa"; }
	be "pas 2: Xen en pausa, app aturada, guarda programada per a $GUARDA"
	sudo -n systemctl start xen-export.service || atura "l'exportació ha fallat (el Xen és en pausa: fes «reprèn»)"
	sudo -n cat /var/lib/xen-export/xen-latest.9x > "$D/sortida.9x"
	i=$(id_de "$XEN_DATA"); printf '%s\n' "$i" > "$D/sortida"
	be "pas 3: còpia de sortida feta"
	echo "HASH $(camp registre <<<"$i")"; echo "CAPÇALERA $(camp capçalera <<<"$i")"
	;;
estat)
	i=$(id_de "$XEN_DATA")
	[ "$(camp registre <<<"$i")" = "$(camp registre < "$D/sortida")" ] || atura "M5: algú ha escrit al Xen del VPS; mana el del VPS i la prova es repeteix"
	[ "$(camp 'en pausa' <<<"$i")" = sí ] || atura "M5: el Xen del VPS no és en pausa"
	be "el Xen del VPS és en pausa i igual que a la sortida"
	if [ "${2:-}" = servei ]; then
		sudo -n journalctl -u xen.service --since "$(avui) 03:59:00 UTC" --no-pager -o cat | grep "Xen en pausa: cap lectura, cap cicle" >/dev/null || atura "M5: el servei de les 04:00 UTC no diu que era en pausa"
		be "M5: el servei de les 04:00 UTC no ha llegit res"
	fi
	;;
torna)
	H=${2:?falta el hash del portàtil}
	IFS= read -r F
	bash "$0" estat
	[ "$(date -u +%s)" -lt "$(date -u -d "${LIMIT:?falta LIMIT}" +%s)" ] || atura "massa tard: ja és l'hora de la guarda"
	sudo -n rm -rf -- $NOU
	sudo -n install -d -m 0700 -o xen -g xen $NOU $NOU/buida
	sudo -n install -m 0600 -o xen -g xen "$D/torna.9x" $NOU/torna.9x
	sudo -n install -m 0600 -o xen -g xen "$D/sortida.9x" $NOU/sortida.9x
	printf '%s\n' "$F" | xen importa --data $NOU/dades --in $NOU/torna.9x >/dev/null || atura "M2: no s'ha pogut importar"
	i=$(id_de $NOU/dades)
	[ "$(camp registre <<<"$i")" = "$H" ] || atura "M2: el hash no és el del portàtil"; be "M2: tornada byte a byte"
	xen verify --data $NOU/dades --xen "$XEN_ID" >/dev/null || atura "M3: verify falla"
	printf '%s\n' "$F" | xen importa --data $NOU/buida/dades --in $NOU/sortida.9x >/dev/null || atura "M3: la còpia de sortida no s'importa"
	[ "$(id_de $NOU/buida/dades | camp registre)" = "$(camp registre < "$D/sortida")" ] || atura "M3: hash diferent"
	be "M3: es reprodueix de zero al VPS"
	printf '%s\n' "$F" | xen identitat --data $NOU/dades --xen "$XEN_ID" --conte $NOU/sortida.9x | grep 'prefix exacte: sí' >/dev/null || atura "M4: el registre vell no és prefix del nou"
	[ "$(camp capçalera <<<"$i")" = "$(camp capçalera < "$D/sortida")" ] || atura "M4: capçalera diferent"
	be "M4: mateixa identitat, memòria sencera"
	unset F
	# Pas 10. Si res falla, la carpeta vella torna al seu lloc.
	enrere() {
		trap - ERR
		if sudo -n test -e "$VELL/$XEN_ID"; then
			! sudo -n test -e "$VIU" || sudo -n mv "$VIU" "$NOU/fallida"
			sudo -n mv "$VELL/$XEN_ID" "$VIU"
		fi
		xen resume --data "$XEN_DATA" --xen "$XEN_ID" >/dev/null 2>&1 || true
		sudo -n systemctl start xen.timer; engega
		sudo -n systemctl start xen.service || true
		atura "pas 10: ha fallat; el Xen d'abans torna a ser al seu lloc"
	}
	trap enrere ERR
	sudo -n systemctl stop xen.timer
	if systemctl is-active --quiet xen.service; then false; fi
	bash "$0" estat >/dev/null
	sudo -n install -d -m 0700 -o xen -g xen $VELL
	sudo -n mv "$VIU" "$VELL/$XEN_ID"
	sudo -n mv "$NOU/dades/$XEN_ID" "$VIU"
	[ "$(id_de "$XEN_DATA" | camp registre)" = "$H" ]
	[ "$(sudo -n -u xen sha256sum "$SORTEIG" | cut -d' ' -f1)" = "$EMPREMTA" ]
	xen verify --data "$XEN_DATA" --xen "$XEN_ID" --sorteig "$SORTEIG" >/dev/null

	be "M11: el sorteig encara val"
	xen resume --data "$XEN_DATA" --xen "$XEN_ID" >/dev/null
	trap - ERR
	treu_guarda
	sudo -n systemctl start xen.timer; engega
	systemctl is-active --quiet xen.timer $SERVEIS || echo "AVÍS: algun servei no ha arrencat"
	touch "$D/tornat"
	be "pas 10: Xen represa, temporitzador i app en marxa"
	;;
reprèn)
	[ ! -e "$D/tornat" ] || atura "el Xen ja ha tornat"
	bash "$0" estat
	xen resume --data "$XEN_DATA" --xen "$XEN_ID" >/dev/null
	treu_guarda; engega
	sudo -n systemctl start xen.service || atura "represa, però el cicle d'avui ha fallat"
	be "el Xen continua al VPS; prova no feta"
	;;
final)
	[ -e "$D/tornat" ] || atura "el Xen no ha tornat"
	a=$(xen show --data "$XEN_DATA" --xen "$XEN_ID" | sed -n 's/^cicle [0-9]* · dia \([0-9]*\)$/\1/p' | tail -n 3 | tr '\n' ' ')
	h=$(( $(date -u +%s) / 86400 ))
	[ "$a" = "$((h - 2)) $((h - 1)) $h " ] || atura "M8: els tres últims cicles no són els d'abans-d'ahir, ahir i avui"
	be "M8: un cicle, i només un, cada un dels tres dies"
	xen identitat --data "$XEN_DATA" --xen "$XEN_ID" --conte "$VELL/$XEN_ID/trajectory.json" | grep 'prefix exacte: sí' >/dev/null || atura "M4: el registre vell no és prefix"
	[ "$(id_de "$XEN_DATA" | camp capçalera)" = "$(camp capçalera < "$D/sortida")" ] || atura "M4: capçalera diferent"
	be "M4: el mateix Xen, amb tota la memòria"
	xen verify --data "$XEN_DATA" --xen "$XEN_ID" >/dev/null || atura "M3: verify falla"
	touch "$D/passada"; be "PROVA 2 PASSA"
	;;
neteja)
	[ -e "$D/passada" ] || atura "només després de «final»"
	sudo -n rm -rf -- $VELL $NOU $L /etc/systemd/system/xen-prova2-guarda.service /etc/systemd/system/xen-prova2-guarda.timer
	sudo -n systemctl daemon-reload
	rm -rf -- "$D"; echo "BÉ   restes de la prova esborrades del VPS"
	;;
*) atura "ordre desconeguda" ;;
esac
