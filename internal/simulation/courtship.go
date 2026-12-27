// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
)

// Couples forming in play (docs/plans/inner-life.md). A partner was only
// set when the town was made, so hoping to find love could never come true.
// Repeated meetings can grow into one-way attraction. Each person's
// willingness depends on liking or unusually strong attraction.
// Walking out is a choice both make. Either can say no. A missed chance is a
// missed chance. The same rules hold for the player and the townsfolk.
const (
	ActionWalkOut ActionKind = "walk_out"

	// How drawn someone must be before they'll act on it is their own: a
	// seeded level in this range, moved by their nature (askLevel).
	drawnAskLeast = 2
	drawnAskMost  = 4
	drawnAskFloor = 2 // Never after a single meeting...
	drawnAskCeil  = 5 // ...and never out of reach for introverted people.
	charmBold     = 7 // At or above this, someone's way with people makes them bolder.
	charmTimid    = 3 // At or below this, less so.
	maxDrawn      = 10
	walkOutIntent = "walk_out"
)

var courtshipPhraseIDs = []string{
	"walk-out-ask", "walk-out-yes", "walk-out-no", "walk-out-did", "walk-out-did-you", "walk-out-seen",
	"walk-out-journal", "observed-walk-out", "fail-walk-out", "walk-out-command-note",
}

// courtshipFree reports whether this grown-up could grow close to someone.
func (b *Town) courtshipFree(id string) bool {
	e := b.Entities[id]
	return e.Kind == Actor && !e.Dead && !b.isChild(id) && e.Partner == "" && !e.Married
}

// growClose is one meeting that may deepen a hidden feeling. At most once a
// day for each pair. A careful person is slower and will not grow toward
// someone who does not like them. An easygoing person is quicker and may
// misjudge. Someone hoping to find love grows more readily.
func (b *Town) growClose(id, other string, day int64) {
	if !b.canFancy(id, other) || b.Entities[id].Bonds[other].RefusedUntil >= day {
		return
	}
	e := b.Entities[id]
	if e.DrawnDay[other] == day || e.DrawnTo[other] >= maxDrawn {
		return
	}
	if b.careful(id) && !b.likes(id, other) && !b.trusts(id, other) {
		return
	}
	chance := 40 + int(seededSample(b.Seed, "close/pace/"+id, 0)%21) // 40 to 60.
	switch {
	case b.careful(id):
		chance = 25 + int(seededSample(b.Seed, "close/careful/"+id, 0)%16) // 25 to 40.
	case b.easygoing(id):
		chance = 55 + int(seededSample(b.Seed, "close/easy/"+id, 0)%26) // 55 to 80.
		if !b.likes(id, other) && !b.chance("close/misjudge/"+id, uint64(day), 100, int64(b.rangeFor("impulse/"+id, 40, 70))) {
			return
		}
	}
	if g, ok := b.hoping(id); ok && g.ID == goalLove {
		chance += b.rangeFor("hope/"+id, 5, 15)
	}
	chance += b.loveShift(id, other, "draw")
	if !b.chance("close/grow/"+id+"/"+other, uint64(day), uint64(100), int64(chance)) {
		e.DrawnDay = setDay(e.DrawnDay, other, day)
		e.DrawnMet = setDay(e.DrawnMet, other, day)
		b.Entities[id] = e
		return
	}
	next := maps.Clone(e.DrawnTo)
	if next == nil {
		next = map[string]int{}
	}
	next[other]++
	e.DrawnTo = next
	e.DrawnDay = setDay(e.DrawnDay, other, day)
	e.DrawnMet = setDay(e.DrawnMet, other, day)
	b.Entities[id] = e
}

// How many days apart before a crush starts to cool: a seeded pace for
// each person, in a range by their nature (owner, 15 December 2026).
var coolAfter = map[string][2]int{"easygoing": {7, 10}, "": {9, 13}, "careful": {12, 16}}

// coolWait is how many days apart this person's crush lasts before it cools.
func (b *Town) coolWait(id string) int {
	nature := ""
	if b.careful(id) {
		nature = "careful"
	} else if b.easygoing(id) {
		nature = "easygoing"
	}
	r := coolAfter[nature]
	return r[0] + int(seededSample(b.Seed, "close/cool/"+id, 0)%uint64(r[1]-r[0]+1))
}

// fadeDrawn lets a feeling that has not been met cool, one step after
// someone's own while apart. Careful people hold on longer. This is its own
// rule, not liking's fade.
func (b *Town) fadeDrawn(tick int64) {
	day := townDay(tick)
	if day < 2 {
		return
	}
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		wait := 0
		if len(e.DrawnTo) > 0 {
			wait = b.coolWait(id)
		}
		if len(e.DrawnTo) > 0 {
			next := maps.Clone(e.DrawnTo)
			changed := false
			for other, n := range next {
				if n < 1 {
					continue
				}
				if day-e.DrawnMet[other] < int64(wait) {
					continue
				}
				if e.DrawnFade[other] == day {
					continue
				}
				next[other] = n - 1
				if next[other] <= 0 {
					delete(next, other)
				}
				changed = true
				e.DrawnFade = setDay(e.DrawnFade, other, day)
			}
			if changed {
				e.DrawnTo = next
				b.Entities[id] = e
			}
		}
		b.maybeDrift(id, day)
	}
}

func (b *Town) maybeDrift(id string, day int64) {
	e := b.Entities[id]
	for _, z := range b.sortedActors() {
		if id == z {
			continue
		}
		r := e.Bonds[z]
		love := z == e.Partner
		if r.LastDate > 0 && day-r.LastDate >= int64(b.coolWait(id)) {
			b.stopDating(id, z)
		}
		if !love && r.Rank == 0 || r.Estranged || r.Separated {
			continue
		}
		them := b.Entities[z]
		if them.Dead || e.Dead {
			continue
		}
		last := max(int64(1), r.Last, them.Bonds[id].Last, r.Since, e.SeenLast[z], them.SeenLast[id])
		if love {
			last = max(last, e.DrawnMet[z], them.DrawnMet[id], e.WalkedDay)
		}
		if day-last < int64(b.rangeFor("apart/"+id, 8, 14)) {
			continue
		}
		if love && (e.DrawnTo[z] > 0 || them.DrawnTo[id] > 0) {
			continue
		}
		if e.Married && love {
			b.separate(id, z, day)
		} else {
			b.endTie(id, z, "drift", day)
		}
	}
}

func (b *Town) readyToWalkOut(id, other string) bool {
	r := b.Entities[id].Bonds[other]
	return r.LastDate > 0 && b.openToDate(id, other, townDay(b.now)) && b.willing(id, other, townDay(b.now))
}

// askLevel is how drawn this person must be before they'll ask someone to
// walk out, or say yes (owner, 15 December 2026: by how outgoing, charming
// and careful they are, never one fixed level). The seed picks a start for
// each person; outgoing, charm and an easygoing nature bring it down, and
// the opposites put it up.
func (b *Town) askLevel(id string) int {
	e := b.Entities[id]
	level := drawnAskLeast + int(seededSample(b.Seed, "close/ask-level/"+id, 0)%(drawnAskMost-drawnAskLeast+1))
	switch {
	case e.Outgoing >= outgoingLevel:
		level--
	case e.Outgoing > 0 && e.Outgoing <= introvertedLevel:
		level++
	}
	switch {
	case e.Charm >= charmBold:
		level--
	case e.Charm > 0 && e.Charm <= charmTimid:
		level++
	}
	switch {
	case b.easygoing(id):
		level--
	case b.careful(id):
		level++
	}
	return max(drawnAskFloor, min(drawnAskCeil, level-b.moodShift(e)))
}

func (b *Town) acceptsWalkOut(id, other string, day int64) bool {
	if !b.readyToWalkOut(id, other) {
		return false
	}
	e := b.Entities[id]
	hoping := 0
	if g, ok := b.hoping(id); ok && g.ID == goalLove {
		hoping = b.rangeFor("hope/answer/"+id, 2, 4)
	}
	// A first date is easy to say yes to; being a couple takes more, and more
	// time spent together helps (owner, 18 December 2026). They mean their
	// answer for a few days, however often they're asked.
	days := int64(b.rangeFor("close/means/"+id, 3, 6))
	return b.check("close/answer/"+id+"/"+other, uint64(day/days), b.rangeFor("close/target/"+id, 16, 20)+modifier(e.Careful),
		min(e.Bonds[other].Outings, 4),
		min(e.DrawnTo[other], 5), min(e.Affection[other]/2, 4), e.Trust[other]/2, e.Mood, modifier(b.charmNow(b.Entities[other])), hoping)
}

func (b *Town) beginWalkingOut(a, c string, day int64) {
	like := map[string]int{a: b.Entities[a].Affection[c], c: b.Entities[c].Affection[a]}
	b.closeOtherDates(a)
	b.closeOtherDates(c)
	b.date(a, c)
	for _, id := range []string{a, c} {
		other := b.Entities[id].Partner
		e := b.Entities[id]
		if like[id] > e.Affection[other] {
			e.Affection = setLevel(e.Affection, other, like[id])
		}
		e.WalkedDay = max(day, 1)
		e.DrawnMet = setDay(e.DrawnMet, other, max(day, 1))
		b.Entities[id] = e
		b.changeBond(id, other, func(r *Bond) { r.Offer = ""; r.OfferTick = 0; r.Former = false; r.Since = day; r.Last = day })
	}
}

func (b *Town) walkOutNoWords() string {
	return b.phrase("walk-out-no", "I don't think so.")
}

func (b *Town) walkOutDidLine(a, c string) string {
	return b.fillPhrase("walk-out-did", "{who} and {other} start walking out together.",
		map[string]string{"who": b.personName(a), "other": b.personName(c)})
}

// walkOutToldLine is the same, told to one of the two: the player reads
// "You and Rhys Danso", never their own name (owner, 24 December 2026, from
// the talk printouts). Others keep both names (walkOutDidLine).
func (b *Town) walkOutToldLine(a, c string) string {
	if c == b.playerID() {
		a, c = c, a
	}
	if a != b.playerID() {
		return b.walkOutDidLine(a, c)
	}
	return b.fillPhrase("walk-out-did-you", "You and {other} start walking out together.", map[string]string{"other": b.personName(c)})
}

func (b *Town) WalkOutSightLine(a, c string) string {
	return b.fillPhrase("walk-out-seen", "You see {who} and {other} walking out together.",
		map[string]string{"who": b.personName(a), "other": b.personName(c)})
}

func (b *Town) planWalkOut(view Observation, actor SpatialEntity, p Proposal) (spatialEffect, *actionFailure) {
	id, other := view.ObserverID, p.Args.Target
	if other == "" || other == id {
		return spatialEffect{}, b.actionUnavailable("fail-walk-out", "There's nobody here to walk out with.")
	}
	if b.inAnyClose(id) || b.inAnyClose(other) {
		return spatialEffect{}, b.actionUnavailable("fail-walk-out", "There's nobody here to walk out with.")
	}
	if !view.hasTarget(other) || !inReach(actor.Placement.Cell, b.Entities[other].Placement.Cell) {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-walk-out", "There's nobody here to walk out with.")
	}
	if !b.readyToWalkOut(id, other) || !b.Entities[other].aware() {
		return spatialEffect{}, b.actionUnavailable("fail-walk-out", "There's nobody here to walk out with.")
	}
	day := townDay(b.now)
	ask := b.socialLine(id, other, "exclusive")
	if p.Args.Said != "" {
		ask = p.Args.Said
	}
	if other == b.playerID() {
		return b.offer(id, other, DialogueChoice{Line: SpeechLine{Topic: walkOutIntent}, Words: ask}), nil
	}
	if !b.acceptsWalkOut(other, id, day) {
		x := Exchange{Words: ask, Reply: b.socialLine(other, id, "exclusive-no"), Statement: SpeechLine{Topic: other, Intent: walkOutIntent, Tone: "warm"}}
		return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: other, Dialogue: x},
			message: b.dialogueMessage(x, b.Entities[other].Name), entityID: id, entity: actor}, nil
	}

	x := Exchange{Words: ask, Reply: b.socialLine(other, id, "exclusive-yes"), Statement: SpeechLine{Topic: other, Intent: walkOutIntent, Tone: "warm"}}
	return spatialEffect{kind: "walked_out", payload: EventPayload{Target: other, Dialogue: x, Body: b.walkOutDidLine(id, other)},
		message:  b.dialogueMessage(x, b.Entities[other].Name) + "\n" + b.walkOutToldLine(id, other),
		entityID: id, entity: actor}, nil
}

func (b *Town) courtshipTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if planned.kind != "" || id == b.playerID() || !b.courtshipFree(id) || b.inAnyClose(id) {
		return planned // A private evening is not the moment to ask to walk out.
	}
	e := b.Entities[id]
	if !e.aware() || b.residentBusy(id, tick) || e.HeldUntil > 0 || e.PausedUntil > tick {
		return planned
	}
	day := townDay(tick)
	var ask []string
	for _, other := range b.sortedActors() {
		if other == id || !inReach(e.Placement.Cell, b.Entities[other].Placement.Cell) || (!b.readyToWalkOut(id, other) && !b.canInviteOnDate(id, other)) { // Reach first: it is cheap.
			continue
		}
		if !b.Entities[other].aware() || b.Entities[other].HeldUntil != 0 || b.residentBusy(other, tick) {
			continue
		}
		if !b.readyToWalkOut(id, other) && b.sensesNoHope(id, other) {
			continue // casual.go
		}
		ask = append(ask, other)
	}
	if len(ask) == 0 {
		return planned
	}
	chance := 20 + int(seededSample(b.Seed, "close/ask/"+id, 0)%21) // 20 to 40.
	if g, ok := b.hoping(id); ok && g.ID == goalLove {
		chance *= b.rangeFor("hope/try/"+id, 2, drawnAskMost)
	}
	chance += e.Outgoing + b.charmNow(e) + e.Mood
	if !b.chance("close/try/"+id, uint64(tick), uint64(1000), int64(chance)) {
		return planned
	}
	other := ask[seededSample(b.Seed, "close/who/"+id, uint64(tick))%uint64(len(ask))]
	if r := b.Entities[other].Bonds[id]; other == b.playerID() && r.Offer != "" && townDay(r.OfferTick) == day {
		return planned
	}
	if !b.readyToWalkOut(id, other) {
		return b.personalExchange(id, other, b.invitation(id, other, "casual"))
	}
	if other == b.playerID() {
		return b.offer(id, other, DialogueChoice{Line: SpeechLine{Topic: walkOutIntent}, Words: b.socialLine(id, other, "exclusive")})
	}
	if !b.acceptsWalkOut(other, id, day) {
		x := Exchange{Words: b.socialLine(id, other, "exclusive"), Reply: b.socialLine(other, id, "exclusive-no"), Statement: SpeechLine{Topic: other, Intent: walkOutIntent, Tone: "warm"}}
		return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: other, Dialogue: x},
			message: b.dialogueMessage(x, b.Entities[other].Name), entityID: id, entity: e}
	}

	x := Exchange{Words: b.socialLine(id, other, "exclusive"), Reply: b.socialLine(other, id, "exclusive-yes"), Statement: SpeechLine{Topic: other, Intent: walkOutIntent, Tone: "warm"}}
	return spatialEffect{kind: "walked_out", payload: EventPayload{Target: other, Dialogue: x, Body: b.walkOutDidLine(id, other)},
		message: b.walkOutToldLine(id, other), entityID: id, entity: e}
}

func (b *Town) walkOutLines(speaker, listener string) []DialogueChoice {
	// Only once someone is drawn enough. The typed command is always there;
	// this line must not renumber everyday talk.
	if speaker == listener || !b.readyToWalkOut(speaker, listener) || b.inAnyClose(speaker) || b.inAnyClose(listener) {
		return nil
	}
	return []DialogueChoice{{
		Line:  SpeechLine{Topic: listener, Intent: walkOutIntent, Tone: "warm"},
		Words: b.socialLine(speaker, listener, "exclusive"),
	}}
}

func (b *Town) validDrawn(id string, e SpatialEntity) error {
	if len(e.DrawnTo) == 0 && len(e.DrawnDay) == 0 && len(e.DrawnMet) == 0 && len(e.DrawnFade) == 0 && e.WalkedDay == 0 {
		return nil
	}
	if e.Kind != Actor || e.WalkedDay < 0 || e.WalkedDay != 0 && e.Partner == "" {
		return fmt.Errorf("invalid closeness for %q", id)
	}
	check := func(m map[string]int, days map[string]int64, levels bool) error {
		for who, n := range m {
			if b.Entities[who].Kind != Actor || who == id || b.isChild(id) || b.isChild(who) || !b.matchesAttraction(id, who) || levels && (n < 1 || n > maxDrawn) {
				return fmt.Errorf("invalid closeness for %q", id)
			}
		}
		for who, day := range days {
			if b.Entities[who].Kind != Actor || day < 1 {
				return fmt.Errorf("invalid closeness for %q", id)
			}
		}
		return nil
	}
	if err := check(e.DrawnTo, e.DrawnDay, true); err != nil {
		return err
	}
	if err := check(nil, e.DrawnMet, false); err != nil {
		return err
	}
	return check(nil, e.DrawnFade, false)
}
