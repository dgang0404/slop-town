// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
)

// Playing in the street (docs/plans/sound.md; owner, 28 December 2026: "tips from
// people who like it, others join in, people complain, people dance"). Whoever's in
// earshot of music played out of doors, or somewhere people sit, makes up their own
// mind about it, once for each set of pieces: by their nature, how it's going, whether
// they like whoever's playing, and the hour. The same whoever plays: the player, or a
// townsperson who takes their instrument about with them.

const (
	buskMoment = "busk_moment" // By a listener, its Target whoever's playing and its Verdict what they do.
	buskOver   = "busk_over"   // By whoever played, its Delta what they were given, after tax.

	buskDance   = "dance"
	buskJoin    = "join"
	buskGrumble = "grumble"
	buskTip     = "tip"
)

// Seeded: each draws its own (seeded_number.go), out of a hundred unless it says.
var (
	buskDances   = seededNumber{"dances to music", 2, 10}
	buskJoins    = seededNumber{"joins in with music", 2, 10}
	buskGrumbles = seededNumber{"grumbles at music", 1, 6}
	buskHobby    = seededNumber{"music or dancing is theirs", 25, 45} // More likely, for whoever's hobby it is.
	buskNight    = seededNumber{"grumbles late", 30, 60}
	buskSetGap   = seededNumber{"minutes between pieces", 6, 12} // Longer than this, and it's a new set.
	buskKeen     = seededNumber{"busks today", 6, 25}
	buskSet      = seededNumber{"pieces in a set", 2, 4}
	buskFrom     = seededNumber{"busks from, in minutes", 11 * 60, 17 * 60}
	buskCarries  = seededNumber{"takes their instrument about", 20, 50}
)

var buskPhraseIDs = []string{"busk-dance", "busk-join", "busk-grumble", "busk-tip", "busk-over", "busk-over-none"}

// buskable is whether playing here is playing to people: out of doors, or somewhere
// they sit.
func (b *Town) buskable(at CellPosition) bool {
	bz := b.businessAt(at)
	return b.outdoors(at) || bz != nil && (bz.Kind == villageHallKind || slices.Contains(tableKinds, bz.Kind))
}

// lateForMusic is when people are in bed, or would like to be.
func (b *Town) lateForMusic(tick int64) bool {
	minute := b.ClockMinute(tick)
	return minute >= 22*60 || minute < 7*60
}

// carryOnSet has a new piece go on with the set before it, in the same place and soon
// enough: whoever's had their say about it doesn't have it again.
func (b *Town) carryOnSet(id string, was, now *Performance) {
	if was != nil && was.At == now.At && now.From-was.Until <= int64(b.numberOf(id, buskSetGap)) {
		now.Set, now.Heard = was.Set+1, was.Heard
		if !was.Counted {
			now.Taken = was.Taken // Told together, at the end of this one.
		}
	}
}

// buskRounds is everyone in earshot of somebody playing making up their minds, and
// the end of each piece. Called each minute (changes.go).
func (b *Town) buskRounds(tick int64) {
	for _, id := range b.idsOfKind(Actor) {
		b.playedOut(id, tick) // playing_together.go
		b.joinsIn(id, tick)
		if p := b.Entities[id].Playing; p == nil || p.Counted || tick <= p.From || !b.buskable(p.At) {
			continue
		}
		p, over := b.performing(id, tick)
		if p == nil || over {
			b.countTakings(id)
			continue
		}
		for _, other := range b.idsOfKind(Actor) {
			e := b.Entities[other]
			if other == id || other == b.playerID() || !e.aware() || e.Placement.Cell.FloorID != p.At.FloorID || slices.Contains(p.Heard, other) || p.has(other) ||
				!b.soundReaches(p.At, e.Placement.Cell, playingCarries) {
				continue
			}
			b.hearsBusker(other, id, tick)
			p = b.Entities[id].Playing
		}
	}
}

// hearsBusker is what one listener makes of it.
func (b *Town) hearsBusker(id, player string, tick int64) {
	e, by := b.Entities[id], b.Entities[player]
	p := *by.Playing // A copy: a staged town shares it.
	p.Heard = append(slices.Clone(p.Heard), id)
	by.Playing = &p
	b.Entities[player] = by

	hobby := func(kind string) int {
		if slices.ContainsFunc(e.Hobbies, func(h Hobby) bool { return h.Kind == kind }) {
			return b.numberOf(id, buskHobby)
		}
		return 0
	}
	chance := func(key string, n int) bool {
		return n > 0 && b.chance("busk/"+key+"/"+id, uint64(p.From), 100, int64(n))
	}
	late, fond, lively := b.lateForMusic(tick), e.Affection[player], modifier(e.Outgoing)
	grumble := b.numberOf(id, buskGrumbles) + p.rough()/2 - 2*fond
	if late {
		grumble += b.numberOf(id, buskNight)
	}
	if b.prickly(id) {
		grumble *= 2
	}
	did := ""
	switch {
	case chance("grumble", grumble):
		did = buskGrumble
	case late || p.rough() >= badSlip:
	case chance("dance", b.numberOf(id, buskDances)+hobby("dancing")+2*lively+fond-p.rough()/4):
		did = buskDance
	case chance("join", b.numberOf(id, buskJoins)+hobby("music")+2*lively+fond-p.rough()/4):
		did = buskJoin
	}
	switch did {
	case buskGrumble:
		b.irritate(&e, id, 1)
		b.embarrass(&by, player, 1)
		b.Entities[id], b.Entities[player] = e, by
	case buskDance, buskJoin:
		feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, b.pleasedStepFor(id), FeltPleased, FeltMorePleased, FeltEased)
		feel(&by.Pleased, &by.PleasedFade, &by.Embarrassed, &by.EmbarrassedFade, b.pleasedStepFor(player), FeltPleased, FeltMorePleased, FeltEased)
		b.Entities[id], b.Entities[player] = e, by
		b.warmTo(id, player)
	}
	if did != "" {
		b.note(id, buskMoment, EventPayload{Target: player, Verdict: did})
	}
	known := 0
	if b.bandHeard(id, &p) {
		known = bandKnownBonus // Oh, it's them (bands.go).
	}
	if did != buskGrumble && !b.isChild(id) {
		b.tipsBusker(id, player, known, tick)
	}
}

// tipsBusker is a coin or two in the case, from what a listener can spare.
func (b *Town) tipsBusker(id, player string, known int, tick int64) {
	e, by := b.Entities[id], b.Entities[player]
	skill := 0
	for _, h := range by.Hobbies {
		if h.Kind == "music" {
			skill = h.Skill
		}
	}
	if !b.chance("busk/tips/"+id, uint64(by.Playing.From), 100, int64(max(0, b.numberOf(id, tipsAnyway)+skillTips*skill+2*e.Affection[player]+known-by.Playing.rough()/2))) {
		return
	}
	tip := b.coinsBetween("busk/tip/"+id, uint64(tick), 1, 2)
	if tip <= 0 || e.Money-tip < b.moneyKeptBack(id) {
		return
	}
	e.Money -= tip
	b.Entities[id] = e
	was := by.Money
	b.pay(player, &tip, tip) // Taxed, like any income.
	by = b.Entities[player]
	p := *by.Playing
	first := p.Taken == 0
	p.Taken += by.Money - was
	by.Playing = &p
	b.Entities[player] = by
	if first {
		b.note(id, buskMoment, EventPayload{Target: player, Verdict: buskTip})
	}
}

// countTakings is the end of a piece: what's in the case, and it can be tipped for.
func (b *Town) countTakings(id string) {
	e := b.Entities[id]
	p := *e.Playing
	p.Counted = true
	e.Playing = &p
	each, took := b.shareTakings(&p, &e), p.Taken
	b.Entities[id] = e
	b.Shown = &Shown{Lead: id, Tick: b.now, Earned: p.Taken}
	shared := ""
	if each > 0 {
		shared = b.amount(each)
	}
	b.note(id, buskOver, EventPayload{Delta: took - each*int64(len(p.With)), Body: shared, Value: uint64(len(p.Heard))})
}

// buskLine is what somebody finds out about it: whoever's playing, and whoever's there.
func (b *Town) buskLine(viewer string, event Event, sees bool) string {
	switch {
	case event.Kind == buskOver && event.ActorID == viewer && event.Payload.Body != "":
		return b.fillPhrase("together-shared", "Shared out, it's {amount} each, after tax.", map[string]string{"amount": event.Payload.Body})
	case event.Kind == buskOver && event.ActorID == viewer && event.Payload.Delta > 0:
		return b.fillPhrase("busk-over", "There's {amount} in the case, after tax.", map[string]string{"amount": b.amount(event.Payload.Delta)})
	case event.Kind == buskOver && event.ActorID == viewer && event.Payload.Value > 0:
		return b.phrase("busk-over-none", "Nobody's left anything this time.")
	case event.Kind != buskMoment || !sees || event.ActorID == viewer:
		return ""
	}
	who := b.theName(event.ActorID)
	return b.fillPhrase("busk-"+event.Payload.Verdict, "{Name} listens for a while.", map[string]string{"name": who, "Name": capitalize(who)})
}

// buskTurn is a townsperson with their instrument about them, out with time on their
// hands, playing a few pieces to whoever's there.
func (b *Town) buskTurn(scope Scope, id string, tick int64, planned spatialEffect) spatialEffect {
	if planned.kind == "" && b.Entities[id].aware() {
		if effect, ok := b.startsBands(scope, id, tick); ok {
			return effect // bands.go
		}
	}
	if together := b.togetherTurn(scope, id, tick, planned); together.kind != planned.kind {
		return together
	}
	e := b.Entities[id]
	if planned.kind != "" || len(e.Sheets) == 0 || !e.aware() || e.HeldUntil > 0 || b.lateForMusic(tick) || !b.outdoors(e.Placement.Cell) || b.residentBusy(id, tick) || b.onShift(id) {
		return planned
	}
	day := townDay(tick)
	if from := int64(b.numberOf(id, buskFrom)); b.ClockMinute(tick) < from || !b.chance("busk/today/"+id, uint64(day), 100, int64(b.numberOf(id, buskKeen)+2*modifier(e.Outgoing))) {
		return planned
	}
	if p := e.Playing; p != nil && townDay(p.From) == day && b.buskable(p.At) && (p.Set+1 >= b.numberOf(id, buskSet) || p.At != e.Placement.Cell) {
		return planned // They've done their set.
	}
	if effect, ok := b.asksToPlay(scope, id, tick); ok {
		return effect // Somebody else about with something to play (playing_together.go).
	}
	piece, ok := b.pieceAlone(id, "busk/piece/"+id, uint64(tick))
	if !ok {
		return planned
	}
	if ref, ok := b.instrumentFor(id, b.sheetNamed(id, piece)); !ok || b.Entities[ref].Placement.HolderID != id {
		return planned
	}
	effect, failure := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionPlayPiece, Args: ActionArgs{Body: piece}})
	if failure != nil {
		return planned
	}
	return effect
}

// takesItAbout is whether a townsperson keeps a light instrument by them, out and about.
func (b *Town) takesItAbout(id, instrument string) bool {
	heavy := instrumentWeights[instrument]
	return id != b.playerID() && b.brings(id, instrument) && heavy <= instrumentWeights["guitar"] &&
		b.chance("busk/carries/"+id, 0, 100, int64(b.numberOf(id, buskCarries)+4*modifier(b.Entities[id].Outgoing)))
}
