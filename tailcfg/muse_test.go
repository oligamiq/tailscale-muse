// SPDX-License-Identifier: BSD-3-Clause

package tailcfg

import (
	"slices"
	"testing"
)

func TestMuseProbes(t *testing.T) {
	old := museProbeMode
	defer func() { museProbeMode = old }()
	m := &DERPMap{Regions: map[DERPRegionID]*DERPRegion{
		7:  {RegionID: 7, RegionCode: "tok"},
		12: {RegionID: 12, RegionCode: "ord"},
		1:  {RegionID: 1, RegionCode: "nyc"},
	}}
	museProbeMode = ""
	if m.ForAutomaticProbes() != m {
		t.Fatal("unmodified build must retain all regions")
	}
	museProbeMode = "tok-ord"
	p := m.ForAutomaticProbes()
	if !slices.Equal(p.RegionIDs(), []DERPRegionID{7, 12}) || len(m.Regions) != 3 {
		t.Fatal("wrong probe regions or shared map changed")
	}
	delete(m.Regions, 7)
	m.Regions[12].RegionCode = "other"
	if len(m.ForAutomaticProbes().Regions) != 0 {
		t.Fatal("unrelated region selected")
	}
}
