//go:build !js

package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func ipPub(s string) net.IP { return net.ParseIP(s) }

func TestIPPublicaBloquejaPrivades(t *testing.T) {
	dolentes := []string{
		"127.0.0.1", "127.1.2.3", "::1",
		"10.0.0.1", "192.168.1.1", "172.16.0.1", "172.31.255.1",
		"100.64.0.1", "169.254.169.254", "169.254.0.1",
		"0.0.0.0", "255.255.255.255", "224.0.0.1",
		"192.0.2.1", "198.51.100.1", "203.0.113.1",
		"192.0.0.0", "192.0.0.1", "192.0.0.255",
		"fc00::1", "fd12:3456::1", "fe80::1",
		"::ffff:127.0.0.1", "::ffff:169.254.169.254", "::ffff:10.0.0.1",
		"::ffff:192.0.0.1",
		"64:ff9b::a00:1", "64:ff9b::808:808",
		"2001:db8::1",
		"::127.0.0.1", "::169.254.169.254", "::8.8.8.8",
		"::ffff:0:127.0.0.1", "::ffff:0:169.254.169.254", "::ffff:0:8.8.8.8",
		"2002::1", "2002:c0a8:101::1", "2002:808:808::1",
		"2001::1", "2001:0:4136:e378:8000:63bf:3fff:fdd2",
		"100::", "100::1",
		"fec0::1", "feff::1",
		"3fff::1", "3fff:fff::1",
	}
	for _, s := range dolentes {
		if ipPublica(net.ParseIP(s)) {
			t.Errorf("havia de bloquejar %s", s)
		}
	}
	for _, s := range []string{"1.1.1.1", "8.8.8.8", "9.9.9.9", "2001:4860:4860::8888"} {
		if !ipPublica(net.ParseIP(s)) {
			t.Errorf("havia d'acceptar %s", s)
		}
	}
}

type auditFals struct {
	ips    map[string][]net.IP
	desti  string
	rebots int
}

func (a *auditFals) install(t *testing.T) {
	t.Helper()
	prevR, prevD := resolAudit, dialAudit
	resolAudit = func(ctx context.Context, host string) ([]net.IP, error) {
		if a.rebots > 0 {
			a.rebots--
			if a.rebots == 0 {
				return []net.IP{net.ParseIP("127.0.0.1")}, nil
			}
		}
		if ips, ok := a.ips[host]; ok {
			return ips, nil
		}
		return nil, errAuditSSRF
	}
	dialAudit = func(ctx context.Context, network, addr string) (net.Conn, error) {
		d := net.Dialer{Timeout: tempsDialAudit}
		return d.DialContext(ctx, "tcp", a.desti)
	}
	t.Cleanup(func() { resolAudit, dialAudit = prevR, prevD })
}

func TestHTTPAuditSSRFAmbResolvedorFals(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, "<html><title>ok</title></html>")
	})
	mux.HandleFunc("/privat", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://intern.test/", http.StatusFound)
	})
	mux.HandleFunc("/fora", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://altre.test/", http.StatusFound)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	desti := strings.TrimPrefix(srv.URL, "http://")

	casos := []struct {
		nom  string
		host string
		ips  []net.IP
		url  string
	}{
		{"loopback", "audit.test", []net.IP{ipPub("127.0.0.1")}, "http://audit.test/"},
		{"rfc1918", "audit.test", []net.IP{ipPub("10.1.2.3")}, "http://audit.test/"},
		{"metadata", "audit.test", []net.IP{ipPub("169.254.169.254")}, "http://audit.test/"},
		{"mapped", "audit.test", []net.IP{ipPub("::ffff:169.254.169.254")}, "http://audit.test/"},
		{"nat64", "audit.test", []net.IP{ipPub("64:ff9b::a9fe:a9fe")}, "http://audit.test/"},
		{"mixt", "audit.test", []net.IP{ipPub("1.1.1.1"), ipPub("192.168.0.1")}, "http://audit.test/"},
	}
	for _, c := range casos {
		t.Run(c.nom, func(t *testing.T) {
			f := &auditFals{ips: map[string][]net.IP{c.host: c.ips}, desti: desti}
			f.install(t)
			_, err := executaHTTPAudit(context.Background(), c.url, []string{"meta"}, []string{"audit.test"})
			if err != errAuditSSRF {
				t.Fatalf("esperava SSRF, tinc %v", err)
			}
		})
	}

	t.Run("rebinding", func(t *testing.T) {
		f := &auditFals{ips: map[string][]net.IP{"audit.test": {ipPub("1.1.1.1")}}, desti: desti, rebots: 2}
		f.install(t)
		_, err := executaHTTPAudit(context.Background(), "http://audit.test/", []string{"meta"}, []string{"audit.test"})
		if err != errAuditSSRF {
			t.Fatalf("rebinding: %v", err)
		}
	})

	t.Run("redirect-privat", func(t *testing.T) {
		f := &auditFals{ips: map[string][]net.IP{
			"audit.test":  {ipPub("1.1.1.1")},
			"intern.test": {ipPub("10.0.0.9")},
		}, desti: desti}
		f.install(t)
		_, err := executaHTTPAudit(context.Background(), "http://audit.test/privat", []string{"redireccions"}, []string{"audit.test", "intern.test"})
		if err != errAuditSSRF {
			t.Fatalf("redirect privat: %v", err)
		}
	})

	t.Run("redirect-no-autoritzat", func(t *testing.T) {
		f := &auditFals{ips: map[string][]net.IP{
			"audit.test": {ipPub("1.1.1.1")},
			"altre.test": {ipPub("1.1.1.1")},
		}, desti: desti}
		f.install(t)
		_, err := executaHTTPAudit(context.Background(), "http://audit.test/fora", []string{"redireccions"}, []string{"audit.test"})
		if err != errAuditURL {
			t.Fatalf("redirect no autoritzat: %v", err)
		}
	})
}

func TestHTTPAuditOKILimits(t *testing.T) {
	html := `<html lang="ca"><head><title>Hola</title>
<meta name="description" content="desc">
<meta name="robots" content="index">
<link rel="canonical" href="http://audit.test/">
<script type="application/ld+json">{"@type":"WebSite","sameAs":["https://example.com"]}</script>
</head><body><h1>Cap</h1></body></html>`
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != userAgentAudit {
			t.Errorf("user-agent: %s", r.Header.Get("User-Agent"))
		}
		if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Errorf("capçalera prohibida")
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Robots-Tag", "index")
		_, _ = io.WriteString(w, html)
	})
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
	})
	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "<urlset></urlset>")
	})
	mux.HandleFunc("/llms.txt", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "llms")
	})
	mux.HandleFunc("/lent", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(12 * time.Second)
	})
	mux.HandleFunc("/gran", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(bytes.Repeat([]byte("a"), maxCosAudit+10))
	})
	mux.HandleFunc("/gzip", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		zw := gzip.NewWriter(w)
		_, _ = zw.Write(bytes.Repeat([]byte("b"), maxCosAudit+50))
		_ = zw.Close()
	})
	mux.HandleFunc("/r1", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/r2", http.StatusFound) })
	mux.HandleFunc("/r2", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/r3", http.StatusFound) })
	mux.HandleFunc("/r3", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/r4", http.StatusFound) })
	mux.HandleFunc("/r4", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/", http.StatusFound) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	f := &auditFals{ips: map[string][]net.IP{"audit.test": {ipPub("1.1.1.1")}}, desti: strings.TrimPrefix(srv.URL, "http://")}
	f.install(t)

	res, err := executaHTTPAudit(context.Background(), "http://audit.test/", []string{"robots", "sitemap", "llms", "canonical", "meta", "jsonld", "redireccions"}, []string{"audit.test"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Estat != 200 || res.Meta == nil || res.Meta.Title != "Hola" || res.Meta.Lang != "ca" || res.Meta.H1 != "Cap" {
		t.Fatalf("meta: %+v", res)
	}
	if len(res.JSONLD) != 1 || !res.JSONLD[0].Valid || res.JSONLD[0].Tipus != "WebSite" {
		t.Fatalf("jsonld: %+v", res.JSONLD)
	}
	if res.Robots == nil || !res.Robots.Trobat || res.LLMS == nil || !res.LLMS.Trobat {
		t.Fatalf("aux: %+v %+v", res.Robots, res.LLMS)
	}
	if res.SHA256 == "" {
		t.Fatal("sha256")
	}

	if _, err := executaHTTPAudit(context.Background(), "http://audit.test/lent", []string{"meta"}, []string{"audit.test"}); err != errAuditTemps {
		t.Fatalf("timeout: %v", err)
	}
	if _, err := executaHTTPAudit(context.Background(), "http://audit.test/gran", []string{"meta"}, []string{"audit.test"}); err != errAuditMida {
		t.Fatalf("mida: %v", err)
	}
	if _, err := executaHTTPAudit(context.Background(), "http://audit.test/gzip", []string{"meta"}, []string{"audit.test"}); err != errAuditMida {
		t.Fatalf("gzip bomb: %v", err)
	}
	if _, err := executaHTTPAudit(context.Background(), "http://audit.test/r1", []string{"redireccions"}, []string{"audit.test"}); err != errAuditRedirect {
		t.Fatalf("redirects: %v", err)
	}
}

func TestDominiIURLExecucio(t *testing.T) {
	if dominiExecValid("localhost") || dominiExecValid("127.0.0.1") || dominiExecValid("*.example.com") ||
		dominiExecValid("Example.com") || dominiExecValid("example.com:443") || dominiExecValid("https://example.com") {
		t.Fatal("domini prohibit acceptat")
	}
	if !dominiExecValid("example.com") || !dominiExecValid("xn--fsq.com") {
		t.Fatal("domini vàlid refusat")
	}
	d := []string{"example.com"}
	if urlExecValida("http://example.com:8080/", d) || urlExecValida("ftp://example.com/", d) ||
		urlExecValida("http://127.0.0.1/", d) || urlExecValida("http://evil.com/", d) {
		t.Fatal("url prohibida acceptada")
	}
	if !urlExecValida("https://example.com/path", d) {
		t.Fatal("url vàlida refusada")
	}
}
