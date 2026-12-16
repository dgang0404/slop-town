// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Workplaces with staff (docs/plans/big-town.md, step 2). In a town bigger
// than the town size, a business has helpers besides whoever keeps it: as
// many as the seed picks, up to what the town's grown-ups can spare. The
// keeper opens up and stays until closing; each helper works a shift the
// seed picks, the morning's or the afternoon's, so the work is shared. They
// do the same job, and anyone who works there can let themselves in.
const (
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
	if b.Population <= townLargest || len(b.Businesses) == 0 {
		return
	}
	spare := b.spareGrownUps("town/helpers")
	b.hireToBalance(spare)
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
// anywhere else, only in a sized town in a town bigger than the town size.
func (b *Town) validHelpers(workers map[string]bool) error {
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if len(bz.Helpers) == 0 || b.townKept(bz) {
			continue // The station's officers are checked with the law (law.go).
		}
		if b.Population <= townLargest || len(bz.Helpers) > mostBalancedHelpers {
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
	fewestHands = 2
	mostHands   = 4

	// In a sized town, a big town draws from more kinds of business
	// than a small one, has more of them, and its workplace hires hands in
	// roles of their own, such as an apprentice or a cashier (the catalog's
	// street_business and workplace_hand tables).
	smallTownBusinesses = 10 // The catalog's first ten kinds, all a smaller town draws from.
	mostOnATile         = 16 // The most of one symbol the map shows on a square.
)

// Hand is a townsperson who works at the workplace.
type Hand struct {
	ID      string
	Role    string // One of the workplace staff's roles, or in a sized town one of the catalog's roles for hands.
	Station string `json:",omitempty"` // "prep" by the bench or "front" by the door.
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
		if id := b.TownsfolkID(i); !b.isChild(id) && b.workplaceOf(id) == nil && b.handOf(id) == nil && !b.isStaffMember(id) {
			spare = append(spare, i)
		}
	}
	shuffle(b.Seed, key, spare)
	return spare
}

// addHands gives the workplace its hands.
func (b *Town) addHands() {
	if b.Population <= townLargest {
		return
	}
	var roles []catalog.HandRole
	for _, post := range b.staffPosts() {
		if !slices.ContainsFunc(roles, func(r catalog.HandRole) bool { return r.Job == post.Role }) {
			station := "prep"
			if post.Station == "street" {
				station = "front" // Inside, by the door.
			}
			roles = append(roles, catalog.HandRole{Job: post.Role, Station: station})
		}
	}

	roles = append(roles, b.handRoles...)

	spare := b.spareGrownUps("town/hands")
	n := min(len(spare)/3, fewestHands+int(seededSample(b.Seed, "town/hands", 0)%(mostHands-fewestHands+1)))
	for i := range n {
		role := roles[seededSample(b.Seed, "town/hand-role", uint64(i))%uint64(len(roles))]
		h := Hand{ID: b.TownsfolkID(spare[i]), Role: role.Job}

		h.Station = role.Station

		b.Hands = append(b.Hands, h)
	}
}

// handShift is a hand's shift, in minutes from midnight: the morning's or
// the afternoon's half of their role's hours.
func (b *Town) handShift(h *Hand) (start, end int64) {
	start, end = openingMinute, closingMinute
	if job, ok := b.WorkJobs[h.Role]; ok {
		start, end = job.Start, job.End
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
	if start, end, _, ok := b.workShift(id); ok { // A post's own hours (cast_homes.go).
		return b.InteriorID, b.Entities[url.PathEscape(b.WorldID)+"/door"].Placement.Cell, start, end, true
	}
	return "", CellPosition{}, 0, 0, false
}

// worksShifts reports whether a townsperson goes out to work.
func (b *Town) worksShifts(id string) bool {
	return b.workplaceOf(id) != nil || b.handOf(id) != nil || b.isStaffMember(id)
}

// validHands checks the hands: grown-up townsfolk in the staff's roles,
// none working anywhere else, only in a sized town in a big town.
func (b *Town) validHands() error {
	if len(b.Hands) == 0 {
		return nil
	}
	if b.Population <= townLargest || len(b.Hands) > mostHands {
		return fmt.Errorf("hands at the workplace")
	}
	seen := map[string]bool{}
	for _, h := range b.Hands {
		staffRole := slices.ContainsFunc(b.staffPosts(), func(p catalog.StaffPost) bool { return p.Role == h.Role })
		if h.Station != "prep" && h.Station != "front" {
			return fmt.Errorf("invalid station for hand %q", h.ID)
		}
		if !b.isTownsfolk(h.ID) || b.isChild(h.ID) || seen[h.ID] || b.workplaceOf(h.ID) != nil ||
			!staffRole && (!plainText(h.Role, 40)) {
			return fmt.Errorf("invalid hand %q", h.ID)
		}
		seen[h.ID] = true
	}
	return nil
}

// bigTown reports whether a town is bigger than the town size.
func (b *Town) bigTown() bool { return b.Town != "" && b.Population > townLargest }

// bigTown reports whether a town about to be made is bigger than the town size.
func (setup TownSetup) bigTown() bool {
	return setup.Town == TownLarge || setup.Town == TownCity || setup.Town == TownCustom && setup.Population > townLargest
}

// chosenOr is how many the player chose, or the seed's number.
func chosenOr(chosen, seeded int) int {
	if chosen >= 0 {
		return chosen
	}
	return seeded
}

// mostBusinesses is how many businesses a town can have besides the
// workplace: ten, or in a big town in a sized town as many as it
// has townsfolk to work in them.
func (b *Town) mostBusinesses() int {
	if b.bigTown() {
		return b.townsfolkCount()
	}
	return maxBusinesses
}

// Hands at work (version 258). A hand works at a station inside the
// workplace: "prep", by the bench, or "front", by the door to the street,
// as their role says. Arriving for their shift, they walk to a square
// there, which the seed picks for each, and stay until it ends. While
// they're at it, the work trains the stats it uses, once a town day, as the
// staff's does: at the bench the prep work's, at the door serving's.

// handPost is the square where a hand works.
func (b *Town) handPost(h *Hand) (CellPosition, bool) {
	anchor := b.Entities[b.streetDoorID()].Placement.Cell
	if bench, ok := b.Entities[url.PathEscape(b.WorldID)+"/prep-bench"]; ok && h.Station == "prep" {
		anchor = bench.Placement.Cell
	}
	var spots []CellPosition
	for y, row := range b.Cells {
		for x := range row {
			at := CellPosition{FloorID: b.FloorID, X: x, Y: y}
			if at != anchor && b.isFloorCell(at) && b.inPlace(at, b.InteriorID) && inReach(at, anchor) {
				spots = append(spots, at)
			}
		}
	}
	if len(spots) == 0 {
		return CellPosition{}, false
	}
	return spots[seededSample(b.Seed, "work/post/"+h.ID, 0)%uint64(len(spots))], true
}

// handToPost walks a hand at work to their post, if they aren't there.
func (b *Town) handToPost(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	h := b.handOf(id)
	if h == nil || h.Station == "" || e.Seated {
		return spatialEffect{}, false
	}
	post, ok := b.handPost(h)
	if !ok || e.Placement.Cell == post {
		return spatialEffect{}, false
	}
	if _, dir, ok := b.routeStep(e.Placement.Cell, func(c CellPosition) bool { return c == post }); ok {
		return act(Proposal{Action: ActionMove, Args: ActionArgs{Direction: dir}}), true
	}
	return spatialEffect{}, false
}

// handPractice is what a hand's work trains: their role's own duty when
// it's one of the staff's, or else the workplace's prep or serving.
func (b *Town) handPractice(h *Hand) []string {
	role := h.Role
	if _, ok := b.WorkJobs[role]; !ok {
		for _, post := range b.staffPosts() {
			if post.Station != "street" {
				role = post.Role // Whoever works inside: the baker, say.
				break
			}
		}
	}
	if h.Station == "prep" {
		return b.WorkJobs[role].Prep.Practice
	}
	return b.WorkJobs[role].Front.Practice
}

// handsPractise lets each hand at their post during their shift train.
func (b *Town) handsPractise(tick int64) {
	minute := b.ClockMinute(tick)
	for i := range b.Hands {
		h := &b.Hands[i]
		e := b.Entities[h.ID]
		start, end := b.handShift(h)
		if h.Station == "" || e.Dead || e.Seated || e.Fatigue >= fatigueLimit || minute < start || minute >= end {
			continue
		}
		if post, ok := b.handPost(h); ok && e.Placement.Cell == post {
			b.trainAtWork(h.ID, b.handPractice(h), tick)
		}
	}
}

// Work for most (version 259, docs/plans/big-town.md step 4). A big town's
// businesses take on helpers until about two in three grown-ups work, as in
// a real town where some are retired, at home or between jobs. Some shops
// take on more than others, as the seed decides, up to eight each.
const (
	mostBalancedHelpers = 8
)

// hireToBalance shares out helpers from the spare grown-ups, a round at a
// time, each business in an order the seed picks and sometimes passed over
// in a round, until two in three grown-ups work or every shop is full.
func (b *Town) hireToBalance(spare []int) {
	grownUps := 0
	for i := 1; i <= b.townsfolkCount(); i++ {
		if !b.isChild(b.TownsfolkID(i)) {
			grownUps++
		}
	}
	need := grownUps*2/3 - (grownUps - len(spare))
	order := make([]int, len(b.Businesses))
	for i := range order {
		order[i] = i
	}
	shuffle(b.Seed, "town/hiring", order)
	for round := uint64(0); need > 0 && len(spare) > 0; round++ {
		hired := false
		for _, i := range order {
			bz := &b.Businesses[i]
			if need == 0 || len(spare) == 0 || len(bz.Helpers) >= mostBalancedHelpers || b.townKept(bz) {
				continue
			}
			if round > 0 && seededSample(b.Seed, "town/hiring/"+bz.FloorID, round)%3 == 0 {
				continue // Not this round: some shops need fewer hands.
			}
			bz.Helpers = append(bz.Helpers, b.TownsfolkID(spare[0]))
			spare, need, hired = spare[1:], need-1, true
		}
		if !hired && round > 0 && !slices.ContainsFunc(b.Businesses, func(bz Business) bool { return len(bz.Helpers) < mostBalancedHelpers && !b.townKept(&bz) }) {
			return // Every shop is full.
		}
		if round > 4*mostBalancedHelpers {
			return
		}
	}
}

// hireStaff gives each of the workplace's posts a grown-up townsperson with
// no other work, drawn by the seed, like a business hiring
// (docs/plans/full-town-cleanup.md, step 3, part 3). The post's placeholder,
// made with the room, gives them their place at the start of the day and
// goes.
func (b *Town) hireStaff() error {
	prefix := url.PathEscape(b.WorldID) + "/"
	var pool []int
	for i := 1; i <= b.townsfolkCount(); i++ {
		if !b.isChild(b.TownsfolkID(i)) && !slices.Contains(b.lawOfficers, i) {
			pool = append(pool, i)
		}
	}
	if len(pool) < len(b.Staff) {
		return fmt.Errorf("a town of %d hasn't enough grown-ups for the %s's %d posts", b.Population, b.InteriorKind, len(b.Staff))
	}
	shuffle(b.Seed, "town/staff", pool)
	for i := range b.Staff {
		post := prefix + b.Staff[i].LocalID()
		hired := b.TownsfolkID(pool[i])
		e, placeholder := b.Entities[hired], b.Entities[post]
		e.Placement, e.RestInPlacePercent, e.BakingBouts = placeholder.Placement, placeholder.RestInPlacePercent, placeholder.BakingBouts
		b.Entities[hired] = e
		delete(b.Entities, post)
		b.Staff[i].PersonID = strings.TrimPrefix(hired, prefix)
	}
	return nil
}
