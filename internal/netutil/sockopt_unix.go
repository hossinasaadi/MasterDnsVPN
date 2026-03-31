//go:build !windows
// +build !windows

// ==============================================================================
// MasterDnsVPN
// Author: MasterkinG32
// Github: https://github.com/masterking32
// Year: 2026
// ==============================================================================

package netutil

import (
	"syscall"

	"golang.org/x/sys/unix"
)

// ApplyTFO sets the TCP_FASTOPEN socket option on the given RawConn.
// On Linux/macOS, this enables TCP Fast Open.
func ApplyTFO(c syscall.RawConn) error {
	return c.Control(func(fd uintptr) {
		// Set TCP_FASTOPEN.
		// Value 1 enables it with a default queue length (or as a client).
		_ = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_TCP, unix.TCP_FASTOPEN, 1)
	})
}
