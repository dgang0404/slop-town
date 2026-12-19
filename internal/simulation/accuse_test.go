// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// accuse has the player, beside them, accuse someone.
func accuse(c *Coordinator, request, id, place, weapon string) Result {
	moveTo(c.town, "town/player", Placement{Cell: c.town.Entities[id].Placement.Cell})
	return c.Submit("town/player", spatialProposal(c, request, ActionAccuse, ActionArgs{Target: id, Place: place, Weapon: weapon}))
}

// chronicleText is the whole chronicle, one line after another.
func chronicleText(t *testing.T, c *Coordinator) string {
	t.Helper()
	days, err := c.town.Chronicle(historyVisit(c))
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
		if c, found := untilFound(t, seed); found && c.town.Entities[c.town.Mystery.Culprit].aware() {
			return c
		}
	}
	t.Fatal("no crime was found in 12 towns")
	return nil
}

// Right on all three, the mystery is solved: the mod's line tells it, the
// chronicle records it, and nobody can accuse anyone after.
func TestAccusingRightly(t *testing.T) {
	t.Parallel()
	c := solvedTown(t)
	m := *c.town.Mystery
	weapon := c.town.Entities[m.Weapon].Name
	r := accuse(c, "accuse", m.Culprit, m.Place, "the "+strings.ToUpper(weapon))
	b := c.town
	solved := b.narration("solved", map[string]string{"{culprit}": b.Entities[m.Culprit].Name, "{victim}": b.Entities[m.Victim].Name,
		"{place}": b.crimePlace(), "{weapon}": weapon, "{motive}": b.motiveText()})
	if r.Status != "accepted" || solved == "" || !strings.Contains(r.Message, solved) || b.Mystery.Solved != "town/player" || len(b.Mystery.Wrong) != 0 {
		t.Fatal(r, solved, b.Mystery)
	}
	if !strings.Contains(chronicleText(t, c), "accuses "+b.Entities[m.Culprit].Name) || !strings.Contains(chronicleText(t, c), "It's the truth.") {
		t.Fatal("the chronicle doesn't tell it")
	}
	if r := accuse(c, "again", m.Culprit, m.Place, weapon); r.Status == "accepted" || !strings.Contains(r.Message, "It's over now.") {
		t.Fatal("accused again", r)
	}
	if !restores(t, c.town, c) {
		t.Fatal(c.town.Validate())
	}
}

// Wrong, the accused trusts the accuser less; on hard, the second wrong guess
// lets the culprit get away. Right person in the wrong place is still wrong.
func TestAccusingWrongly(t *testing.T) {
	t.Parallel()
	c := solvedTown(t)
	m := *c.town.Mystery
	weapon := c.town.Entities[m.Weapon].Name
	wrongPlace := PlaceHome
	if m.Place == PlaceHome {
		wrongPlace = PlaceStreet
	}
	before := c.town.Entities[m.Culprit].Trust["town/player"]
	r := accuse(c, "wrong-place", m.Culprit, wrongPlace, weapon)
	wrong := c.town.narration("wrong", map[string]string{"{accused}": capitalize(c.town.theName(m.Culprit))})
	if r.Status != "accepted" || wrong == "" || !strings.Contains(r.Message, wrong) || strings.Contains(r.Message, "got away") ||
		c.town.Mystery.Wrong["town/player"] != 1 || c.town.Entities[m.Culprit].Trust["town/player"] != before-c.town.numberOf(m.Culprit, wrongCost) {
		t.Fatal(r, c.town.Mystery, c.town.Entities[m.Culprit].Trust)
	}
	var innocent string
	for n := 1; n <= c.town.townsfolkCount(); n++ {
		if id := c.town.TownsfolkID(n); id != m.Victim && id != m.Culprit && c.town.Entities[id].aware() {
			innocent = id
			break
		}
	}
	r = accuse(c, "wrong-person", innocent, m.Place, weapon)
	escaped := c.town.narration("escaped", map[string]string{"{culprit}": c.town.Entities[m.Culprit].Name, "{motive}": c.town.motiveText()})
	if r.Status != "accepted" || escaped == "" || !strings.Contains(r.Message, escaped) || !c.town.Mystery.Escaped {
		t.Fatal("the culprit didn't get away on hard's second wrong guess", r, c.town.Mystery)
	}
	if r := accuse(c, "after", m.Culprit, m.Place, weapon); r.Status == "accepted" {
		t.Fatal("accused after it was over", r)
	}
	if !strings.Contains(chronicleText(t, c), "gets away.") {
		t.Fatal("the chronicle doesn't tell the escape")
	}
	if !restores(t, c.town, c) {
		t.Fatal(c.town.Validate())
	}
}

// Nobody can accuse before the body is found, from across the street, or
// with something that isn't in town.
func TestAccusingNeedsACause(t *testing.T) {
	t.Parallel()
	early := mysteryTown(t, 0)
	m := *early.town.Mystery
	weapon := early.town.Entities[m.Weapon].Name
	if r := accuse(early, "early", m.Culprit, m.Place, weapon); r.Status == "accepted" {
		t.Fatal("accused before anything happened", r)
	}
	c := solvedTown(t)
	m = *c.town.Mystery
	if r := accuse(c, "spoon", m.Culprit, m.Place, "wooden spoon"); r.Status == "accepted" {
		t.Fatal("accused with a spoon", r)
	}
	if r := accuse(c, "nowhere", m.Culprit, "garden", weapon); r.Status == "accepted" {
		t.Fatal("accused somewhere unknown", r)
	}
	moveTo(c.town, "town/player", Placement{Cell: c.town.streetEnd()})
	if c.town.Entities[m.Culprit].Placement.Cell.FloorID == c.town.FloorID && manhattanDistance(c.town.Entities[m.Culprit].Placement.Cell, c.town.streetEnd()) <= 1 {
		return
	}
	r := c.Submit("town/player", spatialProposal(c, "far", ActionAccuse, ActionArgs{Target: m.Culprit, Place: m.Place, Weapon: weapon}))
	if r.Status == "accepted" || c.town.Mystery.Solved != "" {
		t.Fatal("accused from afar", r)
	}
}

// The difficulty sets the wrong guesses; tampering is rejected.
func TestAccusationRules(t *testing.T) {
	t.Parallel()
	for level, want := range map[string]int{Easy: 0, Medium: 3, "": 3, Hard: 2, "kinda-hard": 2, SuperHard: 1, SuperDuperDuperDuperHard: 1} {
		if got := WrongGuesses(level); got != want {
			t.Fatal(level, got, want)
		}
	}
	for name, breakIt := range map[string]func(*Town){
		"solved and escaped": func(b *Town) { b.Mystery.Solved, b.Mystery.Escaped = "town/player", true },
		"too many wrong":     func(b *Town) { b.Mystery.Wrong = map[string]int{"town/player": 3} },
		"escaped too soon":   func(b *Town) { b.Mystery.Wrong, b.Mystery.Escaped = map[string]int{"town/player": 1}, true },
		"a spoon solved it":  func(b *Town) { b.Mystery.Solved = "town/workplace-1/tool" },
	} {
		c := solvedTown(t)
		breakIt(c.town)
		if c.town.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
	early := mysteryTown(t, 0)
	early.town.Mystery.Solved = "town/player"
	if early.town.Validate() == nil {
		t.Fatal("solved before it was found")
	}
}
