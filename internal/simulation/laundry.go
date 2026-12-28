// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Clean and dirty clothes, and the laundry (docs/plans/workplaces-and-economy.md;
// the owner's answers, 27 December 2026). The same for the player and townsfolk.
//
//   - Dirt. A day's wear counts for a little, and so do rain, soil and pets, and
//     messy work for more: each at most once a day. Nobody's told off for it.
//   - What it does. Clothes just washed add 1 to charm for a day. Very dirty
//     ones take 1 off, until they're washed.
//   - Washing them. At home, free, with hours of drying, longer when it's wet
//     out. At the laundry, for a coin: they're done while whoever it is waits
//     and talks with whoever else is there. Or left there for a bit more, and
//     collected later. Something else is worn meanwhile, and nothing's taken off
//     for it.
//   - The laundry's own work: clean sheets and towels for the inn, the hospital,
//     the baths and the gym (supply_chains.go).
const (
	laundryKind = "laundry"

	ActionLaunder ActionKind = "wash_clothes"    // Body is "" to do it yourself, or launderLeft.
	ActionCollect ActionKind = "collect_clothes" // Clean, dry and yours again.

	launderLeft = "leave"
	cleanSheets = "basket of clean sheets"
	launderKind = "clothes_washing"
	collectKind = "clothes_collected"

	freshCharm  = 1 // What just-washed clothes add to charm, and very dirty ones take off.
	freshLasts  = minutesPerDay
	soilOfDay   = 1 // How much dirtier clothes get, by what's happened to them.
	soilOfWork  = 2
	soilMost    = 20 // No dirtier than this.
	launderOwn  = 1  // Coins to use a machine or a tub there.
	launderDone = 1  // More, on top, to leave them.
)

// What clothes can be dirtied by, each once a day.
const (
	soiledByWear uint8 = 1 << iota
	soiledByWork
	soiledByRain
	soiledByEarth
)

// Seeded: each draws its own (seeded_number.go).
var (
	soilShows     = seededNumber{"clothes look dirty", 10, 14}      // How dirty, before it shows.
	soilMinded    = seededNumber{"clothes minded", 6, 12}           // How dirty, before a townsperson washes them.
	soilSplash    = seededNumber{"clothes splashed", 1, 3}          // Out of a hundred, each minute out in the wet.
	laundryGoers  = seededNumber{"laundry goers", 2, 4}             // One in this many townsfolk takes it to the laundry.
	laundryLeave  = seededNumber{"laundry leavers", 2, 3}           // One in this many of those leaves it there.
	dryAtHome     = seededNumber{"clothes dry at home", 240, 420}   // Minutes, washing and drying.
	dryInWet      = seededNumber{"clothes dry in the wet", 90, 180} // Minutes more, in rain, fog or snow.
	washThere     = seededNumber{"clothes washed there", 35, 55}    // Minutes.
	washLeft      = seededNumber{"clothes left there", 150, 260}    // Minutes.
	sheetsEvery   = seededNumber{"hospital sheets every", 2, 4}     // Days. The rest, it's the pharmacy's bandages.
	washesAtHours = seededNumber{"clothes washed at", 9 * 60, 19 * 60}
)

// ClothesWash is somebody's washing: where it is, and when it's done.
type ClothesWash struct {
	Floor string
	Ready int64
	Left  bool `json:",omitempty"` // Left with the laundry.
}

var laundryIDs = []string{"laundry-home", "laundry-own", "laundry-own-free", "laundry-left", "laundry-left-free", "laundry-fresh", "laundry-ready", "laundry-wait", "laundry-told", "laundry-dirty",
	"laundry-open", "laundry-looks-fresh", "laundry-looks-dirty",
	"fail-laundry-where", "fail-laundry-clean", "fail-laundry-already", "fail-laundry-dear", "fail-laundry-not-here", "fail-laundry-not-ready", "fail-laundry-none"}

// soiled dirties somebody's clothes, once a day for each cause.
func (b *Town) soiled(e *SpatialEntity, by uint8, much int) {
	day := townDay(b.now)
	if e.SoilDay != day {
		e.SoilDay, e.SoiledBy = day, 0
	}
	if e.SoiledBy&by != 0 {
		return
	}
	e.SoiledBy |= by
	e.Soil = min(soilMost, e.Soil+much)
}

func (b *Town) clothesDirty(e SpatialEntity) bool {
	return e.Soil > 0 && e.Soil >= b.number(soilShows)
}

func (b *Town) clothesFresh(e SpatialEntity) bool { return e.FreshUntil > b.now }

// clothesCharm is what somebody's clothes do for them now (charmNow).
func (b *Town) clothesCharm(e SpatialEntity) int {
	switch {
	case b.clothesFresh(e):
		return freshCharm
	case b.clothesDirty(e):
		return -freshCharm
	}
	return 0
}

func (b *Town) laundry() *Business {
	i := slices.IndexFunc(b.Businesses, func(z Business) bool { return z.Kind == laundryKind })
	if i < 0 {
		return nil
	}
	return &b.Businesses[i]
}

// laundryHere is the laundry somebody is in, while it's open and staffed.
func (b *Town) laundryHere(id string) *Business {
	bz := b.businessAt(b.Entities[id].Placement.Cell)
	if bz == nil || bz.Kind != laundryKind || !b.shopOpen(bz, b.now) || !b.staffedNow(bz) {
		return nil
	}
	return bz
}

func (b *Town) launderPrice(how string) int64 {
	if !b.hasMoney() {
		return 0
	}
	if how == launderLeft {
		return b.coins(launderOwn + launderDone)
	}
	return b.coins(launderOwn)
}

// launderOptions are the ways somebody could have their clothes washed now.
func (b *Town) launderOptions(id string) []ActionArgs {
	e := b.Entities[id]
	if e.Soil == 0 || e.Washing != nil || b.isChild(id) || !e.aware() {
		return nil
	}
	if b.atOwnHome(id) != nil {
		return []ActionArgs{{}}
	}
	if b.laundryHere(id) == nil {
		return nil
	}
	var ways []ActionArgs
	for _, how := range []string{"", launderLeft} {
		if e.Money >= b.launderPrice(how) {
			ways = append(ways, ActionArgs{Body: how})
		}
	}
	return ways
}

// canCollect reports whether somebody's washing is ready where they are.
func (b *Town) canCollect(id string) bool {
	e := b.Entities[id]
	return e.Washing != nil && b.now >= e.Washing.Ready && e.Placement.Cell.FloorID == e.Washing.Floor && (b.atOwnHome(id) != nil || b.laundryHere(id) != nil)
}

func (b *Town) planLaunder(id string, e SpatialEntity, how string) (spatialEffect, *actionFailure) {
	home, bz := b.atOwnHome(id), b.laundryHere(id)
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, b.actionFail("action_unavailable", line, fallback)
	}
	switch {
	case how != "" && how != launderLeft || b.isChild(id) || home == nil && bz == nil || home != nil && how != "":
		return no("fail-laundry-where", "You can wash your clothes at home, or at the laundry while it's open.")
	case e.Washing != nil:
		return no("fail-laundry-already", "Your washing's on already.")
	case e.Soil == 0:
		return no("fail-laundry-clean", "Your clothes are clean.")
	}
	wash := ClothesWash{Floor: e.Placement.Cell.FloorID}
	payload := EventPayload{Body: how}
	line, fallback, price := "laundry-home", "You wash your clothes in the sink, and hang them up. They'll be dry by {time}.", int64(0)
	switch {
	case home != nil:
		wash.Ready = b.now + b.minutesOf(id, dryAtHome)
		if slices.Contains([]string{"rain", "snow", "fog"}, b.weatherAt(b.now)) {
			wash.Ready += b.minutesOf(id, dryInWet)
		}
	case how == launderLeft:
		wash.Ready, wash.Left = b.now+b.minutesOf(id, washLeft), true
		line, fallback = "laundry-left", "You hand your bundle over. It'll be ready by {time}, they say. That's {price}."
		if !b.hasMoney() {
			line, fallback = "laundry-left-free", "You hand your bundle over. It'll be ready by {time}, they say."
		}
	default:
		wash.Ready = b.now + b.minutesOf(id, washThere)
		line, fallback = "laundry-own", "You put your washing in, for {price}, and find a place on the bench. It'll be done by {time}."
		if !b.hasMoney() {
			line, fallback = "laundry-own-free", "You put your washing in, and find a place on the bench. It'll be done by {time}."
		}
	}
	if home == nil {
		price, payload.Shop = b.launderPrice(how), bz.FloorID
		if e.Money < price {
			return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-laundry-dear", "That's {price}, and you have only {money}.",
				map[string]string{"price": b.amount(price), "money": b.amount(e.Money)})}
		}
	}
	payload.Delta = price
	e.Washing, e.Soil = &wash, 0
	return spatialEffect{kind: launderKind, payload: payload, entityID: id, entity: e,
		message: b.fillPhrase(line, fallback, map[string]string{"time": b.aboutHour(wash.Ready), "price": b.amount(price)})}, nil
}

func (b *Town) planCollect(id string, e SpatialEntity) (spatialEffect, *actionFailure) {
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, b.actionFail("action_unavailable", line, fallback)
	}
	switch {
	case e.Washing == nil:
		return no("fail-laundry-none", "You've no washing to collect.")
	case e.Placement.Cell.FloorID != e.Washing.Floor || b.atOwnHome(id) == nil && b.laundryHere(id) == nil:
		return no("fail-laundry-not-here", "Your washing isn't here. It's where you left it, at home or at the laundry.")
	case b.now < e.Washing.Ready:
		return no("fail-laundry-not-ready", "It isn't done yet.")
	}
	e.Washing, e.Soil, e.FreshUntil = nil, 0, b.now+freshLasts
	return spatialEffect{kind: collectKind, entityID: id, entity: e, message: b.phrase("laundry-fresh", "You put on something clean, and stand a little straighter in it.")}, nil
}

// laundryPaid moves the money for a wash (notebook.go).
func (b *Town) laundryPaid(event Event, e *SpatialEntity) {
	price, bz := event.Payload.Delta, b.businessOn(event.Payload.Shop)
	if price == 0 || bz == nil || e.Money < price {
		return
	}
	e.Money -= price
	b.takeSale(bz, price) // taxes.go
	b.keepPokerPurse(event.ActorID, -price)
}

// aboutHour is a time of day as people say it (spoken_time.go).
func (b *Town) aboutHour(tick int64) string {
	return b.spokenClock(b.ClockMinute(tick))
}

// laundryLines is what somebody notices of their own clothes and washing.
func (b *Town) laundryLines(id string, tick int64) []string {
	e := b.Entities[id]
	var lines []string
	if bz := b.businessAt(e.Placement.Cell); bz != nil && bz.Kind == laundryKind && b.shopOpen(bz, tick) && b.hasMoney() {
		lines = append(lines, b.fillPhrase("laundry-open", "A card says {own} to do it yourself, and {left} to leave it.",
			map[string]string{"own": b.amount(b.launderPrice("")), "left": b.amount(b.launderPrice(launderLeft))}))
	}
	if e.Washing != nil && e.Washing.Floor == e.Placement.Cell.FloorID {
		if tick >= e.Washing.Ready {
			lines = append(lines, b.phrase("laundry-ready", "Your washing's ready."))
		} else {
			lines = append(lines, b.fillPhrase("laundry-wait", "Your washing will be done by {time}.", map[string]string{"time": b.aboutHour(e.Washing.Ready)}))
		}
	}
	return lines
}

// laundryTold is what's just changed: the washing's done, or the clothes
// have got to where it shows (coordinator.go).
func (b *Town) laundryTold(before *Town, id string) string {
	was, is := before.Entities[id], b.Entities[id]
	if w := is.Washing; w != nil && was.Washing != nil && before.now < w.Ready && b.now >= w.Ready && is.Placement.Cell.FloorID == w.Floor {
		return b.phrase("laundry-told", "Your washing's done.")
	}
	if b.clothesDirty(is) && !before.clothesDirty(was) {
		return b.phrase("laundry-dirty", "Your clothes have got past brushing off. They could do with a wash.")
	}
	return ""
}

// clothesLook is what anyone can see of somebody's clothes (examine.go).
func (b *Town) clothesLook(id string) string {
	e := b.Entities[id]
	vars := map[string]string{"Name": capitalize(b.theName(id)), "name": b.theName(id)}
	switch {
	case e.Kind != Actor || e.Dead || b.isChild(id):
	case b.clothesFresh(e):
		return b.fillPhrase("laundry-looks-fresh", "{Name} smells of clean washing.", vars)
	case b.clothesDirty(e):
		return b.fillPhrase("laundry-looks-dirty", "There's a week of mud and dinners down {name}'s front.", vars)
	}
	return ""
}

// goesToLaundry is whether a townsperson takes their washing out.
func (b *Town) goesToLaundry(id string) bool {
	return b.laundry() != nil && seededSample(b.Seed, "clothes/out/"+id, 0)%uint64(b.number(laundryGoers)) == 0
}

// mindsDirt is how dirty a townsperson's clothes get before they do something:
// sooner, the more careful they are.
func (b *Town) mindsDirt(id string, e SpatialEntity) bool {
	return e.Soil > 0 && e.Washing == nil && e.Soil >= b.numberOf(id, soilMinded)-modifier(e.Careful)
}

// laundryErrand is the laundry, as where somebody goes today: with washing to
// do, or to fetch.
func (b *Town) laundryErrand(id string, tick int64) string {
	bz, e := b.laundry(), b.Entities[id]
	if bz == nil || b.isChild(id) || b.employedAt(bz, id) || !b.shopOpen(bz, tick) || !b.shopOpen(bz, tick+leastLeft) || b.barred(id, bz, tick) {
		return ""
	}
	if e.Washing != nil && e.Washing.Floor == bz.FloorID && tick >= e.Washing.Ready ||
		b.goesToLaundry(id) && b.mindsDirt(id, e) && (!b.hasMoney() || e.Money-b.launderPrice(launderLeft) >= b.moneyKeptBack(id)) {
		return bz.FloorID
	}
	return ""
}

// laundryTurn is a townsperson there: collecting, or putting some in.
func (b *Town) laundryTurn(id, place string, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	bz, e := b.laundryHere(id), b.Entities[id]
	if bz == nil || bz.FloorID != place || id == b.playerID() {
		return spatialEffect{}, false
	}
	if b.canCollect(id) {
		effect := act(Proposal{Action: ActionCollect})
		return effect, effect.kind != ""
	}
	if !b.mindsDirt(id, e) || len(b.launderOptions(id)) == 0 {
		return spatialEffect{}, false
	}
	how := ""
	if seededSample(b.Seed, "clothes/leaves/"+id, 0)%uint64(b.number(laundryLeave)) == 0 && e.Money >= b.launderPrice(launderLeft) {
		how = launderLeft
	}
	effect := act(Proposal{Action: ActionLaunder, Args: ActionArgs{Body: how}})
	return effect, effect.kind != ""
}

// clothesRounds is everyone's clothes, each minute: the day's wear, the wet,
// and townsfolk doing their washing at home (changes.go).
func (b *Town) clothesRounds(tick int64) {
	saved := b.now
	b.now = tick
	defer func() { b.now = saved }()
	day, minute := townDay(tick), b.ClockMinute(tick)
	weather := b.weatherAt(tick)
	wet := weather == "rain" || weather == "snow"
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if e.Dead || b.isChild(id) || e.Asleep || !e.aware() {
			continue
		}
		changed := false
		if e.SoilDay != day || e.SoiledBy&soiledByWear == 0 {
			b.soiled(&e, soiledByWear, soilOfDay)
			changed = true
		}
		if wet && e.SoiledBy&soiledByRain == 0 && b.outdoors(e.Placement.Cell) && b.chance("clothes/wet/"+id, uint64(tick), 100, int64(b.number(soilSplash))) {
			b.soiled(&e, soiledByRain, soilOfDay)
			changed = true
		}
		if changed {
			b.Entities[id] = e
		}
		if id == b.playerID() || e.Washing == nil && e.Soil == 0 || b.atOwnHome(id) == nil || e.away(tick) {
			continue
		}
		var effect spatialEffect
		var no *actionFailure
		switch {
		case b.canCollect(id):
			effect, no = b.planCollect(id, e)
		case minute == int64(b.numberOf(fmt.Sprintf("%s/%d", id, day), washesAtHours)) && b.mindsDirt(id, e) &&
			(!b.goesToLaundry(id) || b.clothesDirty(e)): // Those who take it out do it at home when it can't wait.
			effect, no = b.planLaunder(id, e, "")
		default:
			continue
		}
		if no == nil {
			b.Entities[id] = effect.entity
		}
	}
}

// startingClothes is how dirty everybody's clothes are as a town begins: all
// different, and none so that it shows.
func (b *Town) startingClothes() {
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if b.isChild(id) || e.Dead {
			continue
		}
		e.Soil = int(seededSample(b.Seed, "clothes/start/"+id, 0) % uint64(b.number(soilMinded)))
		b.Entities[id] = e
	}
}

func (b *Town) validClothes(id string, e SpatialEntity) error {
	if e.Soil < 0 || e.Soil > soilMost || e.SoilDay < 0 || e.FreshUntil < 0 || e.Kind != Actor && (e.Soil != 0 || e.SoiledBy != 0 || e.SoilDay != 0 || e.FreshUntil != 0 || e.Washing != nil) ||
		e.Washing != nil && (e.Washing.Ready < 1 || e.Washing.Floor == "") {
		return fmt.Errorf("invalid clothes for %q", id)
	}
	return nil
}

// sheetsDay is the laundry, on the days the hospital's delivery is clean
// sheets and not its bandages and medicines.
func (b *Town) sheetsDay(bz *Business, day int64) (supplySource, bool) {
	s := b.laundry()
	if bz.Kind != "hospital" || bz.Service == nil || s == nil || s.Shut || len(s.Helpers) == 0 || b.Content != nil && b.Content.OwnSupplyLinks ||
		seededSample(b.Seed, "chain/sheets/"+bz.FloorID, uint64(day))%uint64(b.number(sheetsEvery)) != 0 {
		return supplySource{}, false
	}
	return supplySource{s.FloorID, s.Kind, s.Helpers}, true
}
