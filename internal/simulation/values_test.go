// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Everyone but the player holds values from the town's list, children as
// their household does, and the town's culture shows across many towns.
func TestValuesComeFromTheTown(t *testing.T) {
	t.Parallel()
	sums := map[string]int{}
	for seed := range int64(10) {
		c := townWith(t, seed, TownTown, 0, -1, nil)
		b := c.town
		if b.Entities[player].Values != nil {
			t.Fatal(seed, "the player has leanings", b.Entities[player].Values)
		}
		held := 0
		for id, e := range b.Entities {
			if e.Kind != Actor || id == player {
				continue
			}
			if e.Values != nil {
				held++
			}
			for v, level := range e.Values {
				sums[v] += level
			}
			if b.isChild(id) {
				for _, sib := range b.homeOf(id).household() {
					if sib != id && b.isChild(sib) && !sameValues(e.Values, b.Entities[sib].Values) {
						t.Fatal(seed, "two children of one household differ", e.Values, b.Entities[sib].Values)
					}
				}
			}
		}
		if held == 0 {
			t.Fatal(seed, "nobody holds any values")
		}
		if seed == 0 && !restores(t, b, c) {
			t.Fatal(b.Validate())
		}
	}
	if sums["hard-work"] <= sums["honesty"] || sums["neighbourliness"] <= sums["tradition"] {
		t.Fatal("the town's culture doesn't show", sums)
	}
}

func sameValues(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// A pack sets a town's culture by changing a value's lean.
func TestAPackSetsTheCulture(t *testing.T) {
	t.Parallel()
	lists, err := ComposeContent([]Pack{{Ref: PackRef{"honest-town", 1}, Values: &ListEdit[Value]{Mode: ListChange, Entries: []Value{{"honesty", "honesty", 3}}}}})
	if err != nil {
		t.Fatal(err)
	}
	b := townWith(t, 3, TownTown, 0, -1, lists).town
	honest, adults := 0, 0
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); !b.isChild(id) {
			adults++
			if b.Entities[id].Values[valueHonesty] > 0 {
				honest++
			}
		}
	}
	if honest*10 < adults*7 {
		t.Fatal("only", honest, "of", adults, "grown-ups lean honest in an honest town")
	}
	for name, bad := range map[string]Value{"lean too far": {"x", "x", 4}, "braces": {"y", "{y}", 0}, "no name": {"z", "", 0}} {
		if _, err := ComposeContent([]Pack{{Ref: PackRef{"bad", 1}, Values: &ListEdit[Value]{Entries: []Value{bad}}}}); err == nil {
			t.Fatal(name, "was accepted")
		}
	}
}

// Honesty makes a lie cost more; family warms faster to family; privacy tells
// only people one knows.
func TestValuesGuideWhatPeopleDo(t *testing.T) {
	t.Parallel()
	c := townWith(t, 1, TownTown, 0, -1, nil)
	b := c.town
	someone := b.TownsfolkID(1)

	withTraits(b, someone, func(e *SpatialEntity) { e.Values = map[string]int{valueHonesty: 2} })
	if b.lieCost(someone, "") != lieCost+1 || b.lieCost(guest, "") != lieCost {
		t.Fatal("honesty didn't make the lie cost more", b.lieCost(someone, ""))
	}

	var a, p string
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); b.Entities[id].Partner != "" && b.Entities[id].Affection[b.Entities[id].Partner] < maxAffection-1 {
			a, p = id, b.Entities[id].Partner
			break
		}
	}
	if a == "" {
		t.Fatal("no couple with room to warm")
	}
	natures(b, a, 5, 5, 5, 5)
	natures(b, p, 5, 5, 5, 5)
	withTraits(b, a, func(e *SpatialEntity) {
		e.Values = nil
		e.Affection = map[string]int{p: 2} // Room to warm, whatever the seed's couple feels.
		e.AffectionFade = b.renewed(nil, e.Affection, p, b.affectionStep())
	})
	before := b.Entities[a].Affection[p]
	b.warmTo(a, p)
	plain := b.Entities[a].Affection[p] - before
	withTraits(b, a, func(e *SpatialEntity) { e.Values = map[string]int{valueFamily: 3} })
	before = b.Entities[a].Affection[p]
	b.warmTo(a, p)
	if got := b.Entities[a].Affection[p] - before; got != plain+1 {
		t.Fatal("valuing family warmed", got, "steps, not", plain+1)
	}

	w := b.TownsfolkID(2)
	withTraits(b, w, func(e *SpatialEntity) { e.Values = map[string]int{valuePrivacy: 3} })
	if !b.keepsToThemselves(w, player) || b.keepsToThemselves(w, someone) {
		t.Fatal("privacy: a stranger was told, or a neighbour wasn't")
	}
	news := SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}
	moveTo(b, player, Placement{Cell: b.Entities[w].Placement.Cell})
	view, _ := b.Observe(c.scope, w)
	if x := b.answer(player, view, DialogueChoice{Line: news, Words: "What have you seen around here?"}); x.Reply != b.privateReply() {
		t.Fatal("told a stranger:", x.Reply)
	}
	withTraits(b, w, func(e *SpatialEntity) { e.KnownBefore = []string{player} })
	if x := b.answer(player, view, DialogueChoice{Line: news, Words: "What have you seen around here?"}); x.Reply == b.privateReply() {
		t.Fatal("didn't tell someone they know")
	}
	withTraits(b, w, func(e *SpatialEntity) { e.Trust = map[string]int{player: -trustedLevel} })
	if !b.keepsToThemselves(w, player) {
		t.Fatal("told someone they distrust")
	}
	withTraits(b, w, func(e *SpatialEntity) { e.KnownBefore, e.Trust = nil, map[string]int{player: trustedLevel} })
	if b.keepsToThemselves(w, player) {
		t.Fatal("kept it from someone they trust")
	}
}

// Broken values are rejected.
func TestBrokenValuesAreRejected(t *testing.T) {
	t.Parallel()
	for name, values := range map[string]map[string]int{
		"unknown value": {"bravery": 2},
		"zero":          {valueHonesty: 0},
		"too far":       {valueHonesty: 4},
		"empty":         {},
	} {
		b := townWith(t, 1, TownTown, 0, -1, nil).town
		withTraits(b, b.TownsfolkID(1), func(e *SpatialEntity) { e.Values = values })
		if err := b.Validate(); err == nil || !strings.Contains(err.Error(), "value") {
			t.Fatal(name, "was accepted", err)
		}
	}
}
