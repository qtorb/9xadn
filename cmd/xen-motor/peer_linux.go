//go:build linux

package main

import (
	"errors"
	"net"
	"syscall"
)

const peerSupported = true

// peerUID asks the kernel for the user at the other end of a Unix socket
// (SO_PEERCRED): the one that made the connection, whatever it says of
// itself. It returns -1 with the error.
func peerUID(c net.Conn) (int, error) {
	uc, ok := c.(*net.UnixConn)
	if !ok {
		return -1, errors.New("not a Unix socket")
	}
	raw, err := uc.SyscallConn()
	if err != nil {
		return -1, err
	}
	var cred *syscall.Ucred
	var cerr error
	if err := raw.Control(func(fd uintptr) {
		cred, cerr = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	}); err != nil {
		return -1, err
	}
	if cerr != nil || cred == nil {
		return -1, errors.Join(errors.New("no credentials of the peer"), cerr)
	}
	return int(cred.Uid), nil
}
