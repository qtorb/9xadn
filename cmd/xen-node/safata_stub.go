//go:build !windows && !js

package main

// A macOS i Linux no hi ha icona de safata: el panell s'obre al navegador
// i el procés s'atura amb el senyal de sempre.

func iniciaSafata(obre func(), surt func()) {}

func aturaSafata() {}
