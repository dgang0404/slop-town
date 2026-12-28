// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Sex toys belong to a pack that switches on the theme. The pack adds a sex
// shop and what it sells. Whether a grown-up wants a toy, and uses one, follows
// their nature: curious and outgoing lean toward it, careful away, and the
// seed varies the rest. The same for the player and the townsfolk. A child is
// left out of the shop, the buying and the use. A toy in a private evening is
// used only when someone there wants toys and has one. Being in the shop is
// not consent to anything.

const ThemeSexToys = "sex-toys"

const sexShopKind = "sex-shop"

const toyWantLevel = 6 // Habit at or above this wants and uses toys.

func (b *Town) sexToys() bool {
	return b.allows(ThemeSexToys) && b.closeCompany() && b.ContentVersion >= 281
}

func (b *Town) grownForToys(id string) bool {
	e := b.Entities[id]
	return b.sexToys() && e.Kind == Actor && !e.Dead && !b.isChild(id)
}

func (b *Town) sexShop(bz *Business) bool {
	return bz != nil && bz.Kind == sexShopKind
}

// toyHabit is how readily someone wants and uses a toy, from 1 to 10.
// Nature shades it. Nobody is fixed at one end.
func (b *Town) toyHabit(id string) int {
	n := b.rangeFor("toy/habit/"+id, 1, 10)
	if kept := b.Entities[id].ToyHabit; kept > 0 {
		n = kept
	}
	e := b.Entities[id]
	if e.Curious >= 7 {
		n++
	}
	if e.Curious > 0 && e.Curious <= 3 {
		n--
	}
	if e.Outgoing >= outgoingLevel {
		n++
	}
	if e.Careful >= 8 {
		n--
	}
	return min(10, max(1, n))
}

func (b *Town) wantsToys(id string) bool {
	return b.grownForToys(id) && b.toyHabit(id) >= toyWantLevel
}

func (b *Town) usesToys(id string) bool {
	return b.wantsToys(id) && b.hasToy(id)
}

func (b *Town) toyWares() []catalog.Ware {
	var wares []catalog.Ware
	for _, w := range b.CatalogWares {
		if wareUse(w) == wareToy {
			wares = append(wares, w)
		}
	}
	return wares
}

func (b *Town) toyWare(name string) bool {
	return slices.ContainsFunc(b.toyWares(), func(w catalog.Ware) bool { return w.Name == name })
}

// hasToy reports whether this person has a toy on them or at home.
func (b *Town) hasToy(id string) bool {
	return b.toyName(id, "") != ""
}

// toyName is a toy these people have, or "".
func (b *Town) toyName(ids ...string) string {
	for _, id := range ids {
		if id == "" {
			continue
		}
		home := ""
		if h := b.homeOf(id); h != nil {
			home = h.FloorID
		}
		for _, eid := range slices.Sorted(maps.Keys(b.Entities)) {
			e := b.Entities[eid]
			if e.Gone || e.Kind != Item || !b.toyWare(e.wareName()) && !b.toyWare(e.Name) {
				continue
			}
			if e.Placement.HolderID == id {
				return e.Name
			}
			if home != "" && e.Placement.HolderID == "" && e.Placement.Cell.FloorID == home {
				return e.Name
			}
		}
	}
	return ""
}

// toyShopWanted is the sex shop, when this grown-up wants a toy and hasn't
// one, and the shop is open at the outing's start.
func (b *Town) toyShopWanted(id string, start int64) string {
	if !b.wantsToys(id) || b.hasToy(id) {
		return ""
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if !b.sexShop(bz) || bz.Shut || b.notShop(bz) {
			continue
		}
		k := b.kindOf(bz)
		if start >= int64(k.Opens*60) && start+leastLeft < int64(k.Closes*60) {
			return bz.FloorID
		}
	}
	return ""
}

// closeToyTold is a toy used in a private evening told in full, when someone
// there uses toys. Nothing at the door, while settling, or when the ask was
// a mouth: the toy follows the step, and does not take the evening over.
func (b *Town) closeToyTold(speaker, listener string, step int, asked, told string) string {
	if step < 2 || step > 6 || b.Content == nil {
		return ""
	}
	low := strings.ToLower(asked + " " + told)
	if strings.Contains(low, "mouth") || strings.Contains(low, "tongue") || strings.Contains(low, "lick") || strings.Contains(low, "taste") || strings.Contains(low, "face") {
		return ""
	}
	if !b.usesToys(speaker) && !b.usesToys(listener) {
		return ""
	}
	if s := b.closeOf(speaker, listener); s != nil && step == 5 && len(s.Held) > 0 {
		return "" // A hold is not a coming, and the toy line at coming says someone comes.
	}
	id := fmt.Sprintf("toy-told-%d", step)
	line := b.Content.Lines[id]
	if line == "" {
		return ""
	}
	return b.closeWords(speaker, listener, b.closeLine(id, line))
}

// toyRounds lets a grown-up who uses toys use one alone at home of an
// evening, once a day, off screen for the townsfolk.
func (b *Town) toyRounds(tick int64) {
	if !b.sexToys() {
		return
	}
	minute := b.ClockMinute(tick)
	if minute < 20*60 || minute >= 23*60 {
		return
	}
	day := townDay(tick)
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		if !b.usesToys(id) || b.inAnyClose(id) {
			continue
		}
		e := b.Entities[id]
		if !e.aware() || e.Asleep || b.homeAt(e.Placement.Cell) != b.homeOf(id) {
			continue
		}
		if !b.aloneAtHome(id) {
			continue
		}
		if b.ToyUsedDay[id] == day+1 {
			continue
		}
		if seededSample(b.Seed, "toy/alone/"+id, uint64(day))%uint64(b.rangeFor("toy/alone-in/"+id, 2, 5)) != 0 {
			continue
		}
		if minute < 20*60+int64(seededSample(b.Seed, "toy/when/"+id, uint64(day))%150) {
			continue
		}
		if b.ToyUsedDay == nil {
			b.ToyUsedDay = map[string]int64{}
		}
		b.ToyUsedDay[id] = day + 1
		b.note(id, "toy_used", EventPayload{Body: b.toyName(id)})
	}
}

func (b *Town) aloneAtHome(id string) bool {
	home := b.homeOf(id)
	if home == nil {
		return false
	}
	for other, e := range b.Entities {
		if other == id || e.Kind != Actor || e.Dead || e.Gone {
			continue
		}
		if e.Placement.HolderID == "" && e.Placement.Cell.FloorID == home.FloorID {
			return false
		}
	}
	return true
}

// stageToys gives a staged grown-up a toy when the scene set them to want one.
func (b *Town) stageToys(id string, n Nature) {
	if n.Toys < toyWantLevel || !b.grownForToys(id) || b.hasToy(id) {
		return
	}
	wares := b.toyWares()
	if len(wares) == 0 {
		return
	}
	name := wares[seededSample(b.Seed, "toy/stage/"+id, 0)%uint64(len(wares))].Name
	item := id + "/staged-toy"
	b.Entities[item] = SpatialEntity{Name: name, Kind: Item, Portable: true, Placement: Placement{HolderID: id}}
}

// giveToy puts a named toy in someone's hands, for tests.
func (b *Town) giveToy(id, name string) {
	item := fmt.Sprintf("%s/toy-%s", id, name)
	b.Entities[item] = SpatialEntity{Name: name, Kind: Item, Portable: true, Placement: Placement{HolderID: id}}
}
