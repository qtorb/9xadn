package main

import "testing"

func TestColocaFinestraDinsAreaUtil(t *testing.T) {
	// Pantalla 1024x768 amb barra de tasques de 40 px: la finestra de 1100x740
	// no hi cap i ha de quedar sencera dins l'àrea útil, centrada.
	x, y, w, h := collocaFinestra(0, 0, 1024, 728, 1100, 740)
	if x < 0 || y < 0 || x+w > 1024 || y+h > 728 {
		t.Fatalf("fora de l'àrea útil: %d,%d %dx%d", x, y, w, h)
	}
	if w != 1024-16 || h != 728-16 {
		t.Fatalf("mida %dx%d", w, h)
	}
	if x != (1024-w)/2 || y != (728-h)/2 {
		t.Fatalf("no centrada: %d,%d", x, y)
	}

	// Monitor secundari a l'esquerra, amb origen negatiu.
	x, y, w, h = collocaFinestra(-1920, 0, 0, 1040, 1100, 740)
	if x < -1920 || y < 0 || x+w > 0 || y+h > 1040 {
		t.Fatalf("monitor secundari: %d,%d %dx%d", x, y, w, h)
	}
	if w != 1100 || h != 740 {
		t.Fatalf("en un monitor gran es conserva la mida: %dx%d", w, h)
	}
}
