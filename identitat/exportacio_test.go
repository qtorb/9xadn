package identitat_test

import (
	"errors"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

// Downloads of the organism: counted per account, written in its log
// (doc 31, P2 point 7). SYNTHETIC accounts.

func exportacions(t *testing.T, b *banc, resultat string) (n, vegades int) {
	t.Helper()
	es, err := b.m.Registre()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range es {
		if e.Tipus == "exportacio" && e.Resultat == resultat {
			n++
			vegades += e.Vegades
		}
	}
	return n, vegades
}

func TestExportacio(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	ses := b.sessio()
	// A second account, with its own session.
	uri, _, err := b.s.Alta("altre@example.org", pw)
	if err != nil {
		t.Fatal(err)
	}
	repte, err := b.s.Entra("altre@example.org", pw, ip)
	if err != nil {
		t.Fatal(err)
	}
	altra, err := b.s.SegonFactor(repte, identitat.CodiTOTP(secretDe(t, uri), b.r.t), ip)
	if err != nil {
		t.Fatal(err)
	}

	inici := b.r.t
	for i := range identitat.ExportacionsHora {
		if err := b.s.Exportacio(ses, ip); err != nil {
			t.Fatalf("download %d: %v", i+1, err)
		}
		b.r.t += 60
	}
	if n, _ := exportacions(t, b, "ok"); n != identitat.ExportacionsHora {
		t.Fatalf("%d entries for %d downloads", n, identitat.ExportacionsHora)
	}
	// One more: refused, with the moment the first of the hour leaves it.
	for range 50 {
		err := b.s.Exportacio(ses, ip)
		var e identitat.ErrEspera
		if !errors.As(err, &e) || e.Fins != inici+3600 {
			t.Fatalf("over the limit: %v", err)
		}
	}
	// The refusals write no entry each: one for the hour, when it is flushed.
	if n, _ := exportacions(t, b, "ok"); n != identitat.ExportacionsHora {
		t.Fatalf("a refused download was written as done: %d", n)
	}
	if n, _ := exportacions(t, b, "limit"); n != 0 {
		t.Fatalf("%d entries for refusals before the hour ends", n)
	}
	// The other account is not held back by this one.
	if err := b.s.Exportacio(altra, ip); err != nil {
		t.Fatalf("another account: %v", err)
	}
	// A session that is not one counts nothing.
	for _, s := range []string{"", "no-es-una-sessio", ses + "x"} {
		if err := b.s.Exportacio(s, ip); !errors.Is(err, identitat.ErrSessio) {
			t.Fatalf("session %q: %v", s, err)
		}
	}
	// One second before the first leaves the hour: still refused. Then one
	// is allowed, and only one.
	b.r.t = inici + 3600 - 1
	if err := b.s.Exportacio(ses, ip); err == nil {
		t.Fatal("allowed before the hour passed")
	}
	b.r.t = inici + 3600
	if err := b.s.Exportacio(ses, ip); err != nil {
		t.Fatalf("after the hour: %v", err)
	}
	var e identitat.ErrEspera
	if err := b.s.Exportacio(ses, ip); !errors.As(err, &e) || e.Fins != inici+60+3600 {
		t.Fatalf("the second after the hour: %v", err)
	}
	// The fifty of the first hour of the clock are one entry; the later
	// ones wait for their own hour to end.
	if n, v := exportacions(t, b, "limit"); n != 1 || v != 50 {
		t.Fatalf("refusals of the first hour: %d entries, %d times", n, v)
	}
	reg, err := b.m.Registre()
	if err != nil {
		t.Fatal(err)
	}
	if err := identitat.VerificaRegistre(reg); err != nil {
		t.Fatalf("log: %v", err)
	}
	// The person sees their downloads in their own log; the other account
	// sees one.
	mine, err := b.s.Registre(ses)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, x := range mine {
		if x.Tipus == "exportacio" && x.Resultat == "ok" {
			n++
		}
	}
	theirs, _ := b.s.Registre(altra)
	m := 0
	for _, x := range theirs {
		if x.Tipus == "exportacio" {
			m++
		}
	}
	if n != identitat.ExportacionsHora+1 || m != 1 {
		t.Fatalf("own log: %d downloads; the other's: %d", n, m)
	}
}
