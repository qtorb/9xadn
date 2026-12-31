//go:build !js

package main

// estatMostra decideix si la finestra s'ha d'ensenyar.
// El show inicial es consumeix una sola vegada. Un tancament de l'usuari
// guanya sobre qualsevol show que encara estigui a la cua.
type estatMostra struct {
	volgut  bool
	pendent bool
}

func (e *estatMostra) arrenca(mostra bool) {
	e.volgut = mostra
	e.pendent = mostra
}

func (e *estatMostra) creada() bool {
	if !e.pendent {
		return false
	}
	e.pendent = false
	return e.volgut
}

func (e *estatMostra) tancaUsuari() {
	e.volgut = false
	e.pendent = false
}

func (e *estatMostra) demana() {
	e.volgut = true
}

func (e *estatMostra) potMostrar() bool {
	return e.volgut
}
