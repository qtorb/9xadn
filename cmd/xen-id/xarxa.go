//go:build !js

package main

import (
	"errors"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// escoltaA opens where xen-id listens (E21b, BUILDER248):
//
//   - unix:/run/xen-id/id.sock: the deployment. Only Caddy and xen-api can
//     reach the socket (its folder belongs to a group with only them), so
//     the X-Forwarded-For they send is the client's address.
//   - 127.0.0.1:PORT or [::1]:PORT: development and tests. Any local user
//     can reach a loopback port, so X-Forwarded-For is never trusted there.
//
// proxy says which: whether X-Forwarded-For is trusted.
func escoltaA(addr string) (l net.Listener, proxy bool, err error) {
	if path, ok := strings.CutPrefix(addr, "unix:"); ok {
		if !filepath.IsAbs(path) || filepath.Clean(path) != path {
			return nil, false, errors.New("unix: el camí ha de ser absolut i net")
		}
		l, err := escoltaSocket(path)
		return l, true, err
	}
	host, port, err := net.SplitHostPort(addr)
	if ip := net.ParseIP(host); err != nil || port == "" || ip == nil || !ip.IsLoopback() {
		return nil, false, errors.New("només unix:CAMÍ o una adreça de loopback")
	}
	l, err = net.Listen("tcp", addr)
	return l, false, err
}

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

// ipDe is the key of the client for the limits and the security log: its
// IPv4 address, or its IPv6 /64, since one machine usually holds a whole
// /64 and could otherwise change address at each request (E21b, BUILDER249).
//
// Behind the socket (proxy) it is the last X-Forwarded-For entry: Caddy
// replaces the header of an untrusted client with its own address, and
// xen-api passes on the one Caddy gave it. On loopback the header is
// ignored and the key is the peer's address.
func (a *api) ipDe(r *http.Request) string {
	if a.proxy {
		if xff := r.Header.Values("X-Forwarded-For"); len(xff) > 0 {
			parts := strings.Split(xff[len(xff)-1], ",")
			if ip := net.ParseIP(strings.TrimSpace(parts[len(parts)-1])); ip != nil {
				return clauIP(ip)
			}
		}
		return "socket"
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip != nil {
		return clauIP(ip)
	}
	return host
}

// clauIP is an IPv4 address as it is (also when written as IPv4 in IPv6),
// or an IPv6 address cut to its /64.
func clauIP(ip net.IP) string {
	if v4 := ip.To4(); v4 != nil {
		return v4.String()
	}
	return ip.Mask(net.CIDRMask(64, 128)).String() + "/64"
}
