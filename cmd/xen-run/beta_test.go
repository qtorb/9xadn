package main

// B9 (doc 33 of docs/tech): the files of deploy/beta. These tests read the
// files; they install nothing. The rehearsal with systemd running is in
// docs/ops/05_beta.md and in the verification file of the PR.

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func deployFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "deploy", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// directives are the lines that are not comments, trimmed.
func directives(text string) []string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return out
}

func wants(t *testing.T, name, text string, lines ...string) {
	t.Helper()
	d := directives(text)
	for _, l := range lines {
		if !slices.Contains(d, l) {
			t.Errorf("%s: no %q", name, l)
		}
	}
}

// hardening is every line of a unit from NoNewPrivileges on, up to [Install].
func hardening(t *testing.T, text string) []string {
	t.Helper()
	i := strings.Index(text, "NoNewPrivileges=yes")
	if i < 0 {
		t.Fatal("no NoNewPrivileges=yes")
	}
	text, _, _ = strings.Cut(text[i:], "[Install]")
	return directives(text)
}

func TestBetaUnits(t *testing.T) {
	motor := deployFile(t, "beta/xen-motor@.service")
	for _, l := range hardening(t, deployFile(t, "e21/xen-motor.service")) {
		// With PrivateUsers, SO_PEERCRED shows every client as 65534.
		if l != "PrivateUsers=yes" {
			wants(t, "xen-motor@.service", motor, l)
		}
	}
	wants(t, "xen-motor@.service", motor,
		"User=xen-%i", "Group=xen-motors", "ReadWritePaths=/var/lib/xens/%i", "RuntimeDirectoryMode=0750", "UMask=0077",
		"RequiresMountsFor=/var/lib/xens/%i", "Slice=xen-beta.slice", "MemoryMax=256M", "MemorySwapMax=0", "CPUQuota=50%", "TasksMax=64",
		"ExecStart=/usr/local/lib/xen-beta/xen-motor serveix --data /var/lib/xens/%i --socket /run/xen-motors/%i/motor.sock --client ${XEN_API_UID}")
	cycle := deployFile(t, "beta/xen@.service")
	wants(t, "xen@.service", cycle, hardening(t, deployFile(t, "xen.service"))...)
	wants(t, "xen@.service", cycle,
		"User=xen-%i", "Group=xen-%i", "Requires=xen-sortida.service", "ReadWritePaths=/var/lib/xens/%i", "UMask=0077",
		"RequiresMountsFor=/var/lib/xens/%i", "Slice=xen-beta.slice", "MemoryMax=768M", "MemorySwapMax=0", "CPUQuota=100%", "TasksMax=64",
		"ExecStart=/usr/local/lib/xen-beta/xen-cicle /var/lib/xens/%i",
		"LoadCredentialEncrypted=github-token:/etc/credstore.encrypted/xen-beta-github")
	// Neither unit runs a program of the Xen #1, nor sees its folder, the
	// accounts or the other places; only the cycle has the token.
	for name, text := range map[string]string{"xen@.service": cycle, "xen-motor@.service": motor} {
		d := strings.Join(directives(text), "\n")
		if strings.Contains(d, "/usr/local/bin") || strings.Contains(d, "PrivateUsers=no") {
			t.Errorf("%s runs a program of the Xen #1 or loses its fence", name)
		}
		if strings.Contains(d, "github-token") != (name == "xen@.service") {
			t.Errorf("%s: the token goes to the cycle only", name)
		}
		if !strings.Contains(d, "InaccessiblePaths=-/var/lib/xen -/var/lib/xen-id ") || strings.Count(d, "ReadWritePaths=") != 1 {
			t.Errorf("%s sees more than its place", name)
		}
	}
	for _, l := range directives(deployFile(t, "beta/xen@.timer")) {
		if strings.HasPrefix(l, "On") || l == "Persistent=true" {
			t.Errorf("xen@.timer: %q", l)
		}
	}
	api := deployFile(t, "beta/xen-api-beta.conf")
	wants(t, "xen-api-beta.conf", api, "MemoryMax=384M", "SupplementaryGroups=xen-motors", "LoadCredential=llista:/etc/xen-run/places-motors.llista")
	if d := strings.Join(directives(api), "\n"); !strings.Contains(d, " --llista %d/llista --motors /run") || strings.Contains(d, "--compte") {
		t.Error("xen-api-beta.conf does not serve the closed list")
	}
	wants(t, "xen-beta.slice", deployFile(t, "beta/xen-beta.slice"), "MemoryMax=50%")
	wants(t, "var-lib-xens.mount", deployFile(t, "beta/var-lib-xens.mount"), "Options=loop,usrquota,nosuid,nodev,noexec")
}

// xen-id of the beta is the one of E21 plus the queue (S12), the switch and
// the places; and nothing of deploy/beta opens the sign-ups.
func TestBetaComptes(t *testing.T) {
	exec := func(text string) string {
		last := ""
		for _, l := range directives(text) {
			if strings.HasPrefix(l, "ExecStart=/") {
				last = l
			}
		}
		return last
	}
	was, is := exec(deployFile(t, "e21/xen-id.service")), exec(deployFile(t, "beta/xen-id-beta.conf"))
	if was == "" || is != was+" --cua-dir /var/lib/xen-id/cua --altes /etc/xen-run/altes --places /etc/xen-run/places.llista" {
		t.Errorf("xen-id: %q", is)
	}
	files, err := os.ReadDir(filepath.Join("..", "..", "deploy", "beta"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		for _, l := range directives(deployFile(t, "beta/"+f.Name())) {
			if strings.Contains(l, "altes obre") {
				t.Errorf("%s opens the sign-ups: %q", f.Name(), l)
			}
		}
	}
	inst := deployFile(t, "beta/install-beta.sh")
	_, places, _ := strings.Cut(inst, "# Places que una alta pot ocupar")
	places, _, _ = strings.Cut(places, "places.llista")
	if strings.Contains(places, `"x1`) || !strings.Contains(inst, `echo "x1 /run/xen-motor/motor.sock"`) {
		t.Error("x1, the place of the Xen #1, is in the places of the sign-ups or not in the list of xen-api")
	}
}

// The firewall, the cycle and the installer name the same 50 users. Every
// rule names the interval: a packet of the kernel has no user, and a rule
// without it would drop the network of the whole server.
func TestBetaFirewall(t *testing.T) {
	d := directives(deployFile(t, "beta/xen-sortida-beta.nft"))
	want := []string{
		"chain sortida_beta {",
		"type filter hook output priority filter; policy accept;",
		`meta skuid 60101-60150 oifname "lo" ip daddr 127.0.0.53 udp dport 53 accept`,
		`meta skuid 60101-60150 oifname "lo" ip daddr 127.0.0.53 tcp dport 53 accept`,
		`meta skuid 60101-60150 oifname "lo" counter drop`,
		"meta skuid 60101-60150 tcp dport 443 accept",
		"meta skuid 60101-60150 counter drop",
		"}",
	}
	if !slices.Equal(d, want) {
		t.Errorf("xen-sortida-beta.nft:\n%s", strings.Join(d, "\n"))
	}
	wants(t, "xen@.service", deployFile(t, "beta/xen@.service"), `ExecStartPre=/bin/sh -c 'u=$(id -u) && [ "$u" -ge 60101 ] && [ "$u" -le 60150 ]'`)
	inst := deployFile(t, "beta/install-beta.sh")
	if !strings.Contains(inst, "uid_base=60100 ") || !strings.Contains(inst, "seq -f 'b%02g' 1 50") {
		t.Error("install-beta.sh makes other users")
	}
}

// Caddy is the one of E21 but for the type of ninex.mjs.
func TestBetaCaddy(t *testing.T) {
	var is []string
	for _, l := range directives(deployFile(t, "beta/Caddyfile.in")) {
		if l != "@modul path *.mjs" && l != `header @modul Content-Type "text/javascript; charset=utf-8"` {
			is = append(is, l)
		}
	}
	if !slices.Equal(is, directives(deployFile(t, "e21/Caddyfile.in"))) || !strings.Contains(deployFile(t, "beta/Caddyfile.in"), "@modul path *.mjs") {
		t.Error("beta/Caddyfile.in differs from e21/Caddyfile.in in more than ninex.mjs")
	}
}
