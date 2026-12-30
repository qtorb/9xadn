//go:build !js

package main

import "testing"

type vistaSurtJaProva struct {
	tancat    int
	dispatch  int
	run       int
	terminate int
	destroy   int
	hwnd      uintptr
}

func (v *vistaSurtJaProva) CloseBrowser() { v.tancat++ }
func (v *vistaSurtJaProva) FinestraNativa() uintptr {
	return v.hwnd
}
func (v *vistaSurtJaProva) Dispatch(func()) { v.dispatch++ }
func (v *vistaSurtJaProva) Run()            { v.run++ }
func (v *vistaSurtJaProva) Terminate()      { v.terminate++ }
func (v *vistaSurtJaProva) Destroy()        { v.destroy++ }

func TestTancaFinestraSurtJaAlFilUI(t *testing.T) {
	v := &vistaSurtJaProva{hwnd: 42}
	var destruida uintptr
	tancaFinestraSurtJa(v, func(hwnd uintptr) { destruida = hwnd })
	if v.tancat != 1 {
		t.Fatalf("CloseBrowser s'ha de cridar al fil de la UI: %d", v.tancat)
	}
	if destruida != 42 {
		t.Fatalf("la finestra s'havia de destruir: %d", destruida)
	}
	if v.dispatch != 0 || v.run != 0 {
		t.Fatalf("surtJa no pot dependre de Dispatch ni de Run: dispatch=%d run=%d", v.dispatch, v.run)
	}
	if v.destroy != 0 {
		t.Fatal("Destroy envia WM_CLOSE i la subclass l'amagaria; cal destruir la finestra")
	}
}
