// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

const ActionPet ActionKind = "pet"
const petFood = "pet food pouch"
const petFail = "That pet needs something else just now."

type PetKind struct{ Mode, Name, Idle, Close, Away, Mischief string }
type Pet struct {
	Portions                                 int
	Name, Kind, Owner, Bed, Feeder, AfraidOf string
	Fed, Rested, Walked, Walking, Last, Lost int64
	Bold, Appetite, Energy, Bond             int
	At                                       CellPosition
	Stray, Young, Offered, Listed, Reported  bool
	Finder, Refused                          string
}

func (b *Town) petPick(key, line, separator string) string {
	choices := strings.Split(b.phraseBody(line, ""), separator)
	return choices[seededSample(b.Seed, "pets/"+key, 0)%uint64(len(choices))]
}

func (b *Town) newPet(key, kind, owner string) Pet {
	stat := func(name string) int { return b.numberOf(key, seededNumber{"pet " + name, 1, maxStat}) }
	p := Pet{Kind: kind, Name: b.petPick(key, "pet-names", " "), Owner: owner, Bed: b.petPick(key, "pet-beds", "|"), Bold: stat("bold"), Appetite: stat("appetite"), Energy: stat("energy"), Bond: stat("bond"), Fed: b.now, Last: b.now}
	used := func(name string) bool {
		return slices.ContainsFunc(b.Pets, func(other Pet) bool { return strings.EqualFold(name, other.Name) })
	}
	for used(p.Name) {
		p.Name += "-" + b.petPick(key+p.Name, "pet-names", " ")
	}
	return p
}

func (b *Town) seedPets() error {
	if len(b.Bugs) == 0 || b.phraseBody("pet-kinds", "") == "" {
		return nil
	}
	b.PetKinds = map[string]PetKind{}
	ids := strings.Fields(b.phraseBody("pet-kinds", ""))
	if b.Content != nil {
		for _, k := range slices.Sorted(maps.Keys(b.Content.Lines)) {
			if strings.HasPrefix(k, "pet-kind-") {
				ids = append(ids, strings.TrimPrefix(k, "pet-kind-"))
			}
		}
	}
	var available, roam []string
	for _, id := range ids {
		parts := strings.Split(b.phraseBody("pet-kind-"+id, ""), "|")
		if len(parts) != 7 || !slices.Contains([]string{"walk", "roam", "inside"}, parts[1]) {
			return fmt.Errorf("invalid pet kind %q", id)
		}
		if parts[0] != "all" && !slices.Contains(strings.Fields(parts[0]), b.Era) {
			continue
		}
		b.PetKinds[id] = PetKind{parts[1], parts[2], parts[3], parts[4], parts[5], parts[6]}
		available = append(available, id)
		if parts[1] != "inside" {
			roam = append(roam, id)
		}
	}
	if len(available) == 0 {
		return nil
	}
	for _, id := range b.sortedActors() {
		if b.homeOf(id) == nil || !b.wantsPet(id, 0) {
			continue
		}
		kind := available[seededSample(b.Seed, "pet/start/"+id, 0)%uint64(len(available))]
		p := b.newPet(id, kind, id)
		p.Portions = b.numberOf(id, seededNumber{"pet pantry", 1, 3})
		b.Pets = append(b.Pets, p)
	}
	if at, ok := b.sportsField(); ok && len(roam) > 0 {
		p := b.newPet("stray", roam[seededSample(b.Seed, "pet/stray", 0)%uint64(len(roam))], "")
		p.Stray, p.At = true, at
		b.Pets = append(b.Pets, p)
	}
	return nil
}

func (b *Town) petAllergy(id string) bool {
	return b.numberOf(id, seededNumber{"animal allergy", 1, maxStat}) == maxStat
}
func (b *Town) wantsPet(id string, day int64) bool {
	e := b.Entities[id]
	return !b.petAllergy(id) && b.check("pet/interest/"+id, uint64(day), b.numberOf(id, seededNumber{"pet interest", 14, 19}), modifier(e.Warm), modifier(e.Curious), -modifier(e.Nerves))
}

func (b *Town) petAt(p Pet) CellPosition {
	if p.Finder != "" {
		return b.Entities[p.Finder].Placement.Cell
	}
	if p.Lost > 0 || p.Stray {
		return p.At
	}
	if p.Walking > 0 {
		return b.Entities[p.Owner].Placement.Cell
	}
	if h := b.homeOf(p.Owner); h != nil {
		return h.Entry
	}
	return p.At
}
func (b *Town) nearPet(id string, p Pet) bool {
	a, c := b.Entities[id].Placement.Cell, b.petAt(p)
	return a == c || inReach(a, c) || b.homeAt(c) != nil && b.homeAt(a) == b.homeAt(c)
}

func (b *Town) petHungry(p Pet, tick int64) bool {
	return tick-p.Fed >= b.minutesOf(p.Name, seededNumber{"pet meals", 8 * 60, 16 * 60})-int64(p.Appetite)*b.minutesOf(p.Name, seededNumber{"pet appetite", 5, 15})
}

func (b *Town) petRounds(tick int64) {
	if len(b.Pets) == 0 {
		return
	}
	b.rehomePets()
	day := townDay(tick)
	// A single daily check per animal. A lost pet stays in the world.
	for i, p := range b.Pets {
		// A no is for today. Some other day the animal, or the person who
		// turned it down, may think again.
		if p.Refused != "" && b.ClockMinute(tick) == b.minutesOf(p.Name, seededNumber{"pet thinks again", 6 * 60, 9 * 60}) &&
			b.check("pet/again/"+p.Name, uint64(day), b.numberOf(p.Name, seededNumber{"pet forgives", 7, 14}), modifier(p.Bold), modifier(p.Bond)) {
			p.Refused = ""
			b.Pets = slices.Clone(b.Pets)
			b.Pets[i] = p
		}
		if p.Stray || p.Lost != 0 || p.Young || p.Walking > 0 || b.homeOf(p.Owner) == nil {
			continue
		}
		if b.ClockMinute(tick) != b.minutesOf(p.Name, seededNumber{"pet routine", 8 * 60, 19 * 60}) {
			continue
		}
		kind := b.PetKinds[p.Kind]
		if kind.Mode == "inside" {
			continue
		}
		if tick-p.Fed > minutesPerDay && b.check("pet/wander/"+p.Name, uint64(day), b.numberOf(p.Name, seededNumber{"pet wander", 11, 17}), modifier(p.Bold), -modifier(p.Bond)) {
			p.Reported = false
			p.Lost, p.At = tick, b.homeOf(p.Owner).Outside
			if field, ok := b.sportsField(); ok && p.Energy > traitMiddle {
				p.At = field
			}
			b.Pets = slices.Clone(b.Pets)
			b.Pets[i] = p
		} else if day > 1 && !p.Offered && b.check("pet/litter/"+p.Name, uint64(day), b.numberOf(p.Name, seededNumber{"pet litter", 18, 21}), modifier(p.Energy)) {
			p.Offered = true
			b.Pets = slices.Clone(b.Pets)
			b.Pets[i] = p
			young := b.newPet(p.Name+"/young", p.Kind, p.Owner)
			young.Young, young.Offered, young.Fed, young.Last = true, true, tick, tick
			b.Pets = append(b.Pets, young)
		}
	}
}

// rehomePets finds somebody for the pets of a person who has died, once it's
// known: someone who lived with them, or else whoever befriends a stray.
func (b *Town) rehomePets() {
	if b.Mystery == nil || !b.Mystery.Found {
		return
	}
	for i, p := range b.Pets {
		if p.Owner == "" || !b.Entities[p.Owner].Dead {
			continue
		}
		home, heir := b.homeOf(p.Owner), ""
		if home != nil {
			for _, id := range home.household() {
				if !b.Entities[id].Dead {
					heir = id
					break
				}
			}
		}
		p.Owner, p.Walking, p.Finder = heir, 0, ""
		if heir == "" {
			p.Stray, p.Young, p.Listed, p.Reported, p.Refused = true, false, false, false, ""
			if p.Lost == 0 && home != nil {
				p.At = home.Outside
			}
			p.Lost = 0
		}
		b.Pets = slices.Clone(b.Pets)
		b.Pets[i] = p
	}
}

func (b *Town) validPets() error {
	seen := map[string]bool{}
	for _, p := range b.Pets {
		k, ok := b.PetKinds[p.Kind]
		if p.Portions < 0 || !ok || k.Name == "" || p.Name == "" || seen[p.Name] || p.Stray != (p.Owner == "") || !p.Stray && b.Entities[p.Owner].Kind != Actor || p.Finder != "" && b.Entities[p.Finder].Kind != Actor || p.Fed < 0 || p.Lost < 0 || p.Walking < 0 || p.Finder != "" && p.Lost == 0 {
			return fmt.Errorf("invalid pet %q", p.Name)
		}
		for _, v := range []int{p.Bold, p.Energy, p.Appetite, p.Bond} {
			if v < 1 || v > maxStat {
				return fmt.Errorf("invalid pet nature")
			}
		}
		seen[p.Name] = true
	}
	return nil
}

var petIDs = []string{"pet-list", "pet-guide", "pet-report-heard", "pet-kinds", "pet-kind-dog", "pet-kind-cat", "pet-kind-rabbit", "pet-kind-canary", "pet-kind-tortoise", "pet-kind-fish", "pet-kind-glider", "pet-names", "pet-beds", "pet-look", "pet-hungry", "pet-thin", "pet-sleep", "pet-fed", "pet-bed", "pet-walk", "pet-back", "pet-wary", "pet-kind", "pet-allergy", "pet-miss", "pet-adopt", "pet-stray", "pet-lost", "pet-return", "pet-reunite", "pet-word", "pet-litter", "pet-no", "pet-yes", "pet-talk", "pet-quiet", "pet-row", "pet-failed", "pet-seen-feed", "pet-seen-walk", "pet-seen-care", "pet-seen-adopt", "pet-seen-return"}

func (p Pet) refused(id string) bool { return slices.Contains(strings.Fields(p.Refused), id) }
func (p *Pet) refuse(id string) {
	if !p.refused(id) {
		p.Refused = strings.TrimSpace(p.Refused + " " + id)
	}
}

func (b *Town) petErrand(id string, tick int64) string {
	if !b.hasPet(id) || b.petSupply(id) != "" || !b.check("pet/supplies/"+id, uint64(townDay(tick)), b.numberOf(id, seededNumber{"pet errand", 6, 13}), modifier(b.Entities[id].Careful), b.BodyModifier(id, tick)) {
		return ""
	}
	var shops []string
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.notShop(bz) || !b.shopOpen(bz, tick) || b.employedAt(bz, id) || b.barred(id, bz, tick) {
			continue
		}
		if len(b.stockOf(bz)[petFood]) > 0 && b.Entities[id].Money-b.priceFor(id, bz, petFood, townDay(tick)) >= b.minutesOf(id, shopperKeeps) {
			shops = append(shops, bz.FloorID)
		}
	}
	if len(shops) == 0 {
		return ""
	}
	return shops[seededSample(b.Seed, "pets/shop/"+id, uint64(townDay(tick)))%uint64(len(shops))]
}
