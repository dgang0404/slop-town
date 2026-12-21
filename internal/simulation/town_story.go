// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// The town's story (docs/plans/narration-engine.md, story pulls, step 1).
// In a sized town the simulation keeps one story for the whole town, as
// things happen, beside each character's own (plays.go):
//   - Town-wide moments. Things people do that others could see or hear
//     of: going into a place, two people meeting, being let in, a rumour
//     told or a lie found out, a face slipping, a confrontation, a
//     confidence, condolences, a death, someone's goal coming true, the
//     truth named. A private feeling isn't one. Each moment counts once,
//     however many saw it.
//   - Every play at once. Each play the town allows goes on as its stages'
//     moments come, in order, as a character's does. The town's play is
//     the one whose stages were reached by the weightiest moments, by the
//     story's weights (story.go): a death weighs more than going somewhere
//     and meeting someone together, so a found body brings Hamlet to the
//     front (the owner's decision, 11 December 2026). On a tie, the one
//     gone furthest, then the one that got there first, then a seeded draw
//     for each part (list order in a single story). The stage after the last one reached is the one it waits for.
//   - The stage waited for pulls townsfolk toward actions that reach it
//     (pull.go). The story is saved with the town, and shown by `sloptown
//     beats` for developers.

// Several stories in a big town (the owner, 14 December 2026). A town
// keeps one story for each seeded 40 to 80 of its townsfolk, never more
// than it has streets. Each story belongs to a part of the town: the
// streets are shared out among the stories by the seed, and a story's
// people are those who live on its streets. A moment counts in the story
// of everyone in it, so where people from two parts meet, both stories go
// on, and someone can be in more than one. Each part's story picks its own
// play and stage, and pulls its own people (pull.go); the player is pulled
// by the story of the street they live on. A town with one story keeps it
// in Plays, as before; with several, each part's is in Parts, in order.
const storyPerLeast, storyPerMost = 40, 80 // Townsfolk for each story in a big town.

// TownStory is how far the town's days have gone into each play.
type TownStory struct {
	Plays []TownPlay   `json:"plays,omitempty"`
	Parts [][]TownPlay `json:"parts,omitempty"` // With several stories: each part's plays, by part.
}

// storyCount is how many stories the town keeps.
func (b *Town) storyCount() int {
	folk := 0
	for id := range b.Entities {
		if b.isTownsfolk(id) {
			folk++
		}
	}
	per := storyPerLeast + int(seededSample(b.Seed, "story/per", 0)%(storyPerMost-storyPerLeast+1))
	return max(1, min((folk+per-1)/per, 1+len(b.SideStreets)))
}

// storyPartOf is the part of town whose story someone belongs to: the one
// with the street they live on, or the main street's.
func (b *Town) storyPartOf(id string, parts int) int {
	street := b.FloorID
	if h := b.homeOf(id); h != nil && b.sideStreetOn(h.Outside.FloorID) != nil {
		street = h.Outside.FloorID
	}
	return b.storyPartOfStreet(street, parts)
}

// storyPartOfStreet is the part of town a street is in: the streets in a
// seeded order, shared out in turn.
func (b *Town) storyPartOfStreet(street string, parts int) int {
	if parts <= 1 {
		return 0
	}
	streets := append([]string{b.FloorID}, b.sideStreetFloors()...)
	slices.SortStableFunc(streets, func(x, y string) int {
		a, c := seededSample(b.Seed, "story/street/"+x, 0), seededSample(b.Seed, "story/street/"+y, 0)
		switch {
		case a < c:
			return -1
		case a > c:
			return 1
		}
		return strings.Compare(x, y)
	})
	return max(0, slices.Index(streets, street)) % parts
}

// sideStreetFloors are the side streets' floors.
func (b *Town) sideStreetFloors() []string {
	var floors []string
	for _, s := range b.SideStreets {
		floors = append(floors, s.FloorID)
	}
	return floors
}

// streetNameOnFloor is a street's name, by its floor.
func (b *Town) streetNameOnFloor(floor string) string {
	return b.streetNameOn(CellPosition{FloorID: floor})
}

// playsOf are the plays of the story someone belongs to.
func (b *Town) playsOf(id string) []TownPlay {
	if b.TownStory == nil {
		return nil
	}
	if len(b.TownStory.Parts) == 0 {
		return b.TownStory.Plays
	}
	return b.TownStory.Parts[b.storyPartOf(id, len(b.TownStory.Parts))]
}

// TownPlay is the town's progress in one play.
type TownPlay struct {
	Play    string   `json:"play"`
	Reached []int64  `json:"reached"`        // The tick each stage was reached, in order.
	Kinds   []string `json:"kinds"`          // The kind of moment that reached each stage.
	With    []string `json:"with,omitempty"` // Who the last stage was reached with, for a stage that asks for the same.
}

// townMoment is one town-wide moment.
type townMoment struct {
	tick int64
	kind string   // A beat kind (beats.go).
	who  []string // The people in it.
}

// followTownStory takes this turn's town-wide moments into the town's story.
func (b *Town) followTownStory(before *Town, events []Event) {
	moments := b.townMoments(before, events)
	if len(moments) == 0 {
		return
	}
	story := TownStory{}
	if b.TownStory != nil {
		story.Plays = slices.Clone(b.TownStory.Plays)
		story.Parts = slices.Clone(b.TownStory.Parts)
	}
	parts := b.storyCount()
	if parts <= 1 {
		story.Plays = b.advancePlays(story.Plays, moments)
		b.TownStory = &story
		return
	}
	if len(story.Parts) != parts {
		story.Parts = make([][]TownPlay, parts)
	}
	for part := range parts {
		var theirs []townMoment
		for _, m := range moments {
			if slices.ContainsFunc(m.who, func(id string) bool { return b.storyPartOf(id, parts) == part }) {
				theirs = append(theirs, m)
			}
		}
		if len(theirs) > 0 {
			story.Parts[part] = b.advancePlays(slices.Clone(story.Parts[part]), theirs)
		}
	}
	b.TownStory = &story
}

// advancePlays takes moments into a story's plays.
func (b *Town) advancePlays(plays []TownPlay, moments []townMoment) []TownPlay {
	for _, play := range b.playList() {
		if slices.ContainsFunc(play.Themes, func(t string) bool { return !b.allows(t) }) {
			continue
		}
		i := slices.IndexFunc(plays, func(p TownPlay) bool { return p.Play == play.ID })
		progress := TownPlay{Play: play.ID}
		if i >= 0 {
			progress = plays[i]
		}
		reached := len(progress.Reached)
		for _, m := range moments {
			if len(progress.Reached) == len(play.Stages) {
				break
			}
			stage := play.Stages[len(progress.Reached)]
			if !stage.matches(Beat{Kind: m.kind}) || stage.Same && len(progress.With) > 0 &&
				!slices.ContainsFunc(m.who, func(id string) bool { return slices.Contains(progress.With, id) }) {
				continue
			}
			progress.Reached = append(slices.Clip(progress.Reached), m.tick)
			progress.Kinds = append(slices.Clip(progress.Kinds), m.kind)
			if len(m.who) > 0 {
				progress.With = m.who
			}
		}
		switch {
		case len(progress.Reached) == reached:
		case i >= 0:
			plays[i] = progress
		default:
			plays = append(plays, progress)
		}
	}
	return plays
}

// townMoments are the town-wide moments in this turn's events, and in the
// notebook entries written this turn, each once.
func (b *Town) townMoments(before *Town, events []Event) []townMoment {
	var moments []townMoment
	seen := map[string]bool{}
	add := func(tick int64, sequence uint64, kind string, who ...string) {
		key := fmt.Sprint(kind, "/", sequence)
		if seen[key] {
			return
		}
		seen[key] = true
		moments = append(moments, townMoment{tick: tick, kind: kind, who: slices.DeleteFunc(who, func(id string) bool { return id == "" })})
	}
	for _, e := range events {
		p := e.Payload
		switch e.Kind {
		case "crime_committed":
			add(e.Tick, e.Sequence, BeatOwnDeed, e.ActorID)
		case "item_given":
			if p.Reward != "" || p.Errand != "" {
				add(e.Tick, e.Sequence, BeatHelped, e.ActorID, p.HolderID)
			}
		case "actor_arrested":
			add(e.Tick, e.Sequence, BeatTaken, p.Target, e.ActorID)
		case "actor_introduced":
			add(e.Tick, e.Sequence, BeatMet, e.ActorID, p.Target)
		case "body_found":
			add(e.Tick, e.Sequence, BeatDeath, e.ActorID)
		case goalReached:
			add(e.Tick, e.Sequence, BeatGoal, e.ActorID)
		case "council_met":
			if x := p.Seat; x != nil && x.Winner != "" && x.Winner != x.Subject {
				add(e.Tick, e.Sequence, BeatOffice, x.Winner, x.Subject) // A rise to office (council_seat.go).
			}
		case "mystery_accused":
			if p.Verdict == verdictSolved {
				add(e.Tick, e.Sequence, BeatSolved, e.ActorID, p.Target)
			}
		case "actors_conversed":
			if kind := exchangeBeat(e); kind != "" {
				add(e.Tick, e.Sequence, kind, e.ActorID, p.Target)
			}
			x := p.Dialogue
			switch x.Statement.Intent {
			case confrontIntent:
				if x.Response == confessed {
					add(e.Tick, e.Sequence, BeatConfessed, e.ActorID, p.Target)
				} else {
					add(e.Tick, e.Sequence, BeatConfront, e.ActorID, p.Target)
				}
			case confideIntent:
				add(e.Tick, e.Sequence, BeatConfided, e.ActorID, p.Target)
			case condoleIntent:
				if b.hasGrief() {
					add(e.Tick, e.Sequence, BeatCondoled, e.ActorID, p.Target)
				}
			}
		}
		if place := b.beatPlace(e); place != "" {
			add(e.Tick, e.Sequence, BeatPlace, e.ActorID)
			if e.Kind == "door_knocked" {
				add(e.Tick, e.Sequence, BeatLetIn, e.ActorID, b.hostOf(place, e.ActorID))
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(b.Notebooks)) {
		notes := b.Notebooks[id]
		from := len(before.Notebooks[id])
		if from > len(notes) {
			continue
		}
		for _, n := range notes[from:] {
			switch {
			case n.Witness != "" && n.Checked == 0 && n.Alibi:
				add(n.Tick, n.SourceSequence, BeatAlibi, n.Subject)
			case n.Witness != "" && n.Checked == 0:
				add(n.Tick, n.SourceSequence, BeatRumor, n.Subject)
			case n.Checked != 0 && n.Denied:
				add(n.Tick, n.SourceSequence, BeatLieFound, n.Subject)
			case n.Action == SightExpression && n.Expression == glancedAway:
				add(n.Tick, n.SourceSequence, BeatSlip, n.Subject)
			}
		}
	}
	slices.SortStableFunc(moments, func(x, y townMoment) int { return int(x.tick - y.tick) })
	return moments
}

// TownPlayNow is the play the town's days resemble most, for the player's
// part of town, and the stage it waits for: an index into its stages, or
// len(Stages) when it's told out.
func (b *Town) TownPlayNow() (Play, TownPlay, bool) { return b.playFor(b.playerID()) }

func (b *Town) playFor(id string) (Play, TownPlay, bool) {
	part := -1
	if b.TownStory != nil && len(b.TownStory.Parts) > 0 {
		part = b.storyPartOf(id, len(b.TownStory.Parts))
		return b.playNow(b.TownStory.Parts[part], part)
	}
	return b.playNow(b.playsOf(id), part)
}

// playNow is the play a story's days resemble most.
func (b *Town) playNow(plays []TownPlay, part int) (Play, TownPlay, bool) {
	var best TownPlay
	var bestPlay Play
	found := false
	for _, play := range b.playList() {
		i := slices.IndexFunc(plays, func(p TownPlay) bool { return p.Play == play.ID })
		if i < 0 {
			continue
		}
		p := plays[i]
		n, m := len(p.Reached), len(best.Reached)
		w, bw := p.weight(), best.weight()
		winsTie := false
		if part >= 0 && found && w == bw && n == m && p.Reached[n-1] == best.Reached[m-1] {
			// Rank by identity, so reordering the list cannot change the winner.
			rank := func(key string) uint64 { return seededSample(b.Seed, "story/tie/"+key, uint64(part)) }
			winsTie = rank(p.Play) > rank(best.Play)
		}
		if !found || w > bw || w == bw && (n > m || n == m && p.Reached[n-1] < best.Reached[m-1]) || winsTie {
			best, bestPlay, found = p, play, true
		}
	}
	return bestPlay, best, found
}

// TownStoryLines describe the town's story for developer tools: each
// part's, with several.
func (b *Town) TownStoryLines() []string {
	if b.TownStory == nil || len(b.TownStory.Parts) == 0 {
		var plays []TownPlay
		if b.TownStory != nil {
			plays = b.TownStory.Plays
		}
		return b.storyLines(plays, -1)
	}
	var lines []string
	for part, plays := range b.TownStory.Parts {
		var streets []string
		for _, s := range append([]string{b.FloorID}, b.sideStreetFloors()...) {
			if b.storyPartOfStreet(s, len(b.TownStory.Parts)) == part {
				streets = append(streets, b.streetNameOnFloor(s))
			}
		}
		lines = append(lines, fmt.Sprintf("Story %d of %d (%s):", part+1, len(b.TownStory.Parts), strings.Join(streets, ", ")))
		for _, line := range b.storyLines(plays, part) {
			lines = append(lines, "  "+line)
		}
	}
	return lines
}

// storyLines describe one story's plays.
func (b *Town) storyLines(plays []TownPlay, part int) []string {
	play, progress, ok := b.playNow(plays, part)
	if !ok {
		return nil
	}
	reached := len(progress.Reached)
	stage := play.Stages[reached-1]
	line := fmt.Sprintf("Town's play: %s, stage %d of %d, %q, since %s, weight %d", play.Name, reached, len(play.Stages), stage.Title, b.momentWhen(progress.Reached[reached-1]), progress.weight())
	if reached < len(play.Stages) {
		line += fmt.Sprintf("; waiting for %q", play.Stages[reached].Title)
	}
	lines := []string{line}
	for _, p := range plays {
		if p.Play == progress.Play {
			continue
		}
		if i := slices.IndexFunc(b.playList(), func(x Play) bool { return x.ID == p.Play }); i >= 0 {
			other := b.playList()[i]
			lines = append(lines, fmt.Sprintf("Also: %s, stage %d of %d, %q, weight %d", other.Name, len(p.Reached), len(other.Stages), other.Stages[len(p.Reached)-1].Title, p.weight()))
		}
	}
	return lines
}

// weight is how much the moments that reached the play's stages weigh together.
func (p TownPlay) weight() int {
	total := 0
	for _, kind := range p.Kinds {
		total += beatWeights[kind]
	}
	return total
}

func (b *Town) momentWhen(tick int64) string {
	d := b.dateAt(tick)
	minute := b.ClockMinute(tick)
	return fmt.Sprintf("day %d of %s, %d:%02d", d.Day, d.Season, minute/60, minute%60)
}

// validTownStory checks a saved town story against the town's plays.
func (b *Town) validTownStory() error {
	if b.TownStory == nil {
		return nil
	}

	if len(b.TownStory.Parts) > 0 && (len(b.TownStory.Plays) > 0 || len(b.TownStory.Parts) != b.storyCount()) {
		return fmt.Errorf("invalid town stories: %d parts", len(b.TownStory.Parts))
	}
	for _, plays := range append([][]TownPlay{b.TownStory.Plays}, b.TownStory.Parts...) {
		if err := b.validPlays(plays); err != nil {
			return err
		}
	}
	return nil
}

// validPlays checks one story's plays.
func (b *Town) validPlays(plays []TownPlay) error {
	seen := map[string]bool{}
	for _, p := range plays {
		i := slices.IndexFunc(b.playList(), func(x Play) bool { return x.ID == p.Play })
		if i < 0 || seen[p.Play] || len(p.Reached) == 0 || len(p.Reached) > len(b.playList()[i].Stages) || len(p.With) > 2 ||
			len(p.Kinds) != len(p.Reached) || slices.ContainsFunc(p.Kinds, func(k string) bool { _, ok := beatWeights[k]; return !ok }) {
			return fmt.Errorf("invalid town story play %q", p.Play)
		}
		seen[p.Play] = true
		for j, tick := range p.Reached {
			if tick < 0 || j > 0 && tick < p.Reached[j-1] {
				return fmt.Errorf("invalid town story play %q", p.Play)
			}
		}
		for _, id := range p.With {
			if b.Entities[id].Kind != Actor {
				return fmt.Errorf("invalid town story play %q", p.Play)
			}
		}
	}
	return nil
}
