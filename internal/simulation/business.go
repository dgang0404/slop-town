// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Careers and businesses (docs/plans/procedural-towns.md, step 5). Besides
// the workplace, a town the player sized has a few businesses along its street:
// a tea room, a bookshop, a greengrocer's and so on, from a list packs can
// change. The player can choose how many; otherwise the seed picks, more for
// a bigger town. The seed picks which kinds, where on the street each stands,
// and which townsperson works in each: that is their career.
//
// A business is a building with a numbered front door on the street, like a
// home, and a shop floor of its own. During its opening hours anyone can go
// in and out (“go into the bookshop”); outside them its door is locked to
// everyone but whoever works there. A worker sets off for work a little
// before opening, at a time the seed picks each day, stays until closing and
// goes home. Everyone else may spend their daily outing in an open business
// instead of the workplace, as the seed decides. Nothing is bought or sold yet:
// that waits for the economy.
const (
	workLead      = 30 // A worker sets off with up to this many minutes to spare, less ten.
	shopFloorPlan = "#####/#e..#/#...#/#####"
	InBusiness    = PerceptionKind("in_business") // Inside one of the town's businesses.
)

// BusinessKind is one kind of business a town can have. Its ID is what a
// save records and what a mod's list can change. Hours are on the 24-hour clock.
type BusinessKind struct {
	ID     string
	Name   string // How the place is called, such as “bookshop”.
	Job    string // What its worker does, such as “bookseller”.
	Opens  int
	Closes int
	// Station is what work its station is for: making at a "bench", keeping
	// at a "desk", tending at a "chair" (job_duty.go); "" for a kind with
	// only its counter.
	Station string `json:",omitempty"`
}

// businessKinds are the base game's businesses.
var businessKinds = []BusinessKind{
	{"tea-room", "tea room", "tea maker", 8, 17, "bench"},
	{"bookshop", "bookshop", "bookseller", 9, 17, "desk"},
	{"greengrocer", "greengrocer's", "greengrocer", 7, 16, "bench"},
	{"florist", "florist's", "florist", 9, 16, "bench"},
	{"tailor", "tailor's", "tailor", 9, 17, "bench"},
	{"hardware-shop", "hardware shop", "shopkeeper", 8, 17, "bench"},
	{"sweet-shop", "sweet shop", "confectioner", 10, 18, "bench"},
	{"cobbler", "cobbler's", "cobbler", 8, 16, "bench"},
	{"barber", "barber's", "barber", 9, 17, "chair"},
	{"library", "library", "librarian", 9, 17, "desk"},
}

// Business is one business in town: its kind, its shop floor, its front
// door, and who works there.
type Business struct {
	Service  *BusinessKind `json:",omitempty"`
	Kind     string        // The ID of its kind, from the business list.
	FloorID  string
	Cells    [][]TownCell
	Entry    CellPosition // Where someone arrives inside.
	Outside  CellPosition // The square on the street in front of its door.
	Door     string
	Number   int
	Worker   string
	Helpers  []string     `json:",omitempty"` // Who else works there, (staff.go).
	Roles    []string     `json:",omitempty"` // Each helper's role, in order: a nurse, a receptionist (roles.go).
	Stations []string     `json:",omitempty"` // At the workplace, everyone's station, keeper first: "prep" or "front" (workplace_staff.go).
	Job      string       `json:",omitempty"` // At the workplace, the keeper's own job: the baker.
	Shut     bool         `json:",omitempty"` // Closed for good, by its keeper's choice (big_decision.go).
	Posts    int          `json:",omitempty"` // At the workplace, how many of them, keeper first, hold its own posts; the rest are hands.
	Upstairs [][]TownCell `json:",omitempty"` // An inn's rooms, with a pack (night_rooms.go).
	Rooms    []NightRoom  `json:",omitempty"` // Who has them tonight.
	Money    int64        `json:",omitempty"` // Its money, for wages and supplies (money.go).
	// In trouble for money (trouble.go): short time, the council asked, or
	// closed for a while; and the day that began, or, closed, it opens again.
	Trouble    int    `json:",omitempty"`
	TroubleDay int64  `json:",omitempty"`
	Racket     Racket `json:",omitzero"` // With the brawler's pack (brawl_rackets.go).
}

func (b *Town) businessList() []BusinessKind {
	if b.Content != nil && len(b.Content.Businesses) > 0 {
		return b.Content.Businesses
	}
	if len(b.CatalogBusinesses) > 0 {
		return b.CatalogBusinesses
	}
	return businessKinds
}

// kindOf is a business's kind.
func (b *Town) kindOf(bz *Business) BusinessKind {
	if bz.Service != nil {
		return *bz.Service
	}
	if b.isWorkplace(bz) {
		return b.workplaceBusinessKind() // workplace_floor.go
	}
	for _, k := range b.businessList() {
		if k.ID == bz.Kind {
			return k
		}
	}
	if b.isStation(bz) {
		return b.lawKind() // law.go
	}
	if b.isGraveyard(bz) {
		return graveyardKind // graveyard.go
	}
	if b.isHall(bz) {
		return b.hallKind() // council.go
	}
	return BusinessKind{}
}

// businessAt is the business whose shop floor this square is on, or nil.
func (b *Town) businessAt(cell CellPosition) *Business {
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; cell.FloorID == bz.FloorID || bz.Upstairs != nil && cell.FloorID == roomsFloor(bz) {
			return bz
		}
	}
	return nil
}

// businessOn is the business with this floor ID, or nil.
func (b *Town) businessOn(floor string) *Business {
	return b.businessAt(CellPosition{FloorID: floor})
}

// businessNamed is the business a place ID names, by its kind's ID or by its
// name as a player would type it (“town/greengrocers” for the greengrocer's).
func (b *Town) businessNamed(space string) *Business {
	if bz := b.businessOn(space); bz != nil {
		return bz
	}
	local, ok := strings.CutPrefix(space, url.PathEscape(b.WorldID)+"/")
	if !ok {
		return nil
	}
	for i := range b.Businesses {
		k := b.kindOf(&b.Businesses[i])
		if local == strings.NewReplacer(" ", "-", "'", "", "’", "").Replace(b.shopName(&b.Businesses[i])) || (local == k.ID && b.shopName(&b.Businesses[i]) == k.Name) {
			return &b.Businesses[i]
		}
	}
	return nil
}

// workplaceOf is where someone works, or nil.
func (b *Town) workplaceOf(id string) *Business {
	if j := b.contractOn(id, townDay(b.now)); j != nil {
		if z := b.businessOn(j.Floor); z != nil && !b.isWorkplace(z) && !z.Shut {
			return z
		}
		return nil
	}
	for i := range b.Businesses {
		if worksAt(&b.Businesses[i], id) && !b.Businesses[i].Shut && !b.isWorkplace(&b.Businesses[i]) { // The workplace's people are its staff and hands (workplace_staff.go).
			return &b.Businesses[i]
		}
	}
	return nil
}

// openAt reports whether a business is open at this tick.
func (b *Town) openAt(bz *Business, tick int64) bool {
	if b.shopDown(bz) {
		return false // building_ruin.go
	}
	if b.isWorkplace(bz) {
		return b.workplaceOpen(tick) // Its staff's hours (town_time.go).
	}
	if bz.Service != nil && (bz.Kind == "hospital" || bz.Kind == shelterKind) {
		return true
	}
	if b.isGraveyard(bz) && b.funeralOn(tick) {
		return true // Open for the funeral, kept or not (funeral.go).
	}
	if bz.Shut {
		return false // For good (big_decision.go).
	}
	if !slices.ContainsFunc(staffOf(bz), func(id string) bool { return !b.Entities[id].Dead }) {
		return false // Nobody to open it (death.go).
	}
	if bz.Kind == townInnKind {
		return true // The door's on the latch all night, for the rooms (inn.go).
	}
	k := b.kindOf(bz)
	minute := b.ClockMinute(tick)
	return minute >= int64(k.Opens*60) && minute < int64(k.Closes*60)
}

// seededBusinesses is how many businesses the seed gives a town of this size.
func (b *Town) seededBusinesses() int {
	least, most := max(1, (b.Population+villageLargest-1)/villageLargest), max(2, b.Population/8)
	return b.rangeFor("town/businesses", least, most)
}

// addBusinesses opens the town's businesses: chosen is how many the player
// asked for, or -1 to let the seed pick.
func (b *Town) addBusinesses(chosen int) error {
	// The sites at the edge of town are on the trail, by a draw of their own (trail_sites.go).
	all := b.businessList()
	// The allotments, the greenhouse and the goods yard are added on their own (allotments.go).
	kinds := slices.DeleteFunc(slices.Clone(all), func(k BusinessKind) bool { return slices.Contains(trailSiteKinds, k.ID) || addedApart(k.ID) })
	var workers []int // Grown-ups only (family.go).
	for i := 1; i <= b.townsfolkCount(); i++ {
		if !b.isChild(b.TownsfolkID(i)) && !slices.Contains(b.lawOfficers, i) && !b.isStaffMember(b.TownsfolkID(i)) { // Not the law's (law.go), nor the workplace's (staff.go).
			workers = append(workers, i)
		}
	}
	n := min(chosenOr(chosen, min(b.seededBusinesses(), len(kinds))), len(workers))
	if !b.sized() || len(kinds) == 0 {
		n = min(n, len(kinds))
	}
	if chosen > n || chosen < -1 {
		return fmt.Errorf("a town of %d can have at most %d businesses besides the workplace", b.Population, n)
	}
	order := make([]int, len(kinds))
	for i := range order {
		order[i] = i
	}
	// Give later trades independent draws, keeping the original streets in order.
	var later []int
	for _, kind := range []string{"herb-shop", "fire-station", "builders-yard"} {
		if i := slices.IndexFunc(kinds, func(k BusinessKind) bool { return k.ID == kind }); i >= 0 {
			later = append(later, i)
			order = slices.DeleteFunc(order, func(j int) bool { return j == i })
		}
	}
	shuffle(b.Seed, "town/business-kinds", order)
	for _, i := range later {
		order = slices.Insert(order, b.rangeFor("town/"+kinds[i].ID, 0, len(order)), i)
	}
	b.flavourFirst(kinds, order) // setting_era.go
	shuffle(b.Seed, "town/workers", workers)
	for i := range n {
		k := kinds[order[i%len(order)]]
		bz := Business{Kind: k.ID, FloorID: b.shopFloorID(len(b.Businesses), k.ID), Worker: b.TownsfolkID(workers[i])}
		cells, marks, err := b.shopFloor(bz.FloorID)
		if err != nil {
			return err
		}
		bz.Cells, bz.Entry = cells, marks['e']
		b.Businesses = append(b.Businesses, bz)
	}
	return b.addOwnPlots(chosen, all, workers[min(n, len(workers)):]) // allotments.go
}

// shuffle puts a list in an order the seed picks.
func shuffle[T any](seed int64, stream string, list []T) {
	for i := len(list) - 1; i > 0; i-- {
		j := int(seededSample(seed, stream, uint64(i)) % uint64(i+1))
		list[i], list[j] = list[j], list[i]
	}
}

func splitPlan(plan string) []string { return strings.Split(plan, "/") }

// enterBusiness takes one step of a trip into a business: a walk to its front
// door, then in.
func (b *Town) enterBusiness(actorID string, actor SpatialEntity, bz *Business) (spatialEffect, *actionFailure) {
	name := "the " + b.shopName(bz)
	at := actor.Placement.Cell
	if b.shopDown(bz) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-ruin-shop-in", "There's only rubble where {place} was.", map[string]string{"place": name})} // building_ruin.go
	}
	switch {
	case at.FloorID == bz.FloorID:
		return spatialEffect{}, b.namedActionFail("already_in_state", "fail-already-in-place", "You are already in "+name+".", map[string]string{"place": name})
	case b.businessAt(at) == bz: // Upstairs there: down to its floor (night_rooms.go).
		if _, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c.FloorID == bz.FloorID }); ok {
			return b.move(actorID, actor, dir)
		}
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-go-out-first", "Go out first.")
	case !b.outdoors(at) && b.businessAt(at) != nil && b.businessAt(at).FloorID != b.FloorID:
		return b.goOut(actorID, actor) // From one shop to another: out first (long_wait.go).
	case b.atHome(at):
		return b.goOut(actorID, actor) // Out of the front door first, then on (owner, 22 December 2026).
	case !b.outdoors(at): // A side street is outdoors too (side_streets.go).
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-go-out-first", "Go out first.")
	case !b.openAt(bz, b.now) && !b.employedAt(bz, actorID) && !b.keyHolder(bz, actorID) && !b.partDown(bz.Door, "door"):
		if bz.Kind == allotmentsKind {
			name = "the gate to " + name // “The allotments is closed.”
		}
		return spatialEffect{}, b.namedActionFail("locked", "fail-shop-closed", capitalize(name)+" is closed.", map[string]string{"name": capitalize(name)})
	}
	if at != bz.Outside {
		arrived := func(c CellPosition) bool { return c == bz.Outside }
		next, dir, ok := b.routeStep(at, arrived)
		if !ok {
			return spatialEffect{}, b.namedActionFail("route_blocked", "fail-route-into-place", "You can't see a way into "+name+".", map[string]string{"place": name})
		}
		toward := b.walkTowardMessage(name)
		effect, failure := b.walkTowards(actorID, actor, next, dir, toward, toward, false)
		if failure == nil {
			effect.payload.Target = bz.FloorID
		}
		return effect, failure
	}
	if b.barred(actorID, bz, b.now) && !b.employedAt(bz, actorID) {
		return spatialEffect{}, b.turnedAway(actorID)
	}
	if b.sexShop(bz) && !b.grownForToys(actorID) && !b.employedAt(bz, actorID) {
		return spatialEffect{}, b.actionFail("refused", "fail-toys-grown", "That's for grown-ups.")
	}
	actor.Placement.Cell, actor.HiddenBehind, actor.Seated = bz.Entry, "", false
	return spatialEffect{kind: "actor_went_in", payload: EventPayload{Destination: bz.Entry, Target: bz.FloorID},
		message: b.goIntoPlaceMessage(name), entityID: actorID, entity: actor}, nil
}

func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}

// Career is someone's work, such as “bookseller at the bookshop”, or "".
func (b *Town) Career(id string) string {
	if j := b.Entities[id].Contract; j != nil {
		return b.jobTitle(*j)
	}
	if bz := b.workplaceOf(id); bz != nil {
		k := b.kindOf(bz)
		if role := roleOf(bz, id); role != "" {
			return b.roleName(bz.Kind, role) + " at the " + k.Name // roles.go
		}
		return k.Job + " at the " + k.Name
	}
	if id == b.playerID() && b.PlayerJob != "" {
		return b.PlayerJob + " at the " + b.Workplace() // player_job.go
	}
	if bz := b.workplaceEntry(); bz != nil && worksAt(bz, id) { // Its posts and hands, by the same rule (workplace_staff.go).
		return cmp.Or(b.roleName(bz.Kind, roleOf(bz, id)), bz.Job) + " at the " + b.Workplace()
	}
	return ""
}

// BusinessNames are the businesses in town besides the workplace, for the terminal.
func (b *Town) BusinessNames() []string {
	var names []string
	for i := range b.Businesses {
		if !b.isWorkplace(&b.Businesses[i]) {
			names = append(names, b.shopName(&b.Businesses[i]))
		}
	}
	return names
}

func (b *Town) validBusinesses() error {
	if len(b.Businesses) == 0 {
		return nil
	}
	most := b.publicRows() + min(b.mostBusinesses(), b.townsfolkCount())
	if b.station() != nil {
		most++ // The station besides (law.go).
	}
	if b.graveyard() != nil {
		most++ // And the graveyard (graveyard.go).
	}
	if b.hall() != nil {
		most++ // And the council's hall (council.go).
	}
	if b.workplaceEntry() != nil {
		most++ // And the workplace (workplace_floor.go).
	}
	if b.Town == "" || len(b.Businesses) > most {
		return fmt.Errorf("invalid businesses")
	}
	kinds, workers := map[string]bool{}, map[string]bool{}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.isWorkplace(bz) {
			if err := b.validWorkplaceFloor(bz); err != nil { // workplace_floor.go
				return err
			}
			continue
		}
		k := b.kindOf(bz)
		clerkless := b.isHall(bz) && bz.Worker == "" // Kept by the council itself (council.go).
		if k.ID == "" || bz.FloorID != b.shopFloorID(i, k.ID) || !clerkless && (bz.Service == nil || bz.Worker != "") && (!b.townsperson(bz.Worker) || workers[bz.Worker]) || bz.Service != nil && (k.ID != bz.Kind || !validBusinessKind(k) || kinds[k.ID]) {
			return fmt.Errorf("invalid business %q", bz.Kind)
		}
		kinds[k.ID] = true
		if !clerkless {
			workers[bz.Worker] = true
		}
		if !b.townKept(bz) {
			if cells, _, err := b.shopFloor(bz.FloorID); err != nil || !slices.EqualFunc(cells, bz.Cells, slices.Equal) { // Drawn again, it's the same (shop_floor.go).
				return fmt.Errorf("invalid floor plan for %q", bz.Kind)
			}
		} else if !fixedFloor(bz) { // The law's station and the graveyard keep their fixed room for now.
			return fmt.Errorf("invalid floor plan for %q", bz.Kind)
		}
		if err := b.validNightRooms(bz); err != nil {
			return err
		}
		if bz.Entry.FloorID != bz.FloorID || !b.isFloorCell(bz.Entry) || !b.isFloorCell(bz.Outside) || b.cellAt(bz.Outside).SpaceID != b.StreetID {
			return fmt.Errorf("invalid way into %q", bz.Kind)
		}
	}
	if err := b.validRoles(); err != nil { // roles.go
		return err
	}
	if err := b.validHelpers(workers); err != nil {
		return err
	}
	if err := b.validLaw(workers); err != nil {
		return err
	}
	if err := b.validCouncil(); err != nil { // council.go
		return err
	}
	if err := b.validGraveyard(); err != nil {
		return err
	}
	return b.validHands()
}

// validBusinessKind checks a business list from a pack or a save.
func validBusinessKind(k BusinessKind) bool {
	return plainText(k.Name, 40) && plainText(k.Job, 40) && k.Opens >= 5 && k.Closes <= 22 && k.Opens+2 <= k.Closes &&
		(k.Station == "" || slices.Contains(shopStations, k.Station))
}

// fixedFloor reports whether a business's floor is the fixed room the law's
// station and the graveyard still have.
func fixedFloor(bz *Business) bool {
	plan := splitPlan(publicPlan(bz.Kind))
	if len(bz.Cells) != len(plan) {
		return false
	}
	for y, line := range plan {
		if len(bz.Cells[y]) != len(line) {
			return false
		}
		for x, tile := range line {
			if bz.Cells[y][x] != (TownCell{SpaceID: bz.FloorID, Wall: tile == '#'}) {
				return false
			}
		}
	}
	return true
}

// keyHolder is whether someone lets themselves into the workplace while it's
// shut: the player and its staff and hands work there, whatever its hours
// (full-town-cleanup.md, step 3, part 4, piece 6: a barber's opens at nine,
// and its people come before).
func (b *Town) keyHolder(bz *Business, id string) bool {
	if b.Entities[id].Contract != nil {
		return b.employedAt(bz, id) && b.standing(id) == BeyondSatisfactory
	}
	return b.isWorkplace(bz) && (id == b.playerID() || b.isStaffMember(id) || b.handOf(id) != nil)
}
