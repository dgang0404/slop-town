// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

var brewIDs = []string{"herb-brew", "herb-spill", "herb-lesson", "herb-refuse", "herb-taught"}

func (b *Town) brewSkill(id string) int {
	skill := b.Entities[id].Brewing
	for i := range b.Businesses {
		z := &b.Businesses[i]
		if b.plantTrade(z) == "herb-shop" && z.Worker == id {
			skill = max(skill, b.rangeFor("herbalist/"+id, 3, 6))
		}
	}
	return skill
}

func (b *Town) brewMaterials(id, key string, shop bool) ([]string, string) {
	e := b.Entities[id]
	if !b.equipmentInReach("bench", e.Placement.Cell) {
		return nil, ""
	}
	_, crops := b.recipe(key)
	var items []string
	floor := ""
	if shop {
		z := b.businessAt(e.Placement.Cell)
		if b.plantTrade(z) != "herb-shop" || !b.plantDuty(z, id, b.now) {
			return nil, ""
		}
		floor = z.FloorID
	}
	for _, crop := range crops {
		name, _ := b.cropData(crop, b.now)
		selected := ""
		for ref, item := range b.Entities {
			if item.Name != name || item.Gone || item.Kind != Item || slices.Contains(items, ref) {
				continue
			}
			if (shop && item.ForSale == floor || !shop && item.Placement.HolderID == id) && (selected == "" || ref < selected) {
				selected = ref
			}
		}
		if selected == "" {
			return nil, ""
		}
		items = append(items, selected)
	}
	return items, floor
}

func (b *Town) brewCommands(id string) []string {
	var out []string
	if b.Phrases["herb-brew"] == "" {
		return nil
	}
	if teacher := b.plantSeller(id, "herb-shop"); teacher != "" && b.Entities[id].HerbLesson != townDay(b.now) {
		out = append(out, "learn")
	}
	if !b.equipmentInReach("bench", b.Entities[id].Placement.Cell) {
		return out
	}
	for _, key := range b.recipes() {
		name, _ := b.recipe(key)
		if items, _ := b.brewMaterials(id, key, false); len(items) > 0 {
			out = append(out, "brew "+name)
		}
		if items, _ := b.brewMaterials(id, key, true); len(items) > 0 {
			out = append(out, "prepare "+name)
		}
	}
	return out
}

func (b *Town) brewingAction(id, command string) (spatialEffect, bool) {
	e := b.Entities[id]
	if !slices.Contains(b.brewCommands(id), command) {
		return spatialEffect{}, false
	}
	if command == "learn" {
		teacher := b.plantSeller(id, "herb-shop")
		reply := "refuse"
		if b.willingTeacher(id, teacher) {
			reply = "lesson"
			if b.brewSkill(id) >= b.brewSkill(teacher) {
				reply = "taught"
			}
		}
		return spatialEffect{kind: "herb_lesson", entityID: id, entity: e, payload: EventPayload{Target: teacher, Body: reply}, message: b.phrase("herb-"+reply, "“Another time.”")}, true
	}
	verb, name, _ := strings.Cut(command, " ")
	key := b.remedy(name)
	_, floor := b.brewMaterials(id, key, verb == "prepare")
	result := "spill"
	if b.check("brew/"+id+"/"+key, uint64(b.now), b.rangeFor("recipe/"+key, 10, 16), b.brewSkill(id), modifier(e.Intellect), modifier(e.Coordination), b.BodyModifier(id, b.now)) {
		result = "brew"
	}
	return spatialEffect{kind: "herb_" + result, entityID: id, entity: e, payload: EventPayload{Body: key, Shop: floor}, message: b.fillPhrase("herb-"+result, "You finish at the bench.", map[string]string{"item": name})}, true
}

func (b *Town) finishBrew(event Event) (SpatialEntity, error) {
	id, p := event.ActorID, event.Payload
	e := b.Entities[id]
	if event.Kind == "herb_lesson" {
		if p.Body == "lesson" && b.brewSkill(id) < b.brewSkill(p.Target) {
			b.noteTuition(id, p.Target, "brewing", event.Tick)
			e = b.Entities[id]
			e.Brewing = b.brewSkill(id) + 1
		}
		e.HerbLesson = townDay(event.Tick)
		return e, nil
	}
	at := *b
	at.now = event.Tick
	items, floor := at.brewMaterials(id, p.Body, p.Shop != "")
	if len(items) == 0 || floor != p.Shop {
		return e, fmt.Errorf("ingredients unavailable at the bench")
	}
	for _, item := range items {
		ingredient := b.Entities[item]
		ingredient.ForSale = ""
		b.Entities[item] = ingredient
		b.makeGone(item)
	}
	if event.Kind == "herb_brew" {
		name, _ := b.recipe(p.Body)
		product := SpatialEntity{Kind: Item, Portable: true, Name: name, Placement: Placement{HolderID: id}}
		if floor != "" {
			product.ForSale = floor
			product.Placement = Placement{Cell: b.counterOf(b.businessOn(floor))}
		}
		b.Entities[fmt.Sprintf("%s/brew-%d", b.WorldID, event.Sequence)] = product
	}
	if e.BrewDay != townDay(event.Tick) && b.brewSkill(id) < b.rangeFor("brewing knack/"+id, 5, 9) {
		e.Brewing = b.brewSkill(id) + 1
		e.BrewDay = townDay(event.Tick)
	}
	return e, nil
}

func (b *Town) benchTurn(id string, e SpatialEntity, tick int64) (spatialEffect, bool) {
	if b.Phrases["herb-brew"] == "" || seededSample(b.Seed, "brew/when/"+id, uint64(tick))%uint64(b.numberOf(id, seededNumber{"brewing pause", 8, 24})) != 0 || e.WalkWith != nil || b.gameOf(id) != "" || b.residentBusy(id, tick) || b.grieving(id) || e.needsToilet(tick) || b.exhausted(e) {
		return spatialEffect{}, false
	}
	options := b.brewCommands(id)
	if len(options) == 0 {
		return spatialEffect{}, false
	}
	cmd := options[seededSample(b.Seed, "brew/pick/"+id, uint64(tick))%uint64(len(options))]
	if strings.HasPrefix(cmd, "prepare ") {
		z := b.businessAt(e.Placement.Cell)
		if len(b.stockOf(z)[strings.TrimPrefix(cmd, "prepare ")]) >= b.rangeFor("brewing stock/"+id, 2, 3) {
			return spatialEffect{}, false
		}
	} else if !b.plantFree(id) || !b.check("brew/interest/"+id, uint64(townDay(tick)), b.rangeFor("brew/interest/"+id, 7, 14), modifier(e.Curious), modifier(e.Careful)) {
		return spatialEffect{}, false
	}
	return b.brewingAction(id, cmd)
}
