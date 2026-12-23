//go:build linux

package main

import (
	"bytes"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/comptes/sqlite"
	"github.com/qtorb/9xadn/identitat"
)

// S24: what the user «copia» can send to the laptop has nothing of another
// account nor of a place. It runs the script of deploy/beta that makes the
// copies and the one of deploy/e21 that sends them, with the folders moved
// under a temporary one and with age, runuser, chgrp and install replaced:
// this age does not encrypt, so what goes in is seen. SYNTHETIC accounts.
func TestCopiaQueSurt(t *testing.T) {
	for _, o := range []string{"sh", "tar", "find", "df", "sed"} {
		if _, err := exec.LookPath(o); err != nil {
			t.Skipf("no %s here", o)
		}
	}
	arrel := t.TempDir()
	bin := filepath.Join(arrel, "bin")
	for _, d := range []string{"bin", "etc/xen-run", "var/lib/xen-id", "var/lib/xen-export", "var/lib/xens/b01/80f2a7c8-299c-47eb-aa91-6460fb0c5ccb", "var/lib/xens/b02", "var/lib/xen-beta-copies", "run/xen-beta-copia"} {
		if err := os.MkdirAll(filepath.Join(arrel, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	escriu := func(name, text string) {
		if err := os.WriteFile(name, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// runuser -u U -- ORDRE…; xen-id is this test binary.
	escriu(filepath.Join(bin, "runuser"), "#!/bin/sh\nshift 3\nexec \"$@\"\n")
	escriu(filepath.Join(bin, "age"), "#!/bin/sh\nexec cat\n")
	escriu(filepath.Join(bin, "chgrp"), "#!/bin/sh\n[ \"$1\" = copia ]\n")
	escriu(filepath.Join(bin, "install"), "#!/bin/sh\nexit 0\n")
	jo, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	escriu(filepath.Join(bin, "xen-id"), "#!/bin/sh\necho \" $*\" >>'"+arrel+"/ordres'\nXEN_ID_COM_A_ORDRE=1 exec '"+jo+"' \"$@\"\n")
	const u, anna = "00000000000000a1", "00000000000000a2"
	escriu(filepath.Join(arrel, "etc/xen-run/e21.env"), "XEN_COMPTE="+u+"\nAGE_DESTINATARI=age1sintetica\n")
	c, err := sqlite.Obre(filepath.Join(arrel, "var/lib/xen-id/comptes.db"))
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []identitat.Compte{{Id: "u@example.org", Correu: "u@example.org", Ref: u}, {Id: "anna@example.org", Correu: "anna@example.org", Ref: anna, Placa: "b01"}} {
		if err := c.Desa(k); err != nil {
			t.Fatal(err)
		}
	}
	c.Tanca()
	// An entry of the log, chained as the server writes it.
	if codi := run([]string{"placa", "--db", filepath.Join(arrel, "var/lib/xen-id/comptes.db"), "--compte", u, "--placa", "x1"}, nil, io.Discard, io.Discard); codi != 0 {
		t.Fatal("placa", codi)
	}
	escriu(filepath.Join(arrel, "var/lib/xens/b01/80f2a7c8-299c-47eb-aa91-6460fb0c5ccb/trajectory.json"), "ORGANISME-DE-L-ANNA")
	vella := filepath.Join(arrel, "var/lib/xen-beta-copies/comptes-20200101T000000Z.db.age")
	escriu(vella, "vella")
	if err := exec.Command("touch", "-d", "11 days ago", vella).Run(); err != nil {
		t.Fatal(err)
	}

	guio := func(name string) string {
		b, err := os.ReadFile(filepath.Join("..", "..", "deploy", name))
		if err != nil {
			t.Fatal(err)
		}
		s := strings.NewReplacer("/usr/local/bin/", bin+"/", "/var/lib/", arrel+"/var/lib/", "/run/", arrel+"/run/", "/etc/", arrel+"/etc/").Replace(string(b))
		f := filepath.Join(arrel, filepath.Base(name))
		escriu(f, s)
		return f
	}
	env := append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"))
	cmd := exec.Command("sh", guio("beta/xen-beta-copia"))
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil || len(out) != 0 {
		t.Fatalf("xen-beta-copia: %v\n%s", err, out)
	}

	// The full copies are there, for the server only, and the old one is not.
	dins := filepath.Join(arrel, "var/lib/xen-beta-copies")
	es, _ := os.ReadDir(dins)
	var noms []string
	for _, e := range es {
		noms = append(noms, e.Name()[:4])
		if fi, _ := e.Info(); fi.Mode().Perm() != 0o600 {
			t.Errorf("%s: mode %v", e.Name(), fi.Mode())
		}
		if b, _ := os.ReadFile(filepath.Join(dins, e.Name())); strings.HasPrefix(e.Name(), "comptes-") && !bytes.Contains(b, []byte("anna@example.org")) {
			t.Error("the copy of the server does not have every account")
		}
	}
	if strings.Join(noms, " ") != "b01- comp" {
		t.Errorf("copies in the server: %v", noms)
	}

	// Everything the only command of «copia» can send, with any order.
	envia := guio("e21/xen-copia-envia")
	var surt []byte
	for _, ordre := range []string{"", "comptes", "b01", "comptes-latest.db.age", "../xen-beta-copies/comptes"} {
		cmd := exec.Command("sh", envia)
		cmd.Env = append(env, "SSH_ORIGINAL_COMMAND="+ordre)
		out, _ := cmd.Output()
		if (ordre == "comptes") != (len(out) > 0) {
			t.Errorf("order %q sends %d bytes", ordre, len(out))
		}
		surt = append(surt, out...)
	}
	// And everything in the only folder it can read.
	filepath.WalkDir(filepath.Join(arrel, "var/lib/xen-export"), func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			b, _ := os.ReadFile(p)
			surt = append(surt, b...)
			if d.Name() != "comptes-latest.db.age" {
				t.Errorf("%s is in the folder of «copia»", d.Name())
			}
		}
		return err
	})
	if !bytes.Contains(surt, []byte("u@example.org")) {
		t.Error("the laptop does not get the account of the administrator")
	}
	// Not «b01» alone: the hashes of the log are random and hold it now and then.
	for _, no := range []string{"anna", anna, "ORGANISME", `"b01"`} {
		if bytes.Contains(surt, []byte(no)) {
			t.Errorf("%q, of another account, can leave the server", no)
		}
	}
	un, err := os.ReadFile(filepath.Join(arrel, "var/lib/xen-export/comptes-latest.db.age"))
	if err != nil {
		t.Fatal(err)
	}
	obert := filepath.Join(arrel, "un.db")
	escriu(obert, string(un))
	cu, err := sqlite.Obre(obert)
	if err != nil {
		t.Fatal(err)
	}
	if ps, err := cu.Places(); err != nil || len(ps) != 1 || ps["x1"] == "" {
		t.Errorf("places in the copy for the laptop: %v %v", ps, err)
	}
	cu.Tanca()
	// If reading the database fails halfway, the good copy stays (review of
	// PR 197), and nothing half written is left.
	bona := filepath.Join(arrel, "var/lib/xen-export/comptes-latest.db.age")
	abans, _ := os.ReadFile(bona)
	for _, falla := range []string{"copia.db", "un.db"} {
		escriu(filepath.Join(bin, "runuser"), "#!/bin/sh\nshift 3\ncase \"$1 $2\" in \"cat \"*/"+falla+") exit 1 ;; esac\nexec \"$@\"\n")
		cmd := exec.Command("sh", filepath.Join(arrel, "xen-beta-copia"))
		cmd.Env = env
		if err := cmd.Run(); err == nil {
			t.Errorf("a copy that could not read %s ended well", falla)
		}
		if ara, _ := os.ReadFile(bona); !bytes.Equal(ara, abans) || len(ara) == 0 {
			t.Errorf("a copy that could not read %s replaced the good one", falla)
		}
		if n, _ := filepath.Glob(filepath.Join(arrel, "var/lib/xen-export/.*")); len(n) != 0 {
			t.Errorf("left behind: %v", n)
		}
	}
	// No copy in clear is left behind, and none was made on the disk (S34).
	if es, err := os.ReadDir(filepath.Join(arrel, "run/xen-beta-copia")); err != nil || len(es) != 0 {
		t.Errorf("left in memory: %v %v", es, err)
	}
	ordres, _ := os.ReadFile(filepath.Join(arrel, "ordres"))
	if n := strings.Count(string(ordres), " --out "+arrel+"/run/xen-beta-copia/"); n == 0 || n != strings.Count(string(ordres), " --out ") {
		t.Errorf("a copy in clear on the disk:\n%s", ordres)
	}
	es, _ = os.ReadDir(filepath.Join(arrel, "var/lib/xen-id"))
	for _, e := range es {
		if !strings.HasPrefix(e.Name(), "comptes.db") {
			t.Errorf("%s was left next to the database", e.Name())
		}
	}
}

// TestMain lets the test binary be xen-id for the scripts it runs.
func TestMain(m *testing.M) {
	if os.Getenv("XEN_ID_COM_A_ORDRE") != "" {
		os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
	}
	os.Exit(m.Run())
}
