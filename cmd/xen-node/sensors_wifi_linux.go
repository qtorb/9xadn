//go:build linux && !js

package main

import (
	"context"
	"os"
	"strings"
)

func llegeixWifiLocal(ctx context.Context) (ssid, seguretat, iface string) {
	if out, err := executaOrdre(ctx, "nmcli", "-t", "-f", "ACTIVE,SSID,SECURITY", "dev", "wifi"); err == nil || out != "" {
		ssid, seguretat = parseNmcliWifi(out)
		if ssid != "" {
			return ssid, seguretat, ""
		}
	}
	if out, err := executaOrdre(ctx, "iw", "dev"); err == nil || out != "" {
		for _, linia := range strings.Split(out, "\n") {
			l := strings.TrimSpace(linia)
			if strings.HasPrefix(l, "Interface ") {
				iface = strings.TrimSpace(strings.TrimPrefix(l, "Interface "))
			}
			if strings.HasPrefix(l, "ssid ") {
				ssid = strings.TrimSpace(strings.TrimPrefix(l, "ssid "))
			}
		}
		if iface != "" {
			if info, _ := executaOrdre(ctx, "iw", "dev", iface, "link"); info != "" {
				if strings.Contains(strings.ToLower(info), "not connected") {
					ssid = ""
				}
			}
		}
	}
	if ssid == "" {
		w := llegeixFitxerSistema("/proc/net/wireless")
		if strings.TrimSpace(w) == "" || !strings.Contains(w, ":") {
			return "", "Ethernet", iface
		}
		return "", "Unknown", iface
	}
	if seguretat == "" {
		seguretat = "Unknown"
	}
	return ssid, seguretat, iface
}

func llegeixDNSLocal(ctx context.Context) []string {
	_ = ctx
	return parseResolvConf(llegeixFitxerSistema("/etc/resolv.conf"))
}

func llegeixSocketsLocals(ctx context.Context) (exposats, loopback []string) {
	_ = ctx
	e4, l4 := parseProcNetTCP(llegeixFitxerSistema("/proc/net/tcp"), false)
	e6, l6 := parseProcNetTCP(llegeixFitxerSistema("/proc/net/tcp6"), true)
	return append(e4, e6...), append(l4, l6...)
}

func llegeixFitxerSistema(cami string) string {
	b, err := os.ReadFile(cami)
	if err != nil {
		return ""
	}
	return string(b)
}
