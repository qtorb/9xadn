package smtp

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"testing"
	"time"
)

const hostProva = "smtp.prova.test"

// certificat makes a self-signed certificate for the name.
func certificat(t *testing.T, nom string, esRSA bool) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	plantilla := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: nom}, DNSNames: []string{nom},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage:    x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment | x509.KeyUsageCertSign,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, IsCA: true, BasicConstraintsValid: true,
	}
	var publica, privada any
	if esRSA {
		k, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatal(err)
		}
		publica, privada = &k.PublicKey, k
	} else {
		k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		publica, privada = &k.PublicKey, k
	}
	der, err := x509.CreateCertificate(rand.Reader, plantilla, plantilla, publica, privada)
	if err != nil {
		t.Fatal(err)
	}
	c, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	p := x509.NewCertPool()
	p.AddCert(c)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: privada}, p
}

// encaixa does the handshake of configTLS against a server with that config.
func encaixa(t *testing.T, servidor *tls.Config, arrels *x509.CertPool) (tls.ConnectionState, error) {
	t.Helper()
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	limit := time.Now().Add(20 * time.Second)
	_ = a.SetDeadline(limit)
	_ = b.SetDeadline(limit)
	go func() {
		_ = tls.Server(b, servidor).Handshake()
		b.Close()
	}()
	cfg := configTLS(hostProva)
	cfg.RootCAs = arrels
	c := tls.Client(a, cfg)
	err := c.Handshake()
	return c.ConnectionState(), err
}

func TestConfigTLS(t *testing.T) {
	bo, arrels := certificat(t, hostProva, true)
	corba, arrelsCorba := certificat(t, hostProva, false)
	altre, arrelsAltre := certificat(t, "altre.prova.test", true)
	for _, c := range []struct {
		nom      string
		servidor *tls.Config
		arrels   *x509.CertPool
		versio   uint16 // 0: ha de fallar
	}{
		{"TLS 1.3 si n'hi ha", &tls.Config{Certificates: []tls.Certificate{bo}}, arrels, tls.VersionTLS13},
		{"com OVHcloud: només 1.2, ECDHE-RSA-AES256-GCM", &tls.Config{Certificates: []tls.Certificate{bo}, MaxVersion: tls.VersionTLS12, CipherSuites: []uint16{tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384}}, arrels, tls.VersionTLS12},
		{"1.2 amb clau de corba", &tls.Config{Certificates: []tls.Certificate{corba}, MaxVersion: tls.VersionTLS12}, arrelsCorba, tls.VersionTLS12},
		{"1.2 sense secret cap endavant", &tls.Config{Certificates: []tls.Certificate{bo}, MaxVersion: tls.VersionTLS12, CipherSuites: []uint16{tls.TLS_RSA_WITH_AES_256_GCM_SHA384}}, arrels, 0},
		{"1.2 amb CBC", &tls.Config{Certificates: []tls.Certificate{bo}, MaxVersion: tls.VersionTLS12, CipherSuites: []uint16{tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA}}, arrels, 0},
		{"TLS 1.1", &tls.Config{Certificates: []tls.Certificate{bo}, MinVersion: tls.VersionTLS10, MaxVersion: tls.VersionTLS11}, arrels, 0},
		{"certificat d'un altre nom", &tls.Config{Certificates: []tls.Certificate{altre}, MaxVersion: tls.VersionTLS12}, arrelsAltre, 0},
		{"certificat que no signa ningú conegut", &tls.Config{Certificates: []tls.Certificate{bo}, MaxVersion: tls.VersionTLS12}, x509.NewCertPool(), 0},
	} {
		t.Run(c.nom, func(t *testing.T) {
			e, err := encaixa(t, c.servidor, c.arrels)
			if c.versio == 0 {
				if err == nil {
					t.Fatalf("s'ha connectat amb %s, i no havia de poder", tls.CipherSuiteName(e.CipherSuite))
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if e.Version != c.versio {
				t.Fatalf("versió %s, en volia %s", tls.VersionName(e.Version), tls.VersionName(c.versio))
			}
		})
	}
}
