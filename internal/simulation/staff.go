// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Workplaces with staff (docs/plans/big-town.md, step 2). In a town bigger
// than the town size, a business has helpers besides whoever keeps it: as
// many as the seed picks, up to what the town's grown-ups can spare. The
// keeper opens up and stays until closing; each helper works a shift the
// seed picks, the morning's or the afternoon's, so the work is shared. They
// do the same job, and anyone who works there can let themselves in.
const (
	staffVersion = 255
	mostHelpers  = 3 // The most helpers a business has.
	shiftOverlap = 60
)

// staffOf is everyone who works at a business: its keeper first.
func staffOf(bz *Business) []string { return append([]string{bz.Worker}, bz.Helpers...) }

// worksAt reports whether someone works at a business.
func worksAt(bz *Business, id string) bool { return id == bz.Worker || slices.Contains(bz.Helpers, id) }

// addHelpers gives each business its helpers, from the grown-ups who don't
// work yet, when the town is bigger than the town size.
func (b *Town) addHelpers() {
	if b.ContentVersion < staffVersion || b.Population <= townLargest || len(b.Businesses) == 0 {
		return
	}
	spare := b.spareGrownUps("town/helpers")
	most := min(mostHelpers, len(spare)/(3*len(b.Businesses)))
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		n := int(seededSample(b.Seed, "town/helpers/"+bz.FloorID, 0) % uint64(most+1))
		for range n {
			bz.Helpers = append(bz.Helpers, b.TownsfolkID(spare[0]))
			spare = spare[1:]
		}
	}
}

// shiftOf is the part of a business's day someone works there, in minutes
// from midnight: the keeper's whole day, or a helper's half of it.
func (b *Town) shiftOf(bz *Business, id string) (start, end int64) {
	k := b.kindOf(bz)
	start, end = int64(k.Opens*60), int64(k.Closes*60)
	if id == bz.Worker {
		return start, end
	}
	middle := (start + end) / 2
	if seededSample(b.Seed, "work/shift/"+id, 0)%2 == 0 {
		return start, min(end, middle+shiftOverlap/2) // The morning's.
	}
	return max(start, middle-shiftOverlap/2), end // The afternoon's.
}

// validHelpers checks the helpers: grown-up townsfolk, none working
// anywhere else, only from staffVersion in a town bigger than the town size.
func (b *Town) validHelpers(workers map[string]bool) error {
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if len(bz.Helpers) == 0 {
			continue
		}
		if b.ContentVersion < staffVersion || b.Population <= townLargest || len(bz.Helpers) > mostHelpers {
			return fmt.Errorf("helpers at the %s", bz.Kind)
		}
		for _, id := range bz.Helpers {
			if !b.isTownsfolk(id) || workers[id] || b.isChild(id) {
				return fmt.Errorf("invalid helper %q at the %s", id, bz.Kind)
			}
			workers[id] = true
		}
	}
	return nil
}

// Hands at the workplace (version 256). In a town bigger than the town size
// the workplace takes on hands from the townsfolk too, two to four as the
// seed picks, each in one of its staff's roles, such as another baker, and
// each on a shift the seed picks within that role's hours.
const (
	handsVersion = 256
	fewestHands  = 2
	mostHands    = 4

	// From catalogHandsVersion a big town draws from more kinds of business
	// than a small one, has more of them, and its workplace hires hands in
	// roles of their own, such as an apprentice or a cashier (the catalog's
	// street_business and workplace_hand tables).
	catalogHandsVersion = 257
	smallTownBusinesses = 10 // The catalog's first ten kinds, all a smaller town draws from.
	mostOnATile         = 16 // The most of one symbol the map shows on a square.
)

// Hand is a townsperson who works at the workplace.
type Hand struct {
	ID   string
	Role string // One of the workplace staff's roles.
}

// handOf is someone's place among the workplace's hands, or nil.
func (b *Town) handOf(id string) *Hand {
	for i := range b.Hands {
		if b.Hands[i].ID == id {
			return &b.Hands[i]
		}
	}
	return nil
}

// spareGrownUps are the grown-up townsfolk who don't work yet, in an order
// the seed picks.
func (b *Town) spareGrownUps(key string) []int {
	var spare []int
	for i := 1; i <= b.townsfolkCount(); i++ {
		if id := b.TownsfolkID(i); !b.isChild(id) && b.workplaceOf(id) == nil && b.handOf(id) == nil {
			spare = append(spare, i)
		}
	}
	shuffle(b.Seed, key, spare)
	return spare
}

// addHands gives the workplace its hands.
func (b *Town) addHands() {
	if b.ContentVersion < handsVersion || b.Population <= townLargest {
		return
	}
	var roles []string
	for _, post := range b.staffPosts() {
		if !slices.Contains(roles, post.Role) {
			roles = append(roles, post.Role)
		}
	}
	if b.ContentVersion >= catalogHandsVersion {
		roles = append(roles, b.handRoles...)
	}
	spare := b.spareGrownUps("town/hands")
	n := min(len(spare)/3, fewestHands+int(seededSample(b.Seed, "town/hands", 0)%(mostHands-fewestHands+1)))
	for i := range n {
		role := roles[seededSample(b.Seed, "town/hand-role", uint64(i))%uint64(len(roles))]
		b.Hands = append(b.Hands, Hand{ID: b.TownsfolkID(spare[i]), Role: role})
	}
}

// handShift is a hand's shift, in minutes from midnight: the morning's or
// the afternoon's half of their role's hours.
func (b *Town) handShift(h *Hand) (start, end int64) {
	start, end = openingMinute, closingMinute
	if b.usesCatalogJobs() {
		if job, ok := b.WorkJobs[h.Role]; ok {
			start, end = job.Start, job.End
		}
	}
	middle := (start + end) / 2
	if seededSample(b.Seed, "work/shift/"+h.ID, 0)%2 == 0 {
		return start, min(end, middle+shiftOverlap/2)
	}
	return max(start, middle-shiftOverlap/2), end
}

// workShiftOf is a townsperson's shift today at a business or the
// workplace: where, and when in minutes from midnight.
func (b *Town) workShiftOf(id string) (place string, door CellPosition, start, end int64, ok bool) {
	if bz := b.workplaceOf(id); bz != nil {
		start, end = b.shiftOf(bz, id)
		return bz.FloorID, bz.Outside, start, end, true
	}
	if h := b.handOf(id); h != nil {
		start, end = b.handShift(h)
		return b.InteriorID, b.Entities[url.PathEscape(b.WorldID)+"/door"].Placement.Cell, start, end, true
	}
	return "", CellPosition{}, 0, 0, false
}

// worksShifts reports whether a townsperson goes out to work.
func (b *Town) worksShifts(id string) bool { return b.workplaceOf(id) != nil || b.handOf(id) != nil }

// validHands checks the hands: grown-up townsfolk in the staff's roles,
// none working anywhere else, only from handsVersion in a big town.
func (b *Town) validHands() error {
	if len(b.Hands) == 0 {
		return nil
	}
	if b.ContentVersion < handsVersion || b.Population <= townLargest || len(b.Hands) > mostHands {
		return fmt.Errorf("hands at the workplace")
	}
	seen := map[string]bool{}
	for _, h := range b.Hands {
		staffRole := slices.ContainsFunc(b.staffPosts(), func(p catalog.StaffPost) bool { return p.Role == h.Role })
		if !b.isTownsfolk(h.ID) || b.isChild(h.ID) || seen[h.ID] || b.workplaceOf(h.ID) != nil ||
			!staffRole && (b.ContentVersion < catalogHandsVersion || !plainText(h.Role, 40)) {
			return fmt.Errorf("invalid hand %q", h.ID)
		}
		seen[h.ID] = true
	}
	return nil
}

// bigTown reports whether a town is bigger than the town size.
func (b *Town) bigTown() bool { return b.Town == TownCustom && b.Population > townLargest }

// bigTown reports whether a town about to be made is bigger than the town size.
func (setup TownSetup) bigTown() bool {
	return setup.Town == TownCustom && setup.Population > townLargest
}

// chosenOr is how many the player chose, or the seed's number.
func chosenOr(chosen, seeded int) int {
	if chosen >= 0 {
		return chosen
	}
	return seeded
}

// mostBusinesses is how many businesses a town can have besides the
// workplace: ten, or in a big town from catalogHandsVersion one of each kind.
func (b *Town) mostBusinesses() int {
	if b.bigTown() && b.ContentVersion >= catalogHandsVersion {
		return len(b.businessList())
	}
	return maxBusinesses
}
