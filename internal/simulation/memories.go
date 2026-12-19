// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
)

// Kept memories (docs/plans/inner-life.md, step 6). What people feel about
// what happens stays with them:
//   - The feeling in the notebook. When someone reacts to something they
//     saw (react.go), their notebook entry for it keeps the feeling and how
//     strong it was.
//   - A few kept memories. A feeling of two steps or more is kept as a
//     memory: who it was about, what happened, the feeling and its strength.
//     A feeling about family or someone they like counts a step stronger.
//     Each person keeps eight at most; something stronger pushes out the
//     faintest, the oldest of the faintest first.
//   - Talking brings it back. Asked what's been on their mind, someone with
//     nothing pressing tells their strongest kept memory, and its feeling
//     comes back a step.
//   - Memories shape people. A memory kept for a week nudges who they are,
//     once: grief leaves them more on edge (Nerves), kindness shown to them
//     makes them warmer (Warm), and a lie found out makes them value honesty
//     more.
//
// Memories are hidden like everything else; profile shows them.
const (
	maxKept      = 8
	keptFrom     = 2 // The weakest feeling kept as a memory.
	maxFelt      = 10
	memoryDeath  = "death"    // Someone died.
	memoryLie    = "lie"      // A rumor someone told them was made up.
	memoryHelp   = "help"     // Someone gave them what they asked for.
	memoryDrawIn = "drawn-in" // Someone drew them into the talk.
)

// Seeded: each draws its own (seeded_number.go).
var (
	keptSettles = seededNumber{"kept settles", 5 * minutesPerDay, 9 * minutesPerDay} // How long a memory is kept before it nudges.
)

var memoryKinds = []string{memoryDeath, memoryLie, memoryHelp, memoryDrawIn, memoryGoal, memoryWed, memoryQuarel}

// KeptMemory is one thing someone keeps with them.
type KeptMemory struct {
	Sequence uint64 // The event remembered.
	Tick     int64
	Kind     string
	About    string // Who it was about.
	Feeling  string
	Strength int    // From 2 to 10.
	Settled  bool   // It has nudged who they are.
	Item     string `json:",omitempty"` // A favour: what they were brought (favour_memories.go).
	Why      string `json:",omitempty"` // And why they'd asked: work or home.
}

func (b *Town) keepsMemories() bool { return true }

// strength is how strongly a reaction is felt: its steps, a step more about
// family or someone liked.
func (b *Town) strength(r reaction) int {
	s := r.steps
	if r.about != "" && r.about != r.who && (b.isFamily(r.who, r.about) || b.likes(r.who, r.about)) {
		s++
	}
	return min(s, maxFelt)
}

// remember records the feeling of a reaction to this event: in the notebook
// entry for it, and as a kept memory if it's strong enough.
func (b *Town) remember(e Event, r reaction) {
	if !b.keepsMemories() || r.recall || r.steps == 0 || b.Entities[r.who].Kind != Actor {
		return
	}
	s := b.strength(r)
	if notes := b.Notebooks[r.who]; len(notes) > 0 {
		if i := slices.IndexFunc(notes, func(n NotebookEntry) bool { return n.SourceSequence == e.Sequence }); i >= 0 && s > notes[i].Strength {
			notes = slices.Clone(notes)
			notes[i].Feeling, notes[i].Strength = r.feeling, s
			b.Notebooks[r.who] = notes // The turn's notebooks map is already its own (coordinator.go).
		}
	}
	if s < keptFrom || r.kind == "" {
		return
	}
	p := b.Entities[r.who]
	m := KeptMemory{Sequence: e.Sequence, Tick: e.Tick, Kind: r.kind, About: r.about, Feeling: r.feeling, Strength: s}
	b.noteFavour(e, &m)
	if len(p.Kept) < maxKept {
		p.Kept = append(slices.Clone(p.Kept), m)
	} else {
		faintest := 0
		for i, k := range p.Kept {
			if k.Strength < p.Kept[faintest].Strength {
				faintest = i
			}
		}
		if s <= p.Kept[faintest].Strength {
			return
		}
		p.Kept = append(slices.Delete(slices.Clone(p.Kept), faintest, faintest+1), m)
	}
	b.Entities[r.who] = p
}

// strongestMemory is someone's strongest kept memory, the newest of equals.
func (b *Town) strongestMemory(id string) (KeptMemory, bool) {
	kept := b.Entities[id].Kept
	if len(kept) == 0 {
		return KeptMemory{}, false
	}
	best := kept[0]
	for _, k := range kept[1:] {
		if k.Strength >= best.Strength {
			best = k
		}
	}
	return best, true
}

// memoryReply is how someone tells a kept memory.
func (b *Town) memoryReply(id string, m KeptMemory) string {
	who := b.theName(m.About)
	switch m.Kind {
	case memoryGoal:
		if g, ok := b.goalOf(id); ok {
			return b.fillPhrase("memory-reply-goal", "I keep thinking about it: "+g.Done, map[string]string{"detail": g.Done})
		}
		return b.phrase("memory-reply-goal-done", "I keep thinking about how it all came right.")
	case memoryDeath:
		return b.fillPhrase("memory-reply-death", "I keep thinking about "+who+". I can't believe they're gone.", map[string]string{"who": who})
	case memoryLie:
		return b.fillPhrase("memory-reply-lie", "I keep thinking about the story "+who+" told me. None of it was true.", map[string]string{"who": who})
	case memoryWed:
		partner := b.namedAs(m.About)
		return b.fillPhrase("memory-reply-wed", "I keep thinking of the day I married "+partner+".", map[string]string{"partner": partner})
	case memoryQuarel:
		return b.fillPhrase("memory-reply-quarrel", "I keep thinking about the falling-out I had with "+who+".", map[string]string{"who": who})
	case memoryHelp:
		if words, ok := b.favourWords(m, who); ok {
			return words // favour_memories.go
		}
		return b.fillPhrase("memory-reply-help", "I keep thinking of the day "+who+" brought me what I'd asked for.", map[string]string{"who": who})
	}
	return b.fillPhrase("memory-reply-default", "I keep thinking of the day "+who+" asked what I thought.", map[string]string{"who": who})
}

// recalled finds the kept memory of this event, or of this time before the story (history.go).
func (b *Town) recalled(id string, sequence uint64, tick int64) (KeptMemory, bool) {
	for _, k := range b.Entities[id].Kept {
		if k.Sequence == sequence && k.Tick == tick {
			return k, true
		}
	}
	return KeptMemory{}, false
}

// advanceMemories lets each memory kept for a week nudge who they are, once.
func (b *Town) advanceMemories(tick int64) {
	if !b.keepsMemories() {
		return
	}
	for _, id := range b.sortedActors() {
		p := b.Entities[id]
		var kept []KeptMemory
		for i, k := range p.Kept {
			if k.Settled || tick-k.Tick < b.minutes(keptSettles) {
				continue
			}
			if kept == nil {
				kept = slices.Clone(p.Kept)
			}
			kept[i].Settled = true
			switch {
			case k.Kind == memoryQuarel:
				nudge(&p.Warm, -1) // A falling-out leaves them pricklier (history.go).
			case k.Feeling == feelLow:
				nudge(&p.Nerves, 1)
			case k.Feeling == feelPleased:
				nudge(&p.Warm, 1)
			case k.Kind == memoryLie:
				if slices.ContainsFunc(b.valueList(), func(v Value) bool { return v.ID == valueHonesty }) {
					p.Values = maps.Clone(p.Values)
					if p.Values == nil {
						p.Values = map[string]int{}
					}
					p.Values[valueHonesty] = clampValue(p.Values[valueHonesty] + 1)
					if p.Values[valueHonesty] == 0 {
						delete(p.Values, valueHonesty)
					}
				}
			}
		}
		if kept != nil {
			p.Kept = kept
			b.Entities[id] = p
		}
	}
}

// nudge moves a trait a step, within 1 to 10, if it's set.
func nudge(trait *int, by int) {
	if *trait != 0 {
		*trait = min(max(*trait+by, 1), 10)
	}
}

// MemoriesOf lists someone's kept memories, for developer tools.
func (b *Town) MemoriesOf(id string) []string {
	var out []string
	for _, k := range b.Entities[id].Kept {
		line := fmt.Sprintf("%s about %s, %s %d", k.Kind, b.theName(k.About), k.Feeling, k.Strength)
		if k.Settled {
			line += ", settled"
		}
		out = append(out, line)
	}
	return out
}

func (b *Town) validKept(id string, e SpatialEntity) error {
	if e.Kept == nil {
		return nil
	}
	if !b.keepsMemories() || e.Kind != Actor || len(e.Kept) == 0 || len(e.Kept) > maxKept {
		return fmt.Errorf("invalid kept memories for %q", id)
	}
	for _, k := range e.Kept {
		if !slices.Contains(memoryKinds, k.Kind) || !slices.Contains([]string{feelPleased, feelIrritated, feelLow, feelEmbarrassed}, k.Feeling) ||
			k.Strength < keptFrom || k.Strength > maxFelt || k.Sequence == 0 && k.Tick >= 0 || k.Tick < 0 && (k.Sequence != 0) || b.Entities[k.About].Kind != Actor || !b.validFavour(k) {
			return fmt.Errorf("invalid kept memory for %q", id)
		}
	}
	return nil
}
