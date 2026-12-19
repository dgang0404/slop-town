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
func (b *Town) closeToDead(id string) bool {
	victim := b.Mystery.Victim
	return b.mourns(id) != "" || b.isFamily(id, victim)
}

// gravesideLine is something to say to someone beside you at the funeral.
func (b *Town) gravesideLine(speaker, listener string) (SpeechLine, string) {
	if !b.funeralOn(b.now) {
		return SpeechLine{}, ""
	}
	place := b.funeralPlace()
	if b.Entities[speaker].Placement.Cell.FloorID != place || b.Entities[listener].Placement.Cell.FloorID != place {
		return SpeechLine{}, ""
	}
	key := "graveside-fond"
	switch g := b.graveyard(); {
	case b.closeToDead(speaker):
		key = "graveside-" + b.griefWay(speaker)
	case g != nil && g.Worker == speaker:
		key = "graveside-sexton"
	}
	return SpeechLine{Topic: b.Mystery.Victim, Intent: gravesideIntent, Tone: "warm"}, b.gravesideWords(key, speaker, listener)
}

func (b *Town) gravesideReply(listener, speaker string) string {
	if b.closeToDead(listener) {
		return b.gravesideWords("graveside-reply-"+b.griefWay(listener), listener, speaker)
	}
	return b.gravesideWords("graveside-reply-fond", listener, speaker)
}

func (b *Town) gravesideWords(key, id, other string) string {
	return b.lineAt(key, "", map[string]string{"name": b.shortName(b.Mystery.Victim)}, wordMoment{person: id, key: other, tick: b.now})
}

// gravesideTurn is a mourner's word to someone near them, at their moment.
func (b *Town) gravesideTurn(scope Scope, id string, tick int64) (spatialEffect, bool) {
	m := b.Mystery
	if tick != m.FuneralTick+int64(b.rangeFor("graveside/when/"+id, 1, b.number(funeralLength)-1)) {
		return spatialEffect{}, false
	}
	e := b.Entities[id]
	if !b.chance("graveside/speaks/"+id, 0, noticeOutOf, int64(traitMiddle+e.Outgoing+e.Warm)) {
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

// visitsGrave reports whether someone means to go to the grave today.
func (b *Town) visitsGrave(id string, tick int64) bool {
	m, g := b.Mystery, b.graveyard()
	if m == nil || m.Buried == 0 || g == nil || b.isChild(id) || townDay(tick) <= townDay(m.Buried) || !b.openAt(g, tick) {
		return false
	}
	out := 0 // Of a hundred.
	switch {
	case b.closeToDead(id):
		out = b.rangeFor("grave/visits/"+id, 25, 50)
	case b.likes(id, m.Victim):
		out = b.rangeFor("grave/visits/"+id, 5, 15)
	}
	weeks := int(townDay(tick)-townDay(m.Buried)) / 7
	return out > 0 && b.chance("grave/today/"+id, uint64(townDay(tick)), 100, int64(max(1, out/(1+weeks))))
}

// graveTurn is a visitor's walk from the gate to the grave.
func (b *Town) graveTurn(id string, e SpatialEntity) (spatialEffect, bool) {
	grave, ok := b.Entities[b.graveID()]
	if !ok || e.Placement.Cell.FloorID != grave.Placement.Cell.FloorID || inReach(e.Placement.Cell, grave.Placement.Cell) {
		return spatialEffect{}, false
	}
	return b.walkUpTo(id, e, grave.Placement.Cell)
}

// settleGrave lets the earth on the grave settle.
func (b *Town) settleGrave(tick int64) {
	m := b.Mystery
	if m == nil || m.Buried == 0 || b.ClockMinute(tick) != 0 ||
		townDay(tick) != townDay(m.Buried)+int64(b.rangeFor("grave/settles", settlesSoonest, settlesLatest)) {
		return
	}
	grave, ok := b.Entities[b.graveID()]
	if !ok {
		return
	}
	name := b.Entities[m.Victim].Name
	grave.CloseDetail = b.fillPhrase("funeral-grave-settled", "settled earth with the first grass on it, and a headstone that reads “"+name+"”", map[string]string{"name": name})
	b.Entities[b.graveID()] = grave
}

var gravesidePhraseIDs = []string{"graveside-open", "graveside-quiet", "graveside-brisk", "graveside-raw", "graveside-fond", "graveside-sexton",
	"graveside-reply-open", "graveside-reply-quiet", "graveside-reply-brisk", "graveside-reply-raw", "graveside-reply-fond", "funeral-grave-settled"}
