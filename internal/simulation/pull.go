// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Story pulls as wants (docs/plans/narration-engine.md, story pulls, step 3).
// The town's play waits for its next stage (town_story.go). Each stage
// names the ordinary actions that would reach it, and townsfolk whose
// situation fits feel a want toward one, never an order:
//   - Idle talk (a rumour told): someone with a rumour to pass on goes to
//     see a friend they could tell it to.
//   - Found out (a lie found out): someone with an unchecked rumour goes to
//     see its witness, to ask.
//   - A confrontation: someone who found out a lie goes to see the liar.
//   - A welcome (being let in): someone fond of another goes to visit them.
//
// Other stages, such as a death, a goal or the truth named, never pull: a
// pull leads only to what people could already do.
//
// The want is an outing to a person (seek.go), offered beside the day's
// other outings; the person still chooses by what presses most, by their
// own nature and the seed, and may miss whom they went to see. Found, they
// talk by the usual rules.
//
// How strong the pull is:
//   - Room to breathe. Nothing pulls for a few days after a stage is
//     reached: a seeded 2 to 4 days per town and stage.
//   - It grows slowly. Then it starts weak, a seeded 5 to 15 in a hundred,
//     and grows a seeded 5 to 12 each day the stage isn't reached, never
//     above three in four.
//   - By nature. A pull that suits someone's nature (the outgoing telling a
//     rumour, the curious checking one, the prickly confronting, the warm
//     visiting) is followed a quarter more often; one that goes against it
//     (the introverted, the set in their ways, the easygoing) half as often.
//     Never above three in four.
//   - In sized towns only, as the town's story is. The player's own pull is
//     step 4.
const (
	pullTell     = "tell"     // Pass a rumour on to a friend.
	pullCheck    = "check"    // Ask a rumour's witness.
	pullConfront = "confront" // Tell a liar the lie is found out.
	pullVisit    = "visit"    // Call on someone liked.

	pullRestMin, pullRestMax     = 2, 4  // Days after a stage is reached before any pull.
	pullStartMin, pullStartMax   = 5, 15 // In a hundred: the first day's pull.
	pullGrowthMin, pullGrowthMax = 5, 12 // In a hundred: what it gains each day.
	pullCap                      = 75    // Never above three in four.
)

// pullsFor maps the town moments a stage can be reached by to the wants
// that lead to them. A moment the town doesn't count, such as a private
// feeling, pulls nobody.
var pullsFor = map[string]string{
	BeatRumor:    pullTell,
	BeatLieFound: pullCheck,
	BeatConfront: pullConfront,
	BeatLetIn:    pullVisit,
}

// TownPull is the pull the town's story gives now.
type TownPull struct {
	Play     string   // The town's play.
	Stage    int      // The stage it waits for.
	Wants    []string // What would reach it.
	Strength int      // In a hundred, before anyone's nature.
	With     []string // Who it must involve, for a stage that asks for the same person.
}

// townPull is the pull the town's story gives on this day, if any.
func (b *Town) townPull(day int64) (TownPull, bool) {
	if !b.sized() {
		return TownPull{}, false
	}
	play, progress, ok := b.TownPlayNow()
	next := len(progress.Reached)
	if !ok || next >= len(play.Stages) {
		return TownPull{}, false
	}
	stage := play.Stages[next]
	var wants []string
	for _, beat := range stage.Beats {
		if want, ok := pullsFor[beat]; ok && !slices.Contains(wants, want) {
			wants = append(wants, want)
		}
	}
	if len(wants) == 0 {
		return TownPull{}, false
	}
	key := fmt.Sprint(play.ID, "/", next)
	waited := day - townDay(progress.Reached[next-1])
	rest := int64(pullRestMin) + int64(seededSample(b.Seed, "pull/rest/"+key, 0)%(pullRestMax-pullRestMin+1))
	if waited < rest {
		return TownPull{}, false
	}
	start := pullStartMin + int(seededSample(b.Seed, "pull/start/"+key, 0)%(pullStartMax-pullStartMin+1))
	growth := pullGrowthMin + int(seededSample(b.Seed, "pull/growth/"+key, 0)%(pullGrowthMax-pullGrowthMin+1))
	strength := min(pullCap, start+growth*int(waited-rest))
	pull := TownPull{Play: play.ID, Stage: next, Wants: wants, Strength: strength}
	if stage.Same {
		pull.With = progress.With
	}
	return pull, true
}

// pullChance is how likely this person is to follow a want today, in a
// hundred, by their nature.
func (b *Town) pullChance(id, want string, strength int) int {
	e := b.Entities[id]
	introvert := e.Outgoing > 0 && e.Outgoing <= introvertedLevel
	var suits, against bool
	switch want {
	case pullTell:
		suits, against = e.Outgoing >= outgoingLevel, introvert
	case pullCheck:
		suits, against = b.curious(id), b.setInWays(id)
	case pullConfront:
		suits, against = b.prickly(id), b.easygoing(id)
	case pullVisit:
		suits, against = b.warm(id), introvert
	}
	switch {
	case suits && !against:
		strength += strength / 4
	case against && !suits:
		strength /= 2
	}
	return min(pullCap, strength)
}

// pulledToSeek is whom the town's story pulls this townsperson to go and
// see today, or "": the first want they fit and choose to follow, by their
// nature and the seed.
func (b *Town) pulledToSeek(id string, day int64) string {
	pull, ok := b.townPull(day)
	if !ok || !b.isTownsfolk(id) {
		return ""
	}
	for _, want := range pull.Wants {
		targets := b.pullTargets(id, want)
		if len(pull.With) > 0 && !slices.Contains(pull.With, id) {
			targets = slices.DeleteFunc(targets, func(t string) bool { return !slices.Contains(pull.With, t) })
		}
		if len(targets) == 0 {
			continue
		}
		if int(seededSample(b.Seed, "pull/follow/"+want+"/"+id, uint64(day))%100) >= b.pullChance(id, want, pull.Strength) {
			continue // Not today: they don't feel like it.
		}
		return targets[seededSample(b.Seed, "pull/who/"+want+"/"+id, uint64(day))%uint64(len(targets))]
	}
	return ""
}

// pullTargets are the people this want could take this townsperson to see,
// sorted: only the living, never themselves.
func (b *Town) pullTargets(id, want string) []string {
	var out []string
	add := func(other string) {
		them := b.Entities[other]
		if other != id && them.Kind == Actor && !them.Dead && !slices.Contains(out, other) {
			out = append(out, other)
		}
	}
	switch want {
	case pullTell:
		for other := range b.Entities[id].Affection {
			if !b.likes(id, other) {
				continue
			}
			for _, r := range b.passable(id, other) {
				if !b.likes(id, r.About) {
					add(other) // A rumour they'd tell this friend.
					break
				}
			}
		}
	case pullCheck:
		for _, r := range b.openRumors(id) {
			add(r.Witness)
		}
	case pullConfront:
		for _, n := range b.Notebooks[id] {
			if n.Checked == 0 || !n.Denied || n.Corrected {
				continue
			}
			if claim, ok := b.entryAt(id, n.Checked); ok && len(b.liesToConfront(id, claim.Subject)) > 0 {
				add(claim.Subject)
			}
		}
	case pullVisit:
		for other := range b.Entities[id].Affection {
			if b.likes(id, other) && !b.isFamily(id, other) && other != b.Entities[id].Partner {
				add(other)
			}
		}
	}
	slices.Sort(out)
	return out
}
