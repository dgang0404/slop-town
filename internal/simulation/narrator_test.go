// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"slices"
	"strings"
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

// The chronicle tells each day of a town from its events, opening with the
// day's line. Every sentence stands for a recorded event, and the story holds
// together: nobody leaves a place they didn't go into, or goes home without
// having set off.
func TestTheChronicle(t *testing.T) {
	t.Parallel()
	c := townWith(t, stockedSeed(t), TownVillage, 0, -1, nil)
	waitMinutes(t, c, 2*minutesPerDay, "days")
	b := c.town
	days, err := b.Chronicle(historyVisit(c))
	if err != nil {
		t.Fatal(err)
	}
	// The town's past comes first, told from its history (history.go).
	if len(days) < 3 || days[0].Heading != "Before the story" || len(days[0].Lines) != len(b.History) || days[0].Lines[0].Text != b.Past()[0] {
		t.Fatal(len(days), days[0])
	}
	days = days[1:]
	bySequence := map[uint64]Event{}
	for _, e := range c.History() {
		bySequence[e.Sequence] = e
	}
	kinds := map[string]bool{}
	for d, day := range days {
		if day.Epigraph != "" { // The narration doesn't quote lines (narrator.go, quoteShakespeare).
			t.Fatal(d, day.Epigraph)
		}
		inside := map[string]string{} // Who is in which place, as the chronicle tells it.
		if d == 0 {                   // The workplace's staff start the story at work (workplace_floor.go).
			for _, post := range b.staffPosts() {
				inside[b.Entities[url.PathEscape(b.WorldID)+"/"+post.LocalID()].Name] = "the " + b.workplaceKind() + "."
			}
		}
		out := map[string]bool{}
		for _, line := range day.Lines {
			e, ok := bySequence[line.Sequence]
			if !ok || b.chronicleLine(e) != line.Text {
				t.Fatal("a line without its event:", line)
			}
			kinds[e.Kind] = true
			who, rest, _ := strings.Cut(line.Text, " ")
			if b.isTownsfolk(e.ActorID) {
				who = b.Entities[e.ActorID].Name
				rest = strings.TrimPrefix(line.Text, who+" ")
			}
			switch {
			case strings.HasPrefix(rest, "sets off from "):
				out[who] = true
			case strings.HasPrefix(rest, "goes into the "):
				inside[who] = strings.TrimPrefix(rest, "goes into ")
			case strings.HasPrefix(rest, "leaves the "):
				if place := strings.TrimPrefix(rest, "leaves "); inside[who] != place && d == 0 {
					t.Fatal(who, "left", place, "without going into it:", line)
				}
				delete(inside, who)
			case rest == "goes home." && d == 0 && !out[who] && b.isTownsfolk(e.ActorID) && !b.isStaffMember(e.ActorID): // The staff go home from work.
				t.Fatal(who, "went home without setting off")
			}
		}
	}
	for _, kind := range []string{"actor_went_out", "actor_went_in", "actor_went_home", "work_completed"} {
		if !kinds[kind] {
			t.Fatal("the chronicle never told a", kind, kinds)
		}
	}
	// The day's line would come from the seed and change from day to day, but
	// the narration doesn't quote lines (quoteShakespeare); the pick still does.
	if b.epigraphFor(1) == b.epigraphFor(2) && b.epigraphFor(1) == b.epigraphFor(3) {
		t.Fatal("every day would open the same way")
	}
	if again := townWith(t, stockedSeed(t), TownVillage, 0, -1, nil).town; again.DayOpening(1) != b.DayOpening(1) {
		t.Fatal("the same seed opened the day differently")
	}
	if !restores(t, b, c) {
		t.Fatal("doesn't restore")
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
	var lines []string
	for _, e := range c.History() {
		if e.Engine == "town" {
			counts[e.Kind]++
			lines = append(lines, c.town.chronicleLine(e))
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
	for _, want := range []string{" finishes " + c.town.making().Doing + " " + c.town.making().Thing + ". The work is ", "The last of a " + c.town.Stock.Name + " is used up.", "A mint sprig wilts away.", " would like a "} {
		if !slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, want) }) {
			t.Fatal("no line with", want, lines)
		}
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
	if b := townWith(t, 42, TownVillage, 0, 0, lists).town; b.DayOpening(5) != "" { // A pack's lines aren't shown either, for now.
		t.Fatal(b.DayOpening(5))
	}
	for _, bad := range []Epigraph{{"empty", "", "Nobody"}, {"braces", "Hello {player}.", "Nobody"}, {"no-source", "Words.", ""}} {
		if _, err := ComposeContent([]Pack{{Ref: PackRef{"bad", 1}, Epigraphs: &ListEdit[Epigraph]{Entries: []Epigraph{bad}}}}); err == nil {
			t.Fatal(bad, "was accepted")
		}
	}
	for i, e := range epigraphs {
		if !validEpigraph(e) || !strings.Contains(e.Source, ", Act ") {
			t.Fatal(i, e)
		}
	}
}
