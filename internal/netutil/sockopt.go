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

// NewDialerWithSockopt returns a net.Dialer with TCP Fast Open and Keepalive enabled.
func NewDialerWithSockopt(timeout net.Dialer) net.Dialer {
	dialer := timeout
	dialer.Control = func(network, address string, c syscall.RawConn) error {
		return ApplyTFO(c)
	}
	return dialer
}

// NewListenConfigWithSockopt returns a net.ListenConfig with TCP Fast Open and Keepalive enabled.
func NewListenConfigWithSockopt() net.ListenConfig {
	return net.ListenConfig{
		Control: func(network, address string, c syscall.RawConn) error {
			return ApplyTFO(c)
		},
	}
}

// DialContextWithSockopt is a helper for DialContext with TFO and Keepalive.
func DialContextWithSockopt(ctx context.Context, network, address string, timeout net.Dialer) (net.Conn, error) {
	dialer := NewDialerWithSockopt(timeout)
	return dialer.DialContext(ctx, network, address)
}

// ListenWithSockopt is a helper for Listen with TFO and Keepalive.
func ListenWithSockopt(ctx context.Context, network, address string) (net.Listener, error) {
	lc := NewListenConfigWithSockopt()
	return lc.Listen(ctx, network, address)
}
