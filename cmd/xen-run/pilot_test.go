package main

// P1 (doc 31 of docs/tech, points 1, 2, 6 and 7): the files of deploy/pilot.
// These tests read the files; they install nothing.

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func pilotFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "deploy", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// directives are the lines of a unit that are not comments, trimmed.
func directives(text string) []string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return out
}

func has(text, line string) bool {
	for _, l := range directives(text) {
		if l == line {
			return true
		}
	}
	return false
}

// hardening is every line of a unit from NoNewPrivileges on, up to [Install].
func hardening(t *testing.T, text string) []string {
	t.Helper()
	i := strings.Index(text, "NoNewPrivileges=yes")
	if i < 0 {
		t.Fatal("no NoNewPrivileges=yes")
	}
	text = text[i:]
	if j := strings.Index(text, "[Install]"); j >= 0 {
		text = text[:j]
	}
	return directives(text)
}

func TestPilotUnits(t *testing.T) {
	motor, old := pilotFile(t, "pilot/xen-motor@.service"), pilotFile(t, "e21/xen-motor.service")
	// The motor of a pilot Xen is as closed as the one of Xen #1, but for
	// PrivateUsers: with it, SO_PEERCRED shows every client as 65534.
	for _, l := range hardening(t, old) {
		if l == "PrivateUsers=yes" {
			continue
		}
		if !has(motor, l) {
			t.Errorf("xen-motor@.service lost %q", l)
		}
	}
	for _, l := range []string{
		"User=xen-%i", "Group=xen-motors", "PrivateNetwork=yes", "IPAddressDeny=any", "RestrictAddressFamilies=AF_UNIX",
		"ReadWritePaths=/var/lib/xens/%i", "RuntimeDirectory=xen-motors/%i", "RuntimeDirectoryMode=0750", "UMask=0077",
		"ExecStart=/usr/local/bin/xen-motor serveix --data /var/lib/xens/%i --xen ${XEN_ID} --socket /run/xen-motors/%i/motor.sock --client ${XEN_API_UID}",
	} {
		if !has(motor, l) {
			t.Errorf("xen-motor@.service: no %q", l)
		}
	}
	if strings.Contains(strings.Join(directives(motor), "\n"), "PrivateUsers") {
		t.Error("xen-motor@.service: PrivateUsers and --client do not go together")
	}

	cycle, oldCycle := pilotFile(t, "pilot/xen@.service"), pilotFile(t, "xen.service")
	for _, l := range hardening(t, oldCycle) {
		if !has(cycle, l) {
			t.Errorf("xen@.service lost %q", l)
		}
	}
	for _, l := range []string{
		"User=xen-%i", "Group=xen-%i", "Requires=xen-sortida.service", "ReadWritePaths=/var/lib/xens/%i", "UMask=0077",
		"ExecStart=/usr/local/bin/xen-run tick --data /var/lib/xens/%i --xen ${XEN_ID} $XEN_PERMET $XEN_OPCIONS",
	} {
		if !has(cycle, l) {
			t.Errorf("xen@.service: no %q", l)
		}
	}
	// No token and no outside model in the template (point 7).
	for _, word := range []string{"LoadCredential", "SetCredential", "xen-explica", "--socket", "AF_UNIX", "GITHUB_TOKEN"} {
		if strings.Contains(strings.Join(directives(cycle), "\n"), word) {
			t.Errorf("xen@.service has %q", word)
		}
	}
	// Each Xen sees its own folder only: no unit names the folder of all.
	for name, text := range map[string]string{"xen@.service": cycle, "xen-motor@.service": motor} {
		for _, l := range directives(text) {
			if strings.HasPrefix(l, "ReadWritePaths=") && l != "ReadWritePaths=/var/lib/xens/%i" {
				t.Errorf("%s: %q", name, l)
			}
		}
		if !strings.Contains(text, "InaccessiblePaths=-/var/lib/xen -/var/lib/xen-id ") {
			t.Errorf("%s can see the folder of Xen #1 or of the accounts", name)
		}
	}

	timer := pilotFile(t, "pilot/xen@.timer")
	if !has(timer, "Persistent=false") || !has(timer, "RandomizedDelaySec=0") || !has(timer, "Unit=xen@%i.service") {
		t.Error("xen@.timer: Persistent=false, RandomizedDelaySec=0 and its unit")
	}
	for _, l := range directives(timer) {
		if strings.HasPrefix(l, "On") {
			t.Errorf("xen@.timer carries an hour of its own: %q", l)
		}
	}

	api := pilotFile(t, "pilot/xen-api-llista.conf")
	for _, l := range []string{
		"SupplementaryGroups=xen-motors", "LoadCredential=llista:/etc/xen-run/xens.llista", "ExecStart=", "InaccessiblePaths=-/var/lib/xens",
		"ExecStart=/usr/local/bin/xen-api serveix --escolta unix:/run/xen-api/api.sock --origen ${XEN_ORIGEN} --id unix:/run/xen-id/id.sock --llista %d/llista --motors /run/xen-motors",
	} {
		if !has(api, l) {
			t.Errorf("xen-api-llista.conf: no %q", l)
		}
	}
	if d := strings.Join(directives(api), "\n"); strings.Contains(d, "--compte") || strings.Contains(d, "--motor ") {
		t.Error("xen-api-llista.conf keeps the form of one Xen")
	}

	one := pilotFile(t, "pilot/xen-motor-1.conf")
	for _, l := range []string{
		"Group=xen-motors", "PrivateUsers=no", "RuntimeDirectory=xen-motors/1", "ExecStart=",
		"ExecStart=/usr/local/bin/xen-motor serveix --data ${XEN_DATA} --xen ${XEN_ID} --socket /run/xen-motors/1/motor.sock --client ${XEN_API_UID} $XEN_MOTOR_OPCIONS",
	} {
		if !has(one, l) {
			t.Errorf("xen-motor-1.conf: no %q", l)
		}
	}
	if env := directives(pilotFile(t, "pilot/pilot.env")); len(env) != 1 || env[0] != "XEN_API_UID=" {
		t.Errorf("pilot.env: %v", env)
	}
}

// The firewall and the cycle unit name the same interval of UIDs, and the
// interval holds as many Xens as the list of xen-api (256).
func TestPilotUIDs(t *testing.T) {
	nft := pilotFile(t, "pilot/xen-sortida-xens.nft")
	rules := directives(nft)
	want := []string{
		"chain sortida_xens {",
		"type filter hook output priority filter; policy accept;",
		`oifname "lo" accept`,
		"ct state established,related accept",
		"meta skuid 60100-60355 tcp dport 443 accept",
		"meta skuid 60100-60355 counter drop",
		"}",
	}
	if strings.Join(rules, "\n") != strings.Join(want, "\n") {
		t.Fatalf("xen-sortida-xens.nft:\n%s", strings.Join(rules, "\n"))
	}
	pre := regexp.MustCompile(`(?m)^ExecStartPre=/bin/sh -c 'u=\$\(id -u\) && \[ "\$u" -ge (\d+) \] && \[ "\$u" -le (\d+) \]'$`).FindStringSubmatch(pilotFile(t, "pilot/xen@.service"))
	if pre == nil || pre[1] != "60100" || pre[2] != "60355" {
		t.Fatalf("xen@.service does not check the interval of the firewall: %v", pre)
	}
	if 60355-60100+1 != 256 {
		t.Fatal("the interval is not 256 UIDs")
	}
}

// systemd reads the templates, and refuses a timer with no hour. Skipped
// where systemd-analyze is not installed (Windows, macOS).
func TestPilotSystemd(t *testing.T) {
	tool, err := exec.LookPath("systemd-analyze")
	if err != nil {
		t.Skip("no systemd-analyze")
	}
	dir := t.TempDir()
	put := func(name, from string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(from), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"pilot/xen@.service", "pilot/xen@.timer", "pilot/xen-motor@.service", "e21/xen-api.service", "e21/xen-motor.service", "e21/xen-id.service", "e21/xen-avis@.service", "e21/xen-sortida.service"} {
		put(filepath.Base(f), pilotFile(t, f))
	}
	put("xen-api.service.d/llista.conf", pilotFile(t, "pilot/xen-api-llista.conf"))
	put("xen-motor.service.d/pilot.conf", pilotFile(t, "pilot/xen-motor-1.conf"))
	verify := func(units ...string) string {
		args := []string{"verify", "--recursive-errors=no"}
		for _, u := range units {
			args = append(args, filepath.Join(dir, u))
		}
		cmd := exec.Command(tool, args...)
		cmd.Env = append(os.Environ(), "SYSTEMD_UNIT_PATH="+dir)
		out, _ := cmd.CombinedOutput()
		var bad []string
		for _, l := range strings.Split(string(out), "\n") {
			// The binaries are not installed where the tests run.
			if l != "" && !strings.Contains(l, "is not executable") && !strings.Contains(l, "No such file or directory") {
				bad = append(bad, l)
			}
		}
		return strings.Join(bad, "\n")
	}
	if out := verify("xen@7.timer"); !strings.Contains(out, "lacks value setting") {
		t.Fatalf("a timer with no hour was accepted: %q", out)
	}
	put("xen@7.timer.d/hora.conf", "[Timer]\nOnCalendar=*-*-* 11:00:00 UTC\n")
	if out := verify("xen@7.service", "xen@7.timer", "xen-motor@7.service", "xen-api.service", "xen-motor.service"); out != "" {
		t.Fatalf("systemd-analyze verify:\n%s", out)
	}
}
