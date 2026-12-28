//go:build !js

package main

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func obrePanellTanca(t *testing.T, alTancar func()) (client, func()) {
	t.Helper()
	e := nouEntorn(t)
	e.dos()
	n, err := obreNode(e.casa("b"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(nil)
	srv.Start()
	host := strings.TrimPrefix(srv.URL, "http://")
	p := &panell{n: n, bustia: e.bustia, o: opcions{Bateria: -1}, host: host, alTancar: alTancar}
	srv.Config.Handler = p.handler()
	return client{t: t, base: srv.URL, host: host}, srv.Close
}

func TestTancaPanellSeguretat(t *testing.T) {
	var crides atomic.Int32
	c, tanca := obrePanellTanca(t, func() { crides.Add(1) })
	defer tanca()
	casos := []struct {
		nom, metode, host, origin, site, ctype string
		vol                                    int
	}{
		{"GET", "GET", "", "", "", "", 405},
		{"PUT", "PUT", "", "http://" + c.host, "same-origin", "application/json", 405},
		{"DELETE", "DELETE", "", "http://" + c.host, "same-origin", "application/json", 405},
		{"POST sense Origin", "POST", "", "", "", "application/json", 403},
		{"POST Origin estrany", "POST", "", "http://malicios.example", "", "application/json", 403},
		{"POST cross-site", "POST", "", "http://" + c.host, "cross-site", "application/json", 403},
		{"POST Host estrany", "POST", "malicios.example", "http://" + c.host, "", "application/json", 403},
		{"POST sense JSON", "POST", "", "http://" + c.host, "", "text/plain", 415},
	}
	for _, cas := range casos {
		if code, body := c.fes(cas.metode, "/api/tanca", cas.host, cas.origin, cas.site, cas.ctype, ""); code != cas.vol {
			t.Errorf("%s: %d %s (vol %d)", cas.nom, code, body, cas.vol)
		}
	}
	time.Sleep(3 * retardTanca)
	if n := crides.Load(); n != 0 {
		t.Fatalf("una petició refusada ha tancat el panell (%d)", n)
	}
	if code, _ := c.fes("GET", "/api/estat", "", "", "", "", ""); code != 200 {
		t.Fatal("el panell no respon després de les peticions refusades")
	}
}

func TestTancaPanellUnSolCop(t *testing.T) {
	var crides atomic.Int32
	var unCop sync.Once
	c, tanca := obrePanellTanca(t, func() { unCop.Do(func() { crides.Add(1) }) })
	defer tanca()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			code, body := c.fes("POST", "/api/tanca", "", "http://"+c.host, "same-origin", "application/json", "{}")
			if code != 200 || strings.TrimSpace(body) != `{"tancat":true}` {
				t.Errorf("POST /api/tanca: %d %q", code, body)
			}
		}()
	}
	wg.Wait()
	time.Sleep(5 * retardTanca)
	if n := crides.Load(); n != 1 {
		t.Fatalf("alTancar cridat %d cops, vol 1", n)
	}
}

func TestTancaPanellSenseCallback(t *testing.T) {
	c, tanca := obrePanellTanca(t, nil)
	defer tanca()
	if code, _ := c.fes("POST", "/api/tanca", "", "http://"+c.host, "same-origin", "application/json", "{}"); code != 409 {
		t.Fatalf("sense alTancar: %d", code)
	}
}

// Aturada neta real: serveixPanell (mode aplicació, amb pols de fons) torna 0
// quan el panell demana «Tanca 9xADN», i el port queda lliure.
func TestTancaPanellAturadaNeta(t *testing.T) {
	t.Setenv("XEN_NODE_POLS_FONS", "1")
	t.Setenv("XEN_NODE_SENSE_MCP_HEAL", "1")
	t.Setenv("HOME", t.TempDir())
	e := nouEntorn(t)
	e.dos()
	n, err := obreNode(e.casa("b"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	l, err := escolta("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	host := l.Addr().String()
	fet := make(chan int, 1)
	go func() {
		fet <- n.serveixPanell(context.Background(), e.bustia, l, host, opcions{Bateria: -1}, io.Discard, true)
	}()
	c := client{t: t, base: "http://" + host, host: host}
	for i := 0; ; i++ {
		if code, _ := c.fes("GET", "/api/estat", "", "", "", "", ""); code == 200 {
			break
		}
		if i > 100 {
			t.Fatal("el panell no ha arrencat")
		}
		time.Sleep(20 * time.Millisecond)
	}
	code, body := c.fes("POST", "/api/tanca", "", "http://"+host, "same-origin", "application/json", "{}")
	if code != 200 || strings.TrimSpace(body) != `{"tancat":true}` {
		t.Fatalf("POST /api/tanca: %d %q", code, body)
	}
	select {
	case codi := <-fet:
		if codi != 0 {
			t.Fatalf("serveixPanell ha tornat %d", codi)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("el panell no s'ha aturat")
	}
	l2, err := escolta(host)
	if err != nil {
		t.Fatalf("el port no ha quedat lliure: %v", err)
	}
	l2.Close()
}

func TestPanellTeBotoTanca(t *testing.T) {
	c, tanca := obrePanellTanca(t, nil)
	defer tanca()
	_, pag := c.fes("GET", "/tecnic", "", "", "", "", "")
	for _, cal := range []string{"Tanca 9xADN", "Vols tancar 9xADN?", "Sí, tanca", "Cancel·la", "9xADN s'ha tancat", "Ja pots tancar aquesta pestanya. Per tornar-lo a obrir, fes doble clic a 9xADN."} {
		if !strings.Contains(pag, cal) {
			t.Errorf("falta %q a la pàgina", cal)
		}
	}
	_, js := c.fes("GET", "/panell.js", "", "", "", "", "")
	for _, cal := range []string{"/api/tanca", "clearInterval(temporitzador)"} {
		if !strings.Contains(js, cal) {
			t.Errorf("falta %q a panell.js", cal)
		}
	}
	// La confirmació és en línia (dos passos), no window.confirm.
	i := strings.Index(js, "«Tanca 9xADN» des del panell")
	// Només la secció del botó «Tanca 9xADN» (fins a la secció següent).
	seccio := ""
	if i >= 0 {
		seccio = js[i:]
		if j := strings.Index(seccio[5:], "\n// ----------"); j >= 0 {
			seccio = seccio[:j+5]
		}
	}
	if i < 0 || strings.Contains(seccio, "confirm(") {
		t.Error("«Tanca 9xADN» fa servir window.confirm o no hi és")
	}
}
