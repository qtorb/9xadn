//go:build !windows && !darwin && !linux && !js

package main

import "context"

func llegeixWifiLocal(ctx context.Context) (ssid, seguretat, iface string) {
	_ = ctx
	return "", "Unknown", ""
}

func llegeixDNSLocal(ctx context.Context) []string {
	_ = ctx
	return nil
}

func llegeixSocketsLocals(ctx context.Context) (exposats, loopback []string) {
	_ = ctx
	return nil, nil
}
