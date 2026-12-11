// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Joining the law (version 269, docs/plans/law-and-combat.md, step 6,
// second part).
//   - Anyone not already an officer can ask at the station, in its hours, to
//     join: “join the police”. Whoever is at the desk takes them on if
//     they're fit for it, strength and coordination both 6 or more, and
//     have never been taken away themselves. Otherwise they're told why not.
//   - A recruit keeps the station's hours as their shift. They're as hard to
//     land a blow on as any officer, at any hour.
//   - On shift, they hear of trouble as the officers do: when the law is
//     fetched to a fight, by a shout, a call or an officer seeing it, the
//     recruit is told where, and who started it. A recruit who sees a fight
//     themselves fetches the law.
//   - On shift, a recruit can take whoever started a fight, within the three
//     hours the officers keep after them: “arrest NAME”, face to face. It
//     goes as it does for an officer: the cell, the time to serve, the record.
//   - Once a shift, at the station, a recruit can drill with an officer:
//     “train with NAME”. Drill is half an hour, practises strength as well,
//     and takes a recruit's fighting no further than the officer's own, 5 or
//     6. Only the master's lessons go past that (master.go).
const (
	joinLawVersion = 269
	fitForLaw      = 6 // The least strength and coordination the law takes.

	ActionJoinLaw ActionKind = "join_law"
	ActionArrest  ActionKind = "arrest"
)

func (b *Town) joinLawOn() bool {
	return b.ContentVersion >= joinLawVersion && b.station() != nil
}

// isOfficer reports whether someone is of the law: one of the station's own,
// or someone who has joined it since.
func (b *Town) isOfficer(id string) bool {
	bz := b.station()
	if bz == nil {
		return false
	}
	return slices.Contains(staffOf(bz), id) || b.ContentVersion >= joinLawVersion && slices.Contains(b.Sworn, id)
}

// recruitOnShift reports whether someone who joined the law is on shift:
// within the station's hours, and up and about.
func (b *Town) recruitOnShift(id string, tick int64) bool {
	if !b.joinLawOn() || !slices.Contains(b.Sworn, id) || !b.Entities[id].aware() || b.Entities[id].HeldUntil > 0 {
		return false
	}
	minute := b.ClockMinute(tick)
	return minute >= int64(b.Law.Opens)*60 && minute < int64(b.Law.Closes)*60
}

// deskOfficer is an officer at the station within talking reach of someone
// there, or "".
func (b *Town) deskOfficer(view Observation) string {
	for _, id := range staffOf(b.station()) {
		if b.Entities[id].aware() && b.Entities[id].HeldUntil == 0 && b.canTalk(view, id) {
			return id
		}
	}
	return ""
}

// joinLaw is asking at the station to join the law.
func (b *Town) joinLaw(view Observation, p Proposal, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if p.ByName || p.Args != (ActionArgs{}) {
		return spatialEffect{}, b.invalidRequest("fail-join-args", "Join the law takes no arguments.")
	}
	if !b.joinLawOn() {
		return spatialEffect{}, b.actionUnavailable("fail-join-unavailable", "There's no law here to join.")
	}
	place := b.Law.Name
	bz := b.station()
	if actor.Placement.Cell.FloorID != bz.FloorID {
		return spatialEffect{}, b.namedActionFail("target_unavailable", "join-not-here", "Ask at the "+place+".", map[string]string{"place": place})
	}
	if b.isOfficer(view.ObserverID) {
		return spatialEffect{}, b.namedActionFail("refused", "join-already", "You're "+jobWithArticle(b.Law.Job)+" already.", map[string]string{"place": place})
	}
	officer := b.deskOfficer(view)
	if officer == "" {
		return spatialEffect{}, b.namedActionFail("target_unavailable", "join-nobody", "There's nobody here to ask.", nil)
	}
	name := capitalize(b.theName(officer))
	vars := map[string]string{"Name": name, "place": place, "job": b.Law.Job}
	switch {
	case slices.ContainsFunc(b.Record, func(o Offence) bool { return o.Offender == view.ObserverID }):
		return spatialEffect{}, b.namedActionFail("refused", "join-record", name+" shakes their head. “Not with your record.”", vars)
	case b.strengthNow(actor) < fitForLaw || actor.Coordination < fitForLaw:
		return spatialEffect{}, b.namedActionFail("refused", "join-unfit", name+" looks you over. “You're not fit enough for it yet. Come back when you're stronger, and quicker on your feet.”", vars)
	}
	hours := clockHour(b.Law.Opens) + " till " + clockHour(b.Law.Closes)
	vars["hours"] = hours
	message := b.fillPhrase("join-taken-on", name+" looks you over, and nods. “Right. You'll keep our hours, "+hours+". When there's trouble, you'll hear of it.” You're "+jobWithArticle(b.Law.Job)+" now.", vars)
	return spatialEffect{kind: "law_joined", payload: EventPayload{Target: officer}, message: message, entityID: view.ObserverID, entity: actor}, nil
}

// jobWithArticle is "a police constable", "an officer".
func jobWithArticle(job string) string {
	if job != "" && strings.ContainsRune("aeiou", rune(job[0])) {
		return "an " + job
	}
	return "a " + job
}

// clockHour is an hour of the day as it's said: "eight", "six".
func clockHour(hour int) string {
	h := hour % 12
	if h == 0 {
		h = 12
	}
	return numberWord(h)
}

// sworn applies a joining: the recruit is of the law from now on.
func (b *Town) sworn(event Event) {
	if event.Kind == "law_joined" && !slices.Contains(b.Sworn, event.ActorID) {
		b.Sworn = append(slices.Clip(b.Sworn), event.ActorID)
	}
}

// drill is a recruit's practice with an officer at the station, once a
// shift, up to the officer's own level.
func (b *Town) drill(view Observation, actor SpatialEntity, target string) (spatialEffect, *actionFailure) {
	them := b.Entities[target]
	name := capitalize(b.theName(target))
	vars := map[string]string{"Name": name, "place": b.Law.Name}
	day := townDay(b.now)
	switch {
	case !b.recruitOnShift(view.ObserverID, b.now) || actor.Placement.Cell.FloorID != b.station().FloorID:
		return spatialEffect{}, b.namedActionFail("refused", "drill-not-here", "“Drill's at the "+b.Law.Name+", on your shift,” says "+name+".", vars)
	case slices.ContainsFunc(b.Callouts, func(c Callout) bool { return c.Officer == target }) || them.BusyWith != "" && them.BusyUntil >= b.now:
		return spatialEffect{}, b.namedActionFail("refused", "train-busy", "“Not now,” says "+name+". “I'm busy.”", vars)
	case actor.DrillDay == day:
		return spatialEffect{}, b.namedActionFail("refused", "drill-tomorrow", "“One drill a shift,” says "+name+". “Tomorrow.”", vars)
	case actor.Fighting >= them.Fighting:
		return spatialEffect{}, b.namedActionFail("refused", "drill-nothing-more", "“Drill's taught you all it can,” says "+name+". “Past that, you'd want a proper teacher.”", vars)
	}
	actor.DrillDay = day
	b.practice(&actor.Fighting, &actor.FightingPractice, &actor.FightingTick, them.Fighting, b.now)
	b.practiseStrength(&actor, b.now)
	message := b.fillPhrase("drill-done", name+" takes you through the drill: how to hold someone who struggles, how to keep your feet, and how to take a blow and give one back.", vars)
	return spatialEffect{kind: "fighting_lesson", payload: EventPayload{Target: target, Verdict: "drill"}, message: message, entityID: view.ObserverID, entity: actor}, nil
}

// recruitCallouts sends every recruit on shift after whoever started a fight,
// with the officers (arrest.go).
func (b *Town) recruitCallouts(c Callout) {
	if !b.joinLawOn() {
		return
	}
	for _, id := range b.Sworn {
		if id == c.Offender || !b.recruitOnShift(id, c.Since) {
			continue
		}
		b.endCallout(id)
		c.Officer = id
		b.Callouts = append(slices.Clip(b.Callouts), c)
	}
}

// arrestBy is a recruit taking whoever started a fight to the cell.
func (b *Town) arrestBy(view Observation, actor SpatialEntity, target string) (spatialEffect, *actionFailure) {
	if !b.joinLawOn() {
		return spatialEffect{}, b.actionUnavailable("fail-arrest-unavailable", "There's no law here.")
	}
	them := b.Entities[target]
	if target == view.ObserverID || them.Kind != Actor {
		return spatialEffect{}, b.invalidRequest("fail-arrest-who", "You can only arrest a person.")
	}
	name := b.theName(target)
	vars := map[string]string{"name": name, "Name": capitalize(name), "place": b.Law.Name}
	if !slices.Contains(b.Sworn, view.ObserverID) {
		return spatialEffect{}, b.namedActionFail("refused", "arrest-not-law", "You're not "+jobWithArticle(b.Law.Job)+". Leave that to them.", vars)
	}
	if !b.recruitOnShift(view.ObserverID, b.now) {
		return spatialEffect{}, b.namedActionFail("refused", "arrest-off-shift", "You're not on shift.", vars)
	}
	i := slices.IndexFunc(b.Callouts, func(c Callout) bool {
		return c.Officer == view.ObserverID && c.Offender == target && b.now-c.Since <= pursueFor
	})
	if i < 0 || them.HeldUntil > 0 {
		return spatialEffect{}, b.namedActionFail("refused", "arrest-no-cause", "You've nothing to take "+name+" in for.", vars)
	}
	at, there := actor.Placement.Cell, them.Placement.Cell
	if !view.hasTarget(target) || at.FloorID != there.FloorID || !inReach(at, there) {
		return spatialEffect{}, b.walkOverFirst(view, target)
	}
	effect := b.arrest(view.ObserverID, actor, b.Callouts[i])
	effect.message = b.arrestByMessage(target, effect.payload.Delta)
	return effect, nil
}

// dutyCall is a recruit on shift hearing of trouble: told as news, once.
func (b *Town) dutyCall(before *Town, who string) string {
	if !b.joinLawOn() {
		return ""
	}
	for _, c := range b.Callouts {
		if c.Officer != who || c.Offender == "" || slices.Contains(before.Callouts, c) {
			continue
		}
		offender, place := b.personName(c.Offender), b.dutyPlace(c.At)
		return b.fillPhrase("duty-call", "Word comes from the "+b.Law.Name+": "+offender+" has started a fight "+place+". You're to take them in.",
			map[string]string{"place": b.Law.Name, "name": offender, "where": place})
	}
	return ""
}

// dutyPlace is where trouble is, in words: "at the bakery", "on the street
// outside 4 Mill Lane".
func (b *Town) dutyPlace(at CellPosition) string {
	if bz := b.businessAt(at); bz != nil {
		return "at the " + b.shopName(bz)
	}
	if h := b.homeAt(at); h != nil {
		return "at " + b.beatPlaceName(h.FloorID)
	}
	best, near := "", shoutReach+1
	for i := range b.Businesses {
		if o := b.Businesses[i].Outside; o.FloorID == at.FloorID && chebyshev(o, at) < near {
			best, near = "the "+b.shopName(&b.Businesses[i]), chebyshev(o, at)
		}
	}
	for i := range b.Homes {
		if o := b.Homes[i].Outside; o.FloorID == at.FloorID && chebyshev(o, at) < near {
			best, near = b.beatPlaceName(b.Homes[i].FloorID), chebyshev(o, at)
		}
	}
	if best == "" {
		return "in the street"
	}
	return "in the street outside " + best
}

// arrestByMessage is an arrest, told to the recruit who made it.
func (b *Town) arrestByMessage(target string, served int64) string {
	whom := b.theName(target)
	return b.fillPhrase("law-you-arrested", "You take hold of "+whom+"'s arm. “That's enough of that. You're coming with me.” You walk "+whom+" to the "+b.Law.Name+
		" and lock them in the cell, to be held for "+servedWords(served)+".",
		map[string]string{"name": whom, "place": b.Law.Name, "time": servedWords(served)})
}

func (b *Town) validJoinLaw() error {
	if b.ContentVersion < joinLawVersion || b.station() == nil {
		if len(b.Sworn) > 0 {
			return fmt.Errorf("a recruit before version %d", joinLawVersion)
		}
		for _, e := range b.Entities {
			if e.DrillDay != 0 {
				return fmt.Errorf("drill before version %d", joinLawVersion)
			}
		}
		return nil
	}
	seen := map[string]bool{}
	for _, id := range b.Sworn {
		if b.Entities[id].Kind != Actor || seen[id] || slices.Contains(staffOf(b.station()), id) {
			return fmt.Errorf("invalid recruit %q", id)
		}
		seen[id] = true
	}
	return nil
}

var (
	joinedTold  = regexp.MustCompile(`^(.+) looks you over, and nods\. “Right\. You'll keep our hours, (.+)\. When there's trouble, you'll hear of it\.” You're an? (.+) now\.$`)
	drillTold   = regexp.MustCompile(`^(.+) takes you through the drill: how to hold someone who struggles, how to keep your feet, and how to take a blow and give one back\.$`)
	dutyTold    = regexp.MustCompile(`^Word comes from the (.+): (.+) has started a fight (.+)\. You're to take them in\.$`)
	youArrested = regexp.MustCompile(`^You take hold of (.+)'s arm\. “That's enough of that\. You're coming with me\.” You walk .+ to the (.+) and lock them in the cell, to be held for (.+)\.$`)
)

// journalJoinLine tells joining the law, drill, a duty call and an arrest
// in the player's own words, for the journal.
func journalJoinLine(b *Town, sentence string) (string, bool) {
	if m := joinedTold.FindStringSubmatch(sentence); m != nil {
		return b.fillPhrase("journal-joined", "I joined the law. "+m[1]+" took me on as a "+m[3]+", keeping their hours, "+m[2]+".",
			map[string]string{"Name": m[1], "hours": m[2], "job": m[3]}), true
	}
	if m := drillTold.FindStringSubmatch(sentence); m != nil {
		return b.fillPhrase("journal-drill", m[1]+" took me through the drill.", map[string]string{"Name": m[1]}), true
	}
	if m := dutyTold.FindStringSubmatch(sentence); m != nil {
		return b.fillPhrase("journal-duty-call", "Word came from the "+m[1]+" that "+m[2]+" had started a fight "+m[3]+".",
			map[string]string{"place": m[1], "name": m[2], "where": m[3]}), true
	}
	if m := youArrested.FindStringSubmatch(sentence); m != nil {
		return b.fillPhrase("journal-you-arrested", "I took "+m[1]+" to the "+m[2]+" and locked them in the cell, to be held for "+m[3]+".",
			map[string]string{"name": m[1], "place": m[2], "time": m[3]}), true
	}
	return "", false
}
