// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
)

// The funeral (docs/plans/food-and-sleep.md, step 13, third part; the
// owner's decisions of 11 December 2026). Nothing in it falls on a fixed
// day. When the dead are laid out, the family settle the funeral for a day
// the seed draws, one to three days on, at an hour between ten and three,
// and word goes round. Before it, the sexton, or an officer if the sexton
// can't, carries the body from the home to the graveyard. Family and anyone
// who was fond of the dead gather there, and when it's time the sexton, or
// one of the family, says a few words and the dead are laid to rest. The
// grave stays. Whoever is there sees it and keeps it; the rest hear of it.
// A town with no graveyard holds it at home, and the dead are taken away to
// be buried. The trail goes cold after the funeral: the culprit's reckoning
// comes a few days after it, not three days after the body was found.
const (
	funeralSoonest  = 1  // Days after the laying-out…
	funeralLatest   = 3  // …drawn from the seed in between.
	funeralEarliest = 10 // The hour it starts, from ten…
	funeralLatestAt = 15 // …to three in the afternoon.
	reckonSoonest   = 1  // Days after the burial before the culprit's reckoning…
	reckonLatest    = 3  // …drawn from the seed in between.

	BodyToGraveyard            = "body_to_graveyard"
	BodyBuried                 = "body_buried"
	SightBurial     ActionKind = "laid_to_rest" // Being there when the dead are buried.
)

// Seeded: each draws its own (seeded_number.go).
var (
	reckonUnburied = seededNumber{"reckon unburied", 5, 9}  // Days after the body was found, if it was never buried.
	gatherBefore   = seededNumber{"gather before", 30, 50}  // Minutes before the start that mourners set out.
	funeralLength  = seededNumber{"funeral length", 35, 60} // Minutes from the start to the burial.
	fetchBefore    = seededNumber{"fetch before", 75, 110}  // Minutes before the start that the body is fetched.
)

// funeralTickFor is when the funeral starts, settled at the laying-out.
func (b *Town) funeralTickFor(laidOut int64) int64 {
	day := townDay(laidOut) + funeralSoonest + int64(seededSample(b.Seed, "funeral/day", uint64(laidOut))%(funeralLatest-funeralSoonest+1))
	hour := funeralEarliest + int64(seededSample(b.Seed, "funeral/hour", uint64(laidOut))%(funeralLatestAt-funeralEarliest+1))
	return tickAt(day, hour*60)
}

// funeralOn reports whether the funeral is under way, mourners gathering
// included, and the dead not yet buried.
func (b *Town) funeralOn(tick int64) bool {
	m := b.Mystery
	return m != nil && m.FuneralTick != 0 && m.Buried == 0 && tick >= m.FuneralTick-b.minutes(gatherBefore)
}

// funeralPlace is the floor the funeral is held on: the graveyard, or the
// home of the dead.
func (b *Town) funeralPlace() string {
	if g := b.graveyard(); g != nil {
		return g.FloorID
	}
	return b.homeOf(b.Mystery.Victim).FloorID
}

// buried reports whether the town's dead have been buried. Only the
// mystery's victim can be dead (death.go).
func (b *Town) buriedBody(id string) bool {
	return b.Mystery != nil && b.Mystery.Buried != 0 && b.Mystery.Victim == id
}

// graveID is the grave of the dead, once they're buried.
func (b *Town) graveID() string { return url.PathEscape(b.WorldID) + "/grave" }

// fetchBearer is who carries the body to the graveyard: the sexton, if
// they're alive and up, else an officer who is.
func (b *Town) fetchBearer() string {
	m := b.Mystery
	if id := m.PreparedBy; id != "" && id != b.playerID() && id != m.Culprit && b.freeForService(id) && b.Entities[id].WardUntil == 0 {
		return id
	}
	if g := b.graveyard(); g != nil && g.Worker != m.Culprit && b.Entities[g.Worker].aware() && b.Entities[g.Worker].HeldUntil == 0 {
		return g.Worker
	}
	for _, id := range staffOf(b.station()) {
		if e := b.Entities[id]; id != m.Culprit && e.aware() && e.HeldUntil == 0 && !slices.ContainsFunc(b.Callouts, func(c Callout) bool { return c.Officer == id }) {
			return id
		}
	}
	return ""
}

// atGraveyard reports whether the body has been brought to the graveyard.
func (b *Town) atGraveyard() bool {
	g := b.graveyard()
	return g != nil && b.Entities[b.Mystery.Victim].Placement.Cell.FloorID == g.FloorID
}

// carryToGraveyard is the bearer bringing the body from the home to the
// graveyard, where it lies for the funeral.
func (b *Town) carryToGraveyard(id string, e SpatialEntity) spatialEffect {
	g := b.graveyard()
	e.Placement, e.Seated = Placement{Cell: g.Entry}, false
	return spatialEffect{kind: BodyToGraveyard, payload: EventPayload{Target: b.Mystery.Victim, Destination: b.graveSpot()}, entityID: id, entity: e}
}

// graveSpot is where the grave is dug: the graveyard's square farthest from
// its gate.
func (b *Town) graveSpot() CellPosition {
	g := b.graveyard()
	best, far := g.Entry, -1
	for y, row := range g.Cells {
		for x, cell := range row {
			c := CellPosition{FloorID: g.FloorID, X: x, Y: y}
			if !cell.Wall && chebyshev(c, g.Entry) > far {
				best, far = c, chebyshev(c, g.Entry)
			}
		}
	}
	return best
}

// toGraveyard applies the body brought to the graveyard; those who see it
// go are told it.
func (b *Town) toGraveyard(event Event) {
	if event.Kind != BodyToGraveyard || b.Mystery == nil {
		return
	}
	next := *b.Mystery
	next.Bearer = ""
	b.Mystery = &next
	v := b.Entities[event.Payload.Target]
	v.Placement = Placement{Cell: event.Payload.Destination}
	b.Entities[event.Payload.Target] = v
}

// mourner reports whether someone goes to the funeral: the family, anyone
// fond of the dead, and the sexton, whose graveyard it is.
func (b *Town) mourner(id string) bool {
	m := b.Mystery
	e := b.Entities[id]
	if id == m.Victim || !b.isTownsfolk(id) || !e.aware() || e.HeldUntil > 0 {
		return false
	}
	if m.PreparedBy == id && b.graveyard() != nil {
		return true
	}
	if g := b.graveyard(); g != nil && g.Worker == id {
		return true
	}
	return b.isFamily(id, m.Victim) || b.homeOf(id) == b.homeOf(m.Victim) || b.likes(id, m.Victim)
}

// funeralLead is who says the words: the sexton, at a graveyard, or else
// the first of the family who is there.
func (b *Town) funeralLead(place string) string {
	if id := b.Mystery.PreparedBy; id != "" && id != b.playerID() && b.graveyard() != nil && b.atGraveyard() && b.mourner(id) && b.Entities[id].Placement.Cell.FloorID == place {
		return id
	}
	if g := b.graveyard(); g != nil && b.Entities[g.Worker].aware() && b.Entities[g.Worker].Placement.Cell.FloorID == place && g.Worker != b.Mystery.Victim {
		return g.Worker
	}
	for _, id := range b.sortedActors() {
		if b.mourner(id) && b.Entities[id].Placement.Cell.FloorID == place && (b.isFamily(id, b.Mystery.Victim) || b.homeOf(id) == b.homeOf(b.Mystery.Victim)) {
			return id
		}
	}
	return ""
}

// funeralTurn is a mourner's move during the funeral: there, and staying,
// and the one who leads it laying the dead to rest when it's time.
func (b *Town) funeralTurn(scope Scope, id string, tick int64) (spatialEffect, bool) {
	if !b.layingOutOn() || !b.funeralOn(tick) || !b.mourner(id) || b.Mystery.Bearer == id {
		return spatialEffect{}, false // The bearer brings the body first (laying_out.go).
	}
	m := b.Mystery
	if b.graveyard() != nil && !b.atGraveyard() && tick < m.FuneralTick {
		return spatialEffect{}, false // Not yet: the body isn't there.
	}
	e := b.Entities[id]
	act := func(p Proposal) spatialEffect {
		p.Scope = scope
		effect, failure := b.resolveSpatial(id, p)
		if failure != nil {
			return spatialEffect{}
		}
		return effect
	}
	place := b.funeralPlace()
	at := e.Placement.Cell
	if at.FloorID == place {
		if tick >= m.FuneralTick+b.minutes(funeralLength) && b.funeralLead(place) == id {
			return b.bury(id, e, place), true
		}
		if key := b.heldFlower(id); key != "" && b.check("wreath/"+id, uint64(m.FuneralTick), b.rangeFor("wreath decision/"+id, 7, 14), modifier(e.Warm), e.Affection[m.Victim]) {
			if effect, fail := b.arrangeFlowers(id, "wreath "+b.Entities[key].Name); fail == nil {
				return effect, true
			}
		}
		if effect, ok := b.gravesideTurn(scope, id, tick); ok {
			return effect, true // A few words to someone there (graveside.go).
		}
		return spatialEffect{}, true // Standing with the others.
	}
	if b.businessAt(at) != nil || b.atHome(at) {
		return act(Proposal{Action: ActionGoOut}), true
	}
	if g := b.graveyard(); g != nil {
		if at == g.Outside {
			return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: g.FloorID}}), true
		}
		return b.walkOn(id, e, g.Outside), true
	}
	home := b.homeOf(m.Victim)
	if at == home.Outside {
		if home.livesIn(id) {
			return act(Proposal{Action: ActionGoHome}), true
		}
		return spatialEffect{}, true // At the door: a home funeral is the family's.
	}
	return b.walkOn(id, e, home.Outside), true
}

// walkOn is a step along the street toward a square.
func (b *Town) walkOn(id string, e SpatialEntity, goal CellPosition) spatialEffect {
	next, dir, ok := b.routeStep(e.Placement.Cell, func(cell CellPosition) bool { return cell == goal })
	if !ok {
		return spatialEffect{}
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	if failure != nil {
		return spatialEffect{}
	}
	return effect
}

// bury is the dead laid to rest by the one who leads the funeral.
func (b *Town) bury(id string, e SpatialEntity, place string) spatialEffect {
	return spatialEffect{kind: BodyBuried, payload: EventPayload{Target: b.Mystery.Victim, Destination: b.Entities[b.Mystery.Victim].Placement.Cell}, entityID: id, entity: e}
}

// buriedApply applies a burial: the grave, at a graveyard; and whoever is
// there remembers it.
func (b *Town) buriedApply(event Event) {
	if event.Kind != BodyBuried || b.Mystery == nil {
		return
	}
	victim := event.Payload.Target
	next := *b.Mystery
	next.Buried = event.Tick
	b.Mystery = &next
	b.payFuneral() // public_pay.go
	place := event.Payload.Destination.FloorID
	entry := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.ActorID, Target: victim, Action: SightBurial}
	for _, id := range b.sortedActors() {
		if e := b.Entities[id]; id != victim && id != event.ActorID && e.aware() && e.Placement.Cell.FloorID == place {
			b.appendSighting(id, entry)
		}
	}
	if b.graveyard() != nil {
		name := b.Entities[victim].Name
		b.Entities[b.graveID()] = SpatialEntity{Name: "grave of " + name, Kind: Item, Placement: Placement{Cell: event.Payload.Destination},
			CloseDetail: b.fillPhrase("funeral-grave-detail", "fresh earth, and a new headstone that reads “"+name+"”", map[string]string{"name": name})}
	}
}

// buriedSeenMessage is the burial, as someone there sees it.
func (b *Town) buriedSeenMessage(e Event) string {
	vars := map[string]string{"Name": capitalize(b.theName(e.ActorID)), "name": b.theName(e.Payload.Target)}
	if b.graveyard() == nil {
		return b.fillPhrase("funeral-taken-seen", vars["Name"]+" says a few words, and "+vars["name"]+" is taken away to be buried.", vars)
	}
	return b.fillPhrase("funeral-buried-seen", vars["Name"]+" says a few words, and "+vars["name"]+" is laid to rest.", vars)
}

// toGraveyardSeenMessage is the body brought into the graveyard, as someone
// there sees it.
func (b *Town) toGraveyardSeenMessage(e Event) string {
	vars := map[string]string{"Name": capitalize(b.theName(e.ActorID)), "name": b.theName(e.Payload.Target)}
	return b.fillPhrase("funeral-carried-seen", vars["Name"]+" brings "+vars["name"]+" into the graveyard.", vars)
}

// burialPhrase is "Pablo Kim laid to rest", for reports.
func (b *Town) burialPhrase(fact NotebookEntry) string {
	whom := b.personName(fact.Target)
	return b.fillPhrase("observed-laid-to-rest", whom+" laid to rest", map[string]string{"whom": whom})
}

// funeralNews is what the town hears of the funeral, comparing the town
// before a turn with after it: when it's to be, once the dead are laid
// out; and, for anyone who wasn't there, that they've been buried.
func (b *Town) funeralNews(before *Town, who string) string {
	if !b.layingOutOn() || before.Mystery == nil {
		return ""
	}
	m := b.Mystery
	name := b.Entities[m.Victim].Name
	switch {
	case before.Mystery.FuneralTick == 0 && m.FuneralTick != 0:
		where := "at the graveyard"
		if b.graveyard() == nil {
			where = "at home"
		}
		when, hour := b.daysOff(townDay(m.LaidOut), townDay(m.FuneralTick)), hourWords(b.ClockMinute(m.FuneralTick)/60)
		return b.fillPhrase("funeral-news-when", "Word goes round: "+name+"'s funeral is to be "+where+" "+when+", at "+hour+".",
			map[string]string{"name": name, "where": where, "when": when, "hour": hour})
	case before.Mystery.Buried == 0 && m.Buried != 0 && !slices.ContainsFunc(b.Notebooks[who], func(n NotebookEntry) bool { return n.Action == SightBurial }):
		return b.fillPhrase("funeral-news-buried", "Word goes round: "+name+" has been laid to rest.", map[string]string{"name": name})
	}
	return ""
}

// daysOff is a day ahead in words: tomorrow, the day after tomorrow, or in
// three days' time.
func (b *Town) daysOff(today, day int64) string {
	switch n := day - today; n {
	case 1:
		return b.phrase("funeral-tomorrow", "tomorrow")
	case 2:
		return b.phrase("funeral-day-after", "the day after tomorrow")
	default:
		return b.fillPhrase("funeral-in-days", "in "+numberWord(int(n))+" days' time", map[string]string{"n": numberWord(int(n))})
	}
}

// hourWords is an hour of the day as it's said: noon, or ten in the morning.
func hourWords(hour int64) string {
	switch {
	case hour == 12:
		return "noon"
	case hour < 12:
		return numberWord(int(hour)) + " in the morning"
	}
	return numberWord(int(hour-12)) + " in the afternoon"
}

// reckoningTick is when, never named, the culprit's nature decides it: a
// few days after the funeral, or a week after the body was found if there
// was never a burial.
func (b *Town) reckoningTick() int64 {
	m := b.Mystery
	if m.Buried != 0 {
		return m.Buried + minutesPerDay*(reckonSoonest+int64(seededSample(b.Seed, "mystery/reckoning", uint64(m.Buried))%(reckonLatest-reckonSoonest+1)))
	}
	return m.FoundTick + b.minutes(reckonUnburied)*minutesPerDay
}

func (b *Town) validBurialSighting(owner string, e NotebookEntry) error {
	if b.Mystery == nil || e.Target != b.Mystery.Victim || b.Entities[e.Subject].Kind != Actor || e.Target == owner {
		return fmt.Errorf("invalid burial sighting for %q at sequence %d", owner, e.SourceSequence)
	}
	return nil
}

// validFuneral checks the funeral's day and the grave.
func (b *Town) validFuneral() bool {
	m := b.Mystery
	if m == nil {
		_, grave := b.Entities[b.graveID()]
		return !grave
	}
	if m.Certifier != "" && (!m.Found || b.Entities[m.Certifier].Kind != Actor || b.publicPlace("hospital") == nil) || m.PreparedBy != "" && (m.Certifier == "" || b.Entities[m.PreparedBy].Kind != Actor || b.publicPlace("undertaker") == nil) {
		return false
	}
	if m.FuneralTick != 0 && (m.LaidOut == 0 || m.FuneralTick < m.LaidOut) || m.Buried != 0 && (m.FuneralTick == 0 || m.Buried < m.FuneralTick) {
		return false
	}
	grave, ok := b.Entities[b.graveID()]
	if ok != (m.Buried != 0 && b.graveyard() != nil) {
		return false
	}
	return !ok || grave.Kind == Item && !grave.Portable && grave.Placement.Cell.FloorID == b.graveyard().FloorID
}

var funeralPhraseIDs = []string{"funeral-grave-detail", "funeral-taken-seen", "funeral-buried-seen", "funeral-carried-seen", "observed-laid-to-rest",
	"funeral-news-when", "funeral-news-buried", "funeral-tomorrow", "funeral-day-after", "funeral-in-days", "journal-saw-laid-to-rest"}
