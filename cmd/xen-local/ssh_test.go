//go:build unix

package main

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// The two real programs over real pipes: a fake `ssh` that runs xen-ordres,
// as the forced command of the key does. sudo cannot run xen-run here, so
// every order answers "xen": what is checked is the greeting, the lines and
// the end of the process.
func TestSSHAmbXenOrdres(t *testing.T) {
	dir, err := os.MkdirTemp("", "xl")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	// xen-ordres refuses to run as root. Where the tests are root (a
	// container), the fake ssh drops to nobody, as the key's own user would be.
	drop := ""
	if os.Geteuid() == 0 {
		if _, err := exec.LookPath("setpriv"); err != nil {
			t.Skip("root without setpriv: xen-ordres would refuse to run")
		}
		drop = "setpriv --reuid=65534 --regid=65534 --clear-groups "
		if err := os.Chmod(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(dir, "xen-ordres")
	if out, err := exec.Command("go", "build", "-o", bin, "../xen-ordres").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	script := "#!/bin/sh\nexec " + drop + bin + " --data /var/lib/xen --xen 00000000-0000-4000-8000-000000000001\n"
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	s := &session{dial: sshDial("xen-app"), now: time.Now, log: io.Discard}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for _, o := range []order{{Name: "vista"}, {Name: "fet", Proposal: 3}, {Name: "vista"}} {
		r, err := s.do(ctx, o)
		if err != nil || r.OK || r.Error != "xen" {
			t.Fatalf("%+v: %+v %v", o, r, err)
		}
	}
	if len(s.dials) != 1 {
		t.Fatalf("%d connections", len(s.dials))
	}
	// Closing ends the process on the other side.
	done := s.cur.done
	s.drop()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the ssh process did not end")
	}
	// A fake ssh that fails as a refused key does.
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte("#!/bin/sh\necho 'x@198.51.100.9: Permission denied (publickey).' >&2\nexit 255\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	s = &session{dial: sshDial("xen-app"), now: time.Now, log: io.Discard}
	if _, err := s.do(ctx, order{Name: "vista"}); err == nil || err.Error() != diagnose("permission denied", nil) {
		t.Fatalf("refused key: %v", err)
	}
}
