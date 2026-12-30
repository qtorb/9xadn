package main

import "testing"

func TestNavegacioNomesOrigenDelPanell(t *testing.T) {
	origen := "http://127.0.0.1:18790/"
	casos := []struct {
		dest string
		ok   bool
	}{
		{"http://127.0.0.1:18790/", true},
		{"http://127.0.0.1:18790/index.html#configuracio", true},
		{"about:blank", true},
		{"http://127.0.0.1:18791/", false},
		{"http://localhost:18790/", false},
		{"https://127.0.0.1:18790/", false},
		{"https://example.com/", false},
		{"file:///C:/Windows/notepad.exe", false},
		{"javascript:alert(1)", false},
		{"http://example.com/", false},
	}
	for _, c := range casos {
		if navegacioPermesa(c.dest, origen) != c.ok {
			t.Errorf("%s: permès=%v, volgut %v", c.dest, !c.ok, c.ok)
		}
	}
	if !urlExternaPermesa("https://example.com/a") || urlExternaPermesa("javascript:alert(1)") || urlExternaPermesa("file:///tmp/x") {
		t.Fatal("només http i https poden sortir al navegador")
	}
}
