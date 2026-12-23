//go:build !js

// Command xen-casa is a home for an organism on a machine of its owner: their
// computer, or a machine of theirs in a cloud. It needs no account and no
// server of 9xADN.
//
//	xen-casa [--data DIR] [--escolta 127.0.0.1:8130] [--sense-navegador]
//
// It holds one organism, runs its cycle once a day (UTC) while the program is
// open, and serves its page on loopback only. The organism can leave in a
// sealed .9x and go on living in another xen-casa.
//
// It connects to api.github.com only, with GET and without a token, so it
// reads what anyone can read. On GitHub it acts on nothing (CTO53): a yes opens
// it with the issue filled in, and the person saves it.
//
// It can also look at one folder the person chose, and copy a project of it to
// another when they say yes (CASA2 and CASA3, carpeta.go).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/qtorb/9xadn/adapter/clock/system"
)

const (
	usage = "xen-casa: usage: [--data DIR] [--escolta 127.0.0.1:PORT] [--sense-navegador]"
	pas   = 20 * time.Minute // how often it looks whether today's cycle is done
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("xen-casa", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	data := fl.String("data", carpeta(), "data folder")
	listen := fl.String("escolta", "127.0.0.1:8130", "loopback address")
	quiet := fl.Bool("sense-navegador", false, "do not open the browser")
	bad := fl.Parse(args) != nil || fl.NArg() != 0 || *data == ""
	h, _, err := net.SplitHostPort(*listen)
	if ip := net.ParseIP(h); bad || err != nil || ip == nil || !ip.IsLoopback() {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	l, err := net.Listen("tcp", *listen)
	if err != nil {
		// Most likely it is open already: show that one.
		fmt.Fprintln(stderr, "Ja és obert, o un altre programa fa servir "+*listen+".")
		if !*quiet {
			obreNavegador("http://" + *listen)
		}
		return 1
	}
	defer l.Close()
	c := &casa{dir: *data, clock: system.Clock{}}
	if err := c.prepara(); err != nil {
		fmt.Fprintln(stderr, "No es pot fer servir la carpeta de dades: "+*data)
		return 1
	}
	addr := l.Addr().String()
	srv := &http.Server{
		Handler:           (&porta{c: c, host: addr}).handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       time.Minute,
		WriteTimeout:      30 * time.Minute, // a copy of 2 GiB on a slow disk
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
	}
	fmt.Fprintf(stdout, "El teu organisme viu en aquesta màquina: http://%s\nCarpeta: %s\nTreballa mentre aquesta finestra és oberta. Per aturar-lo, tanca-la.\n", addr, *data)
	go c.viu(ctx, pas, stdout)
	go func() {
		<-ctx.Done()
		sh, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(sh)
	}()
	if !*quiet {
		obreNavegador("http://" + addr)
	}
	if err := srv.Serve(l); !errors.Is(err, http.ErrServerClosed) {
		return 1
	}
	return 0
}

func carpeta() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "9xadn-casa")
}

// obreNavegador opens a loopback address made by run.
func obreNavegador(url string) {
	name, args := "xdg-open", []string{url}
	switch runtime.GOOS {
	case "windows":
		name, args = "rundll32", []string{"url.dll,FileProtocolHandler", url}
	case "darwin":
		name = "open"
	}
	_ = exec.Command(name, args...).Start()
}
