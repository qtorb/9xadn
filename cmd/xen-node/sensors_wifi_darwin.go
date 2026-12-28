//go:build darwin && !js

package main

import (
	"context"
	"os"
	"strings"
)

func llegeixWifiLocal(ctx context.Context) (ssid, seguretat, iface string) {
	for _, dev := range []string{"en0", "en1"} {
		out, err := executaOrdre(ctx, "networksetup", "-getairportnetwork", dev)
		if err != nil && out == "" {
			continue
		}
		ssid, seguretat = parseNetworksetupAirport(out)
		if ssid != "" {
			iface = dev
			break
		}
	}
	if ssid == "" {
		if out, err := executaOrdre(ctx, "wdutil", "info"); err == nil || out != "" {
			for _, linia := range strings.Split(out, "\n") {
				l := strings.TrimSpace(linia)
				if strings.HasPrefix(strings.ToLower(l), "ssid") {
					if _, v, ok := strings.Cut(l, ":"); ok {
						ssid = strings.TrimSpace(v)
					}
				}
				if strings.Contains(strings.ToLower(l), "security") {
					if _, v, ok := strings.Cut(l, ":"); ok {
						seguretat = classificaSeguretatWifi(v)
					}
				}
			}
		}
	}
	if ssid == "" {
		if out, _ := executaOrdre(ctx, "system_profiler", "SPAirPortDataType"); out != "" {
			for _, linia := range strings.Split(out, "\n") {
				l := strings.TrimSpace(linia)
				if strings.HasPrefix(l, "SSID:") || strings.Contains(l, "Current Network Information") {
					if _, v, ok := strings.Cut(l, ":"); ok && strings.TrimSpace(v) != "" && ssid == "" {
						ssid = strings.TrimSpace(v)
					}
				}
			}
		}
	}
	if ssid == "" {
		if seguretat == "" {
			seguretat = "Ethernet"
		}
	}
	if seguretat == "" {
		seguretat = "Unknown"
	}
	return ssid, seguretat, iface
}

func llegeixDNSLocal(ctx context.Context) []string {
	out, err := executaOrdre(ctx, "scutil", "--dns")
	if err != nil && out == "" {
		return parseResolvConf(llegeixFitxerSistema("/etc/resolv.conf"))
	}
	dns := parseScutilDNS(out)
	if len(dns) == 0 {
		return parseResolvConf(llegeixFitxerSistema("/etc/resolv.conf"))
	}
	return dns
}

func llegeixSocketsLocals(ctx context.Context) (exposats, loopback []string) {
	out, err := executaOrdre(ctx, "netstat", "-an", "-p", "tcp")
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
