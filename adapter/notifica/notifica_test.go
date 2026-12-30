package notifica_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/notifica"
	"github.com/qtorb/9xadn/perimetre"
)

func sol() perimetre.SolicitudAprovacio {
	return perimetre.SolicitudAprovacio{ID: "apr-0123456789abcdef", CucID: "brot-0123456789abcdef", Tipus: "replica", DestiID: "dispositiu:macbook-albert", CreatDia: 20810, CaducitatDia: 20812}
}

func host(srv *httptest.Server) string {
	u, _ := url.Parse(srv.URL)
	return u.Hostname()
}

func TestEnviamentAmbBotons(t *testing.T) {
	var got map[string]any
	var auth, path, method string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path, auth = r.Method, r.URL.Path, r.Header.Get("Authorization")
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
	}))
	defer srv.Close()
	n, err := notifica.NouNtfy(notifica.Config{URL: srv.URL + "/aprovacions", HostsPermesos: []string{host(srv)}, PermetLoopback: true, Testimoni: "tk_abc", AppURL: "https://app.example"})
	if err != nil {
		t.Fatal(err)
	}
	if err := n.Notifica(context.Background(), sol()); err != nil {
		t.Fatal(err)
	}
	if method != "POST" || path != "/aprovacions" || auth != "Bearer tk_abc" {
		t.Fatalf("peticio: %s %s %q", method, path, auth)
	}
	acts, _ := got["actions"].([]any)
	if len(acts) != 3 {
		t.Fatalf("botons: %v", got["actions"])
	}
	var urls []string
	for _, a := range acts {
		urls = append(urls, a.(map[string]any)["url"].(string))
	}
	all := strings.Join(urls, " ")
	for _, accio := range []string{"accio=aprova", "accio=denega", "accio=atura_tot"} {
		if !strings.Contains(all, accio) {
			t.Errorf("falta %s a %s", accio, all)
		}
	}
	if strings.Contains(all, "tk_abc") || strings.Contains(got["message"].(string), "tk_abc") {
		t.Fatal("el testimoni surt al cos")
	}
}

func TestConfiguracioEstricta(t *testing.T) {
	cases := []struct {
		c    notifica.Config
		want error
	}{
		{notifica.Config{URL: "http://ntfy.example/t", HostsPermesos: []string{"ntfy.example"}}, notifica.ErrNoHTTPS},
		{notifica.Config{URL: "http://ntfy.example/t", HostsPermesos: []string{"ntfy.example"}, PermetLoopback: true}, notifica.ErrNoHTTPS},
		{notifica.Config{URL: "ftp://ntfy.example/t", HostsPermesos: []string{"ntfy.example"}}, notifica.ErrNoHTTPS},
		{notifica.Config{URL: "https://altre.example/t", HostsPermesos: []string{"ntfy.example"}}, notifica.ErrHostNoPermes},
		{notifica.Config{URL: "https://ntfy.example/t"}, notifica.ErrHostNoPermes},
		{notifica.Config{URL: "https://user:pass@ntfy.example/t", HostsPermesos: []string{"ntfy.example"}}, notifica.ErrURLNoValida},
		{notifica.Config{URL: "https://ntfy.example/t", HostsPermesos: []string{"ntfy.example"}, AppURL: "http://app.example"}, notifica.ErrNoHTTPS},
		{notifica.Config{URL: "https://ntfy.example/t", HostsPermesos: []string{"ntfy.example"}, Testimoni: "a\r\nX: y"}, notifica.ErrURLNoValida},
	}
	for _, c := range cases {
		if _, err := notifica.NouNtfy(c.c); !errors.Is(err, c.want) {
			t.Errorf("%+v: %v, esperat %v", c.c, err, c.want)
		}
	}
	if _, err := notifica.NouNtfy(notifica.Config{URL: "http://127.0.0.1:1/t", HostsPermesos: []string{"127.0.0.1"}, PermetLoopback: true}); err != nil {
		t.Errorf("loopback explicit: %v", err)
	}
}

func TestSenseRedireccions(t *testing.T) {
	var seguit atomic.Bool
	desti := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { seguit.Store(true) }))
	defer desti.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, desti.URL, http.StatusFound)
	}))
	defer srv.Close()
	n, err := notifica.NouNtfy(notifica.Config{URL: srv.URL + "/t", HostsPermesos: []string{host(srv)}, PermetLoopback: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := n.Notifica(context.Background(), sol()); !errors.Is(err, notifica.ErrResposta) {
		t.Fatalf("redireccio: %v", err)
	}
	if seguit.Load() {
		t.Fatal("ha seguit la redireccio")
	}
}

func TestSecretsMaiNoSurten(t *testing.T) {
	var cops atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { cops.Add(1) }))
	defer srv.Close()
	n, _ := notifica.NouNtfy(notifica.Config{URL: srv.URL + "/t", HostsPermesos: []string{host(srv)}, PermetLoopback: true})
	reg := &notifica.Registre{}
	for _, mut := range []func(*perimetre.SolicitudAprovacio){
		func(s *perimetre.SolicitudAprovacio) { s.CucID = "bearer " + "abcdef" + "ghijklmnop1" },
		func(s *perimetre.SolicitudAprovacio) { s.DestiID = "repo:https://user:pass@example" },
		func(s *perimetre.SolicitudAprovacio) { s.ID = "basic " + "abcdef" + "ghijklmn1" },
		func(s *perimetre.SolicitudAprovacio) { s.CucID = "" },
		func(s *perimetre.SolicitudAprovacio) { s.DestiID = "a\nb" },
	} {
		s := sol()
		mut(&s)
		for _, x := range []perimetre.NotificadorAprovacio{n, reg} {
			err := x.Notifica(context.Background(), s)
			if err == nil {
				t.Errorf("acceptada: %+v", s)
			}
			if err != nil && (strings.Contains(err.Error(), "bearer") || strings.Contains(err.Error(), "pass")) {
				t.Errorf("l'error porta el secret: %v", err)
			}
		}
	}
	if cops.Load() != 0 || len(reg.Rebudes()) != 0 {
		t.Fatal("s'ha enviat una sollicitud amb secret")
	}
}

func TestTempsMaximIContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer srv.Close()
	n, _ := notifica.NouNtfy(notifica.Config{URL: srv.URL + "/t", HostsPermesos: []string{host(srv)}, PermetLoopback: true, TempsMaxim: 50 * time.Millisecond})
	err := n.Notifica(context.Background(), sol())
	if !errors.Is(err, notifica.ErrEnviament) || strings.Contains(err.Error(), "127.0.0.1") {
		t.Fatalf("temps maxim: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := n.Notifica(ctx, sol()); !errors.Is(err, context.Canceled) {
		t.Fatalf("context: %v", err)
	}
}

func TestRegistreConcurrent(t *testing.T) {
	reg := &notifica.Registre{}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_ = reg.Notifica(context.Background(), sol())
			}
		}()
	}
	wg.Wait()
	if len(reg.Rebudes()) != 400 {
		t.Fatalf("rebudes: %d", len(reg.Rebudes()))
	}
}
