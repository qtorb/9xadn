//go:build !windows || js

package main

import "io"

func preparaCopiaMCPPaquet(io.Writer) {}

func camiCopiaMCPPaquet() string { return "" }
