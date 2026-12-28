//go:build windows && !js

package main

import (
	"context"
	"os"
)

func llegeixWifiLocal(ctx context.Context) (ssid, seguretat, iface string) {
	out, err := executaOrdre(ctx, "netsh", "wlan", "show", "interfaces")
	if err != nil && out == "" {
		return "", "Unknown", ""
	}
	ssid, seguretat, iface = parseNetshWLAN(out)
	if ssid == "" && (seguretat == "" || seguretat == "Unknown") {
		seguretat = "Ethernet"
	}
	return ssid, seguretat, iface
}

func llegeixDNSLocal(ctx context.Context) []string {
	out, err := executaOrdre(ctx, "netsh", "interface", "ip", "show", "dns")
	if err != nil && out == "" {
		return nil
	}
	return parseNetshDNS(out)
}

func llegeixSocketsLocals(ctx context.Context) (exposats, loopback []string) {
	out, err := executaOrdre(ctx, "netstat", "-an", "-p", "TCP")
	if err != nil && out == "" {
		return nil, nil
	}
	return parseNetstatListen(out)
}

func llegeixFitxerSistema(cami string) string {
	b, err := os.ReadFile(cami)
	if err != nil {
		return ""
	}
	return string(b)
}
