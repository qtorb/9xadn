package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"strings"
	"testing"
)

func TestLinuxSVGEsVectorDeMarca(t *testing.T) {
	raw, err := os.ReadFile("../../assets/linux/9xadn.svg")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if strings.Contains(s, "base64") || strings.Contains(s, "image/png") {
		t.Fatal("el SVG de Linux ha de ser vectorial, sense PNG incrustat")
	}
	if !strings.Contains(s, `fill="#00A39A"`) || !strings.Contains(s, `fill="#FFFFFF"`) {
		t.Fatal("el SVG ha de ser el 9x turquesa sobre blanc")
	}
	fav, err := os.ReadFile("../../cmd/xen-node/panell/nou/favicon.svg")
	if err != nil {
		t.Fatal(err)
	}
	if pathD(s) == "" || pathD(s) != pathD(string(fav)) {
		t.Fatal("el traç del SVG de Linux ha de coincidir amb el favicon del panell")
	}
}

func TestAppIconIcnsMides(t *testing.T) {
	raw, err := os.ReadFile("../../assets/macos/AppIcon.icns")
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 8 || string(raw[:4]) != "icns" {
		t.Fatal("capçalera icns")
	}
	if int(binary.BigEndian.Uint32(raw[4:8])) != len(raw) {
		t.Fatal("mida icns")
	}
	want := map[string]bool{
		"icp4": false, "icp5": false, "ic11": false, "ic12": false,
		"ic07": false, "ic13": false, "ic08": false, "ic14": false,
		"ic09": false, "ic10": false,
	}
	off := 8
	for off+8 <= len(raw) {
		typ := string(raw[off : off+4])
		n := int(binary.BigEndian.Uint32(raw[off+4 : off+8]))
		if n < 8 || off+n > len(raw) {
			t.Fatalf("entrada %s malmesa", typ)
		}
		payload := raw[off+8 : off+n]
		if !bytes.HasPrefix(payload, []byte("\x89PNG\r\n\x1a\n")) {
			t.Errorf("%s no és PNG", typ)
		}
		if _, ok := want[typ]; ok {
			want[typ] = true
		}
		off += n
	}
	for typ, ok := range want {
		if !ok {
			t.Errorf("falta la mida %s", typ)
		}
	}
}

func pathD(svg string) string {
	const marca = `d="`
	i := strings.Index(svg, marca)
	if i < 0 {
		return ""
	}
	rest := svg[i+len(marca):]
	j := strings.Index(rest, `"`)
	if j < 0 {
		return ""
	}
	return rest[:j]
}
