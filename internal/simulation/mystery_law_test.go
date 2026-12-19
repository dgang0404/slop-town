// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// waitFor has the player wait, a minute at a time, until done says so or
// the minutes run out. It returns every message the waits brought.
func waitFor(t *testing.T, c *Coordinator, tag string, minutes int, done func() bool) string {
	t.Helper()
	var told strings.Builder
	for i := range minutes {
		if done() {
			break
		}
		r := c.Submit("town/player", spatialProposal(c, fmt.Sprint(tag, i), ActionWait, ActionArgs{}))
		told.WriteString(r.Message + "\n")
	}
	return told.String()
}

// Named rightly, the culprit is taken away and held for good. Those who see
// it remember it, and the rest of the town hears of it.
func TestNamedCulpritTaken(t *testing.T) {
	t.Parallel()
	c := solvedTown(t)
	if c.town.station() == nil {
		t.Fatal("a mystery town with no law")
	}
	m := *c.town.Mystery
	if r := accuse(c, "accuse", m.Culprit, m.Place, c.town.Entities[m.Weapon].Name); r.Status != "accepted" {
		t.Fatal(r)
	}
	told := waitFor(t, c, "law-wait-", minutesPerDay, func() bool { return c.town.Mystery.Outcome != "" })
	b := c.town
	culprit := b.Entities[m.Culprit]
	if b.Mystery.Outcome != outcomeTaken || culprit.HeldUntil < heldForGood || culprit.Placement.Cell != b.lockUp() {
		t.Fatal("not taken", b.Mystery.Outcome, culprit.HeldUntil)
	}
	// The player, beside the culprit, sees it, so isn't told it as news.
	if !strings.Contains(told, " away to the "+b.Law.Name+".") || strings.Contains(told, "Word goes round") {
		t.Fatal(told)
	}
	// Anyone who didn't see it hears the news.
	before := *b
	before.Mystery = &Mystery{}
	if news := b.mysteryNews(&before, "town/nobody"); news != "Word goes round: "+culprit.Name+" has been taken away to the "+b.Law.Name+" for "+b.Entities[m.Victim].Name+"'s death." {
		t.Fatal(news)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Never named, a while after the funeral, or a week after the body was
// found if it was never buried, the culprit owns up or gets away, by their
// nature. Each ending is told, and nobody can accuse
// anyone after.
func TestUnnamedCulprit(t *testing.T) {
	t.Parallel()
	for _, owns := range []bool{true, false} {
		c := solvedTown(t)
		b := c.town
		m := *b.Mystery
		e := b.Entities[m.Culprit]
		e.Careful, e.Warm = 1, 1
		if owns {
			e.Careful, e.Warm = 10, 10
		}
		b.Entities[m.Culprit] = e
		found := *b.Mystery
		found.FoundTick = b.now - int64(reckonUnburied.most)*minutesPerDay // Never buried: a week on (funeral.go).
		b.Mystery = &found
		told := waitFor(t, c, "law-decide-", minutesPerDay, func() bool { return c.town.Mystery.OwningUp || c.town.Mystery.Outcome != "" })
		b = c.town
		if b.Mystery.OwningUp != owns || b.Mystery.Escaped == owns {
			t.Fatal("decided wrongly", owns, b.Mystery)
		}
		told += waitFor(t, c, "law-wait-", 4*60, func() bool { return c.town.Mystery.Outcome != "" })
		b = c.town
		if !owns {
			escaped := b.narration("escaped", map[string]string{"{culprit}": b.Entities[m.Culprit].Name, "{motive}": b.motiveText()})
			if b.Mystery.Outcome != outcomeGotAway || b.Entities[m.Culprit].HeldUntil != 0 || !strings.Contains(told, escaped) {
				t.Fatal("didn't get away", b.Mystery, told)
			}
		} else {
			if b.Mystery.Outcome != outcomeOwnedUp || b.Entities[m.Culprit].Placement.Cell != b.lockUp() || len(b.Record) == 0 ||
				!strings.Contains(told, b.Entities[m.Culprit].Name) || !strings.Contains(told, "owned up") && !strings.Contains(told, "owns up") {
				t.Fatalf("didn't own up %+v\n%q", b.Mystery, told[max(0, len(told)-600):])
			}
		}
		if r := accuse(c, "after", m.Culprit, m.Place, b.Entities[m.Weapon].Name); r.Status == "accepted" || !strings.Contains(r.Message, "It's over now.") {
			t.Fatal("accused after the end", r)
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
		if !restores(t, b, c) {
			t.Fatal("doesn't restore")
		}
	}
}
