// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestSpeciesSample(t *testing.T) {
	var records []Species
	for i := 1; i <= 10000; i++ {
		records = append(records, Species{ID: fmt.Sprintf("Q%d", i), Scientific: "Example species", Country: "CAN", Month: i%12 + 1, Group: "Insecta"})
	}
	c, err := ComposeContent([]Pack{{Ref: PackRef{ID: "example", Version: 1}, Species: records}})
	if err != nil {
		t.Fatal(err)
	}
	b := townWith(t, 42, TownVillage, 0, -1, c).town
	again := townWith(t, 42, TownVillage, 0, -1, c).town
	if !reflect.DeepEqual(b.Bugs, again.Bugs) || len(b.Bugs) > 2*bugsMost+wildBugs.most || len(b.Content.byCountry) != 0 || b.validBugs() != nil {
		t.Fatal("sample not stable or bounded", len(b.Bugs))
	}
	var count int
	for _, g := range b.Bugs {
		if s := g.Record; s != nil {
			count++
			if !strings.Contains(b.specimenFact(s), s.Scientific) || !strings.Contains(b.speciesName(s), s.Scientific) {
				t.Fatal(s, b.specimenFact(s))
			}
		}
	}
	if count < bugsLeast {
		t.Fatal("missing sample")
	}
	raw, err := json.Marshal(b.Bugs)
	if err != nil {
		t.Fatal(err)
	}
	b.Bugs = nil
	if json.Unmarshal(raw, &b.Bugs) != nil || b.validBugs() != nil || !reflect.DeepEqual(b.Bugs, again.Bugs) {
		t.Fatal("restore")
	}
}
