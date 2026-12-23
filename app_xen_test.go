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
		"Entra a 9xADN",
		"Has perdut el codi? Recuperació en 7 dies",
		"coses per fer",
		"Avui no hi ha res.",
		"Per què ho he mirat:",
		"Sí, obre l’issue",
		"No he pogut llegir ${x}. Ho torno a provar demà.",
		"El teu organisme està en pausa",
		"Torna’l a posar en marxa",
		"Avui he mirat",
		// Delivery 13 of Marca: screens C1, E1, E2 and E3.
		"El teu compte",
		"Baixa el teu organisme",
		"En un fitxer, quan vulguis",
		"En un fitxer que és teu. Aquí l’organisme continua igual, també si està en pausa.",
		"Què ha mirat, què ha trobat i què li has respost",
		"El seu criteri inicial",
		"El teu compte i els accessos a les fonts",
		"Frase per protegir el fitxer",
		"12 caràcters o més. Que no sigui la contrasenya del compte.",
		"Repeteix la frase",
		"Guarda bé la frase. Sense la frase, el fitxer no s’obre. No te la podrem recuperar.",
		"Baixa el fitxer",
		"Comprova que tens el fitxer",
		"Mira a la carpeta de baixades",
		"Et caldrà la frase.",
		"Continua al seu lloc, i encara el podem llegir.",
		"Ja el tinc",
		"Torna’l a baixar",
		"Preparant el fitxer…",
		"En calen 12 caràcters o més.",
		"Les dues frases no coincideixen.",
		"L’organisme està fent el cicle. Torna-ho a provar d’aquí a un moment.",
		"El fitxer no s’ha pogut crear. Al servidor no ha canviat res. Torna-ho a provar.",
		// Delivery 13, R1 to R6: the links of the mails (B7).
		"Has oblidat la contrasenya?",
		"Si aquesta adreça té un compte, hi arribarà un enllaç. Val 30 minuts.",
		"No s’ha canviat. Revisa el codi.",
		"Hem tancat totes les sessions. Torna a entrar.",
		"Si no has estat tu, atura-ho aquí. No cal que entris.",
		"La teva contrasenya i els teus codis són els mateixos.",
		"Si algú pot llegir el teu correu, canvia’n també la contrasenya.",
		"Tens 30 minuts per acabar.",
		"Si perds el mòbil, cada codi et deixa entrar una vegada. Només els ensenyem ara.",
		"Ha caducat o ja s’ha fet servir.",
		"I canvia la contrasenya del teu correu.",
	} {
		if !strings.Contains(all, text) {
			t.Errorf("fixed text missing: %q", text)
		}
	}
	// No visible text says «Xen» (MARCA45): only comments and paths do.
	visible := regexp.MustCompile(`(?s)<!--.*?-->`).ReplaceAllString(html, "") + regexp.MustCompile(`(?m)^\s*//.*$`).ReplaceAllString(js, "")
	if m := regexp.MustCompile(`.{0,30}\bXens?\b.{0,30}`).FindString(visible); m != "" {
		t.Errorf("a visible text says «Xen»: %q", m)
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
	// B5: and it reads the organism through one more, exporta, to seal it in
	// the browser (doc 31, P2).
	// B4: and it asks which repositories of the organism are no longer
	// found, through naixement. Choosing them is the page of the sign-up.
	want := []string{"/api/entrada", "/api/entrada/segon", "/api/estat", "/api/recuperacio", "/api/recuperacio/atura", "/api/recuperacio/completa", "/api/recuperacio/confirma", "/api/restabliment", "/api/restabliment/fi", "/api/sortida", "/api/xen/avui", "/api/xen/exporta", "/api/xen/fet", "/api/xen/naixement", "/api/xen/represa", "/api/xen/resposta"}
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
