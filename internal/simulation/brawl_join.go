// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
)

// Joining and leaving a gang, with the brawler's pack (brawl_gangs.go). The
// player asks one of them, on their own ground, once a day; it's a check, with
// the player's charm, how they fight and what that person makes of them. The
// rest then step in for the player as for each other, and the gang's bad blood
// is the player's too. Townsfolk drift in through a friend who's one of them,
// and out when they've grown apart or had enough. A gang of one is no gang.
const (
	ActionJoinGang  ActionKind = "join_gang"
	ActionLeaveGang ActionKind = "leave_gang"

	mostInGang = 6 // One over the five a gang starts with at most: room for the player.
)

// Seeded: each draws its own (seeded_number.go).
var (
	letsIn     = seededNumber{"lets in", 11, 16}     // What asking to join has to beat.
	takesUp    = seededNumber{"takes up", 15, 40}    // Days, on average, for a friend with the temper for it to join.
	hasEnough  = seededNumber{"has enough", 60, 150} // Days, on average, before someone has had enough of it.
	gangStarts = seededNumber{"starts up", 20, 50}   // Days, on average, before a new gang starts where the town has room for one.
	walkedOut  = seededNumber{"walked out", 3, 5}    // How far each of them cools to someone who walks out.
)

// canJoin reports whether someone could ask another to let them in: that
// person's on their own ground with others of theirs, so it shows.
func (b *Town) canJoin(id, other string) bool {
	g := b.gangOf(other)
	return g >= 0 && b.gangOf(id) < 0 && !b.isOfficer(id) && b.Entities[other].aware() && b.gangLook(other) != "" &&
		len(b.Gangs[g].Members) < mostInGang && b.Gangs[g].AskedDay != townDay(b.now) &&
		inReach(b.Entities[id].Placement.Cell, b.Entities[other].Placement.Cell)
}

func (b *Town) planJoinGang(view Observation, actor SpatialEntity, target string) (spatialEffect, *actionFailure) {
	id := view.ObserverID
	if !b.brawls() {
		return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	}
	them := b.Entities[target]
	vars := map[string]string{"Name": capitalize(b.theName(target))}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", fillVars(b.packLine(line, fallback), vars)}
	}
	if target == id || them.Kind != Actor {
		return no("fail-gang-who", "Ask a person.")
	}
	if !inReach(actor.Placement.Cell, them.Placement.Cell) {
		return spatialEffect{}, b.walkOverFirst(view, target)
	}
	g := b.gangOf(target)
	switch {
	case b.gangOf(id) >= 0:
		return no("fail-gang-in", "You run with a crowd already.")
	case g < 0 || !them.aware() || b.gangLook(target) == "": // The same for all three, so asking about finds nobody out.
		return no("fail-gang-none", "{Name} has nothing for you to join, or isn't saying so here.")
	case b.isOfficer(id):
		return no("fail-gang-law", "{Name} knows who you work for. Nobody here is letting you in.")
	case len(b.Gangs[g].Members) >= mostInGang:
		return no("fail-gang-full", "{Name} says there are enough of them.")
	case b.Gangs[g].AskedDay == townDay(b.now):
		return no("fail-gang-asked", "You've asked them today. Give it a day.")
	}
	think := them.Affection[id] / 3
	if b.trusts(target, id) {
		think += 2
	}
	if b.distrusts(target, id) {
		think -= 5
	}
	verdict, message := "no", fillVars(b.packLine("brawl-gang-no", "{Name} looks you over, and shakes their head."), vars)
	if b.check("gang/join/"+id+"/"+target, uint64(b.now), b.numberOf(b.Gangs[g].Turf, letsIn), modifier(actor.Charm), actor.Fighting/2, think) {
		verdict, message = "yes", fillVars(b.packLine("brawl-gang-yes", "{Name} looks you over, and makes room. You're one of them now."), vars)
	}
	return spatialEffect{kind: "gang_asked", payload: EventPayload{Target: target, Verdict: verdict}, entityID: id, entity: actor, message: message}, nil
}

func (b *Town) planLeaveGang(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if !b.brawls() {
		return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	}
	if b.gangOf(id) < 0 {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-gang-out", "You don't run with anybody.")}
	}
	return spatialEffect{kind: "gang_left", entityID: id, entity: actor, message: b.packLine("brawl-gang-left", "You're done with them. They'll hear soon enough, and won't all take it well.")}, nil
}

// gangChanged is the player's asking or leaving, on the gangs.
func (b *Town) gangChanged(event Event) {
	switch event.Kind {
	case "gang_asked":
		g := b.gangOf(event.Payload.Target)
		if g < 0 {
			return
		}
		next := slices.Clone(b.Gangs)
		next[g].AskedDay = townDay(event.Tick)
		b.Gangs = next
		if event.Payload.Verdict == "yes" {
			for _, id := range b.Gangs[g].Members {
				b.warmTo(id, event.ActorID)
			}
			b.joinGang(event.ActorID, g)
		}
	case "gang_left":
		b.walkOutOn(event.ActorID)
	}
}

// joinGang and leaveGang replace the gangs, not changing them in place,
// because staged turns share them.
func (b *Town) joinGang(id string, g int) {
	next := slices.Clone(b.Gangs)
	next[g].Members = append(slices.Clone(next[g].Members), id)
	b.Gangs = next
}

func (b *Town) leaveGang(id string) {
	g := b.gangOf(id)
	if g < 0 {
		return
	}
	next := slices.Clone(b.Gangs)
	next[g].Members = slices.DeleteFunc(slices.Clone(next[g].Members), func(m string) bool { return m == id })
	if len(next[g].Members) > 1 {
		b.Gangs = next
		return
	}
	turf := next[g].Turf // The last one standing is no gang, and nobody's rival.
	next = slices.Delete(next, g, g+1)
	for i := range next {
		next[i].Blood = maps.Clone(next[i].Blood)
		delete(next[i].Blood, turf)
	}
	b.Gangs = next
}

// walkOutOn is someone leaving their gang by choice. It costs them a good bit
// with each of those they leave (owner, 26 December 2026), the player and
// townsfolk alike: about a step of friendship, and some trust.
func (b *Town) walkOutOn(id string) {
	g := b.gangOf(id)
	if g < 0 {
		return
	}
	for _, m := range b.Gangs[g].Members {
		if m == id {
			continue
		}
		for range b.numberOf(m, walkedOut) {
			b.coolTo(m, id)
		}
		b.trustLess(m, id, 2)
	}
	b.leaveGang(id)
}

// gangDay is who joins and leaves on a new day, among the townsfolk.
func (b *Town) gangDay(day int64) {
	if !b.brawls() {
		return
	}
	b.startsUp(day)
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		g := b.gangOf(id)
		if g < 0 {
			if g = b.drawnIn(id); g >= 0 && b.chance("gang/takes-up/"+id, uint64(day), uint64(b.numberOf(id, takesUp)), 1) {
				b.joinGang(id, g)
			}
			continue
		}
		apart := !slices.ContainsFunc(b.Gangs[g].Members, func(m string) bool { return b.likes(id, m) })
		switch {
		case b.Entities[id].Dead:
			b.leaveGang(id)
		case apart || b.isOfficer(id) || b.chance("gang/enough/"+id, uint64(day), uint64(b.numberOf(id, hasEnough)), 1):
			b.walkOutOn(id)
		}
	}
}

// startsUp is a new gang, where a town has fewer than its size would have:
// someone with the temper for it, the friends who'd go along, and somewhere
// nobody else thinks of as theirs.
func (b *Town) startsUp(day int64) {
	if len(b.Gangs) >= b.townsfolkCount()/b.number(peoplePerGang) || !b.chance("gang/starts", uint64(day), uint64(b.number(gangStarts)), 1) {
		return
	}
	turfs := slices.DeleteFunc(b.gangTurfs(), func(turf string) bool {
		return slices.ContainsFunc(b.Gangs, func(g Gang) bool { return g.Turf == turf })
	})
	if len(turfs) == 0 {
		return
	}
	free := func(id string) bool {
		return !b.isChild(id) && !b.isOfficer(id) && id != b.Guide && !b.Entities[id].Dead && b.gangOf(id) < 0
	}
	var people []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); free(id) {
			people = append(people, id)
		}
	}
	size := b.numberOf(turfs[0], gangSize)
	var members []string
	best := middlingTemper - 1
	for _, id := range people {
		if b.temper(id) <= best {
			continue
		}
		with := []string{id}
		for _, other := range people {
			if len(with) < size && b.likes(id, other) && b.likes(other, id) {
				with = append(with, other)
			}
		}
		if len(with) > 2 {
			best, members = b.temper(id), with
		}
	}
	if members == nil {
		return
	}
	next := append(slices.Clone(b.Gangs), Gang{Turf: turfs[0], Members: members, BloodDay: day})
	b.Gangs = next
	for i := range len(next) - 1 {
		b.setBlood(len(next)-1, i, b.rangeFor("gang/blood/"+next[i].Turf+"/"+turfs[0], 1, mostBlood/2), day)
	}
}

// drawnIn is the gang someone could drift into: one with a friend of theirs in
// it, and room, if they've the temper for it.
func (b *Town) drawnIn(id string) int {
	if b.isChild(id) || b.isOfficer(id) || id == b.Guide || b.Entities[id].Dead || b.temper(id) < middlingTemper {
		return -1
	}
	return slices.IndexFunc(b.Gangs, func(g Gang) bool {
		return len(g.Members) < mostInGang-1 && slices.ContainsFunc(g.Members, func(m string) bool { return b.likes(id, m) && b.likes(m, id) })
	})
}
