package main

import (
	"net"
	"net/url"
	"strings"
)

// navegacioPermesa deixa passar només l'origen exacte del panell local.
// about:blank es permet perquè WebView2 l'usa abans de la primera càrrega.
func navegacioPermesa(dest, origen string) bool {
	if dest == "" || dest == "about:blank" {
		return true
	}
	u, err := url.Parse(dest)
	if err != nil || u.Scheme != "http" || u.Host == "" || u.User != nil {
		return false
	}
	o, err := url.Parse(origen)
	if err != nil || o.Scheme != "http" || o.Host == "" {
		return false
	}
	return strings.EqualFold(u.Host, o.Host) && hostLocal(u.Hostname())
}

func hostLocal(h string) bool {
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func urlExternaPermesa(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	for _, c := range raw {
		if c < 0x20 || c == '"' || c == '\'' {
			return false
		}
	}
	return true
}
