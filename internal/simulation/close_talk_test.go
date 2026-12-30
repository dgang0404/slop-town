// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"strings"
	"testing"
)

// closeTalkPack is close company with words for talk in an evening and
// after it, one of each list, like the grown-up pack's.
func closeTalkPack(t *testing.T) *TownContent {
	t.Helper()
	lines := map[string]string{
		"words-cl_likes": "slow|kiss|lead|led|words|look", "words-cl_like_ask": "What do you like?", "words-cl_and_you": "And you?",
		"words-cl_tell_same": "Me too.", "words-cl_tell_back": "Noted.", "words-cl_praise": "You're beautiful.", "words-cl_praise_back": "So are you.",
		"words-cl_laugh": "Ow. Your elbow.", "words-cl_laugh_back": "Sorry!", "words-cl_keen_slow": "Slow is exactly what I want.", "words-cl_keen_led": "Show me.",
		"close-told-1": "Told one.", "close-told-2": "Told two.", "close-told-3": "Told three.", "close-told-4": "Told four.",
	}
	for _, like := range []string{"slow", "kiss", "lead", "led", "words", "look"} {
		lines["words-cl_like_say_"+like] = "I like " + like + "."
		lines["words-cl_tell_"+like] = "My like is " + like + "."
		lines["words-cl_told_like_"+like] = "{name} gets " + like + "."
		lines["words-cl_told_mine_"+like] = "{name} gives you " + like + "."
	}
	for _, list := range []string{"open", "open_yes", "open_no", "fond", "fond_warm", "fond_drowsy", "best", "best_warm", "best_drowsy", "next", "next_warm", "next_drowsy", "end", "end_back", "closes"} {
		lines["words-pillow_"+list] = "pillow " + list
	}
	c, err := ComposeContent([]Pack{{Ref: PackRef{"close-talk-pack", 1}, Themes: []string{ThemeCloseCompany}, Lines: lines}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// In a private evening the two can ask and say what they like, praise and
// laugh, without moving it on. What's asked is answered from the other's
// own like, asked back, and told in the next step; and after an evening
// that went well, they can lie and talk (close_talk.go).
func TestTalkInAPrivateEvening(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, closeTalkPack(t)).town
	a, z := closePair(t, b)
	b.ScenesFull = true
	b.finishCloseAsk(a, z, true, b.now)
	if b.closeOf(a, z) == nil {
		t.Fatal("no evening")
	}
	say := func(speaker, listener, topic string) Exchange {
		t.Helper()
		for _, c := range b.closeSceneLines(speaker, listener) {
			if c.Line.Topic == topic {
				effect := b.closeSpeak(speaker, listener, c)
				b.applyClose(Event{ActorID: speaker, Tick: b.now, Payload: effect.payload})
				return effect.payload.Dialogue
			}
		}
		t.Fatalf("%s not offered: %+v", topic, b.closeSceneLines(speaker, listener))
		return Exchange{}
	}
	x := say(a, z, closeLikeAsk)
	if want := "I like " + b.closeLikeOf(z) + "."; !strings.HasPrefix(x.Reply, want) || !strings.HasSuffix(x.Reply, "And you?") {
		t.Fatal("asked what they like:", x.Reply)
	}
	if s := b.closeOf(a, z); s.Step != 0 || s.closeKnownAt(z) != 0 {
		t.Fatal("asking moved the evening on, or wasn't kept")
	}
	for _, c := range b.closeSceneLines(a, z) {
		if c.Line.Topic == closeLikeAsk {
			t.Fatal("asked twice")
		}
	}
	direct, _, _ := b.ConversationChoices(a, z, b.closeSceneLines(a, z), []SpeechLine{x.Statement})
	answer, stop := false, false
	for _, c := range direct {
		answer = answer || c.Line.Topic == closeLikeTell
		stop = stop || c.Line.Topic == "stop"
	}
	if !answer || !stop {
		t.Fatal("answer or stop missing after And you?", direct)
	}
	if x := say(a, z, closeLikeTell); x.Words != "My like is "+b.closeLikeOf(a)+"." {
		t.Fatal("said what they like:", x.Words)
	}
	if b.actOf(SpeechLine{Topic: closeLikeAsk, Intent: closeIntent}).key != "ask" || b.actOf(SpeechLine{Topic: "stop", Intent: closeIntent}).key != "refuse" {
		t.Fatal("the evening's talk is under the wrong acts")
	}
	for _, c := range b.closeSceneLines(z, a) {
		if c.Line.Topic == closeLikeAsk || c.Line.Topic == closeLikeTell {
			t.Fatal("repeated a preference already shared", c)
		}
	}
	first := b.closeSceneLines(a, z)[0].Line.Topic
	if like := b.closeLikeOf(a); like == "slow" && first != "slow" || like != "slow" && like != "lead" && first != "stay" {
		t.Fatal("what they like best didn't come first:", like, first)
	}
	if !b.pillowTime(a, z) {
		for b.closeOf(a, z) != nil {
			say(a, z, "stay")
		}
	}
	if went := b.Entities[a].Bonds[z].CloseWent; (went == "close" || went == "awkward") != b.pillowTime(a, z) {
		t.Fatal("lying and talking after an evening that went", went)
	}
	if b.Entities[a].Bonds[z].CloseWent == "close" && !b.mayOpen("pillow", a, z) {
		t.Fatal("no talk after an evening that went well")
	}
	b.now += pillowWithin + 1
	if b.mayOpen("pillow", a, z) {
		t.Fatal("talk afterwards long after")
	}
}

// Told in full, a like said shows in the step that follows.
func TestALikeSaidIsInTheNextStep(t *testing.T) {
	t.Parallel()
	c := closeTalkPack(t)
	for seed := int64(1); seed <= 20; seed++ {
		tl := townWith(t, seed, TownVillage, 0, -1, c)
		b := tl.town
		player := b.playerID()
		z := closePairSecond(b, player)
		if z == "" {
			continue
		}
		b.ScenesFull = true
		b.Closes = []CloseScene{{A: player, Z: z, Tick: b.now, Full: true}}
		b.noteCloseTalk(player, z, closeLikeAsk)
		if got := b.closeTold(player, z); got != "Told one. "+b.shortName(z)+" gets "+b.closeLikeOf(z)+"." {
			t.Fatal("the step after a like was said:", got)
		}
		b.advanceClose(player, z)
		if got := b.closeTold(player, z); got != "Told two." {
			t.Fatal("the like told again:", got)
		}
		b.noteCloseTalk(player, z, closeLikeTell) // Theirs was told at the first step: only yours now.
		name := b.shortName(z)
		if got, want := b.closeTold(player, z), "Told two. "+name+" gives you "+b.closeLikeOf(player)+"."; got != want {
			t.Fatal("the step after yours was said:", got, "not", want)
		}
		b.Closes[0].Known = []string{player + "@1", z + "@1"} // Both at once, liking the same: told once.
		if got := b.closeTold(player, z); b.closeLikeOf(player) == b.closeLikeOf(z) && strings.Count(got, name) != 1 || b.closeLikeOf(player) != b.closeLikeOf(z) && strings.Count(got, name) != 2 {
			t.Fatal("both likes told:", got)
		}
		return
	}
	t.Fatal("no grown-up the player can fancy")
}

// Without the pack's words, an evening has no talk and nothing to say after.
func TestNoEveningTalkWithoutItsWords(t *testing.T) {
	t.Parallel()
	b := closeTown(t, 42)
	a, z := closePair(t, b)
	b.finishCloseAsk(a, z, true, b.now)
	if got := b.closeTalkLines(a, z); len(got) != 0 {
		t.Fatal("talk without words:", got)
	}
	b.endClose(a, z, "close")
	if b.mayOpen("pillow", a, z) && b.hasWordList("pillow_open") {
		t.Fatal("pillow talk without words")
	}
}

// A pack that tells more steps gets a longer evening: as many as it writes,
// up to closeMostSteps (owner, 26 December 2026: "we could go deeper").
func TestAPackTellsALongerEvening(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, closeTalkPack(t)).town
	if got := b.closeSteps(CloseScene{Full: true}); got != 4 {
		t.Fatal("four steps told, and the evening has", got)
	}
	if got := b.closeSteps(CloseScene{}); got != 2 {
		t.Fatal("cut away, and the evening has", got)
	}
	lines := maps.Clone(b.Content.Lines)
	lines["close-told-5"], lines["close-told-6"], lines["close-told-8"] = "Told five.", "Told six.", "Told eight."
	c := *b.Content
	c.Lines = lines
	b.Content = &c
	if got := b.closeSteps(CloseScene{Full: true}); got != 6 {
		t.Fatal("six steps told, one missing after, and the evening has", got)
	}
}

// A private evening is not the moment to ask to walk out.
func TestNoWalkOutAskDuringAPrivateEvening(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, closeTalkPack(t)).town
	a, z := closePair(t, b)
	if a == b.playerID() {
		a, z = z, a
	}
	b.finishCloseAsk(a, z, true, b.now)
	if b.closeOf(a, z) == nil {
		t.Fatal("no evening")
	}
	if got := b.courtshipTurn(a, b.now, spatialEffect{}); got.kind != "" {
		t.Fatal("asked to walk out during the evening", got.kind, got.payload.Dialogue.Words)
	}
	if len(b.walkOutLines(a, z)) != 0 {
		t.Fatal("walk-out offered during the evening")
	}
}
