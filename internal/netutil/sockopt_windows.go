//go:build windows
// +build windows

// ==============================================================================
// MasterDnsVPN
// Author: MasterkinG32
// Github: https://github.com/masterking32
// Year: 2026
// ==============================================================================

package netutil

import (
	"syscall"
)

// TCP_FASTOPEN constant for Windows
const TCP_FASTOPEN = 15

// ApplyTFO sets the TCP_FASTOPEN socket option on the given RawConn.
// On Windows, this enables TCP Fast Open.
func ApplyTFO(c syscall.RawConn) error {
	return c.Control(func(fd uintptr) {
		// Set TCP_FASTOPEN for Windows.
		// Value 1 enables it.
		_ = syscall.SetsockoptInt(syscall.Handle(fd), syscall.IPPROTO_TCP, TCP_FASTOPEN, 1)
	})
}
