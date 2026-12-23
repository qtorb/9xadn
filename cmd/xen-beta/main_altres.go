//go:build !(js && wasm)

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "xen-beta: només funciona al navegador (GOOS=js GOARCH=wasm)")
	os.Exit(2)
}
