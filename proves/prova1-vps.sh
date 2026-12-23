#!/bin/bash
# 9xADN · prova 1 (doc 28 §6), part del VPS. Corre com a albert, mai com a root.
#   prova1-vps.sh prepara        guarda la còpia .9x d'avui (abans de la pausa) i comprova el paquet
#   prova1-vps.sh assaig         prova sencera amb proveïdors falsos (stdin: frase)
#   prova1-vps.sh corre          sonda i prova de debò (stdin: tres línies en base64: anthropic, mistral, frase)
#   prova1-vps.sh neteja         esborra ~/prova-1 sencera
# No ensenya mai claus, frase, mode ni nombre d'esdeveniments del Xen.
set -euo pipefail
umask 077
D="$HOME/prova-1"
atura() { echo "ATURAT: $*"; exit 1; }
[ "$(id -u)" -ne 0 ] || atura "no com a root"
if [ "${1:-}" = neteja ]; then rm -rf -- "$D"; [ ! -e "$D" ] && echo "BÉ carpeta esborrada"; exit; fi
cd "$D" || atura "falta $D"
[ "$(stat -c %a .)" = 700 ] || atura "la carpeta no és 0700"
sha256sum -c --quiet SHA256SUMS || atura "els programes no són els revisats"
. /etc/xen-run/xen-run.env
REAL="sudo -n -u xen /usr/local/bin/xen-run verify --data $XEN_DATA --xen $XEN_ID"
AILLAT="sudo -n unshare -n sudo -n -u $(id -un)"
treu_claus() { rm -rf -- claus; jobs -p | xargs -r kill 2>/dev/null || true; }
trap treu_claus EXIT

prova() { # prova SORTIDA opcions…; la frase, a FRASE
	local out=$1 rc=0; shift
	rm -rf t "$out"; mkdir t
	printf '%s\n' "$FRASE" | ./xen-prova-model prova --in "$D/copia.9x" --xen-run "$D/xen-run" --xen-explica "$D/xen-explica" \
		--treball "$D/t" --out "$D/$out" --aillat "$AILLAT" --real "$REAL" "$@" 2> >(tee errors.txt >&2) || rc=$?
	rm -rf t; sleep 0.3
	# Un cicle que falla amb model és P5 «no» (doc 28 §4), encara que el programa en digui «invàlida».
	if [ $rc = 2 ] && grep -Eq 'R[1-5]: el cicle falla' errors.txt; then echo "P5 NO: un cicle ha fallat amb el model en marxa"; rc=1; fi
	echo "CODI $rc (0 passa, 1 falla, 2 invàlida)"
	return $rc
}
sonda() { # sonda PROVEIDOR MODEL
	rm -f s.sock
	CREDENTIALS_DIRECTORY="$D/claus" ./xen-explica serveix --socket "$D/s.sock" --proveidor "$1" --model "$2" --crides 3 &
	local p=$! rc=0
	for _ in 1 2 3 4 5 6 7 8 9 10; do [ -S s.sock ] && break; sleep 0.3; done
	SORTIDA=$(python3 -I sonda-model.py "$D/s.sock" 2>&1) || rc=1
	kill $p 2>/dev/null || true; wait $p 2>/dev/null || true
	echo "sonda $1 · $2 · $SORTIDA"
	return $rc
}
tria() { # tria PROVEIDOR PRINCIPAL ALTERNATIU -> MODEL
	local m
	for m in "$2" "$3"; do
		if sonda "$1" "$m"; then MODEL=$m; return 0; fi
		case $SORTIDA in *"error clau"*) atura "la clau de $1 no val" ;; *"error limit"*) atura "$1: falta saldo o hi ha massa crides" ;; esac
	done
	atura "cap model de $1 no ha respost bé"
}

case "${1:-}" in
prepara)
	[ ! -e copia.9x ] || atura "ja hi ha una còpia guardada"
	sudo -n cat /var/lib/xen-export/xen-latest.9x > copia.9x.part
	[ "$(head -c 4 copia.9x.part)" = 9X02 ] || atura "la còpia no és una .9x"
	mv copia.9x.part copia.9x
	echo "BÉ còpia guardada: $(stat -c '%s bytes' copia.9x), feta el $(sudo -n stat -c %y /var/lib/xen-export/xen-latest.9x)"
	;;
assaig)
	IFS= read -r FRASE
	prova assaig.json --fals
	;;
corre)
	IFS= read -r A; IFS= read -r M; IFS= read -r F
	FRASE=$(printf %s "$F" | base64 -d)
	rm -rf claus; mkdir claus
	printf %s "$A" | base64 -d > claus/anthropic-key
	printf %s "$M" | base64 -d > claus/mistral-key
	unset A M F
	abans=$($REAL) || atura "el Xen de veritat no es verifica: no començo"
	tria anthropic claude-haiku-5-5 claude-sonnet-5-6; MA=$MODEL
	tria mistral mistral-small-2603 mistral-5-flash; MM=$MODEL
	rc=0; prova prova-1-model.json --model-anthropic "$MA" --model-mistral "$MM" --claus "$D/claus" || rc=$?
	treu_claus
	despres=$($REAL) || atura "després de la prova, el Xen de veritat no es verifica"
	if [ "$abans" = "$despres" ]; then echo "BÉ P9: el Xen de veritat, igual abans i després"; else echo "MAL P9: la línia ha canviat"; rc=1; fi
	[ ! -e claus ] && echo "BÉ claus esborrades del VPS"
	exit $rc
	;;
*) atura "ordre desconeguda" ;;
esac
