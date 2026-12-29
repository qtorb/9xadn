//go:build !js

package main

// Sensor nadiu de només lectura wifi_posture (v0.04.7). Inspecciona NOMÉS
// aquest ordinador i la interfície activa: SSID, xifratge, DNS locals, VPN
// local i sockets TCP d'aquesta màquina. Mai no escombra la LAN, ni fa ARP,
// ni prova ports d'altres equips. El resultat és [EVIDENCE], no una
// protecció absoluta.

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"strings"
	"time"
)

const (
	etiquetaEvidence = "[EVIDENCE]"
	notaWifi         = "Observed local network posture of this computer only. Not a guarantee of protection."
)

type resultatWifi struct {
	SSID           string   `json:"ssid,omitempty"`
	Seguretat      string   `json:"seguretat"`
	Interficie     string   `json:"interficie,omitempty"`
	DNS            []string `json:"dns,omitempty"`
	VPNActiva      bool     `json:"vpn_activa"`
	VPNInterficies []string `json:"vpn_interficies,omitempty"`
	PortsExposats  []string `json:"ports_exposats,omitempty"`
	PortsLoopback  []string `json:"ports_loopback,omitempty"`
	Portal         string   `json:"portal,omitempty"`
	Nivell         string   `json:"nivell"`
	Troballes      []string `json:"troballes"`
	DuradaMS       int64    `json:"durada_ms"`
}

type liniaBaseWifi struct {
	SSID      string   `json:"ssid"`
	Seguretat string   `json:"seguretat"`
	DNS       []string `json:"dns,omitempty"`
	VPN       bool     `json:"vpn"`
	Ports     []string `json:"ports,omitempty"`
}

func classificaSeguretatWifi(s string) string {
	u := strings.ToUpper(strings.TrimSpace(s))
	switch {
	case u == "" || u == "--" || u == "UNKNOWN" || u == "N/A":
		return "Unknown"
	case strings.Contains(u, "WPA3"):
		return "WPA3"
	case strings.Contains(u, "WPA2"):
		return "WPA2"
	case strings.Contains(u, "WPA"):
		return "WPA2"
	case strings.Contains(u, "WEP"):
		return "WEP"
	case strings.Contains(u, "OPEN") || strings.Contains(u, "NONE") || u == "OPEN":
		return "Open"
	case strings.Contains(u, "ETHERNET") || strings.Contains(u, "WIRED"):
		return "Ethernet"
	default:
		return "Unknown"
	}
}

func parseNetshWLAN(out string) (ssid, seguretat, iface string) {
	for _, linia := range strings.Split(out, "\n") {
		l := strings.TrimSpace(linia)
		clau, val, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(clau))
		v := strings.TrimSpace(val)
		switch {
		case k == "ssid" && !strings.Contains(k, "bssid"):
			if ssid == "" {
				ssid = v
			}
		case strings.Contains(k, "authentication") || strings.Contains(k, "autenticaci") || strings.Contains(k, "xifrat") || strings.Contains(k, "cipher") || strings.Contains(k, "cifrado") || strings.Contains(k, "seguridad") || strings.Contains(k, "security") || k == "auth":
			if seguretat == "" || seguretat == "Unknown" {
				seguretat = classificaSeguretatWifi(v)
			}
		case k == "name" || k == "nombre" || k == "nom" || strings.HasPrefix(k, "name"):
			if iface == "" {
				iface = v
			}
		}
	}
	lowOut := strings.ToLower(out)
	if ssid == "" && (strings.Contains(lowOut, "there is no wireless interface") || strings.Contains(lowOut, "no hay ninguna interfaz inalámbrica") || strings.Contains(lowOut, "no hi ha cap interfície sense fil") || strings.Contains(lowOut, "no hay ninguna interfaz inalambrica")) {
		return "", "Ethernet", ""
	}
	if seguretat == "" {
		seguretat = "Unknown"
	}
	return ssid, seguretat, iface
}

func parseNetworksetupAirport(out string) (ssid, seguretat string) {
	low := strings.ToLower(out)
	if strings.Contains(low, "not associated") || strings.Contains(low, "wi-fi power is off") {
		return "", "Ethernet"
	}
	if _, rest, ok := strings.Cut(out, ":"); ok {
		ssid = strings.TrimSpace(rest)
	}
	if ssid == "" {
		return "", "Unknown"
	}
	return ssid, "Unknown"
}

func parseNmcliCamps(linia string) []string {
	var camps []string
	var b strings.Builder
	escap := false
	for _, r := range linia {
		if escap {
			b.WriteRune(r)
			escap = false
			continue
		}
		if r == '\\' {
			escap = true
			continue
		}
		if r == ':' {
			camps = append(camps, b.String())
			b.Reset()
			continue
		}
		b.WriteRune(r)
	}
	camps = append(camps, b.String())
	return camps
}

func parseNmcliWifi(out string) (ssid, seguretat string) {
	for _, linia := range strings.Split(out, "\n") {
		parts := parseNmcliCamps(strings.TrimSpace(linia))
		if len(parts) < 3 {
			continue
		}
		if parts[0] == "yes" || parts[0] == "sí" || parts[0] == "*" {
			ssid = parts[1]
			seguretat = classificaSeguretatWifi(parts[len(parts)-1])
			return ssid, seguretat
		}
	}
	return "", "Unknown"
}

func parseSystemProfilerWifi(out string) (ssid, seguretat string) {
	for _, linia := range strings.Split(out, "\n") {
		l := strings.TrimSpace(linia)
		low := strings.ToLower(l)
		if strings.HasPrefix(low, "ssid:") || strings.HasPrefix(l, "SSID:") {
			if _, v, ok := strings.Cut(l, ":"); ok && strings.TrimSpace(v) != "" && ssid == "" {
				ssid = strings.TrimSpace(v)
			}
		}
		if strings.Contains(low, "security") || strings.Contains(low, "seguridad") || strings.Contains(low, "seguretat") {
			if _, v, ok := strings.Cut(l, ":"); ok {
				seguretat = classificaSeguretatWifi(v)
			}
		}
	}
	if ssid == "" {
		return "", "Unknown"
	}
	if seguretat == "" {
		seguretat = "Unknown"
	}
	return ssid, seguretat
}

func parseResolvConf(out string) []string {
	var dns []string
	vist := map[string]bool{}
	for _, linia := range strings.Split(out, "\n") {
		l := strings.TrimSpace(linia)
		if !strings.HasPrefix(l, "nameserver") {
			continue
		}
		camps := strings.Fields(l)
		if len(camps) < 2 {
			continue
		}
		ip := camps[1]
		if net.ParseIP(ip) == nil || vist[ip] {
			continue
		}
		vist[ip] = true
		dns = append(dns, ip)
	}
	return dns
}

func parseNetshDNS(out string) []string {
	var dns []string
	vist := map[string]bool{}
	for _, linia := range strings.Split(out, "\n") {
		for _, tok := range strings.Fields(linia) {
			tok = strings.Trim(tok, ":,")
			if ip := net.ParseIP(tok); ip != nil && !vist[ip.String()] {
				vist[ip.String()] = true
				dns = append(dns, ip.String())
			}
		}
	}
	return dns
}

func parseScutilDNS(out string) []string {
	var dns []string
	vist := map[string]bool{}
	for _, linia := range strings.Split(out, "\n") {
		l := strings.TrimSpace(linia)
		if !strings.Contains(strings.ToLower(l), "nameserver") {
			continue
		}
		_, val, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		ip := strings.TrimSpace(val)
		if net.ParseIP(ip) != nil && !vist[ip] {
			vist[ip] = true
			dns = append(dns, ip)
		}
	}
	return dns
}

func esInterficieVPN(nom string) bool {
	n := strings.ToLower(nom)
	for _, p := range []string{"utun", "tun", "tap", "wg", "tailscale", "ppp", "ipsec", "nordlynx", "proton", "wireguard"} {
		if n == p || strings.HasPrefix(n, p) {
			return true
		}
	}
	return false
}

func detectaVPNLocal() (bool, []string) {
	ifs, err := net.Interfaces()
	if err != nil {
		return false, nil
	}
	var noms []string
	for _, iface := range ifs {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		if esInterficieVPN(iface.Name) {
			noms = append(noms, iface.Name)
		}
	}
	sort.Strings(noms)
	return len(noms) > 0, noms
}

func parseProcNetTCP(out string, ipv6 bool) (exposats, loopback []string) {
	linies := strings.Split(out, "\n")
	for i, linia := range linies {
		if i == 0 {
			continue
		}
		camps := strings.Fields(linia)
		if len(camps) < 4 {
			continue
		}
		if camps[3] != "0A" { // TCP_LISTEN
			continue
		}
		host, port, ok := parseHexAddrPort(camps[1], ipv6)
		if !ok {
			continue
		}
		etiqueta := fmt.Sprintf("%s:%d", host, port)
		if esLoopbackHost(host) {
			loopback = append(loopback, etiqueta)
		} else if host == "0.0.0.0" || host == "::" {
			exposats = append(exposats, etiqueta)
		}
	}
	sort.Strings(exposats)
	sort.Strings(loopback)
	return exposats, loopback
}

func parseHexAddrPort(s string, ipv6 bool) (string, int, bool) {
	hostHex, portHex, ok := strings.Cut(s, ":")
	if !ok {
		return "", 0, false
	}
	var port int
	if _, err := fmt.Sscanf(portHex, "%x", &port); err != nil {
		return "", 0, false
	}
	if ipv6 {
		if len(hostHex) != 32 {
			return "", 0, false
		}
		b := make([]byte, 16)
		for i := 0; i < 16; i++ {
			var v byte
			if _, err := fmt.Sscanf(hostHex[i*2:i*2+2], "%02x", &v); err != nil {
				return "", 0, false
			}
			b[i] = v
		}
		// /proc/net/tcp6 stores 32-bit words in little-endian.
		for w := 0; w < 4; w++ {
			b[w*4], b[w*4+3] = b[w*4+3], b[w*4]
			b[w*4+1], b[w*4+2] = b[w*4+2], b[w*4+1]
		}
		return net.IP(b).String(), port, true
	}
	if len(hostHex) != 8 {
		return "", 0, false
	}
	var b [4]byte
	for i := 0; i < 4; i++ {
		var v byte
		if _, err := fmt.Sscanf(hostHex[i*2:i*2+2], "%02x", &v); err != nil {
			return "", 0, false
		}
		b[3-i] = v
	}
	return net.IP(b[:]).String(), port, true
}

func esLoopbackHost(h string) bool {
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func parseNetstatListen(out string) (exposats, loopback []string) {
	vistE, vistL := map[string]bool{}, map[string]bool{}
	for _, linia := range strings.Split(out, "\n") {
		l := strings.TrimSpace(linia)
		low := strings.ToLower(l)
		if !strings.Contains(low, "listen") {
			continue
		}
		camps := strings.Fields(l)
		if len(camps) < 2 {
			continue
		}
		local := camps[1]
		if strings.HasPrefix(strings.ToLower(camps[0]), "tcp") && len(camps) >= 4 && !strings.Contains(camps[1], ":") && !strings.Contains(camps[1], ".") {
			// macOS: tcp4  0  0  127.0.0.1.18790  *.*  LISTEN
			local = camps[3]
			if strings.Contains(local, ".") && strings.Count(local, ".") >= 4 && !strings.Contains(local, ":") {
				i := strings.LastIndex(local, ".")
				if i > 0 {
					local = local[:i] + ":" + local[i+1:]
				}
			}
			if local == "*.*" {
				continue
			}
			if strings.HasPrefix(local, "*.") {
				local = "0.0.0.0:" + strings.TrimPrefix(local, "*.")
			}
		}
		host, port, err := net.SplitHostPort(local)
		if err != nil {
			continue
		}
		if host == "*" || host == "0.0.0.0" || host == "::" || host == "[::]" {
			et := "0.0.0.0:" + port
			if host == "::" || host == "[::]" {
				et = "[::]:" + port
			}
			if !vistE[et] {
				vistE[et] = true
				exposats = append(exposats, et)
			}
			continue
		}
		if esLoopbackHost(strings.Trim(host, "[]")) {
			et := net.JoinHostPort(host, port)
			if !vistL[et] {
				vistL[et] = true
				loopback = append(loopback, et)
			}
		}
	}
	sort.Strings(exposats)
	sort.Strings(loopback)
	return exposats, loopback
}

func nivellWifi(r *resultatWifi, base *liniaBaseWifi) string {
	nivell := "ok"
	puja := func(n string) {
		ordre := map[string]int{"ok": 0, "warn": 1, "alert": 2}
		if ordre[n] > ordre[nivell] {
			nivell = n
		}
	}
	switch r.Seguretat {
	case "Open", "WEP":
		puja("alert")
		r.Troballes = append(r.Troballes, "wifi encryption is "+r.Seguretat)
	case "Unknown":
		if r.SSID != "" {
			puja("warn")
			r.Troballes = append(r.Troballes, "wifi encryption could not be determined")
		}
	}
	if len(r.PortsExposats) > 0 {
		puja("warn")
		r.Troballes = append(r.Troballes, fmt.Sprintf("%d local TCP ports listen on a wildcard address", len(r.PortsExposats)))
	}
	if base != nil && r.SSID != "" && base.SSID == r.SSID {
		if base.Seguretat != "" && r.Seguretat != "" && base.Seguretat != r.Seguretat {
			puja("alert")
			r.Troballes = append(r.Troballes, "wifi encryption changed since the last baseline for this SSID")
		}
		if !mateixConjunt(base.DNS, r.DNS) && len(base.DNS) > 0 {
			puja("warn")
			r.Troballes = append(r.Troballes, "configured DNS servers changed since the last baseline for this SSID")
		}
		if base.VPN != r.VPNActiva {
			puja("warn")
			r.Troballes = append(r.Troballes, "VPN indicator changed since the last baseline for this SSID")
		}
	}
	if len(r.Troballes) == 0 {
		r.Troballes = append(r.Troballes, "no local posture change stood out")
	}
	return nivell
}

func mateixConjunt(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	aa, bb := append([]string{}, a...), append([]string{}, b...)
	sort.Strings(aa)
	sort.Strings(bb)
	for i := range aa {
		if aa[i] != bb[i] {
			return false
		}
	}
	return true
}

func textEvidenciaWifi(id string, r *resultatWifi) string {
	if r == nil {
		return etiquetaEvidence + " " + notaWifi + "\n"
	}
	raw, _ := json.Marshal(r)
	s := fmt.Sprintf("%s %s\ncomprovacio: %s\ntipus: wifi_posture\nnivell: %s\nssid: %s\nseguretat: %s\nvpn: %t\ndns: %s\nports_exposats: %s\n%s\n",
		etiquetaEvidence, notaWifi, id, r.Nivell, r.SSID, r.Seguretat, r.VPNActiva, strings.Join(r.DNS, ","), strings.Join(r.PortsExposats, ","), string(raw))
	if teSecret(s) || teSecretOrganisme(s) {
		s = etiquetaEvidence + " " + notaWifi + "\n[hidden]\n"
	}
	return retalla(s, maxValorMemoria)
}

// executaWifiPosture inspecciona només aquest equip. urlPortal és opcional i
// passa pel client HTTP amb DNS pinning; si és buida, no hi ha cap petició.
func executaWifiPosture(ctx context.Context, urlPortal string, dominis []string, base *liniaBaseWifi) (*resultatWifi, error) {
	inici := time.Now()
	if ctx == nil {
		ctx = context.Background()
	}
	ssid, seg, iface := llegeixWifiLocal(ctx)
	dns := llegeixDNSLocal(ctx)
	vpn, vpnIfs := detectaVPNLocal()
	exp, loop := llegeixSocketsLocals(ctx)
	res := &resultatWifi{
		SSID: ssid, Seguretat: seg, Interficie: iface, DNS: dns,
		VPNActiva: vpn, VPNInterficies: vpnIfs,
		PortsExposats: exp, PortsLoopback: loop,
	}
	if urlPortal != "" && len(dominis) > 0 {
		pctx, cancel := context.WithTimeout(ctx, tempsTotalAudit)
		final, estat, _, _, _, err := segueixAudit(pctx, urlPortal, dominis)
		cancel()
		if err != nil {
			res.Portal = "unreachable_or_blocked"
			res.Troballes = append(res.Troballes, "optional HTTPS sanity check did not complete")
		} else {
			res.Portal = fmt.Sprintf("%s status=%d", final, estat)
		}
	}
	res.Nivell = nivellWifi(res, base)
	res.DuradaMS = time.Since(inici).Milliseconds()
	return res, nil
}
