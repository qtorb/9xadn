#!/bin/sh
# 9xADN · assaig: posa una política sintètica a l'app, que encara no en té, i
# obre les altes amb xen-beta-obre. Com a root, a la màquina virtual.
set -eu
[ "$(hostname)" = assaig ] || exit 1
sed -i -E "s#^([[:space:]]*politica: \{ ca: )'[^']*', es: '[^']*', en: '[^']*'#\1'https://assaig.test/ca', es: 'https://assaig.test/es', en: 'https://assaig.test/en'#" /srv/xen-web/app/beta.js
xen-beta-obre | sed 's/^/  /'
