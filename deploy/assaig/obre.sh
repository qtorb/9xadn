#!/bin/sh
# 9xADN · assaig: posa una política sintètica a l'app, que encara no en té, i
# obre les altes amb xen-beta-obre. Com a root, a la màquina virtual.
set -eu
[ "$(hostname)" = assaig ] || exit 1
sed -i -E "s#^([[:space:]]*politica: \{ ca: )'[^']*', es: '[^']*', en: '[^']*'#\1'https://api.github.com/politica-de-prova/ca', es: 'https://api.github.com/politica-de-prova/es', en: 'https://api.github.com/politica-de-prova/en'#" /srv/xen-web/app/beta.js
[ "${1:-}" != politica ] || exit 0
xen-beta-obre | sed 's/^/  /'
