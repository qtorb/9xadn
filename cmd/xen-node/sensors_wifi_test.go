//go:build !js

package main

import (
	"context"
	"strings"
	"testing"
)

func TestParseNetshWLAN(t *testing.T) {
	out := `
    Name                   : Wi-Fi
    SSID                   : Casa
    Authentication         : WPA2-Personal
`
	ssid, seg, iface := parseNetshWLAN(out)
	if ssid != "Casa" || seg != "WPA2" || iface != "Wi-Fi" {
		t.Fatalf("netsh: %q %q %q", ssid, seg, iface)
	}
	ssid, seg, _ = parseNetshWLAN("    Nombre                 : Wi-Fi\n    SSID                   : Casa\n    Autenticación          : WPA2-Personal\n")
	if ssid != "Casa" || seg != "WPA2" {
		t.Fatalf("netsh es: %q %q", ssid, seg)
	}
	ssid, seg = parseSystemProfilerWifi("          SSID: Lab\n          Security: WPA3 Personal\n")
	if ssid != "Lab" || seg != "WPA3" {
		t.Fatalf("profiler: %q %q", ssid, seg)
	}
	ssid, seg, _ = parseNetshWLAN("There is no wireless interface on the system.")
	if ssid != "" || seg != "Ethernet" {
		t.Fatalf("ethernet fallback: %q %q", ssid, seg)
	}
}

func TestParseNmcliIResolv(t *testing.T) {
	ssid, seg := parseNmcliWifi("no:Altres:WPA1\nyes:Lab:WPA3\n")
	if ssid != "Lab" || seg != "WPA3" {
		t.Fatalf("nmcli: %q %q", ssid, seg)
	}
	ssid, seg = parseNmcliWifi("yes:Cafe\\:Nord:WPA2\n")
	if ssid != "Cafe:Nord" || seg != "WPA2" {
		t.Fatalf("nmcli escapat: %q %q", ssid, seg)
	}
	dns := parseResolvConf("nameserver 1.1.1.1\nnameserver 8.8.8.8\nnameserver 1.1.1.1\n")
	if strings.Join(dns, ",") != "1.1.1.1,8.8.8.8" {
		t.Fatalf("dns: %v", dns)
	}
}

func TestParseProcNetTCP(t *testing.T) {
	out := `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:1F90 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 1
   1: 00000000:0050 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 2
`
	exp, loop := parseProcNetTCP(out, false)
	if len(exp) != 1 || exp[0] != "0.0.0.0:80" {
		t.Fatalf("exposats: %v", exp)
	}
	if len(loop) != 1 || loop[0] != "127.0.0.1:8080" {
		t.Fatalf("loopback: %v", loop)
	}
}

func TestParseNetstatListen(t *testing.T) {
	out := "  TCP    0.0.0.0:135    0.0.0.0:0    LISTENING\n  TCP    127.0.0.1:18790    0.0.0.0:0    LISTENING\n"
	exp, loop := parseNetstatListen(out)
	if len(exp) != 1 || !strings.Contains(exp[0], "135") {
		t.Fatalf("win exposats: %v", exp)
	}
	if len(loop) != 1 || !strings.Contains(loop[0], "18790") {
		t.Fatalf("win loop: %v", loop)
	}
}

func TestNivellWifiIBaseline(t *testing.T) {
	r := &resultatWifi{SSID: "Cafe", Seguretat: "Open"}
	if n := nivellWifi(r, nil); n != "alert" {
		t.Fatalf("open: %s %v", n, r.Troballes)
	}
	r = &resultatWifi{SSID: "Casa", Seguretat: "WPA2", DNS: []string{"1.1.1.1"}}
	base := &liniaBaseWifi{SSID: "Casa", Seguretat: "WPA3", DNS: []string{"1.1.1.1"}}
	if n := nivellWifi(r, base); n != "alert" {
		t.Fatalf("canvi xifrat: %s", n)
	}
}

func TestWifiPostureLocalSenseEscaneig(t *testing.T) {
	res, err := executaWifiPosture(context.Background(), "", nil, nil)
	if err != nil || res == nil {
		t.Fatal(err)
	}
	if res.Nivell != "ok" && res.Nivell != "warn" && res.Nivell != "alert" {
		t.Fatalf("nivell: %s", res.Nivell)
	}
	text := textEvidenciaWifi("wifi-local", res)
	if !strings.Contains(text, "[EVIDENCE]") {
		t.Fatalf("evidencia: %s", text)
	}
	baix := strings.ToLower(text)
	for _, p := range []string{"worm", "gusano", "antivirus"} {
		if strings.Contains(baix, p) {
			t.Errorf("text prohibit %q", p)
		}
	}
}

func TestEsInterficieVPN(t *testing.T) {
	if !esInterficieVPN("utun3") || !esInterficieVPN("wg0") || !esInterficieVPN("tailscale0") {
		t.Fatal("havia de detectar VPN local")
	}
	if esInterficieVPN("eth0") || esInterficieVPN("en0") {
		t.Fatal("ethernet no és VPN")
	}
}

func TestClassificaSeguretat(t *testing.T) {
	if classificaSeguretatWifi("WPA2-Personal") != "WPA2" {
		t.Fatal("wpa2")
	}
	if classificaSeguretatWifi("Open") != "Open" {
		t.Fatal("open")
	}
	if parseNetworksetupAirport("You are not associated with an AirPort network."); true {
		ssid, seg := parseNetworksetupAirport("You are not associated with an AirPort network.")
		if ssid != "" || seg != "Ethernet" {
			t.Fatalf("airport: %q %q", ssid, seg)
		}
	}
}
