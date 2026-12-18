// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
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
