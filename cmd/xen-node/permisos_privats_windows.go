//go:build windows

package main

import (
	"io/fs"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// v0.06.6: a Windows els permisos 0600/0700 de Go no canvien l'ACL NTFS: un
// fitxer hereta l'ACL de la carpeta. Si la carpeta de dades és en una carpeta
// compartida (o personalitzada amb XEN_NODE_DADES), altres usuaris podrien
// llegir els fitxers privats. Aquí cada fitxer o carpeta privat rep una DACL
// protegida (sense herència) amb una sola entrada: control total per a
// l'usuari actual, l'equivalent de 0600/0700 a Unix.

func sidUsuariActual() (*windows.SID, error) {
	tok := windows.GetCurrentProcessToken()
	u, err := tok.GetTokenUser()
	if err != nil {
		return nil, err
	}
	return u.User.Sid.Copy()
}

// restringeixPrivatACL posa al camí una DACL protegida només per a l'usuari actual.
func restringeixPrivatACL(cami string, dir bool) error {
	sid, err := sidUsuariActual()
	if err != nil {
		return err
	}
	flags := ""
	if dir {
		flags = "OICI" // els fitxers nous de dins hereten la mateixa restricció
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;" + flags + ";FA;;;" + sid.String() + ")")
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(cami, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil, nil, dacl, nil)
}

// nomesUsuariActual comprova que la DACL és protegida i només dona accés a
// l'usuari actual (o a SYSTEM/Administradors, que sempre hi poden accedir).
func nomesUsuariActual(cami string) (bool, string, error) {
	sd, err := windows.GetNamedSecurityInfo(cami, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return false, "", err
	}
	ctrl, _, err := sd.Control()
	if err != nil {
		return false, "", err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return false, "", err
	}
	sddl := sd.String()
	if ctrl&windows.SE_DACL_PROTECTED == 0 || dacl == nil {
		return false, sddl, nil
	}
	sid, err := sidUsuariActual()
	if err != nil {
		return false, sddl, err
	}
	if dacl.AceCount != 1 {
		return false, sddl, nil
	}
	return strings.Contains(sddl, ";"+sid.String()+")"), sddl, nil
}

// restringeixArbrePrivat aplica la restricció a una carpeta privada i a tot el
// que conté, sense seguir enllaços ni unions. Els errors s'ignoren per fitxer:
// un fitxer bloquejat no ha d'impedir obrir l'app.
func restringeixArbrePrivat(arrel string) {
	_ = filepath.WalkDir(arrel, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			return nil
		}
		if !d.IsDir() && !d.Type().IsRegular() {
			return nil
		}
		_ = restringeixPrivatACL(p, d.IsDir())
		return nil
	})
}
