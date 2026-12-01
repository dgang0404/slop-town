// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// Embarrassed and pleased come from how a group receives what someone says
// (group-talk-feelings.md §3). Each has an intensity from 1 to 3. It stays at
// that intensity until its fade time passes, then drops one step. The same
// trigger again adds a step, and the two cancel each other step for step.
const maxFeeling = 3

// How long each step lasts: under an hour for embarrassment and about an hour
// for being pleased on town time, and one turn on the 24-turn day.
func (b *Bakery) embarrassedStep() int {
	if b.MinuteClock && b.ClockRules >= feelingsOnTownTime {
		return 30
	}
	return 1
}

func (b *Bakery) pleasedStep() int {
	if b.MinuteClock && b.ClockRules >= feelingsOnTownTime {
		return 60
	}
	return 1
}

// FeltChange is how a speaker's feelings changed on the turn a line was received.
type FeltChange string

const (
	FeltEmbarrassed     FeltChange = "embarrassed"      // A new embarrassment.
	FeltMoreEmbarrassed FeltChange = "more_embarrassed" // An embarrassment that grew.
	FeltEased           FeltChange = "eased"            // Being thanked took away a step of embarrassment.
	FeltPleased         FeltChange = "pleased"
	FeltMorePleased     FeltChange = "more_pleased"
	FeltDimmed          FeltChange = "dimmed" // Embarrassment took away a step of being pleased.
	FeltIrritated       FeltChange = "irritated"
	FeltMoreIrritated   FeltChange = "more_irritated"
	FeltWornOn          FeltChange = "worn_on" // Hearing someone complain irritated the listener.
)

var feltLines = map[FeltChange][2]string{
	FeltEmbarrassed:     {"Your face feels warm.", "My face felt warm."},
	FeltMoreEmbarrassed: {"Your face burns.", "My face burned."},
	FeltEased:           {"The warmth leaves your face.", "The warmth left my face."},
	FeltPleased:         {"You feel a small glow of pleasure.", "I felt a small glow of pleasure."},
	FeltMorePleased:     {"The glow of pleasure grows.", "The glow of pleasure grew."},
	FeltDimmed:          {"Your glow of pleasure fades.", "My glow of pleasure faded."},
	FeltIrritated:       {"You want to cut in.", "I wanted to cut in."},
	FeltMoreIrritated:   {"You grit your teeth.", "I gritted my teeth."},
	FeltWornOn:          {"The complaining starts to wear on you.", "The complaining started to wear on me."},
}

// Line is what the character notices on the turn the feeling changes.
func (f FeltChange) Line() string { return feltLines[f][0] }

// Remembered is the same moment in the journal.
func (f FeltChange) Remembered() string { return feltLines[f][1] }

// tableStaysQuiet reports whether nobody at the table answers. When nobody
// knows, the readiest person usually says so; if even they are shy, the
// asker hears silence.
func (b *Bakery) tableStaysQuiet(answerer string, circle []string, x Exchange, blank string) bool {
	return b.ContentVersion >= groupFeelingsVersion && x.Reply == blank && b.readinessIn(answerer, circle) <= introvertedLevel
}

// thanks reports whether a reply thanks the speaker for what they said or did.
func thanks(reply string) bool {
	return strings.HasPrefix(reply, "Thank") || strings.Contains(reply, " Thank")
}

// groupFeelingTrigger is the feeling this line gives its speaker, if any.
func groupFeelingTrigger(e Event) (embarrassed, pleased bool) {
	if e.Kind != "actors_conversed" {
		return false, false
	}
	x := e.Payload.Dialogue
	if (x.Statement.Intent == askTableIntent || x.Statement.Intent == cutInIntent) && x.Reply == "" {
		return true, false
	}
	return false, thanks(x.Reply)
}

// advanceGroupFeelings ages everyone's feelings by one turn, then applies this
// turn's triggers to their speakers and records how each one changed.
func (b *Bakery) advanceGroupFeelings(events []Event) {
	if b.ContentVersion < groupFeelingsVersion {
		return
	}
	for id, actor := range b.Entities {
		if actor.Embarrassed == 0 && actor.Pleased == 0 && actor.Irritated == 0 && actor.HeardComplaints == 0 {
			continue
		}
		fade(&actor.Embarrassed, &actor.EmbarrassedFade, b.embarrassedStepFor(actor))
		fade(&actor.Pleased, &actor.PleasedFade, b.pleasedStep())
		fade(&actor.Irritated, &actor.IrritatedFade, b.irritatedStepFor(actor))
		fade(&actor.HeardComplaints, &actor.HeardComplaintsFade, b.irritatedStepFor(actor))
		b.Entities[id] = actor
	}
	for i, e := range events {
		// Someone drawn into the talk by name is pleased to be included.
		if e.Kind == "actors_conversed" && e.Payload.Dialogue.Statement.Intent == drawInIntent {
			if drawn := b.Entities[e.Payload.Target]; drawn.Kind == Actor {
				feel(&drawn.Pleased, &drawn.PleasedFade, &drawn.Embarrassed, &drawn.EmbarrassedFade, b.pleasedStep(), FeltPleased, FeltMorePleased, FeltEased)
				b.Entities[e.Payload.Target] = drawn
			}
		}
		b.talkedOver(e)
		if by := e.Payload.Dialogue.TalkedOverBy; by != "" && e.Kind == "actors_conversed" {
			events[i].Payload.Felt = b.feelTalkedOver(e.ActorID, by, append(b.tableCircle(), e.ActorID))
			continue
		}
		embarrassed, pleased := groupFeelingTrigger(e)
		if !embarrassed && !pleased {
			continue
		}
		actor := b.Entities[e.ActorID]
		if actor.Kind != Actor {
			continue
		}
		if embarrassed {
			events[i].Payload.Felt = feel(&actor.Embarrassed, &actor.EmbarrassedFade, &actor.Pleased, &actor.PleasedFade, b.embarrassedStepFor(actor),
				FeltEmbarrassed, FeltMoreEmbarrassed, FeltDimmed)
		} else {
			events[i].Payload.Felt = feel(&actor.Pleased, &actor.PleasedFade, &actor.Embarrassed, &actor.EmbarrassedFade, b.pleasedStep(),
				FeltPleased, FeltMorePleased, FeltEased)
		}
		b.Entities[e.ActorID] = actor
	}
	b.advanceComplaints(events)
}

func fade(intensity, left *int, step int) {
	if *intensity == 0 {
		return
	}
	if *left--; *left > 0 {
		return
	}
	if *intensity--; *intensity > 0 {
		*left = step
	} else {
		*left = 0
	}
}

// feel adds a step of one feeling. If its opposite is present, the two cancel
// a step instead.
func feel(intensity, left, opposite, oppositeLeft *int, step int, started, grew, cancelled FeltChange) FeltChange {
	if *opposite > 0 {
		if *opposite--; *opposite == 0 {
			*oppositeLeft = 0
		}
		return cancelled
	}
	change := started
	if *intensity > 0 {
		change = grew
	}
	*intensity, *left = min(*intensity+1, maxFeeling), step
	return change
}

func (b *Bakery) validateGroupFeelings(id string, e SpatialEntity) bool {
	if e.Irritated != 0 || e.IrritatedFade != 0 {
		if e.Kind != Actor || b.ContentVersion < cutInVersion || e.Irritated < 0 || e.Irritated > maxFeeling || (e.Irritated == 0) != (e.IrritatedFade == 0) ||
			e.IrritatedFade < 0 || e.IrritatedFade > b.longestStep(e, b.irritatedStep()) {
			return false
		}
	}
	if e.Embarrassed == 0 && e.Pleased == 0 {
		return e.EmbarrassedFade == 0 && e.PleasedFade == 0
	}
	if e.Kind != Actor || b.ContentVersion < groupFeelingsVersion || (e.Embarrassed > 0 && e.Pleased > 0) {
		return false
	}
	ok := func(intensity, left, step int) bool {
		if intensity == 0 {
			return left == 0
		}
		return intensity > 0 && intensity <= maxFeeling && left > 0 && left <= step
	}
	return ok(e.Embarrassed, e.EmbarrassedFade, b.longestStep(e, b.embarrassedStep())) && ok(e.Pleased, e.PleasedFade, b.pleasedStep())
}
