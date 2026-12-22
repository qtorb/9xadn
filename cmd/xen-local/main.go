//go:build !js

// Command xen-local opens the app of the Xen on the person's own computer,
// with the Xen that lives on the server. It serves web/xen on loopback and
// turns the closed list of orders of the app into `xen-run` on the server,
// over the person's own SSH key. It needs no root, no account and no open
// port on the server: only the sudoers rule for xen-run (runbook 01 §13).
//
//	xen-local --xen ID [--ssh xen] [--data /var/lib/xen] [--escolta 127.0.0.1:8129]
//	          [--sorteig FILE --cec-des-de AAAA-MM-DD] [--obre]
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

const usage = "xen-local: usage: --xen ID [--ssh HOST] [--data DIR] [--escolta 127.0.0.1:PORT] [--sorteig FILE --cec-des-de AAAA-MM-DD] [--obre]"

// Every value that reaches the server's shell matches one of these: letters,
// digits and a few signs with no meaning for a shell, and no leading dash.
var (
	reXen  = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	reHost = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)
	rePath = regexp.MustCompile(`^/[A-Za-z0-9/._-]{1,200}$`)
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("xen-local", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	xen := fl.String("xen", "", "XenID")
	host := fl.String("ssh", "xen", "host of the server in the SSH config")
	data := fl.String("data", "/var/lib/xen", "data folder on the server")
	listen := fl.String("escolta", "127.0.0.1:8129", "loopback address")
	draw := fl.String("sorteig", "", "sorteig.json on the server")
	since := fl.String("cec-des-de", "", "first UTC day on which the view uses --sorteig")
	open := fl.Bool("obre", false, "open the browser")
	bad := fl.Parse(args) != nil || fl.NArg() != 0 || !reXen.MatchString(*xen) || !reHost.MatchString(*host) ||
		!rePath.MatchString(*data) || (*draw != "" && !rePath.MatchString(*draw)) || (*draw == "") != (*since == "")
	var blind time.Time
	if !bad && *since != "" {
		var err error
		blind, err = time.Parse("2006-01-02", *since)
		bad = err != nil
	}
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
	a := &app{
		host: addr, xen: *xen, data: *data, draw: *draw, blindSince: blind,
		now: time.Now, exec: sshExec(*host), log: stderr,
	}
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
