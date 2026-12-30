//go:build !js

package main

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

func fmtPortHex(port int) string {
	return fmt.Sprintf("%04X", port)
}

func portDePanell(panellURL string) int {
	u, err := url.Parse(panellURL)
	if err != nil {
		return 0
	}
	host := u.Host
	if host == "" {
		host = strings.TrimPrefix(strings.TrimSuffix(panellURL, "/"), "http://")
	}
	_, port, err := net.SplitHostPort(host)
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(port)
	if err != nil || n <= 0 || n > 65535 {
		return 0
	}
	return n
}
