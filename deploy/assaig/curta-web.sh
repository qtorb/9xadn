#!/bin/bash
# g.sh VM PORT N : short run of a package that only changes web/, over a machine that is up (vm11: rc1; vm12: e9ea693). N: a new account.
cd /home/user/vm$1; P=/home/user/rc2/nou2; export S=/home/user/vm$1/s CAPTURES=/home/user/rc2/captures-nou2-vm$1 PORT=$((6000 + $2)); mkdir -p $CAPTURES
J() { DESFASE=$(( $(./s date +%s) - $(date +%s) )) timeout 900 node /home/user/rc2/assaig/pantalles.js $1 $2; echo "pantalles, $1: $?"; }
./s 'rm -rf assaig nou; mkdir -p nou'; ./s-cp $P/doble nou/doble; ./s-cp $P/paquet nou/paquet; ./s-cp /home/user/rc2/assaig assaig
./s 'echo "######## el paquet"; sha256sum nou/doble/*; echo "######## actualitza.sh"; sudo bash assaig/actualitza.sh nou/doble 1 2 3; echo "actualitza: $?"
echo "######## el que hi ha instal·lat és el del paquet"; cd nou/paquet; sha256sum --quiet -c SHA256SUMS; echo "paquet: $?"
for x in web-xen/*; do [ ${x#web-xen/} = beta.js ] || sudo cmp $x /srv/xen-web/app/${x#web-xen/} || echo "  MAL: $x"; done; sudo cmp deploy/xen-caddy-beta.conf /etc/systemd/system/caddy.service.d/beta.conf && echo "  bé: el fitxer de Caddy"
sudo cp ~/assaig/falsos.py /opt/assaig/falsos.py; sudo touch /opt/assaig/estat/vius /opt/assaig/estat/hostil; sudo systemctl restart assaig-github assaig-smtp; sleep 5'
ssh -N -i key -p $2 -o UserKnownHostsFile=known -o LogLevel=ERROR -L $PORT:127.0.0.1:443 ubuntu@127.0.0.1 & T=$!; sleep 5
echo "######## pantalles.js, alta"; J alta $3
echo "######## pantalles.js, avui"; J avui $3
echo "######## baixats.py"; python3 /home/user/rc2/assaig/baixats.py $CAPTURES/baixat.csv $CAPTURES/baixat.pdf; echo "baixats: $?"
echo "######## pantalles.js, mides"; J mides $3
kill $T; ./s 'systemctl --failed --no-legend'; echo TOT-G
