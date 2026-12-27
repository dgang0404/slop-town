// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Talk of the gangs, with the brawler's pack (docs/plans/mods.md). Anyone can
// ask someone they know whose corner is whose, and once they know of a gang,
// who runs with it. People say if they like whoever's asking, and are wary
// if not. One of a gang owns to their own corner, names nobody of theirs, and
// nobody names their friends or their family. What's been said is
// remembered, and comes back on a close look at whoever was named.
const (
	gangAskTopic = "gang-ask/" // And what's asked: whose corner, or who.
	gangCorner   = "corner"
	gangWho      = "who"
	gangTurfSaid = "turf:" // What was told: a gang's place,
	gangOneSaid  = "one:"  // or somebody in it.
	gangSays     = 9       // What asking has to beat, when the two aren't friends.
)

var gangTalkIDs = []string{"words-gang_ask_corner", "words-gang_ask_who", "words-gang_corner", "words-gang_corner_own", "words-gang_one", "words-gang_wont", "words-gang_dunno", "gang-known", "gang-known-corner"}

func gangAskLine(line SpeechLine) bool { return strings.HasPrefix(line.Topic, gangAskTopic) }

// gangHeard is whether someone's been told of a gang's place, or is one of it.
func (b *Town) gangHeard(id string, g int) bool {
	_, heard := b.Entities[id].GangsHeard[b.Gangs[g].Turf]
	return heard || b.gangOf(id) == g
}

// gangAsks are the questions, for what they don't know and didn't ask this
// person today.
func (b *Town) gangAsks(id, other string) []DialogueChoice {
	if !b.brawls() || len(b.Gangs) == 0 || other == b.playerID() || !b.knowsForTalk(id, other) || b.isChild(id) || b.isChild(other) ||
		b.isOfficer(id) || b.isOfficer(other) || b.Entities[id].Bonds[other].GangAsked == townDay(b.now) {
		return nil
	}
	var corner, who bool
	for g := range b.Gangs {
		if !b.gangHeard(id, g) {
			corner = true
		} else if b.gangOf(id) != g && slices.ContainsFunc(b.Gangs[g].Members, func(m string) bool { return !slices.Contains(b.Entities[id].GangsHeard[b.Gangs[g].Turf], m) }) {
			who = true
		}
	}
	key := fmt.Sprintf("%s/%s/%d", id, other, townDay(b.now))
	var out []DialogueChoice
	for _, ask := range []struct {
		what string
		can  bool
	}{{gangCorner, corner}, {gangWho, who}} {
		if ask.can && b.hasWordList("gang_ask_"+ask.what) {
			out = append(out, DialogueChoice{Line: SpeechLine{Topic: gangAskTopic + ask.what, Intent: "personal", Tone: "curious"}, Words: b.pickWord("gang_ask_"+ask.what, key)})
		}
	}
	return out
}

// gangAsked is the question and what they say to it.
func (b *Town) gangAsked(id, other string, c DialogueChoice) spatialEffect {
	what, day := strings.TrimPrefix(c.Line.Topic, gangAskTopic), townDay(b.now)
	x := Exchange{Statement: c.Line, Words: c.Words, Delivery: bornWont}
	list, vars := "gang_wont", map[string]string{}
	them, own := b.Entities[other], b.gangOf(other)
	if !b.distrusts(other, id) && (b.likes(other, id) || b.check("gang/"+other+"/"+id+"/"+what, uint64(day), gangSays, modifier(them.Outgoing), modifier(them.Warm))) {
		list = "gang_dunno"
		for _, g := range b.gangsFrom(other, day) {
			turf := b.Gangs[g].Turf
			if what == gangCorner && !b.gangHeard(id, g) {
				if list = "gang_corner"; own == g {
					list = "gang_corner_own"
				}
				x.Delivery, vars["corner"] = gangTurfSaid+turf, b.cornerWords(turf)
				break
			}
			if what == gangWho && b.gangHeard(id, g) && b.gangOf(id) != g {
				if own == g {
					list = "gang_wont" // Not of their own.
					continue
				}
				if m := b.wouldName(other, id, g); m != "" {
					x.Delivery, list = gangOneSaid+m, "gang_one"
					vars["one"], vars["corner"] = b.personName(m), b.cornerWords(turf)
					break
				}
			}
		}
	}
	x.Reply = capitalize(fillVars(b.pickWord(list, fmt.Sprintf("%s/%s/%d", other, id, day)), vars))
	return b.socialEffect(id, other, x)
}

// gangsFrom is the gangs in the order someone would think of them: their own
// first, then by the day.
func (b *Town) gangsFrom(id string, day int64) []int {
	var order []int
	for g := range b.Gangs {
		order = append(order, g)
	}
	shuffle(b.Seed, fmt.Sprintf("gang/talk/%s/%d", id, day), order)
	if own := b.gangOf(id); own >= 0 {
		order = slices.DeleteFunc(order, func(g int) bool { return g == own })
		order = append([]int{own}, order...)
	}
	return order
}

// wouldName is one of a gang someone would name to another: somebody they
// know, sooner one they don't care for, and nobody of theirs or already told.
func (b *Town) wouldName(id, to string, g int) (best string) {
	e, told := b.Entities[id], b.Entities[to].GangsHeard[b.Gangs[g].Turf]
	for _, m := range b.Gangs[g].Members {
		if m == id || m == to || slices.Contains(told, m) || !b.knowsForTalk(id, m) || b.likes(id, m) || b.isFamily(id, m) {
			continue
		}
		if best == "" || e.Affection[m] < e.Affection[best] {
			best = m
		}
	}
	return best
}

// cornerWords is a gang's place in talk: “the corner by the tailor's”.
func (b *Town) cornerWords(turf string) string {
	if b.turfIndoors(turf) {
		return "the " + b.shopName(b.businessOn(turf))
	}
	return "the corner by the " + b.shopName(b.businessOn(turf))
}

// noteGangTalk keeps what was said, on whoever asked.
func (b *Town) noteGangTalk(event Event) {
	x := event.Payload.Dialogue
	if !gangAskLine(x.Statement) || x.Delivery == "" {
		return
	}
	turf, isTurf := strings.CutPrefix(x.Delivery, gangTurfSaid)
	one, isOne := strings.CutPrefix(x.Delivery, gangOneSaid)
	if isOne {
		if g := b.gangOf(one); g >= 0 {
			turf = b.Gangs[g].Turf
		} else {
			isOne = false
		}
	}
	if !isTurf && !isOne {
		b.changeBond(event.ActorID, event.Payload.Target, func(r *Bond) { r.GangAsked = townDay(event.Tick) })
		return
	}
	e := b.Entities[event.ActorID]
	heard := map[string][]string{} // Replaced, not changed in place: staged turns share it.
	for t, who := range e.GangsHeard {
		heard[t] = who
	}
	if isOne && !slices.Contains(heard[turf], one) {
		heard[turf] = append(slices.Clip(heard[turf]), one)
	} else if _, ok := heard[turf]; !ok {
		heard[turf] = []string{}
	}
	e.GangsHeard = heard
	b.Entities[event.ActorID] = e
}

// gangKnown is what someone's been told of another's company, on a close look.
func (b *Town) gangKnown(id, other string) string {
	for _, turf := range sortedTurfs(b.Entities[id].GangsHeard) {
		if slices.Contains(b.Entities[id].GangsHeard[turf], other) && b.businessOn(turf) != nil {
			return b.fillPhrase("gang-known", "You've heard they run with the lot at {corner}.", map[string]string{"corner": b.cornerWords(turf)})
		}
	}
	return ""
}

// gangGround is what someone on a gang's ground has heard of it.
func (b *Town) gangGround(id string) string {
	for g := range b.Gangs {
		if _, heard := b.Entities[id].GangsHeard[b.Gangs[g].Turf]; heard && b.gangOf(id) != g && b.onTurf(b.Gangs[g], b.Entities[id].Placement.Cell) {
			return b.fillPhrase("gang-known-corner", "You've heard whose place this is of an evening.", nil)
		}
	}
	return ""
}

func sortedTurfs(heard map[string][]string) []string {
	var all []string
	for turf := range heard {
		all = append(all, turf)
	}
	slices.Sort(all)
	return all
}

func (b *Town) validGangsHeard(id string, e SpatialEntity) error {
	for turf, who := range e.GangsHeard {
		if !b.brawls() || b.businessOn(turf) == nil || slices.ContainsFunc(who, func(m string) bool { return m == id || b.Entities[m].Kind != Actor }) {
			return fmt.Errorf("invalid talk of a gang for %q", id)
		}
	}
	return nil
}
