// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func playPack() *TownContent {
	c, err := ComposeContent([]Pack{{
		Ref:    PackRef{"play-pack", 1},
		Themes: []string{ThemeCloseCompany, ThemeAgreedPlay},
	}})
	if err != nil {
		panic(err)
	}
	return c
}

func playTown(t *testing.T, seed int64) *Town {
	t.Helper()
	return townWith(t, seed, TownVillage, 0, -1, playPack()).town
}

func findPlayPair(t *testing.T) (*Town, string, string) {
	t.Helper()
	for seed := int64(1); seed <= 40; seed++ {
		b := playTown(t, seed)
		grown := b.closeGrown()
		for i, a := range grown {
			for _, z := range grown[i+1:] {
				if b.closeFancy(a, z) && b.closeFancy(z, a) && b.sharedPlay(a, z) != "" {
					closePairOn(b, a, z)
					return b, a, z
				}
			}
		}
	}
	t.Fatal("no pair drawn to the same kind")
	return nil, "", ""
}

func closePairOn(b *Town, a, z string) {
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
}

func TestTheBaseTownHasNoAgreedPlay(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.agreedPlay() || len(b.playLines(b.playerID(), "nobody")) != 0 {
		t.Fatal("the base town opened agreed play")
	}
}

func TestAgreedPlayNeedsBothToSayYes(t *testing.T) {
	b, a, z := findPlayPair(t)
	if !b.playReady(a, z) {
		t.Fatal("the pair was not ready to agree")
	}
	b.finishPlayAsk(a, z, false)
	if b.playAgreed(a, z) {
		t.Fatal("a no became an agreement")
	}
	b.now += minutesPerDay
	closePairOn(b, a, z)
	b.finishPlayAsk(a, z, true)
	if !b.playAgreed(a, z) {
		t.Fatal("two yeses did not agree")
	}
	if !b.closeAgrees(z, a) || !b.closeAgrees(a, z) {
		t.Fatal("play agreed for tonight, then a no to stay")
	}
}

func TestASafewordEndsTheEvening(t *testing.T) {
	ended := 0
	for seed := int64(1); seed <= 24; seed++ {
		b := playTown(t, seed)
		var a, z string
		for i, id := range b.closeGrown() {
			for _, other := range b.closeGrown()[i+1:] {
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
		closePairOn(b, a, z)
		b.Closes = []CloseScene{{A: a, Z: z, Tick: b.now}}
		b.applyPlay(Event{ActorID: a, Tick: b.now, Payload: EventPayload{Target: z, Dialogue: Exchange{
			Statement: SpeechLine{Topic: "safeword", Intent: closeIntent},
		}}})
		if len(b.Closes) > 0 {
			t.Fatal("a safeword did not end the evening", seed)
		}
		ended++
	}
	if ended == 0 {
		t.Fatal("no evening to stop")
	}
}

func TestAChildIsLeftOutOfAgreedPlay(t *testing.T) {
	saw := false
	for seed := int64(1); seed <= 20; seed++ {
		b := playTown(t, seed)
		for id := range b.Entities {
			if !b.isChild(id) {
				continue
			}
			for _, other := range b.closeGrown() {
				if b.playReady(id, other) || b.playReady(other, id) || len(b.playLines(other, id)) != 0 {
					t.Fatal("a child was offered agreed play", seed, id)
				}
			}
			saw = true
			break
		}
	}
	if !saw {
		t.Fatal("no child")
	}
}

func TestARuledOutKindIsNotAgreed(t *testing.T) {
	b, a, z := findPlayPair(t)
	kind := b.sharedPlay(a, z)
	b.changeBond(a, z, func(r *Bond) { r.PlayOut = kind })
	if b.sharedPlay(a, z) == kind {
		// Another shared kind may remain. The ruled-out one must not be chosen.
		if b.sharedPlay(a, z) == kind {
			t.Fatal("a ruled-out kind stayed available")
		}
	}
	b.finishPlayAsk(a, z, true)
	if b.Entities[a].Bonds[z].PlayKind == kind {
		t.Fatal("they agreed to a kind that was ruled out")
	}
}

func TestTownsfolkCanAgreeToPlay(t *testing.T) {
	agreed := 0
	for seed := int64(1); seed <= 30; seed++ {
		b := playTown(t, seed)
		grown := b.closeGrown()
		for i, a := range grown {
			if a == b.playerID() {
				continue
			}
			for _, z := range grown[i+1:] {
				if z == b.playerID() || b.sharedPlay(a, z) == "" || !b.closeFancy(a, z) || !b.closeFancy(z, a) {
					continue
				}
				closePairOn(b, a, z)
				if effect, ok := b.playResident(a, z); ok && effect.kind != "" {
					b.applyPlay(Event{ActorID: effect.entityID, Tick: b.now, Payload: effect.payload})
					if effect.payload.Dialogue.Delivery == "pending" {
						continue
					}
					if b.playAgreed(a, z) || b.Entities[z].Bonds[a].PlayNo != 0 {
						agreed++
					}
				}
				break
			}
		}
	}
	if agreed == 0 {
		t.Fatal("townsfolk never agreed or refused")
	}
}

func TestCareFollowsAnAgreedEvening(t *testing.T) {
	b, a, z := findPlayPair(t)
	b.finishPlayAsk(a, z, true)
	b.Closes = []CloseScene{{A: a, Z: z, Tick: b.now}}
	b.endClose(a, z, "close")
	b.playCare(a, z)
	if b.Entities[a].Pleased == 0 || b.Entities[z].Pleased == 0 {
		t.Fatal("care did not follow")
	}
}
