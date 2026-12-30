//go:build !linux && !windows && !darwin && !js

package main

func procesEscoltaDeConfianca(string) bool { return false }
