//go:build !js

package main

import (
	"fmt"
	"testing"
	"time"
)

// S2 of the independent review (issue 167), as in xen-id: a full table of
// addresses must not keep new clients out, and one /48 must not be 65,536
// clients. The addresses are the ones reserved for documentation.

func apiLimit(max int) (*api, *time.Time) {
	ara := time.Unix(1798761600, 0)
	return &api{ara: func() time.Time { return ara }, ips: map[string]*comptador{}, ipsMax: max}, &ara
}

func TestTaulaPlena(t *testing.T) {
	a, ara := apiLimit(100)
	v4 := func(i int) string { return fmt.Sprintf("198.51.%d.%d", i/250, i%250+1) }
	for i := range 100 {
		if a.limit(v4(i)) {
			t.Fatalf("client %d refused", i)
		}
		*ara = ara.Add(100 * time.Millisecond)
	}
	// New clients keep coming in: before, every one of them was refused.
	for i := 100; i < 150; i++ {
		if a.limit(v4(i)) {
			t.Fatalf("new client %d refused with the table full", i)
		}
		if len(a.ips) > 100 {
			t.Fatalf("the table grew to %d", len(a.ips))
		}
	}
	for i := range 150 {
		if got := a.ips[v4(i)] != nil; got != (i >= 50) {
			t.Fatalf("client %d in the table: %v", i, got)
		}
	}
	// A client in the table keeps its count while new ones come.
	for range perMinut - 1 {
		if a.limit(v4(149)) {
			t.Fatal("refused under the limit")
		}
	}
	if !a.limit(v4(149)) {
		t.Fatal("request 121 of one address in a minute was not refused")
	}
	*ara = ara.Add(time.Minute)
	if a.limit(v4(200)) || len(a.ips) != 1 {
		t.Fatalf("after the minute: %d entries", len(a.ips))
	}
}

func TestBloc48(t *testing.T) {
	a, ara := apiLimit(100000)
	p64 := func(bloc, i int) string { return fmt.Sprintf("2001:db8:%x:%x::/64", bloc, i) }
	// One /48, a new /64 for each request: 4 x 120 and no more.
	for i := range perMinut * multBloc {
		if a.limit(p64(1, i)) {
			t.Fatalf("request %d of the /48 refused", i+1)
		}
	}
	n := len(a.ips)
	for i := range 70000 {
		if !a.limit(p64(1, 1000+i%64000)) {
			t.Fatalf("request %d over the limit of the /48 was let in", i+1)
		}
	}
	// Over its limit, a /48 adds nothing to the table: it cannot fill it.
	if n != perMinut*multBloc || len(a.ips) != n || len(a.blocs) != 1 {
		t.Fatalf("the table went from %d to %d entries, %d blocks", n, len(a.ips), len(a.blocs))
	}
	if a.limit(p64(2, 1)) || a.limit("198.51.100.7") {
		t.Fatal("another client refused")
	}
	// The limit of one /64 is still its own.
	for range perMinut - 1 {
		if a.limit(p64(2, 1)) {
			t.Fatal("refused under the limit of the /64")
		}
	}
	if !a.limit(p64(2, 1)) || a.limit(p64(2, 2)) {
		t.Fatal("the limit of one /64, or another /64 of a /48 under its limit")
	}
	// A minute later the /48 starts again.
	*ara = ara.Add(time.Minute)
	if a.limit(p64(1, 5000)) {
		t.Fatal("the /48 is still refused after its minute")
	}
	// The table of /48s has the same bound.
	a3, ara3 := apiLimit(10)
	for i := range 30 {
		if a3.limit(p64(100+i, 1)) {
			t.Fatalf("/48 number %d refused", i)
		}
		*ara3 = ara3.Add(time.Millisecond)
		if len(a3.blocs) > 10 || len(a3.ips) > 10 {
			t.Fatalf("tables: %d /48s, %d /64s", len(a3.blocs), len(a3.ips))
		}
	}
}

func TestBloc(t *testing.T) {
	for clau, want := range map[string]string{
		"2001:db8:1:2::/64":    "2001:db8:1::/48",
		"2001:db8:1:ffff::/64": "2001:db8:1::/48",
		"2001:db8:2::/64":      "2001:db8:2::/48",
		"::/64":                "::/48",
		"198.51.100.7":         "",
		"":                     "",
		"no és una adreça/64":  "",
		"2001:db8:1:2::1":      "",
	} {
		if got := bloc(clau); got != want {
			t.Errorf("%q: %q, want %q", clau, got, want)
		}
	}
}
