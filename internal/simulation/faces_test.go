// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"reflect"
	"strings"
	"testing"
)

func TestFacesDifferByPersonAndStartingNature(t *testing.T) {
	seen := map[string]map[string]bool{flushed: {}, setJaw: {}, smiling: {}}
	careful, other, carefulHidden, otherHidden := 0, 0, 0, 0
	for seed := range int64(100) {
		b := &Bakery{WorldID: "bakery", Seed: seed, ContentVersion: facesVersion}
		for _, id := range []string{player, "bakery/guest", "bakery/clerk"} {
			for _, feeling := range []string{flushed, setJaw, smiling} {
				kind := b.expressionKindFor(id, feeling)
				seen[feeling][kind] = true
				if kind != b.expressionKindFor(id, feeling) {
					t.Fatal("looking again rerolled a face")
				}
			}
			if b.startingTrait(id, "careful") >= focusedLevel {
				careful++
				if b.expressionKindFor(id, setJaw) == "" {
					carefulHidden++
				}
			} else {
				other++
				if b.expressionKindFor(id, setJaw) == "" {
					otherHidden++
				}
			}
		}
	}
	for feeling, kinds := range seen {
		if len(kinds) != 4 || !kinds[""] {
			t.Fatal("not three visible ways and a hidden way", feeling, kinds)
		}
	}
	if careful == 0 || other == 0 || carefulHidden*other <= otherHidden*careful {
		t.Fatal("careful people don't hide irritation more often", carefulHidden, careful, otherHidden, other)
	}
}

func TestPersonalFacesAreSeenOrStayHidden(t *testing.T) {
	const guest = "bakery/guest"
	for _, feeling := range []string{flushed, setJaw, smiling} {
		for _, hidden := range []bool{false, true} {
			var c *Coordinator
			var kind string
			for seed := int64(0); seed < 100; seed++ {
				c = townWith(t, seed, TownVillage, 0, 0, nil)
				kind = c.bakery.expressionKindFor(guest, feeling)
				if (kind == "") == hidden && kind != feeling {
					break
				}
				c = nil
			}
			if c == nil {
				t.Fatal("no test subject", feeling, hidden)
			}
			b := c.bakery
			baker := b.firstWorker("baker")
			moveTo(b, guest, b.Entities[player].Placement)
			inside := b.Entities["bakery/door"].Placement.Cell
			inside.X++
			moveTo(b, baker, Placement{Cell: inside})
			if !mustObserve(t, b, player).hasTarget(guest) || mustObserve(t, b, baker).hasTarget(guest) {
				t.Fatal("invalid sight lines")
			}
			before := b.faces()
			withTraits(b, guest, func(e *SpatialEntity) {
				e.Embarrassed, e.Irritated, e.Pleased, e.Occupied = 0, 0, 0, false
				switch feeling {
				case flushed:
					e.Embarrassed, e.EmbarrassedFade = 1, 30
				case setJaw:
					e.Irritated, e.IrritatedFade = 1, 30
				case smiling:
					e.Pleased, e.PleasedFade = 1, b.pleasedStepFor(guest)
				}
			})
			// Only this subject changes; a witness out of sight misses it.
			before[guest] = face{}
			causes := []Event{{Sequence: 1}, {Scope: c.scope, Sequence: 2, ActorID: player}}
			events := b.noticeExpressions(before, causes)
			seen := expressionsSeen(b, player)
			if hidden {
				if len(seen) != 0 || len(events) != len(causes) || b.sceneExpression(guest, b.Entities[guest]) != "" {
					t.Fatal("a hidden feeling leaked", feeling, seen)
				}
			} else {
				if len(seen) != 1 || seen[0].Expression != kind || b.sceneExpression(guest, b.Entities[guest]) == "" {
					t.Fatal("the gesture wasn't seen", feeling, kind, seen)
				}
				words := b.sightingWords(seen[0], player, false)
				if !strings.Contains(words, expressionPhrase(kind)) {
					t.Fatal(words)
				}
			}
			if len(expressionsSeen(b, baker)) != 0 {
				t.Fatal("an unseen face was remembered")
			}
			withTraits(b, player, func(e *SpatialEntity) { e.Warm, e.Charm = 8, 9 })
			if hidden && (b.canConsole(player, guest) || b.canApologize(mustObserve(t, b, player), guest)) {
				t.Fatal("a conversation offered hidden knowledge")
			}
			// Coming into view later can show a face, but creates no past sighting.
			moveTo(b, baker, b.Entities[player].Placement)
			mustObserve(t, b, baker)
			if len(expressionsSeen(b, baker)) != 0 {
				t.Fatal("a missed change was recovered")
			}
		}
	}
}

func TestFaceWaysSurviveDriftAndRestore(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, 0, nil)
	b := c.bakery
	for _, id := range []string{player, "bakery/guest"} {
		before := b.FaceWaysOf(id)
		withTraits(b, id, func(e *SpatialEntity) { e.Warm, e.Nerves, e.Careful = 10, 10, 10 })
		if !reflect.DeepEqual(before, b.FaceWaysOf(id)) {
			t.Fatal("a face changed with personality")
		}
		data, err := b.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		restored, err := RestoreBakery(data, b.WorldID, c.clock)
		if err != nil || !reflect.DeepEqual(before, restored.FaceWaysOf(id)) {
			t.Fatal("a face changed on restore", err)
		}
	}
	b.ContentVersion = facesVersion - 1
	if b.FaceWaysOf(player) != nil {
		t.Fatal("new styles in an old town")
	}
	e := b.Entities["bakery/guest"]
	e.Pleased = 1
	if b.sceneExpression("bakery/guest", e) != "The guest is smiling." {
		t.Fatal("old expressions changed")
	}
	b.Notebooks = map[string][]NotebookEntry{player: {{Tick: 1, SourceSequence: 1, Subject: "bakery/guest", Action: SightExpression, Expression: "bright_eyes"}}}
	if b.validateNotebooks(1) == nil {
		t.Fatal("an old town accepted a new expression")
	}
}

func TestPersonalExpressionReportsHaveCompleteWords(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, 0, nil).bakery
	for _, forms := range personalExpressions {
		for _, form := range forms {
			if !validExpression(form.kind) {
				t.Fatal(form.kind)
			}
			fact := NotebookEntry{Subject: player, Action: SightExpression, Expression: form.kind}
			words := b.sightingWords(fact, player, false)
			if strings.Contains(words, "your's") || strings.Contains(words, "their lips") || !strings.HasSuffix(words, ".") {
				t.Fatal("a broken report", words)
			}
		}
	}
}

// Another visible feeling must not give away concealed irritation.
func TestApologyDoesNotRevealIrritationBehindAnotherFace(t *testing.T) {
	const guest = "bakery/guest"
	for seed := int64(0); seed < 100; seed++ {
		c := townWith(t, seed, TownVillage, 0, 0, nil)
		b := c.bakery
		if b.expressionKindFor(guest, setJaw) != "" || b.expressionKindFor(guest, flushed) == "" {
			continue
		}
		moveTo(b, guest, b.Entities[player].Placement)
		withTraits(b, player, func(e *SpatialEntity) { e.Charm, e.Warm = 9, 9 })
		withTraits(b, guest, func(e *SpatialEntity) { e.Irritated, e.Embarrassed = 1, 1 })
		if b.sceneExpression(guest, b.Entities[guest]) == "" {
			t.Fatal("no visible embarrassment")
		}
		if b.canApologize(mustObserve(t, b, player), guest) {
			t.Fatal("a menu revealed hidden irritation")
		}
		if !b.canConsole(player, guest) {
			t.Fatal("visible embarrassment couldn't be consoled")
		}
		return
	}
	t.Fatal("no suitable test subject")
}

func TestPersonalFacesAreForOtherObservers(t *testing.T) {
	for seed := int64(0); seed < 100; seed++ {
		c := townWith(t, seed, TownVillage, 0, 0, nil)
		b := c.bakery
		if b.expressionKindFor(player, smiling) == "" {
			continue
		}
		withTraits(b, player, func(e *SpatialEntity) { e.Pleased, e.PleasedFade = 1, b.pleasedStepFor(player) })
		moveTo(b, "bakery/guest", b.Entities[player].Placement)
		own, err := c.Scene(player)
		if err != nil || own.Details[player].Expression != "" {
			t.Fatal("the player saw their own face", err)
		}
		other, err := c.Scene("bakery/guest")
		if err != nil || other.Details[player].Expression == "" {
			t.Fatal("the resident couldn't see the player's face", err)
		}
		return
	}
	t.Fatal("no visible player expression")
}
