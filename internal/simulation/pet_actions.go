// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

type petChoice struct {
	move  string
	pet   Pet
	other string
}

func (c petChoice) command() string { return c.move + " " + strings.ToLower(c.pet.Name) }

func (b *Town) petSupply(id string) string {
	item := ""
	for ref, e := range b.Entities {
		if !e.Gone && e.Kind == Item && e.Placement.HolderID == id && e.Name == petFood && (item == "" || ref < item) {
			item = ref
		}
	}
	return item
}

func (b *Town) petCompany(id string) string {
	at := b.Entities[id].Placement.Cell
	for _, other := range b.sortedActors() {
		e := b.Entities[other]
		if other != id && e.aware() && inReach(at, e.Placement.Cell) && b.knowsForTalk(id, other) && !b.onShift(other) && !b.residentBusy(other, b.now) && b.gameOf(other) == "" {
			return other
		}
	}
	return ""
}

func (b *Town) petOptions(id string) []petChoice {
	if len(b.PetKinds) == 0 || b.homeOf(id) == nil {
		return nil
	}
	at := b.Entities[id].Placement.Cell
	home := b.homeOf(id) == b.homeAt(at)
	var out []petChoice
	for _, p := range b.Pets {
		if !b.nearPet(id, p) {
			continue
		}
		add := func(move string) { out = append(out, petChoice{move, p, ""}) }
		add("watch")
		if p.Finder != "" {
			if p.Finder == id && b.homeOf(p.Owner) != nil && inReach(at, b.homeOf(p.Owner).Outside) {
				add("bring home")
			} else if p.Finder == id && b.inPlace(at, b.StreetID) {
				add("follow tag")
			}
			continue
		}
		if p.Lost > 0 {
			if id == p.Owner {
				add("call back")
			} else {
				if !p.Reported && b.homeOf(p.Owner) != nil {
					add("report")
				}
				if !p.refused(id) {
					add("lead home")
					add("take in")
				}
			}
			continue
		}
		if p.Stray {
			if !p.refused(id) {
				add("befriend")
			}
			continue
		}
		if p.Young && p.Listed && p.Owner != id && !p.refused(id) && b.Entities[p.Owner].aware() && inReach(at, b.Entities[p.Owner].Placement.Cell) {
			add("adopt")
			add("decline")
		}
		if p.Owner != id && (!home || b.homeOf(p.Owner) != b.homeOf(id)) {
			continue
		}
		if !p.refused(id) {
			add("approach")
		}
		if p.Young && id == p.Owner && !p.Listed {
			add("seek home for")
		}
		if b.petHungry(p, b.now) && (p.Portions > 0 || b.petSupply(id) != "") {
			add("feed")
			add("care by roll")
		}
		if home && p.Rested == 0 {
			add("make bed")
		}
		if id == p.Owner {
			if p.Walking == 0 && home && b.PetKinds[p.Kind].Mode == "walk" {
				add("walk")
			}
			if p.Walking > 0 && home {
				add("settle")
			}
			if other := b.petCompany(id); other != "" && !p.refused(other) {
				move := "talk about"
				if p.Young && p.Listed {
					move = "offer"
				}
				out = append(out, petChoice{move, p, other})
			}
		}
	}
	// A staffed counter selling supplies can arrange a home for an animal.
	if shop := b.businessAt(at); shop != nil && !b.notShop(shop) && b.shopOpen(shop, b.now) && !b.barred(id, shop, b.now) && b.staffedNow(shop) {
		for _, p := range b.Pets {
			if p.Young && p.Listed && !p.refused(id) && p.Owner != id && p.Lost == 0 && b.Entities[p.Owner].aware() {
				out = append(out, petChoice{"adopt through shop", p, p.Owner})
				break
			}
		}
	}
	return out
}

func (b *Town) petLine(key string, p Pet, id string) string {
	k := b.PetKinds[p.Kind]
	return b.lineAt(key, "", map[string]string{"name": p.Name, "kind": k.Name, "bed": p.Bed, "does": k.Idle, "away": k.Away, "close": k.Close, "mischief": k.Mischief}, wordMoment{person: id, key: p.Name, tick: b.now})
}

func (b *Town) petAction(id, command string) (spatialEffect, *actionFailure) {
	for _, c := range b.petOptions(id) {
		// With no name given, the first animal it can be done with.
		if typed := strings.ToLower(command); c.command() != typed && c.move != typed {
			continue
		}
		p := c.pet
		e := b.Entities[id]
		roll := func(tag string, bonus int) bool {
			return b.check("pet/"+tag+"/"+id+"/"+p.Name, uint64(b.now), b.numberOf(p.Name, seededNumber{"pet " + tag, 8, 15}), bonus, b.BodyModifier(id, b.now))
		}
		key := "pet-look"
		item := ""
		other := c.other
		switch c.move {
		case "watch":
			switch {
			case p.Stray:
				key = "pet-stray"
			case p.Lost > 0:
				key = "pet-lost"
			case b.now-p.Fed > minutesPerDay:
				key = "pet-thin"
			case b.petHungry(p, b.now):
				key = "pet-hungry"
			case b.timeOfDay(b.now) == "night":
				key = "pet-sleep"
			case p.AfraidOf == id:
				key = "pet-wary"
			case p.Feeder == id && p.Bond > traitMiddle:
				key = "pet-kind"
			case p.Young && p.Listed && id != p.Owner:
				key = "pet-litter"
			}
		case "feed", "care by roll":
			if c.move == "care by roll" && !roll("feed", modifier(e.Coordination)) {
				key = "pet-miss"
				p.AfraidOf = id
				break
			}
			p.Fed, p.Feeder, p.AfraidOf = b.now, id, ""
			if p.Portions == 0 {
				item = b.petSupply(id)
				p.Portions = b.numberOf(item, seededNumber{"pet portions", 3, 6})
			}
			p.Portions--
			key = "pet-fed"
		case "make bed":
			p.Rested = max(1, b.now)
			key = "pet-bed"
		case "walk":
			p.Walking = max(1, b.now)
			key = "pet-walk"
		case "settle":
			p.Walked, p.Walking = max(1, b.now), 0
			key = "pet-back"
		case "call back", "bring home":
			if c.move == "call back" {
				p.Walking = max(1, b.now)
			}
			p.Lost, p.Finder, p.At = 0, "", CellPosition{}
			key = "pet-reunite"
		case "seek home for":
			p.Listed = true
			key = "pet-list"
		case "follow tag":
			h := b.homeOf(p.Owner)
			if h == nil {
				break
			}
			arrived := func(where CellPosition) bool { return inReach(where, h.Outside) }
			if next, dir, ok := b.routeStep(e.Placement.Cell, arrived); ok {
				line := b.petLine("pet-guide", p, id)
				return b.walkTowards(id, e, next, dir, line, line, arrived(next))
			}
			return spatialEffect{}, b.actionUnavailable("pet-failed", petFail)
		case "report":
			p.Reported = true
			other = p.Owner
			key = "pet-word"
		case "lead home", "take in", "befriend", "approach":
			trust := modifier(p.Bold) + modifier(e.Warm)
			if p.Feeder == id {
				trust += modifier(p.Bond)
			}
			if p.AfraidOf == id {
				trust -= b.numberOf(p.Name, seededNumber{"pet fear", 2, 5})
			}
			if !roll("trust", trust) {
				key = "pet-wary"
				p.AfraidOf = id
				p.refuse(id)
				break
			}
			key = "pet-kind"
			if c.move == "lead home" {
				p.Finder = id
				key = "pet-return"
			}
			if c.move == "take in" || c.move == "befriend" {
				p.Owner, p.Lost, p.Stray, p.At = id, 0, false, CellPosition{}
				p.Walking = max(1, b.now)
				key = "pet-adopt"
			}
		case "adopt", "adopt through shop":
			p.Walking = max(1, b.now)
			p.Listed = false
			p.Owner, p.Young = id, false
			key = "pet-adopt"
		case "decline":
			p.refuse(id)
			key = "pet-no"
		case "offer":
			if other == b.playerID() {
				key = "pet-litter"
				break
			}
			if !b.wantsPet(other, townDay(b.now)) {
				p.refuse(other)
				key = "pet-no"
				break
			}
			p.Owner, p.Young, p.Listed, p.Walking = other, false, false, max(1, b.now)
			key = "pet-yes"
		case "talk about":
			switch {
			case b.check("pet/mischief/"+p.Name, uint64(b.now), b.numberOf(p.Name, seededNumber{"pet mischief", 16, 21}), modifier(p.Energy), -modifier(b.Entities[other].Careful)):
				key = "pet-row"
			case !roll("company", modifier(b.Entities[other].Outgoing)):
				p.refuse(other)
				key = "pet-quiet"
			default:
				key = "pet-talk"
			}
		}
		if c.move != "watch" {
			p.Last = b.now
		}
		switch key {
		case "pet-fed", "pet-kind", "pet-miss", "pet-bed":
			if c.move != "watch" {
				e.HandsDirty = b.now + 1               // washing.go
				b.soiled(&e, soiledByEarth, soilOfDay) // laundry.go
			}
		}
		line := b.petLine(key, p, id)
		if c.move != "watch" && b.petAllergy(id) {
			line += " " + b.petLine("pet-allergy", p, id)
			b.irritate(&e, id, 1)
		} else if key == "pet-kind" || key == "pet-fed" {
			feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, b.pleasedStepFor(id), FeltPleased, FeltMorePleased, FeltEased)
		}
		effect := spatialEffect{entityID: id, entity: e, kind: "pet_cared", message: line, payload: EventPayload{Pet: &p, Body: key, ItemID: item, Target: other}}
		if c.move == "watch" {
			effect.kind = "pet_watched"
		}
		return effect, nil
	}
	return spatialEffect{}, b.actionUnavailable("pet-failed", petFail)
}
func (b *Town) applyPet(event Event) {
	x := event.Payload
	if x.Pet == nil {
		return
	}
	for i, p := range b.Pets {
		if p.Name == x.Pet.Name {
			b.Pets = slices.Clone(b.Pets)
			b.Pets[i] = *x.Pet
			break
		}
	}
	if x.ItemID != "" {
		b.makeGone(x.ItemID)
	}
	if x.Target != "" {
		switch x.Body {
		case "pet-row":
			e := b.Entities[x.Target]
			b.irritate(&e, x.Target, 1)
			b.Entities[x.Target] = e
		case "pet-talk", "pet-yes":
			b.chatWarmth(event)
		}
	}
}
