//go:build darwin && !js

package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func nomFitxerIcona() string { return "9xADN" }

func carpetaEscriptoriSistema() (string, error) {
	if out, err := exec.Command("osascript", "-e", "POSIX path of (path to desktop folder)").Output(); err == nil {
		p := strings.TrimSpace(string(out))
		if p != "" && filepath.IsAbs(p) {
			return strings.TrimRight(p, "/"), nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Desktop"), nil
}

func carpetaAppsUsuari() (string, error) {
	if d := strings.TrimSpace(os.Getenv(envAppsMac)); d != "" {
		return filepath.Abs(d)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Applications"), nil
}

func bundleActual() string {
	exe := executableActual()
	if exe == "" {
		return ""
	}
	// .../9xADN.app/Contents/MacOS/xen-node
	macOS := filepath.Dir(exe)
	contents := filepath.Dir(macOS)
	app := filepath.Dir(contents)
	if filepath.Base(macOS) == "MacOS" && filepath.Base(contents) == "Contents" && strings.HasSuffix(app, ".app") {
		return app
	}
	return ""
}

func appEnAplicacions(app string) bool {
	if app == "" {
		return false
	}
	net := filepath.Clean(app)
	if strings.HasPrefix(net, "/Applications/") {
		return true
	}
	apps, err := carpetaAppsUsuari()
	if err != nil {
		return false
	}
	return strings.HasPrefix(net, filepath.Clean(apps)+string(os.PathSeparator))
}

func calMoureAppMac() bool {
	app := bundleActual()
	if app == "" {
		return false
	}
	return !appEnAplicacions(app)
}

func installacioLocalPresent() bool {
	if app := bundleActual(); app != "" && appEnAplicacions(app) {
		return true
	}
	apps, err := carpetaAppsUsuari()
	if err != nil {
		return false
	}
	_, err = os.Lstat(filepath.Join(apps, "9xADN.app"))
	return err == nil
}

func carpetaInstallacioVisibleLocal() string {
	if app := bundleActual(); app != "" {
		return app
	}
	return executableActual()
}

func destiAppMac() string {
	if app := bundleActual(); app != "" {
		if appEnAplicacions(app) {
			return app
		}
		apps, err := carpetaAppsUsuari()
		if err == nil {
			candidat := filepath.Join(apps, "9xADN.app")
			if _, err := os.Lstat(candidat); err == nil {
				return candidat
			}
		}
		return app
	}
	return executableActual()
}

func creaIconaEscriptori() error {
	desti := destiAppMac()
	if desti == "" {
		return fmt.Errorf("sense app")
	}
	var aliasErr error
	lnk, err := camiIconaEscriptori()
	if err != nil {
		return err
	}
	if err := asseguraCarpeta(filepath.Dir(lnk)); err != nil {
		return err
	}
	if _, err := os.Lstat(lnk); err == nil {
		if !iconaNostra(lnk) {
			return fmt.Errorf("icona aliena: %s", camiOriginalAlias(lnk))
		}
		// Només es treu la icona que ja és nostra.
		if err := os.Remove(lnk); err != nil {
			return err
		}
	}
	if err := creaAliasFinder(lnk, desti); err == nil {
		return nil
	} else {
		aliasErr = err
	}
	// Si el Finder ha deixat la nostra icona, la instal·lació ja és correcta.
	if iconaNostra(lnk) {
		return nil
	}
	// Si el Finder ha deixat alguna cosa amb el nostre nom i no és nostra, no es toca.
	if _, err := os.Lstat(lnk); err == nil {
		return fmt.Errorf("icona aliena: %s", camiOriginalAlias(lnk))
	}
	if err := os.Symlink(desti, lnk); err != nil {
		return fmt.Errorf("alias: %v; symlink: %w", aliasErr, err)
	}
	return nil
}

func creaAliasFinder(lnk, desti string) error {
	// No esborra res de l'escriptori del Finder: si ja hi ha un element amb
	// aquest nom que no és nostre, la creació falla i no es toca.
	script := `on run argv
  set desti to POSIX file (item 1 of argv)
  set nom to item 2 of argv
  set carpeta to POSIX file (item 3 of argv)
  tell application "Finder"
    set escr to folder carpeta
    if exists (item nom of escr) then error "ja hi ha un element amb aquest nom"
    set nou to make alias file to desti at escr
    set name of nou to nom
  end tell
end run`
	cmd := exec.Command("osascript", "-", desti, nomFitxerIcona(), filepath.Dir(lnk))
	cmd.Stdin = strings.NewReader(script)
	out, err := cmd.CombinedOutput()
	// El Finder pot crear l'àlies i tot i així tornar un error en reanomenar-lo.
	if iconaNostra(lnk) {
		return nil
	}
	for _, alt := range []string{lnk + " alias", lnk + ".app alias"} {
		if iconaNostra(alt) {
			if _, statErr := os.Lstat(lnk); statErr == nil {
				return fmt.Errorf("icona aliena")
			}
			if renErr := os.Rename(alt, lnk); renErr != nil {
				return renErr
			}
			if iconaNostra(lnk) {
				return nil
			}
		}
	}
	if err != nil {
		return fmt.Errorf("alias: %v %s", err, strings.TrimSpace(string(out)))
	}
	if _, statErr := os.Lstat(lnk); statErr != nil {
		return statErr
	}
	return fmt.Errorf("alias no verificat")
}

func iconaNostra(p string) bool {
	fi, err := os.Lstat(p)
	if err != nil {
		return false
	}
	desti := destiAppMac()
	if desti == "" {
		return false
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		t, err := os.Readlink(p)
		if err != nil {
			return false
		}
		if !filepath.IsAbs(t) {
			t = filepath.Join(filepath.Dir(p), t)
		}
		return destiNostreMac(t, desti)
	}
	if !fi.Mode().IsRegular() {
		return false
	}
	// Àlies del Finder: el nom és el nostre i el destí es comprova amb osascript.
	// Si no es pot llegir el destí, no es considera nostre i no s'esborra.
	base := filepath.Base(p)
	if base != nomFitxerIcona() && base != "9xADN alias" && base != "9xADN.app alias" {
		return false
	}
	t := camiOriginalAlias(p)
	return t != "" && destiNostreMac(t, desti)
}

func camiOriginalAlias(p string) string {
	// original item no es pot convertir a alias: el Finder torna -1700.
	// Foundation resol l'àlies sense aquesta conversió.
	js := `ObjC.import("Foundation");
function run() {
  var raw = $.NSProcessInfo.processInfo.environment.objectForKey("XEN_ALIAS_PATH");
  if (!raw) return "";
  var p = raw.js;
  var url = $.NSURL.fileURLWithPath(p);
  var err = $();
  var resolved = $.NSURL.URLByResolvingAliasFileAtURLOptionsError(url, 0, err);
  if (!resolved || resolved.isNil()) return "";
  return ObjC.unwrap(resolved.path);
}`
	cmd := exec.Command("osascript", "-l", "JavaScript", "-e", js)
	cmd.Env = append(os.Environ(), "XEN_ALIAS_PATH="+p)
	if out, err := cmd.Output(); err == nil {
		if t := netejaCamiAlias(string(out)); t != "" {
			return t
		}
	}
	script := fmt.Sprintf(`tell application "Finder"
  set origItem to original item of (POSIX file %q as alias)
  try
    return POSIX path of origItem
  on error
    return POSIX path of (origItem as text)
  end try
end tell`, p)
	out, err := exec.Command("osascript", "-e", script).Output()
	if err != nil {
		return ""
	}
	return netejaCamiAlias(string(out))
}

func netejaCamiAlias(s string) string {
	return strings.TrimRight(strings.TrimSpace(s), "/")
}

// destiNostreMac: el destí és l'app actual, la còpia de ~/Applications o una
// 9xADN.app dins d'una carpeta Applications.
func destiNostreMac(t, desti string) bool {
	if mateixCamiIcona(t, desti) {
		return true
	}
	if app := bundleActual(); app != "" && mateixCamiIcona(t, app) {
		return true
	}
	if apps, err := carpetaAppsUsuari(); err == nil && mateixCamiIcona(t, filepath.Join(apps, "9xADN.app")) {
		return true
	}
	net := filepath.Clean(t)
	return filepath.Base(net) == "9xADN.app" && filepath.Base(filepath.Dir(net)) == "Applications"
}

func preparaInstallacioLocal(moure bool) error {
	if !moure || !calMoureAppMac() {
		return nil
	}
	origen := bundleActual()
	if origen == "" {
		return nil
	}
	apps, err := carpetaAppsUsuari()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(apps, 0o755); err != nil {
		return err
	}
	desti := filepath.Join(apps, "9xADN.app")
	if mateixCamiIcona(origen, desti) {
		return nil
	}
	_ = os.RemoveAll(desti)
	if err := exec.Command("ditto", origen, desti).Run(); err == nil {
		return nil
	}
	_ = os.RemoveAll(desti)
	return copiaArbre(origen, desti)
}

func treuInstallacioLocal() {}

func copiaArbre(origen, desti string) error {
	return filepath.Walk(origen, func(cami string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(origen, cami)
		if err != nil {
			return err
		}
		fora := filepath.Join(desti, rel)
		if info.IsDir() {
			return os.MkdirAll(fora, info.Mode())
		}
		if info.Mode()&os.ModeSymlink != 0 {
			t, err := os.Readlink(cami)
			if err != nil {
				return err
			}
			_ = os.Remove(fora)
			return os.Symlink(t, fora)
		}
		if err := os.MkdirAll(filepath.Dir(fora), 0o755); err != nil {
			return err
		}
		in, err := os.Open(cami)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(fora, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode())
		if err != nil {
			return err
		}
		_, err = io.Copy(out, in)
		cerr := out.Close()
		if err != nil {
			return err
		}
		return cerr
	})
}
