//go:build windows && !js

package main

// El botó Install 9xADN ha d'instal·lar amb Invoke d'UI Automation i amb
// teclat. L'element es torna a localitzar just abans d'activar-lo.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestV0067InstallAmbInvoke(t *testing.T) {
	provaInstallDesDelBoto(t, "invoke")
}

func TestV0067InstallAmbTeclat(t *testing.T) {
	provaInstallDesDelBoto(t, "teclat")
}

func provaInstallDesDelBoto(t *testing.T, com string) {
	t.Helper()
	dades := t.TempDir()
	t.Setenv("XEN_NODE_DADES", dades)
	t.Cleanup(func() {
		aturaPanellProva(dades)
		if exe, err := exeInstallat(); err == nil {
			if pid := pidAmbExe(exe); pid != 0 {
				aturaPanellProva(dades)
			}
		}
		netejaInstallacioProva()
	})
	netejaInstallacioProva()
	app := compilaAppAmbIcona(t)
	cmd := exec.Command(app)
	cmd.Env = append(os.Environ(), "XEN_NODE_DADES="+dades, "XEN_NODE_SENSE_MCP_HEAL=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		fills := descendentsCapturats(uint32(cmd.Process.Pid))
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		// La còpia instal·lada és filla d'aquest procés i ha de continuar viva
		// després d'instal·lar: cal tancar-la abans d'esperar els fills.
		aturaPanellProva(dades)
		esperaCapturaWebView(t, fills, 20*time.Second)
	}()
	if esperaPanell(t, dades, 20*time.Second) == "" {
		t.Fatal("el .exe sense instal·lar no ha obert el panell")
	}
	hwnd := esperaFinestra(t, uint32(cmd.Process.Pid), 15*time.Second)
	if hwnd == 0 {
		t.Fatal("no hi ha finestra de benvinguda")
	}
	if !esperaVisible(hwnd, true, 8*time.Second) {
		t.Fatal("la benvinguda ha de ser visible abans d'activar Install")
	}

	script := filepath.Join(t.TempDir(), "activa.ps1")
	if err := os.WriteFile(script, []byte(scriptActivaInstall), 0o600); err != nil {
		t.Fatal(err)
	}
	ps := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", script, "-Com", com, "-Hwnd", strconv.FormatUint(uint64(hwnd), 10))
	out, err := ps.CombinedOutput()
	if err != nil {
		t.Fatalf("activar Install amb %s: %v\n%s", com, err, out)
	}

	inst, err := exeInstallat()
	if err != nil {
		t.Fatal(err)
	}
	pid := esperaProces(t, inst, 20*time.Second)
	if pid == 0 {
		t.Fatalf("Install amb %s no ha arrencat la còpia instal·lada\n%s", com, out)
	}
	hwnd = esperaFinestra(t, pid, 15*time.Second)
	if hwnd == 0 || !esperaVisible(hwnd, true, 8*time.Second) {
		t.Fatalf("després d'Install amb %s la finestra instal·lada no és visible", com)
	}
}

const scriptActivaInstall = `
param([string]$Com, [string]$Hwnd)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes
Add-Type -AssemblyName System.Windows.Forms
Add-Type @"
using System;
using System.Runtime.InteropServices;
public class ActWin {
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern IntPtr FindWindow(string c, string t);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
}
"@
function Troba-Boto {
  $arrel = [System.Windows.Automation.AutomationElement]::RootElement
  $cond = New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty, 'Install 9xADN')
  for ($i = 0; $i -lt 20; $i++) {
    $b = $arrel.FindFirst([System.Windows.Automation.TreeScope]::Descendants, $cond)
    if ($b) { return $b }
    Start-Sleep -Milliseconds 250
  }
  return $null
}
$finestra = [IntPtr][int64]$Hwnd
if ($finestra -eq [IntPtr]::Zero) { throw 'no hi ha finestra 9xADN' }
[void][ActWin]::SetForegroundWindow($finestra)
Start-Sleep -Milliseconds 300
if ($Com -eq 'invoke') {
  $boto = Troba-Boto
  if (-not $boto) { throw 'no s''ha trobat Install 9xADN' }
  $inv = $boto.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern)
  $inv.Invoke()
  exit 0
}
if ($Com -ne 'teclat') { throw "mode desconegut $Com" }
$arribat = $false
for ($i = 0; $i -lt 16; $i++) {
  $focus = [System.Windows.Automation.AutomationElement]::FocusedElement
  if ($focus -and $focus.Current.Name -eq 'Install 9xADN') { $arribat = $true; break }
  [System.Windows.Forms.SendKeys]::SendWait('{TAB}')
  Start-Sleep -Milliseconds 150
}
if (-not $arribat) { throw 'Tab no ha arribat a Install 9xADN' }
[System.Windows.Forms.SendKeys]::SendWait('{ENTER}')
`
