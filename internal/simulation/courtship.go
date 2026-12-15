// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
)

// Couples forming in play (docs/plans/inner-life.md). A partner was only
// set when the town was made, so hoping to find love could never come true.
// Two unattached grown-ups can grow close when they keep meeting. Walking
// out still needs liking on both sides. The feeling is one-way and hidden.
// Walking out is a choice both make. Either can say no. A missed chance is a
// missed chance. The same rules hold for the player and the townsfolk.
const (
	ActionWalkOut ActionKind = "walk_out"

	drawnAsk      = 3 // Drawn to someone this much before either will ask. Placeholder.
	maxDrawn      = 10
	walkOutIntent = "walk_out"
)

var courtshipPhraseIDs = []string{
	"walk-out-ask", "walk-out-yes", "walk-out-no", "walk-out-did", "walk-out-seen",
	"walk-out-journal", "observed-walk-out", "fail-walk-out", "walk-out-command-note",
}

// courtshipFree reports whether this grown-up could grow close to someone.
func (b *Town) courtshipFree(id string) bool {
	e := b.Entities[id]
	return b.sized() && e.Kind == Actor && !e.Dead && !b.isChild(id) && e.Partner == "" && !e.Married && len(e.Parents) == 0 &&
		(b.isTownsfolk(id) || id == b.playerID())
}

// growClose is one meeting that may deepen a hidden feeling. At most once a
// day for each pair. A careful person is slower and will not grow toward
// someone who does not like them. An easygoing person is quicker and may
// misjudge. Someone hoping to find love grows more readily.
func (b *Town) growClose(id, other string, day int64) {
	if !b.courtshipFree(id) || !b.courtshipFree(other) || id == other || b.isFamily(id, other) {
		return
	}
	e := b.Entities[id]
	if e.DrawnDay[other] == day || e.DrawnTo[other] >= maxDrawn {
		return
	}
	if b.careful(id) && !b.likes(other, id) {
		return
	}
	chance := 40 + int(seededSample(b.Seed, "close/pace/"+id, 0)%21) // 40 to 60.
	switch {
	case b.careful(id):
		chance = 25 + int(seededSample(b.Seed, "close/careful/"+id, 0)%16) // 25 to 40.
	case b.easygoing(id):
		chance = 55 + int(seededSample(b.Seed, "close/easy/"+id, 0)%26) // 55 to 80.
		if !b.likes(other, id) && seededSample(b.Seed, "close/misjudge/"+id, uint64(day))%100 >= 18 {
			return
		}
	}
	if g, ok := b.hoping(id); ok && g.ID == goalLove {
		chance += 25
	}
	if int(seededSample(b.Seed, "close/grow/"+id+"/"+other, uint64(day))%100) >= chance {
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

// fadeDrawn lets a feeling that has not been met cool, one step after a few
// days. Careful people hold on longer. This is its own rule, not liking's fade.
func (b *Town) fadeDrawn(tick int64) {
	if !b.sized() {
		return
	}
	day := townDay(tick)
	if day < 2 {
		return
	}
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		wait := 8
		if b.careful(id) {
			wait = 12
		} else if b.easygoing(id) {
			wait = 5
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
	if e.WalkedDay == 0 || e.Married || e.Partner == "" {
		return
	}
	other := e.Partner
	them := b.Entities[other]
	if them.WalkedDay == 0 || them.Married {
		return
	}
	gap := 8 + int(seededSample(b.Seed, "close/drift/"+id, 0)%7) // 8 to 14 days.
	if e.DrawnTo[other] > 0 || them.DrawnTo[id] > 0 {
		return
	}
	last := max(e.DrawnMet[other], them.DrawnMet[id])
	if last != 0 && day-last < int64(gap) {
		return
	}
	e.Partner, e.WalkedDay = "", 0
	them.Partner, them.WalkedDay = "", 0
	b.Entities[id], b.Entities[other] = e, them
}

func (b *Town) readyToWalkOut(id, other string) bool {
	return b.courtshipFree(id) && b.courtshipFree(other) && !b.isFamily(id, other) &&
		b.Entities[id].DrawnTo[other] >= drawnAsk
}

func (b *Town) acceptsWalkOut(id, other string, day int64) bool {
	if !b.readyToWalkOut(id, other) {
		return false
	}
	chance := 55 + int(seededSample(b.Seed, "close/yes/"+id, 0)%21) // 55 to 75.
	switch {
	case b.careful(id):
		chance = 70 + int(seededSample(b.Seed, "close/yes-careful/"+id, 0)%16) // 70 to 85.
	case b.easygoing(id):
		chance = 40 + int(seededSample(b.Seed, "close/yes-easy/"+id, 0)%21) // 40 to 60.
	}
	if b.likes(id, other) {
		chance += 10
	}
	if g, ok := b.hoping(id); ok && g.ID == goalLove {
		chance += 15
	}
	return int(seededSample(b.Seed, "close/answer/"+id+"/"+other, uint64(day))%100) < chance
}

func (b *Town) beginWalkingOut(a, c string, day int64) {
	like := map[string]int{a: b.Entities[a].Affection[c], c: b.Entities[c].Affection[a]}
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
	}
}

func (b *Town) walkOutAskWords() string {
	return b.phrase("walk-out-ask", "Would you walk out with me?")
}

func (b *Town) walkOutYesWords() string {
	return b.phrase("walk-out-yes", "Yes. I'd like that.")
}

func (b *Town) walkOutNoWords() string {
	return b.phrase("walk-out-no", "I don't think so.")
}

func (b *Town) walkOutDidLine(a, c string) string {
	return b.fillPhrase("walk-out-did", "{who} and {other} start walking out together.",
		map[string]string{"who": b.personName(a), "other": b.personName(c)})
}

func (b *Town) WalkOutSightLine(a, c string) string {
	return b.fillPhrase("walk-out-seen", "You see {who} and {other} walking out together.",
		map[string]string{"who": b.personName(a), "other": b.personName(c)})
}

func (b *Town) planWalkOut(view Observation, actor SpatialEntity, p Proposal) (spatialEffect, *actionFailure) {
	id, other := view.ObserverID, p.Args.Target
	if !b.sized() || other == "" || other == id {
		return spatialEffect{}, b.actionUnavailable("fail-walk-out", "There's nobody here to walk out with.")
	}
	if !view.hasTarget(other) || !inReach(actor.Placement.Cell, b.Entities[other].Placement.Cell) {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-walk-out", "There's nobody here to walk out with.")
	}
	if !b.courtshipFree(id) || !b.courtshipFree(other) || b.isFamily(id, other) {
		return spatialEffect{}, b.actionUnavailable("fail-walk-out", "There's nobody here to walk out with.")
	}
	day := townDay(b.now)
	ask := b.walkOutAskWords()
	if p.Args.Said != "" {
		ask = p.Args.Said
	}
	if !b.acceptsWalkOut(other, id, day) {
		x := Exchange{Words: ask, Reply: b.walkOutNoWords(), Statement: SpeechLine{Topic: other, Intent: walkOutIntent, Tone: "warm"}}
		return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: other, Dialogue: x},
			message: b.dialogueMessage(x, b.Entities[other].Name), entityID: id, entity: actor}, nil
	}
	b.beginWalkingOut(id, other, day)
	actor = b.Entities[id]
	x := Exchange{Words: ask, Reply: b.walkOutYesWords(), Statement: SpeechLine{Topic: other, Intent: walkOutIntent, Tone: "warm"}}
	return spatialEffect{kind: "walked_out", payload: EventPayload{Target: other, Dialogue: x, Body: b.walkOutDidLine(id, other)},
		message:  b.dialogueMessage(x, b.Entities[other].Name) + "\n" + b.walkOutDidLine(id, other),
		entityID: id, entity: actor}, nil
}

func (b *Town) courtshipTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if planned.kind != "" || !b.sized() || !b.isTownsfolk(id) || !b.courtshipFree(id) {
		return planned
	}
	e := b.Entities[id]
	if !e.aware() || b.residentBusy(id, tick) || e.HeldUntil > 0 || e.PausedUntil > tick {
		return planned
	}
	day := townDay(tick)
	var ask []string
	for _, other := range b.sortedActors() {
		if other == id || !b.readyToWalkOut(id, other) || !inReach(e.Placement.Cell, b.Entities[other].Placement.Cell) {
			continue
		}
		if !b.Entities[other].aware() {
			continue
		}
		ask = append(ask, other)
	}
	if len(ask) == 0 {
		return planned
	}
	chance := 20 + int(seededSample(b.Seed, "close/ask/"+id, 0)%21) // 20 to 40.
	if g, ok := b.hoping(id); ok && g.ID == goalLove {
		chance *= 3
	}
	if int(seededSample(b.Seed, "close/try/"+id, uint64(tick))%1000) >= chance {
		return planned
	}
	other := ask[seededSample(b.Seed, "close/who/"+id, uint64(tick))%uint64(len(ask))]
	if other == b.playerID() {
		return planned // The player asks in their own words.
	}
	if !b.acceptsWalkOut(other, id, day) {
		x := Exchange{Words: b.walkOutAskWords(), Reply: b.walkOutNoWords(), Statement: SpeechLine{Topic: other, Intent: walkOutIntent, Tone: "warm"}}
		return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: other, Dialogue: x},
			message: b.dialogueMessage(x, b.Entities[other].Name), entityID: id, entity: e}
	}
	b.beginWalkingOut(id, other, day)
	e = b.Entities[id]
	x := Exchange{Words: b.walkOutAskWords(), Reply: b.walkOutYesWords(), Statement: SpeechLine{Topic: other, Intent: walkOutIntent, Tone: "warm"}}
	return spatialEffect{kind: "walked_out", payload: EventPayload{Target: other, Dialogue: x, Body: b.walkOutDidLine(id, other)},
		message: b.walkOutDidLine(id, other), entityID: id, entity: e}
}

func (b *Town) walkOutLines(speaker, listener string) []DialogueChoice {
	// Only once someone is drawn enough. The typed command is always there;
	// this line must not renumber everyday talk.
	if !b.sized() || speaker == listener || !b.readyToWalkOut(speaker, listener) {
		return nil
	}
	return []DialogueChoice{{
		Line:  SpeechLine{Topic: listener, Intent: walkOutIntent, Tone: "warm"},
		Words: b.walkOutAskWords(),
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
			if b.Entities[who].Kind != Actor || who == id || levels && (n < 1 || n > maxDrawn) {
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
