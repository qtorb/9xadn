//go:build !js

package main

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// escoltaA opens where xen-api listens, as xen-id does (E21b, BUILDER248):
// unix:PATH behind Caddy, where X-Forwarded-For is trusted (proxy), or a
// loopback address for development, where it is never trusted.
func escoltaA(addr string) (l net.Listener, proxy bool, err error) {
	if path, ok := strings.CutPrefix(addr, "unix:"); ok {
		if !socketNet(path) {
			return nil, false, errors.New("unix: el camí ha de ser absolut i net")
		}
		l, err := escoltaSocket(path)
		return l, true, err
	}
	if !loopback(addr) {
		return nil, false, errors.New("només unix:CAMÍ o una adreça de loopback")
	}
	l, err = net.Listen("tcp", addr)
	return l, false, err
}

func socketNet(path string) bool { return filepath.IsAbs(path) && filepath.Clean(path) == path }

// escoltaSocket opens the socket 0660. A socket left by a dead process is
// removed; any other file at the path is not touched.
func escoltaSocket(path string) (net.Listener, error) {
	if fi, err := os.Lstat(path); err == nil {
		if fi.Mode().Type() != fs.ModeSocket {
			return nil, errors.New("el camí existeix i no és un socket")
		}
		if err := os.Remove(path); err != nil {
			return nil, err
		}
	}
	old := syscall.Umask(0o117)
	l, err := net.Listen("unix", path)
	syscall.Umask(old)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o660); err != nil {
		l.Close()
		return nil, err
	}
	return l, nil
}

// client is the client's address: behind the socket, the last
// X-Forwarded-For entry (Caddy replaces the header of an untrusted client);
// on loopback, the peer. nil if there is none. It goes on to xen-id as it
// is; only the limits here group it (clauIP).
func (a *api) client(r *http.Request) net.IP {
	if a.proxy {
		if xff := r.Header.Values("X-Forwarded-For"); len(xff) > 0 {
			parts := strings.Split(xff[len(xff)-1], ",")
			return net.ParseIP(strings.TrimSpace(parts[len(parts)-1]))
		}
		return nil
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return net.ParseIP(host)
}

// clauIP is the key of the limits: an IPv4 address, or an IPv6 /64
// (BUILDER249). Without an address, all such requests share one key.
func clauIP(ip net.IP) string {
	if ip == nil {
		return "socket"
	}
	if v4 := ip.To4(); v4 != nil {
		return v4.String()
	}
	return ip.Mask(net.CIDRMask(64, 128)).String() + "/64"
}

// unixTransport reaches xen-id on its socket; the host of the URL is ignored.
func unixTransport(path string) *http.Transport {
	return &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", path)
		},
		MaxIdleConns:    4,
		IdleConnTimeout: 60e9,
	}
}

// multBloc is how many times the limit of one address a whole /48 gets.
const multBloc = 4

// compta returns the counter of key in t for the minute of ara, making room
// when the table is full: first by dropping the minutes that are over, and
// then the oldest one. A full table never refuses a new client (S2 of the
// independent review): it forgets the client it has not seen for longest.
func compta(t map[string]*comptador, key string, ara time.Time, max int) *comptador {
	c := t[key]
	if c != nil && ara.Sub(c.inici) < time.Minute {
		return c
	}
	if c == nil && len(t) >= max {
		var vella string
		var quan time.Time
		for k, v := range t {
			if ara.Sub(v.inici) >= time.Minute {
				delete(t, k)
			} else if vella == "" || v.inici.Before(quan) {
				vella, quan = k, v.inici
			}
		}
		if len(t) >= max {
			delete(t, vella)
		}
	}
	c = &comptador{inici: ara}
	t[key] = c
	return c
}

// bloc is the /48 of an IPv6 key of clauIP, or "" for an IPv4 address.
func bloc(clau string) string {
	pre, ok := strings.CutSuffix(clau, "/64")
	if !ok {
		return ""
	}
	ip := net.ParseIP(pre)
	if ip == nil {
		return ""
	}
	return ip.Mask(net.CIDRMask(48, 128)).String() + "/48"
}
