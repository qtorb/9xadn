//go:build !windows && !js

package main

// macOS i Linux: sense icona de safata. El panell es tanca amb el botó del panell o amb SIGTERM.
func iniciaSafata(obre, surt func()) {}

func aturaSafata() {}
