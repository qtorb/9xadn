//go:build !windows && !js

package main

import (
	"fmt"
	"io"
)

func avisInstanciaAntiga(stderr io.Writer) {
	fmt.Fprintln(stderr, msgInstanciaAntiga)
}

func mostraAvisNatiu(string) {}
