// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Swear words are caught however they're typed, and ordinary words and names
// that look a little like them aren't.
func TestSwears(t *testing.T) {
	t.Parallel()
	for _, said := range []string{"oh shit", "SHIT!", "what the fuck?", "shiiiit", "f u c k this", "f-u-c-k", "sh1t", "5hit", "f*ck", "f**k off", "you wanker.", "bullsh!t", "that's fucking lovely", "bastards"} {
		if !swears(said) {
			t.Errorf("let through: %q", said)
		}
	}
	for _, said := range []string{"", "Good morning, Mr Hancock.", "I'm from Scunthorpe", "a shitake mushroom", "the cockerel's up", "I'd *love* that", "2 * 3 * 4", "a bit of a mishit", "I shot the ball", "What a county!",
		"I sat on a pin, a b c", "that dress is classic", "pass the butter", "you're a brick!", "I need 5 or 7 of them"} {
		if swears(said) {
			t.Errorf("refused: %q", said)
		}
	}
}

// A refused line isn't said and doesn't use up a free line, nor does a
// greeting carry one; with a pack for rough talk both are let be.
func TestATypedSwearWord(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	b.now = 20 * 60
	e := b.Entities[player]
	e.Mood, e.Pleased = 3, 1
	b.Entities[player] = e
	left := b.FreeLinesLeft(player)
	if left == 0 {
		t.Fatal("no free line to try")
	}
	_, fail := b.freeLine(Observation{ObserverID: player}, "nobody", SpeechLine{Intent: FreeIntent}, "Well, shit.")
	if fail == nil || fail.message == "" || b.FreeLinesLeft(player) != left {
		t.Fatal("not refused before it's said", fail, b.FreeLinesLeft(player), left)
	}
	t.Log(fail.message)
	if b.mayNotType(slurStems[0]+" off") == "" || !slurs("you "+strings.ToUpper(slurStems[2])+"s") {
		t.Error("a slur let through")
	}
	for _, said := range []string{"a spicy stew", "Niger's in Africa", "I'm retarding the clock", "a chink in the armour", "a pack of cards", "I keep a dyke mended"} {
		if slurs(said) {
			t.Error("refused", said)
		}
	}
	rough := *b
	rough.Content = &TownContent{Themes: []string{ThemeRoughTalk}}
	if rough.mayNotType("Well, shit.") != "" || rough.mayNotType(slurStems[0]) == "" {
		t.Error("a pack for rough talk lets swearing be, and slurs never")
	}
	hello := ActionArgs{Speech: SpeechLine{}, Said: "hi shithead"}
	if b.saidAllowed(hello) != "" {
		t.Error("greeting let through")
	}
	if hello.Said = "hi there"; b.saidAllowed(hello) == "" {
		t.Error("ordinary greeting refused")
	}
}
