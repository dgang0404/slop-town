// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"errors"
	"maps"
	"slices"
)

// The talk printouts (docs/plans/talk-printouts.md, roadmap step 10): short
// scenes of talk alone, for the owner to read for coherence, flow and tone.
// Each scene is set up the way the tests set one up, by a developer's tool:
// someone is picked among the townsfolk where the scene is, the player is
// put beside them, and how the two feel about each other is set. From there
// everything is played by the game's own rules. Nothing in a game calls
// this; it is for the printouts alone.

// TalkStage is how a scene begins.
type TalkStage struct {
	Where  string // A kind of place, as placeKind gives it ("street", "pub"), "field" for the town's field, or "work" for a coworker on shift (someone at their work, if the player has none); "" for anywhere.
	Pick   int    // Which of the townsfolk who fit, in the town's order.
	Liking int    // How much the two like each other, 1 to 10; 0 leaves it as the town has it.
	Trust  int    // How far each trusts the other's word; 0 leaves it.
	Mood   int    // The townsperson's mood, -3 to 3.
	Drawn  int    // How drawn to each other they are, 1 to 10; 0 leaves it.
	Row    bool   // They fell out yesterday.
	Pair   bool   // Two townsfolk who talk to each other, with the player standing by.
	// Strangers: the two have never met. Someone who isn't family, a friend
	// or a regular of the player's, and neither knows the other from before;
	// Liking and Trust are left unset, as between people who've never met.
	Strangers bool
}

// StagedTalk is who a scene is with, and where.
type StagedTalk struct {
	With, Second string // The townsperson, and for a pair the second.
	Where        string // The kind of place they're in.
}

var errNobodyToStage = errors.New("nobody there fits the scene")

// StageTalk sets a scene up. It changes the town, as a test does.
func (c *Coordinator) StageTalk(st TalkStage) (StagedTalk, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.town.stageTalk(st)
}

func (b *Town) stageTalk(st TalkStage) (StagedTalk, error) {
	player := b.playerID()
	work := b.workplaceOf(player)
	fits := func(id string) bool {
		e := b.Entities[id]
		if id == player || e.Kind != Actor || b.homeOf(id) == nil || e.Asleep || e.Dead || e.Gone || e.Placement.HolderID != "" {
			return false
		}
		if st.Strangers && (b.isFamily(id, player) || e.Bonds[player].Rank > 0 || b.Entities[player].Bonds[id].Rank > 0 || b.regulars(id, player) || b.introducedTo(id, player) || b.introducedTo(player, id)) {
			return false // Someone they'd know however the town began.
		}
		kind := b.placeKind(e.Placement.Cell)
		switch st.Where {
		case "": // Anywhere but someone's home.
			return kind != PlaceHome
		case "field": // On the town's field, where the bugs and games are.
			return b.onField(id)
		case "work": // A coworker on shift, or with no work of their own, someone at theirs.
			theirs := b.workplaceOf(id)
			return theirs != nil && (work == nil || theirs == work) && kind == theirs.Kind && kind != PlaceStreet
		}
		return kind == st.Where
	}
	var found []string
	for _, id := range b.sortedActors() {
		if fits(id) {
			found = append(found, id)
		}
	}
	if len(found) == 0 {
		return StagedTalk{}, errNobodyToStage
	}
	with := found[st.Pick%len(found)]
	staged := StagedTalk{With: with, Where: b.placeKind(b.Entities[with].Placement.Cell)}
	at := b.Entities[with].Placement.Cell
	if st.Pair {
		second := ""
		for _, id := range found {
			if id != with {
				second = id
				break
			}
		}
		if second == "" {
			return StagedTalk{}, errNobodyToStage
		}
		next, ok := b.besideSquare(at, nil)
		if !ok {
			return StagedTalk{}, errNobodyToStage
		}
		b.putForTalk(second, next)
		staged.Second = second
		b.stageFeelings(with, second, st)
		mine, ok := b.besideSquare(at, []CellPosition{next})
		if !ok {
			return StagedTalk{}, errNobodyToStage
		}
		b.putForTalk(player, mine)
		return staged, nil
	}
	mine, ok := b.besideSquare(at, nil)
	if !ok {
		return StagedTalk{}, errNobodyToStage
	}
	b.putForTalk(player, mine)
	b.stageFeelings(with, player, st)
	if st.Strangers {
		b.unmeet(with, player)
	}
	return staged, nil
}

// unmeet makes two people strangers: neither knew the other before the
// town began, and neither has feelings for the other yet.
func (b *Town) unmeet(a, z string) {
	for _, pair := range [][2]string{{a, z}, {z, a}} {
		e := b.Entities[pair[0]]
		e.KnownBefore = slices.DeleteFunc(slices.Clone(e.KnownBefore), func(id string) bool { return id == pair[1] })
		if len(e.KnownBefore) == 0 {
			e.KnownBefore = nil
		}
		e.Affection, e.Trust = maps.Clone(e.Affection), maps.Clone(e.Trust)
		delete(e.Affection, pair[1])
		delete(e.Trust, pair[1])
		if len(e.Affection) == 0 {
			e.Affection = nil // None at all is kept as none (affection.go).
		}
		if len(e.Trust) == 0 {
			e.Trust = nil
		}
		e.AffectionFade = b.renewed(e.AffectionFade, e.Affection, pair[1], b.affectionStepOf(pair[0]))
		e.TrustFade = b.renewed(e.TrustFade, e.Trust, pair[1], b.trustStepOf(pair[0]))
		b.Entities[pair[0]] = e
	}
}

// besideSquare is a floor square next to a square, not one of those taken.
func (b *Town) besideSquare(at CellPosition, taken []CellPosition) (CellPosition, bool) {
	for _, d := range []Direction{East, West, South, North} {
		next, _ := at.neighbor(d)
		free := b.isFloorCell(next)
		for _, t := range taken {
			free = free && t != next
		}
		if free {
			return next, true
		}
	}
	return CellPosition{}, false
}

func (b *Town) putForTalk(id string, at CellPosition) {
	e := b.Entities[id]
	e.Placement = Placement{Cell: at}
	b.Entities[id] = e
}

// stageFeelings sets how two people feel about each other, both ways, and
// the first one's mood.
func (b *Town) stageFeelings(a, z string, st TalkStage) {
	for _, pair := range [][2]string{{a, z}, {z, a}} {
		e := b.Entities[pair[0]]
		if st.Liking > 0 {
			e.Affection = maps.Clone(e.Affection)
			e.Affection = setTo(e.Affection, pair[1], st.Liking)
			e.AffectionFade = b.renewed(e.AffectionFade, e.Affection, pair[1], b.affectionStepOf(pair[0])) // Its own while before it fades (fading.go).
		}
		if st.Trust != 0 {
			e.Trust = setTo(maps.Clone(e.Trust), pair[1], st.Trust)
			e.TrustFade = b.renewed(e.TrustFade, e.Trust, pair[1], b.trustStepOf(pair[0]))
		}
		if st.Drawn > 0 {
			e.DrawnTo = setTo(maps.Clone(e.DrawnTo), pair[1], st.Drawn)
		}
		if st.Row {
			e.Rows = setDay(e.Rows, pair[1], max(1, townDay(b.now)-1)) // Yesterday, or the first day.
		}
		if pair[0] == a {
			e.Mood, e.MoodFade = max(-3, min(3, st.Mood)), 0
			if e.Mood != 0 {
				e.MoodFade = b.moodStepFor(pair[0], e.Mood) // Its own while before it eases (mood.go).
			}
		}
		b.Entities[pair[0]] = e
	}
}

func setTo(m map[string]int, key string, value int) map[string]int {
	if m == nil {
		m = map[string]int{}
	}
	m[key] = value
	return m
}
