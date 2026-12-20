// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// besideEachOther puts two grown people in reach, awake and free, with nobody
// else near, and makes the first a trans woman who trusts the second.
func besideEachOther(t *testing.T, b *Town, id, other string) {
	t.Helper()
	at := b.homeOf(player).Entry
	var beside CellPosition
	for _, step := range []CellPosition{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
		cell := CellPosition{FloorID: at.FloorID, X: at.X + step.X, Y: at.Y + step.Y}
		if b.isFloorCell(cell) {
			beside = cell
		}
	}
	if beside.FloorID == "" {
		t.Fatal("no room beside")
	}
	for who, cell := range map[string]CellPosition{id: at, other: beside} {
		withTraits(b, who, func(e *SpatialEntity) {
			e.Placement, e.Asleep, e.WakeAt, e.PausedUntil, e.BusyWith, e.BusyUntil, e.VisitUntil, e.HeldUntil = Placement{Cell: cell}, false, 0, 0, "", 0, 0, 0
		})
	}
	withTraits(b, id, func(e *SpatialEntity) {
		e.Identity, e.IdentityPhrase, e.Outgoing = "trans woman", "a trans woman", noticeOutOf
		e.Affection, e.Trust = setLevel(e.Affection, other, maxAffection), setLevel(e.Trust, other, maxAffection)
	})
	for _, who := range b.sortedActors() {
		if who != id && who != other && b.Entities[who].Placement.Cell.FloorID == at.FloorID {
			withTraits(b, who, func(e *SpatialEntity) { e.Asleep = true })
		}
	}
}

func someoneWhoTells(t *testing.T, b *Town) string {
	t.Helper()
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); !b.isChild(id) && b.rangeFor("tell-self/never/"+id, 0, 5) != 0 && !b.onShift(id) && !b.related(id, player) {
			return id
		}
	}
	t.Fatal("nobody would tell")
	return ""
}

// They tell the player themselves, once, when trust and a quiet moment allow,
// and the player can thank them.
func TestSomeoneTellsYouThemselves(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 5)
	b := c.town
	id := someoneWhoTells(t, b)
	besideEachOther(t, b, id, player)
	b.now = c.clock.Tick()
	turn := func() spatialEffect { return b.tellingTurn(id, b.now, spatialEffect{}) }
	effect := turn()
	x := effect.payload.Dialogue
	if effect.payload.Target != player || !strings.Contains(x.Words, "a trans woman") || strings.ContainsAny(x.Words, "{}") || x.Reply != "" {
		t.Fatal(effect)
	}

	restore := func(change func(*SpatialEntity)) {
		was := b.Entities[id]
		withTraits(b, id, change)
		if said := turn(); said.kind != "" {
			t.Error("said it all the same:", said.payload.Dialogue.Words)
		}
		b.Entities[id] = was
	}
	restore(func(e *SpatialEntity) { e.Trust = setLevel(e.Trust, player, 0) })
	restore(func(e *SpatialEntity) { e.Affection = setLevel(e.Affection, player, 0) })
	restore(func(e *SpatialEntity) { e.Identity, e.IdentityPhrase = "woman", "a woman" })
	restore(func(e *SpatialEntity) { e.Bonds = map[string]Bond{player: {AtOdds: true}} })

	// Nobody is told while someone else could hear.
	var third string
	for _, who := range b.sortedActors() {
		if who != id && who != player && !b.isChild(who) {
			third = who
		}
	}
	was := b.Entities[third]
	withTraits(b, third, func(e *SpatialEntity) { e.Placement, e.Asleep = b.Entities[player].Placement, false })
	if said := turn(); said.kind != "" || b.outOfEarshot(id, player) {
		t.Error("said in company")
	}
	b.Entities[third] = was

	b.applyTelling(Event{ActorID: id, Tick: b.now, Payload: effect.payload})
	if turn().kind != "" {
		t.Error("told twice")
	}
	thanks := func() bool {
		return slices.ContainsFunc(b.tellingChoices(player, id), func(c DialogueChoice) bool { return c.Line == TellThanksLine })
	}
	if !thanks() {
		t.Fatal("no way to thank them")
	}
	trust := b.Entities[id].Trust[player]
	b.applyTelling(Event{ActorID: player, Tick: b.now, Payload: EventPayload{Target: id, Dialogue: Exchange{Statement: TellThanksLine}}})
	if thanks() || b.Entities[id].Trust[player] < trust {
		t.Error("thanked, and still to thank")
	}
}

// The player can tell someone they know, is answered kindly, and no notebook
// in town holds what was said.
func TestThePlayerCanTellSomeone(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 5)
	b := c.town
	id := someoneWhoTells(t, b)
	besideEachOther(t, b, player, id)
	b.now = c.clock.Tick()
	line := SpeechLine{Intent: "personal", Topic: tellSelf, Tone: "plain"}
	r := c.Submit(player, spatialProposal(c, "tell", ActionSpeak, ActionArgs{Target: id, Speech: line}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "a trans woman") {
		t.Fatal(r.Status, r.Message)
	}
	b = c.town
	if bond := b.Entities[player].Bonds[id]; bond.ToldSelf == 0 || !bond.ToldHeard {
		t.Fatal("not kept", bond)
	}
	for who := range b.Notebooks {
		for _, kept := range b.notebookLines(who) {
			if strings.Contains(kept, "trans") {
				t.Error(who, "wrote down", kept)
			}
		}
	}
	for _, other := range b.sortedActors() {
		for _, choice := range b.socialChoices(id, other) {
			if strings.Contains(choice.Words, "trans") {
				t.Error("passed on:", choice.Words)
			}
		}
	}
	if again := c.Submit(player, spatialProposal(c, "again", ActionSpeak, ActionArgs{Target: id, Speech: line})); again.Status == "accepted" {
		t.Error("told twice")
	}
}

// Some never tell, and the rest need different amounts of trust.
func TestTellingVariesByPerson(t *testing.T) {
	t.Parallel()
	b := townWith(t, 3, TownTown, 0, -1, nil).town
	never, least := 0, map[int]bool{}
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if b.isChild(id) {
			continue
		}
		other := b.TownsfolkID(n%b.townsfolkCount() + 1)
		withTraits(b, id, func(e *SpatialEntity) { e.Affection = setLevel(e.Affection, other, maxAffection) })
		needs := 0
		for trust := maxAffection; trust >= 0; trust-- {
			withTraits(b, id, func(e *SpatialEntity) { e.Trust = setLevel(e.Trust, other, trust) })
			if b.trustsWithThis(id, other) {
				needs = trust
			}
		}
		if needs == 0 {
			never++
		}
		least[needs] = true
	}
	if never == 0 || never > b.townsfolkCount()/2 || len(least) < 5 {
		t.Fatal(never, least)
	}
}
