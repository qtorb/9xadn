//go:build !windows

package main

// v0.06.6: a macOS i Linux els permisos 0600/0700 ja són efectius; no canvia res.

func restringeixPrivatACL(string, bool) error { return nil }

func restringeixArbrePrivat(string) {}
