// SPDX-License-Identifier: GPL-3.0-or-later
package view

import (
	"encoding/json"
	"io/fs"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// TestEveryTownHasItsLook: each setting has its own houses, flats, shops,
// public buildings and paving, each climate its yards and paint, and every
// picture named is in the bundle.
func TestEveryTownHasItsLook(t *testing.T) {
	data, err := bundled.ReadFile("assets/tileset.json")
	if err != nil {
		t.Fatal(err)
	}
	var set struct {
		Directory string
		Lands     struct {
			Buildings map[string]map[string][]string
			Streets   map[string][]string
			Yards     map[string][][]any
			Paint     map[string]map[string][]string
		}
	}
	if err := json.Unmarshal(data, &set); err != nil {
		t.Fatal(err)
	}
	drawn := func(image string) {
		t.Helper()
		if _, err := fs.Stat(bundled, set.Directory+image); err != nil {
			t.Error(err)
		}
	}
	settings, err := lexicon.Settings()
	if err != nil || len(settings) == 0 {
		t.Fatal(settings, err)
	}
	for _, s := range settings {
		for _, kind := range []string{"house", "flats", "shop", "public"} {
			looks := set.Lands.Buildings[s.ID][kind]
			if len(looks) == 0 {
				t.Error(s.ID, "has no", kind)
			}
			for _, image := range looks {
				drawn(image)
			}
		}
		if len(set.Lands.Streets[s.ID]) != 2 {
			t.Fatal(s.ID, "has no paving")
		}
		drawn(set.Lands.Streets[s.ID][0])
	}
	for _, climate := range []string{"cold", "temperate", "hot", "dry", "wet"} {
		if len(set.Lands.Yards[climate]) == 0 || len(set.Lands.Paint[climate]["house"]) == 0 {
			t.Error(climate, "has no look")
		}
		for _, yard := range set.Lands.Yards[climate] {
			drawn(yard[0].(string))
		}
	}
}
