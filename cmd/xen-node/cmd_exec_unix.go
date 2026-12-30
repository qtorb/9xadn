//go:build !windows && !js

package main

import "os/exec"

func amagaOrdre(cmd *exec.Cmd) {}

func arrencaAppVisible(cmd *exec.Cmd) {}

func desvinculaSortida(cmd *exec.Cmd) func() { return func() {} }
