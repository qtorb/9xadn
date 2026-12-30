//go:build windows && !js && xen_prova_tanca

package main

import "time"

func init() {
	retardTancaFinestra = 2500 * time.Millisecond
}
