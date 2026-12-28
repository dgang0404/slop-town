// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
)

// Putting a breakage right (the owner's answers, 27 December 2026: "saying
// sorry, paying or getting it mended puts it right"). Whoever minded a thing of
// theirs being broken keeps it in mind: what it was, who broke it, and what it
// would cost. Whoever broke it can say sorry, which some take at once and some
// want a day for, by their nature; or pay for it, which always settles it; or
// have it mended (condition.go). The same for anyone.
const (
	brokeSorryIntent = "broke_sorry"
	brokePayIntent   = "broke_pay"
)

// Breakage is one thing of somebody's that was broken, and not put right yet.
type Breakage struct {
	By    string `json:"by"`
	Name  string `json:"name"`
	Cost  int64  `json:"cost,omitempty"`
	Sorry int64  `json:"sorry,omitempty"` // The day a sorry was last turned down.
}

var brokeSorryIDs = []string{"broke-sorry", "broke-sorry-taken", "broke-sorry-later", "broke-pay", "broke-pay-taken"}

// keepBreakage keeps, or with nil lets go of, a breakage on its owner.
func (b *Town) keepBreakage(owner, item string, x *Breakage) {
	e := b.Entities[owner]
	next := maps.Clone(e.Breakages)
	if x == nil {
		delete(next, item)
	} else {
		if next == nil {
			next = map[string]Breakage{}
		}
		next[item] = *x
	}
	if len(next) == 0 {
		next = nil
	}
	e.Breakages = next
	b.Entities[owner] = e
}

// breakageBy is the first thing of the owner's that this person broke.
func (b *Town) breakageBy(owner, by string) (string, Breakage, bool) {
	kept := b.Entities[owner].Breakages
	for _, item := range slices.Sorted(maps.Keys(kept)) {
		if kept[item].By == by {
			return item, kept[item], true
		}
	}
	return "", Breakage{}, false
}

// breakageLines are saying sorry for a thing broken, once a day till it's
// taken, and offering to pay for it.
func (b *Town) breakageLines(speaker, listener string) []DialogueChoice {
	_, x, ok := b.breakageBy(listener, speaker)
	if !ok {
		return nil
	}
	vars := map[string]string{"thing": x.Name, "price": b.amount(x.Cost)}
	var out []DialogueChoice
	if x.Sorry != townDay(b.now) {
		out = append(out, DialogueChoice{Line: SpeechLine{Topic: "broke", Intent: brokeSorryIntent, Tone: "warm"}, Words: b.fillPhrase("broke-sorry", "I'm sorry about the {thing}.", vars)})
	}
	if x.Cost > 0 && b.Entities[speaker].Money >= x.Cost {
		out = append(out, DialogueChoice{Line: SpeechLine{Topic: "broke", Intent: brokePayIntent, Tone: "warm"}, Words: b.fillPhrase("broke-pay", "Let me pay for the {thing}. Would {price} cover it?", vars)})
	}
	return out
}

// takesSorry is whether they take a sorry for it today, by their warmth.
func (b *Town) takesSorry(owner, item string) bool {
	return b.check("broke/sorry/"+owner+"/"+item, uint64(townDay(b.now)), mindEven, modifier(b.Entities[owner].Warm))
}

// breakageReply is the owner's answer. A thing put right eases them a step.
func (b *Town) breakageReply(speaker, listener string, line SpeechLine) Exchange {
	item, x, ok := b.breakageBy(listener, speaker)
	vars := map[string]string{"thing": x.Name}
	switch {
	case ok && line.Intent == brokePayIntent:
		return Exchange{Statement: line, Smoothed: true, Reply: b.fillPhrase("broke-pay-taken", "That's fair of you. We'll say no more about it.", vars)}
	case !ok || b.takesSorry(listener, item):
		return Exchange{Statement: line, Smoothed: true, Reply: b.fillPhrase("broke-sorry-taken", "It was only a {thing}. Thank you for saying so.", vars)}
	}
	return Exchange{Statement: line, Reply: b.fillPhrase("broke-sorry-later", "I was fond of that {thing}. Give me a day.", vars)}
}

// noteBreakageTalk is what the sorry or the money changes (notebook.go).
func (b *Town) noteBreakageTalk(event Event) {
	said := event.Payload.Dialogue
	speaker, owner := event.ActorID, event.Payload.Target
	if said.Statement.Intent != brokeSorryIntent && said.Statement.Intent != brokePayIntent {
		return
	}
	item, x, ok := b.breakageBy(owner, speaker)
	if !ok {
		return
	}
	if !said.Smoothed {
		x.Sorry = townDay(event.Tick)
		b.keepBreakage(owner, item, &x)
		return
	}
	if said.Statement.Intent == brokePayIntent {
		from, to := b.Entities[speaker], b.Entities[owner]
		if from.Money < x.Cost {
			return
		}
		from.Money -= x.Cost
		to.Money += x.Cost
		b.Entities[speaker], b.Entities[owner] = from, to
		b.keepPokerPurse(speaker, -x.Cost)
		b.keepPokerPurse(owner, x.Cost)
	}
	b.keepBreakage(owner, item, nil)
	b.warmTo(owner, speaker)
}

func (b *Town) validBreakages(id string, e SpatialEntity) error {
	for item, x := range e.Breakages {
		if e.Kind != Actor || x.By == id || b.Entities[x.By].Kind != Actor || x.Name == "" || x.Cost < 0 || x.Sorry < 0 || b.Entities[item].Kind != Item && !b.isPartKey(item) {
			return fmt.Errorf("invalid breakage for %q", id)
		}
	}
	return nil
}
