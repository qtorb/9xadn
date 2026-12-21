//go:build !js

// Command xen-api is the API of the app of the Xen #1 (E19, doc 25 §2). It
// has no disk of the Xen and no way out: it checks the session with xen-id
// on loopback and passes a closed list of orders to xen-motor on its local
// socket. It imports no package of the project, so it cannot open a journal
// (BUILDER233).
//
//	xen-api serveix --escolta 127.0.0.1:PORT --origen https://HOST --id http://127.0.0.1:PORT --motor SOCKET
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

const usage = "xen-api: usage: serveix --escolta 127.0.0.1:PORT --origen https://HOST --id http://127.0.0.1:PORT --motor SOCKET"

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
	motor := fl.String("motor", "", "socket of xen-motor")
	if fl.Parse(args[1:]) != nil || fl.NArg() != 0 || *motor == "" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if !loopback(*escolta) {
		fmt.Fprintln(stderr, "xen-api: escolta: només una adreça de loopback")
		return 2
	}
	if !strings.HasPrefix(*origen, "https://") || strings.Count(*origen, "/") != 2 {
		fmt.Fprintln(stderr, "xen-api: origen: ha de ser https://host, sense camí")
		return 2
	}
	u, err := url.Parse(*id)
	if err != nil || u.Scheme != "http" || !loopback(u.Host) || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.User != nil {
		fmt.Fprintln(stderr, "xen-api: id: ha de ser http://ADREÇA_DE_LOOPBACK:PORT")
		return 2
	}
	lg := log.New(stderr, "xen-api ", log.LstdFlags|log.LUTC)
	a := newAPI(*origen, newIDClient("http://"+u.Host), motorClient{path: *motor}, lg)
	srv := &http.Server{
		Addr:              *escolta,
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
	lg.Printf("escolta a %s per a %s", *escolta, *origen)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintf(stderr, "xen-api: escolta: %v\n", err)
		return 1
	}
	return 0
}

// loopback says whether host:port names a loopback IP (not a name).
func loopback(hostport string) bool {
	host, port, err := net.SplitHostPort(hostport)
	ip := net.ParseIP(host)
	return err == nil && port != "" && ip != nil && ip.IsLoopback()
}
