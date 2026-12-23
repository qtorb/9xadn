//go:build !js

package main

import (
	"fmt"
	"testing"
	"time"
)

// S2 of the independent review (issue 167): a full table of addresses must
// not keep new clients out, and one /48 must not be 65,536 clients. The
// addresses are the ones reserved for documentation.

func apiLimit(max int) (*api, *time.Time) {
	ara := time.Unix(1798761600, 0)
	return &api{ara: func() time.Time { return ara }, ips: map[string]*comptador{}, ipsMax: max}, &ara
}

func TestTaulaPlena(t *testing.T) {
	a, ara := apiLimit(100)
	v4 := func(i int) string { return fmt.Sprintf("198.51.%d.%d", i/250, i%250+1) }
	// A hundred clients, one second apart, fill the table.
	for i := range 100 {
		if a.limit(v4(i), true) {
			t.Fatalf("client %d refused", i)
		}
		*ara = ara.Add(100 * time.Millisecond)
	}
	// New clients keep coming in: before, every one of them was refused.
	for i := 100; i < 150; i++ {
		if a.limit(v4(i), true) {
			t.Fatalf("new client %d refused with the table full", i)
		}
		if len(a.ips) > 100 {
			t.Fatalf("the table grew to %d", len(a.ips))
		}
	}
	// The ones forgotten are the oldest; the newest of the first hundred
	// are still counted.
	for i := range 50 {
		if a.ips[v4(i)] != nil {
			t.Fatalf("old client %d is still in the table", i)
		}
	}
	for i := 50; i < 150; i++ {
		if a.ips[v4(i)] == nil {
			t.Fatalf("client %d was forgotten before an older one", i)
		}
	}
	// A client in the table keeps its count while new ones come.
	for range porta - 1 {
		if a.limit(v4(149), true) {
			t.Fatal("refused under the limit")
		}
	}
	if !a.limit(v4(149), true) {
		t.Fatal("the 31st sign-in of one address in a minute was not refused")
	}
	// When their minute is over, all of them go at once.
	*ara = ara.Add(finestraIPs)
	if a.limit(v4(200), true) || len(a.ips) != 1 {
		t.Fatalf("after the window: %d entries", len(a.ips))
	}
}

func TestBloc48(t *testing.T) {
	a, ara := apiLimit(100000)
	p64 := func(bloc, i int) string { return fmt.Sprintf("2001:db8:%x:%x::/64", bloc, i) }
	// One /48, a new /64 for each request: 4 x 30 sign-ins and no more.
	for i := range porta * multBloc {
		if a.limit(p64(1, i), true) {
			t.Fatalf("request %d of the /48 refused", i+1)
		}
	}
	n := len(a.ips)
	for i := range 70000 {
		if !a.limit(p64(1, 1000+i%64000), true) {
			t.Fatalf("request %d over the limit of the /48 was let in", i+1)
		}
	}
	// Over its limit, a /48 adds nothing to the table: it cannot fill it.
	if n != porta*multBloc || len(a.ips) != n || len(a.blocs) != 1 {
		t.Fatalf("the table went from %d to %d entries, %d blocks", n, len(a.ips), len(a.blocs))
	}
	// Another /48 and an IPv4 address are not touched.
	if a.limit(p64(2, 1), true) || a.limit("198.51.100.7", true) {
		t.Fatal("another client refused")
	}
	// The limit of one /64 is still its own, under the one of its /48.
	for range porta - 1 {
		if a.limit(p64(2, 1), true) {
			t.Fatal("refused under the limit of the /64")
		}
	}
	if !a.limit(p64(2, 1), true) {
		t.Fatal("the 31st sign-in of one /64 was not refused")
	}
	if a.limit(p64(2, 2), true) {
		t.Fatal("another /64 of a /48 under its limit was refused")
	}
	// Requests that are not sign-ins: 4 x 300 for the /48.
	a, _ = apiLimit(5000)
	for i := range general * multBloc {
		if a.limit(p64(3, i), false) {
			t.Fatalf("request %d refused", i+1)
		}
	}
	if !a.limit(p64(3, 9999), false) {
		t.Fatal("over the general limit of the /48")
	}
	// A minute later the /48 starts again.
	*ara = ara.Add(finestraIPs)
	a2, ara2 := apiLimit(100)
	for i := range porta * multBloc {
		a2.limit(p64(1, i), true)
	}
	*ara2 = ara2.Add(finestraIPs)
	if a2.limit(p64(1, 5000), true) {
		t.Fatal("the /48 is still refused after its minute")
	}
	// The table of /48s has the same bound and the same way of making room.
	a3, ara3 := apiLimit(10)
	for i := range 30 {
		if a3.limit(p64(100+i, 1), true) {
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
