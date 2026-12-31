//go:build !js

package main

import "testing"

func TestTempsEsperaAturadaSuperaTancament(t *testing.T) {
	suma := tempsShutdownPanell + tempsFilFinestra + tempsWebViewAturada
	if tempsAturadaApp != suma {
		t.Fatalf("tempsAturadaApp = %s, suma dels límits de tancament = %s", tempsAturadaApp, suma)
	}
	if tempsEsperaAturada <= suma {
		t.Fatalf("qui espera (%s) ha de superar la suma del costat que tanca (%s)", tempsEsperaAturada, suma)
	}
	if terminiRelleu <= suma {
		t.Fatalf("el termini del relleu (%s) ha de superar la suma del tancament (%s)", terminiRelleu, suma)
	}
}
