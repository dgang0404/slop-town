// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A pack with the night places and the words for a night out: dancing asked
// once a night and answered by a check, the band remarked on, and the
// keeper asked whether it's busy and who's in. The base town has none of it.
func TestTalkOnANightOut(t *testing.T) {
	words := map[string]string{}
	for _, id := range nightTalkIDs {
		words[id] = "a " + strings.TrimPrefix(id, "words-") + " {who}|another " + strings.TrimPrefix(id, "words-")
	}
	c, err := ComposeContent([]Pack{{
		Ref:    PackRef{"night-pack", 1},
		Themes: []string{ThemeCloseCompany, ThemeNightPlaces},
		Businesses: &ListEdit[BusinessKind]{Entries: []BusinessKind{
			{ID: "club", Name: "club", Job: "steward", Opens: 17, Closes: 22},
		}},
		Lines: words,
	}})
	if err != nil {
		t.Fatal(err)
	}
	for seed := int64(1); seed <= 30; seed++ {
		b := townWith(t, seed, TownLarge, 0, -1, c).town
		var bz *Business
		for i := range b.Businesses {
			if nightKind(b.Businesses[i].Kind) {
				bz = &b.Businesses[i]
			}
		}
		if bz == nil {
			continue
		}
		player := b.playerID()
		var other string
		for _, id := range b.closeGrown() {
			if id != player && b.workplaceOf(id) != bz {
				other = id
				break
			}
		}
		b.now = tickAt(1, 20*60)
		for _, id := range []string{player, other} {
			e := b.Entities[id]
			e.Asleep, e.Placement = false, Placement{Cell: bz.Entry}
			b.Entities[id] = e
		}
		for _, pair := range [][2]string{{player, other}, {other, player}} {
			e := b.Entities[pair[0]]
			e.Affection = setTo(e.Affection, pair[1], 8)
			b.Entities[pair[0]] = e
		}
		got := map[string]DialogueChoice{}
		for _, ch := range b.nightTalkChoices(player, other) {
			got[ch.Line.Topic] = ch
		}
		dance, ok := got[danceTopic]
		if !ok || b.actOf(dance.Line).key != "invite" {
			t.Fatalf("seed %d: no dance asked on a night out: %v", seed, got)
		}
		if _, band := got[musicTopic]; band != b.bandPlaying(bz) {
			t.Fatalf("seed %d: the band remarked on when it isn't playing, or not when it is", seed)
		}
		effect := b.nightTalk(player, other, dance)
		x := effect.payload.Dialogue
		if x.Reply == "" || x.Delivery != "yes" && x.Delivery != "no" {
			t.Fatalf("asked to dance: %q (%q)", x.Reply, x.Delivery)
		}
		b.noteNightTalk(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: other, Dialogue: x}})
		for _, ch := range b.nightTalkChoices(player, other) {
			if ch.Line.Topic == danceTopic {
				t.Fatal("asked to dance twice in a night")
			}
		}
		for _, ch := range b.nightTalkChoices(other, player) {
			if ch.Line.Topic == danceTopic {
				t.Fatal("a townsperson asked the player to dance, who can't answer")
			}
		}
		x = b.nightTalk(player, other, DialogueChoice{Line: SpeechLine{Topic: doorTopic + "busy", Intent: "personal"}}).payload.Dialogue
		if x.Reply == "" {
			t.Fatal("asked if it's busy, no answer")
		}
		base := townWith(t, seed, TownLarge, 0, -1, nil).town
		if len(base.nightTalkChoices(player, other)) != 0 {
			t.Fatal("the base town talks of a night out")
		}
		return
	}
	t.Fatal("no town with a night place")
}

// The keeper of a night place, there while it's open, is asked about the
// night, not to dance.
func TestTheKeeperIsAskedAboutTheNight(t *testing.T) {
	words := map[string]string{}
	for _, id := range nightTalkIDs {
		words[id] = "a " + strings.TrimPrefix(id, "words-") + " {who}"
	}
	c, err := ComposeContent([]Pack{{
		Ref:    PackRef{"night-pack", 1},
		Themes: []string{ThemeCloseCompany, ThemeNightPlaces},
		Businesses: &ListEdit[BusinessKind]{Entries: []BusinessKind{
			{ID: "club", Name: "club", Job: "steward", Opens: 17, Closes: 22},
		}},
		Lines: words,
	}})
	if err != nil {
		t.Fatal(err)
	}
	for seed := int64(1); seed <= 30; seed++ {
		b := townWith(t, seed, TownLarge, 0, -1, c).town
		b.now = tickAt(1, 20*60)
		for i := range b.Businesses {
			bz := &b.Businesses[i]
			if !nightKind(bz.Kind) {
				continue
			}
			for _, keeper := range b.sortedActors() {
				if w := b.workplaceOf(keeper); w == nil || w.FloorID != bz.FloorID {
					continue
				}
				player := b.playerID()
				for _, id := range []string{player, keeper} {
					e := b.Entities[id]
					e.Asleep, e.Placement = false, Placement{Cell: bz.Entry}
					b.Entities[id] = e
				}
				got := b.nightTalkChoices(player, keeper)
				if len(got) != 2 || !strings.HasPrefix(got[0].Line.Topic, doorTopic) || b.actOf(got[0].Line).key != "ask" {
					t.Fatalf("the keeper, asked: %+v", got)
				}
				x := b.nightTalk(player, keeper, got[1]).payload.Dialogue
				if x.Reply == "" {
					t.Fatal("asked who's in, no answer")
				}
				return
			}
		}
	}
	t.Fatal("no night place with a keeper")
}

// Staged at a night place with its keeper in, the one the player came to see
// waits while the player has a word at the door.
func TestTheyWaitWhileYouAskAtTheDoor(t *testing.T) {
	t.Parallel()
	words := map[string]string{}
	for _, id := range nightTalkIDs {
		words[id] = "a " + strings.TrimPrefix(id, "words-") + " {who}"
	}
	c, err := ComposeContent([]Pack{{
		Ref:    PackRef{"night-pack", 1},
		Themes: []string{ThemeCloseCompany, ThemeNightPlaces},
		Businesses: &ListEdit[BusinessKind]{Entries: []BusinessKind{
			{ID: "club", Name: "club", Job: "steward", Opens: 17, Closes: 22},
		}},
		Lines: words,
	}})
	if err != nil {
		t.Fatal(err)
	}
	for seed := int64(1); seed <= 20; seed++ {
		tl := townWith(t, seed, TownLarge, 0, -1, c)
		waitUntilTick(t, tl, tickAt(1, 20*60))
		staged, err := tl.StageTalk(TalkStage{Where: "club", Free: true})
		if err != nil || staged.Keeper == "" {
			continue
		}
		b := tl.town
		if b.Entities[staged.With].PausedUntil < b.now+b.minutes(talkPause) {
			t.Fatal("they didn't wait while the keeper was asked")
		}
		if near(b.Entities[staged.Keeper].Placement.Cell, b.Entities[b.playerID()].Placement.Cell) != 1 {
			t.Fatal("the keeper isn't beside the player")
		}
		return
	}
	t.Skip("no club with its keeper in on these seeds")
}

// A later word keeps a longer pause already set, such as a night out's wait.
func TestATalkKeepsALongerPause(t *testing.T) {
	c := townWith(t, 7, TownTown, 0, -1, nil)
	b := c.town
	id := b.TownsfolkID(1)
	e := b.Entities[id]
	e.PausedUntil = b.now + 90
	b.Entities[id] = e
	b.stopToTalk(Event{Kind: "actors_conversed", Payload: EventPayload{Target: id}}, b.now)
	if b.Entities[id].PausedUntil < b.now+90 {
		t.Fatal("a talk shortened a longer pause", b.Entities[id].PausedUntil, b.now)
	}
}

// Someone brought in for a night out stays the evening, not only a talk's pause.
func TestANightGuestBroughtInStaysTheEvening(t *testing.T) {
	var c *Coordinator
	var staged StagedTalk
	for seed := int64(1); seed <= 20; seed++ {
		c = townWith(t, seed, TownLarge, 0, -1, nightPack())
		waitUntilTick(t, c, tickAt(1, 21*60))
		var err error
		staged, err = c.StageTalk(TalkStage{Where: "inn", Free: true, Fancy: true, FancyIfAny: true, Liking: 7, Trust: 6, Drawn: 8})
		if err == nil {
			break
		}
		c = nil
	}
	if c == nil {
		t.Fatal("no inn to stage")
	}
	b := c.town
	if w := b.workplaceOf(staged.With); w != nil && w.FloorID == b.Entities[staged.With].Placement.Cell.FloorID {
		t.Fatal("staged with the staff of the place", staged.With)
	}
	if b.Entities[staged.With].PausedUntil < c.clock.Tick()+90 {
		t.Fatal("they didn't stay the evening", b.Entities[staged.With].PausedUntil, c.clock.Tick())
	}
}
