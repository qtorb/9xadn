#!/bin/sh
# 9xADN · assaig del naixement a una plaça (B4 i B9). Com a root, a la màquina
# virtual, amb la beta instal·lada:  sh neix.sh bNN propietari/nom…
# Demana el naixement al motor de la plaça, com ho fa xen-api.
set -u
[ "$(hostname)" = assaig ] || exit 1
b=$1
shift
ordre() { setpriv --reuid xenapi --regid xen-motors --clear-groups python3 - "/run/xen-motors/$b/motor.sock" "$@" <<'E'
import json, socket, sys
s = socket.socket(socket.AF_UNIX); s.settimeout(20); s.connect(sys.argv[1])
s.sendall(json.dumps({"ordre": "neix", "repos": sys.argv[2:]} if sys.argv[2:] else {"ordre": "naixement"}).encode()); s.shutdown(1)
b = b""
while d := s.recv(65536): b += d
r = json.loads(b); print(json.dumps(r.get("naixement") or r.get("error") or r))
E
}
echo "  $b demana $*: $(ordre "$@")"
for _ in $(seq 60); do
	e=$(ordre)
	case "$e" in *preparant*) sleep 1 ;; *) break ;; esac
done
echo "  $b: $e"
