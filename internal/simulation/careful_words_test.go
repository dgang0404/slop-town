// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A way of asking can be said with other words from its slots, and what is
// said is the line with those words; a word from nowhere is refused.
func TestChoosingYourWordsCarefully(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	id, other := b.playerID(), b.TownsfolkID(1)
	moveTo(b, other, b.Entities[id].Placement)
	withTraits(b, other, func(e *SpatialEntity) { e.Asleep, e.Seated = false, false })
	view := currentView(t, c, id)
	shaped := 0
	for _, choice := range b.dialogueChoices(view, other, true) {
		if choice.Line.Tone == "" {
			continue
		}
		line := choice.Line
		line.Words = choice.Words
		careful, ok := b.Careful(id, other, line)
		if !ok {
			continue
		}
		if careful.Line.Words != choice.Words || len(careful.Slots) == 0 {
			t.Fatal(choice, careful)
		}
		next := careful.Slots[0].On
		if next.Words == choice.Words || strings.ContainsAny(next.Words, "{}") {
			t.Fatal("no flip", next)
		}
		again, ok := b.Careful(id, other, next)
		if !ok || again.Line != next || again.Slots[0].Back.Words != choice.Words && careful.Slots[0].Of > 1 {
			t.Fatal(next, again)
		}
		effect, fail := b.speak(view, other, next)
		if fail != nil || effect.payload.Dialogue.Words != next.Words {
			t.Fatal(fail, effect.payload.Dialogue)
		}
		bad := next
		bad.Words = strings.Replace(next.Words, careful.Slots[0].On.Words, "", 1) + " bananas"
		if _, fail := b.speak(view, other, bad); fail == nil {
			t.Fatal("took", bad.Words)
		}
		shaped++
	}
	if shaped < 2 {
		t.Fatal("few lines to shape", shaped)
	}
}

// Words that suit the listener are taken well more often, and a careful
// speaker who knows them picks such words.
func TestTheRightWordsLandBetter(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	id, other := b.playerID(), b.TownsfolkID(1)
	withTraits(b, other, func(e *SpatialEntity) {
		e.Warm, e.Careful, e.Outgoing, e.Nerves = maxOutgoing, traitMiddle, traitMiddle, maxOutgoing
	})
	if b.wordFit(other, []string{"really", "be of use"}) <= 0 || b.wordFit(other, []string{"Out with it", "sick of us all"}) >= 0 {
		t.Fatal(b.wordFit(other, []string{"really"}), b.wordFit(other, []string{"Out with it"}))
	}
	well, ill := 0, 0
	for b.now = 1; b.now < 600; b.now++ {
		if b.toneReception(id, other, "bluntly", maxWordFit) == "welcomed" {
			well++
		}
		if b.toneReception(id, other, "bluntly", -maxWordFit) == "welcomed" {
			ill++
		}
	}
	if well <= ill {
		t.Fatal(well, ill)
	}
	speaker := ""
	for _, r := range b.Residents() {
		if r != other && !b.isChild(r) && b.knowsForTalk(r, other) {
			speaker = r
			break
		}
	}
	if speaker == "" {
		t.Fatal("nobody knows", other)
	}
	withTraits(b, speaker, func(e *SpatialEntity) { e.Careful = maxOutgoing })
	choice := b.toneChoice(speaker, other, checkInQuestion, "gently")
	picked := b.carefulWords(speaker, other, choice)
	line := choice.Line
	if b.wordFit(other, b.chosenWords(speaker, other, line, picked)) < b.wordFit(other, b.chosenWords(speaker, other, line, choice.Words)) {
		t.Fatal(choice.Words, "became", picked)
	}
}
