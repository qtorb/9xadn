//go:build linux && !js

package main

import (
	"os"
	"strconv"
	"testing"
)

func TestLinuxFilsKernelNoMarquenParcial(t *testing.T) {
	if !esFilKernelLinux(2) {
		t.Fatal("kthreadd ha de comptar com a fil del nucli")
	}
	_, parcial := llistaProcessosOS()
	parcialNomesKernel := true
	ents, err := os.ReadDir("/proc")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 0 {
			continue
		}
		if _, err := os.Readlink("/proc/" + e.Name() + "/exe"); err != nil && !esFilKernelLinux(pid) {
			parcialNomesKernel = false
			break
		}
	}
	if parcialNomesKernel && parcial {
		t.Fatal("la cobertura no pot ser parcial només pels fils del nucli")
	}
}
