//go:build !windows && !js

package main

import "os/exec"

func amagaOrdre(cmd *exec.Cmd) {}
