package arch_test

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestAppXen checks the static app of the Xen #1 (E19, web/xen): the fixed
// texts of delivery 10 (MARCA36) are there, no data of the view enters as
// HTML, nothing loads from another origin, and the page carries no inline
// script or style, so a strict CSP holds (BUILDER241–243).
func TestAppXen(t *testing.T) {
	read := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	html, js, css := read("web/xen/index.html"), read("web/xen/xen.js"), read("web/xen/xen.css")
	all := html + js

	for _, text := range []string{
		"Entra al teu Xen",
		"Has perdut el codi? Recuperació en 7 dies",
		"coses per fer",
		"Avui no hi ha res.",
		"Per què ho he mirat:",
		"Sí, obre l’issue",
		"No he pogut llegir ${x}. Ho torno a provar demà.",
		"El teu Xen està en pausa",
		"Torna’l a posar en marxa",
		"Avui he mirat",
	} {
		if !strings.Contains(all, text) {
			t.Errorf("fixed text missing: %q", text)
		}
	}
	for _, bad := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "eval(", "new Function", "localStorage", "sessionStorage", "indexedDB", "document.cookie"} {
		if strings.Contains(js, bad) {
			t.Errorf("xen.js uses %s", bad)
		}
	}
	// The only absolute URL the app knows is github.com, for «Sí» and the proof.
	for _, u := range regexp.MustCompile(`https?://[^\s"'`+"`"+`)<>]+`).FindAllString(all+css, -1) {
		t.Errorf("absolute URL in the app: %s", u)
	}
	if !strings.Contains(js, `x.hostname === "github.com"`) {
		t.Errorf("xen.js does not limit links to github.com")
	}
	if !strings.Contains(js, `"noopener,noreferrer"`) {
		t.Errorf("«Sí» does not open GitHub without opener")
	}
	// The app writes to the Xen only through the four routes of xen-api, and
	// signs in only through xen-id; no other path (CTO53).
	paths := map[string]bool{}
	for _, m := range regexp.MustCompile(`"(/api/[a-z/]+)"`).FindAllStringSubmatch(js, -1) {
		paths[m[1]] = true
	}
	want := []string{"/api/entrada", "/api/entrada/segon", "/api/estat", "/api/recuperacio", "/api/sortida", "/api/xen/avui", "/api/xen/fet", "/api/xen/represa", "/api/xen/resposta"}
	if len(paths) != len(want) {
		t.Errorf("paths %v, want %v", paths, want)
	}
	for _, p := range want {
		if !paths[p] {
			t.Errorf("path %s missing", p)
		}
	}
	if regexp.MustCompile(`<script>|<script [^>]*>[^<]`).MatchString(html) || strings.Contains(html, "<style") || regexp.MustCompile(` (style|on[a-z]+)=`).MatchString(html) {
		t.Errorf("index.html has inline script, style or handlers")
	}
	if !strings.Contains(html, `default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'`) {
		t.Errorf("index.html has no strict CSP")
	}
	for _, rule := range []string{"outline:3px solid var(--tq)", "prefers-reduced-motion:reduce", "color-scheme:light dark", "min-height:44px", "font-size:16px",
		"--tq:#00a39a", "#0b0b0b", "#eef0f2", "#d3f1ee", "--amb:#ffb21e", "--stone:#7d8088"} {
		if !strings.Contains(css, rule) {
			t.Errorf("xen.css lacks %q", rule)
		}
	}
	if strings.Contains(css, "font:") && regexp.MustCompile(`font:[^;}]*inherit`).MatchString(css) {
		t.Errorf("xen.css has a font shorthand with inherit: the browser drops it")
	}
}
