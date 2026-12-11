// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"regexp"
	"slices"
)

// Raising the alarm (version 263, docs/plans/law-and-combat.md, step 1).
// Anyone can shout for help. Everyone within earshot hears it, as they hear
// a knock, though farther: a shout carries eight squares, and not through a
// shut door. An officer who hears it drops what they're doing and comes:
// out of the station or their home if they're in, then to where the shout
// came from, for half an hour at most. Reaching whoever shouted, they ask
// what the trouble is. There's nothing to fight yet, so for now the one who
// shouted has nothing to tell; the next steps give them something.
const (
	alarmVersion = 263
	shoutReach   = 8  // How far a shout carries.
	answerFor    = 30 // Minutes an officer looks for whoever shouted.

	ActionShout  ActionKind     = "shout"
	ShoutForHelp PerceptionKind = "shout_for_help"
)

// Callout is an officer on their way to a shout.
type Callout struct {
	Officer, Caller string
	At              CellPosition // Where the shout came from.
	Since           int64        // The tick it was heard.
	Offender        string       `json:",omitempty"` // Whoever started a fight, to be taken away (arrest.go).
	Victim          string       `json:",omitempty"`
	Harm            int          `json:",omitempty"` // Wounds the offender dealt.
	ForGood         bool         `json:",omitempty"` // A named culprit, to be held for good (mystery_law.go).
}

// shout is someone shouting for help where they stand.
func (b *Town) shout(view Observation, p Proposal, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if p.ByName || p.Args != (ActionArgs{}) {
		return spatialEffect{}, b.invalidRequest("fail-shout-args", "Shout for help takes no arguments.")
	}
	if b.ContentVersion < alarmVersion {
		return spatialEffect{}, b.actionUnavailable("fail-shout-unavailable", "Shouting for help is unavailable here.")
	}
	return spatialEffect{kind: "alarm_raised", payload: EventPayload{Destination: actor.Placement.Cell},
		message: b.phrase("law-shout", "You shout for help!"), entityID: view.ObserverID, entity: actor}, nil
}

// answerAlarm sends an officer who heard a shout to it, unless they're
// already on their way to one.
func (b *Town) answerAlarm(sound heardSound, tick int64) {
	bz := b.station()
	if sound.kind == ShoutForHelp && b.recruitOnShift(sound.listener, tick) {
		b.fetchLaw(sound.cause.Payload.Destination, sound.cause.ActorID, tick) // A recruit hears of a fight (join_law.go).
		return
	}
	if sound.kind != ShoutForHelp || bz == nil || !slices.Contains(staffOf(bz), sound.listener) || !b.Entities[sound.listener].aware() ||
		slices.ContainsFunc(b.Callouts, func(c Callout) bool { return c.Officer == sound.listener }) {
		return
	}
	if b.fetchLaw(sound.cause.Payload.Destination, sound.cause.ActorID, tick) {
		return // There's been a fight: every officer comes (arrest.go).
	}
	b.Callouts = append(slices.Clip(b.Callouts), Callout{Officer: sound.listener, Caller: sound.cause.ActorID, At: sound.cause.Payload.Destination, Since: tick})
}

// endCallout takes an officer off a callout.
func (b *Town) endCallout(officer string) {
	b.Callouts = slices.DeleteFunc(slices.Clone(b.Callouts), func(c Callout) bool { return c.Officer == officer })
}

// answerCallout is an officer's step toward a shout they heard.
func (b *Town) answerCallout(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	i := slices.IndexFunc(b.Callouts, func(c Callout) bool { return c.Officer == id })
	if i < 0 {
		return spatialEffect{}, false
	}
	c := b.Callouts[i]
	if c.Offender != "" {
		return b.pursue(id, e, c, tick, act) // arrest.go
	}
	if tick-c.Since > answerFor || b.Entities[c.Caller].Dead {
		b.endCallout(id) // Nobody found: back to the day.
		return spatialEffect{}, false
	}
	at, them := e.Placement.Cell, b.Entities[c.Caller].Placement.Cell
	if at.FloorID == them.FloorID && inReach(at, them) {
		b.endCallout(id)
		name := b.theName(id)
		if b.ContentVersion >= fightVersion && b.foughtNear(c.At, tick) { // There was something to shout about (fight.go).
			words := b.fillPhrase("law-officer-came-fight", capitalize(name)+" hurries up to you. “What's the trouble?” You tell them about the fight. “Leave it with me,” "+name+" says.",
				map[string]string{"name": name})
			return spatialEffect{kind: "officer_came", payload: EventPayload{Target: c.Caller, Body: words, Verdict: "fight"}, entityID: id, entity: e, message: words}, true
		}
		words := b.fillPhrase("law-officer-came", capitalize(name)+" hurries up to you. “What's the trouble?” You've nothing to report, and say so. “Then mind you don't shout for help for nothing,” "+name+" says.",
			map[string]string{"name": name})
		return spatialEffect{kind: "officer_came", payload: EventPayload{Target: c.Caller, Body: words}, entityID: id, entity: e, message: words}, true
	}
	goal := c.At
	if bz := b.businessAt(c.At); bz != nil {
		if at.FloorID != bz.FloorID {
			if b.businessAt(at) != nil || b.atHome(at) {
				return act(Proposal{Action: ActionGoOut}), true
			}
			return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: bz.FloorID}}), true
		}
		goal = them
	} else if h := b.homeAt(c.At); h != nil {
		if b.businessAt(at) != nil || b.atHome(at) {
			return act(Proposal{Action: ActionGoOut}), true
		}
		if at == h.Outside {
			b.endCallout(id) // Knock, and leave them be.
			return act(Proposal{Action: ActionKnock, Args: ActionArgs{Target: h.Door}}), true
		}
		goal = h.Outside
	} else {
		if b.businessAt(at) != nil || b.atHome(at) {
			return act(Proposal{Action: ActionGoOut}), true
		}
		if b.outdoors(them) {
			goal = them // Whoever shouted, wherever they've gone on the street.
		}
	}
	next, dir, ok := b.routeStep(at, func(cell CellPosition) bool {
		return cell == goal || cell.FloorID == them.FloorID && inReach(cell, them)
	})
	if !ok {
		b.endCallout(id)
		return spatialEffect{}, false
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	if failure != nil {
		return spatialEffect{}, true
	}
	return effect, true
}

// validCallouts checks the officers on their way to a shout.
func (b *Town) validCallouts() bool {
	if len(b.Callouts) == 0 {
		return true
	}
	bz := b.station()
	seen := map[string]bool{}
	for _, c := range b.Callouts {
		if c.Harm < 0 || c.Victim != "" && b.Entities[c.Victim].Kind != Actor || c.ForGood && (c.Offender == "" || b.ContentVersion < mysteryLawVersion) {
			return false
		}
		if b.ContentVersion < alarmVersion || bz == nil || !b.isOfficer(c.Officer) || seen[c.Officer] ||
			b.Entities[c.Caller].Kind != Actor || !b.isFloorCell(c.At) || c.Since < 0 {
			return false
		}
		seen[c.Officer] = true
	}
	return true
}

var (
	stationAnswered   = regexp.MustCompile(`^“(.+), (.+) speaking\. What's the trouble\?” You tell them it's nothing\. “Right you are,” .+ says, and rings off\.$`)
	stationFight      = regexp.MustCompile(`^“(.+), (.+) speaking\. What's the trouble\?” You tell them about the fight\.`)
	stationUnanswered = regexp.MustCompile(`^The (.+)'s phone rings and rings\. Nobody answers\.$`)
)

// journalLawLine puts a shout for help or a call to the station in the
// player's own words, for the journal.
func journalLawLine(b *Town, sentence string) (string, bool) {
	if sentence == b.releasedLine() {
		return b.phrase("journal-law-released", "An officer let me out of the cell."), true
	}
	if m := stationFight.FindStringSubmatch(sentence); m != nil {
		return b.fillPhrase("journal-law-call-fight", "I rang the "+lowerFirst(m[1])+" and told "+m[2]+" about the fight.",
			map[string]string{"place": lowerFirst(m[1]), "name": m[2]}), true
	}
	if sentence == b.phrase("law-shout", "You shout for help!") {
		return b.phrase("journal-law-shout", "I shouted for help."), true
	}
	if m := stationAnswered.FindStringSubmatch(sentence); m != nil {
		return b.fillPhrase("journal-law-call-answered", "I rang the "+lowerFirst(m[1])+". "+m[2]+" answered, and I told them it was nothing.",
			map[string]string{"place": lowerFirst(m[1]), "name": m[2]}), true
	}
	if m := stationUnanswered.FindStringSubmatch(sentence); m != nil {
		return b.fillPhrase("journal-law-call-unanswered", "I rang the "+m[1]+". Nobody answered.", map[string]string{"place": m[1]}), true
	}
	return "", false
}
