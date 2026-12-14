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
//   - A goal coming true: someone still hoping goes to see someone, for
//     the sake of their own goal (goal_pull.go).
//
// Other stages, such as a death or the truth named, never pull: a pull
// leads only to what people could already do.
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
//   - In sized towns only, as the town's story is. The player feels it
//     too, by the same rule, as a line of narration (below).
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
	BeatGoal:     pullGoal, // Toward their own goal (goal_pull.go).
}

// TownPull is the pull the town's story gives now.
type TownPull struct {
	Play     string   // The town's play.
	Stage    int      // The stage it waits for.
	Wants    []string // What would reach it.
	Strength int      // In a hundred, before anyone's nature.
	With     []string // Who it must involve, for a stage that asks for the same person.
}

// townPull is the pull the story someone belongs to gives on this day, if
// any: the town's, or in a big town, their part's (town_story.go).
func (b *Town) townPull(id string, day int64) (TownPull, bool) {
	if !b.sized() {
		return TownPull{}, false
	}
	play, progress, ok := b.playNow(b.playsOf(id))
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
	waited := day - townDay(progress.Reached[next-1])
	rest, start, growth := b.pullPace(play.ID, next)
	if waited < rest {
		return TownPull{}, false
	}
	strength := min(pullCap, start+growth*int(waited-rest))
	pull := TownPull{Play: play.ID, Stage: next, Wants: wants, Strength: strength}
	if stage.Same {
		pull.With = progress.With
	}
	return pull, true
}

// pullPace is a stage's seeded pace: the days it rests before pulling, the
// first day's strength, and what it gains each day.
func (b *Town) pullPace(play string, stage int) (rest int64, start, growth int) {
	key := fmt.Sprint(play, "/", stage)
	rest = int64(pullRestMin) + int64(seededSample(b.Seed, "pull/rest/"+key, 0)%(pullRestMax-pullRestMin+1))
	start = pullStartMin + int(seededSample(b.Seed, "pull/start/"+key, 0)%(pullStartMax-pullStartMin+1))
	growth = pullGrowthMin + int(seededSample(b.Seed, "pull/growth/"+key, 0)%(pullGrowthMax-pullGrowthMin+1))
	return rest, start, growth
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
	case pullVisit, pullGoal:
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
// see today, or "".
func (b *Town) pulledToSeek(id string, day int64) string {
	if !b.isTownsfolk(id) {
		return ""
	}
	_, who := b.pulled(id, day)
	return who
}

// pulled is the want the town's story gives this person today and whom it
// leads to, or "": the first want they fit and choose to follow, by their
// nature and the seed. The same rule for the player and the townsfolk.
func (b *Town) pulled(id string, day int64) (want, who string) {
	pull, ok := b.townPull(id, day)
	if !ok {
		return "", ""
	}
	for _, d := range b.pullFits(id, day, pull) {
		if d.follows {
			return d.want, d.who
		}
	}
	return "", ""
}

// pullFit is one want the town's pull gives someone today: whom it would
// take them to see, their chance by nature, and whether they follow it.
type pullFit struct {
	want, who string
	targets   int
	chance    int
	follows   bool
}

// pullFits are the wants this person fits today, in the stage's order; they
// follow the first they choose to.
func (b *Town) pullFits(id string, day int64, pull TownPull) []pullFit {
	var fits []pullFit
	for _, want := range pull.Wants {
		targets := b.pullTargets(id, want)
		if len(pull.With) > 0 && !slices.Contains(pull.With, id) {
			targets = slices.DeleteFunc(targets, func(t string) bool { return !slices.Contains(pull.With, t) })
		}
		if len(targets) == 0 {
			continue
		}
		chance := b.pullChance(id, want, pull.Strength)
		fits = append(fits, pullFit{want: want, targets: len(targets), chance: chance,
			who:     targets[seededSample(b.Seed, "pull/who/"+want+"/"+id, uint64(day))%uint64(len(targets))],
			follows: int(seededSample(b.Seed, "pull/follow/"+want+"/"+id, uint64(day))%100) < chance})
	}
	return fits
}

// The player's pull (story pulls, step 4). The player feels the town's
// story by the same rule as anyone, and reads it as a line of narration
// once a day, from six in the morning: “You find yourself thinking about
// what Wei told you.” It names a thought, never a task, and the player
// chooses whether to follow it. How strong it is never shows.
const pullFeltFrom = 6 * 60 // The pull is felt from six in the morning.

// feelStoryPull is the line the player reads as the town's story pulls
// them, once a day, or "". It marks the day felt.
func (b *Town) feelStoryPull(actor string, tick int64) string {
	e := b.Entities[actor]
	day := townDay(tick)
	if actor != b.playerID() || !b.sized() || e.PullFeltDay >= day || e.Asleep || b.ClockMinute(tick) < pullFeltFrom {
		return ""
	}
	want, who := b.pulled(actor, day)
	if want == "" {
		return ""
	}
	line := b.pullLine(actor, want, who)
	if line == "" {
		return ""
	}
	e.PullFeltDay = day
	b.Entities[actor] = e
	return line
}

// pullLine words a want as a thought, from what the player knows.
func (b *Town) pullLine(actor, want, who string) string {
	vars := map[string]string{"who": b.called(who)}
	switch want {
	case pullTell:
		return b.fillPhrase("story-pull-tell", "You find yourself wanting to tell "+vars["who"]+" what you heard.", vars)
	case pullCheck:
		for _, r := range slices.Backward(b.openRumors(actor)) {
			if r.Witness == who && r.Subject != "" {
				vars["teller"] = b.called(r.Subject)
				return b.fillPhrase("story-pull-check", "You find yourself thinking about what "+vars["teller"]+" told you.", vars)
			}
		}
		return ""
	case pullConfront:
		return b.fillPhrase("story-pull-confront", "You find yourself thinking about the lie "+vars["who"]+" told you.", vars)
	case pullVisit, pullGoal:
		return b.fillPhrase("story-pull-visit", "You find yourself wondering how "+vars["who"]+" is getting on.", vars)
	}
	return ""
}

var storyPullPhraseIDs = []string{"story-pull-tell", "story-pull-check", "story-pull-confront", "story-pull-visit"}

// validPullFelt checks the mark: only the player, in a sized town.
func (b *Town) validPullFelt(id string, e SpatialEntity) error {
	if e.PullFeltDay == 0 {
		return nil
	}
	if !b.sized() || id != b.playerID() || e.PullFeltDay < 0 {
		return fmt.Errorf("invalid story pull for %q", id)
	}
	return nil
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
	case pullGoal:
		return b.goalPullTargets(id)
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
