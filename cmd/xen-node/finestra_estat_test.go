//go:build !js

package main

import "testing"

func TestEstatMostraConsumeixElShowUnCopIElTancamentGuanya(t *testing.T) {
	var e estatMostra
	e.arrenca(true)
	if !e.creada() {
		t.Fatal("el primer show s'havia de consumir en crear la finestra")
	}
	if e.creada() {
		t.Fatal("el show inicial no es pot consumir dos cops")
	}
	if !e.potMostrar() {
		t.Fatal("després del show inicial la finestra ha de poder veure's")
	}

	e.tancaUsuari()
	if e.potMostrar() {
		t.Fatal("un tancament ha de guanyar sobre un show pendent")
	}
	if e.creada() {
		t.Fatal("després de tancar no hi ha d'haver un altre show inicial")
	}

	e.demana()
	if !e.potMostrar() {
		t.Fatal("un rellanç explícit ha de tornar a permetre mostrar")
	}
}

func TestEstatMostraTancarAbansDeCrearDescartaElShow(t *testing.T) {
	var e estatMostra
	e.arrenca(true)
	e.tancaUsuari()
	if e.creada() || e.potMostrar() {
		t.Fatal("tancar mentre carrega ha de descartar el show inicial")
	}
}
