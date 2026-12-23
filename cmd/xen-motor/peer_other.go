//go:build !linux && !js

package main

import (
	"errors"
	"net"
)

// Only Linux, where the motor is deployed, has SO_PEERCRED as used here:
// elsewhere --client is refused at start.
const peerSupported = false

func peerUID(net.Conn) (int, error) { return -1, errors.New("no SO_PEERCRED on this system") }
