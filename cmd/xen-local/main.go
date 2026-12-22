//go:build !js

// Command xen-local opens the app of the Xen on the person's own computer,
// with the Xen that lives on the server. It serves web/xen on loopback and
// sends the closed list of orders of the app to xen-ordres on the server,
// over one SSH connection opened with the key of the app (CTO71), which can
// do nothing else there. It needs no root, no account and no open port.
//
//	xen-local [--ssh xen-app] [--escolta 127.0.0.1:8129] [--obre]
//
// Which Xen it is, and whether its view is blind, is the server's to say:
// no option here can open the view without the draw during the validation
// (CTO62 bis).
//
// It is a bridge until xen-api is deployed (E21), not a replacement for it.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"time"
)

const usage = "xen-local: usage: [--ssh HOST] [--escolta 127.0.0.1:PORT] [--obre]"

// reHost is the one value that reaches ssh: a host of the SSH config, with
// no leading dash and nothing ssh could take for an option.
var reHost = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("xen-local", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	host := fl.String("ssh", "xen-app", "host of the SSH config that uses the key of the app")
	listen := fl.String("escolta", "127.0.0.1:8129", "loopback address")
	open := fl.Bool("obre", false, "open the browser")
	bad := fl.Parse(args) != nil || fl.NArg() != 0 || !reHost.MatchString(*host)
	h, _, err := net.SplitHostPort(*listen)
	if ip := net.ParseIP(h); bad || err != nil || ip == nil || !ip.IsLoopback() {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	l, err := net.Listen("tcp", *listen)
	if err != nil {
		fmt.Fprintln(stderr, "xen-local: no es pot obrir l'adreça: potser l'app ja està oberta")
		return 1
	}
	defer l.Close()
	addr := l.Addr().String()
	s := &session{dial: sshDial(*host), now: time.Now, log: stderr}
	defer func() { s.mu.Lock(); s.drop(); s.mu.Unlock() }()
	a := &app{host: addr, send: s.do, log: stderr}
	srv := &http.Server{
		Handler:           a.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      orderTime + 10*time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
	}
	fmt.Fprintf(stdout, "El teu Xen: http://%s\nTanca aquesta finestra per tancar l'app.\n", addr)
	if *open {
		openBrowser("http://" + addr)
	}
	if err := srv.Serve(l); !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(stderr, "xen-local: aturat")
		return 1
	}
	return 0
}

// openBrowser opens a loopback URL made by run. A failure is not fatal: the
// address is also printed.
func openBrowser(url string) {
	name, args := "xdg-open", []string{url}
	switch runtime.GOOS {
	case "windows":
		name, args = "rundll32", []string{"url.dll,FileProtocolHandler", url}
	case "darwin":
		name = "open"
	}
	_ = exec.Command(name, args...).Start()
}
