// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Staging a talk puts the player beside someone awake and out of their
// home, and sets how the two feel both ways; a pair stand together with
// the player by (talk-printouts.md).
func TestStagingATalk(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	waitUntilTick(t, c, 360) // Late morning: up and about.
	b := c.town
	me := b.playerID()
	staged, err := c.StageTalk(TalkStage{Liking: 8, Trust: 5, Mood: -2, Row: true})
	if err != nil {
		t.Fatal(err)
	}
	them := b.Entities[staged.With]
	if them.Asleep || staged.Where == PlaceHome || near(b.Entities[me].Placement.Cell, them.Placement.Cell) != 1 {
		t.Fatal("staged with", staged, them.Asleep)
	}
	if them.Affection[me] != 8 || b.Entities[me].Affection[staged.With] != 8 || them.Trust[me] != 5 || them.Mood != -2 {
		t.Fatal("feelings", them.Affection[me], b.Entities[me].Affection[staged.With], them.Trust[me], them.Mood)
	}
	if _, ok := them.Rows[me]; !ok {
		t.Fatal("no row")
	}
	if !b.knowsGreeting(staged.With, me) || !b.knowsGreeting(me, staged.With) {
		t.Fatal("staged with feelings for each other, but strangers")
	}
	// Strangers have never met: neither greets the other as someone known (dialogue.go), so never "good to see you".
	met, err := c.StageTalk(TalkStage{Where: PlaceStreet, Strangers: true})
	if err != nil {
		t.Fatal(err)
	}
	if b.knowsGreeting(met.With, me) || b.knowsGreeting(me, met.With) || b.likes(met.With, me) {
		t.Fatal("staged strangers know each other:", met.With)
	}
	// A pair, at noon when people are out: on their feet, side by side, the second come out to see the first.
	waitUntilTick(t, c, 720)
	b = c.town // Each turn gives the coordinator a new town.
	pair, err := c.StageTalk(TalkStage{Liking: 7, Pair: true})
	if err != nil {
		t.Fatal(err)
	}
	second := b.Entities[pair.Second]
	if pair.Second == "" || b.Entities[pair.With].Affection[pair.Second] != 7 || near(b.Entities[pair.With].Placement.Cell, second.Placement.Cell) != 1 || second.Seated || second.Outing != seekPrefix+pair.With || !b.cameToSee(pair.Second, pair.With, c.clock.Tick()+1) {
		t.Fatal("pair", pair, second.Seated, second.Outing)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	// What happened before, and the natures a scene asks for, are kept as
	// the town keeps them, so the talk they lead to is offered.
	past, err := c.StageTalk(TalkStage{Liking: 6, Trust: 6, Pick: 1, Past: []string{PastFond, PastWary, PastSeen, PastComic, PastLied},
		Player: Nature{Outgoing: 9, Warm: 6, Rough: 10}, Them: Nature{Warm: 2, Rough: 1}})
	if err != nil {
		t.Fatal(err)
	}
	b = c.town
	if b.Entities[me].Outgoing != 9 || b.Entities[me].Warm != 6 || b.Entities[past.With].Warm != 2 {
		t.Fatal("natures", b.Entities[me].Outgoing, b.Entities[me].Warm, b.Entities[past.With].Warm)
	}
	if b.roughHabit(me) != 10 || b.roughHabit(past.With) > 2 { // Kept, not drawn from the seed; outgoing adds one, to ten at most.
		t.Fatal("swearing habits", b.roughHabit(me), b.roughHabit(past.With))
	}
	if len(b.secretsOf(me, past.With)) == 0 || len(b.warnable(me, past.With)) == 0 || len(b.liesToConfront(me, past.With)) != 1 ||
		len(b.lieLines(b.Notebooks[me], me, past.With)) == 0 || b.Entities[me].Comic == nil || b.Entities[past.With].Comic == nil {
		t.Fatal("what happened before didn't take")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := b.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

// near is how many squares apart two squares on one floor are, along the
// grid, or -1 on different floors.
func near(a, z CellPosition) int {
	if a.FloorID != z.FloorID {
		return -1
	}
	return max(a.X-z.X, z.X-a.X) + max(a.Y-z.Y, z.Y-a.Y)
}

// A town whose gathering place is its pub has a pub to stage a talk in,
// though the pub isn't one of its shops.
func TestTheTownsOwnPubIsAPub(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	b.InteriorKind = "pub"
	for i := range b.Businesses {
		if b.Businesses[i].Kind == "pub" {
			b.Businesses[i].Kind = "tea-room" // Only the gathering place is a pub here.
		}
	}
	at := CellPosition{FloorID: b.InteriorID, X: 1, Y: 1}
	if b.stageKind(at) != "pub" {
		t.Fatal("the town's pub is", b.placeKind(at), b.stageKind(at))
	}
}

// Two strangers swap names: told the player's, the townsperson gives theirs.
func TestNamesAreSwapped(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	waitUntilTick(t, c, 300)
	met, err := c.StageTalk(TalkStage{Where: PlaceStreet, Strangers: true})
	if err != nil {
		t.Fatal(err)
	}
	if !c.town.isTownsfolk(met.With) {
		t.Fatal("a stranger staged who takes no turns of their own:", met.With) // As the clerk, off shift (cast_homes.go).
	}
	me := c.town.playerID()
	r := c.Submit(me, spatialProposal(c, "intro", ActionIntroduce, ActionArgs{Target: met.With}))
	if r.Status != "accepted" {
		t.Fatal(r)
	}
	back := strings.Contains(r.Message, "to you")
	for n := 0; n < introBackWithin && !back; n++ {
		r = c.Submit(me, spatialProposal(c, "wait-"+string(rune('a'+n)), ActionWait, ActionArgs{}))
		back = strings.Contains(r.Message, "to you")
	}
	if !back || !c.town.introducedTo(me, met.With) {
		t.Fatal("told the player's name, they didn't give theirs:", r.Message)
	}
}

// A scene can set the player's own mood, something they were asked earlier
// and haven't answered, and a kindness done them earlier; the one staged
// carries no passing temper from before the scene.
func TestStagingWhatWasAskedAndDone(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	waitUntilTick(t, c, 360)
	b := c.town
	me := b.playerID()
	staged, err := c.StageTalk(TalkStage{Liking: 7, PlayerMood: -3, Asked: "friend", Kindness: kindGift})
	if err != nil {
		t.Fatal(err)
	}
	b.now = c.clock.Tick()
	if b.Entities[me].Mood != -3 {
		t.Fatal("the player's mood", b.Entities[me].Mood)
	}
	if them := b.Entities[staged.With]; them.Irritated != 0 || them.Embarrassed != 0 {
		t.Fatal("staged with a temper from before the scene")
	}
	if len(b.answerOffers(me, staged.With)) == 0 {
		t.Fatal("asked earlier, nothing to answer")
	}
	if kind, _, ok := b.kindToThank(me, staged.With); !ok || kind != kindGift {
		t.Fatal("a gift earlier, nothing to thank them for")
	}
}

// A printout can set a grown-up's body when it fits, and can ask for a trans person.
func TestStagingABodyAndATransGrownUp(t *testing.T) {
	t.Parallel()
	var c *Coordinator
	var staged StagedTalk
	for seed := int64(1); seed <= 40; seed++ {
		c = townWith(t, seed, TownVillage, 0, -1, nil)
		waitUntilTick(t, c, 360)
		var err error
		staged, err = c.StageTalk(TalkStage{Where: "any", Identity: "trans woman", Them: Nature{Genitals: GenitalsPenis}})
		if err == nil {
			break
		}
		c = nil
	}
	if c == nil {
		t.Fatal("no town with a trans woman to stage")
	}
	them := c.town.Entities[staged.With]
	if them.Identity != "trans woman" || them.Genitals != GenitalsPenis {
		t.Fatal("staged", them.Identity, them.Genitals)
	}
	if _, err := c.StageTalk(TalkStage{Where: "any", Identity: "trans woman", Them: Nature{Genitals: GenitalsVulva}}); err == nil {
		t.Fatal("staged a trans woman with a vulva")
	}
}

// A fancy evening sets who each is drawn to, so the two can go to bed.
func TestStagingAFancyEveningSetsAttraction(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	waitUntilTick(t, c, 360)
	staged, err := c.StageTalk(TalkStage{Where: "any", Fancy: true, Private: true, Liking: 9, Trust: 8, Drawn: 9})
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	me := b.playerID()
	if !b.closeFancy(me, staged.With) || !b.closeFancy(staged.With, me) {
		t.Fatal("staged fancy", b.Entities[me].Attraction, b.Entities[staged.With].Identity, b.Entities[staged.With].Attraction, b.Entities[me].Identity)
	}
}
