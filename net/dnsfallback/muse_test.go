// SPDX-License-Identifier: BSD-3-Clause

package dnsfallback

import (
	"slices"
	"testing"

	"tailscale.com/tailcfg"
)

func TestMuseFallbackOrder(t *testing.T) {
	t.Setenv("TS_MUSE_DERP_REGIONS", "tok:7e")
	dm := &tailcfg.DERPMap{Regions: map[tailcfg.DERPRegionID]*tailcfg.DERPRegion{
		7: {RegionID: 7, RegionCode: "tok", Nodes: []*tailcfg.DERPNode{
			{Name: "7e", HostName: "chosen"}, {Name: "7f", HostName: "other"},
		}},
	}}
	before := []nameIP{{dnsName: "other"}, {dnsName: "chosen"}, {dnsName: "backup"}}
	v4, v6 := slices.Clone(before), slices.Clone(before)
	preferProbeHosts(dm, dm, v4, v6)
	if !slices.Equal(v4, before) || !slices.Equal(v6, before) {
		t.Fatal("unrestricted probes changed the order")
	}
	preferProbeHosts(dm, dm.ForAutomaticProbes(), v4, v6)
	want := []nameIP{before[1], before[0], before[2]}
	if dm.ForAutomaticProbes() == dm {
		want = before
	}
	if !slices.Equal(v4, want) || !slices.Equal(v6, want) {
		t.Fatal(v4, v6)
	}
}
