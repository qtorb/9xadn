#!/bin/sh
# 9xADN · posa la màquina virtual de l'assaig com el servidor abans de la beta:
# el Xen #1 (v2), l'E21 a i b amb els seus instal·ladors, i serveis falsos de
# GitHub i de correu. TOT SINTÈTIC. Mai en un servidor de veritat.
#
#   sudo sh prepara.sh E21DIR     (binaris, deploy/ i web-xen/ d'una versió anterior)
set -eu
e21=$(cd "$1" && pwd)
here=$(cd "$(dirname "$0")" && pwd)
[ "$(systemd-detect-virt)" = qemu ] || { echo "només a la màquina virtual" >&2; exit 1; }
[ "$(hostname)" = assaig ] || { echo "només a la màquina «assaig»" >&2; exit 1; }
host=app.assaig.localhost
# La màquina no té sortida, i aquesta espera de la imatge d'Ubuntu falla sempre:
# es treu perquè «systemctl --failed» només parli del que s'assaja.
systemctl mask --quiet systemd-networkd-wait-online.service
systemctl reset-failed systemd-networkd-wait-online.service 2>/dev/null || true

# CA i certificats de prova.
d=/opt/assaig
install -d -m 0755 $d $d/estat
install -d -m 0700 $d/bustia
cp "$here/falsos.py" $d/
cd $d
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 30 -subj '/CN=CA assaig' -keyout ca.key -out ca.crt 2>/dev/null
for n in api.github.com smtp.assaig.test; do
	openssl req -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -subj "/CN=$n" -keyout $n.key -out $n.csr 2>/dev/null
	printf 'subjectAltName=DNS:%s\n' $n >$n.ext
	openssl x509 -req -in $n.csr -CA ca.crt -CAkey ca.key -CAcreateserial -days 30 -extfile $n.ext -out $n.crt 2>/dev/null
done
cp ca.crt /usr/local/share/ca-certificates/assaig.crt
update-ca-certificates >/dev/null

# GitHub i el correu viuen en un altre espai de xarxa: s'hi arriba per una
# interfície de veritat, i el tallafoc de sortida s'hi aplica com a internet.
cat >$d/xarxa.sh <<'E'
#!/bin/sh
set -e
ip netns add fora
ip link add as0 type veth peer name as1 netns fora
ip addr add 10.99.0.1/24 dev as0
ip link set as0 up
ip -n fora addr add 10.99.0.2/24 dev as1
ip -n fora link set as1 up
ip -n fora link set lo up
E
cat >/etc/systemd/system/assaig-xarxa.service <<E
[Unit]
After=network-pre.target
[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/bin/sh $d/xarxa.sh
[Install]
WantedBy=multi-user.target
E
for s in github:api.github.com:estat smtp:smtp.assaig.test:bustia; do
	k=${s%%:*} r=${s#*:}
	cat >/etc/systemd/system/assaig-$k.service <<E
[Unit]
Requires=assaig-xarxa.service
After=assaig-xarxa.service
[Service]
NetworkNamespacePath=/run/netns/fora
ExecStart=/usr/bin/python3 $d/falsos.py $k 10.99.0.2 $d/${r%%:*}.crt $d/${r%%:*}.key $d/${r#*:}
Restart=always
[Install]
WantedBy=multi-user.target
E
done
grep -q api.github.com /etc/hosts || echo "10.99.0.2 api.github.com smtp.assaig.test" >>/etc/hosts
grep -q "$host" /etc/hosts || echo "127.0.0.1 $host" >>/etc/hosts
systemctl daemon-reload
systemctl enable --quiet --now assaig-xarxa.service assaig-github.service assaig-smtp.service

# Runbook 01: usuaris, el Xen #1 (v2) i el seu cicle.
install -d -m 0700 /etc/credstore.encrypted
id copia >/dev/null 2>&1 || useradd --system --user-group --create-home --home-dir /var/lib/xen-copia --shell /bin/sh copia
install -d -m 0750 -o root -g copia /var/lib/xen-export
sh "$e21/install.sh" "$e21/xen-run" "$(sha256sum "$e21/xen-run" | cut -d' ' -f1)" >/dev/null
xen=$(runuser -u xen -- xen-run crea --data /var/lib/xen --graph projectes --font github:exemple/un | head -n 1)
sed -i "s/^XEN_ID=.*/XEN_ID=$xen/" /etc/xen-run/xen-run.env
sed -e 's/--permet github:qtorb[^ ]* //g' -e 's/--mode agenda/--permet github:exemple\/un --mode agenda/' "$e21/xen-v2.conf" >/etc/systemd/system/xen.service.d/v2.conf
printf 'github_pat_SINTETICxen1' | systemd-creds encrypt --name=github-token - /etc/credstore.encrypted/github-token
systemctl daemon-reload
systemctl enable --quiet --now xen.timer

# Runbook 02: E21 a i b, amb els seus instal·ladors.
printf 'sintetica' | systemd-creds encrypt --name=smtp - /etc/credstore.encrypted/xen-id-smtp
openssl rand -hex 32 | systemd-creds encrypt --name=clau - /etc/credstore.encrypted/xen-id-clau
age-keygen -o $d/age.key 2>/dev/null
cat >/etc/xen-run/e21.env <<E
XEN_HOST=$host
XEN_ORIGEN=https://$host
XEN_ALERTA=alerta@assaig.test
SMTP_HOST=smtp.assaig.test
SMTP_USUARI=compte@assaig.test
SMTP_DE=notify@assaig.test
AGE_DESTINATARI=$(age-keygen -y $d/age.key)
SEGURETAT_CONTACTE=seguretat@assaig.test
XEN_COMPTE=
XEN_MOTOR_OPCIONS=
E
getent group xenapi-sock >/dev/null || groupadd --system xenapi-sock
id xenapi >/dev/null 2>&1 || useradd --system --gid xenapi-sock --home-dir /nonexistent --no-create-home --shell /usr/sbin/nologin xenapi
systemctl stop caddy
sh "$e21/deploy/install-e21.sh" a "$e21" "$e21/SHA256SUMS" | tail -n 1
systemctl enable --quiet --now xen-sortida.service xen-motor.service
sh "$e21/deploy/install-e21.sh" b "$e21" "$e21/SHA256SUMS" | tail -n 1
systemctl enable --quiet --now xen-id.service
printf 'una frase de pas ben llarga per al compte u\n' |
	systemd-run --wait --pipe --quiet -p User=xenid -p Group=xenid-sock -p StateDirectory=xen-id -p StateDirectoryMode=0700 \
		-p LoadCredentialEncrypted=clau:/etc/credstore.encrypted/xen-id-clau /bin/sh -c \
		'exec /usr/local/bin/xen-id alta --db /var/lib/xen-id/comptes.db --clau "$CREDENTIALS_DIRECTORY/clau" --correu u@assaig.test' >$d/compte1
chmod 0600 $d/compte1
ref=$(runuser -u xenid -- xen-id compte --db /var/lib/xen-id/comptes.db)
sed -i "s/^XEN_COMPTE=.*/XEN_COMPTE=$ref/" /etc/xen-run/e21.env
systemctl enable --quiet --now xen-api.service xen-id-copia.timer
nft -f /etc/xen-run/xen-sortida.nft
systemctl enable --quiet caddy
systemctl restart caddy
# Sense internet falla sempre, i no és de la beta.
systemctl mask --quiet --now fwupd-refresh.timer fwupd-refresh.service
# La CA interna de Caddy, com una de coneguda: a internet el certificat és de veritat.
for _ in $(seq 30); do curl -s "https://$host/" >/dev/null || curl -sk "https://$host/" >/dev/null; f=$(find /var/lib/caddy -name root.crt | head -n 1); [ -z "$f" ] || break; sleep 2; done
cp "$f" /usr/local/share/ca-certificates/caddy-assaig.crt
update-ca-certificates >/dev/null
systemctl start xen.service

# El que demana la beta: el token i un repo privat per comprovar-lo.
echo albert/privat >/etc/xen-run/beta-privats
echo "servidor sintètic a punt: $(systemctl is-active xen-motor xen-id xen-api caddy xen-sortida | tr '\n' ' ')"
