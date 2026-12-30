// SPDX-License-Identifier: BSD-3-Clause

package tsdial

import (
	"context"
	"errors"
	"net"
	"syscall"
	"testing"

	"tailscale.com/tailcfg"
)

func TestMuseSystemDial(t *testing.T) {
	if !tailcfg.MuseIPv4() {
		t.Skip("Muse distribution test")
	}
	var calls []string
	d := NewFromFuncForDebug(t.Logf, func(_ context.Context, network, addr string) (net.Conn, error) {
		calls = append(calls, network)
		return nil, net.ErrClosed
	})
	for _, network := range []string{"tcp", "udp", "tcp6", "udp6"} {
		_, err := d.SystemDial(t.Context(), network, "test.invalid:443")
		if len(network) == 4 && !errors.Is(err, syscall.EAFNOSUPPORT) {
			t.Fatal(err)
		}
	}
	if len(calls) != 2 || calls[0] != "tcp4" || calls[1] != "udp4" {
		t.Fatal(calls)
	}
}
