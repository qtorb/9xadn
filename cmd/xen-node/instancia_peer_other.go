//go:build !linux && !windows && !darwin && !js

package main

func procesEscoltaDeConfianca(string) bool { return false }

func pidEscoltaPanell(string) uint32 { return 0 }

func tempsCreacioProces(uint32) uint64 { return 0 }

func tancaProcesPanellOS(string) bool { return false }
