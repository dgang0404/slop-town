// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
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
func (b *Town) funeralTickFor(p Passing, laidOut int64) int64 {
	day := townDay(laidOut) + funeralSoonest + int64(seededSample(b.Seed, b.passingKey(p, "funeral/day"), uint64(laidOut))%(funeralLatest-funeralSoonest+1))
	hour := funeralEarliest + int64(seededSample(b.Seed, b.passingKey(p, "funeral/hour"), uint64(laidOut))%(funeralLatestAt-funeralEarliest+1))
	return tickAt(day, hour*60)
}

// funeralUnderWay reports whether a funeral is under way, mourners gathering
// included, and the dead not yet buried.
func (b *Town) funeralUnderWay(m Passing, tick int64) bool {
	return m.FuneralTick != 0 && m.Buried == 0 && tick >= m.FuneralTick-b.minutes(gatherBefore)
}

// funeralOn reports whether anyone's is.
func (b *Town) funeralOn(tick int64) bool {
	return slices.ContainsFunc(b.passings(), func(p Passing) bool { return b.funeralUnderWay(p, tick) })
}

// funeralHere is the funeral under way where someone is, if there's one.
func (b *Town) funeralHere(id string) (Passing, bool) {
	at := b.Entities[id].Placement.Cell.FloorID
	for _, p := range b.passings() {
		if b.funeralUnderWay(p, b.now) && at == b.funeralPlace(p) {
			return p, true
		}
	}
	return Passing{}, false
}

// funeralPlace is the floor a funeral is held on: the graveyard, or the
// home of the dead.
func (b *Town) funeralPlace(p Passing) string {
	if g := b.graveyard(); g != nil {
		return g.FloorID
	}
	return b.homeOf(p.Victim).FloorID
}

// buriedBody reports whether someone has been buried.
func (b *Town) buriedBody(id string) bool {
	p, ok := b.deathOf(id)
	return ok && p.Buried != 0
}

// fetchBearer is who carries a body to the graveyard: the sexton, if
// they're alive and up, else an officer who is.
func (b *Town) fetchBearer(m Passing) string {
	killer := b.killerOf(m)
	if id := m.PreparedBy; id != "" && id != b.playerID() && id != killer && b.freeForService(id) && b.Entities[id].WardUntil == 0 && !b.bearing(id) {
		return id
	}
	if g := b.graveyard(); g != nil && g.Worker != killer && g.Worker != b.playerID() && b.Entities[g.Worker].aware() && b.Entities[g.Worker].HeldUntil == 0 && !b.bearing(g.Worker) {
		return g.Worker
	}
	return b.freeOfficer(m)
}

// atGraveyard reports whether a body has been brought to the graveyard.
func (b *Town) atGraveyard(p Passing) bool {
	g := b.graveyard()
	return g != nil && b.Entities[p.Victim].Placement.Cell.FloorID == g.FloorID
}

// carryToGraveyard is the bearer bringing the body from the home to the
// graveyard, where it lies for the funeral.
func (b *Town) carryToGraveyard(p Passing, id string, e SpatialEntity) spatialEffect {
	g := b.graveyard()
	e.Placement, e.Seated = Placement{Cell: g.Entry}, false
	return spatialEffect{kind: BodyToGraveyard, payload: EventPayload{Target: p.Victim, Destination: b.graveSpot()}, entityID: id, entity: e}
}

// graveSpot is where the grave is dug: the graveyard's square farthest from
// its gate that nobody lies in yet.
func (b *Town) graveSpot() CellPosition {
	g := b.graveyard()
	taken := map[CellPosition]bool{g.Entry: true}
	for id, e := range b.Entities {
		if b.isGrave(id) || e.Dead && e.Placement.Cell.FloorID == g.FloorID {
			taken[e.Placement.Cell] = true
		}
	}
	best, far := g.Entry, -1
	for y, row := range g.Cells {
		for x, cell := range row {
			c := CellPosition{FloorID: g.FloorID, X: x, Y: y}
			if !cell.Wall && !taken[c] && chebyshev(c, g.Entry) > far {
				best, far = c, chebyshev(c, g.Entry)
			}
		}
	}
	return best
}

// toGraveyard applies the body brought to the graveyard; those who see it
// go are told it.
func (b *Town) toGraveyard(event Event) {
	next, ok := b.deathOf(event.Payload.Target)
	if event.Kind != BodyToGraveyard || !ok {
		return
	}
	next.Bearer = ""
	b.setPassing(next)
	v := b.Entities[event.Payload.Target]
	v.Placement = Placement{Cell: event.Payload.Destination}
	b.Entities[event.Payload.Target] = v
}

// mourner reports whether someone goes to the funeral: the family, anyone
// fond of the dead, and the sexton, whose graveyard it is.
func (b *Town) mourner(id string, m Passing) bool {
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
	if id == b.killerOf(m) && !b.ofMystery(m) {
		return false // Everyone knows whose doing it was.
	}
	return b.isFamily(id, m.Victim) || b.homeOf(id) == b.homeOf(m.Victim) || b.likes(id, m.Victim)
}

// funeralLead is who says the words: the sexton, at a graveyard, or else
// the first of the family who is there.
func (b *Town) funeralLead(p Passing, place string) string {
	if id := p.PreparedBy; id != "" && id != b.playerID() && b.graveyard() != nil && b.atGraveyard(p) && b.mourner(id, p) && b.Entities[id].Placement.Cell.FloorID == place {
		return id
	}
	if g := b.graveyard(); g != nil && g.Worker != b.playerID() && b.Entities[g.Worker].aware() && b.Entities[g.Worker].Placement.Cell.FloorID == place && g.Worker != p.Victim {
		return g.Worker
	}
	for _, id := range b.sortedActors() {
		if b.mourner(id, p) && b.Entities[id].Placement.Cell.FloorID == place && (b.isFamily(id, p.Victim) || b.homeOf(id) == b.homeOf(p.Victim)) {
			return id
		}
	}
	return ""
}

// funeralTurn is a mourner's move during the funeral: there, and staying,
// and the one who leads it laying the dead to rest when it's time.
func (b *Town) funeralTurn(scope Scope, id string, tick int64) (spatialEffect, bool) {
	if !b.layingOutOn() {
		return spatialEffect{}, false
	}
	for _, p := range b.passings() {
		if !b.funeralUnderWay(p, tick) || !b.mourner(id, p) || p.Bearer == id { // The bearer brings the body first (laying_out.go).
			continue
		}
		if effect, ok := b.mournTurn(scope, id, p, tick); ok {
			return effect, true
		}
	}
	return spatialEffect{}, false
}

func (b *Town) mournTurn(scope Scope, id string, m Passing, tick int64) (spatialEffect, bool) {
	if b.graveyard() != nil && !b.atGraveyard(m) && tick < m.FuneralTick {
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
	place := b.funeralPlace(m)
	at := e.Placement.Cell
	if at.FloorID == place {
		if tick >= m.FuneralTick+b.minutes(funeralLength) && b.funeralLead(m, place) == id {
			return b.bury(m, id, e), true
		}
		if key := b.heldFlower(id); key != "" && b.check("wreath/"+id, uint64(m.FuneralTick), b.rangeFor("wreath decision/"+id, 7, 14), modifier(e.Warm), e.Affection[m.Victim]) {
			if effect, fail := b.arrangeFlowers(id, "wreath "+b.Entities[key].Name); fail == nil {
				return effect, true
			}
		}
		if effect, ok := b.gravesideTurn(scope, id, m, tick); ok {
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
func (b *Town) bury(p Passing, id string, e SpatialEntity) spatialEffect {
	return spatialEffect{kind: BodyBuried, payload: EventPayload{Target: p.Victim, Destination: b.Entities[p.Victim].Placement.Cell}, entityID: id, entity: e}
}

// buriedApply applies a burial: the grave, at a graveyard; and whoever is
// there remembers it.
func (b *Town) buriedApply(event Event) {
	next, ok := b.deathOf(event.Payload.Target)
	if event.Kind != BodyBuried || !ok {
		return
	}
	victim := event.Payload.Target
	next.Buried = event.Tick
	b.setPassing(next)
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
		b.Entities[b.graveOf(victim)] = SpatialEntity{Name: "grave of " + name, Kind: Item, Placement: Placement{Cell: event.Payload.Destination},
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
	if !b.layingOutOn() {
		return ""
	}
	var news []string
	for _, p := range b.passings() {
		if line := b.funeralNewsOf(before, who, p); line != "" {
			news = append(news, line)
		}
	}
	return strings.Join(news, "\n")
}

func (b *Town) funeralNewsOf(before *Town, who string, m Passing) string {
	was, _ := before.deathOf(m.Victim)
	name := b.Entities[m.Victim].Name
	switch {
	case was.FuneralTick == 0 && m.FuneralTick != 0:
		where := "at the graveyard"
		if b.graveyard() == nil {
			where = "at home"
		}
		when, hour := b.daysOff(townDay(m.LaidOut), townDay(m.FuneralTick)), hourWords(b.ClockMinute(m.FuneralTick)/60)
		return b.fillPhrase("funeral-news-when", "Word goes round: "+name+"'s funeral is to be "+where+" "+when+", at "+hour+".",
			map[string]string{"name": name, "where": where, "when": when, "hour": hour})
	case was.Buried == 0 && m.Buried != 0 && !slices.ContainsFunc(b.Notebooks[who], func(n NotebookEntry) bool { return n.Action == SightBurial && n.Target == m.Victim }):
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
	if _, ok := b.deathOf(e.Target); !ok || b.Entities[e.Subject].Kind != Actor || e.Target == owner {
		return fmt.Errorf("invalid burial sighting for %q at sequence %d", owner, e.SourceSequence)
	}
	return nil
}

// validFuneral checks the funeral's day and the grave.
func (b *Town) validFuneral(m Passing) bool {
	if m.Certifier != "" && (!m.Found || b.Entities[m.Certifier].Kind != Actor || b.publicPlace("hospital") == nil) || m.PreparedBy != "" && (m.Certifier == "" || b.Entities[m.PreparedBy].Kind != Actor || b.publicPlace("undertaker") == nil) {
		return false
	}
	if m.FuneralTick != 0 && (m.LaidOut == 0 || m.FuneralTick < m.LaidOut) || m.Buried != 0 && (m.FuneralTick == 0 || m.Buried < m.FuneralTick) {
		return false
	}
	grave, ok := b.Entities[b.graveOf(m.Victim)]
	if ok != (m.Buried != 0 && b.graveyard() != nil) {
		return false
	}
	return !ok || grave.Kind == Item && !grave.Portable && grave.Placement.Cell.FloorID == b.graveyard().FloorID
}

var funeralPhraseIDs = []string{"funeral-grave-detail", "funeral-taken-seen", "funeral-buried-seen", "funeral-carried-seen", "observed-laid-to-rest",
	"funeral-news-when", "funeral-news-buried", "funeral-tomorrow", "funeral-day-after", "funeral-in-days", "journal-saw-laid-to-rest"}
