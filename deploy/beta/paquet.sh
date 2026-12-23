#!/bin/sh
# 9xADN · prepara la carpeta que es porta al servidor per a la beta amb compte
# (doc 33, B9; runbook docs/ops/05_beta.md). Des de l'arrel del repositori:
#
#   sh deploy/beta/paquet.sh DESTÍ
#
# DESTÍ no ha d'existir. Hi queden els quatre binaris, deploy/ i web-xen/, amb
# SHA256SUMS. Treu l'empremta de SHA256SUMS, que cobreix tota la resta.
set -eu
dest=${1:?ús: paquet.sh DESTÍ}
[ -f deploy/beta/install-beta.sh ] || { echo "paquet.sh: executa'l des de l'arrel del repositori" >&2; exit 1; }
mkdir "$dest"
for c in xen-run xen-motor xen-id xen-api; do
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o "$dest/$c" "./cmd/$c"
done
mkdir "$dest/deploy" "$dest/web-xen"
cp deploy/beta/* "$dest/deploy/"
for f in web/xen/*; do
	case "$f" in *.py | */qr_check.mjs) continue ;; esac
	cp "$f" "$dest/web-xen/"
done
(cd "$dest" && sha256sum xen-run xen-motor xen-id xen-api deploy/* web-xen/* >SHA256SUMS && sha256sum SHA256SUMS)
