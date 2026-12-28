//go:build !js

package main

// Execució d'ordres natives amb arguments fixos (mai interpolació de shell)
// i temps acotat. A Windows, amagaOrdre evita qualsevol finestra de consola.

import (
	"bytes"
	"context"
	"os/exec"
	"time"
)

const tempsOrdreSensor = 3 * time.Second

func executaOrdre(ctx context.Context, nom string, args ...string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	cctx, cancel := context.WithTimeout(ctx, tempsOrdreSensor)
	defer cancel()
	cmd := exec.CommandContext(cctx, nom, args...)
	amagaOrdre(cmd)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return buf.String(), err
}
