//go:build !js

package main

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebLaunchAuditAmbServidor(t *testing.T) {
	html := `<!doctype html><html lang="en"><head>
<title>Launch</title>
<meta name="description" content="A short description for the launch page.">
<meta name="viewport" content="width=device-width">
<meta property="og:image" content="http://audit.test/og.png">
<link rel="icon" href="/favicon.ico">
</head><body>
<h1>Hello</h1>
<img src="/pic.png" alt="pic">
<a href="/privacy">Privacy policy</a>
<a href="/terms">Terms and conditions</a>
<a href="/ok">Internal</a>
<button>Get started</button>
<script>console.log("umami")</script>
</body></html>`
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		_, _ = io.WriteString(w, html)
	})
	mux.HandleFunc("/privacy", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	mux.HandleFunc("/terms", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	mux.HandleFunc("/og.png", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200); _, _ = w.Write([]byte("png")) })
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200); _, _ = w.Write([]byte("ico")) })
	mux.HandleFunc("/pic.png", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200); _, _ = w.Write([]byte("img")) })
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = io.WriteString(w, "User-agent: *")
	})
	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = io.WriteString(w, "<urlset></urlset>")
	})
	mux.HandleFunc("/9xadn-prelaunch-missing-page", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(404) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	f := &auditFals{ips: map[string][]net.IP{"audit.test": {ipPub("1.1.1.1")}}, desti: strings.TrimPrefix(srv.URL, "http://")}
	f.install(t)

	res, err := executaWebLaunchAudit(context.Background(), "http://audit.test/", []string{"audit.test"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Punts) != 20 {
		t.Fatalf("punts: %d", len(res.Punts))
	}
	if res.Pass+res.Warn+res.Fail+res.NA != 20 {
		t.Fatalf("comptes: %+v", res)
	}
	text := textEvidenciaWeb("web-prelaunch", "http://audit.test/", res)
	if !strings.Contains(text, "[EVIDENCE]") {
		t.Fatalf("evidencia: %s", text)
	}
}

func TestWebLaunchAuditSSRF(t *testing.T) {
	f := &auditFals{ips: map[string][]net.IP{"audit.test": {ipPub("127.0.0.1")}}, desti: "127.0.0.1:9"}
	f.install(t)
	_, err := executaWebLaunchAudit(context.Background(), "http://audit.test/", []string{"audit.test"})
	if err != errAuditSSRF {
		t.Fatalf("esperava SSRF, tinc %v", err)
	}
	f2 := &auditFals{ips: map[string][]net.IP{"audit.test": {ipPub("169.254.169.254")}}, desti: "127.0.0.1:9"}
	f2.install(t)
	_, err = executaWebLaunchAudit(context.Background(), "http://audit.test/", []string{"audit.test"})
	if err != errAuditSSRF {
		t.Fatalf("metadata: %v", err)
	}
}

func TestWebLaunchAuditImatgeMassaGran(t *testing.T) {
	html := `<html lang="en"><head><title>x</title><meta name="description" content="d"><meta name="viewport" content="width=device-width"></head><body><h1>H</h1><img src="/big.bin" alt="b"></body></html>`
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, html)
	})
	mux.HandleFunc("/big.bin", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(bytes.Repeat([]byte("x"), maxCosAudit+8))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	f := &auditFals{ips: map[string][]net.IP{"audit.test": {ipPub("1.1.1.1")}}, desti: strings.TrimPrefix(srv.URL, "http://")}
	f.install(t)
	res, err := executaWebLaunchAudit(context.Background(), "http://audit.test/", []string{"audit.test"})
	if err != nil {
		t.Fatal(err)
	}
	trobat := false
	for _, p := range res.Punts {
		if p.ID == "img_size" && p.Estat == "warn" {
			trobat = true
		}
	}
	if !trobat {
		t.Fatalf("imatge >2MB havia de marcar-se: %+v", res.Punts)
	}
}

func TestWebLaunchAuditSecrets(t *testing.T) {
	if reSecretsFront.FindString(`const k = "sk_live_abc123XYZ"`) == "" {
		t.Fatal("sk_live")
	}
	if reSecretsFront.FindString("hello world") != "" {
		t.Fatal("fals positiu")
	}
}
