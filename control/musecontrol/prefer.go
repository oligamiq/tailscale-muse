// SPDX-License-Identifier: BSD-3-Clause

// Package musecontrol prefers endpoints verified by the Muse hook.
package musecontrol

import (
	"context"
	"io"
	"net/netip"
	"os"
	"slices"
	"strings"
	"time"

	"tailscale.com/tailcfg"
)

func candidates(host string) []netip.Addr {
	if !tailcfg.MuseIPv4() || (host != "controlplane.tailscale.com" && host != "login.tailscale.com") {
		return nil
	}
	path := os.Getenv("TS_MUSE_CONTROL_FILE")
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 8192 {
		return nil
	}
	var ips []netip.Addr
	for line := range strings.Lines(string(data)) {
		f := strings.Fields(line)
		if len(f) != 4 || f[0] != "ok" || f[2] != host+":443" || (f[1] != "control" && f[1] != "login") {
			continue
		}
		ip, err := netip.ParseAddr(f[3])
		if err == nil && ip.Is4() && ip.IsGlobalUnicast() && !ip.IsPrivate() && !slices.Contains(ips, ip) {
			ips = append(ips, ip)
			if len(ips) == 16 {
				break
			}
		}
	}
	return ips
}

// Try verified addresses before the regular dial plan. A failed TLS or
// Noise handshake counts as a failure too. Close any losing connections.
func Prefer[T io.Closer](ctx context.Context, host string, dial func(context.Context, netip.Addr) (T, error)) (T, bool) {
	var zero T
	ips := candidates(host)
	if len(ips) == 0 {
		return zero, false
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type result struct {
		conn T
		err  error
	}
	ch := make(chan result)
	for i, ip := range ips {
		go func() {
			if i > 0 {
				select {
				case <-ctx.Done():
					return
				case <-time.After(time.Duration(i) * 150 * time.Millisecond):
				}
			}
			attempt, stop := context.WithTimeout(ctx, 3*time.Second)
			defer stop()
			conn, err := dial(attempt, ip)
			select {
			case ch <- result{conn, err}:
			case <-ctx.Done():
				if err == nil {
					conn.Close()
				}
			}
		}()
	}
	for range ips {
		select {
		case r := <-ch:
			if r.err == nil {
				return r.conn, true
			}
		case <-ctx.Done():
			return zero, false
		}
	}
	return zero, false
}
