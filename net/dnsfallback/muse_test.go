// SPDX-License-Identifier: BSD-3-Clause

package dnsfallback

import (
	"encoding/base64"
	"slices"
	"testing"

	"tailscale.com/tailcfg"
)

func TestMuseBootstrap(t *testing.T) {
	if !tailcfg.MuseIPv4() {
		t.Skip("Muse distribution test")
	}
	data := base64.StdEncoding.EncodeToString([]byte(`[
		{"code":"tok","nodes":[{"name":"7e","host":"derp7e.tailscale.com","ip":"192.0.2.7"},{"name":"7f","host":"derp7f.tailscale.com","ip":"192.0.2.8"}]},
		{"code":"nyc","nodes":[{"name":"1i","host":"derp1i.tailscale.com","ip":"192.0.2.1"}]},
		{"code":"ord","nodes":[{"name":"12d","host":"derp12d.tailscale.com","ip":"192.0.2.12"}]}
	]`))
	for selection, want := range map[string][]string{
		"tok:7e": {"7e"}, "tok,ord": {"12d", "7e", "7f"}, "tok:7x": {}, "nyc:7e": {},
		"all": {"12d", "1i", "7e", "7f"},
	} {
		t.Setenv("TS_MUSE_DERP_REGIONS", selection)
		dm, err := museBootstrapMap(data)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for id, r := range dm.Regions {
			for _, n := range r.Nodes {
				if n.IPv6 != "" || (n.Name == "7e" && id != 7) {
					t.Fatal(n)
				}
				got = append(got, n.Name)
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("%s: %v", selection, got)
		}
	}
	for _, bad := range []string{"", `[{"code":"tok","nodes":[{"name":"7e","host":"derp7e.tailscale.com","ip":"2001:db8::7"}]}]`} {
		if _, err := museBootstrapMap(base64.StdEncoding.EncodeToString([]byte(bad))); err == nil {
			t.Fatal("accepted invalid map")
		}
	}
}
