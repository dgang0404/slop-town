// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

func historyVisit(c *Coordinator) func(func(Event) error) error {
	return func(record func(Event) error) error {
		for _, e := range c.History() {
			if err := record(e); err != nil {
				return err
			}
		}
		return nil
	}
}

// The town's changes are recorded as events: flour used up, a sprig wilting,
// requests made and dropped.
func TestChangesAreRecorded(t *testing.T) {
	t.Parallel()
	c := changingTown(t)
	waitMinutes(t, c, 1, "start")
	c.town.Entities["town/mint/sprig-1"] = SpatialEntity{Kind: Item, Name: "mint sprig", Portable: true, PickedTick: c.clock.Tick(),
		Placement: Placement{HolderID: "town/player"}}
	waitMinutes(t, c, 3*minutesPerDay+12*60, "days")
	counts := map[string]int{}
	for _, e := range c.History() {
		if e.Engine == "town" {
			counts[e.Kind]++
		}
	}
	// A batch each morning, but none on the baker's day off (days_off.go).
	bakes := 0
	for day := int64(1); day <= 4; day++ {
		if !c.town.offWork(c.town.firstMaker(), day) {
			bakes++
		}
	}
	if counts["work_completed"] != bakes || counts["item_used_up"] != 1 || counts["item_wilted"] != 1 || counts["request_made"] == 0 {
		t.Fatal(counts)
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore")
	}
}

// Today's workplace has no day's line and records no town changes, and a pack
// can change the lines.
func TestDayLinesFromPacksAreChecked(t *testing.T) {
	t.Parallel()
	pack := Pack{Ref: PackRef{"verses", 1}, Epigraphs: &ListEdit[Epigraph]{Mode: ListReplace, Entries: []Epigraph{{"kind-heart", "A kind heart is worth more than a full larder.", "A town saying"}}}}
	lists, err := ComposeContent([]Pack{pack})
	if err != nil {
		t.Fatal(err)
	}
	if len(lists.Epigraphs) != 1 { // Kept, for a possible Shakespearean voice; never shown.
		t.Fatal(lists.Epigraphs)
	}
	for _, bad := range []Epigraph{{"empty", "", "Nobody"}, {"braces", "Hello {player}.", "Nobody"}, {"no-source", "Words.", ""}} {
		if _, err := ComposeContent([]Pack{{Ref: PackRef{"bad", 1}, Epigraphs: &ListEdit[Epigraph]{Entries: []Epigraph{bad}}}}); err == nil {
			t.Fatal(bad, "was accepted")
		}
	}
}
