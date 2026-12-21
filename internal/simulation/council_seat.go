// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Standing for a seat (docs/plans/council-and-care.md, part 3). A seat comes
// up when its term ends, and the next meeting takes it first. Whoever holds
// it stands again, unless the seed has them step down; anyone who put their
// name down at the hall stands too, the player among them; and now and then
// someone well known stands on the night. Each says their piece, then
// everyone grown at the meeting puts a hand up for the one they like and
// trust most. The most hands take the seat for a new term; a member who
// loses goes back to being one of the town. Nobody is seated for the
// player's sake, and the player's own hand goes for whoever they spoke for.

var (
	stepsDown   = seededNumber{"steps down", 10, 30} // Out of a hundred: how likely a member is to stand down when their term is up.
	standsOnNow = seededNumber{"stands up", 15, 40}  // Out of a hundred: how likely someone well known is to stand on the night.
)

// seatMatter is the first seat whose term is up by this day, with who stands.
func (b *Town) seatMatter(day int64) (CouncilMatter, bool) {
	c := b.Council
	if c == nil {
		return CouncilMatter{}, false
	}
	for _, s := range c.Seats {
		if s.Until > day {
			continue
		}
		var stand []string
		if seededSample(b.Seed, fmt.Sprintf("council/steps-down/%s/%d", s.ID, s.Until), 0)%100 >= uint64(b.numberOf(s.ID, stepsDown)) && !b.Entities[s.ID].Dead {
			stand = append(stand, s.ID)
		}
		for _, id := range c.Standing {
			if !slices.Contains(stand, id) && !b.Entities[id].Dead {
				stand = append(stand, id)
			}
		}
		if id := b.standsOnTheNight(day, stand); id != "" {
			stand = append(stand, id)
		}
		return CouncilMatter{Kind: "seat", Subject: s.ID, Candidates: stand}, true
	}
	return CouncilMatter{}, false
}

// standsOnTheNight is someone well known, not on the council, who stands
// when a seat comes up, or nobody.
func (b *Town) standsOnTheNight(day int64, already []string) string {
	if seededSample(b.Seed, "council/stands-up", uint64(day))%100 >= uint64(b.numberOf(fmt.Sprint(day), standsOnNow)) {
		return ""
	}
	best, bestScore := "", -1
	for _, id := range b.sortedActors() {
		if id == b.playerID() || b.isChild(id) || b.onCouncil(id) || slices.Contains(already, id) || b.Entities[id].Dead {
			continue
		}
		score := b.councilStanding(id) + b.rangeFor(fmt.Sprintf("council/stands-up/%s/%d", id, day), 0, 6)
		if score > bestScore {
			best, bestScore = id, score
		}
	}
	return best
}

// seatWords is how the chair puts a seat: "Ada Moss's seat, with Ada Moss
// and Tom Reed standing".
func (b *Town) seatWords(x CouncilMatter) string {
	var names []string
	for _, id := range x.Candidates {
		if id == b.playerID() {
			names = append(names, "you")
		} else {
			names = append(names, b.theName(id))
		}
	}
	vars := map[string]string{"holder": b.theName(x.Subject), "standing": listWords(names)}
	if len(names) == 0 {
		return b.fillPhrase("council-matter-seat-empty", "the seat {holder} held, with nobody standing", vars)
	}
	return b.fillPhrase("council-matter-seat", "the seat {holder} holds, with {standing} standing", vars)
}

// seatRaised is the chair putting a seat to the meeting.
func (b *Town) seatRaised(chair string, x CouncilMatter) string {
	var names []string
	for _, id := range x.Candidates {
		if id == b.playerID() {
			names = append(names, "you")
		} else {
			names = append(names, b.theName(id))
		}
	}
	vars := map[string]string{"chair": capitalize(b.theName(chair)), "holder": b.theName(x.Subject), "standing": listWords(names)}
	if chair == x.Subject {
		if len(names) == 0 {
			return b.fillPhrase("council-raise-own-none", "{chair} says their own seat has come up, and nobody stands for it.", vars)
		}
		return b.fillPhrase("council-raise-own", "{chair} says their own seat has come up. Standing for it: {standing}.", vars)
	}
	if len(names) == 0 {
		return b.fillPhrase("council-raise-seat-none", "{chair} says the seat {holder} holds has come up, and nobody stands for it.", vars)
	}
	return b.fillPhrase("council-raise-seat", "{chair} says the seat {holder} holds has come up. Standing for it: {standing}.", vars)
}

// candidateSpeaks lets the next who stands say their piece.
func (b *Town) candidateSpeaks(primary Event, events []Event, clock *Timeline, g *CouncilMeeting, tick int64) ([]Event, error) {
	x := g.Matters[g.At]
	for _, id := range x.Candidates {
		if id == b.playerID() || slices.ContainsFunc(g.Voices, func(v CouncilVoice) bool { return v.ID == id }) || !b.atMeeting(id) {
			continue
		}
		g.Voices = append(g.Voices, CouncilVoice{ID: id, For: true})
		line := b.fillPhrase("council-stands-says", "{name} stands and says why the seat should be theirs.", map[string]string{"name": capitalize(b.theName(id))})
		return b.councilEvent(primary, events, clock, g, nil, line)
	}
	return events, nil
}

// handFor is who someone at the meeting puts their hand up for: the one
// they like and trust most, by a lean of their own; a candidate for
// themselves. The player's hand goes as they spoke, or stays down.
func (b *Town) handFor(id string, x CouncilMatter, g *CouncilMeeting) string {
	if slices.Contains(x.Candidates, id) {
		return id
	}
	if id == b.playerID() {
		return ""
	}
	best, bestScore := "", -1<<30
	for _, c := range x.Candidates {
		score := b.Entities[id].Affection[c] + b.rangeFor(fmt.Sprintf("council/hand/%s/%s/%d", id, c, g.Day), 0, 4)
		if b.trusts(id, c) {
			score += 3
		}
		if b.distrusts(id, c) {
			score -= 4
		}
		if b.recognizes(id, c) {
			score += 2
		}
		if slices.ContainsFunc(g.Voices, func(v CouncilVoice) bool { return v.ID == c }) {
			score++ // Heard them speak.
		}
		if score > bestScore {
			best, bestScore = c, score
		}
	}
	return best
}

// seatVote is the show of hands for a seat, and who takes it.
func (b *Town) seatVote(primary Event, events []Event, clock *Timeline, g *CouncilMeeting) ([]Event, error) {
	x := &g.Matters[g.At]
	hands := map[string]int{}
	for _, id := range b.sortedActors() {
		if b.isChild(id) || !b.atMeeting(id) {
			continue
		}
		if c := b.handFor(id, *x, g); c != "" {
			hands[c]++
		}
	}
	c := b.Council.clone()
	winner := ""
	for _, id := range x.Candidates { // Ties go to whoever holds it, then to who stood first.
		if winner == "" || hands[id] > hands[winner] || hands[id] == hands[winner] && id == x.Subject {
			winner = id
		}
	}
	at := slices.IndexFunc(c.Seats, func(s CouncilSeat) bool { return s.ID == x.Subject })
	var line string
	switch {
	case at < 0:
		line = b.phrase("council-seat-gone", "The seat was settled already.")
	case winner == "" || !b.atMeeting(winner) && winner != x.Subject:
		c.Seats = slices.Delete(c.Seats, at, at+1) // Nobody stood: it stands empty until another stands.
		line = b.fillPhrase("council-seat-empty", "Nobody stands for it, and the seat stands empty for now.", nil)
		if len(c.Seats) < 3 { // The council never falls below three; the seat's holder carries on.
			c = b.Council.clone()
			c.Seats[at].Until = g.Day + int64(b.number(councilTerm))
			line = b.fillPhrase("council-seat-kept", "Nobody stands against {name}, who keeps the seat.", map[string]string{"name": b.theName(x.Subject)})
		}
	default:
		c.Seats[at] = CouncilSeat{ID: winner, Since: g.Day, Until: g.Day + int64(b.number(councilTerm))}
		c.Standing = slices.DeleteFunc(c.Standing, func(id string) bool { return id == winner })
		x.Passed = true
		vars := map[string]string{"name": capitalize(b.theName(winner))}
		var tally []string
		for _, id := range x.Candidates {
			who := b.theName(id)
			if id == b.playerID() {
				who = "you"
			}
			tally = append(tally, fmt.Sprintf("%d for %s", hands[id], who))
		}
		line = b.fillPhrase("council-tally", "Hands go up: {tally}.", map[string]string{"tally": listWords(tally)}) + " "
		switch {
		case winner == b.playerID():
			line += b.phrase("council-seat-you", "The seat is yours.")
		case winner == x.Subject:
			line += b.fillPhrase("council-seat-held", "{name} keeps the seat.", vars)
		default:
			line += b.fillPhrase("council-seat-won", "{name} takes the seat.", vars)
		}
		if x.Subject == b.playerID() && winner != x.Subject {
			line += " " + b.phrase("council-seat-you-lost", "Your seat is someone else's now.")
		}
	}
	x.Winner, x.Settled = winner, true
	c.Decided = append(c.Decided, CouncilMatter{Kind: "seat", Subject: x.Subject, Winner: winner, Passed: x.Passed, Settled: true})
	settled := *x
	settled.Candidates = slices.Clone(x.Candidates)
	g.At++
	g.Voices = nil
	// The event carries the seat, so a rise to office (beats.go) can be told.
	effect := b.councilEffect(g.Chair, g, c, line)
	effect.payload.Seat = &settled
	event := primary.child(primary.Sequence+uint64(len(events))+1, g.Chair, "spatial", effect.kind, effect.payload)
	if err := b.applySpatial(&event, effect, clock); err != nil {
		return nil, err
	}
	return append(events, event), nil
}

// seatBeats are the beats a settled seat gives someone: a rise to office
// for whoever took it from another, losing it for the one who held it, and
// having stood for whoever stood and lost. Keeping a seat is no beat.
func seatBeats(actor string, x *CouncilMatter, add func(kind, who string)) {
	if x == nil || x.Winner == "" || x.Winner == x.Subject {
		return
	}
	switch {
	case actor == x.Winner:
		add(BeatOffice, x.Subject)
	case actor == x.Subject:
		add(BeatUnseated, x.Winner)
	case slices.Contains(x.Candidates, actor):
		add(BeatStood, x.Winner)
	}
}

// standOffered reports whether someone can put their name down: at the hall
// while it's open or a meeting is on, grown, not on the council, not
// already standing.
func (b *Town) standOffered(id string) bool {
	h := b.hall()
	if h == nil || b.Council == nil || !b.atHall(id) || b.isChild(id) || b.onCouncil(id) || slices.Contains(b.Council.Standing, id) {
		return false
	}
	_, meeting := b.meetingMinute(b.now)
	return meeting || b.openAt(h, b.now)
}

// planStand puts the player's name down for the next seat.
func (b *Town) planStand(id string) (spatialEffect, *actionFailure) {
	if !b.standOffered(id) {
		if b.Council != nil && slices.Contains(b.Council.Standing, id) {
			return spatialEffect{}, &actionFailure{code: "already_in_state", message: b.phrase("fail-council-standing", "Your name is down already.")}
		}
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-council-stand", "Names are put down at the hall, while it's open.")}
	}
	c := b.Council.clone()
	c.Standing = append(c.Standing, id)
	line := b.phrase("council-stand", "You put your name down to stand for the council. When a seat comes up, the meeting will decide.")
	return b.councilEffect(id, nil, c, line), nil
}
