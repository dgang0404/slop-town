// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// The reaction rule (docs/plans/inner-life.md, step 3). One place decides how
// people feel about what happens: reactionsTo takes an event and says who
// feels what, from what happened, their nature and how they feel about the
// people involved. Faces show the feelings as before, and anyone watching
// remembers the face, never the feeling.
//
// From the start, the rule holds the triggers that were already in place:
//   - A question to the table, or a cut-in, that nobody answers embarrasses
//     its speaker. A reply that thanks them pleases them.
//   - Someone drawn into the talk by name is pleased to be included.
//
// Being talked over and hearing complaints keep their own rules (cut_in.go,
// complaint.go), which weigh the whole table.
//
// In a sized town, it adds:
//   - Being helped. Someone given what they asked for is pleased.
//   - A lie found out. Someone who asks a witness and finds that a rumor they
//     were told was made up is irritated, unless they are easygoing.
//   - Bad news. When a death in town is found, everyone feels it: their mood
//     drops a step, two if they liked the person, and to the bottom if they
//     lived with them. Someone calm who didn't like them takes it in their
//     stride. Earlier losses can blunt the shock (hardened.go).
//
// In a sized town, the feelings are remembered (memories.go).

// Feelings a reaction can bring.
const (
	feelPleased     = "pleased"
	feelEmbarrassed = "embarrassed"
	feelIrritated   = "irritated"
	feelLow         = "low" // The mood drops this many steps.
)

// reaction is one person's feeling about one event.
type reaction struct {
	who     string
	feeling string
	steps   int
	ownLine bool   // The speaker's feeling about how their own line was received.
	about   string // Who the feeling is about, for a kept memory (memories.go).
	kind    string // What happened, for a kept memory.
	recall  bool   // A kept memory's feeling coming back as it's told.
}

// reactionsTo is how people react to this event.
func (b *Town) reactionsTo(e Event) []reaction {
	var out []reaction
	if e.Payload.Dialogue.Statement.Intent == "bond" {
		return b.bondReactions(e)
	}
	if telling(e.Payload.Dialogue.Statement.Topic) {
		return b.tellingReactions(e) // telling.go
	}
	if isJoke(e.Payload.Dialogue.Statement) {
		return b.jokeReactions(e)
	}
	if e.Kind == "actors_conversed" {
		x := e.Payload.Dialogue
		out = append(out, b.asideFeelings(e)...)
		if x.Reception != "" {
			feeling := feelPleased
			if x.Reception == "bristled" {
				feeling = feelIrritated
			}
			out = append(out, reaction{who: e.Payload.Target, feeling: feeling, steps: 1, about: e.ActorID})
		}
		if x.Statement.Intent == drawInIntent {
			out = append(out, reaction{who: e.Payload.Target, feeling: feelPleased, steps: 1, about: e.ActorID, kind: memoryDrawIn})
		}
		switch embarrassed, pleased := groupFeelingTrigger(e); {
		case embarrassed:
			if steps := b.embarrassSteps(e.ActorID, e.Sequence); steps > 0 { // Each in their own way (unsettling_ways.go).
				out = append(out, reaction{who: e.ActorID, feeling: feelEmbarrassed, steps: steps, ownLine: true})
			}
		case pleased && b.thanksPleases(e):
			out = append(out, reaction{who: e.ActorID, feeling: feelPleased, steps: 1, ownLine: true})
		}
	}

	switch e.Kind {
	case "item_given":
		if e.Payload.Errand != "" || e.Payload.Reward != "" {
			out = append(out, reaction{who: e.Payload.HolderID, feeling: feelPleased, steps: 1, about: e.ActorID, kind: memoryHelp})
		}
	case "actors_conversed":
		x := e.Payload.Dialogue
		if x.Statement.Intent == "ask_witness" && x.ReplySource == 0 && !b.easygoing(e.ActorID) {
			if account, ok := b.entryAt(e.ActorID, x.Statement.Source); ok && account.Witness != "" {
				if steps := b.irritateSteps(e.ActorID, e.Sequence); steps > 0 {
					out = append(out, reaction{who: e.ActorID, feeling: feelIrritated, steps: steps, about: account.Subject, kind: memoryLie})
				}
			}
		}
		if m, ok := b.recalled(e.Payload.Target, x.Recalled, x.RecalledAt); ok && (x.Recalled != 0 || x.RecalledAt < 0) {
			if steps := b.recallSteps(e.Payload.Target, m); steps > 0 { // By person and memory (recalled_feelings.go).
				out = append(out, reaction{who: e.Payload.Target, feeling: m.Feeling, steps: steps, recall: true})
			}
		}
	case goalReached:
		if b.hasGoals() {
			out = append(out, reaction{who: e.ActorID, feeling: feelPleased, steps: b.goalJoyFor(e.ActorID), about: e.ActorID, kind: memoryGoal})
		}
	case BodyComeAcross: // The one who finds them feels it first (body_found.go).
		victim, home := e.Payload.Target, b.homeOf(e.Payload.Target)
		steps := max(b.deathSteps(e.ActorID, victim, home != nil && home.livesIn(e.ActorID))-b.Entities[e.ActorID].Loss.level(hardened), 1)
		out = append(out, reaction{who: e.ActorID, feeling: feelLow, steps: steps, about: victim, kind: memoryDeath})
	case "body_found":
		victim := e.ActorID
		passed, _ := b.deathOf(victim)
		home := b.homeOf(victim)
		for _, id := range b.sortedActors() {
			p := b.Entities[id]
			if id == victim || p.Dead || id == passed.FoundBy { // Asleep, they wake to the news.
				continue
			}
			steps := b.deathSteps(id, victim, home != nil && home.livesIn(id))
			steps = max(steps-p.Loss.level(hardened), 0)
			if steps > 0 || b.hasLoss() {
				out = append(out, reaction{who: id, feeling: feelLow, steps: steps, about: victim, kind: memoryDeath})
			}
		}
	}
	return out
}

// sortedActors lists everyone who can feel, in a fixed order.
func (b *Town) sortedActors() []string {
	if ids := b.idsOfKind(Actor); len(ids) > 0 {
		return slices.Clone(ids) // A copy: callers may change their list.
	}
	return nil
}

// react applies one reaction and says how the feeling changed.
func (b *Town) react(r reaction) FeltChange {
	p := b.Entities[r.who]
	if p.Kind != Actor {
		return ""
	}
	var felt FeltChange
	if r.kind == memoryDeath {
		p.Pleased, p.PleasedFade = 0, 0 // Nobody smiles at the news of a death, even unmoved (livedin.go).
		if home := b.homeOf(r.about); r.steps > 0 && b.eatsMeals() && p.Mood > 0 && home != nil && home.livesIn(r.who) {
			p.Mood, p.MoodFade = 0, 0 // Living with them, good spirits from a shared breakfast don't soften it (meals.go).
		}
	}
	for range r.steps {
		switch r.feeling {
		case feelPleased:
			felt = feel(&p.Pleased, &p.PleasedFade, &p.Embarrassed, &p.EmbarrassedFade, b.pleasedStepFor(r.who), FeltPleased, FeltMorePleased, FeltEased)
		case feelEmbarrassed:
			felt = b.embarrass(&p, r.who, 1)
		case feelIrritated:
			felt = b.irritate(&p, r.who, 1)
		case feelLow:
			if p.Mood > -maxMood {
				p.Mood--
				p.MoodFade = 0
				if p.Mood != 0 {
					p.MoodFade = b.moodStepFor(r.who, p.Mood) // Each at their own pace (mood_pace.go).
				}
			}
		}
	}
	if r.kind == memoryDeath && b.hasLoss() {
		p.Loss = b.weightedLoss(r.who, p, r.steps)
	}
	b.Entities[r.who] = p
	return felt
}
