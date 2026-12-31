// SPDX-License-Identifier: BSD-3-Clause

package musecontrol

import (
	"context"
	"net"
	"net/netip"
	"os"
	"sync/atomic"
	"tailscale.com/tailcfg"
	"testing"
)

func TestMusePrefer(t *testing.T) {
	if !tailcfg.MuseIPv4() {
		t.Skip("Muse only")
	}
	path := t.TempDir() + "/verified"
	t.Setenv("TS_MUSE_CONTROL_FILE", path)
	const host = "controlplane.tailscale.com"
	if err := os.WriteFile(path, []byte(`pending control controlplane.tailscale.com:443 192.0.2.3
denied control controlplane.tailscale.com:443 192.0.2.4
ok login login.tailscale.com:443 192.0.2.5
ok control controlplane.tailscale.com:443 127.0.0.1
ok control controlplane.tailscale.com:443 192.0.2.1
ok control controlplane.tailscale.com:443 192.0.2.1
ok control controlplane.tailscale.com:443 192.0.2.2
`), 0600); err != nil {
		t.Fatal(err)
	}
	if len(candidates(host)) != 2 || len(candidates("login.tailscale.com")) != 1 || len(candidates("other")) != 0 {
		t.Fatal("wrong selection")
	}
	for _, success := range []bool{false, true} {
		var calls atomic.Int32
		conn, ok := Prefer(t.Context(), host, func(ctx context.Context, ip netip.Addr) (net.Conn, error) {
			calls.Add(1)
			if success && ip.String() == "192.0.2.2" {
				a, b := net.Pipe()
				b.Close()
				return a, nil
			}
			return nil, net.ErrClosed
		})
		if ok != success || calls.Load() != 2 {
			t.Fatal(ok, calls.Load())
		}
		if ok {
			conn.Close()
		}
	}
}
