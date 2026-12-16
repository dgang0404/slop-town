// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Balance (docs/plans/big-town.md, step 4) is a developer's count of how a
// town holds together right now: work against grown-ups, homes against
// households, food against mouths, and businesses with nobody left to run
// them. It sees the whole town, so it isn't for players.
type Balance struct {
	People, GrownUps, Children int
	Working                    int // Grown-ups with work: a business, the workplace's staff or hands.
	Homes, EmptyHomes          int
	MostInAHome                int
	Hungry                     int // Not eaten for a waking day (hunger.go).
	LarderFood                 int // Things to eat in every larder in town.
	Businesses, Unstaffed      int // Unstaffed: nobody alive works there.
}

// Balance counts the town as it is now.
func (b *Town) Balance() Balance {
	var r Balance
	for _, id := range b.residentIDs() {
		e := b.Entities[id]
		if e.Dead {
			continue
		}
		r.People++
		if e.Hungry {
			r.Hungry++
		}
		switch {
		case b.isChild(id):
			r.Children++
			continue
		case b.hasJob(id):
			r.Working++
		}
		r.GrownUps++
	}
	r.Homes = len(b.Homes)
	for i := range b.Homes {
		living := 0
		for _, id := range b.residentIDs() {
			if b.Homes[i].livesIn(id) && !b.Entities[id].Dead {
				living++
			}
		}
		if living == 0 {
			r.EmptyHomes++
		}
		r.MostInAHome = max(r.MostInAHome, living)
		if larder := b.larderOn(b.Homes[i].FloorID); larder != "" {
			for _, e := range b.Entities {
				if e.Placement.HolderID == larder && e.Kind == Item {
					r.LarderFood++
				}
			}
		}
	}
	r.Businesses = len(b.Businesses)
	for i := range b.Businesses {
		if b.isWorkplace(&b.Businesses[i]) {
			continue
		}
		alive := false
		for _, id := range staffOf(&b.Businesses[i]) {
			alive = alive || !b.Entities[id].Dead
		}
		if !alive {
			r.Unstaffed++
		}
	}
	return r
}

// Minute is the town's clock now, in minutes after midnight, for developer tools.
func (c *Coordinator) Minute() int64 { return c.town.ClockMinute(c.clock.Tick()) }
