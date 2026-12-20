// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

func (b *Town) petTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if len(b.Pets) == 0 || b.sportDuty(id, tick) || b.residentBusy(id, tick) || b.gameOf(id) != "" || e.needsToilet(tick) || b.grieving(id) || b.exhausted(e) {
		return spatialEffect{}, false
	}
	at := e.Placement.Cell
	for _, p := range b.Pets {
		if p.Lost > 0 && p.Owner == id && p.Reported && p.Finder == "" && b.inPlace(at, b.StreetID) && !inReach(at, p.At) {
			arrived := func(c CellPosition) bool { return inReach(c, p.At) }
			if next, dir, ok := b.routeStep(at, arrived); ok {
				return b.walkPetStep(id, e, next, dir, arrived(next))
			}
		}
		if p.Finder == id {
			h := b.homeOf(p.Owner)
			if h != nil && !inReach(at, h.Outside) && b.inPlace(at, b.StreetID) {
				arrived := func(c CellPosition) bool { return inReach(c, h.Outside) }
				if next, dir, ok := b.routeStep(at, arrived); ok {
					return b.walkPetStep(id, e, next, dir, arrived(next))
				}
			}
		}
		if p.Owner == id && p.Walking > 0 && tick-p.Walking >= b.minutesOf(p.Name, seededNumber{"pet walk", 12, 35}) && !b.atHome(at) {
			if effect, fail := b.goHome(id, e); fail == nil {
				return effect, true
			}
		}
		if p.Owner == id && p.Walking > 0 && tick-p.Walking < b.minutesOf(p.Name, seededNumber{"pet walk", 12, 35}) && !b.onField(id) {
			if effect, fail := b.planField(id, e); fail == nil {
				return effect, true
			}
		}
	}
	if seededSample(b.Seed, "pet/free/"+id, uint64(tick))%uint64(b.numberOf(id, seededNumber{"pet spare minute", 18, 48})) != 0 {
		return spatialEffect{}, false
	}
	for _, c := range b.petOptions(id) {
		p := c.pet
		if tick-p.Last < b.minutesOf(p.Name, seededNumber{"pet attention", 12, 30}) || c.move == "watch" {
			continue
		}
		switch c.move {
		case "feed", "care by roll":
			if (e.Careful > traitMiddle) != (c.move == "feed") {
				continue
			}
		case "walk":
			if townDay(p.Walked) == townDay(tick) && p.Walked > 0 || !b.footballTime(id, tick) {
				continue
			}
		case "settle":
			if tick-p.Walking < b.minutesOf(p.Name, seededNumber{"pet walk", 12, 35}) {
				continue
			}
		case "approach":
			if b.petHungry(p, tick) || p.Rested == 0 || !b.check("pet/approach/"+id, uint64(tick), b.rangeFor("pet/approach/"+id, 17, 21), modifier(e.Warm)) {
				continue
			}
		case "adopt", "adopt through shop", "befriend":
			if !b.wantsPet(id, townDay(tick)) || b.hasPet(id) {
				continue
			}
		case "seek home for":
			if !b.check("pet/list/"+p.Name, uint64(townDay(tick)), b.rangeFor("pet/list/"+id, 9, 13), modifier(e.Outgoing)) {
				continue
			}
		case "decline":
			continue
		case "report", "take in", "lead home":
			pick := []string{"report", "take in", "lead home"}[seededSample(b.Seed, "pet/finder/"+id+"/"+p.Name, uint64(townDay(tick)))%3]
			if c.move != pick || c.move == "take in" && !b.wantsPet(id, townDay(tick)) {
				continue
			}
		case "talk about", "offer":
			if !b.check("pet/talk/"+id, uint64(tick), b.rangeFor("pet/talk/"+id, 11, 16), modifier(e.Outgoing)) {
				continue
			}
		}
		return act(Proposal{Action: ActionPet, Args: ActionArgs{Body: c.command()}}), true
	}
	return spatialEffect{}, false
}
func (b *Town) walkPetStep(id string, e SpatialEntity, next CellPosition, dir Direction, done bool) (spatialEffect, bool) {
	effect, fail := b.walkTowards(id, e, next, dir, "", "", done)
	return effect, fail == nil
}
func (b *Town) hasPet(id string) bool {
	return slices.ContainsFunc(b.Pets, func(p Pet) bool { return p.Owner == id })
}
func (b *Town) petWitness(id string, event Event) string {
	p := event.Payload.Pet
	if p == nil || event.Kind != "pet_cared" || event.ActorID == id || !b.Entities[id].aware() {
		return ""
	}
	sight, err := b.sightOf(event.Scope, id)
	if event.Payload.Body == "pet-word" && event.Payload.Target == id && b.knowsForTalk(id, event.ActorID) {
		return b.petLine("pet-report-heard", *p, id)
	}
	if err != nil || !sight.hasTarget(event.ActorID) {
		return ""
	}
	key := "pet-seen-care"
	switch event.Payload.Body {
	case "pet-fed":
		key = "pet-seen-feed"
	case "pet-walk":
		key = "pet-seen-walk"
	case "pet-adopt":
		key = "pet-seen-adopt"
	case "pet-reunite":
		key = "pet-seen-return"
	case "pet-litter", "pet-talk", "pet-row", "pet-no", "pet-yes", "pet-quiet":
		if event.Payload.Target != id {
			return ""
		}
		key = event.Payload.Body
	}
	return b.petLine(key, *p, id)
}
