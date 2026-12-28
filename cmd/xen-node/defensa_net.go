//go:build !js

package main

import "net"

func netSplit(s string) (string, string, error) {
	return net.SplitHostPort(s)
}
