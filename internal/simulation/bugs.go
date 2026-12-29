// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Bug collecting, step 1: seeded bugs and looking for them
// (docs/plans/bug-collecting.md). Each sized town on town time has its own
// share of the catalog's creatures, a seeded 26 to 34 of them, each with a
// seeded detail. Out of doors, anyone can look for bugs: what's about
// depends on the place (a planter in reach, the sports field, or the walls
// and stones of a street), the season, the time of day and the weather
// (only those that don't mind the wet are about in rain or snow). Sharp
// eyes, a curious nature and practice help: a hidden skill grows with
// looking, at a seeded pace for each person. Common creatures turn up more
// often than rare ones. The same rules hold for townsfolk, who look for
// bugs on their outings by their nature.
//
// How people feel about bugs (the owner, 14 December 2026): each person
// loves them, doesn't mind them, or is creeped out by them, from the seed
// and their nature (curious leans toward loving them, focused toward being
// creeped out, children more often love them). Each end has its strength:
//   - Loving them, they're patient, and their skill grows faster (two
//     fewer looks a step). A first find of a kind, or a rare one, pleases
//     them, and they say they could watch it for hours. Townsfolk who love
//     bugs are the ones who look for them on the field.
//   - Creeped out, they're quick to spot one, if they look at all. Their
//     skin crawls at a find, and townsfolk never go looking.

const ActionBugs ActionKind = "look_for_bugs"

const (
	bugsLeast, bugsMost       = 26, 34 // How many of the catalog's creatures a town has.
	bugsWild                  = "wild" // Beside the trail out of town (hiking.go).
	bugPaceLeast, bugPaceMost = 4, 8   // Looks for each step of skill: seeded for each person.
	bugSkillMost              = 10
)

// Seeded: each draws its own (seeded_number.go).
var (
	bugLookChanceIn = seededNumber{"bug look chance in", 8, 16} // A curious townsperson out on the field looks for bugs one minute in this many.
	bugHides        = seededNumber{"bug hides", 16, 20}         // What a look has to beat to find something (rolls.go).
	wildBugs        = seededNumber{"wild bugs", 9, 13}          // How many of the trail's own creatures live beside it (hiking.go).
)

var bugPhraseIDs = []string{"bugs-loved", "bugs-creepy", "bugs-none-about", "bugs-found", "bugs-first", "bugs-nothing", "bugs-where-planter", "bugs-where-field", "bugs-where-wall", "bugs-where-wild", "fail-bugs-indoors", "observed-verb-bugs"}

// TownBug is one of the town's own creatures, with its seeded detail.
type TownBug struct {
	catalog.Bug
	Detail string
	Record *Species `json:",omitempty"`
}

// chooseBugs gives the town its share of the catalog's creatures.
func (b *Town) chooseBugs(list []catalog.Bug, details []string) {
	if !b.MinuteClock || len(list) == 0 || len(details) == 0 { // Called for a town the player sized (street_business.go).
		return
	}
	seeded := func(stream string, from []catalog.Bug) []catalog.Bug {
		order := slices.Clone(from)
		slices.SortStableFunc(order, func(x, y catalog.Bug) int {
			a, c := seededSample(b.Seed, stream+x.ID, 0), seededSample(b.Seed, stream+y.ID, 0)
			switch {
			case a < c:
				return -1
			case a > c:
				return 1
			}
			return strings.Compare(x.ID, y.ID)
		})
		return order
	}
	wild := func(bug catalog.Bug) bool { return bug.Place == bugsWild }
	order := seeded("bugs/pick/", slices.DeleteFunc(slices.Clone(list), wild))
	n := min(len(order), bugsLeast+int(seededSample(b.Seed, "bugs/count", 0)%(bugsMost-bugsLeast+1)))
	order = order[:n]
	// The trail's own, by a draw of their own, so no town's street bugs change (hiking.go).
	out := seeded("bugs/wild/pick/", slices.DeleteFunc(slices.Clone(list), func(bug catalog.Bug) bool { return !wild(bug) }))
	order = append(order, out[:min(len(out), b.number(wildBugs))]...)
	b.Bugs = nil
	for _, bug := range order {
		b.Bugs = append(b.Bugs, TownBug{Bug: bug, Detail: details[seededSample(b.Seed, "bugs/detail/"+bug.ID, 0)%uint64(len(details))]})
	}
	slices.SortFunc(b.Bugs, func(x, y TownBug) int { return strings.Compare(x.ID, y.ID) })
}

// bugPlace is where someone standing here would look: by a planter, on the
// field, or along a street's walls; "" indoors.
func (b *Town) bugPlace(id string, view Observation) string {
	at := b.Entities[id].Placement.Cell
	if !b.inPlace(at, b.StreetID) && b.sideStreetOn(at.FloorID) == nil {
		return "" // Indoors: the same test as the sky (weather.go).
	}
	if b.onTrail(at) {
		return bugsWild // The long grass beside the path (hiking.go).
	}
	for _, t := range view.Targets {
		if e := b.Entities[t.Ref]; e.Kind == Planter && inReach(at, e.Placement.Cell) {
			return "planter"
		}
	}
	if b.herbBorder(at) {
		return "planter"
	}
	if b.onField(id) {
		return "field"
	}
	return "wall"
}

// bugTime is when in the day it is, as a creature keeps it.
func (b *Town) bugTime(tick int64) string {
	switch b.timeOfDay(tick) {
	case "evening":
		return "dusk"
	case "late evening", "night":
		return "night"
	}
	return "day"
}

// bugsAbout are the town's creatures about here and now.
func (b *Town) bugsAbout(place string, tick int64) []TownBug {
	day, _ := minuteClockDay(tick)
	season, when, weather := calendarDay(day).Season, b.bugTime(tick), b.weatherAt(tick)
	wet := weather == "rain" || weather == "snow"
	var about []TownBug
	for _, bug := range b.Bugs {
		if bug.Record != nil {
			if bug.Seasons == season {
				about = append(about, bug)
			}
			continue
		}
		if bug.Place == place && bug.Time == when && slices.Contains(strings.Fields(bug.Seasons), season) && (bug.Wet || !wet) {
			about = append(about, bug)
		}
	}
	return about
}

// How someone feels about bugs.
const (
	bugsLoved   = "love"
	bugsFine    = "fine"
	bugsCreepy  = "creepy"
	bugLoveAt   = 7 // A lean of this or more loves them.
	bugCreepAt  = 2 // A lean of this or less is creeped out.
	bugQuickEye = 2 // The creeped-out's head start in spotting one.
)

// bugFeeling is how someone feels about bugs: the seed, leaned by their
// nature, never stored.
func (b *Town) bugFeeling(id string) string {
	e := b.Entities[id]
	lean := int(seededSample(b.Seed, "bugs/feeling/"+id, 0)%10) + (e.Curious-5)/2 - (e.Nerves-5)/3
	if b.isChild(id) {
		lean += 2
	}
	switch {
	case lean >= bugLoveAt:
		return bugsLoved
	case lean <= bugCreepAt:
		return bugsCreepy
	}
	return bugsFine
}

// bugPace is how many looks make a step of skill for this person: fewer
// for someone who loves bugs and has the patience for them.
func (b *Town) bugPace(id string) int {
	pace := bugPaceLeast + int(seededSample(b.Seed, "bugs/pace/"+id, 0)%(bugPaceMost-bugPaceLeast+1))
	if b.bugFeeling(id) == bugsLoved {
		pace -= 2
	}
	return pace
}

// lookForBugs is a minute spent looking for bugs where you stand.
func (b *Town) lookForBugs(view Observation, actor SpatialEntity) (spatialEffect, *actionFailure) {
	return b.lookForBugsWith(view, actor, bugLookHelp)
}

// lookForBugsWith is a look for bugs with a modifier: more for a look for nothing else, less, when it's a
// look for anything wild that happens on a bug (wildlife_watch.go).
func (b *Town) lookForBugsWith(view Observation, actor SpatialEntity, extra int) (spatialEffect, *actionFailure) {
	id := view.ObserverID
	place := b.bugPlace(id, view)
	if len(b.Bugs) == 0 || place == "" {
		return spatialEffect{}, b.actionUnavailable("fail-bugs-indoors", "There's nowhere to look for bugs here.")
	}
	where := map[string]string{"planter": b.phrase("bugs-where-planter", "in the planter"), "field": b.phrase("bugs-where-field", "in the grass"),
		"wall":   b.phrase("bugs-where-wall", "along the foot of the wall"),
		bugsWild: b.phrase("bugs-where-wild", "in the long grass beside the path")}[place]
	if actor.Collecting != nil {
		next := *actor.Collecting
		next.Seen = ""
		actor.Collecting = &next
	}
	actor.BugSearches++
	if actor.BugSearches%b.bugPace(id) == 0 && actor.BugSkill < bugSkillMost {
		actor.BugSkill++
	}
	effect := spatialEffect{kind: "bugs_looked", entityID: id, entity: actor}
	about := b.bugsAbout(place, b.now)
	feeling := b.bugFeeling(id)
	quick := 0
	if feeling == bugsCreepy {
		quick = bugQuickEye // Quick to spot one, if they'd rather not.
	}
	if len(about) == 0 {
		effect.message = b.fillPhrase("bugs-none-about", "You look "+where+" for a while. Nothing seems to be about there at this time of year, or in this weather.", map[string]string{"where": where})
		return effect, nil
	}
	if !b.check("bugs/look/"+id, uint64(b.now), b.number(bugHides), b.eye(id), modifier(actor.Curious), actor.BugSkill/2, quick, b.BodyModifier(id, b.now), extra) {
		effect.message = b.fillPhrase("bugs-nothing", "You look "+where+" for a while, but find nothing this time.", map[string]string{"where": where})
		return effect, nil
	}
	total := 0
	for _, bug := range about {
		total += 4 - bug.Rarity
	}
	pick := int(seededSample(b.Seed, "bugs/which/"+id, uint64(b.now)) % uint64(total))
	found := about[len(about)-1]
	for _, bug := range about {
		if pick < 4-bug.Rarity {
			found = bug
			break
		}
		pick -= 4 - bug.Rarity
	}
	vars := map[string]string{"detail": found.Detail, "bug": found.Name, "where": where, "a": indefinite(found.Detail)}
	effect.message = b.fillPhrase("bugs-found", fmt.Sprintf("You find %s %s %s %s.", vars["a"], found.Detail, found.Name, where), vars)
	first := !slices.Contains(actor.BugsFound, found.ID)
	if s := found.Record; s != nil {
		effect.message = b.fillPhrase("species-found", "", map[string]string{"name": b.speciesName(s)})
		if first {
			effect.message += " " + b.specimenFact(s)
		}
	}
	if first {
		actor.BugsFound = append(slices.Clip(actor.BugsFound), found.ID)
		effect.message += " " + b.phrase("bugs-first", "You've never found one before.")
	}
	switch feeling {
	case bugsLoved:
		effect.message += " " + b.phrase("bugs-loved", "You could watch it for hours.")
		if first || found.Rarity == 3 {
			feel(&actor.Pleased, &actor.PleasedFade, &actor.Embarrassed, &actor.EmbarrassedFade, b.pleasedStepFor(id), FeltPleased, FeltMorePleased, FeltEased)
		}
	case bugsCreepy:
		effect.message += " " + b.phrase("bugs-creepy", "Your skin crawls, and you take a step back.")
	}
	var catch BugCatch
	if actor.Collecting != nil {
		catch = *actor.Collecting
	}
	if catch.Caught == "" {
		catch.Seen, catch.At, catch.Until = found.ID, actor.Placement.Cell, b.now+b.minutesOf(id, seededNumber{"bug lingers", 1, 4})
		actor.Collecting = &catch
	}
	effect.entity, effect.payload = actor, EventPayload{Body: found.ID}
	return effect, nil
}

// bugLookTurn is a townsperson who loves bugs, out on the field on an outing,
// looking for bugs now and then.
func (b *Town) bugLookTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if len(b.Bugs) == 0 || !b.onField(id) || b.bugFeeling(id) != bugsLoved ||
		seededSample(b.Seed, "bugs/townsfolk/"+id, uint64(tick))%uint64(b.numberOf(id, bugLookChanceIn)) != 0 {
		return spatialEffect{}, false
	}
	return act(Proposal{Action: ActionBugs}), true
}

// validBugs checks the town's creatures and what people have found.
func (b *Town) validBugs() error {
	seen := map[string]bool{}
	for _, bug := range b.Bugs {
		if s := bug.Record; s != nil {
			if !s.Valid() || bug.ID != "taxon-"+s.ID || seen[bug.ID] || bug.Seasons != s.season() || bug.Rarity != 2 || (bug.Name != s.Common && bug.Name != s.Scientific) || bug.Name == "" {
				return fmt.Errorf("invalid species %q", bug.ID)
			}
			seen[bug.ID] = true
			continue
		}
		if bug.ID == "" || seen[bug.ID] || bug.Detail == "" || bug.Rarity < 1 || bug.Rarity > 3 || !slices.Contains([]string{"planter", "field", "wall", bugsWild}, bug.Place) {
			return fmt.Errorf("invalid bug %q", bug.ID)
		}
		seen[bug.ID] = true
	}
	for id, e := range b.Entities {
		if e.BugSkill < 0 || e.BugSkill > bugSkillMost || e.BugSearches < 0 || len(e.BugsFound) > len(b.Bugs) {
			return fmt.Errorf("invalid bug finds for %q", id)
		}
		if c := e.Collecting; c != nil {
			if c.InJar && c.Caught == "" || c.Seen != "" && c.Caught != "" || c.Until < 0 {
				return fmt.Errorf("invalid catch for %q", id)
			}
			for _, key := range []string{c.Seen, c.Caught} {
				if key != "" && !slices.Contains(e.BugsFound, key) {
					return fmt.Errorf("unseen catch for %q", id)
				}
			}
			for i, key := range c.Collection {
				if !slices.Contains(e.BugsFound, key) || slices.Contains(c.Collection[:i], key) {
					return fmt.Errorf("invalid collection for %q", id)
				}
			}
		}
		for i, found := range e.BugsFound {
			if !seen[found] || slices.Contains(e.BugsFound[:i], found) {
				return fmt.Errorf("invalid bug find %q for %q", found, id)
			}
		}
	}
	return nil
}
