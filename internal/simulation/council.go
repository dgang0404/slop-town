// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// The town council (docs/plans/council-and-care.md; roadmap step 12). The
// base game's town is run by its own people: a council of townsfolk who keep
// their own jobs, chosen at open meetings, by the same rules for the player
// as for anyone. It meets at its hall, which stands with the graveyard at the
// far end of the street, so no home or shop moves for it. The hall has a
// clerk, a grown-up with no other work; where that would leave nobody free,
// the council keeps it itself. Other forms of government belong to a political pack,
// later.

// Council is the town's council: what it's called, where it meets, and who
// sits on it.
type Council struct {
	Name  string        // As the town says it: "the town council".
	Hall  string        // Where it meets: "town hall".
	Seats []CouncilSeat `json:",omitempty"`
	// What its meetings have decided (council_meeting.go): wages, steps
	// up or down from where the seed set them, and the carriers added to
	// chains that kept breaking, by business floor.
	WageStep int             `json:",omitempty"`
	TaxRate  int             `json:",omitempty"` // In a hundred: the share of every wage and sale paid to the council's budget (taxes.go).
	Carriers map[string]int  `json:",omitempty"`
	Decided  []CouncilMatter `json:",omitempty"`
	// Standing are those who've put their names down for the next seat
	// that comes up (council_seat.go).
	Standing []string  `json:",omitempty"`
	Builds   []Build   `json:",omitempty"` // Plots asked for and given, with the building pack (building_plots.go).
	Rooms    []RoomAsk `json:",omitempty"` // Rooms asked for and given (building_room.go).
	Wants    string    `json:",omitempty"` // Who among the townsfolk means to ask for one next (building_own.go).
}

// CouncilSeat is one member's seat, from the day they were chosen to the day
// it comes up again.
type CouncilSeat struct {
	ID           string
	Since, Until int64 // Town days.
}

func (c *Council) clone() *Council {
	if c == nil {
		return nil
	}
	next := *c
	next.Seats = slices.Clone(c.Seats)
	next.Carriers = maps.Clone(c.Carriers)
	next.Decided = slices.Clone(c.Decided)
	for i := range next.Decided {
		next.Decided[i].Candidates = slices.Clone(next.Decided[i].Candidates)
	}
	next.Standing = slices.Clone(c.Standing)
	next.Builds = slices.Clone(c.Builds)
	next.Rooms = slices.Clone(c.Rooms)
	return &next
}

const (
	hallKindID = "town-hall"
	// councilPeoplePerSeat is how many townsfolk add a seat beyond the
	// seeded few, so a city's council is bigger than a village's.
	councilPeoplePerSeat = 80
)

var (
	councilSeats = seededNumber{"council seats", 3, 5}  // The seats of a small town's council, before its size adds more.
	councilTerm  = seededNumber{"council term", 21, 42} // Days a seat lasts before it comes up again.
)

// councilWords are the setting's words for the council and its hall, or the
// plain ones, from the catalog.
func councilWords(pattern func(string) (string, error), setting, list string) []string {
	if pattern == nil {
		return nil
	}
	for _, id := range []string{wordListPrefix + list + "-" + setting, wordListPrefix + list} {
		if body, err := pattern(id); err == nil && body != "" {
			return strings.Split(body, "|")
		}
	}
	return nil
}

// formCouncil names the council and its hall by the town's setting. A town
// made without the words has none.
func (setup TownSetup) formCouncil(b *Town) {
	if b.Town == "" {
		return
	}
	names := councilWords(setup.Phrases, b.Setting, "council_name")
	halls := councilWords(setup.Phrases, b.Setting, "council_hall")
	if len(names) == 0 || len(halls) == 0 {
		return
	}
	b.Council = &Council{
		Name: names[seededSample(b.Seed, "council/name", 0)%uint64(len(names))],
		Hall: halls[seededSample(b.Seed, "council/hall", 0)%uint64(len(halls))],
	}
}

// hallKind is the hall's kind of business: open from morning into the
// evening, for the meetings.
func (b *Town) hallKind() BusinessKind {
	name := "town hall"
	if b.Council != nil {
		name = b.Council.Hall
	}
	return BusinessKind{ID: hallKindID, Name: name, Job: "clerk", Opens: 9, Closes: 21}
}

func (b *Town) isHall(bz *Business) bool { return bz.Kind == hallKindID && b.Council != nil }

// hall is the council's hall, or nil.
func (b *Town) hall() *Business {
	for i := range b.Businesses {
		if b.isHall(&b.Businesses[i]) {
			return &b.Businesses[i]
		}
	}
	return nil
}

// endPlaces are the places on the street's far row, past everyone's homes:
// the graveyard and the hall. endRows is that row: one, or none.
func (b *Town) endPlaces() int {
	n := 0
	for i := range b.Businesses {
		if b.isGraveyard(&b.Businesses[i]) || b.isHall(&b.Businesses[i]) {
			n++
		}
	}
	return n
}

func (b *Town) endRows() int { return min(1, b.endPlaces()) }

// addHall opens the hall on the street's far row, beside the graveyard if
// the town has one. Its clerk is a grown-up with no other work, if that
// leaves someone free. Its fund is the council's budget.
func (b *Town) addHall(given int) {
	if b.Council == nil || b.streetRows() == 0 {
		b.Council = nil
		return
	}
	bz := Business{Kind: hallKindID, FloorID: b.shopFloorID(len(b.Businesses), hallKindID)}
	if spare := b.spareGrownUps("town/clerk"); len(spare) > 1+given { // Leaving someone free, as the law does (law.go), and the people a game asks for (given.go).
		bz.Worker = b.TownsfolkID(spare[0])
	}
	b.Council.TaxRate = b.rangeFor("tax/rate", taxLeast, taxMost)               // taxes.go
	bz.Money = b.coinsBetween("money/fund/"+bz.FloorID, 0, fundLeast, fundMost) // The council's budget (money.go).
	bz.Cells = newCells(roomHeight)
	for y, line := range splitPlan(shopFloorPlan) {
		for x, tile := range line {
			bz.Cells[y][x] = TownCell{SpaceID: bz.FloorID, Wall: tile == '#'}
			if tile == 'e' {
				bz.Entry = CellPosition{FloorID: bz.FloorID, X: x, Y: y}
			}
		}
	}
	row := b.streetRows() + b.publicRows() // Past the public places' rows (town_services.go), without the far row's places.
	if b.endRows() == 0 {
		b.growStreet(row + 1)
	}
	plan := b.streetPlan(row + 1)
	p := plan.plots[2*row] // The far row's plot at the street's end, as the graveyard takes it.
	if p.along != plan.end() {
		p = plan.plots[2*row+1]
	}
	if g := b.graveyard(); g != nil { // The other plot of the row.
		if p = plan.plots[2*row]; p.number == g.Number {
			p = plan.plots[2*row+1]
		}
	}
	b.openDoorway(p)
	bz.Door, bz.Number, bz.Outside = bz.FloorID+"-door", p.number, b.outsideOf(p)
	b.Businesses = append(b.Businesses, bz)
	b.Entities[bz.Door] = SpatialEntity{Name: b.businessDoorName(&bz), Kind: Door, Placement: Placement{Cell: p.door}}
}

// seatCouncil seats the first members: grown-ups the town knows and likes,
// the outgoing and the charming, never the player, by the seed. Their seats
// come up one after another, so a seat is up every so often.
func (b *Town) seatCouncil() {
	if b.hall() == nil {
		return
	}
	type candidate struct {
		id    string
		score int
	}
	var pool []candidate
	for i := 1; i <= b.townsfolkCount(); i++ {
		id := b.TownsfolkID(i)
		if b.isChild(id) || b.Entities[id].Dead {
			continue
		}
		pool = append(pool, candidate{id, b.councilStanding(id) + b.rangeFor("council/lean/"+id, 0, 6)})
	}
	slices.SortStableFunc(pool, func(x, y candidate) int { return y.score - x.score })
	seats := max(3, min(b.number(councilSeats)+b.Population/councilPeoplePerSeat, len(pool)/3))
	seats |= 1 // An odd number, so a vote has a winner.
	seats = min(seats, len(pool))
	term := int64(b.number(councilTerm))
	day := townDay(b.now)
	for i := range seats {
		until := day + 1 + term*int64(i+1)/int64(seats)
		b.Council.Seats = append(b.Council.Seats, CouncilSeat{ID: pool[i].id, Since: day, Until: until})
	}
}

// councilStanding is how well placed someone is to be chosen: how many in
// town like or trust them, their way with people, and how outgoing they are.
func (b *Town) councilStanding(id string) int {
	known := 0
	for other, e := range b.Entities {
		if other != id && e.Kind == Actor && (e.Affection[id] > 0 || e.Trust[id] > 0) {
			known++
		}
	}
	e := b.Entities[id]
	return min(known, 10) + e.Charm/2 + e.Outgoing/2
}

// onCouncil reports whether someone sits on the council.
func (b *Town) onCouncil(id string) bool {
	return b.Council != nil && slices.ContainsFunc(b.Council.Seats, func(s CouncilSeat) bool { return s.ID == id })
}

// validCouncil checks the council: only with its hall, its members living
// grown-ups, none twice.
func (b *Town) validCouncil() error {
	halls := 0
	for i := range b.Businesses {
		if b.Businesses[i].Kind == hallKindID {
			halls++
			if len(b.Businesses[i].Helpers) > 0 {
				return fmt.Errorf("invalid hall")
			}
		}
	}
	if halls > 1 {
		return fmt.Errorf("two halls")
	}
	if err := b.validMeeting(); err != nil { // council_meeting.go
		return err
	}
	c := b.Council
	if c == nil {
		if halls > 0 {
			return fmt.Errorf("a hall with no council")
		}
		return nil
	}
	if halls == 0 || !plainText(c.Name, 40) || !plainText(c.Hall, 40) {
		return fmt.Errorf("invalid council")
	}
	if c.Wants != "" && (!b.isTownsfolk(c.Wants) || b.isChild(c.Wants)) {
		return fmt.Errorf("invalid builder %q", c.Wants)
	}
	seen := map[string]bool{}
	for _, s := range c.Seats {
		if seen[s.ID] || b.Entities[s.ID].Kind != Actor || b.isChild(s.ID) || s.Until <= s.Since {
			return fmt.Errorf("invalid council seat %q", s.ID)
		}
		seen[s.ID] = true
	}
	for _, id := range c.Standing {
		if b.Entities[id].Kind != Actor || b.isChild(id) || b.onCouncil(id) || seen["standing/"+id] {
			return fmt.Errorf("invalid candidate %q", id)
		}
		seen["standing/"+id] = true
	}
	return nil
}
