// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// At the graveside, and afterwards (docs/plans/murder-mystery.md, step 10).
//   - While they wait for the burial, the mourners say a few words to each
//     other. Each has a moment the seed draws, or keeps quiet, and what they
//     say comes from how they grieve and what the dead were to them. The
//     player can say something too, and answers for themselves.
//   - Afterwards the bereaved, and those who were fond of the dead, visit the
//     grave now and then on a day's outing, less often as time goes by.
//   - The grave itself settles: the earth isn't fresh for ever.
const (
	gravesideIntent = "graveside"

	settlesSoonest = 10 // Days until the earth has settled…
	settlesLatest  = 24 // …at most.
)

// closeToDead reports whether someone has lost family or a housemate.
func (b *Town) closeToDead(id, victim string) bool {
	return b.mournsFor(id, victim) || b.isFamily(id, victim)
}

// gravesideLine is something to say to someone beside you at the funeral.
func (b *Town) gravesideLine(speaker, listener string) (SpeechLine, string) {
	p, ok := b.funeralHere(speaker)
	if !ok || b.Entities[listener].Placement.Cell.FloorID != b.funeralPlace(p) {
		return SpeechLine{}, ""
	}
	key := "graveside-fond"
	switch g := b.graveyard(); {
	case b.closeToDead(speaker, p.Victim):
		key = "graveside-" + b.griefWay(speaker)
	case g != nil && g.Worker == speaker:
		key = "graveside-sexton"
	}
	return SpeechLine{Topic: p.Victim, Intent: gravesideIntent, Tone: "warm"}, b.gravesideWords(p, key, speaker, listener)
}

func (b *Town) gravesideReply(listener, speaker string) string {
	p, _ := b.funeralHere(speaker)
	if b.closeToDead(listener, p.Victim) {
		return b.gravesideWords(p, "graveside-reply-"+b.griefWay(listener), listener, speaker)
	}
	return b.gravesideWords(p, "graveside-reply-fond", listener, speaker)
}

func (b *Town) gravesideWords(p Passing, key, id, other string) string {
	return b.lineAt(key, "", map[string]string{"name": b.shortName(p.Victim)}, wordMoment{person: id, key: other, tick: b.now})
}

// gravesideTurn is a mourner's word to someone near them, at their moment.
func (b *Town) gravesideTurn(scope Scope, id string, m Passing, tick int64) (spatialEffect, bool) {
	if tick != m.FuneralTick+int64(b.rangeFor(b.passingKey(m, "graveside/when/"+id), 1, b.number(funeralLength)-1)) {
		return spatialEffect{}, false
	}
	e := b.Entities[id]
	if !b.chance(b.passingKey(m, "graveside/speaks/"+id), 0, noticeOutOf, int64(traitMiddle+e.Outgoing+e.Warm)) {
		return spatialEffect{}, false // Some stand and say nothing.
	}
	view, err := b.sightOf(scope, id)
	if err != nil {
		return spatialEffect{}, false
	}
	var near []string
	for _, other := range b.sortedActors() {
		if other != id && b.Entities[other].aware() && view.hasTarget(other) && b.withinEarshot(other, e.Placement.Cell, conversationReach) {
			near = append(near, other)
		}
	}
	if len(near) == 0 {
		return spatialEffect{}, false
	}
	other := near[seededSample(b.Seed, "graveside/who/"+id, uint64(tick))%uint64(len(near))]
	line, words := b.gravesideLine(id, other)
	if words == "" {
		return spatialEffect{}, false
	}
	x := Exchange{Words: words, Statement: line}
	if other != b.playerID() { // The player answers for themselves.
		x.Reply = b.gravesideReply(other, id)
	}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: other, Dialogue: x},
		message: b.dialogueMessage(x, b.Entities[other].Name), entityID: id, entity: e}, true
}

// visitsGrave reports whether someone means to go to the graveyard today, to
// see the grave of someone they were close to.
func (b *Town) visitsGrave(id string, tick int64) bool {
	return b.graveToVisit(id, tick) != ""
}

// graveToVisit is whose grave someone means to visit today, or "".
func (b *Town) graveToVisit(id string, tick int64) string {
	g := b.graveyard()
	if g == nil || b.isChild(id) || !b.openAt(g, tick) {
		return ""
	}
	for _, p := range b.passings() {
		if p.Buried == 0 || p.Victim == id || townDay(tick) <= townDay(p.Buried) {
			continue
		}
		out := 0 // Of a hundred.
		switch {
		case b.closeToDead(id, p.Victim):
			out = b.rangeFor("grave/visits/"+id, 25, 50)
		case b.likes(id, p.Victim):
			out = b.rangeFor("grave/visits/"+id, 5, 15)
		}
		weeks := int(townDay(tick)-townDay(p.Buried)) / 7
		if out > 0 && b.chance(b.passingKey(p, "grave/today/"+id), uint64(townDay(tick)), 100, int64(max(1, out/(1+weeks)))) {
			return p.Victim
		}
	}
	return ""
}

// graveTurn is a visitor's walk from the gate to the grave.
func (b *Town) graveTurn(id string, e SpatialEntity) (spatialEffect, bool) {
	victim := b.graveToVisit(id, b.now)
	grave, ok := b.Entities[b.graveOf(victim)]
	if victim == "" || !ok || e.Placement.Cell.FloorID != grave.Placement.Cell.FloorID || inReach(e.Placement.Cell, grave.Placement.Cell) {
		return spatialEffect{}, false
	}
	return b.walkUpTo(id, e, grave.Placement.Cell)
}

// settleGrave lets the earth on each grave settle.
func (b *Town) settleGrave(tick int64) {
	if b.ClockMinute(tick) != 0 {
		return
	}
	for _, p := range b.passings() {
		grave, ok := b.Entities[b.graveOf(p.Victim)]
		if p.Buried == 0 || !ok || townDay(tick) != townDay(p.Buried)+int64(b.rangeFor(b.passingKey(p, "grave/settles"), settlesSoonest, settlesLatest)) {
			continue
		}
		name := b.Entities[p.Victim].Name
		grave.CloseDetail = b.fillPhrase("funeral-grave-settled", "settled earth with the first grass on it, and a headstone that reads “"+name+"”", map[string]string{"name": name})
		b.Entities[b.graveOf(p.Victim)] = grave
	}
}

var gravesidePhraseIDs = []string{"graveside-open", "graveside-quiet", "graveside-brisk", "graveside-raw", "graveside-fond", "graveside-sexton",
	"graveside-reply-open", "graveside-reply-quiet", "graveside-reply-brisk", "graveside-reply-raw", "graveside-reply-fond", "funeral-grave-settled"}
