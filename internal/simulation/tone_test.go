// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func TestToneChoicesReachTheListener(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	id, other := b.playerID(), b.TownsfolkID(1)
	moveTo(b, other, b.Entities[id].Placement)
	withTraits(b, other, func(e *SpatialEntity) {
		e.Asleep = false
		e.Seated = false
		e.Careful = maxOutgoing
		e.Warm = maxOutgoing
	})
	view := currentView(t, c, id)
	seen := map[string]bool{}
	for _, choice := range b.dialogueChoices(view, other, true) {
		if choice.Line.Topic != checkInQuestion.Topic || choice.Group == "" {
			continue
		}
		effect, fail := b.speak(view, other, choice.Line)
		x := effect.payload.Dialogue
		if fail != nil || x.Words != choice.Words || x.Delivery != choice.Line.Tone || x.Reception == "" || !strings.Contains(effect.message, x.Gesture) {
			t.Fatal(choice, fail, x)
		}
		reactions := b.reactionsTo(Event{Kind: effect.kind, ActorID: id, Payload: effect.payload})
		if len(reactions) == 0 || reactions[0].who != other {
			t.Fatal(reactions)
		}
		seen[x.Delivery] = true
	}
	if !seen["gently"] || !seen["bluntly"] {
		t.Fatal(seen)
	}
	changed := false
	for b.now = 1; b.now < 100; b.now++ {
		if b.ToneReception(id, other, "gently") != b.ToneReception(id, other, "bluntly") {
			changed = true
			break
		}
	}
	if !changed {
		t.Fatal("delivery made no difference")
	}
	bad := checkInQuestion
	bad.Tone = "bluntly"
	bad.Source = 999
	if _, fail := b.speak(view, other, bad); fail == nil {
		t.Fatal("forged source")
	}
}

// Someone low who is glad to be asked doesn't beam: their welcome is a
// quieter one.
func TestALowWelcomeIsQuiet(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	id, other := b.playerID(), b.TownsfolkID(1)
	moveTo(b, other, b.Entities[id].Placement)
	withTraits(b, other, func(e *SpatialEntity) {
		e.Asleep, e.Seated = false, false
		e.Careful, e.Warm = maxOutgoing, maxOutgoing
		e.Mood = -b.lowLine(*e)
	})
	view := currentView(t, c, id)
	welcomed := false
	for _, choice := range b.dialogueChoices(view, other, true) {
		if choice.Line.Topic != checkInQuestion.Topic || choice.Line.Tone != "gently" {
			continue
		}
		for b.now = 1; b.now < 200 && !welcomed; b.now++ {
			effect, _ := b.speak(view, other, choice.Line)
			x := effect.payload.Dialogue
			if x.Reception != "welcomed" {
				continue
			}
			welcomed = true
			if !slices.Contains([]string{"looks grateful to be asked", "lets out a breath", "nods slowly", "meets your eyes"}, x.Gesture) {
				t.Fatal("a low welcome beams:", x.Gesture)
			}
		}
	}
	if !welcomed {
		t.Fatal("never welcomed")
	}
}

// Fallen out today, a gentle question is never welcomed: no leaning in, no
// grin, after "I won't hear any more".
func TestNoWelcomeTheDayOfARow(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	id, other := b.playerID(), b.TownsfolkID(1)
	withTraits(b, other, func(e *SpatialEntity) {
		e.Careful, e.Warm, e.Mood = maxOutgoing, maxOutgoing, 3
		e.Rows = map[string]int64{id: townDay(b.now)}
	})
	for n := range 200 {
		b.now = int64(n)
		e := b.Entities[other]
		e.Rows = map[string]int64{id: townDay(b.now)}
		b.Entities[other] = e
		if got := b.toneReception(id, other, "gently", 3); got == "welcomed" {
			t.Fatal("welcomed the day of a row, at", n)
		}
	}
}
