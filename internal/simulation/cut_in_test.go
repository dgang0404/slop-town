// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Beside the table on seed 42, the player cuts in each time the table talks.
// A seeded roll weighted by readiness decides each one, and both outcomes come up.
func TestCuttingInOnTheTable(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := feelingsTown(t, 42)
	walkTo(t, c, South, South)
	landed, lost := 0, 0
	for c.clock.Tick() < 900 && (landed == 0 || lost == 0) {
		choices, err := c.TableChoices(player)
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(choices, func(x DialogueChoice) bool { return x.Line.Intent == cutInIntent })
		if i < 0 {
			c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{}))
			continue
		}
		line := choices[i].Line
		speaker := line.To
		if !strings.HasPrefix(choices[i].Words, "Cut in on the "+c.town.Entities[speaker].Name+": “") {
			t.Fatal(choices[i])
		}
		// Predict the roll for the next turn.
		next := *c.town
		next.now = c.clock.Tick() + 1
		members := next.tableMembers(mustObserve(t, &next, player))
		lands := next.cutInLands(player, speaker, append(slices.Clone(members), player))
		before := c.town.Entities[player].Embarrassed
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("cut-", c.clock.Tick()), ActionAskTable, ActionArgs{Speech: line}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		history := c.History()
		var x Exchange
		for _, e := range history {
			if e.ActorID == player && e.Kind == "actors_conversed" && e.Tick == c.clock.Tick() {
				x = e.Payload.Dialogue
			}
		}
		if x.Statement.Intent != cutInIntent || x.CutIn != speaker || x.Lost == lands {
			t.Fatal(x, lands)
		}
		pages, err := c.Journal(player)
		if err != nil {
			t.Fatal(err)
		}
		speech := pages[len(pages)-1].Conversation
		if lands {
			landed++
			if !strings.Contains(r.Message, "The "+c.town.Entities[speaker].Name+" stops to let you speak.") {
				t.Fatal(r.Message)
			}
			// Both people at the table are 6 or more, so being talked over irritates them.
			// Six hours a step, longer for the focused and shorter for the calm.
			if s := c.town.Entities[speaker]; s.Irritated == 0 || s.IrritatedFade != c.town.irritatedStepFor(s) {
				t.Fatal(s.Irritated, s.IrritatedFade)
			}
			if speech.Lost || speech.CutInOn == "" {
				t.Fatal(speech)
			}
		} else {
			lost++
			if !strings.Contains(r.Message, "talks over you, and nobody hears it.") || !strings.HasSuffix(r.Message, "Your face feels warm.") && !strings.HasSuffix(r.Message, "Your face burns.") {
				t.Fatal(r.Message)
			}
			if c.town.Entities[player].Embarrassed != before+1 || !speech.Lost {
				t.Fatal(c.town.Entities[player].Embarrassed, speech)
			}
		}
		if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
			t.Fatal(err)
		}
		if !restores(t, c.town, c) {
			t.Fatal("rejected the save after a cut-in")
		}
	}
	if landed == 0 || lost == 0 {
		t.Fatal(landed, lost)
	}
}

// Cutting in is only on offer just after the table spoke, outside an
// introverted moment, and in version 43 towns.
func TestCuttingInNeedsTalkToCutInto(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := feelingsTown(t, 42)
	walkTo(t, c, South, South)
	b := c.town
	members := b.tableMembers(mustObserve(t, b, player))
	b.now = c.clock.Tick() + 1
	if b.tableSpeaker(player, members) != "" {
		t.Fatal("the table was talking before it spoke")
	}
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	saved := slices.Clone(b.Notebooks[player])
	b.Notebooks[player] = append(b.Notebooks[player], NotebookEntry{Tick: c.clock.Tick(), Action: ActionSpeak, Aside: true, Subject: "town/guest", Target: "town/clerk"})
	if got := intents(b.tableWays(player, members)); got[cutInIntent] != 4 {
		t.Fatal(got)
	}
	// A turn later the moment has passed.
	b.now++
	if got := intents(b.tableWays(player, members)); got[cutInIntent] != 0 {
		t.Fatal(got)
	}
	b.now--
	// An introverted moment doesn't offer it.
	me := b.Entities[player]
	me.Embarrassed, me.EmbarrassedFade = 1, 30
	b.Entities[player] = me
	if got := intents(b.tableWays(player, members)); got[cutInIntent] != 0 {
		t.Fatal(got)
	}
	me.Embarrassed, me.EmbarrassedFade = 0, 0
	b.Entities[player] = me
	b.ContentVersion = tableWaysVersion
	if got := intents(b.tableWays(player, members)); got[cutInIntent] != 0 {
		t.Fatal(got)
	}
	b.ContentVersion = latestTableVersion
	b.now = 0
	if b.Notebooks[player] = saved; len(saved) == 0 {
		delete(b.Notebooks, player)
	}
	// Irritation is checked in saves.
	for _, damage := range []func(*SpatialEntity){
		func(e *SpatialEntity) { e.Irritated, e.IrritatedFade = 1, b.longestStep(*e, b.irritatedStep())+1 },
		func(e *SpatialEntity) { e.Irritated, e.IrritatedFade = 4, 30 },
		func(e *SpatialEntity) { e.Irritated, e.IrritatedFade = 1, 0 },
	} {
		bad := *b
		bad.Entities = map[string]SpatialEntity{}
		for id, x := range b.Entities {
			bad.Entities[id] = x
		}
		x := bad.Entities["town/clerk"]
		damage(&x)
		bad.Entities["town/clerk"] = x
		if restores(t, &bad, c) {
			t.Fatal("restored impossible irritation", x.Irritated, x.IrritatedFade)
		}
	}
	ok := *b
	ok.Entities = map[string]SpatialEntity{}
	for id, x := range b.Entities {
		ok.Entities[id] = x
	}
	x := ok.Entities["town/clerk"]
	x.Embarrassed, x.EmbarrassedFade, x.Pleased, x.PleasedFade = 0, 0, 0, 0
	x.Irritated = 2
	x.IrritatedFade = ok.longestStep(x, ok.irritatedStep())
	ok.Entities["town/clerk"] = x
	if data, err := ok.Snapshot(); err != nil {
		t.Fatal(err)
	} else if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("rejected an irritated clerk: ", err)
	}
	ok.ContentVersion = tableWaysVersion
	if restores(t, &ok, c) {
		t.Fatal("an older town kept irritation")
	}
}

// An irritated speaker is a step harder to cut in on.
func TestIrritationHoldsTheFloor(t *testing.T) {
	t.Parallel()
	const player, clerk = "town/player", "town/clerk"
	c := fullFeelingsTown(t, 42)
	b := c.town
	circle := []string{"town/guest", clerk, player}
	count := func() (n int) {
		for tick := int64(1); tick <= 2000; tick++ {
			b.now = tick
			if b.cutInLands(player, clerk, circle) {
				n++
			}
		}
		return n
	}
	calm := count()
	e := b.Entities[clerk]
	e.Irritated, e.IrritatedFade = 1, 6*60
	b.Entities[clerk] = e
	if cross := count(); cross >= calm {
		t.Fatal(cross, calm)
	}
}
