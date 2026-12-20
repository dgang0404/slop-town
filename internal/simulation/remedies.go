// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

const ActionHerbs ActionKind = "herbs"

var remedyIDs = []string{"herb-recipes", "herb-tea", "herb-draught", "herb-tonic", "herb-missing", "herb-quiet", "herb-still", "herb-drowsy", "herb-sip", "herb-lift"}

func (b *Town) recipes() []string { return strings.Fields(b.phraseBody("herb-recipes", "")) }
func (b *Town) recipe(key string) (string, []string) {
	name, ingredients, _ := strings.Cut(b.phraseBody("herb-"+key, ""), "|")
	return name, strings.Fields(ingredients)
}
func (b *Town) remedy(name string) string {
	for _, key := range b.recipes() {
		if n, _ := b.recipe(key); n == name && n != "" {
			return key
		}
	}
	return ""
}
func (b *Town) herbStock(stock map[string]int) {
	for _, key := range b.recipes() {
		name, ingredients := b.recipe(key)
		if len(ingredients) == 0 {
			continue
		}
		available := true
		for _, crop := range ingredients {
			item, _ := b.cropData(crop, b.now)
			if stock[item] < 2 {
				available = false
			}
		}
		if available {
			for _, crop := range ingredients {
				item, _ := b.cropData(crop, b.now)
				stock[item]--
			}
			stock[name]++
		}
	}
}

func (b *Town) plantBag(id string) map[string]string {
	items := map[string]string{}
	for key, e := range b.Entities {
		if e.Placement.HolderID == id && !e.Gone && e.Kind == Item && (items[e.Name] == "" || key < items[e.Name]) {
			items[e.Name] = key
		}
	}
	return items
}
func (b *Town) herbOptions(id string) []string {
	if b.Phrases["herb-recipes"] == "" {
		return nil
	}
	bag := b.plantBag(id)
	commands := b.brewCommands(id)
	commands = append(commands, b.herbStories(id)...)
	for _, key := range b.recipes() {
		if name, _ := b.recipe(key); bag[name] != "" {
			commands = append(commands, "drink "+name)
		}
	}
	return commands
}
func (b *Town) useHerbs(id, cmd string) (spatialEffect, *actionFailure) {
	if effect, ok := b.brewingAction(id, cmd); ok {
		return effect, nil
	}
	verb, name, _ := strings.Cut(cmd, " ")
	if verb == "ask" {
		if effect, ok := b.herbStory(id, name); ok {
			return effect, nil
		}
	}
	if verb == "drink" {
		if key, item := b.remedy(name), b.plantBag(id)[name]; key != "" && item != "" {
			_, response := b.remedyEffect(id, key, b.Entities[id], b.now)
			return spatialEffect{kind: "remedy_taken", entityID: id, entity: b.Entities[id], payload: EventPayload{Target: item, Body: key}, message: b.fillPhrase("herb-"+response, "You finish the {item}.", map[string]string{"item": name})}, nil
		}
	}
	return spatialEffect{}, b.actionUnavailable("herb-missing", "You do not have what you need for that.")
}

// Responses belong to this person. A second cup cannot reroll the effect.
func (b *Town) remedyEffect(id, key string, e SpatialEntity, tick int64) (SpatialEntity, string) {
	strength := b.rangeFor("remedy/"+id+"/"+key, 0, b.rangeFor("remedy/strength/"+key, 2, 3))
	if strength == 0 {
		return e, "still"
	}
	switch key {
	case "tea":
		if e.Irritated > 0 {
			e.Irritated = max(0, e.Irritated-strength)
			if e.Irritated == 0 {
				e.IrritatedFade = 0
			}
			return e, "quiet"
		}
		if e.Embarrassed > 0 {
			e.Embarrassed = max(0, e.Embarrassed-strength)
			if e.Embarrassed == 0 {
				e.EmbarrassedFade = 0
			}
			return e, "quiet"
		}
	case "draught":
		if e.Draught == 0 {
			e.Draught = strength
			return e, "drowsy"
		}
	case "tonic":
		if e.Mood < 0 && (e.Loss.Left > 0 || b.mourns(id) != "") && e.TonicAt == 0 {
			e.TonicAt = tick + b.minutesOf(id, seededNumber{"tonic delay", 60, 180})/int64(strength)
			return e, "sip"
		}
	}
	return e, "still"
}
func (b *Town) tonicDue(id string, tick int64) {
	e := b.Entities[id]
	e.TonicAt = 0
	if !e.Dead && e.Mood < 0 {
		e.Mood++
		if e.Mood == 0 {
			e.MoodFade = 0
		} else {
			e.MoodFade = b.moodStepFor(id, e.Mood)
		}
		b.note(id, "tonic_eased", EventPayload{})
	}
	b.Entities[id] = e
}
func (b *Town) herbTurn(id string, e SpatialEntity, tick int64) (spatialEffect, bool) {
	if b.Phrases["herb-recipes"] == "" || seededSample(b.Seed, "herbs/time/"+id, uint64(tick))%uint64(b.numberOf(id, seededNumber{"herb pause", 18, 45})) != 0 || !b.plantFree(id) {
		return spatialEffect{}, false
	}
	for _, cmd := range b.herbOptions(id) {
		_, name, _ := strings.Cut(cmd, " ")
		if strings.HasPrefix(cmd, "ask ") && e.LoreDay != townDay(tick) && b.check("herbs/story/"+id+"/"+name, uint64(townDay(tick)), b.rangeFor("story interest/"+id, 9, 15), modifier(e.Curious)) {
			return b.herbStory(id, name)
		}
		if !strings.HasPrefix(cmd, "drink ") {
			continue
		}
		key := b.remedy(name)
		if key == "draught" && b.timeOfDay(tick) != "late evening" || key == "tea" && e.Irritated == 0 && e.Embarrassed == 0 || key == "tonic" && e.Mood >= 0 {
			continue
		}
		if b.check("herb/try/"+id+"/"+key, uint64(townDay(tick)), b.rangeFor("herb/interest/"+id, 7, 14), modifier(e.Curious)) {
			effect, fail := b.useHerbs(id, cmd)
			return effect, fail == nil
		}
	}
	return spatialEffect{}, false
}
