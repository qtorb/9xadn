//go:build !js

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/web"
)

// The other tests open the switch with a page that may be opened: what
// they test is the switch. This one tests the refusal.
func init() { potObrir = func() error { return nil } }

func TestAltesNoSObrenAmbLAvisPendent(t *testing.T) {
	defer func(f func() error) { potObrir = f }(potObrir)
	f := filepath.Join(t.TempDir(), "altes")
	for _, e := range []error{web.ErrAvisPendent, web.ErrPolitica} {
		potObrir = func() error { return e }
		var out, errs strings.Builder
		if c := run([]string{"altes", "obre", "--fitxer", f}, nil, &out, &errs); c != 1 || out.String() != "" || !strings.Contains(errs.String(), e.Error()) {
			t.Fatalf("%v: %d %q %q", e, c, out.String(), errs.String())
		}
		if _, err := os.Lstat(f); !os.IsNotExist(err) {
			t.Fatalf("%v: the switch was written", e)
		}
		if altesFitxer(f)() {
			t.Fatal("open")
		}
	}
	// Closing and asking never depend on the page.
	for _, v := range []string{"tanca", "estat"} {
		if c := run([]string{"altes", v, "--fitxer", f}, nil, &strings.Builder{}, &strings.Builder{}); c != 0 {
			t.Errorf("%s: %d", v, c)
		}
	}
	// The command asks the page this binary carries.
	potObrir = web.PotObrir
	var out, errs strings.Builder
	c := run([]string{"altes", "obre", "--fitxer", f}, nil, &out, &errs)
	if err := web.PotObrir(); (err == nil) != (c == 0) || (err == nil) != altesFitxer(f)() {
		t.Fatalf("page says %v and the command ended %d", err, c)
	}
}
