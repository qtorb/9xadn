package main

// B9 (doc 33 of docs/tech): the files of deploy/beta. These tests read the
// files; they install nothing. The rehearsal with systemd running is in
// docs/ops/05_beta.md and in the verification file of the PR.

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
	// The daily cycle and the birth are the same fence with another order.
	cycle, birth := deployFile(t, "beta/xen@.service"), deployFile(t, "beta/xen-neix@.service")
	treu := strings.NewReplacer("tick --data /var/lib/xens/%i --beta", "neix-placa --data /var/lib/xens/%i", "cicle diari de", "naixement a")
	want := directives(treu.Replace(cycle))
	i := slices.Index(want, "OnFailure=xen-avis@%n.service")
	if want = slices.Insert(want, i+1, "StartLimitIntervalSec=1h", "StartLimitBurst=12"); !slices.Equal(want, directives(birth)) {
		t.Errorf("xen-neix@.service is not xen@.service with another order and a limit of tries:\n%s", strings.Join(directives(birth), "\n"))
	}
	wants(t, "xen-neix@.path", deployFile(t, "beta/xen-neix@.path"), "PathExists=/var/lib/xens/%i/neix.json", "Unit=xen-neix@%i.service", "OnFailure=xen-avis@%n.service")
	wants(t, "xen@.service", cycle, hardening(t, deployFile(t, "xen.service"))...)
	wants(t, "xen@.service", cycle,
		"User=xen-%i", "Group=xen-%i", "Requires=xen-sortida.service", "ReadWritePaths=/var/lib/xens/%i", "UMask=0077",
		"RequiresMountsFor=/var/lib/xens/%i", "Slice=xen-beta.slice", "MemoryMax=768M", "MemorySwapMax=0", "CPUQuota=100%", "TasksMax=64",
		"ExecStart=/usr/local/lib/xen-beta/xen-run tick --data /var/lib/xens/%i --beta",
		"LoadCredentialEncrypted=github-beta:/etc/credstore.encrypted/xen-beta-github")
	// Neither unit runs a program of the Xen #1, nor sees its folder, the
	// accounts or the other places; only the cycle has the token.
	for name, text := range map[string]string{"xen@.service": cycle, "xen-motor@.service": motor} {
		d := strings.Join(directives(text), "\n")
		if strings.Contains(d, "/usr/local/bin") || strings.Contains(d, "PrivateUsers=no") {
			t.Errorf("%s runs a program of the Xen #1 or loses its fence", name)
		}
		if strings.Contains(d, "github-beta") != (name == "xen@.service") {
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

// xen-id of the beta is the one of E21 plus the queue (S12), less the mailbox (S23), the switch and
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
	const smtp = " --smtp-host ${SMTP_HOST} --smtp-usuari ${SMTP_USUARI} --smtp-contrasenya %d/smtp --de ${SMTP_DE}"
	conf := deployFile(t, "beta/xen-id-beta.conf")
	was, is := exec(deployFile(t, "e21/xen-id.service")), exec(conf)
	if want := strings.Replace(was, smtp, "", 1); want == was || is != want+" --cua-dir /var/lib/xen-cua --cua-clau %d/cua-clau --altes /etc/xen-run/altes --places /etc/xen-run/places.llista --esborrats /var/lib/xen-id/esborrats" {
		t.Errorf("xen-id: %q", is)
	}
	// S23: only xen-correu has the password of the mailbox, and only it
	// reaches a network; it has nothing of the accounts.
	avis := deployFile(t, "beta/xen-avis-beta.conf")
	wants(t, "xen-avis-beta.conf", avis, "StartLimitIntervalSec=1h", "StartLimitBurst=6")
	if want := strings.Replace(exec(deployFile(t, "e21/xen-avis@.service")), smtp, "", 1); exec(avis) != want+" --cua-dir /var/lib/xen-cua --cua-clau %d/cua-clau" {
		t.Errorf("xen-avis@: %q", exec(avis))
	}
	for name, text := range map[string]string{"xen-id-beta.conf": conf, "xen-avis-beta.conf": avis} {
		if d := strings.ToLower(strings.Join(directives(text), "\n")); strings.Contains(d, "smtp") {
			t.Errorf("%s has something of the mailbox", name)
		}
		wants(t, name, text, "LoadCredentialEncrypted=", "PrivateNetwork=yes", "IPAddressDeny=any", "RestrictAddressFamilies=", "RestrictAddressFamilies=AF_UNIX")
	}
	mail := deployFile(t, "beta/xen-correu.service")
	wants(t, "xen-correu.service", mail, hardening(t, deployFile(t, "e21/xen-id.service"))...)
	wants(t, "xen-correu.service", mail, "User=xencorreu", "Group=xencorreu", "Requires=xen-sortida.service", "ReadWritePaths=/var/lib/xen-cua",
		"ExecStart=/usr/local/bin/xen-id correu --cua-dir /var/lib/xen-cua --cua-clau %d/cua-clau --origen ${XEN_ORIGEN}"+smtp)
	if d := strings.Join(directives(mail), "\n"); strings.Contains(d, "xen-id-clau") || strings.Contains(d, "comptes.db") || !strings.Contains(d, " -/var/lib/xen-id ") {
		t.Error("xen-correu.service sees the accounts")
	}
	files, err := os.ReadDir(filepath.Join("..", "..", "deploy", "beta"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		for _, l := range directives(deployFile(t, "beta/"+f.Name())) {
			// xen-beta-obre is the order that opens them, and only if all is well.
			if strings.Contains(l, "altes obre") && f.Name() != "xen-beta-obre" {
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
// rule names its users: a packet of the kernel has no user, and a rule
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
		`meta skuid "xencorreu" oifname "lo" ip daddr 127.0.0.53 udp dport 53 accept`,
		`meta skuid "xencorreu" oifname "lo" ip daddr 127.0.0.53 tcp dport 53 accept`,
		`meta skuid "xencorreu" oifname "lo" counter drop`,
		`meta skuid "xencorreu" tcp dport 587 accept`,
		`meta skuid "xencorreu" counter drop`,
		`meta skuid "xenid" counter drop`,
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

// Caddy is the one of E21 but for the type of the scripts, /beta and the font
// of the app, which only comes from the app itself.
func TestBetaCaddy(t *testing.T) {
	var is []string
	fonts := 0
	for _, l := range directives(deployFile(t, "beta/Caddyfile.in")) {
		if s := strings.Replace(l, " font-src 'self';", "", 1); s != l {
			l = s
			fonts++
		}
		if l != "@modul path *.js *.mjs" && l != "rewrite /beta /beta.html" && l != `header @modul Content-Type "text/javascript; charset=utf-8"` {
			is = append(is, l)
		}
	}
	if fonts != 1 {
		t.Errorf("beta/Caddyfile.in allows the font of the app %d times, want 1", fonts)
	}
	if !slices.Equal(is, directives(deployFile(t, "e21/Caddyfile.in"))) || len(is)+3 != len(directives(deployFile(t, "beta/Caddyfile.in"))) {
		t.Error("beta/Caddyfile.in differs from e21/Caddyfile.in in more than the type of the scripts, /beta and the font")
	}
}

// Caddy comes back by itself, always, and so does the mail that says it fell.
// The file is one of the managed ones, so an update that fails removes it, and
// it is in its place before the last daemon-reload.
func TestBetaCaddyTorna(t *testing.T) {
	conf := deployFile(t, "beta/xen-caddy-beta.conf")
	if d := strings.Join(directives(conf), "\n"); d != "[Unit]\nStartLimitIntervalSec=0\n[Service]\nRestart=on-failure\nRestartSec=5s" {
		t.Errorf("xen-caddy-beta.conf: %q", d)
	}
	wants(t, "xen-avis-beta.conf", deployFile(t, "beta/xen-avis-beta.conf"), "Restart=on-failure", "RestartSec=1min")
	inst := deployFile(t, "beta/install-beta.sh")
	_, llista, _ := strings.Cut(inst, "\ngestionats() {\n")
	llista, _, _ = strings.Cut(llista, "\n}\n")
	if !strings.Contains(llista, `"$unitats/caddy.service.d/beta.conf"`) {
		t.Error("install-beta.sh: caddy.service.d/beta.conf is not managed")
	}
	posa := strings.Index(inst, " caddy.service:xen-caddy-beta.conf ")
	if posa < 0 || strings.LastIndex(inst, "\nsystemctl daemon-reload\n") < posa || strings.LastIndex(inst, "\nsystemctl restart caddy.service\n") < posa {
		t.Error("install-beta.sh: xen-caddy-beta.conf is not installed before the daemon-reload and the restart")
	}
}

// The sign-ups do not open while the privacy policy of a language has no
// address, does not answer or has something left to resolve, whatever else is right.
func TestBetaObre(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("no sh here")
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "web", "xen", "beta.js"))
	if err != nil {
		t.Fatal(err)
	}
	var linia string
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "politica: { ca: '") {
			linia = l
		}
	}
	if linia == "" {
		t.Fatal("beta.js no longer has the line that xen-beta-obre reads")
	}
	const be = "https://9xadn.com/p"
	bin := t.TempDir()
	// This curl answers without a network: /p well, /marca with a mark that
	// is not resolved, and any other address, 404.
	curl := "#!/bin/sh\nfor u; do :; done\ncase \"$u\" in */p) printf 'Politica\\n200' ;; */marca) printf 'fins al PENDENT\\n200' ;; *) printf 'no\\n404' ;; esac\n"
	if err := os.WriteFile(filepath.Join(bin, "curl"), []byte(curl), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		ca, es, en string
		obre       bool
	}{{be, be, be, true}, {"", "", "", false}, {be, "", be, false}, {be, be, "#", false}, {"http://9xadn.com/p", be, be, false},
		{be, be, "https://9xadn.com/no", false}, {be, "https://9xadn.com/marca", be, false}} {
		dir := t.TempDir()
		nova := "  politica: { ca: '" + x.ca + "', es: '" + x.es + "', en: '" + x.en + "' },"
		if err := os.WriteFile(filepath.Join(dir, "beta.js"), []byte(strings.Replace(string(b), linia, nova, 1)), 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(sh, filepath.Join("..", "..", "deploy", "beta", "xen-beta-obre"), "--nomes-politica")
		cmd.Env = append(os.Environ(), "XEN_BETA_APP="+dir, "PATH="+bin+":"+os.Getenv("PATH"))
		if out, err := cmd.CombinedOutput(); (err == nil) != x.obre {
			t.Errorf("%+v: %v\n%s", x, err, out)
		}
	}
}

// S27: once xen-id serves people again, no copy of the accounts is left that
// an undo could put back over what they did.
func TestBetaNoTornaLaBase(t *testing.T) {
	inst := deployFile(t, "beta/install-beta.sh")
	treu, engega := strings.Index(inst, "\nrm -f \"$copia/comptes.db\"\n"), strings.Index(inst, "\nsystemctl start xen-id.service\n")
	// The list an undo compares with has the place x1 already: without it, a
	// first install that fails would never be undone.
	posa, llista := strings.Index(inst, " --placa x1\n"), strings.Index(inst, `>"$copia/ocupades"`)
	if posa < 0 || llista < posa || llista > engega {
		t.Errorf("the list of places is not saved between x1 and the start of xen-id: %d %d %d", posa, llista, engega)
	}
	if treu < 0 || engega < 0 || treu > engega {
		t.Errorf("the copy of the accounts outlives the start of xen-id: %d %d", treu, engega)
	}
}

// B6: the task that empties places is installed, enabled only by its path
// and its timer, and stopped before the places by whoever stops them: when
// it ends it starts a place again.
func TestBetaEsborra(t *testing.T) {
	inst, desfes := deployFile(t, "beta/install-beta.sh"), deployFile(t, "beta/xen-beta-desfes")
	for _, w := range []string{
		"/usr/local/sbin/xen-beta-esborra ", `"$unitats/xen-beta-esborra.service"`, `"$unitats/xen-beta-esborra.path"`, `"$unitats/xen-beta-esborra.timer"`,
		"\nsystemctl enable --quiet --now xen-beta-esborra.path xen-beta-esborra.timer\n",
	} {
		if !strings.Contains(inst, w) {
			t.Errorf("install-beta.sh: no %q", w)
		}
	}
	atura, base := strings.Index(inst, "\nsystemctl stop xen-beta-esborra.path"), strings.Index(inst, "xen-id copia --db /var/lib/xen-id/comptes.db --out \"$clar/copia-beta.db\"")
	if atura < 0 || base < atura {
		t.Errorf("the task still runs when the accounts are copied: %d %d", atura, base)
	}
	// The lock of the places: the task holds it while it empties one.
	const pany = "exec 9>/var/lib/xen-beta-esborra/pany"
	agafa, usuaris := strings.Index(inst, pany), strings.Index(inst, "# --- 3.")
	if agafa < atura || agafa > usuaris {
		t.Errorf("install-beta.sh does not hold the lock from the start: %d %d %d", atura, agafa, usuaris)
	}
	// Whoever holds it waits for nobody that wants it: the undo and the task.
	surt, _, _ := strings.Cut(inst[strings.Index(inst, "\nsurt() {"):], "\n}")
	if deixa := strings.Index(surt, "exec 9>&-"); deixa < 0 || deixa > strings.Index(surt, `sh "$here/xen-beta-desfes"`) {
		t.Error("install-beta.sh undoes with the lock taken")
	}
	if deixa, passada := strings.LastIndex(inst, "\nexec 9>&-\n"), strings.Index(inst, "systemctl start xen-beta-esborra.service"); deixa < agafa || passada < deixa {
		t.Errorf("the first pass of the task waits for a lock that is taken: %d %d", deixa, passada)
	}
	if p := strings.Index(desfes, pany); p < strings.Index(desfes, "systemctl stop xen-beta-esborra.service") || p > strings.Index(desfes, "systemctl stop $llista") {
		t.Error("xen-beta-desfes does not take the lock between the task and the places")
	}
	esborra, places := strings.Index(desfes, "systemctl stop xen-beta-esborra.service"), strings.Index(desfes, "systemctl stop $llista")
	if esborra < 0 || places < esborra || strings.Count(desfes, "systemctl stop $llista") != 1 {
		t.Errorf("xen-beta-desfes stops the places before the task: %d %d", esborra, places)
	}
}

// No unit writes User=root. Next to PrivateDevices=yes, systemd then drops
// CAP_SETUID, and a task of root that runs each step as somebody else, like
// xen-beta-esborra, fails every time: seen in the VM. Without the line the
// unit runs as root all the same.
func TestCapUserRoot(t *testing.T) {
	units := 0
	err := filepath.WalkDir(filepath.Join("..", "..", "deploy"), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !slices.Contains([]string{".service", ".conf"}, filepath.Ext(path)) {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		units++
		for _, l := range directives(string(b)) {
			if k, v, _ := strings.Cut(l, "="); strings.TrimSpace(k) == "User" && slices.Contains([]string{"root", "0"}, strings.TrimSpace(v)) {
				t.Errorf("%s: %q", path, l)
			}
		}
		return nil
	})
	if err != nil || units < 15 {
		t.Fatalf("%d units: %v", units, err)
	}
}

// S34: the copies in clear of the accounts are made in memory, in a folder
// that systemd removes however the service ends, and never go to the swap.
func TestBetaCopiesEnMemoria(t *testing.T) {
	conf := deployFile(t, "beta/xen-id-copia-beta.conf")
	for _, w := range []string{"\nRuntimeDirectory=xen-beta-copia\n", "\nRuntimeDirectoryMode=0700\n", "\nMemorySwapMax=0\n"} {
		if !strings.Contains(conf, w) {
			t.Errorf("xen-id-copia-beta.conf: no %q", w)
		}
	}
	for _, f := range []string{"beta/install-beta.sh", "beta/xen-beta-copia"} {
		s := deployFile(t, f)
		if strings.Contains(s, "--out /var/") || strings.Contains(s, `--out "$id/`) {
			t.Errorf("%s: a copy in clear on the disk", f)
		}
	}
}
