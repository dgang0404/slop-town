// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// awayFromIt sends the player home, out of the way.
func awayFromIt(c *Coordinator) {
	if h := c.bakery.homeOf("bakery/player"); h != nil {
		moveTo(c.bakery, "bakery/player", Placement{Cell: h.Entry})
	}
}

// Played by the rules: on the evening the seed chose, the culprit fetches the
// weapon, finds the victim unseen and strikes; the harm is on the body, the
// trace on the weapon, the weapon back at the culprit's home; and the next
// morning the body is found and the town hears the mod's line.
func TestTheCrime(t *testing.T) {
	happened := 0
	for seed := range int64(12) {
		c := mysteryTown(t, seed)
		awayFromIt(c)
		m := *c.bakery.Mystery
		var news string
		for minute := range 3 * minutesPerDay {
			r := c.Submit("bakery/player", spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{}))
			if r.Status != "accepted" {
				t.Fatal(seed, minute, r)
			}
			if strings.Contains(r.Message, "has been found") {
				news = r.Message
			}
			if minute%120 == 0 && !restores(t, c.bakery, c) {
				t.Fatal(seed, "doesn't restore at minute", minute, c.bakery.Validate())
			}
			if c.bakery.Mystery.Found {
				break
			}
		}
		b := c.bakery
		if !b.Mystery.Done {
			continue
		}
		happened++
		victim, weapon := b.Entities[m.Victim], b.Entities[m.Weapon]
		kind, _ := b.weaponKind(weapon)
		pos, _ := b.PositionOf(m.Weapon)
		if !victim.Dead || victim.CloseDetail != kind.Harm || weapon.CloseDetail != kind.Trace || !b.Mystery.Found ||
			b.homeAt(pos) != b.homeOf(m.Culprit) || b.ClockMinute(b.Mystery.CrimeTick) < crimeEarliest {
			t.Fatal(seed, victim, weapon, pos, b.Mystery)
		}
		want := "{victim} has been found in {place}."
		want = strings.ReplaceAll(strings.ReplaceAll(want, "{victim}", victim.Name), "{place}", b.crimePlace())
		if !strings.Contains(news, want) {
			t.Fatal(seed, "the town didn't hear the news:", news, want)
		}
		days, _ := b.Chronicle(historyVisit(c))
		var told []string
		for _, d := range days {
			for _, l := range d.Lines {
				told = append(told, l.Text)
			}
		}
		if !strings.Contains(strings.Join(told, "\n"), " strikes "+victim.Name+" with the "+weapon.Name+".") || !strings.Contains(strings.Join(told, "\n"), want) {
			t.Fatal(seed, "the chronicle doesn't tell it")
		}
	}
	if happened < 10 {
		t.Fatal("the crime happened in only", happened, "of 12 towns")
	}
}

// Nobody close by may see it: with the player beside the victim all evening,
// the culprit tries again the next evening.
func TestNotWhileWatched(t *testing.T) {
	for seed := range int64(12) {
		c := mysteryTown(t, seed)
		m := *c.bakery.Mystery
		if m.Place != PlaceStreet {
			continue
		}
		for c.clock.Tick() < m.Evening {
			c.Submit("bakery/player", spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{}))
		}
		for minute := 0; c.bakery.ClockMinute(c.clock.Tick()) < crimeGivesUp; minute++ {
			moveTo(c.bakery, "bakery/player", Placement{Cell: c.bakery.Entities[m.Victim].Placement.Cell})
			c.Submit("bakery/player", spatialProposal(c, fmt.Sprint("watch-", minute), ActionWait, ActionArgs{}))
			if c.bakery.Mystery.Done {
				t.Fatal(seed, "it happened in front of the player")
			}
		}
		for minute := range 120 {
			c.Submit("bakery/player", spatialProposal(c, fmt.Sprint("night-", minute), ActionWait, ActionArgs{}))
		}
		if c.bakery.Mystery.Evening != m.Evening+minutesPerDay || c.bakery.Entities[m.Weapon].Placement.HolderID == m.Culprit {
			t.Fatal(seed, "the culprit didn't put it off a day", c.bakery.Mystery)
		}
		return
	}
	t.Fatal("no street mystery in 12 seeds")
}

// A tampered crime is rejected.
func TestBrokenCrimeIsRejected(t *testing.T) {
	for name, breakIt := range map[string]func(*Bakery){
		"dead, not done": func(b *Bakery) { withTraits(b, b.Mystery.Victim, func(e *SpatialEntity) { e.Dead = true }) },
		"done, not dead": func(b *Bakery) { b.Mystery.Done, b.Mystery.CrimeTick = true, b.Mystery.Evening },
		"found too soon": func(b *Bakery) { b.Mystery.Found = true },
		"afternoon":      func(b *Bakery) { b.Mystery.Evening = 15*60 - dayStartMinute },
	} {
		b := mysteryTown(t, 42).bakery
		breakIt(b)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
}
