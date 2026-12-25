// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func closePack(needs ActivityRules) *TownContent {
	c, err := ComposeContent([]Pack{{
		Ref:    PackRef{"close-pack", 1},
		Themes: []string{ThemeCloseCompany},
		Rules:  needs,
	}})
	if err != nil {
		panic(err)
	}
	return c
}

func closeTown(t *testing.T, seed int64) *Town {
	t.Helper()
	return townWith(t, seed, TownVillage, 0, -1, closePack(ActivityRules{})).town
}

// closePair finds two grown-ups who can fancy each other, puts them alone,
// and ties them so a private evening can be asked for.
func closePair(t *testing.T, b *Town) (string, string) {
	t.Helper()
	grown := b.closeGrown()
	var a, z string
	for i, id := range grown {
		for _, other := range grown[i+1:] {
			if b.closeFancy(id, other) && b.closeFancy(other, id) {
				a, z = id, other
				break
			}
		}
		if a != "" {
			break
		}
	}
	if a == "" {
		t.Fatal("no two grown-ups who can fancy each other")
	}
	spot := b.Entities[a].Placement
	for id, e := range b.Entities {
		if e.Kind != Actor || id == a || id == z {
			continue
		}
		e.Placement.Cell.X += 40
		e.Placement.Cell.Y += 40
		b.Entities[id] = e
	}
	o := b.Entities[z]
	o.Placement = spot
	o.Asleep = false
	b.Entities[z] = o
	p := b.Entities[a]
	p.Asleep = false
	b.Entities[a] = p
	if b.now < 14*60 {
		b.now = 14 * 60
	}
	for _, pair := range [][2]string{{a, z}, {z, a}} {
		e := b.Entities[pair[0]]
		if e.DrawnTo == nil {
			e.DrawnTo = map[string]int{}
		}
		e.DrawnTo[pair[1]] = maxDrawn
		if e.Affection == nil {
			e.Affection = map[string]int{}
		}
		e.Affection[pair[1]] = maxAffection
		if e.Trust == nil {
			e.Trust = map[string]int{}
		}
		e.Trust[pair[1]] = maxAffection
		e.Partner = pair[1]
		e.Asleep = false
		b.Entities[pair[0]] = e
	}
	return a, z
}

func TestCloseCompanyLeavesTheBaseTownAlone(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.closeCompany() || len(b.closeLines(b.playerID(), "nobody")) != 0 {
		t.Fatal("the base town opened a private evening")
	}
}

func TestCloseCompanyKeepsChildrenAndRelativesOut(t *testing.T) {
	sawChild := false
	for seed := int64(1); seed <= 24; seed++ {
		b := closeTown(t, seed)
		if !hasClosePair(b) {
			continue
		}
		a, z := closePair(t, b)
		if !b.closeReady(a, z) {
			t.Fatal("a ready pair was refused", seed)
		}
		for id, e := range b.Entities {
			if e.Kind != Actor {
				continue
			}
			if b.isChild(id) {
				sawChild = true
				if b.closeReady(a, id) || b.closeReady(id, a) || len(b.closeLines(id, a)) != 0 {
					t.Fatal("a child was offered a private evening", seed, id)
				}
				for _, parent := range e.Parents {
					if b.closeReady(parent, id) || b.closeAdults(parent, id) {
						t.Fatal("a parent and child were treated as grown-ups together", seed, parent, id)
					}
				}
			}
		}
	}
	if !sawChild {
		t.Fatal("no child was seen")
	}
}

func hasClosePair(b *Town) bool {
	grown := b.closeGrown()
	for i, id := range grown {
		for _, other := range grown[i+1:] {
			if b.closeFancy(id, other) && b.closeFancy(other, id) {
				return true
			}
		}
	}
	return false
}

func TestANoOrAStopEndsACloseEvening(t *testing.T) {
	for seed := int64(1); seed <= 20; seed++ {
		b := closeTown(t, seed)
		if !hasClosePair(b) {
			continue
		}
		a, z := closePair(t, b)
		b.applyClose(Event{ActorID: a, Tick: b.now, Payload: EventPayload{Target: z, Dialogue: Exchange{
			Statement: SpeechLine{Topic: "ask", Intent: closeIntent}, Delivery: "no",
		}}})
		if len(b.Closes) > 0 {
			t.Fatal("a no started an evening", seed)
		}
		if b.closeReady(a, z) {
			t.Fatal("a no was asked again the same day", seed)
		}
		// A later day, a yes, then a stop, with no roll against the stop.
		b.now += 24 * 60
		if !hasClosePair(b) {
			continue
		}
		a, z = closePair(t, b)
		b.finishCloseAsk(a, z, true, b.now)
		if len(b.Closes) == 0 {
			t.Fatal("a yes did not start the evening", seed)
		}
		b.applyClose(Event{ActorID: z, Tick: b.now, Payload: EventPayload{Target: a, Dialogue: Exchange{
			Statement: SpeechLine{Topic: "stop", Intent: closeIntent}, Delivery: "stop",
		}}})
		if len(b.Closes) > 0 {
			t.Fatal("a stop did not end the evening", seed)
		}
	}
}

func TestALeaningNeverOverridesANo(t *testing.T) {
	b := closeTown(t, 7)
	a, z := closePair(t, b)
	// Whatever the leanings, a recorded no stays a no.
	b.changeBond(z, a, func(r *Bond) { r.CloseNo = townDay(b.now) })
	if b.closeAgrees(z, a) || b.closeReady(a, z) {
		t.Fatal("a leaning got past a no")
	}
}

func TestSomeoneTooFarGoneIsLeftOut(t *testing.T) {
	needs := ActivityRules{Needs: map[string]NeedRule{
		"heavy-drink": {Relief: ActionRest, Stages: []NeedStage{{After: 10, Low: 1, High: 2}, {After: 30, Low: 3, High: 4}}},
	}}
	b := townWith(t, 5, TownVillage, 0, -1, closePack(needs)).town
	a, z := closePair(t, b)
	e := b.Entities[z]
	e.ReliefAt = map[string]int64{"heavy-drink": b.now - 40}
	e.WokeAt = b.now - 40
	b.Entities[z] = e
	if !b.tooFarGone(z) || b.closeReady(a, z) || b.canChoose(z) {
		t.Fatal("someone too far gone was offered an evening")
	}
}

func TestTownsfolkKeepACloseEveningByTheSameRules(t *testing.T) {
	started := 0
	for seed := int64(1); seed <= 24; seed++ {
		b := closeTown(t, seed)
		var a, z string
		for i, id := range b.closeGrown() {
			if id == b.playerID() {
				continue
			}
			for _, other := range b.closeGrown()[i+1:] {
				if other == b.playerID() {
					continue
				}
				if b.closeFancy(id, other) && b.closeFancy(other, id) {
					a, z = id, other
					break
				}
			}
			if a != "" {
				break
			}
		}
		if a == "" {
			continue
		}
		// Use the same setup as the player pair, then let them act.
		spot := b.Entities[a].Placement
		for id, e := range b.Entities {
			if e.Kind != Actor || id == a || id == z {
				continue
			}
			e.Placement.Cell.X += 40
			b.Entities[id] = e
		}
		o := b.Entities[z]
		o.Placement = spot
		o.Asleep = false
		b.Entities[z] = o
		ae := b.Entities[a]
		ae.Asleep = false
		b.Entities[a] = ae
		b.now = 14 * 60
		for _, p := range [][2]string{{a, z}, {z, a}} {
			e := b.Entities[p[0]]
			if e.DrawnTo == nil {
				e.DrawnTo = map[string]int{}
			}
			e.DrawnTo[p[1]] = maxDrawn
			e.Partner = p[1]
			e.Asleep = false
			b.Entities[p[0]] = e
		}
		start := b.now
		for tick := start; tick < start+80; tick++ {
			b.now = tick
			if effect, ok := b.closeResident(a, z); ok {
				b.applyClose(Event{ActorID: effect.entityID, Tick: tick, Payload: effect.payload})
				if len(b.Closes) > 0 || b.Entities[z].Bonds[a].CloseNo == townDay(tick) {
					started++
					break
				}
			}
			if effect, ok := b.closeResident(z, a); ok {
				b.applyClose(Event{ActorID: effect.entityID, Tick: tick, Payload: effect.payload})
				if len(b.Closes) > 0 || b.Entities[a].Bonds[z].CloseNo == townDay(tick) {
					started++
					break
				}
			}
		}
	}
	if started == 0 {
		t.Fatal("townsfolk never asked or answered")
	}
}

func TestThePlayerCanStayOrStop(t *testing.T) {
	var c *Coordinator
	var b *Town
	var player, z string
	for seed := int64(1); seed <= 40; seed++ {
		c = townWith(t, seed, TownVillage, 0, -1, closePack(ActivityRules{}))
		b = c.town
		player = b.playerID()
		z = closePairSecond(b, player)
		if z != "" {
			break
		}
	}
	if z == "" {
		t.Fatal("no grown-up the player can fancy")
	}
	spot := b.Entities[player].Placement
	for id, e := range b.Entities {
		if e.Kind != Actor || id == player || id == z {
			continue
		}
		e.Placement.Cell.X += 40
		e.Asleep = false
		b.Entities[id] = e
	}
	for _, id := range []string{player, z} {
		e := b.Entities[id]
		e.Placement = spot
		e.Asleep = false
		b.Entities[id] = e
	}
	b.now = 14 * 60
	for _, p := range [][2]string{{player, z}, {z, player}} {
		e := b.Entities[p[0]]
		if e.DrawnTo == nil {
			e.DrawnTo = map[string]int{}
		}
		e.DrawnTo[p[1]] = maxDrawn
		e.Partner = p[1]
		b.Entities[p[0]] = e
	}
	if !b.closeReady(player, z) {
		t.Fatal("the player and a partner were not ready")
	}
	choices := b.closeLines(player, z)
	found := false
	for _, ch := range choices {
		if ch.Line.Intent == closeIntent && ch.Line.Topic == "ask" {
			found = true
			effect := b.closeSpeak(player, z, ch)
			b.applyClose(Event{ActorID: player, Tick: b.now, Payload: effect.payload})
		}
	}
	if !found {
		t.Fatal("the player was not offered a private evening")
	}
	if len(b.Closes) == 0 && b.Entities[z].Bonds[player].CloseNo == 0 {
		t.Fatal("the ask was neither accepted nor refused")
	}
	if len(b.Closes) > 0 {
		stop := DialogueChoice{Line: SpeechLine{Topic: "stop", Intent: closeIntent, Tone: "plain"}, Words: b.closeLine("close-stop", "Let's stop.")}
		effect := b.closeSpeak(player, z, stop)
		b.applyClose(Event{ActorID: player, Tick: b.now, Payload: effect.payload})
		if len(b.Closes) > 0 {
			t.Fatal("the player could not stop")
		}
	}
}

func closePairSecond(b *Town, player string) string {
	for _, id := range b.closeGrown() {
		if id != player && b.closeFancy(player, id) && b.closeFancy(id, player) {
			return id
		}
	}
	return ""
}

// An evening is asked for of an evening, once, and a stop is the end of it
// for the night. The player is told how it ended.
func TestACloseEveningIsOnceAnEvening(t *testing.T) {
	for seed := int64(1); seed <= 24; seed++ {
		b := closeTown(t, seed)
		if !hasClosePair(b) {
			continue
		}
		a, z := closePair(t, b)
		b.now = 9*60 - dayStartMinute
		if b.closeReady(a, z) {
			t.Fatal(seed, "asked over breakfast")
		}
		for _, how := range []string{"stopped", "close"} {
			b.now += 24 * 60
			evening := b.now - b.ClockMinute(b.now) + 19*60
			b.now = evening
			if !b.closeReady(a, z) {
				t.Fatal(seed, "not ready of an evening")
			}
			b.finishCloseAsk(a, z, true, b.now)
			b.endClose(a, z, how)
			b.now += 30
			if b.closeReady(a, z) || b.closeReady(z, a) {
				t.Fatal(seed, "asked again after", how)
			}
		}
	}
}

// What the player says is kept for the day they say it on, not some other:
// their no to an agreement, and their stop, both hold for the rest of it.
func TestThePlayersNoHoldsForTheDay(t *testing.T) {
	for seed := int64(1); seed <= 24; seed++ {
		b := closeTown(t, seed)
		if !hasClosePair(b) {
			continue
		}
		a, z := closePair(t, b)
		tick := int64(4*24*60 + 14*60)
		say := func(topic, tone string) {
			b.now = 0 // As it stands while a turn's events are applied.
			b.applyClose(Event{ActorID: z, Tick: tick, Payload: EventPayload{Target: a, Dialogue: Exchange{Statement: SpeechLine{Topic: topic, Intent: closeIntent, Tone: tone}}}})
			b.now = tick + 1
		}
		say("play-no", "no")
		if b.Entities[z].Bonds[a].PlayNo != townDay(tick) {
			t.Fatal(seed, "a no to an agreement was kept for another day")
		}
		b.now = tick
		if !b.closeReady(a, z) {
			t.Fatal(seed, "not ready of an evening")
		}
		b.finishCloseAsk(a, z, true, tick)
		say("stop", "plain")
		if len(b.Closes) > 0 || b.closeReady(a, z) || b.closeReady(z, a) {
			t.Fatal(seed, "asked again after the player stopped")
		}
		return
	}
	t.Skip("no pair")
}

// However an evening ends, and whatever either of them felt before it, the
// town still opens afterwards.
func TestEveryEndingLeavesFeelingsThatHold(t *testing.T) {
	t.Parallel()
	b := closeTown(t, 42)
	a, z := closePair(t, b)
	for _, how := range []string{"close", "awkward", "flat", "stopped"} {
		for _, before := range []string{"nothing", "pleased", "embarrassed"} {
			for _, id := range []string{a, z} {
				e := b.Entities[id]
				e.Pleased, e.PleasedFade, e.Embarrassed, e.EmbarrassedFade = 0, 0, 0, 0
				switch before {
				case "pleased":
					e.Pleased, e.PleasedFade = 1, 1
				case "embarrassed":
					e.Embarrassed, e.EmbarrassedFade = 1, 1
				}
				b.Entities[id] = e
			}
			b.endClose(a, z, how)
			for _, id := range []string{a, z} {
				if e := b.Entities[id]; !b.validateGroupFeelings(id, e) {
					t.Fatal(how, before, e.Embarrassed, e.EmbarrassedFade, e.Pleased, e.PleasedFade)
				}
			}
		}
	}
}

// One couple's private evening doesn't stop another's: each pair has their
// own, and ending one leaves the other going.
func TestTwoPrivateEveningsAtOnce(t *testing.T) {
	b := closeTown(t, 5)
	a, z := closePair(t, b)
	var c, d string
	grown := b.closeGrown()
	for i, id := range grown {
		for _, other := range grown[i+1:] {
			if id != a && id != z && other != a && other != z && b.closeFancy(id, other) && b.closeFancy(other, id) {
				c, d = id, other
				break
			}
		}
		if c != "" {
			break
		}
	}
	if c == "" {
		t.Skip("no second pair in this town")
	}
	b.Closes = []CloseScene{{A: c, Z: d, Tick: b.now}}
	if b.inClose(a, z) || !b.inClose(d, c) {
		t.Fatal("the wrong pair is in a private evening")
	}
	b.finishCloseAsk(a, z, true, b.now)
	if !b.inClose(a, z) || !b.inClose(c, d) {
		t.Fatal("a second couple's evening couldn't begin while the first went on:", b.Closes)
	}
	before := b.Closes
	b.advanceClose(a, z)
	if before[1].Step != 0 {
		t.Fatal("moving one evening on changed a copy of the town")
	}
	b.endClose(c, d, "stopped")
	if b.inClose(c, d) || !b.inClose(a, z) {
		t.Fatal("ending one evening ended the other")
	}
}
