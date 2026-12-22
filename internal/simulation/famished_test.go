package simulation

import (
	"cmp"
	"fmt"
	"strings"
	"testing"
)

// Going days without food: from the third waking without a meal, every
// action brings a hunger line, never the same twice running; talk narrows
// to asking for food; whoever is asked hands over what they carry; eating puts it all right. A famished townsperson eats
// what they carry, or goes and asks.
func TestGoingDaysWithoutFood(t *testing.T) {
	t.Parallel()
	c := townWith(t, 4, TownVillage, 0, -1, nil)
	b := c.town
	p := b.Entities[player]
	p.WokeAt, p.AteBy = 100, 50
	for range famishedFrom {
		countUnfed(&p)
	}
	b.Entities[player] = p
	if !b.famished(player) {
		t.Fatal("not famished after", famishedFrom, "days")
	}
	last := ""
	for i := range 4 {
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", i), ActionWait, ActionArgs{}))
		lines := strings.Split(r.Message, "\n")
		line := lines[len(lines)-1]
		if r.Status != "accepted" || !isHungerLine(c.town, line) || line == last {
			t.Fatal(i, "no fresh hunger line:", r.Message)
		}
		last = line
	}

	// Someone near, carrying food, is asked.
	b = c.town
	var friend string
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); !b.Entities[id].Dead && !b.prickly(id) {
			friend = id
			break
		}
	}
	f := b.Entities[friend]
	f.Placement, f.Asleep = b.Entities[player].Placement, false
	f.Placement.Cell.X++
	if !b.isFloorCell(f.Placement.Cell) {
		f.Placement.Cell.X -= 2
	}
	b.Entities[friend] = f
	b.newEgg("town/test-egg", layers[0], friend)
	choices, err := c.DialogueChoices(player, friend)
	if err != nil || len(choices) != 1 || choices[0].Line.Intent != askFoodIntent {
		t.Fatal("talk didn't narrow to asking for food:", choices, err)
	}
	r := c.Submit(player, spatialProposal(c, "ask", ActionSpeak, ActionArgs{Target: friend, Speech: choices[0].Line}))
	if r.Status != "accepted" || c.town.Entities["town/test-egg"].Placement.HolderID != player {
		t.Fatal("not fed:", r.Message, c.town.Entities["town/test-egg"].Placement)
	}
	if r := c.Submit(player, spatialProposal(c, "eat", ActionEat, ActionArgs{Target: "town/test-egg"})); r.Status != "accepted" || c.town.famished(player) {
		t.Fatal("eating didn't put it right:", r.Message)
	}

	// A famished townsperson eats what they carry.
	b = c.town
	f = b.Entities[friend]
	f.DaysUnfed = famishedFrom
	b.Entities[friend] = f
	b.newEgg("town/test-egg-2", layers[0], friend)
	if effect := b.famishedTurn(c.scope, friend, c.clock.Tick()); effect.kind != "item_eaten" {
		t.Fatal("a famished townsperson with food didn't eat it:", effect.kind)
	}
}

// isHungerLine reports whether line is one of the hunger lines, with
// whichever words its slots drew.
func isHungerLine(b *Town, line string) bool {
	for id, l := range famishedFallbacks {
		if b.slotMatcher(cmp.Or(b.Phrases[id], l)).MatchString(line) {
			return true
		}
	}
	return false
}
