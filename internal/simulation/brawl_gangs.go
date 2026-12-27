// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

// Gangs, with the brawler's pack (owner, 24 December 2026; docs/plans/mods.md,
// "A brawler's pack"): a seeded few by the size of the town, each a handful of
// townsfolk who are friends, with somewhere they think of as theirs.
//
//   - Some evenings they're at their place together: a pub if one's open that
//     late, and otherwise a corner outside a shop.
//   - Hit one, and whichever of the others sees it steps in, however strong
//     whoever did it is.
//   - Between any two there's bad blood. While there's any, meeting can come
//     to blows. A fight between them makes it worse, and every quiet day takes
//     some off it.
const (
	turfTripKind = "turf" // In a townsperson's TripKind, beside the hobbies.
	mostBlood    = 10
	bloodPerBlow = 2
	turfReach    = 2 // Squares about a door that are a gang's corner.
)

// Seeded: each draws its own (seeded_number.go).
var (
	peoplePerGang = seededNumber{"people per gang", 45, 75}
	gangSize      = seededNumber{"gang size", 3, 5}
	feudOutOf     = seededNumber{"feud out of", 200, 500} // Minutes beside a rival, at 1 bad blood, that a punch takes to come.
)

// Gang is a few townsfolk who stick together.
type Gang struct {
	Turf     string // The floor of the place they think of as theirs, or whose door they stand about outside.
	Members  []string
	Blood    map[string]int `json:",omitempty"` // Bad blood with another gang, by its turf,
	BloodDay int64          `json:",omitempty"` // as it stood on this day.
	Pot      int64          `json:",omitempty"` // Takings not yet shared (brawl_rackets.go),
	Shared   int64          `json:",omitempty"` // when some last were,
	Each     int64          `json:",omitempty"` // and how much each had.
	AskedDay int64          `json:",omitempty"` // The last day the player asked to join (brawl_join.go).
}

// gangTurfs is every place a gang could think of as theirs, the likeliest
// first.
func (b *Town) gangTurfs() []string {
	var turfs, corners []string
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; !bz.Shut && bz.Kind != gymKind && !b.notShop(bz) && b.outdoors(bz.Outside) {
			if b.turfIndoors(bz.FloorID) {
				turfs = append(turfs, bz.FloorID)
			} else {
				corners = append(corners, bz.FloorID)
			}
		}
	}
	shuffle(b.Seed, "gangs/turf", turfs)
	shuffle(b.Seed, "gangs/corners", corners)
	return append(turfs, corners...) // A pub before a corner.
}

// formGangs makes the town's gangs, once everyone is there.
func (b *Town) formGangs() {
	if !b.brawls() {
		return
	}
	var rough []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); !b.isChild(id) && !b.isOfficer(id) && id != b.Guide && !b.Entities[id].Dead {
			rough = append(rough, id)
		}
	}
	turfs := b.gangTurfs()
	shuffle(b.Seed, "gangs/people", rough)
	slices.SortStableFunc(rough, func(x, y string) int { return cmp.Compare(b.temper(y), b.temper(x)) }) // The quickest to flare first.
	for n := range min(len(turfs), b.townsfolkCount()/b.number(peoplePerGang)) {
		size := b.numberOf(turfs[n], gangSize)
		if len(rough) < size {
			break
		}
		g := Gang{Turf: turfs[n], Members: slices.Clone(rough[:size]), BloodDay: 1}
		rough = rough[size:]
		for _, id := range g.Members {
			for _, other := range g.Members {
				want := b.rangeFor("gang/fond/"+id+"/"+other, likedLevel, friendNeeds[closeFriend].fond)
				for range 2 * maxAffection { // By the usual rules, so it fades by them too.
					if id != other && b.Entities[id].Affection[other] < want {
						b.warmTo(id, other)
					}
				}
			}
		}
		b.Gangs = append(b.Gangs, g)
	}
	for i := range b.Gangs {
		for j := range i {
			b.setBlood(i, j, b.rangeFor("gang/blood/"+b.Gangs[i].Turf+"/"+b.Gangs[j].Turf, 1, mostBlood/2), 1)
		}
	}
}

// turfIndoors reports whether a gang's place is somewhere to sit of an
// evening, rather than a corner.
func (b *Town) turfIndoors(turf string) bool {
	bz := b.businessOn(turf)
	return bz != nil && (slices.Contains(tableKinds, bz.Kind) || bz.Kind == gymKind) && b.kindOf(bz).Closes*60 >= tripFrom+tripSpread
}

// onTurf reports whether a square is a gang's ground: in their place, or by
// its door.
func (b *Town) onTurf(g Gang, at CellPosition) bool {
	if b.turfIndoors(g.Turf) {
		return at.FloorID == g.Turf
	}
	spot := b.businessOn(g.Turf).Outside
	return at.FloorID == spot.FloorID && chebyshev(at, spot) <= turfReach
}

// turfShut reports whether there's no going there now.
func (b *Town) turfShut(g Gang, tick int64) bool {
	return b.turfIndoors(g.Turf) && !b.placeOpen(g.Turf, tick)
}

// gangOf is which gang someone's in, or -1.
func (b *Town) gangOf(id string) int {
	return slices.IndexFunc(b.Gangs, func(g Gang) bool { return slices.Contains(g.Members, id) })
}

func (b *Town) sameGang(id, other string) bool {
	g := b.gangOf(id)
	return g >= 0 && id != other && slices.Contains(b.Gangs[g].Members, other)
}

// blood is the bad blood between two gangs today: a point less for each day
// since it was last stirred up.
func (b *Town) blood(i, j int, day int64) int {
	if i < 0 || j < 0 || i == j {
		return 0
	}
	g := b.Gangs[i]
	return max(0, g.Blood[b.Gangs[j].Turf]-int(max(0, day-g.BloodDay)))
}

func (b *Town) badBlood(id, other string) int {
	return b.blood(b.gangOf(id), b.gangOf(other), townDay(b.now))
}

// setBlood sets it for both. The gangs are replaced, not changed in place,
// because staged turns share them.
func (b *Town) setBlood(i, j, to int, day int64) {
	next := slices.Clone(b.Gangs)
	for k := range next { // Everyone's is brought up to the day first.
		stood := map[string]int{}
		for l := range next {
			if now := b.blood(k, l, day); now > 0 {
				stood[next[l].Turf] = now
			}
		}
		next[k].Blood, next[k].BloodDay = stood, day
	}
	next[i].Blood = maps.Clone(next[i].Blood)
	next[i].Blood[next[j].Turf], next[j].Blood[next[i].Turf] = to, to
	b.Gangs = next
}

// stirred makes the bad blood worse for a blow between two gangs.
func (b *Town) stirred(event Event) {
	if event.Kind != "actor_attacked" {
		return
	}
	if i, j := b.gangOf(event.ActorID), b.gangOf(event.Payload.Target); i >= 0 && j >= 0 && i != j {
		day := townDay(event.Tick)
		b.setBlood(i, j, min(mostBlood, b.blood(i, j, day)+bloodPerBlow), day)
	}
}

// onTurfNight is whether someone goes to their gang's place this evening. The
// evening is the gang's, so they mostly go together.
func (b *Town) onTurfNight(id string, day int64) bool {
	g := b.gangOf(id)
	if g < 0 {
		return false
	}
	turf := b.Gangs[g].Turf
	return b.chance("turf/night/"+turf, uint64(day), 100, int64(b.rangeFor("turf/often/"+turf, 35, 65))) &&
		b.chance("turf/comes/"+id, uint64(day), 100, int64(b.rangeFor("turf/keen/"+id, 65, 95)))
}

// turfTurn is a gang member's evening at their place: there, a while, and home.
func (b *Town) turfTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	day, minute, at := townDay(tick), b.ClockMinute(tick), e.Placement.Cell
	if e.TripKind != turfTripKind {
		if minute < tripFrom || minute >= tripLatest || e.TripDay == day || !b.onTurfNight(id, day) ||
			minute < tripFrom+int64(seededSample(b.Seed, "turf/start/"+id, uint64(day))%tripSpread) ||
			b.homeAt(at) != b.homeOf(id) || b.onShift(id) || b.grieving(id) || !b.freeForTrip(id) || b.turfShut(b.Gangs[b.gangOf(id)], tick) {
			return spatialEffect{}, false
		}
		if m := b.Mystery; m != nil && !m.Done && (id == m.Victim || id == m.Culprit) {
			return spatialEffect{}, false // The night of the crime goes as planned (crime.go).
		}
		e.TripDay, e.TripKind, e.TripUntil = day, turfTripKind, 0
		b.Entities[id] = e
	}
	g := b.gangOf(id)
	if g < 0 || e.TripUntil > 0 && tick >= e.TripUntil || minute >= tripLatest && !b.turfIndoors(b.Gangs[g].Turf) || b.turfShut(b.Gangs[g], tick) {
		if b.gameOf(id) != "" {
			return spatialEffect{}, false // A game is played out first.
		}
		e.TripKind, e.TripUntil = "", 0
		b.Entities[id] = e
		if b.homeAt(at) == b.homeOf(id) {
			return spatialEffect{}, false
		}
		return act(Proposal{Action: ActionGoHome}), true
	}
	if b.residentBusy(id, tick) {
		return spatialEffect{}, true
	}
	if !b.onTurf(b.Gangs[g], at) {
		return b.towardsTurf(id, e, b.Gangs[g], act)
	}
	if e.TripUntil == 0 {
		e.TripUntil = tick + int64(b.rangeFor("turf/stay/"+id, tripStayMin, tripStayMax))
		b.Entities[id] = e
	}
	return spatialEffect{}, true
}

// towardsTurf is a step on the way to a gang's place, out of wherever they are.
func (b *Town) towardsTurf(id string, e SpatialEntity, g Gang, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	at := e.Placement.Cell
	if b.homeAt(at) != nil || b.businessAt(at) != nil {
		return act(Proposal{Action: ActionGoOut}), true
	}
	if b.turfIndoors(g.Turf) {
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: g.Turf}}), true
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return b.onTurf(g, c) })
	if !ok {
		e.TripKind, e.TripUntil = "", 0 // No way there: home instead.
		b.Entities[id] = e
		return act(Proposal{Action: ActionGoHome}), true
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	return effect, failure == nil
}

// gangLook is what looking at someone shows of it: at their place, with
// another of them there, it's plain whose place it is.
func (b *Town) gangLook(id string) string {
	g := b.gangOf(id)
	if g < 0 || !b.onTurf(b.Gangs[g], b.Entities[id].Placement.Cell) ||
		!slices.ContainsFunc(b.Gangs[g].Members, func(m string) bool {
			return m != id && b.Entities[m].aware() && b.onTurf(b.Gangs[g], b.Entities[m].Placement.Cell)
		}) {
		return ""
	}
	return fillVars(b.packLine("brawl-gang-look", "{Name} and a few others here have the air of owning the place."), map[string]string{"Name": capitalize(b.theName(id))})
}

func (b *Town) validGangs() error {
	seen := map[string]bool{}
	for i, g := range b.Gangs {
		if !b.brawls() || b.businessOn(g.Turf) == nil || seen[g.Turf] || len(g.Members) < 2 || len(g.Members) > mostInGang || g.BloodDay < 1 || g.AskedDay < 0 || g.Pot < 0 || g.Shared < 0 || g.Each < 0 {
			return fmt.Errorf("invalid gang %d", i)
		}
		seen[g.Turf] = true
		for _, id := range g.Members {
			if seen[id] || b.Entities[id].Kind != Actor || b.isChild(id) {
				return fmt.Errorf("invalid gang member %q", id)
			}
			seen[id] = true
		}
		for turf, n := range g.Blood {
			j := slices.IndexFunc(b.Gangs, func(o Gang) bool { return o.Turf == turf })
			if j < 0 || j == i || n < 0 || n > mostBlood {
				return fmt.Errorf("invalid bad blood for gang %d", i)
			}
		}
	}
	return b.validRackets()
}
