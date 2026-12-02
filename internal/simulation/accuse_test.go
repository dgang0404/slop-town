// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// accuse has the player, beside them, accuse someone.
func accuse(c *Coordinator, request, id, place, weapon string) Result {
	moveTo(c.bakery, "bakery/player", Placement{Cell: c.bakery.Entities[id].Placement.Cell})
	return c.Submit("bakery/player", spatialProposal(c, request, ActionAccuse, ActionArgs{Target: id, Place: place, Weapon: weapon}))
}

// chronicleText is the whole chronicle, one line after another.
func chronicleText(t *testing.T, c *Coordinator) string {
	t.Helper()
	days, err := c.bakery.Chronicle(historyVisit(c))
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, d := range days {
		for _, l := range d.Lines {
			lines = append(lines, l.Text)
		}
	}
	return strings.Join(lines, "\n")
}

// solvedTown is a town where the crime has happened and the body been found.
func solvedTown(t *testing.T) *Coordinator {
	t.Helper()
	for seed := range int64(12) {
		if c, found := untilFound(t, seed); found && c.bakery.Entities[c.bakery.Mystery.Culprit].aware() {
			return c
		}
	}
	t.Fatal("no crime was found in 12 towns")
	return nil
}

// Right on all three, the mystery is solved: the mod's line tells it, the
// chronicle records it, and nobody can accuse anyone after.
func TestAccusingRightly(t *testing.T) {
	c := solvedTown(t)
	m := *c.bakery.Mystery
	weapon := c.bakery.Entities[m.Weapon].Name
	r := accuse(c, "accuse", m.Culprit, m.Place, "the "+strings.ToUpper(weapon))
	b := c.bakery
	victim := b.Entities[m.Victim].Name
	want := fmt.Sprintf("%s did it, in %s, with the %s, to %s, because they owed %s money.", b.Entities[m.Culprit].Name, b.crimePlace(), weapon, victim, victim)
	if r.Status != "accepted" || !strings.Contains(r.Message, want) || b.Mystery.Solved != "bakery/player" || len(b.Mystery.Wrong) != 0 {
		t.Fatal(r, want, b.Mystery)
	}
	if !strings.Contains(chronicleText(t, c), "accuses "+b.Entities[m.Culprit].Name) || !strings.Contains(chronicleText(t, c), "It's the truth.") {
		t.Fatal("the chronicle doesn't tell it")
	}
	if r := accuse(c, "again", m.Culprit, m.Place, weapon); r.Status == "accepted" || !strings.Contains(r.Message, "It's over now.") {
		t.Fatal("accused again", r)
	}
	if !restores(t, c.bakery, c) {
		t.Fatal(c.bakery.Validate())
	}
}

// Wrong, the accused trusts the accuser less; on hard, the second wrong guess
// lets the culprit get away. Right person in the wrong place is still wrong.
func TestAccusingWrongly(t *testing.T) {
	c := solvedTown(t)
	m := *c.bakery.Mystery
	weapon := c.bakery.Entities[m.Weapon].Name
	wrongPlace := PlaceHome
	if m.Place == PlaceHome {
		wrongPlace = PlaceStreet
	}
	before := c.bakery.Entities[m.Culprit].Trust["bakery/player"]
	r := accuse(c, "wrong-place", m.Culprit, wrongPlace, weapon)
	if r.Status != "accepted" || !strings.Contains(r.Message, c.bakery.Entities[m.Culprit].Name+" is hurt.") || strings.Contains(r.Message, "got away") ||
		c.bakery.Mystery.Wrong["bakery/player"] != 1 || c.bakery.Entities[m.Culprit].Trust["bakery/player"] != before-wrongCost {
		t.Fatal(r, c.bakery.Mystery, c.bakery.Entities[m.Culprit].Trust)
	}
	var innocent string
	for n := 1; n <= c.bakery.townsfolkCount(); n++ {
		if id := c.bakery.TownsfolkID(n); id != m.Victim && id != m.Culprit && c.bakery.Entities[id].aware() {
			innocent = id
			break
		}
	}
	r = accuse(c, "wrong-person", innocent, m.Place, weapon)
	if r.Status != "accepted" || !strings.Contains(r.Message, c.bakery.Entities[m.Culprit].Name+" got away. They owed "+c.bakery.Entities[m.Victim].Name+" money.") || !c.bakery.Mystery.Escaped {
		t.Fatal("the culprit didn't get away on hard's second wrong guess", r, c.bakery.Mystery)
	}
	if r := accuse(c, "after", m.Culprit, m.Place, weapon); r.Status == "accepted" {
		t.Fatal("accused after it was over", r)
	}
	if !strings.Contains(chronicleText(t, c), "gets away.") {
		t.Fatal("the chronicle doesn't tell the escape")
	}
	if !restores(t, c.bakery, c) {
		t.Fatal(c.bakery.Validate())
	}
}

// Nobody can accuse before the body is found, from across the street, or
// with something that isn't in town.
func TestAccusingNeedsACause(t *testing.T) {
	early := mysteryTown(t, 0)
	m := *early.bakery.Mystery
	weapon := early.bakery.Entities[m.Weapon].Name
	if r := accuse(early, "early", m.Culprit, m.Place, weapon); r.Status == "accepted" {
		t.Fatal("accused before anything happened", r)
	}
	c := solvedTown(t)
	m = *c.bakery.Mystery
	if r := accuse(c, "spoon", m.Culprit, m.Place, "wooden spoon"); r.Status == "accepted" {
		t.Fatal("accused with a spoon", r)
	}
	if r := accuse(c, "nowhere", m.Culprit, "garden", weapon); r.Status == "accepted" {
		t.Fatal("accused somewhere unknown", r)
	}
	moveTo(c.bakery, "bakery/player", Placement{Cell: c.bakery.streetEnd()})
	if c.bakery.Entities[m.Culprit].Placement.Cell.FloorID == c.bakery.FloorID && manhattanDistance(c.bakery.Entities[m.Culprit].Placement.Cell, c.bakery.streetEnd()) <= 1 {
		return
	}
	r := c.Submit("bakery/player", spatialProposal(c, "far", ActionAccuse, ActionArgs{Target: m.Culprit, Place: m.Place, Weapon: weapon}))
	if r.Status == "accepted" || c.bakery.Mystery.Solved != "" {
		t.Fatal("accused from afar", r)
	}
}

// The difficulty sets the wrong guesses; tampering is rejected.
func TestAccusationRules(t *testing.T) {
	for level, want := range map[string]int{Easy: 0, Medium: 3, "": 3, Hard: 2, "kinda-hard": 2, SuperHard: 1, SuperDuperDuperDuperHard: 1} {
		if got := WrongGuesses(level); got != want {
			t.Fatal(level, got, want)
		}
	}
	for name, breakIt := range map[string]func(*Bakery){
		"solved and escaped": func(b *Bakery) { b.Mystery.Solved, b.Mystery.Escaped = "bakery/player", true },
		"too many wrong":     func(b *Bakery) { b.Mystery.Wrong = map[string]int{"bakery/player": 3} },
		"escaped too soon":   func(b *Bakery) { b.Mystery.Wrong, b.Mystery.Escaped = map[string]int{"bakery/player": 1}, true },
		"a spoon solved it":  func(b *Bakery) { b.Mystery.Solved = "bakery/spoon" },
	} {
		c := solvedTown(t)
		breakIt(c.bakery)
		if c.bakery.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
	early := mysteryTown(t, 0)
	early.bakery.Mystery.Solved = "bakery/player"
	if early.bakery.Validate() == nil {
		t.Fatal("solved before it was found")
	}
}
