// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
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
	var spare []int
	for i := 1; i <= b.townsfolkCount(); i++ {
		if id := b.TownsfolkID(i); !b.isChild(id) && b.workplaceOf(id) == nil {
			spare = append(spare, i)
		}
	}
	shuffle(b.Seed, "town/helpers", spare)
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
