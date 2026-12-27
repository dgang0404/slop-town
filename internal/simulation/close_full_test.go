// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func fullPack() *TownContent {
	lines := map[string]string{
		"play-ask-held": "Hold me down?", "play-yes-held": "Yes. Wrists, nothing past that.",
		"play-check": "Colour?", "play-check-ok": "Green.", "play-care": "Afterwards, water and a blanket.",
		"close-told-held-1": "{name} holds you by the wrists.",
	}
	for _, n := range []string{"1", "2", "3", "4"} {
		lines["close-stay-"+n] = "Step " + n + "."
		lines["close-stay-back-"+n] = "Back " + n + "."
		if n != "1" {
			lines["close-told-"+n] = "Told " + n + " with {name}."
		}
	}
	lines["close-told-1"] = "Told 1 with {name}."
	c, err := ComposeContent([]Pack{{Ref: PackRef{"full-pack", 1}, Themes: []string{ThemeCloseCompany, ThemeAgreedPlay}, Lines: lines}})
	if err != nil {
		panic(err)
	}
	return c
}

// fullPair is a town where the player has a grown-up to fancy.
func fullPair(t *testing.T) (*Town, string, string) {
	t.Helper()
	for seed := int64(1); seed <= 40; seed++ {
		b := townWith(t, seed, TownVillage, 0, -1, fullPack()).town
		if z := closePairSecond(b, b.playerID()); z != "" {
			return b, b.playerID(), z
		}
	}
	t.Fatal("no grown-up the player can fancy")
	return nil, "", ""
}

// An evening told in full ("scenes full") has its own words for each step,
// and what happens is told, naming the other. Cut away, it's the plain
// line, and nothing is told (owner, 25 December 2026: "the adult xx files
// didnt work its not even XX or adult").
func TestAnEveningToldInFull(t *testing.T) {
	for _, full := range []bool{true, false} {
		b, player, z := fullPair(t)
		b.Closes = []CloseScene{{A: player, Z: z, Tick: b.now, Full: full}}
		var said, told []string
		for step := 0; step < 4 && b.inClose(player, z); step++ {
			stay := b.closeSceneLines(player, z)[0]
			said = append(said, stay.Words)
			effect := b.closeSpeak(player, z, stay)
			told = append(told, effect.message)
			b.applyClose(Event{ActorID: player, Tick: b.now, Payload: effect.payload})
		}
		name := b.shortName(z) // First names, in an evening.
		if full {
			if len(said) != 4 || said[0] != "Step 1." || said[3] != "Step 4." {
				t.Fatalf("told in full, the steps were said as %q", said)
			}
			if !strings.Contains(told[1], "Back 2.") || !strings.Contains(told[1], "Told 2 with "+name+".") {
				t.Fatalf("the second step was told as %q", told[1])
			}
			continue
		}
		if len(said) != 2 || said[0] != "Stay." {
			t.Fatalf("cut away, the steps were said as %q", said)
		}
		for _, m := range told {
			if strings.Contains(m, "Told") {
				t.Fatalf("cut away, an evening was told: %q", m)
			}
		}
	}
}

// With play agreed, the kind is named and the telling is the kind's own. A
// check-in is the traffic light only once the two have agreed on the colours.
func TestAgreedPlayIsNamedAndCheckedByColourOnlyIfAgreed(t *testing.T) {
	b, player, z := fullPair(t)
	if got := b.playLine("play-ask", "held", "Could we agree what we're up for?"); got != "Hold me down?" {
		t.Fatalf("the ask for being held is %q", got)
	}
	if got := b.playLine("play-ask", "watched", "Could we agree what we're up for?"); got != "Could we agree what we're up for?" {
		t.Fatalf("with no words for a kind, the ask is %q", got)
	}
	b.changeBond(player, z, func(r *Bond) { r.PlayKind = "held" })
	b.changeBond(z, player, func(r *Bond) { r.PlayKind = "held" })
	b.Closes = []CloseScene{{A: player, Z: z, Tick: b.now, Full: true}}
	checked := func() (check DialogueChoice) {
		for _, ch := range b.closeSceneLines(player, z) {
			if ch.Line.Topic == "check" {
				check = ch
			}
		}
		return check
	}
	if check := checked(); check.Words == "" || strings.HasPrefix(check.Words, "Colo") {
		t.Fatalf("with no word agreed, the check-in is %q", check.Words)
	}
	b.agreeWord(player, z, safeColours)
	if check := checked(); check.Words != "Colour?" && check.Words != "Color?" { // Spelt as the town spells.
		t.Fatalf("with play agreed, the check-in is %q", check.Words)
	}
	if got := b.closeTold(player, z); got != b.shortName(z)+" holds you by the wrists." {
		t.Fatalf("the first step of play held is told as %q", got)
	}
}
