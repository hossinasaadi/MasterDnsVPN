// ==============================================================================
// MasterDnsVPN
// Author: MasterkinG32
// Github: https://github.com/masterking32
// Year: 2026
// ==============================================================================

package netutil

import (
	"context"
	"net"
	"syscall"
)

// NewTFODialer returns a net.Dialer with TCP Fast Open enabled.
func NewTFODialer(timeout net.Dialer) net.Dialer {
	dialer := timeout
	dialer.Control = func(network, address string, c syscall.RawConn) error {
		return ApplyTFO(c)
	}
	return dialer
}

// NewTFOListenConfig returns a net.ListenConfig with TCP Fast Open enabled.
func NewTFOListenConfig() net.ListenConfig {
	return net.ListenConfig{
		Control: func(network, address string, c syscall.RawConn) error {
			return ApplyTFO(c)
		},
	}
}

// DialContextWithTFO is a helper for DialContext with TFO.
func DialContextWithTFO(ctx context.Context, network, address string, timeout net.Dialer) (net.Conn, error) {
	dialer := NewTFODialer(timeout)
	return dialer.DialContext(ctx, network, address)
}

// ListenWithTFO is a helper for Listen with TFO.
func ListenWithTFO(ctx context.Context, network, address string) (net.Listener, error) {
	lc := NewTFOListenConfig()
	return lc.Listen(ctx, network, address)
}
