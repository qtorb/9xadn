//go:build !js

// Command xen-api is the API of the app of the Xen #1 (E19, doc 25 §2). It
// has no disk of the Xen and no way out: it checks the session with xen-id
// on its Unix socket (or on loopback, in development) and passes a closed
// list of orders to xen-motor on its local socket. It imports no package of
// the project, so it cannot open a journal (BUILDER233). It trusts
// X-Forwarded-For only on a Unix socket, where only Caddy can connect
// (BUILDER248), and counts IPv6 clients by /64 (BUILDER249). It serves the
// Xen only to its own account (BUILDER259): one Xen with --motor and
// --compte, or several with --llista, the closed list «account → motor» of
// llista.go, whose sockets must all be inside --motors (P1).
//
//	xen-api serveix --escolta unix:SOCKET|127.0.0.1:PORT --origen https://HOST --id unix:SOCKET|http://127.0.0.1:PORT (--motor SOCKET --compte REF | --llista FILE --motors DIR)
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const usage = "xen-api: usage: serveix --escolta unix:SOCKET|127.0.0.1:PORT --origen https://HOST --id unix:SOCKET|http://127.0.0.1:PORT (--motor SOCKET --compte REF | --llista FILE --motors DIR)"

func main() { os.Exit(run(os.Args[1:], os.Stderr)) }

func run(args []string, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "serveix" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	fl := flag.NewFlagSet("serveix", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	escolta := fl.String("escolta", "", "loopback address to listen on (Caddy is in front)")
	origen := fl.String("origen", "", "exact origin of the app")
	id := fl.String("id", "", "address of xen-id, on loopback")
	unMotor := fl.String("motor", "", "socket of xen-motor")
	compte := fl.String("compte", "", "the account this Xen serves (its reference, from xen-id compte)")
	llista := fl.String("llista", "", "file with the closed list «account → socket of its motor»")
	motors := fl.String("motors", "", "folder where every socket of --llista must be")
	// One form or the other, whole: a single Xen, or the list and its folder.
	if fl.Parse(args[1:]) != nil || fl.NArg() != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	un, molts := *unMotor != "" || *compte != "", *llista != "" || *motors != ""
	if un == molts || (un && *unMotor == "") || (molts && (*llista == "" || *motors == "")) {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if !strings.HasPrefix(*origen, "https://") || strings.Count(*origen, "/") != 2 {
		fmt.Fprintln(stderr, "xen-api: origen: ha de ser https://host, sense camí")
		return 2
	}
	xens := map[string]motor{}
	if un {
		if !refCompte(*compte) {
			fmt.Fprintln(stderr, "xen-api: compte: ha de ser la referència del compte (16 xifres hex, xen-id compte)")
			return 2
		}
		xens[*compte] = motorClient{path: *unMotor}
	} else {
		// A list that is empty or wrong in any line does not start the service.
		sockets, err := llegeixLlista(*llista, *motors)
		if err != nil {
			fmt.Fprintf(stderr, "xen-api: llista: %v\n", err)
			return 2
		}
		for ref, sock := range sockets {
			xens[ref] = motorClient{path: sock}
		}
	}
	idAddr, ok := idAdreca(*id)
	if !ok {
		fmt.Fprintln(stderr, "xen-api: id: ha de ser unix:CAMÍ o http://ADREÇA_DE_LOOPBACK:PORT")
		return 2
	}
	l, proxy, err := escoltaA(*escolta)
	if err != nil {
		fmt.Fprintf(stderr, "xen-api: escolta: %v\n", err)
		return 2
	}
	defer l.Close()
	lg := log.New(stderr, "xen-api ", log.LstdFlags|log.LUTC)
	a := novaAPI(molts, *origen, xens, newIDClient(idAddr), lg)
	a.proxy = proxy
	srv := &http.Server{
		Handler:           a.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          lg,
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		sc, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(sc)
	}()
	lg.Printf("escolta a %s per a %s, amb %d Xens", *escolta, *origen, len(xens))
	if err := srv.Serve(l); !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintf(stderr, "xen-api: escolta: %v\n", err)
		return 1
	}
	return 0
}

// idAdreca checks the address of xen-id: unix:PATH (deployment) or
// http://LOOPBACK:PORT (development), with no path, query or user.
func idAdreca(id string) (string, bool) {
	if path, ok := strings.CutPrefix(id, "unix:"); ok {
		return id, socketNet(path)
	}
	u, err := url.Parse(id)
	if err != nil || u.Scheme != "http" || !loopback(u.Host) || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.User != nil {
		return "", false
	}
	return "http://" + u.Host, true
}

// loopback says whether host:port names a loopback IP (not a name).
func loopback(hostport string) bool {
	host, port, err := net.SplitHostPort(hostport)
	ip := net.ParseIP(host)
	return err == nil && port != "" && ip != nil && ip.IsLoopback()
}

// novaAPI is the api of serveix: with the list, each motor is a place and
// xen-id says which place a session holds; with one Xen, it is of one account.
func novaAPI(llista bool, origen string, xens map[string]motor, id sessions, lg *log.Logger) *api {
	if llista {
		return newAPIPlaces(origen, xens, id, lg)
	}
	return newAPIXens(origen, xens, id, lg)
}
