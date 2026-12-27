// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func closeBedPack(t *testing.T) *TownContent {
	t.Helper()
	c := closeTalkPack(t)
	lines := map[string]string{}
	for k, v := range c.Lines {
		lines[k] = v
	}
	lines["words-cl_likes"] = "slow|kiss|lead|led|words|look|hold|try"
	for _, like := range []string{"hold", "try"} {
		lines["words-cl_like_say_"+like] = "I like " + like + "."
		lines["words-cl_tell_"+like] = "My like is " + like + "."
		lines["words-cl_told_like_"+like] = "{name} gets " + like + "."
		lines["words-cl_told_mine_"+like] = "{name} gives you " + like + "."
	}
	lines["words-cl_hold_both"] = "You both hold."
	lines["words-cl_hold_you"] = "You hold."
	lines["words-cl_hold_them"] = "{name} holds."
	lines["words-cl_hold_miss"] = "The hold slips."
	lines["words-cl_again_yes"] = "You're both ready again."
	lines["words-cl_again_one"] = "One of you is ready."
	lines["words-cl_again_no"] = "You're both spent."
	lines["close-again"] = "Again?"
	lines["close-again-back"] = "Again."
	lines["close-told-5"] = "You both go over."
	lines["close-told-6"] = "Told six."
	lines["close-told-7"] = "Told seven."
	lines["close-told-8"] = "Told eight."
	out, err := ComposeContent([]Pack{{Ref: PackRef{"close-bed-pack", 1}, Themes: []string{ThemeCloseCompany}, Lines: lines}})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestBedLikesAreCompatibility(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, closeBedPack(t)).town
	a, z := closePair(t, b)
	b.ScenesFull = true
	ea, ez := b.Entities[a], b.Entities[z]
	ea.CloseLike, ez.CloseLike = "hold", "try"
	ea.ClosePace, ez.ClosePace = "hard", "hard"
	b.Entities[a], b.Entities[z] = ea, ez
	if b.closeLikeOf(a) != "hold" || b.closeLikeOf(z) != "try" || b.closePaceOf(a) != "hard" {
		t.Fatal(b.closeLikeOf(a), b.closeLikeOf(z), b.closePaceOf(a))
	}
	b.finishCloseAsk(a, z, true, b.now)
	s := b.closeOf(a, z)
	s.Held, s.Tried = []string{z}, []string{a, z}
	if fit := b.closeFit(a, z); fit < 2 {
		t.Fatal("matching pace and a held try should fit", fit)
	}
	s.Held, s.Tried = nil, []string{a}
	low := b.closeFit(a, z)
	s.Held = []string{z}
	if b.closeFit(a, z) <= low {
		t.Fatal("holding when the other wants hold should fit better", low, b.closeFit(a, z))
	}
}

func TestHoldAndAgainUseEarnedStats(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, closeBedPack(t)).town
	a, z := closePair(t, b)
	b.ScenesFull = true
	for _, id := range []string{a, z} {
		e := b.Entities[id]
		e.CloseLike, e.Strength, e.EnduranceBouts, e.Coordination, e.Fatigue = "hold", 10, 2, 10, 0
		b.Entities[id] = e
	}
	strong := b.closeBedMods(a)
	for _, id := range []string{a, z} {
		e := b.Entities[id]
		e.Strength, e.EnduranceBouts, e.Coordination, e.Fatigue = 1, 0, 1, fatigueLimit
		b.Entities[id] = e
	}
	weak := b.closeBedMods(a)
	sum := func(mods []int) int {
		n := 0
		for _, m := range mods {
			n += m
		}
		return n
	}
	if sum(strong) <= sum(weak) {
		t.Fatal("earned strength, walking and rest should help holding", strong, weak)
	}
	if len(strong) < 4 {
		t.Fatal("holding should use more than one modifier", strong)
	}
	if b.closeTries(a, "hold") < 2 || b.closeTries(a, "again") > 4 {
		t.Fatal(b.closeTries(a, "hold"), b.closeTries(a, "again"))
	}
}

func TestASecondRoundAfterComing(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, closeBedPack(t)).town
	a, z := closePair(t, b)
	b.ScenesFull = true
	b.finishCloseAsk(a, z, true, b.now)
	s := b.closeOf(a, z)
	s.Step = 6
	s.Again, s.Ready = true, []string{a, z}
	if got := b.closeAgainLines(a, z); len(got) != 1 || got[0].Line.Topic != "again" {
		t.Fatal(got)
	}
	found := false
	for _, c := range b.closeSceneLines(a, z) {
		if c.Line.Topic == "again" {
			found = true
		}
	}
	if !found {
		t.Fatal("again not on the evening menu", b.closeSceneLines(a, z))
	}
	found = false
	for _, c := range b.OpeningChoices(b.closeSceneLines(a, z)) {
		if c.Line.Topic == "again" && strings.Contains(c.Line.Intent+"/"+c.Line.Topic, "close/again") {
			found = true
		}
	}
	if !found {
		t.Fatal("again not under the opening menu", b.OpeningChoices(b.closeSceneLines(a, z)))
	}
	b.closeTakeAgain(a, z)
	s = b.closeOf(a, z)
	if s == nil || s.Step != 4 || s.Rounds != 1 || s.Again {
		t.Fatal(s)
	}
	if got := b.closeAgainLines(a, z); len(got) != 0 {
		t.Fatal("again only once", got)
	}
}

func TestPlayerCanPickALikeAndNotStamina(t *testing.T) {
	t.Parallel()
	if !closeLikeOK("hold") || !closePaceOK("hard") || !closePlayOK("led") {
		t.Fatal(CloseLikeKinds(), ClosePaceKinds(), ClosePlayKinds())
	}
	if slices.Contains(SelfAbilities(), "stamina") || slices.Contains(CloseLikeKinds(), "stamina") {
		t.Fatal("stamina is earned, not picked")
	}
	s := &Self{CloseLike: "try", ClosePace: "gentle", ClosePlay: "held"}
	if err := validSelfClose(s); err != nil {
		t.Fatal(err)
	}
	if err := validSelfClose(&Self{CloseLike: "stamina"}); err == nil {
		t.Fatal("stamina is not a like")
	}
}

func TestAMissedHoldReplacesTheComingTelling(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, closeBedPack(t)).town
	a, z := closePair(t, b)
	b.ScenesFull = true
	b.finishCloseAsk(a, z, true, b.now)
	s := b.closeOf(a, z)
	s.Full = true
	s.Step = 5
	s.Tried, s.Came = []string{a, z}, []string{a, z}
	got := b.closeTold(a, z)
	if strings.Contains(got, "You both go over") {
		t.Fatal("a missed hold still used the old coming telling", got)
	}
	if !strings.Contains(got, "hold slips") {
		t.Fatal("a missed hold told nothing of the try", got)
	}
}

func TestChildrenHaveNoBedLikes(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, closeBedPack(t)).town
	for _, id := range b.closeGrown() {
		if b.isChild(id) {
			t.Fatal("closeGrown listed a child", id)
		}
	}
	for id, e := range b.Entities {
		if b.isChild(id) && (e.CloseLike != "" || e.ClosePace != "" || e.ClosePlay != "") {
			t.Fatal(id, e.CloseLike, e.ClosePace, e.ClosePlay)
		}
	}
}
